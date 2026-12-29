package mealplanning

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	types "github.com/primandproper/dinnerdonebetter/backend/internal/domain/mealplanning"
	mealplanningkeys "github.com/primandproper/dinnerdonebetter/backend/internal/domain/mealplanning/keys"
	"github.com/primandproper/dinnerdonebetter/backend/internal/repositories/postgres/mealplanning/generated"

	"github.com/primandproper/primitives-go/v3/database"
	"github.com/primandproper/primitives-go/v3/database/nullable"
	platformerrors "github.com/primandproper/primitives-go/v3/errors"
	"github.com/primandproper/primitives-go/v3/filtering"
	"github.com/primandproper/primitives-go/v3/observability"
	"github.com/primandproper/primitives-go/v3/observability/tracing"
)

var (
	_ types.MealPlanTaskDataManager = (*repository)(nil)
)

// MealPlanTaskExists checks if a meal plan task exists.
func (q *repository) MealPlanTaskExists(ctx context.Context, mealPlanID, mealPlanTaskID string) (bool, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.MealPlanIDKey, mealPlanID},
		idArg{mealplanningkeys.MealPlanTaskIDKey, mealPlanTaskID},
	)
	if err != nil {
		return false, err
	}

	result, err := q.generatedQuerier.CheckMealPlanTaskExistence(ctx, q.readDB, &generated.CheckMealPlanTaskExistenceParams{
		MealPlanID:     mealPlanID,
		MealPlanTaskID: mealPlanTaskID,
	})
	if err != nil {
		return false, observability.PrepareAndLogError(err, logger, span, "performing meal plan task existence check")
	}

	logger.Info("meal plan task existence retrieved")

	return result, nil
}

// GetMealPlanTask fetches a meal plan task.
func (q *repository) GetMealPlanTask(ctx context.Context, mealPlanTaskID string) (*types.MealPlanTask, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.MealPlanTaskIDKey, mealPlanTaskID})
	if err != nil {
		return nil, err
	}

	result, err := q.generatedQuerier.GetMealPlanTask(ctx, q.readDB, mealPlanTaskID)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "getting meal plan task")
	}

	var conversions nullable.Conversions

	mealPlanTask := &types.MealPlanTask{
		RecipePrepTask: types.RecipePrepTask{
			ID:   nullable.StringFromNullString(result.PrepTaskID),
			Name: nullable.StringFromNullString(result.PrepTaskName),
		},
		CreatedAt:           result.CreatedAt,
		LastUpdatedAt:       nullable.TimePointerFromNullTime(result.LastUpdatedAt),
		CompletedAt:         nullable.TimePointerFromNullTime(result.CompletedAt),
		NotificationSentAt:  nullable.TimePointerFromNullTime(result.NotificationSentAt),
		AssignedToUser:      nullable.StringPointerFromNullString(result.AssignedToUser),
		ID:                  result.ID,
		Status:              string(result.Status),
		CreationExplanation: result.CreationExplanation,
		StatusExplanation:   result.StatusExplanation,
		MealPlanOption: types.MealPlanOption{
			CreatedAt:              result.MealPlanOptionCreatedAt,
			LastUpdatedAt:          nullable.TimePointerFromNullTime(result.MealPlanOptionLastUpdatedAt),
			AssignedCook:           nullable.StringPointerFromNullString(result.MealPlanOptionAssignedCook),
			ArchivedAt:             nullable.TimePointerFromNullTime(result.MealPlanOptionArchivedAt),
			AssignedDishwasher:     nullable.StringPointerFromNullString(result.MealPlanOptionAssignedDishwasher),
			Notes:                  result.MealPlanOptionNotes,
			BelongsToMealPlanEvent: nullable.StringFromNullString(result.MealPlanOptionBelongsToMealPlanEvent),
			ID:                     result.MealPlanOptionID,
			Votes:                  nil,
			Meal: types.Meal{
				ID: result.MealPlanOptionMealID,
			},
			MealScale: conversions.Value(nullable.Float32FromString(result.MealPlanOptionMealScale)),
			Chosen:    result.MealPlanOptionChosen,
			TieBroken: result.MealPlanOptionTiebroken,
		},
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return mealPlanTask, nil
}

// createMealPlanTask creates a meal plan task.
func (q *repository) createMealPlanTask(ctx context.Context, querier database.Tx, input *types.MealPlanTaskDatabaseCreationInput) (*types.MealPlanTask, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}
	logger = logger.WithValue(mealplanningkeys.MealPlanTaskIDKey, input.ID)

	// create the meal plan task. An empty RecipePrepTaskID means an ad-hoc task (e.g. a thaw
	// task) with no backing recipe prep task, persisted as NULL.
	if err := q.generatedQuerier.CreateMealPlanTask(ctx, querier, &generated.CreateMealPlanTaskParams{
		ID:                      input.ID,
		Status:                  types.MealPlanTaskStatusUnfinished,
		StatusExplanation:       input.StatusExplanation,
		CreationExplanation:     input.CreationExplanation,
		BelongsToMealPlanOption: input.MealPlanOptionID,
		BelongsToRecipePrepTask: sql.NullString{String: input.RecipePrepTaskID, Valid: input.RecipePrepTaskID != ""},
		AssignedToUser:          nullable.NullStringFromStringPointer(input.AssignedToUser),
	}); err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "creating meal plan task")
	}

	x := &types.MealPlanTask{
		CreatedAt:           q.CurrentTime(),
		ID:                  input.ID,
		AssignedToUser:      input.AssignedToUser,
		Status:              types.MealPlanTaskStatusUnfinished,
		CreationExplanation: input.CreationExplanation,
		StatusExplanation:   input.StatusExplanation,
		MealPlanOption: types.MealPlanOption{
			ID: input.MealPlanOptionID,
		},
		RecipePrepTask: types.RecipePrepTask{
			ID: input.RecipePrepTaskID,
		},
	}

	tracing.AttachToSpan(span, mealplanningkeys.MealPlanIDKey, x.ID)
	logger.Info("meal plan task created")

	return x, nil
}

// CreateMealPlanTask creates a meal plan task.
func (q *repository) CreateMealPlanTask(ctx context.Context, input *types.MealPlanTaskDatabaseCreationInput) (*types.MealPlanTask, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}
	logger = logger.WithValue(mealplanningkeys.MealPlanTaskIDKey, input.ID)

	var x *types.MealPlanTask
	if err := q.WithTransaction(ctx, func(tx database.Tx) error {
		created, err := q.createMealPlanTask(ctx, tx, input)
		if err != nil {
			return observability.PrepareAndLogError(err, logger, span, "creating meal plan task")
		}

		x = created

		// The event is another statement in this transaction, so it commits with the
		// rows it describes.
		if emitErr := q.emit(ctx, tx, logger, types.MealPlanTaskCreatedServiceEventType, "", map[string]any{
			mealplanningkeys.MealPlanTaskIDKey: input.ID,
		}); emitErr != nil {
			return observability.PrepareError(emitErr, span, "enqueuing data change event")
		}

		return nil
	}); err != nil {
		return nil, err
	}

	logger.Info("meal plan task created")

	return x, nil
}

// GetMealPlanTasksForMealPlan fetches a list of meal plan tasks.
func (q *repository) GetMealPlanTasksForMealPlan(ctx context.Context, mealPlanID string, filter *filtering.QueryFilter) (*filtering.QueryFilteredResult[types.MealPlanTask], error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.MealPlanIDKey, mealPlanID})
	if err != nil {
		return nil, err
	}

	results, err := q.generatedQuerier.ListAllMealPlanTasksByMealPlan(ctx, q.readDB, mealPlanID)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing meal plan tasks list retrieval query")
	}

	// Group results by task ID (since each task can have multiple rows - one per prep task step)
	taskMap := make(map[string]*types.MealPlanTask)

	var conversions nullable.Conversions

	for _, result := range results {
		var mealPlanTask *types.MealPlanTask
		var exists bool

		if mealPlanTask, exists = taskMap[result.ID]; !exists {
			// Create new task
			mealPlanTask = &types.MealPlanTask{
				CreatedAt:           result.CreatedAt,
				LastUpdatedAt:       nullable.TimePointerFromNullTime(result.LastUpdatedAt),
				CompletedAt:         nullable.TimePointerFromNullTime(result.CompletedAt),
				NotificationSentAt:  nullable.TimePointerFromNullTime(result.NotificationSentAt),
				AssignedToUser:      nullable.StringPointerFromNullString(result.AssignedToUser),
				ID:                  result.ID,
				Status:              string(result.Status),
				CreationExplanation: result.CreationExplanation,
				StatusExplanation:   result.StatusExplanation,
				MealPlanOption: types.MealPlanOption{
					CreatedAt:              result.MealPlanOptionCreatedAt,
					LastUpdatedAt:          nullable.TimePointerFromNullTime(result.MealPlanOptionLastUpdatedAt),
					AssignedCook:           nullable.StringPointerFromNullString(result.MealPlanOptionAssignedCook),
					ArchivedAt:             nullable.TimePointerFromNullTime(result.MealPlanOptionArchivedAt),
					AssignedDishwasher:     nullable.StringPointerFromNullString(result.MealPlanOptionAssignedDishwasher),
					Notes:                  result.MealPlanOptionNotes,
					BelongsToMealPlanEvent: nullable.StringFromNullString(result.MealPlanOptionBelongsToMealPlanEvent),
					ID:                     result.MealPlanOptionID,
					Votes:                  nil,
					Meal: types.Meal{
						ID: result.MealPlanOptionMealID,
					},
					MealScale: conversions.Value(nullable.Float32FromString(result.MealPlanOptionMealScale)),
					Chosen:    result.MealPlanOptionChosen,
					TieBroken: result.MealPlanOptionTiebroken,
				},
				RecipePrepTask: types.RecipePrepTask{
					ID:                                 nullable.StringFromNullString(result.PrepTaskID),
					BelongsToRecipe:                    nullable.StringFromNullString(result.PrepTaskBelongsToRecipe),
					Name:                               nullable.StringFromNullString(result.PrepTaskName),
					Description:                        nullable.StringFromNullString(result.PrepTaskDescription),
					Notes:                              nullable.StringFromNullString(result.PrepTaskNotes),
					ExplicitStorageInstructions:        nullable.StringFromNullString(result.PrepTaskExplicitStorageInstructions),
					Optional:                           nullable.BoolFromNullBool(result.PrepTaskOptional),
					CreatedAt:                          nullable.TimeFromNullTime(result.PrepTaskCreatedAt),
					LastUpdatedAt:                      nullable.TimePointerFromNullTime(result.PrepTaskLastUpdatedAt),
					ArchivedAt:                         nullable.TimePointerFromNullTime(result.PrepTaskArchivedAt),
					MinStorageTemperatureInCelsius:     conversions.Value(nullable.Float32PointerFromNullString(result.PrepTaskMinimumStorageTemperatureInCelsius)),
					MaxStorageTemperatureInCelsius:     conversions.Value(nullable.Float32PointerFromNullString(result.PrepTaskMaximumStorageTemperatureInCelsius)),
					MinTimeBufferBeforeRecipeInSeconds: uint32(result.PrepTaskMinimumTimeBufferBeforeRecipeInSeconds.Int32),
					MaxTimeBufferBeforeRecipeInSeconds: conversions.Value(nullable.Uint32PointerFromNullInt32(result.PrepTaskMaximumTimeBufferBeforeRecipeInSeconds)),
					TaskSteps:                          []*types.RecipePrepTaskStep{},
				},
			}

			// Set storage type if available
			if result.PrepTaskStorageType.Valid {
				mealPlanTask.RecipePrepTask.StorageType = string(result.PrepTaskStorageType.StorageContainerType)
			}

			taskMap[result.ID] = mealPlanTask
		}

		// Add prep task step if it exists and hasn't been added yet
		if prepTaskStepID := nullable.StringFromNullString(result.PrepTaskStepID); prepTaskStepID != "" {
			// Check if this step is already in the task steps
			stepExists := false
			for _, existingStep := range mealPlanTask.RecipePrepTask.TaskSteps {
				if existingStep.ID == prepTaskStepID {
					stepExists = true
					break
				}
			}

			if !stepExists {
				mealPlanTask.RecipePrepTask.TaskSteps = append(mealPlanTask.RecipePrepTask.TaskSteps, &types.RecipePrepTaskStep{
					ID:                      prepTaskStepID,
					BelongsToRecipeStep:     nullable.StringFromNullString(result.PrepTaskStepBelongsToRecipeStep),
					BelongsToRecipePrepTask: nullable.StringFromNullString(result.PrepTaskStepBelongsToRecipePrepTask),
					SatisfiesRecipeStep:     nullable.BoolFromNullBool(result.PrepTaskStepSatisfiesRecipeStep),
				})
			}
		}
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	// Convert map to slice
	data := make([]*types.MealPlanTask, 0, len(taskMap))
	for _, task := range taskMap {
		data = append(data, task)
	}

	var filteredCount, totalCount uint64

	x := filtering.NewQueryFilteredResult(data, filteredCount, totalCount, func(t *types.MealPlanTask) string {
		return t.ID
	}, filter)

	return x, nil
}

// CreateMealPlanTasksForMealPlan creates a meal plan's tasks and marks the plan as having had them
// created, in a single transaction.
//
// The mark has to commit with the tasks it describes. Written separately, a failure between the two
// left the tasks committed against a plan still advertising itself as needing them, and the next run
// created the whole set a second time — meal plan tasks carry no unique constraint that would have
// caught it. It is now also the finalization saga's idempotency guard for this step: a replay after
// a crash sees the flag and does nothing, which is a stronger promise than an idempotency key that
// commits in a different transaction from the work.
//
// accountID is passed rather than read from the context because this runs in a background job with
// no session; it is the account the events below are announced to.
func (q *repository) CreateMealPlanTasksForMealPlan(ctx context.Context, mealPlanID, accountID string, inputs []*types.MealPlanTaskDatabaseCreationInput) ([]*types.MealPlanTask, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if mealPlanID == "" {
		return nil, platformerrors.ErrInvalidIDProvided
	}

	logger := q.logger.Clone().WithValue(mealplanningkeys.MealPlanIDKey, mealPlanID)
	tracing.AttachToSpan(span, mealplanningkeys.MealPlanIDKey, mealPlanID)

	outputs := []*types.MealPlanTask{}
	if err := q.WithTransaction(ctx, func(tx database.Tx) error {
		for _, input := range inputs {
			mealPlanTask, createMealPlanTaskErr := q.createMealPlanTask(ctx, tx, input)
			if createMealPlanTaskErr != nil {
				return observability.PrepareAndLogError(createMealPlanTaskErr, logger, span, "creating meal plan task")
			}

			// The events are more statements in this transaction, so they commit with the rows
			// they describe. This is the only emit for these tasks — the task creator job used to
			// publish them after the fact, which is exactly the gap the outbox closes.
			if emitErr := q.emit(ctx, tx, logger, types.MealPlanTaskCreatedServiceEventType, accountID, map[string]any{
				mealplanningkeys.MealPlanIDKey:     mealPlanID,
				mealplanningkeys.MealPlanTaskIDKey: mealPlanTask.ID,
				mealplanningkeys.MealPlanTaskKey:   mealPlanTask,
			}); emitErr != nil {
				return observability.PrepareError(emitErr, span, "enqueuing meal plan task created event")
			}

			outputs = append(outputs, mealPlanTask)
		}

		if markErr := q.generatedQuerier.MarkMealPlanAsPrepTasksCreated(ctx, tx, mealPlanID); markErr != nil {
			return observability.PrepareAndLogError(markErr, logger, span, "marking meal plan as having tasks created")
		}

		return nil
	}); err != nil {
		return nil, err
	}

	logger.Info("meal plan tasks created")

	return outputs, nil
}

// UndoMealPlanTaskCreation deletes the named tasks and clears the plan's tasks-created flag, in a
// single transaction.
//
// It is the compensation for CreateMealPlanTasksForMealPlan and it is the same transaction in
// reverse: the flag says the tasks exist, so clearing it separately would leave a window in which
// the plan advertises tasks that have already been deleted.
//
// An empty ID list still clears the flag. Compensation runs for the step that failed as well as the
// steps that succeeded, so this is called for a Do whose transaction rolled back and left nothing
// behind — the flag is already FALSE in that case and the update is a no-op, which is what an Undo
// with nothing to undo is supposed to be. Nor does it announce anything then; when it does delete
// tasks, it announces their removal as CreateMealPlanTasksForMealPlan announced their creation, to
// the same account.
func (q *repository) UndoMealPlanTaskCreation(ctx context.Context, mealPlanID, accountID string, taskIDs []string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if mealPlanID == "" {
		return platformerrors.ErrInvalidIDProvided
	}

	logger := q.logger.Clone().
		WithValue(mealplanningkeys.MealPlanIDKey, mealPlanID).
		WithValue("task_count", len(taskIDs))
	tracing.AttachToSpan(span, mealplanningkeys.MealPlanIDKey, mealPlanID)

	if err := q.WithTransaction(ctx, func(tx database.Tx) error {
		if len(taskIDs) > 0 {
			if deleteErr := q.generatedQuerier.DeleteMealPlanTasks(ctx, tx, taskIDs); deleteErr != nil {
				return observability.PrepareAndLogError(deleteErr, logger, span, "deleting meal plan tasks")
			}

			if emitErr := q.emit(ctx, tx, logger, types.MealPlanTaskCreationUndoneServiceEventType, accountID, map[string]any{
				mealplanningkeys.MealPlanIDKey: mealPlanID,
			}); emitErr != nil {
				return observability.PrepareError(emitErr, span, "enqueuing meal plan task creation undone event")
			}
		}

		if unmarkErr := q.generatedQuerier.UnmarkMealPlanPrepTasksCreated(ctx, tx, mealPlanID); unmarkErr != nil {
			return observability.PrepareAndLogError(unmarkErr, logger, span, "unmarking meal plan as having tasks created")
		}

		return nil
	}); err != nil {
		return err
	}

	logger.Info("meal plan task creation undone")

	return nil
}

// ChangeMealPlanTaskStatus changes a meal plan task's status.
func (q *repository) ChangeMealPlanTaskStatus(ctx context.Context, input *types.MealPlanTaskStatusChangeRequestInput) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	if input == nil {
		return platformerrors.ErrNilInputParameter
	}
	tracing.AttachToSpan(span, mealplanningkeys.MealPlanTaskIDKey, input.MealPlanTaskID)
	logger = logger.WithValue(mealplanningkeys.MealPlanTaskIDKey, input.MealPlanTaskID)

	var settledAt *time.Time
	if input.Status != nil && *input.Status == types.MealPlanTaskStatusFinished {
		settledAt = new(q.CurrentTime())
	}

	var newStatus string
	if input.Status != nil {
		newStatus = *input.Status
	}

	return q.withEvent(ctx, logger, types.MealPlanTaskStatusChangedServiceEventType, "", map[string]any{
		mealplanningkeys.MealPlanTaskIDKey: input.MealPlanTaskID,
	}, func(tx database.Tx) error {
		if err := q.generatedQuerier.ChangeMealPlanTaskStatus(ctx, tx, &generated.ChangeMealPlanTaskStatusParams{
			ID:                input.MealPlanTaskID,
			Status:            generated.PrepStepStatus(newStatus),
			StatusExplanation: input.StatusExplanation,
			CompletedAt:       nullable.NullTimeFromTimePointer(settledAt),
		}); err != nil {
			return observability.PrepareAndLogError(err, logger, span, "changing meal plan task status")
		}

		logger.Info("meal plan task status changed")

		return nil
	})
}

// MealPlanTaskNotificationHasBeenSent checks if a push notification has already been sent for a meal plan task.
func (q *repository) MealPlanTaskNotificationHasBeenSent(ctx context.Context, mealPlanTaskID string) (bool, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if mealPlanTaskID == "" {
		return false, platformerrors.ErrInvalidIDProvided
	}

	result, err := q.generatedQuerier.MealPlanTaskNotificationHasBeenSent(ctx, q.readDB, mealPlanTaskID)
	if err != nil {
		return false, observability.PrepareAndLogError(err, q.logger.Clone(), span, "checking meal plan task notification status")
	}

	sent, ok := result.(bool)
	if !ok {
		return false, fmt.Errorf("unexpected type from MealPlanTaskNotificationHasBeenSent: %T", result)
	}
	return sent, nil
}

// MarkMealPlanTaskNotificationSent records that a push notification was sent for a meal plan task.
func (q *repository) MarkMealPlanTaskNotificationSent(ctx context.Context, mealPlanTaskID string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if mealPlanTaskID == "" {
		return platformerrors.ErrInvalidIDProvided
	}

	if err := q.generatedQuerier.MarkMealPlanTaskNotificationSent(ctx, q.writeDB, mealPlanTaskID); err != nil {
		return observability.PrepareAndLogError(err, q.logger.Clone(), span, "marking meal plan task notification sent")
	}

	return nil
}

// ClearMealPlanTaskNotificationSentForEvent clears notification_sent_at for all incomplete meal plan tasks
// belonging to options in the given event. Used when an event's start time changes or events are swapped.
func (q *repository) ClearMealPlanTaskNotificationSentForEvent(ctx context.Context, mealPlanEventID string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if mealPlanEventID == "" {
		return platformerrors.ErrInvalidIDProvided
	}

	if err := q.generatedQuerier.ClearMealPlanTaskNotificationSentForEvent(ctx, q.writeDB, nullable.NullStringFromString(mealPlanEventID)); err != nil {
		return observability.PrepareAndLogError(err, q.logger.Clone(), span, "clearing meal plan task notification sent for event")
	}

	return nil
}

// GetMealPlanTaskIDsThatNeedNotification returns meal plan task IDs that need a push notification sent.
func (q *repository) GetMealPlanTaskIDsThatNeedNotification(ctx context.Context) ([]string, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	results, err := q.generatedQuerier.GetMealPlanTaskIDsThatNeedNotification(ctx, q.readDB)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, q.logger.Clone(), span, "getting meal plan task IDs that need notification")
	}

	return results, nil
}

// GetMealPlanTaskAccountID returns the account ID (household) for a meal plan task.
func (q *repository) GetMealPlanTaskAccountID(ctx context.Context, mealPlanTaskID string) (string, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if mealPlanTaskID == "" {
		return "", platformerrors.ErrInvalidIDProvided
	}

	accountID, err := q.generatedQuerier.GetMealPlanTaskAccountID(ctx, q.readDB, mealPlanTaskID)
	if err != nil {
		return "", observability.PrepareAndLogError(err, q.logger.Clone(), span, "getting meal plan task account ID")
	}

	return accountID, nil
}

// GetMealPlanTaskNotificationContext returns context for building a meal plan task notification.
func (q *repository) GetMealPlanTaskNotificationContext(ctx context.Context, mealPlanTaskID string) (*types.MealPlanTaskNotificationContext, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if mealPlanTaskID == "" {
		return nil, platformerrors.ErrInvalidIDProvided
	}

	row, err := q.generatedQuerier.GetMealPlanTaskNotificationContext(ctx, q.readDB, mealPlanTaskID)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, q.logger.Clone(), span, "getting meal plan task notification context")
	}

	return &types.MealPlanTaskNotificationContext{
		PrepTaskName:        row.PrepTaskName,
		CreationExplanation: row.CreationExplanation,
		MealName:            string(row.MealName),
		StartsAt:            row.StartsAt,
	}, nil
}

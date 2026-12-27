package mealplanning

import (
	"context"
	"database/sql"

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
	_ types.RecipeStepCompletionConditionDataManager = (*repository)(nil)
)

// RecipeStepCompletionConditionExists fetches whether a recipe step completion condition exists from the database.
func (q *repository) RecipeStepCompletionConditionExists(ctx context.Context, recipeID, recipeStepID, recipeStepCompletionConditionID string) (exists bool, err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.RecipeIDKey, recipeID},
		idArg{mealplanningkeys.RecipeStepIDKey, recipeStepID},
		idArg{mealplanningkeys.RecipeStepCompletionConditionIDKey, recipeStepCompletionConditionID},
	)
	if err != nil {
		return false, err
	}

	result, err := q.generatedQuerier.CheckRecipeStepCompletionConditionExistence(ctx, q.readDB, &generated.CheckRecipeStepCompletionConditionExistenceParams{
		RecipeStepID:                    recipeStepID,
		RecipeStepCompletionConditionID: recipeStepCompletionConditionID,
		RecipeID:                        recipeID,
	})
	if err != nil {
		return false, observability.PrepareAndLogError(err, logger, span, "performing recipe step completion condition existence check")
	}

	return result, nil
}

// GetRecipeStepCompletionCondition fetches a recipe step completion condition from the database.
func (q *repository) GetRecipeStepCompletionCondition(ctx context.Context, recipeID, recipeStepID, recipeStepCompletionConditionID string) (*types.RecipeStepCompletionCondition, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.RecipeIDKey, recipeID},
		idArg{mealplanningkeys.RecipeStepIDKey, recipeStepID},
		idArg{mealplanningkeys.RecipeStepCompletionConditionIDKey, recipeStepCompletionConditionID},
	)
	if err != nil {
		return nil, err
	}

	results, err := q.generatedQuerier.GetRecipeStepCompletionConditionWithIngredients(ctx, q.readDB, &generated.GetRecipeStepCompletionConditionWithIngredientsParams{
		RecipeID:                        recipeID,
		RecipeStepID:                    recipeStepID,
		RecipeStepCompletionConditionID: recipeStepCompletionConditionID,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "querying for recipe step completion condition")
	}

	if len(results) == 0 {
		return nil, sql.ErrNoRows
	}

	recipeStepCompletionCondition := &types.RecipeStepCompletionCondition{}
	for _, result := range results {
		if recipeStepCompletionCondition.ID == "" {
			recipeStepCompletionCondition = &types.RecipeStepCompletionCondition{
				CreatedAt:     result.CreatedAt,
				ArchivedAt:    nullable.TimePointerFromNullTime(result.ArchivedAt),
				LastUpdatedAt: nullable.TimePointerFromNullTime(result.LastUpdatedAt),
				IngredientState: types.ValidIngredientState{
					CreatedAt:     result.ValidIngredientStateCreatedAt,
					ArchivedAt:    nullable.TimePointerFromNullTime(result.ValidIngredientStateArchivedAt),
					LastUpdatedAt: nullable.TimePointerFromNullTime(result.ValidIngredientStateLastUpdatedAt),
					PastTense:     result.ValidIngredientStatePastTense,
					Description:   result.ValidIngredientStateDescription,
					IconPath:      result.ValidIngredientStateIconPath,
					ID:            result.ValidIngredientStateID,
					Name:          result.ValidIngredientStateName,
					AttributeType: string(result.ValidIngredientStateAttributeType),
					Slug:          result.ValidIngredientStateSlug,
				},
				ID:                  result.ID,
				BelongsToRecipeStep: result.BelongsToRecipeStep,
				Notes:               result.Notes,
				Ingredients:         []*types.RecipeStepCompletionConditionIngredient{},
				Optional:            result.Optional,
			}
		}

		recipeStepCompletionCondition.Ingredients = append(recipeStepCompletionCondition.Ingredients, &types.RecipeStepCompletionConditionIngredient{
			CreatedAt:                              result.RecipeStepCompletionConditionIngredientCreatedAt,
			ArchivedAt:                             nullable.TimePointerFromNullTime(result.RecipeStepCompletionConditionIngredientArchivedAt),
			LastUpdatedAt:                          nullable.TimePointerFromNullTime(result.RecipeStepCompletionConditionIngredientLastUpdatedAt),
			ID:                                     result.RecipeStepCompletionConditionIngredientID,
			BelongsToRecipeStepCompletionCondition: result.RecipeStepCompletionConditionIngredientBelongsToRecipeS,
			RecipeStepIngredient:                   result.RecipeStepCompletionConditionIngredientRecipeStepIngredi,
		})
	}

	return recipeStepCompletionCondition, nil
}

// getRecipeStepCompletionConditionsForRecipe fetches a recipe step completion condition from the database.
func (q *repository) getRecipeStepCompletionConditionsForRecipe(ctx context.Context, recipeID string) ([]*types.RecipeStepCompletionCondition, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.RecipeIDKey, recipeID})
	if err != nil {
		return nil, err
	}

	results, err := q.generatedQuerier.GetAllRecipeStepCompletionConditionsForRecipe(ctx, q.readDB, recipeID)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "querying for recipe step completion condition")
	}

	idOrder := []string{}
	byID := map[string]*types.RecipeStepCompletionCondition{}
	for _, result := range results {
		recipeStepCompletionCondition := &types.RecipeStepCompletionCondition{
			CreatedAt:     result.CreatedAt,
			ArchivedAt:    nullable.TimePointerFromNullTime(result.ArchivedAt),
			LastUpdatedAt: nullable.TimePointerFromNullTime(result.LastUpdatedAt),
			IngredientState: types.ValidIngredientState{
				CreatedAt:     result.ValidIngredientStateCreatedAt,
				ArchivedAt:    nullable.TimePointerFromNullTime(result.ValidIngredientStateArchivedAt),
				LastUpdatedAt: nullable.TimePointerFromNullTime(result.ValidIngredientStateLastUpdatedAt),
				PastTense:     result.ValidIngredientStatePastTense,
				Description:   result.ValidIngredientStateDescription,
				IconPath:      result.ValidIngredientStateIconPath,
				ID:            result.ValidIngredientStateID,
				Name:          result.ValidIngredientStateName,
				AttributeType: string(result.ValidIngredientStateAttributeType),
				Slug:          result.ValidIngredientStateSlug,
			},
			ID:                  result.ID,
			BelongsToRecipeStep: result.BelongsToRecipeStep,
			Notes:               result.Notes,
			Optional:            result.Optional,
		}

		if byID[recipeStepCompletionCondition.ID] == nil {
			byID[recipeStepCompletionCondition.ID] = recipeStepCompletionCondition
			idOrder = append(idOrder, recipeStepCompletionCondition.ID)
		}

		// Add ingredient to the completion condition
		byID[recipeStepCompletionCondition.ID].Ingredients = append(byID[recipeStepCompletionCondition.ID].Ingredients, &types.RecipeStepCompletionConditionIngredient{
			CreatedAt:                              result.RecipeStepCompletionConditionIngredientCreatedAt,
			ID:                                     result.RecipeStepCompletionConditionIngredientID,
			BelongsToRecipeStepCompletionCondition: result.RecipeStepCompletionConditionIngredientBelongsToRecipeS,
			RecipeStepIngredient:                   result.RecipeStepCompletionConditionIngredientRecipeStepIngredi,
		})
	}

	recipeStepConditions := []*types.RecipeStepCompletionCondition{}
	for _, id := range idOrder {
		recipeStepConditions = append(recipeStepConditions, byID[id])
	}

	return recipeStepConditions, nil
}

// GetRecipeStepCompletionConditions fetches a list of recipe step completion conditions from the database that meet a particular filter.
func (q *repository) GetRecipeStepCompletionConditions(ctx context.Context, recipeID, recipeStepID string, filter *filtering.QueryFilter) (x *filtering.QueryFilteredResult[types.RecipeStepCompletionCondition], err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.RecipeIDKey, recipeID},
		idArg{mealplanningkeys.RecipeStepIDKey, recipeStepID},
	)
	if err != nil {
		return nil, err
	}

	filter, logger = filtering.Observe(ctx, logger, filter)

	var (
		data          []*types.RecipeStepCompletionCondition
		filteredCount uint64
		totalCount    uint64
	)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.GetRecipeStepCompletionConditions(ctx, q.readDB, &generated.GetRecipeStepCompletionConditionsParams{
		RecipeStepID:    recipeStepID,
		CreatedBefore:   filterArgs.CreatedBefore,
		CreatedAfter:    filterArgs.CreatedAfter,
		UpdatedBefore:   filterArgs.UpdatedBefore,
		UpdatedAfter:    filterArgs.UpdatedAfter,
		PageCursor:      filterArgs.Cursor,
		ResultLimit:     filterArgs.ResultLimit,
		IncludeArchived: filterArgs.IncludeArchived,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing recipe step completion conditions list retrieval query")
	}

	idOrder := []string{}
	byID := map[string]*types.RecipeStepCompletionCondition{}
	for _, result := range results {
		recipeStepCompletionCondition := &types.RecipeStepCompletionCondition{
			CreatedAt:     result.CreatedAt,
			ArchivedAt:    nullable.TimePointerFromNullTime(result.ArchivedAt),
			LastUpdatedAt: nullable.TimePointerFromNullTime(result.LastUpdatedAt),
			IngredientState: types.ValidIngredientState{
				CreatedAt:     result.ValidIngredientStateCreatedAt,
				ArchivedAt:    nullable.TimePointerFromNullTime(result.ValidIngredientStateArchivedAt),
				LastUpdatedAt: nullable.TimePointerFromNullTime(result.ValidIngredientStateLastUpdatedAt),
				PastTense:     result.ValidIngredientStatePastTense,
				Description:   result.ValidIngredientStateDescription,
				IconPath:      result.ValidIngredientStateIconPath,
				ID:            result.ValidIngredientStateID,
				Name:          result.ValidIngredientStateName,
				AttributeType: string(result.ValidIngredientStateAttributeType),
				Slug:          result.ValidIngredientStateSlug,
			},
			ID:                  result.ID,
			BelongsToRecipeStep: result.BelongsToRecipeStep,
			Notes:               result.Notes,
			Optional:            result.Optional,
		}

		if byID[recipeStepCompletionCondition.ID] == nil {
			byID[recipeStepCompletionCondition.ID] = recipeStepCompletionCondition
			idOrder = append(idOrder, recipeStepCompletionCondition.ID)
		}

		// Add ingredient to the completion condition
		byID[recipeStepCompletionCondition.ID].Ingredients = append(byID[recipeStepCompletionCondition.ID].Ingredients, &types.RecipeStepCompletionConditionIngredient{
			CreatedAt:                              result.RecipeStepCompletionConditionIngredientCreatedAt,
			ID:                                     result.RecipeStepCompletionConditionIngredientID,
			BelongsToRecipeStepCompletionCondition: result.RecipeStepCompletionConditionIngredientBelongsToRecipeS,
			RecipeStepIngredient:                   result.RecipeStepCompletionConditionIngredientRecipeStepIngredi,
		})

		if totalCount == 0 {
			filteredCount = uint64(result.FilteredCount)
			totalCount = uint64(result.TotalCount)
		}
	}

	for _, id := range idOrder {
		data = append(data, byID[id])
	}

	x = filtering.NewQueryFilteredResult(
		data,
		filteredCount,
		totalCount,
		func(rscc *types.RecipeStepCompletionCondition) string { return rscc.ID },
		filter,
	)

	return x, nil
}

// createRecipeStepCompletionCondition creates a recipe step completion condition in the database.
func (q *repository) createRecipeStepCompletionCondition(ctx context.Context, db database.SQLQueryExecutor, input *types.RecipeStepCompletionConditionDatabaseCreationInput) (*types.RecipeStepCompletionCondition, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}

	// create the recipe step completion condition.
	if err := q.generatedQuerier.CreateRecipeStepCompletionCondition(ctx, db, &generated.CreateRecipeStepCompletionConditionParams{
		ID:                  input.ID,
		BelongsToRecipeStep: input.BelongsToRecipeStep,
		IngredientState:     input.IngredientStateID,
		Notes:               input.Notes,
		Optional:            input.Optional,
	}); err != nil {
		return nil, observability.PrepareError(err, span, "performing recipe step completion condition creation query")
	}

	x := &types.RecipeStepCompletionCondition{
		ID:                  input.ID,
		Notes:               input.Notes,
		Optional:            input.Optional,
		BelongsToRecipeStep: input.BelongsToRecipeStep,
		IngredientState:     types.ValidIngredientState{ID: input.IngredientStateID},
		CreatedAt:           q.CurrentTime(),
	}

	tracing.AttachToSpan(span, mealplanningkeys.RecipeStepCompletionConditionIDKey, x.ID)

	for _, ingredient := range input.Ingredients {
		ingredient.BelongsToRecipeStepCompletionCondition = x.ID
		completionConditionIngredient, err := q.createRecipeStepCompletionConditionIngredient(ctx, db, ingredient)
		if err != nil {
			return nil, observability.PrepareError(err, span, "creating ingredient for recipe step completion condition")
		}

		x.Ingredients = append(x.Ingredients, completionConditionIngredient)
	}

	q.logger.WithValue(mealplanningkeys.RecipeStepCompletionConditionIDKey, x.ID).Info("completion condition created")

	return x, nil
}

// createRecipeStepCompletionConditionIngredient creates a recipe step completion condition ingredient in the database.
func (q *repository) createRecipeStepCompletionConditionIngredient(ctx context.Context, db database.SQLQueryExecutor, input *types.RecipeStepCompletionConditionIngredientDatabaseCreationInput) (*types.RecipeStepCompletionConditionIngredient, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}

	// create the recipe step completion condition.
	if err := q.generatedQuerier.CreateRecipeStepCompletionConditionIngredient(ctx, db, &generated.CreateRecipeStepCompletionConditionIngredientParams{
		ID:                                     input.ID,
		BelongsToRecipeStepCompletionCondition: input.BelongsToRecipeStepCompletionCondition,
		RecipeStepIngredient:                   input.RecipeStepIngredient,
	}); err != nil {
		return nil, observability.PrepareError(err, span, "performing recipe step completion condition ingredient creation query")
	}

	x := &types.RecipeStepCompletionConditionIngredient{
		ID:                                     input.ID,
		BelongsToRecipeStepCompletionCondition: input.BelongsToRecipeStepCompletionCondition,
		RecipeStepIngredient:                   input.RecipeStepIngredient,
		CreatedAt:                              q.CurrentTime(),
	}

	tracing.AttachToSpan(span, mealplanningkeys.RecipeStepCompletionConditionIDKey, x.ID)

	return x, nil
}

// CreateRecipeStepCompletionCondition creates a recipe step completion condition in the database.
func (q *repository) CreateRecipeStepCompletionCondition(ctx context.Context, recipeID string, input *types.RecipeStepCompletionConditionDatabaseCreationInput) (*types.RecipeStepCompletionCondition, error) {
	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}

	var created *types.RecipeStepCompletionCondition

	// The write and its event share a transaction.
	if err := q.withEvent(ctx, q.logger, types.RecipeStepCompletionConditionCreatedServiceEventType, "", map[string]any{
		mealplanningkeys.RecipeIDKey:                        recipeID,
		mealplanningkeys.RecipeStepIDKey:                    input.BelongsToRecipeStep,
		mealplanningkeys.RecipeStepCompletionConditionIDKey: input.ID,
	}, func(tx database.Tx) error {
		var createErr error
		created, createErr = q.createRecipeStepCompletionCondition(ctx, tx, input)

		return createErr
	}); err != nil {
		return nil, err
	}

	return created, nil
}

// UpdateRecipeStepCompletionCondition updates a particular recipe step completion condition.
func (q *repository) UpdateRecipeStepCompletionCondition(ctx context.Context, recipeID string, updated *types.RecipeStepCompletionCondition) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if updated == nil {
		return platformerrors.ErrNilInputParameter
	}
	logger := q.logger.WithValue(mealplanningkeys.RecipeStepCompletionConditionIDKey, updated.ID)
	tracing.AttachToSpan(span, mealplanningkeys.RecipeStepCompletionConditionIDKey, updated.ID)

	if err := q.withEvent(ctx, logger, types.RecipeStepCompletionConditionUpdatedServiceEventType, "", map[string]any{
		mealplanningkeys.RecipeIDKey:                        recipeID,
		mealplanningkeys.RecipeStepIDKey:                    updated.BelongsToRecipeStep,
		mealplanningkeys.RecipeStepCompletionConditionIDKey: updated.ID,
	}, func(tx database.Tx) error {
		_, updateErr := q.generatedQuerier.UpdateRecipeStepCompletionCondition(ctx, tx, &generated.UpdateRecipeStepCompletionConditionParams{
			Optional:            updated.Optional,
			Notes:               updated.Notes,
			BelongsToRecipeStep: updated.BelongsToRecipeStep,
			IngredientState:     updated.IngredientState.ID,
			ID:                  updated.ID,
		})

		return updateErr
	}); err != nil {
		return observability.PrepareAndLogError(err, logger, span, "updating recipe step completion condition")
	}

	logger.Info("recipe step completion condition updated")

	return nil
}

// ArchiveRecipeStepCompletionCondition archives a recipe step completion condition from the database by its ID.
func (q *repository) ArchiveRecipeStepCompletionCondition(ctx context.Context, recipeID, recipeStepID, recipeStepCompletionConditionID string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.RecipeStepIDKey, recipeStepID},
		idArg{mealplanningkeys.RecipeStepCompletionConditionIDKey, recipeStepCompletionConditionID},
	)
	if err != nil {
		return err
	}

	if err = q.withEvent(ctx, logger, types.RecipeStepCompletionConditionArchivedServiceEventType, "", map[string]any{
		mealplanningkeys.RecipeIDKey:                        recipeID,
		mealplanningkeys.RecipeStepIDKey:                    recipeStepID,
		mealplanningkeys.RecipeStepCompletionConditionIDKey: recipeStepCompletionConditionID,
	}, func(tx database.Tx) error {
		rowsAffected, archiveErr := q.generatedQuerier.ArchiveRecipeStepCompletionCondition(ctx, tx, &generated.ArchiveRecipeStepCompletionConditionParams{
			BelongsToRecipeStep: recipeStepID,
			ID:                  recipeStepCompletionConditionID,
		})
		if archiveErr != nil {
			return observability.PrepareAndLogError(archiveErr, logger, span, "updating recipe step completion condition")
		}

		if rowsAffected == 0 {
			return sql.ErrNoRows
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

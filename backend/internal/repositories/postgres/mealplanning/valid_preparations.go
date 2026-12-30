package mealplanning

import (
	"context"
	"database/sql"

	"github.com/primandproper/dinnerdonebetter/backend/internal/domain/mealplanning"
	mealplanningkeys "github.com/primandproper/dinnerdonebetter/backend/internal/domain/mealplanning/keys"
	"github.com/primandproper/dinnerdonebetter/backend/internal/repositories/postgres/mealplanning/generated"

	"github.com/primandproper/primitives-go/v3/database"
	"github.com/primandproper/primitives-go/v3/database/nullable"
	platformerrors "github.com/primandproper/primitives-go/v3/errors"
	"github.com/primandproper/primitives-go/v3/filtering"
	"github.com/primandproper/primitives-go/v3/observability"
	platformkeys "github.com/primandproper/primitives-go/v3/observability/keys"
	"github.com/primandproper/primitives-go/v3/observability/tracing"
)

var (
	_ mealplanning.ValidPreparationDataManager = (*repository)(nil)
)

// ValidPreparationExists fetches whether a valid preparation exists from the database.
func (q *repository) ValidPreparationExists(ctx context.Context, validPreparationID string) (bool, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.ValidPreparationIDKey, validPreparationID})
	if err != nil {
		return false, err
	}

	exists, err := q.generatedQuerier.CheckValidPreparationExistence(ctx, q.readDB, validPreparationID)
	if err != nil {
		return false, observability.PrepareAndLogError(err, logger, span, "checking valid preparation existence")
	}

	return exists, nil
}

// GetValidPreparation fetches a valid preparation from the database.
func (q *repository) GetValidPreparation(ctx context.Context, validPreparationID string) (*mealplanning.ValidPreparation, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.ValidPreparationIDKey, validPreparationID})
	if err != nil {
		return nil, err
	}

	result, err := q.generatedQuerier.GetValidPreparation(ctx, q.readDB, validPreparationID)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "getting random valid preparation")
	}

	var conversions nullable.Conversions

	x := validPreparationFromRow(&conversions, result)
	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return x, nil
}

// GetRandomValidPreparation fetches a valid preparation from the database.
func (q *repository) GetRandomValidPreparation(ctx context.Context) (*mealplanning.ValidPreparation, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	result, err := q.generatedQuerier.GetRandomValidPreparation(ctx, q.readDB)
	if err != nil {
		return nil, observability.PrepareError(err, span, "getting random valid preparation")
	}

	var conversions nullable.Conversions

	x := validPreparationFromRow(&conversions, (*generated.GetValidPreparationRow)(result))
	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareError(conversionErr, span, "converting query results")
	}

	return x, nil
}

// SearchForValidPreparations fetches a valid preparation from the database.
func (q *repository) SearchForValidPreparations(ctx context.Context, query string, filter *filtering.QueryFilter) (*filtering.QueryFilteredResult[mealplanning.ValidPreparation], error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	if query == "" {
		return nil, platformerrors.ErrEmptyInputProvided
	}
	logger = logger.WithValue(platformkeys.SearchQueryKey, query)
	tracing.AttachToSpan(span, platformkeys.SearchQueryKey, query)

	filter, logger = filtering.Observe(ctx, logger, filter)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.SearchForValidPreparations(ctx, q.readDB, &generated.SearchForValidPreparationsParams{
		NameQuery:       query,
		CreatedBefore:   filterArgs.CreatedBefore,
		CreatedAfter:    filterArgs.CreatedAfter,
		UpdatedBefore:   filterArgs.UpdatedBefore,
		UpdatedAfter:    filterArgs.UpdatedAfter,
		PageCursor:      filterArgs.Cursor,
		ResultLimit:     filterArgs.ResultLimit,
		IncludeArchived: filterArgs.IncludeArchived,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "performing valid preparations search")
	}

	var conversions nullable.Conversions

	x := filtering.Drain(
		results,
		func(result *generated.SearchForValidPreparationsRow) *mealplanning.ValidPreparation {
			return validPreparationFromListRow(&conversions, (*generated.GetValidPreparationsRow)(result))
		},
		func(result *generated.SearchForValidPreparationsRow) (int64, int64) {
			return result.FilteredCount, result.TotalCount
		},
		func(vp *mealplanning.ValidPreparation) string { return vp.ID },
		filter,
	)

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return x, nil
}

// GetValidPreparations fetches a list of valid preparations from the database that meet a particular filter.
func (q *repository) GetValidPreparations(ctx context.Context, filter *filtering.QueryFilter) (x *filtering.QueryFilteredResult[mealplanning.ValidPreparation], err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	filter, logger = filtering.Observe(ctx, logger, filter)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.GetValidPreparations(ctx, q.readDB, &generated.GetValidPreparationsParams{
		CreatedBefore:   filterArgs.CreatedBefore,
		CreatedAfter:    filterArgs.CreatedAfter,
		UpdatedBefore:   filterArgs.UpdatedBefore,
		UpdatedAfter:    filterArgs.UpdatedAfter,
		PageCursor:      filterArgs.Cursor,
		ResultLimit:     filterArgs.ResultLimit,
		IncludeArchived: filterArgs.IncludeArchived,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing valid preparations list retrieval query")
	}

	var conversions nullable.Conversions

	x = filtering.Drain(
		results,
		collecting(&conversions, validPreparationFromListRow),
		func(result *generated.GetValidPreparationsRow) (int64, int64) {
			return result.FilteredCount, result.TotalCount
		},
		func(vp *mealplanning.ValidPreparation) string { return vp.ID },
		filter,
	)

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return x, nil
}

// GetValidPreparationsWithIDs fetches a list of valid preparations from the database that meet a particular filter.
func (q *repository) GetValidPreparationsWithIDs(ctx context.Context, ids []string) ([]*mealplanning.ValidPreparation, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if len(ids) == 0 {
		return nil, sql.ErrNoRows
	}
	logger := q.logger.WithValue("ids_count", len(ids))

	results, err := q.generatedQuerier.GetValidPreparationsWithIDs(ctx, q.readDB, ids)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "getting valid preparations by MealPlanTaskID")
	}

	preparations := []*mealplanning.ValidPreparation{}
	var conversions nullable.Conversions

	for _, result := range results {
		preparations = append(preparations, validPreparationFromRow(&conversions, (*generated.GetValidPreparationRow)(result)))
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return preparations, nil
}

// ScanValidPreparationIDsForReindex returns up to limit IDs sorting strictly after `after`, in ascending byte order.
//
// It is the source half of a search reindex: searchsync.Reindexer walks this to find every
// document that should exist, and prunes the index of anything it does not name. It replaces
// the "IDs that need indexing" sampler platform-go v10 removed, which asked a different and
// weaker question — which rows look stale — and could only ever be probabilistically right,
// because a row the sampler had not reached was a row the index was wrong about.
func (q *repository) ScanValidPreparationIDsForReindex(ctx context.Context, after string, limit int) ([]string, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	results, err := q.generatedQuerier.ScanValidPreparationIDsForReindex(ctx, q.readDB, &generated.ScanValidPreparationIDsForReindexParams{
		ReindexCursor: after,
		ResultLimit:   limit,
	})
	if err != nil {
		return nil, observability.PrepareError(err, span, "executing valid preparations reindex scan query")
	}

	return results, nil
}

// CreateValidPreparation creates a valid preparation in the database.
func (q *repository) CreateValidPreparation(ctx context.Context, input *mealplanning.ValidPreparationDatabaseCreationInput) (*mealplanning.ValidPreparation, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}
	logger := q.logger.WithValue(mealplanningkeys.ValidPreparationIDKey, input.ID)
	tracing.AttachToSpan(span, mealplanningkeys.ValidPreparationIDKey, input.ID)

	// create the valid preparation.
	if err := q.withEvent(ctx, logger, mealplanning.ValidPreparationCreatedServiceEventType, "", map[string]any{
		mealplanningkeys.ValidPreparationIDKey: input.ID,
	}, func(tx database.Tx) error {
		return q.generatedQuerier.CreateValidPreparation(ctx, tx, &generated.CreateValidPreparationParams{
			ID:                          input.ID,
			Name:                        input.Name,
			Description:                 input.Description,
			IconPath:                    input.IconPath,
			YieldsNothing:               input.YieldsNothing,
			RestrictToIngredients:       input.RestrictToIngredients,
			MinimumIngredientCount:      int32(input.MinIngredientCount),
			MaximumIngredientCount:      nullable.NullInt32FromUint16Pointer(input.MaxIngredientCount),
			MinimumInstrumentCount:      int32(input.MinInstrumentCount),
			MaximumInstrumentCount:      nullable.NullInt32FromUint16Pointer(input.MaxInstrumentCount),
			TemperatureRequired:         input.TemperatureRequired,
			TimeEstimateRequired:        input.TimeEstimateRequired,
			ConditionExpressionRequired: input.ConditionExpressionRequired,
			ConsumesVessel:              input.ConsumesVessel,
			OnlyForVessels:              input.OnlyForVessels,
			MinimumVesselCount:          int32(input.MinVesselCount),
			MaximumVesselCount:          nullable.NullInt32FromUint16Pointer(input.MaxVesselCount),
			PastTense:                   input.PastTense,
			Slug:                        input.Slug,
		})
	}); err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "performing valid preparation creation query")
	}

	x := &mealplanning.ValidPreparation{
		ID:                          input.ID,
		Name:                        input.Name,
		Description:                 input.Description,
		IconPath:                    input.IconPath,
		YieldsNothing:               input.YieldsNothing,
		RestrictToIngredients:       input.RestrictToIngredients,
		Slug:                        input.Slug,
		PastTense:                   input.PastTense,
		MinIngredientCount:          input.MinIngredientCount,
		MaxIngredientCount:          input.MaxIngredientCount,
		MinInstrumentCount:          input.MinInstrumentCount,
		MaxInstrumentCount:          input.MaxInstrumentCount,
		MinVesselCount:              input.MinVesselCount,
		MaxVesselCount:              input.MaxVesselCount,
		TemperatureRequired:         input.TemperatureRequired,
		TimeEstimateRequired:        input.TimeEstimateRequired,
		ConditionExpressionRequired: input.ConditionExpressionRequired,
		ConsumesVessel:              input.ConsumesVessel,
		OnlyForVessels:              input.OnlyForVessels,
		CreatedAt:                   q.CurrentTime(),
	}

	logger.Info("valid preparation created")

	return x, nil
}

// UpdateValidPreparation updates a particular valid preparation.
func (q *repository) UpdateValidPreparation(ctx context.Context, updated *mealplanning.ValidPreparation) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if updated == nil {
		return platformerrors.ErrNilInputParameter
	}
	logger := q.logger.WithValue(mealplanningkeys.ValidPreparationIDKey, updated.ID)
	tracing.AttachToSpan(span, mealplanningkeys.ValidPreparationIDKey, updated.ID)

	if err := q.withEvent(ctx, logger, mealplanning.ValidPreparationUpdatedServiceEventType, "", map[string]any{
		mealplanningkeys.ValidPreparationIDKey: updated.ID,
	}, func(tx database.Tx) error {
		_, updateErr := q.generatedQuerier.UpdateValidPreparation(ctx, tx, &generated.UpdateValidPreparationParams{
			Description:                 updated.Description,
			IconPath:                    updated.IconPath,
			ID:                          updated.ID,
			Name:                        updated.Name,
			PastTense:                   updated.PastTense,
			Slug:                        updated.Slug,
			MaximumIngredientCount:      nullable.NullInt32FromUint16Pointer(updated.MaxIngredientCount),
			MaximumInstrumentCount:      nullable.NullInt32FromUint16Pointer(updated.MaxInstrumentCount),
			MaximumVesselCount:          nullable.NullInt32FromUint16Pointer(updated.MaxVesselCount),
			MinimumVesselCount:          int32(updated.MinVesselCount),
			MinimumIngredientCount:      int32(updated.MinIngredientCount),
			MinimumInstrumentCount:      int32(updated.MinInstrumentCount),
			RestrictToIngredients:       updated.RestrictToIngredients,
			OnlyForVessels:              updated.OnlyForVessels,
			ConsumesVessel:              updated.ConsumesVessel,
			ConditionExpressionRequired: updated.ConditionExpressionRequired,
			TimeEstimateRequired:        updated.TimeEstimateRequired,
			TemperatureRequired:         updated.TemperatureRequired,
			YieldsNothing:               updated.YieldsNothing,
		})

		return updateErr
	}); err != nil {
		return observability.PrepareAndLogError(err, logger, span, "updating valid preparation")
	}

	logger.Info("valid preparation updated")

	return nil
}

// MarkValidPreparationsAsIndexed stamps last_indexed_at on the rows behind the documents an index has taken.
//
// It is the write half of search/sync's Stamper: the ids arrive already coalesced and ordered
// by the batching.Buffer the syncer stamps through, so this is one statement per flush rather
// than one per document. It is deliberately not guarded on archived_at — the syncer applies a
// vanished row as a delete and stamps nothing, and a row archived between apply and flush is
// harmless to stamp.
func (q *repository) MarkValidPreparationsAsIndexed(ctx context.Context, ids []string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if len(ids) == 0 {
		return nil
	}

	logger := q.logger.Clone().WithValue("id_count", len(ids))
	tracing.AttachToSpan(span, "id_count", len(ids))

	if _, err := q.generatedQuerier.MarkValidPreparationsAsIndexed(ctx, q.writeDB, ids); err != nil {
		return observability.PrepareAndLogError(err, logger, span, "marking valid preparations as indexed")
	}

	return nil
}

// ArchiveValidPreparation archives a valid preparation from the database by its ID.
func (q *repository) ArchiveValidPreparation(ctx context.Context, validPreparationID string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.ValidPreparationIDKey, validPreparationID})
	if err != nil {
		return err
	}

	return q.withEvent(ctx, logger, mealplanning.ValidPreparationArchivedServiceEventType, "", map[string]any{
		mealplanningkeys.ValidPreparationIDKey: validPreparationID,
	}, func(tx database.Tx) error {
		rowsAffected, archiveErr := q.generatedQuerier.ArchiveValidPreparation(ctx, tx, validPreparationID)
		if archiveErr != nil {
			return observability.PrepareAndLogError(archiveErr, logger, span, "updating valid preparation")
		}

		if rowsAffected == 0 {
			return sql.ErrNoRows
		}

		return nil
	})
}

// validPreparationFromRow maps a valid preparation row to its domain type. Every read that returns
// valid preparations by ID selects the same columns, so each of those queries' row types converts
// to generated.GetValidPreparationRow and comes through here.
func validPreparationFromRow(conversions *nullable.Conversions, result *generated.GetValidPreparationRow) *mealplanning.ValidPreparation {
	return &mealplanning.ValidPreparation{
		CreatedAt:                   result.CreatedAt,
		ArchivedAt:                  nullable.TimePointerFromNullTime(result.ArchivedAt),
		LastUpdatedAt:               nullable.TimePointerFromNullTime(result.LastUpdatedAt),
		IconPath:                    result.IconPath,
		PastTense:                   result.PastTense,
		ID:                          result.ID,
		Name:                        result.Name,
		Description:                 result.Description,
		Slug:                        result.Slug,
		MinIngredientCount:          uint16(result.MinimumIngredientCount),
		MaxIngredientCount:          conversions.Value(nullable.Uint16PointerFromNullInt32(result.MaximumIngredientCount)),
		MinInstrumentCount:          uint16(result.MinimumInstrumentCount),
		MaxInstrumentCount:          conversions.Value(nullable.Uint16PointerFromNullInt32(result.MaximumInstrumentCount)),
		MinVesselCount:              uint16(result.MinimumVesselCount),
		MaxVesselCount:              conversions.Value(nullable.Uint16PointerFromNullInt32(result.MaximumVesselCount)),
		RestrictToIngredients:       result.RestrictToIngredients,
		TemperatureRequired:         result.TemperatureRequired,
		TimeEstimateRequired:        result.TimeEstimateRequired,
		ConditionExpressionRequired: result.ConditionExpressionRequired,
		ConsumesVessel:              result.ConsumesVessel,
		OnlyForVessels:              result.OnlyForVessels,
		YieldsNothing:               result.YieldsNothing,
	}
}

// validPreparationFromListRow is validPreparationFromRow for the paginated reads, whose rows also
// carry the filtered and total counts and so convert to generated.GetValidPreparationsRow instead.
func validPreparationFromListRow(conversions *nullable.Conversions, result *generated.GetValidPreparationsRow) *mealplanning.ValidPreparation {
	return &mealplanning.ValidPreparation{
		CreatedAt:                   result.CreatedAt,
		MinIngredientCount:          uint16(result.MinimumIngredientCount),
		MaxIngredientCount:          conversions.Value(nullable.Uint16PointerFromNullInt32(result.MaximumIngredientCount)),
		MinInstrumentCount:          uint16(result.MinimumInstrumentCount),
		MaxInstrumentCount:          conversions.Value(nullable.Uint16PointerFromNullInt32(result.MaximumInstrumentCount)),
		MinVesselCount:              uint16(result.MinimumVesselCount),
		MaxVesselCount:              conversions.Value(nullable.Uint16PointerFromNullInt32(result.MaximumVesselCount)),
		ArchivedAt:                  nullable.TimePointerFromNullTime(result.ArchivedAt),
		LastUpdatedAt:               nullable.TimePointerFromNullTime(result.LastUpdatedAt),
		IconPath:                    result.IconPath,
		PastTense:                   result.PastTense,
		ID:                          result.ID,
		Name:                        result.Name,
		Description:                 result.Description,
		Slug:                        result.Slug,
		RestrictToIngredients:       result.RestrictToIngredients,
		TemperatureRequired:         result.TemperatureRequired,
		TimeEstimateRequired:        result.TimeEstimateRequired,
		ConditionExpressionRequired: result.ConditionExpressionRequired,
		ConsumesVessel:              result.ConsumesVessel,
		OnlyForVessels:              result.OnlyForVessels,
		YieldsNothing:               result.YieldsNothing,
	}
}

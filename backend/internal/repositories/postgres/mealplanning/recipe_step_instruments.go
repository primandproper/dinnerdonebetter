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
	"github.com/primandproper/primitives-go/v3/observability/tracing"
)

var (
	_ mealplanning.RecipeStepInstrumentDataManager = (*repository)(nil)
)

// RecipeStepInstrumentExists fetches whether a recipe step instrument exists from the database.
func (q *repository) RecipeStepInstrumentExists(ctx context.Context, recipeID, recipeStepID, recipeStepInstrumentID string) (exists bool, err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.RecipeIDKey, recipeID},
		idArg{mealplanningkeys.RecipeStepIDKey, recipeStepID},
		idArg{mealplanningkeys.RecipeStepInstrumentIDKey, recipeStepInstrumentID},
	)
	if err != nil {
		return false, err
	}

	result, err := q.generatedQuerier.CheckRecipeStepInstrumentExistence(ctx, q.readDB, &generated.CheckRecipeStepInstrumentExistenceParams{
		RecipeStepID:           recipeStepID,
		RecipeStepInstrumentID: recipeStepInstrumentID,
		RecipeID:               recipeID,
	})
	if err != nil {
		return false, observability.PrepareAndLogError(err, logger, span, "performing recipe step instrument existence check")
	}

	return result, nil
}

// GetRecipeStepInstrument fetches a recipe step instrument from the database.
func (q *repository) GetRecipeStepInstrument(ctx context.Context, recipeID, recipeStepID, recipeStepInstrumentID string) (*mealplanning.RecipeStepInstrument, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.RecipeIDKey, recipeID},
		idArg{mealplanningkeys.RecipeStepIDKey, recipeStepID},
		idArg{mealplanningkeys.RecipeStepInstrumentIDKey, recipeStepInstrumentID},
	)
	if err != nil {
		return nil, err
	}

	result, err := q.generatedQuerier.GetRecipeStepInstrument(ctx, q.readDB, &generated.GetRecipeStepInstrumentParams{
		RecipeStepID:           recipeStepID,
		RecipeStepInstrumentID: recipeStepInstrumentID,
		RecipeID:               recipeID,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "performing recipe step instrument get")
	}

	var conversions nullable.Conversions

	x := recipeStepInstrumentFromRow(&conversions, result)
	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return x, nil
}

// GetRecipeStepInstruments fetches a list of recipe step instruments from the database that meet a particular filter.
func (q *repository) GetRecipeStepInstruments(ctx context.Context, recipeID, recipeStepID string, filter *filtering.QueryFilter) (x *filtering.QueryFilteredResult[mealplanning.RecipeStepInstrument], err error) {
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

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.GetRecipeStepInstruments(ctx, q.readDB, &generated.GetRecipeStepInstrumentsParams{
		RecipeID:        recipeID,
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
		return nil, observability.PrepareAndLogError(err, logger, span, "executing recipe step instruments list retrieval query")
	}

	var conversions nullable.Conversions

	x = filtering.Drain(
		results,
		collecting(&conversions, recipeStepInstrumentFromListRow),
		func(result *generated.GetRecipeStepInstrumentsRow) (int64, int64) {
			return result.FilteredCount, result.TotalCount
		},
		func(rsi *mealplanning.RecipeStepInstrument) string { return rsi.ID },
		filter,
	)

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return x, nil
}

// getRecipeStepInstrumentsForRecipe fetches a list of recipe step instruments from the database that meet a particular filter.
func (q *repository) getRecipeStepInstrumentsForRecipe(ctx context.Context, recipeID string) ([]*mealplanning.RecipeStepInstrument, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.RecipeIDKey, recipeID})
	if err != nil {
		return nil, err
	}

	results, err := q.generatedQuerier.GetRecipeStepInstrumentsForRecipe(ctx, q.readDB, recipeID)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "performing recipe step instruments list retrieval")
	}

	recipeStepInstruments := []*mealplanning.RecipeStepInstrument{}
	var conversions nullable.Conversions

	for _, result := range results {
		recipeStepInstruments = append(recipeStepInstruments, recipeStepInstrumentFromRow(&conversions, (*generated.GetRecipeStepInstrumentRow)(result)))
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return recipeStepInstruments, nil
}

// CreateRecipeStepInstrument creates a recipe step instrument in the database.
func (q *repository) createRecipeStepInstrument(ctx context.Context, querier database.Tx, input *mealplanning.RecipeStepInstrumentDatabaseCreationInput) (*mealplanning.RecipeStepInstrument, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}

	tracing.AttachToSpan(span, mealplanningkeys.RecipeStepInstrumentIDKey, input.ID)
	logger := q.logger.WithValue(mealplanningkeys.RecipeStepIDKey, input.BelongsToRecipeStep).WithValue(mealplanningkeys.RecipeStepInstrumentIDKey, input.ID)

	maxQuantity, conversionErr := nullable.NullInt32FromUint32Pointer(input.MaxQuantity)
	if conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting recipe step instrument quantity")
	}

	// create the recipe step instrument.
	if err := q.generatedQuerier.CreateRecipeStepInstrument(ctx, querier, &generated.CreateRecipeStepInstrumentParams{
		ID:                  input.ID,
		Name:                input.Name,
		Notes:               input.Notes,
		BelongsToRecipeStep: input.BelongsToRecipeStep,
		InstrumentID:        nullable.NullStringFromStringPointer(input.InstrumentID),
		RecipeStepProductID: nullable.NullStringFromStringPointer(input.RecipeStepProductID),
		MaximumQuantity:     maxQuantity,
		PreferenceRank:      int32(input.PreferenceRank),
		Index:               int32(input.Index),
		OptionIndex:         int32(input.OptionIndex),
		MinimumQuantity:     int32(input.MinQuantity),
		Optional:            input.Optional,
		ScaleFactor:         nullable.StringFromFloat32(input.ScaleFactor),
	}); err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "performing recipe step instrument creation query")
	}

	x := &mealplanning.RecipeStepInstrument{
		ID:                  input.ID,
		Instrument:          nil,
		RecipeStepProductID: input.RecipeStepProductID,
		Name:                input.Name,
		Notes:               input.Notes,
		PreferenceRank:      input.PreferenceRank,
		BelongsToRecipeStep: input.BelongsToRecipeStep,
		Optional:            input.Optional,
		Index:               input.Index,
		OptionIndex:         input.OptionIndex,
		MinQuantity:         input.MinQuantity,
		MaxQuantity:         input.MaxQuantity,
		ScaleFactor:         input.ScaleFactor,
		CreatedAt:           q.CurrentTime(),
	}

	if input.InstrumentID != nil {
		x.Instrument = &mealplanning.ValidInstrument{ID: *input.InstrumentID}
	}

	logger.Info("recipe step instrument created")

	return x, nil
}

// CreateRecipeStepInstrument creates a recipe step instrument in the database.
func (q *repository) CreateRecipeStepInstrument(ctx context.Context, recipeID string, input *mealplanning.RecipeStepInstrumentDatabaseCreationInput) (*mealplanning.RecipeStepInstrument, error) {
	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}

	var created *mealplanning.RecipeStepInstrument

	// The write and its event share a transaction.
	if err := q.withEvent(ctx, q.logger, mealplanning.RecipeStepInstrumentCreatedServiceEventType, "", map[string]any{
		mealplanningkeys.RecipeIDKey:               recipeID,
		mealplanningkeys.RecipeStepIDKey:           input.BelongsToRecipeStep,
		mealplanningkeys.RecipeStepInstrumentIDKey: input.ID,
	}, func(tx database.Tx) error {
		var createErr error
		created, createErr = q.createRecipeStepInstrument(ctx, tx, input)

		return createErr
	}); err != nil {
		return nil, err
	}

	return created, nil
}

// UpdateRecipeStepInstrument updates a particular recipe step instrument.
func (q *repository) UpdateRecipeStepInstrument(ctx context.Context, recipeID string, updated *mealplanning.RecipeStepInstrument) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if updated == nil {
		return platformerrors.ErrNilInputParameter
	}
	logger := q.logger.WithValue(mealplanningkeys.RecipeStepInstrumentIDKey, updated.ID)
	tracing.AttachToSpan(span, mealplanningkeys.RecipeStepInstrumentIDKey, updated.ID)

	var instrumentID *string
	if updated.Instrument != nil {
		instrumentID = &updated.Instrument.ID
	}

	if err := q.withEvent(ctx, logger, mealplanning.RecipeStepInstrumentUpdatedServiceEventType, "", map[string]any{
		mealplanningkeys.RecipeIDKey:               recipeID,
		mealplanningkeys.RecipeStepIDKey:           updated.BelongsToRecipeStep,
		mealplanningkeys.RecipeStepInstrumentIDKey: updated.ID,
	}, func(tx database.Tx) error {
		maxQuantity, conversionErr := nullable.NullInt32FromUint32Pointer(updated.MaxQuantity)
		if conversionErr != nil {
			return conversionErr
		}

		_, updateErr := q.generatedQuerier.UpdateRecipeStepInstrument(ctx, tx, &generated.UpdateRecipeStepInstrumentParams{
			InstrumentID:        nullable.NullStringFromStringPointer(instrumentID),
			RecipeStepProductID: nullable.NullStringFromStringPointer(updated.RecipeStepProductID),
			Name:                updated.Name,
			Notes:               updated.Notes,
			PreferenceRank:      int32(updated.PreferenceRank),
			Optional:            updated.Optional,
			Index:               int32(updated.Index),
			OptionIndex:         int32(updated.OptionIndex),
			MinimumQuantity:     int32(updated.MinQuantity),
			MaximumQuantity:     maxQuantity,
			BelongsToRecipeStep: updated.BelongsToRecipeStep,
			ID:                  updated.ID,
			ScaleFactor:         nullable.StringFromFloat32(updated.ScaleFactor),
		})

		return updateErr
	}); err != nil {
		return observability.PrepareAndLogError(err, logger, span, "updating recipe step instrument")
	}

	logger.Info("recipe step instrument updated")

	return nil
}

// ArchiveRecipeStepInstrument archives a recipe step instrument from the database by its ID.
func (q *repository) ArchiveRecipeStepInstrument(ctx context.Context, recipeID, recipeStepID, recipeStepInstrumentID string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.RecipeStepIDKey, recipeStepID},
		idArg{mealplanningkeys.RecipeStepInstrumentIDKey, recipeStepInstrumentID},
	)
	if err != nil {
		return err
	}

	if err = q.withEvent(ctx, logger, mealplanning.RecipeStepInstrumentArchivedServiceEventType, "", map[string]any{
		mealplanningkeys.RecipeIDKey:               recipeID,
		mealplanningkeys.RecipeStepIDKey:           recipeStepID,
		mealplanningkeys.RecipeStepInstrumentIDKey: recipeStepInstrumentID,
	}, func(tx database.Tx) error {
		rowsAffected, archiveErr := q.generatedQuerier.ArchiveRecipeStepInstrument(ctx, tx, &generated.ArchiveRecipeStepInstrumentParams{
			BelongsToRecipeStep: recipeStepID,
			ID:                  recipeStepInstrumentID,
		})
		if archiveErr != nil {
			return observability.PrepareAndLogError(archiveErr, logger, span, "archiving recipe step instrument")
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

// recipeStepInstrumentFromRow maps a recipe step instrument row, and its instrument when the left
// join found one, to the domain type; a non-positive stored scale factor reads as 1. The single-
// instrument and per-recipe reads select the same columns, so their row types convert to
// generated.GetRecipeStepInstrumentRow.
func recipeStepInstrumentFromRow(conversions *nullable.Conversions, result *generated.GetRecipeStepInstrumentRow) *mealplanning.RecipeStepInstrument {
	scaleFactor := conversions.Value(nullable.Float32FromString(result.ScaleFactor))
	if scaleFactor <= 0 {
		scaleFactor = 1.0
	}
	recipeStepInstrument := &mealplanning.RecipeStepInstrument{
		CreatedAt:           result.CreatedAt,
		Instrument:          nil,
		LastUpdatedAt:       nullable.TimePointerFromNullTime(result.LastUpdatedAt),
		RecipeStepProductID: nullable.StringPointerFromNullString(result.RecipeStepProductID),
		ArchivedAt:          nullable.TimePointerFromNullTime(result.ArchivedAt),
		MinQuantity:         uint32(result.MinimumQuantity),
		MaxQuantity:         conversions.Value(nullable.Uint32PointerFromNullInt32(result.MaximumQuantity)),
		Notes:               result.Notes,
		Name:                result.Name,
		BelongsToRecipeStep: result.BelongsToRecipeStep,
		ID:                  result.ID,
		Index:               uint16(result.Index),
		OptionIndex:         uint16(result.OptionIndex),
		PreferenceRank:      uint8(result.PreferenceRank),
		Optional:            result.Optional,
		ScaleFactor:         scaleFactor,
	}

	if result.ValidInstrumentID.Valid {
		recipeStepInstrument.Instrument = &mealplanning.ValidInstrument{
			CreatedAt:                      result.ValidInstrumentCreatedAt.Time,
			LastUpdatedAt:                  nullable.TimePointerFromNullTime(result.ValidInstrumentLastUpdatedAt),
			ArchivedAt:                     nullable.TimePointerFromNullTime(result.ValidInstrumentArchivedAt),
			IconPath:                       result.ValidInstrumentIconPath.String,
			ID:                             result.ValidInstrumentID.String,
			Name:                           result.ValidInstrumentName.String,
			PluralName:                     result.ValidInstrumentPluralName.String,
			Description:                    result.ValidInstrumentDescription.String,
			Slug:                           result.ValidInstrumentSlug.String,
			DisplayInSummaryLists:          result.ValidInstrumentDisplayInSummaryLists.Bool,
			IncludeInGeneratedInstructions: result.ValidInstrumentIncludeInGeneratedInstructions.Bool,
			UsableForStorage:               result.ValidInstrumentUsableForStorage.Bool,
		}
	}

	return recipeStepInstrument
}

// recipeStepInstrumentFromListRow is recipeStepInstrumentFromRow for the paginated read, whose row
// also carries the filtered and total counts.
func recipeStepInstrumentFromListRow(conversions *nullable.Conversions, result *generated.GetRecipeStepInstrumentsRow) *mealplanning.RecipeStepInstrument {
	scaleFactor := conversions.Value(nullable.Float32FromString(result.ScaleFactor))
	if scaleFactor <= 0 {
		scaleFactor = 1.0
	}
	recipeStepInstrument := &mealplanning.RecipeStepInstrument{
		CreatedAt:           result.CreatedAt,
		Instrument:          nil,
		LastUpdatedAt:       nullable.TimePointerFromNullTime(result.LastUpdatedAt),
		RecipeStepProductID: nullable.StringPointerFromNullString(result.RecipeStepProductID),
		ArchivedAt:          nullable.TimePointerFromNullTime(result.ArchivedAt),
		MinQuantity:         uint32(result.MinimumQuantity),
		MaxQuantity:         conversions.Value(nullable.Uint32PointerFromNullInt32(result.MaximumQuantity)),
		Notes:               result.Notes,
		Name:                result.Name,
		BelongsToRecipeStep: result.BelongsToRecipeStep,
		ID:                  result.ID,
		Index:               uint16(result.Index),
		OptionIndex:         uint16(result.OptionIndex),
		PreferenceRank:      uint8(result.PreferenceRank),
		Optional:            result.Optional,
		ScaleFactor:         scaleFactor,
	}

	if result.ValidInstrumentID.Valid {
		recipeStepInstrument.Instrument = &mealplanning.ValidInstrument{
			CreatedAt:                      result.ValidInstrumentCreatedAt.Time,
			LastUpdatedAt:                  nullable.TimePointerFromNullTime(result.ValidInstrumentLastUpdatedAt),
			ArchivedAt:                     nullable.TimePointerFromNullTime(result.ValidInstrumentArchivedAt),
			IconPath:                       result.ValidInstrumentIconPath.String,
			ID:                             result.ValidInstrumentID.String,
			Name:                           result.ValidInstrumentName.String,
			PluralName:                     result.ValidInstrumentPluralName.String,
			Description:                    result.ValidInstrumentDescription.String,
			Slug:                           result.ValidInstrumentSlug.String,
			DisplayInSummaryLists:          result.ValidInstrumentDisplayInSummaryLists.Bool,
			IncludeInGeneratedInstructions: result.ValidInstrumentIncludeInGeneratedInstructions.Bool,
			UsableForStorage:               result.ValidInstrumentUsableForStorage.Bool,
		}
	}

	return recipeStepInstrument
}

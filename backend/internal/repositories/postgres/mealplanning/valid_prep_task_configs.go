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
	_ mealplanning.ValidPrepTaskConfigDataManager = (*repository)(nil)
)

// ValidPrepTaskConfigExists fetches whether a valid prep task config exists from the database.
func (q *repository) ValidPrepTaskConfigExists(ctx context.Context, validPrepTaskConfigID string) (exists bool, err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.ValidPrepTaskConfigIDKey, validPrepTaskConfigID})
	if err != nil {
		return false, err
	}

	result, err := q.generatedQuerier.CheckValidPrepTaskConfigExistence(ctx, q.readDB, validPrepTaskConfigID)
	if err != nil {
		return false, observability.PrepareAndLogError(err, logger, span, "performing valid prep task config existence check")
	}

	return result, nil
}

// GetValidPrepTaskConfig fetches a valid prep task config from the database.
func (q *repository) GetValidPrepTaskConfig(ctx context.Context, validPrepTaskConfigID string) (*mealplanning.ValidPrepTaskConfig, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.ValidPrepTaskConfigIDKey, validPrepTaskConfigID})
	if err != nil {
		return nil, err
	}

	result, err := q.generatedQuerier.GetValidPrepTaskConfig(ctx, q.readDB, validPrepTaskConfigID)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "performing valid prep task config retrieval")
	}

	var conversions nullable.Conversions

	x := validPrepTaskConfigFromRow(&conversions, result)
	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return x, nil
}

// GetValidPrepTaskConfigs fetches a list of valid prep task configs from the database that meet a particular filter.
func (q *repository) GetValidPrepTaskConfigs(ctx context.Context, filter *filtering.QueryFilter) (x *filtering.QueryFilteredResult[mealplanning.ValidPrepTaskConfig], err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	filter, logger = filtering.Observe(ctx, logger, filter)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.GetValidPrepTaskConfigs(ctx, q.readDB, &generated.GetValidPrepTaskConfigsParams{
		CreatedBefore:   filterArgs.CreatedBefore,
		CreatedAfter:    filterArgs.CreatedAfter,
		UpdatedBefore:   filterArgs.UpdatedBefore,
		UpdatedAfter:    filterArgs.UpdatedAfter,
		PageCursor:      filterArgs.Cursor,
		ResultLimit:     filterArgs.ResultLimit,
		IncludeArchived: filterArgs.IncludeArchived,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing valid prep task configs list retrieval query")
	}

	var conversions nullable.Conversions

	x = filtering.Drain(
		results,
		collecting(&conversions, validPrepTaskConfigFromListRow),
		func(result *generated.GetValidPrepTaskConfigsRow) (int64, int64) {
			return result.FilteredCount, result.TotalCount
		},
		func(vptc *mealplanning.ValidPrepTaskConfig) string { return vptc.ID },
		filter,
	)

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return x, nil
}

// GetValidPrepTaskConfigsForPreparation fetches a list of valid prep task configs from the database for a particular preparation.
func (q *repository) GetValidPrepTaskConfigsForPreparation(ctx context.Context, preparationID string, filter *filtering.QueryFilter) (x *filtering.QueryFilteredResult[mealplanning.ValidPrepTaskConfig], err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.ValidPreparationIDKey, preparationID})
	if err != nil {
		return nil, err
	}

	filter, logger = filtering.Observe(ctx, logger, filter)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.GetValidPrepTaskConfigsForPreparation(ctx, q.readDB, &generated.GetValidPrepTaskConfigsForPreparationParams{
		ID:              preparationID,
		CreatedBefore:   filterArgs.CreatedBefore,
		CreatedAfter:    filterArgs.CreatedAfter,
		UpdatedBefore:   filterArgs.UpdatedBefore,
		UpdatedAfter:    filterArgs.UpdatedAfter,
		PageCursor:      filterArgs.Cursor,
		ResultLimit:     filterArgs.ResultLimit,
		IncludeArchived: filterArgs.IncludeArchived,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing valid prep task configs for preparation list retrieval query")
	}

	var conversions nullable.Conversions

	x = filtering.Drain(
		results,
		func(result *generated.GetValidPrepTaskConfigsForPreparationRow) *mealplanning.ValidPrepTaskConfig {
			return validPrepTaskConfigFromListRow(&conversions, (*generated.GetValidPrepTaskConfigsRow)(result))
		},
		func(result *generated.GetValidPrepTaskConfigsForPreparationRow) (int64, int64) {
			return result.FilteredCount, result.TotalCount
		},
		func(vptc *mealplanning.ValidPrepTaskConfig) string { return vptc.ID },
		filter,
	)

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return x, nil
}

// GetValidPrepTaskConfigsForIngredient fetches a list of valid prep task configs from the database for a particular ingredient.
func (q *repository) GetValidPrepTaskConfigsForIngredient(ctx context.Context, ingredientID string, filter *filtering.QueryFilter) (x *filtering.QueryFilteredResult[mealplanning.ValidPrepTaskConfig], err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.ValidIngredientIDKey, ingredientID})
	if err != nil {
		return nil, err
	}

	filter, logger = filtering.Observe(ctx, logger, filter)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.GetValidPrepTaskConfigsForIngredient(ctx, q.readDB, &generated.GetValidPrepTaskConfigsForIngredientParams{
		ID:              ingredientID,
		CreatedBefore:   filterArgs.CreatedBefore,
		CreatedAfter:    filterArgs.CreatedAfter,
		UpdatedBefore:   filterArgs.UpdatedBefore,
		UpdatedAfter:    filterArgs.UpdatedAfter,
		PageCursor:      filterArgs.Cursor,
		ResultLimit:     filterArgs.ResultLimit,
		IncludeArchived: filterArgs.IncludeArchived,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing valid prep task configs for ingredient list retrieval query")
	}

	var conversions nullable.Conversions

	x = filtering.Drain(
		results,
		func(result *generated.GetValidPrepTaskConfigsForIngredientRow) *mealplanning.ValidPrepTaskConfig {
			return validPrepTaskConfigFromListRow(&conversions, (*generated.GetValidPrepTaskConfigsRow)(result))
		},
		func(result *generated.GetValidPrepTaskConfigsForIngredientRow) (int64, int64) {
			return result.FilteredCount, result.TotalCount
		},
		func(vptc *mealplanning.ValidPrepTaskConfig) string { return vptc.ID },
		filter,
	)

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return x, nil
}

// GetValidPrepTaskConfigsForIngredientAndPreparation fetches a list of valid prep task configs from the database for a particular ingredient and preparation.
func (q *repository) GetValidPrepTaskConfigsForIngredientAndPreparation(ctx context.Context, ingredientID, preparationID string, filter *filtering.QueryFilter) (x *filtering.QueryFilteredResult[mealplanning.ValidPrepTaskConfig], err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.ValidIngredientIDKey, ingredientID},
		idArg{mealplanningkeys.ValidPreparationIDKey, preparationID},
	)
	if err != nil {
		return nil, err
	}

	filter, logger = filtering.Observe(ctx, logger, filter)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.GetValidPrepTaskConfigsForIngredientAndPreparation(ctx, q.readDB, &generated.GetValidPrepTaskConfigsForIngredientAndPreparationParams{
		ValidIngredientID:  ingredientID,
		ValidPreparationID: preparationID,
		CreatedBefore:      filterArgs.CreatedBefore,
		CreatedAfter:       filterArgs.CreatedAfter,
		UpdatedBefore:      filterArgs.UpdatedBefore,
		UpdatedAfter:       filterArgs.UpdatedAfter,
		PageCursor:         filterArgs.Cursor,
		ResultLimit:        filterArgs.ResultLimit,
		IncludeArchived:    filterArgs.IncludeArchived,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing valid prep task configs for ingredient and preparation list retrieval query")
	}

	var conversions nullable.Conversions

	x = filtering.Drain(
		results,
		func(result *generated.GetValidPrepTaskConfigsForIngredientAndPreparationRow) *mealplanning.ValidPrepTaskConfig {
			return validPrepTaskConfigFromListRow(&conversions, (*generated.GetValidPrepTaskConfigsRow)(result))
		},
		func(result *generated.GetValidPrepTaskConfigsForIngredientAndPreparationRow) (int64, int64) {
			return result.FilteredCount, result.TotalCount
		},
		func(vptc *mealplanning.ValidPrepTaskConfig) string { return vptc.ID },
		filter,
	)

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return x, nil
}

// CreateValidPrepTaskConfig creates a valid prep task config in the database.
func (q *repository) CreateValidPrepTaskConfig(ctx context.Context, input *mealplanning.ValidPrepTaskConfigDatabaseCreationInput) (*mealplanning.ValidPrepTaskConfig, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}
	tracing.AttachToSpan(span, mealplanningkeys.ValidPrepTaskConfigIDKey, input.ID)
	logger := q.logger.WithValue(mealplanningkeys.ValidPrepTaskConfigIDKey, input.ID)

	// create the valid prep task config.
	if err := q.withEvent(ctx, logger, mealplanning.ValidPrepTaskConfigCreatedServiceEventType, "", map[string]any{
		mealplanningkeys.ValidPrepTaskConfigIDKey: input.ID,
	}, func(tx database.Tx) error {
		maxStorageDuration, conversionErr := nullable.NullInt32FromUint32Pointer(input.MaxStorageDurationInSeconds)
		if conversionErr != nil {
			return conversionErr
		}

		return q.generatedQuerier.CreateValidPrepTaskConfig(ctx, tx, &generated.CreateValidPrepTaskConfigParams{
			ID:                                 input.ID,
			ValidIngredientID:                  input.ValidIngredientID,
			ValidPreparationID:                 input.ValidPreparationID,
			MinimumStorageDurationInSeconds:    int32(input.MinStorageDurationInSeconds),
			MaximumStorageDurationInSeconds:    maxStorageDuration,
			StorageContainerType:               generated.StorageContainerType(input.StorageType),
			MinimumStorageTemperatureInCelsius: nullable.NullStringFromFloat32Pointer(input.MinStorageTemperatureInCelsius),
			MaximumStorageTemperatureInCelsius: nullable.NullStringFromFloat32Pointer(input.MaxStorageTemperatureInCelsius),
			StorageInstructions:                input.StorageInstructions,
			Notes:                              input.Notes,
			Source:                             input.Source,
		})
	}); err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "performing valid prep task config creation query")
	}

	x := &mealplanning.ValidPrepTaskConfig{
		ID:                             input.ID,
		MinStorageDurationInSeconds:    input.MinStorageDurationInSeconds,
		MaxStorageDurationInSeconds:    input.MaxStorageDurationInSeconds,
		MinStorageTemperatureInCelsius: input.MinStorageTemperatureInCelsius,
		MaxStorageTemperatureInCelsius: input.MaxStorageTemperatureInCelsius,
		StorageType:                    input.StorageType,
		StorageInstructions:            input.StorageInstructions,
		Notes:                          input.Notes,
		Source:                         input.Source,
		Preparation:                    mealplanning.ValidPreparation{ID: input.ValidPreparationID},
		Ingredient:                     mealplanning.ValidIngredient{ID: input.ValidIngredientID},
		CreatedAt:                      q.CurrentTime(),
	}

	preparation, err := q.GetValidPreparation(ctx, input.ValidPreparationID)
	if err != nil {
		// basically impossible for this to happen and not error out earlier
		return nil, observability.PrepareAndLogError(err, logger, span, "fetching valid preparation for valid prep task config")
	}
	if preparation != nil {
		x.Preparation = *preparation
	}

	ingredient, err := q.GetValidIngredient(ctx, input.ValidIngredientID)
	if err != nil {
		// basically impossible for this to happen and not error out earlier
		return nil, observability.PrepareAndLogError(err, logger, span, "fetching valid ingredient for valid prep task config")
	}
	if ingredient != nil {
		x.Ingredient = *ingredient
	}

	return x, nil
}

// UpdateValidPrepTaskConfig updates a particular valid prep task config.
func (q *repository) UpdateValidPrepTaskConfig(ctx context.Context, updated *mealplanning.ValidPrepTaskConfig) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if updated == nil {
		return platformerrors.ErrNilInputParameter
	}
	logger := q.logger.WithValue(mealplanningkeys.ValidPrepTaskConfigIDKey, updated.ID)
	tracing.AttachToSpan(span, mealplanningkeys.ValidPrepTaskConfigIDKey, updated.ID)

	if err := q.withEvent(ctx, logger, mealplanning.ValidPrepTaskConfigUpdatedServiceEventType, "", map[string]any{
		mealplanningkeys.ValidPrepTaskConfigIDKey: updated.ID,
	}, func(tx database.Tx) error {
		maxStorageDuration, conversionErr := nullable.NullInt32FromUint32Pointer(updated.MaxStorageDurationInSeconds)
		if conversionErr != nil {
			return conversionErr
		}

		_, updateErr := q.generatedQuerier.UpdateValidPrepTaskConfig(ctx, tx, &generated.UpdateValidPrepTaskConfigParams{
			ValidIngredientID:                  updated.Ingredient.ID,
			ValidPreparationID:                 updated.Preparation.ID,
			MinimumStorageDurationInSeconds:    int32(updated.MinStorageDurationInSeconds),
			MaximumStorageDurationInSeconds:    maxStorageDuration,
			StorageContainerType:               generated.StorageContainerType(updated.StorageType),
			MinimumStorageTemperatureInCelsius: nullable.NullStringFromFloat32Pointer(updated.MinStorageTemperatureInCelsius),
			MaximumStorageTemperatureInCelsius: nullable.NullStringFromFloat32Pointer(updated.MaxStorageTemperatureInCelsius),
			StorageInstructions:                updated.StorageInstructions,
			Notes:                              updated.Notes,
			Source:                             updated.Source,
			ID:                                 updated.ID,
		})

		return updateErr
	}); err != nil {
		return observability.PrepareAndLogError(err, logger, span, "updating valid prep task config")
	}

	logger.Info("valid prep task config updated")

	return nil
}

// ArchiveValidPrepTaskConfig archives a valid prep task config from the database by its ID.
func (q *repository) ArchiveValidPrepTaskConfig(ctx context.Context, validPrepTaskConfigID string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.ValidPrepTaskConfigIDKey, validPrepTaskConfigID})
	if err != nil {
		return err
	}

	return q.withEvent(ctx, logger, mealplanning.ValidPrepTaskConfigArchivedServiceEventType, "", map[string]any{
		mealplanningkeys.ValidPrepTaskConfigIDKey: validPrepTaskConfigID,
	}, func(tx database.Tx) error {
		rowsAffected, archiveErr := q.generatedQuerier.ArchiveValidPrepTaskConfig(ctx, tx, validPrepTaskConfigID)
		if archiveErr != nil {
			return observability.PrepareAndLogError(archiveErr, logger, span, "archiving valid prep task config")
		}

		if rowsAffected == 0 {
			return sql.ErrNoRows
		}

		return nil
	})
}

// validPrepTaskConfigFromRow maps the single valid prep task config read, with its joined ingredient
// and preparation, to its domain type.
func validPrepTaskConfigFromRow(conversions *nullable.Conversions, result *generated.GetValidPrepTaskConfigRow) *mealplanning.ValidPrepTaskConfig {
	return &mealplanning.ValidPrepTaskConfig{
		CreatedAt:                      result.ValidPrepTaskConfigCreatedAt,
		LastUpdatedAt:                  nullable.TimePointerFromNullTime(result.ValidPrepTaskConfigLastUpdatedAt),
		ArchivedAt:                     nullable.TimePointerFromNullTime(result.ValidPrepTaskConfigArchivedAt),
		MinStorageDurationInSeconds:    uint32(result.ValidPrepTaskConfigMinimumStorageDurationInSeconds),
		MaxStorageDurationInSeconds:    conversions.Value(nullable.Uint32PointerFromNullInt32(result.ValidPrepTaskConfigMaximumStorageDurationInSeconds)),
		MinStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidPrepTaskConfigMinimumStorageTemperatureInCelsius)),
		MaxStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidPrepTaskConfigMaximumStorageTemperatureInCelsius)),
		ID:                             result.ValidPrepTaskConfigID,
		StorageType:                    string(result.ValidPrepTaskConfigStorageContainerType),
		StorageInstructions:            result.ValidPrepTaskConfigStorageInstructions,
		Notes:                          result.ValidPrepTaskConfigNotes,
		Source:                         result.ValidPrepTaskConfigSource,
		Ingredient: mealplanning.ValidIngredient{
			CreatedAt:                      result.ValidIngredientCreatedAt,
			LastUpdatedAt:                  nullable.TimePointerFromNullTime(result.ValidIngredientLastUpdatedAt),
			ArchivedAt:                     nullable.TimePointerFromNullTime(result.ValidIngredientArchivedAt),
			MinStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidIngredientMinimumIdealStorageTemperatureInCelsius)),
			MaxStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidIngredientMaximumIdealStorageTemperatureInCelsius)),
			IconPath:                       result.ValidIngredientIconPath,
			Warning:                        result.ValidIngredientWarning,
			PluralName:                     result.ValidIngredientPluralName,
			StorageInstructions:            result.ValidIngredientStorageInstructions,
			Name:                           result.ValidIngredientName,
			ID:                             result.ValidIngredientID,
			Description:                    result.ValidIngredientDescription,
			Slug:                           result.ValidIngredientSlug,
			ShoppingSuggestions:            result.ValidIngredientShoppingSuggestions,
			ContainsShellfish:              result.ValidIngredientContainsShellfish,
			IsLiquid:                       nullable.BoolFromNullBool(result.ValidIngredientIsLiquid),
			ContainsPeanut:                 result.ValidIngredientContainsPeanut,
			ContainsTreeNut:                result.ValidIngredientContainsTreeNut,
			ContainsEgg:                    result.ValidIngredientContainsEgg,
			ContainsWheat:                  result.ValidIngredientContainsWheat,
			ContainsSoy:                    result.ValidIngredientContainsSoy,
			AnimalDerived:                  result.ValidIngredientAnimalDerived,
			RestrictToPreparations:         result.ValidIngredientRestrictToPreparations,
			ContaminatesEquipment:          result.ValidIngredientContaminatesEquipment,
			ContainsSesame:                 result.ValidIngredientContainsSesame,
			ContainsFish:                   result.ValidIngredientContainsFish,
			ContainsGluten:                 result.ValidIngredientContainsGluten,
			ContainsDairy:                  result.ValidIngredientContainsDairy,
			ContainsAlcohol:                result.ValidIngredientContainsAlcohol,
			AnimalFlesh:                    result.ValidIngredientAnimalFlesh,
			IsStarch:                       result.ValidIngredientIsStarch,
			IsProtein:                      result.ValidIngredientIsProtein,
			IsGrain:                        result.ValidIngredientIsGrain,
			IsFruit:                        result.ValidIngredientIsFruit,
			IsSalt:                         result.ValidIngredientIsSalt,
			IsFat:                          result.ValidIngredientIsFat,
			IsAcid:                         result.ValidIngredientIsAcid,
			IsHeat:                         result.ValidIngredientIsHeat,
		},
		Preparation: mealplanning.ValidPreparation{
			CreatedAt:                   result.ValidPreparationCreatedAt,
			MinInstrumentCount:          uint16(result.ValidPreparationMinimumInstrumentCount),
			MaxInstrumentCount:          conversions.Value(nullable.Uint16PointerFromNullInt32(result.ValidPreparationMaximumInstrumentCount)),
			MinIngredientCount:          uint16(result.ValidPreparationMinimumIngredientCount),
			MaxIngredientCount:          conversions.Value(nullable.Uint16PointerFromNullInt32(result.ValidPreparationMaximumIngredientCount)),
			MinVesselCount:              uint16(result.ValidPreparationMinimumVesselCount),
			MaxVesselCount:              conversions.Value(nullable.Uint16PointerFromNullInt32(result.ValidPreparationMaximumVesselCount)),
			ArchivedAt:                  nullable.TimePointerFromNullTime(result.ValidPreparationArchivedAt),
			LastUpdatedAt:               nullable.TimePointerFromNullTime(result.ValidPreparationLastUpdatedAt),
			IconPath:                    result.ValidPreparationIconPath,
			PastTense:                   result.ValidPreparationPastTense,
			ID:                          result.ValidPreparationID,
			Name:                        result.ValidPreparationName,
			Description:                 result.ValidPreparationDescription,
			Slug:                        result.ValidPreparationSlug,
			RestrictToIngredients:       result.ValidPreparationRestrictToIngredients,
			TemperatureRequired:         result.ValidPreparationTemperatureRequired,
			TimeEstimateRequired:        result.ValidPreparationTimeEstimateRequired,
			ConditionExpressionRequired: result.ValidPreparationConditionExpressionRequired,
			ConsumesVessel:              result.ValidPreparationConsumesVessel,
			OnlyForVessels:              result.ValidPreparationOnlyForVessels,
			YieldsNothing:               result.ValidPreparationYieldsNothing,
		},
	}
}

// validPrepTaskConfigFromListRow is validPrepTaskConfigFromRow for the paginated reads. Their rows
// select the same columns plus the filtered and total counts, so each converts to
// generated.GetValidPrepTaskConfigsRow and comes through here.
func validPrepTaskConfigFromListRow(conversions *nullable.Conversions, result *generated.GetValidPrepTaskConfigsRow) *mealplanning.ValidPrepTaskConfig {
	return &mealplanning.ValidPrepTaskConfig{
		CreatedAt:                      result.ValidPrepTaskConfigCreatedAt,
		LastUpdatedAt:                  nullable.TimePointerFromNullTime(result.ValidPrepTaskConfigLastUpdatedAt),
		ArchivedAt:                     nullable.TimePointerFromNullTime(result.ValidPrepTaskConfigArchivedAt),
		MinStorageDurationInSeconds:    uint32(result.ValidPrepTaskConfigMinimumStorageDurationInSeconds),
		MaxStorageDurationInSeconds:    conversions.Value(nullable.Uint32PointerFromNullInt32(result.ValidPrepTaskConfigMaximumStorageDurationInSeconds)),
		MinStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidPrepTaskConfigMinimumStorageTemperatureInCelsius)),
		MaxStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidPrepTaskConfigMaximumStorageTemperatureInCelsius)),
		ID:                             result.ValidPrepTaskConfigID,
		StorageType:                    string(result.ValidPrepTaskConfigStorageContainerType),
		StorageInstructions:            result.ValidPrepTaskConfigStorageInstructions,
		Notes:                          result.ValidPrepTaskConfigNotes,
		Source:                         result.ValidPrepTaskConfigSource,
		Ingredient: mealplanning.ValidIngredient{
			CreatedAt:                      result.ValidIngredientCreatedAt,
			LastUpdatedAt:                  nullable.TimePointerFromNullTime(result.ValidIngredientLastUpdatedAt),
			ArchivedAt:                     nullable.TimePointerFromNullTime(result.ValidIngredientArchivedAt),
			MinStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidIngredientMinimumIdealStorageTemperatureInCelsius)),
			MaxStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidIngredientMaximumIdealStorageTemperatureInCelsius)),
			IconPath:                       result.ValidIngredientIconPath,
			Warning:                        result.ValidIngredientWarning,
			PluralName:                     result.ValidIngredientPluralName,
			StorageInstructions:            result.ValidIngredientStorageInstructions,
			Name:                           result.ValidIngredientName,
			ID:                             result.ValidIngredientID,
			Description:                    result.ValidIngredientDescription,
			Slug:                           result.ValidIngredientSlug,
			ShoppingSuggestions:            result.ValidIngredientShoppingSuggestions,
			ContainsShellfish:              result.ValidIngredientContainsShellfish,
			IsLiquid:                       nullable.BoolFromNullBool(result.ValidIngredientIsLiquid),
			ContainsPeanut:                 result.ValidIngredientContainsPeanut,
			ContainsTreeNut:                result.ValidIngredientContainsTreeNut,
			ContainsEgg:                    result.ValidIngredientContainsEgg,
			ContainsWheat:                  result.ValidIngredientContainsWheat,
			ContainsSoy:                    result.ValidIngredientContainsSoy,
			AnimalDerived:                  result.ValidIngredientAnimalDerived,
			RestrictToPreparations:         result.ValidIngredientRestrictToPreparations,
			ContaminatesEquipment:          result.ValidIngredientContaminatesEquipment,
			ContainsSesame:                 result.ValidIngredientContainsSesame,
			ContainsFish:                   result.ValidIngredientContainsFish,
			ContainsGluten:                 result.ValidIngredientContainsGluten,
			ContainsDairy:                  result.ValidIngredientContainsDairy,
			ContainsAlcohol:                result.ValidIngredientContainsAlcohol,
			AnimalFlesh:                    result.ValidIngredientAnimalFlesh,
			IsStarch:                       result.ValidIngredientIsStarch,
			IsProtein:                      result.ValidIngredientIsProtein,
			IsGrain:                        result.ValidIngredientIsGrain,
			IsFruit:                        result.ValidIngredientIsFruit,
			IsSalt:                         result.ValidIngredientIsSalt,
			IsFat:                          result.ValidIngredientIsFat,
			IsAcid:                         result.ValidIngredientIsAcid,
			IsHeat:                         result.ValidIngredientIsHeat,
		},
		Preparation: mealplanning.ValidPreparation{
			CreatedAt:                   result.ValidPreparationCreatedAt,
			MinInstrumentCount:          uint16(result.ValidPreparationMinimumInstrumentCount),
			MaxInstrumentCount:          conversions.Value(nullable.Uint16PointerFromNullInt32(result.ValidPreparationMaximumInstrumentCount)),
			MinIngredientCount:          uint16(result.ValidPreparationMinimumIngredientCount),
			MaxIngredientCount:          conversions.Value(nullable.Uint16PointerFromNullInt32(result.ValidPreparationMaximumIngredientCount)),
			MinVesselCount:              uint16(result.ValidPreparationMinimumVesselCount),
			MaxVesselCount:              conversions.Value(nullable.Uint16PointerFromNullInt32(result.ValidPreparationMaximumVesselCount)),
			ArchivedAt:                  nullable.TimePointerFromNullTime(result.ValidPreparationArchivedAt),
			LastUpdatedAt:               nullable.TimePointerFromNullTime(result.ValidPreparationLastUpdatedAt),
			IconPath:                    result.ValidPreparationIconPath,
			PastTense:                   result.ValidPreparationPastTense,
			ID:                          result.ValidPreparationID,
			Name:                        result.ValidPreparationName,
			Description:                 result.ValidPreparationDescription,
			Slug:                        result.ValidPreparationSlug,
			RestrictToIngredients:       result.ValidPreparationRestrictToIngredients,
			TemperatureRequired:         result.ValidPreparationTemperatureRequired,
			TimeEstimateRequired:        result.ValidPreparationTimeEstimateRequired,
			ConditionExpressionRequired: result.ValidPreparationConditionExpressionRequired,
			ConsumesVessel:              result.ValidPreparationConsumesVessel,
			OnlyForVessels:              result.ValidPreparationOnlyForVessels,
			YieldsNothing:               result.ValidPreparationYieldsNothing,
		},
	}
}

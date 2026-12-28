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
	_ mealplanning.RecipeStepIngredientDataManager = (*repository)(nil)
)

// RecipeStepIngredientExists fetches whether a recipe step ingredient exists from the database.
func (q *repository) RecipeStepIngredientExists(ctx context.Context, recipeID, recipeStepID, recipeStepIngredientID string) (exists bool, err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.RecipeIDKey, recipeID},
		idArg{mealplanningkeys.RecipeStepIDKey, recipeStepID},
		idArg{mealplanningkeys.RecipeStepIngredientIDKey, recipeStepIngredientID},
	)
	if err != nil {
		return false, err
	}

	result, err := q.generatedQuerier.CheckRecipeStepIngredientExistence(ctx, q.readDB, &generated.CheckRecipeStepIngredientExistenceParams{
		RecipeStepID:           recipeStepID,
		RecipeStepIngredientID: recipeStepIngredientID,
		RecipeID:               recipeID,
	})
	if err != nil {
		return false, observability.PrepareAndLogError(err, logger, span, "performing recipe step ingredient existence check")
	}

	return result, nil
}

// GetRecipeStepIngredient fetches a recipe step ingredient from the database.
func (q *repository) GetRecipeStepIngredient(ctx context.Context, recipeID, recipeStepID, recipeStepIngredientID string) (*mealplanning.RecipeStepIngredient, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.RecipeIDKey, recipeID},
		idArg{mealplanningkeys.RecipeStepIDKey, recipeStepID},
		idArg{mealplanningkeys.RecipeStepIngredientIDKey, recipeStepIngredientID},
	)
	if err != nil {
		return nil, err
	}

	result, err := q.generatedQuerier.GetRecipeStepIngredient(ctx, q.readDB, &generated.GetRecipeStepIngredientParams{
		RecipeStepID:           recipeStepID,
		RecipeStepIngredientID: recipeStepIngredientID,
		RecipeID:               recipeID,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "getting recipe step ingredient")
	}

	var conversions nullable.Conversions

	recipeStepIngredient := recipeStepIngredientFromRow(&conversions, result)

	if result.ValidIngredientID.Valid && result.ValidIngredientID.String != "" {
		recipeStepIngredient.Ingredient = recipeStepIngredientIngredientFromRow(&conversions, result)
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return recipeStepIngredient, nil
}

// getRecipeStepIngredientsForRecipe fetches a list of recipe step ingredients from the database that meet a particular filter.
func (q *repository) getRecipeStepIngredientsForRecipe(ctx context.Context, recipeID string) ([]*mealplanning.RecipeStepIngredient, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.RecipeIDKey, recipeID})
	if err != nil {
		return nil, err
	}

	results, err := q.generatedQuerier.GetAllRecipeStepIngredientsForRecipe(ctx, q.readDB, recipeID)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing recipe step ingredients list retrieval query")
	}

	recipeStepIngredients := []*mealplanning.RecipeStepIngredient{}
	var conversions nullable.Conversions

	for _, result := range results {
		recipeStepIngredient := recipeStepIngredientFromRow(&conversions, (*generated.GetRecipeStepIngredientRow)(result))

		if result.ValidIngredientID.Valid {
			recipeStepIngredient.Ingredient = recipeStepIngredientIngredientFromRow(&conversions, (*generated.GetRecipeStepIngredientRow)(result))
		}

		recipeStepIngredients = append(recipeStepIngredients, recipeStepIngredient)
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return recipeStepIngredients, nil
}

// GetRecipeStepIngredients fetches a list of recipe step ingredients from the database that meet a particular filter.
func (q *repository) GetRecipeStepIngredients(ctx context.Context, recipeID, recipeStepID string, filter *filtering.QueryFilter) (*filtering.QueryFilteredResult[mealplanning.RecipeStepIngredient], error) {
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

	results, err := q.generatedQuerier.GetRecipeStepIngredients(ctx, q.readDB, &generated.GetRecipeStepIngredientsParams{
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
		return nil, observability.PrepareAndLogError(err, logger, span, "executing recipe step ingredients list retrieval query")
	}

	var conversions nullable.Conversions

	x := filtering.Drain(
		results,
		func(result *generated.GetRecipeStepIngredientsRow) *mealplanning.RecipeStepIngredient {
			scaleFactor := conversions.Value(nullable.Float32FromString(result.ScaleFactor))
			if scaleFactor <= 0 {
				scaleFactor = 1.0
			}
			recipeStepIngredient := &mealplanning.RecipeStepIngredient{
				CreatedAt:                 result.CreatedAt,
				RecipeStepProductID:       nullable.StringPointerFromNullString(result.RecipeStepProductID),
				ArchivedAt:                nullable.TimePointerFromNullTime(result.ArchivedAt),
				LastUpdatedAt:             nullable.TimePointerFromNullTime(result.LastUpdatedAt),
				VesselIndex:               conversions.Value(nullable.Uint16PointerFromNullInt32(result.VesselIndex)),
				ProductPercentageToUse:    conversions.Value(nullable.Float32PointerFromNullString(result.ProductPercentageToUse)),
				RecipeStepProductRecipeID: nullable.StringPointerFromNullString(result.RecipeStepProductRecipeID),
				QuantityNotes:             result.QuantityNotes,
				ID:                        result.ID,
				BelongsToRecipeStep:       result.BelongsToRecipeStep,
				IngredientNotes:           result.IngredientNotes,
				Name:                      result.Name,
				ScaleFactor:               scaleFactor,
				MeasurementUnit: mealplanning.ValidMeasurementUnit{
					CreatedAt:     result.ValidMeasurementUnitCreatedAt,
					LastUpdatedAt: nullable.TimePointerFromNullTime(result.ValidMeasurementUnitLastUpdatedAt),
					ArchivedAt:    nullable.TimePointerFromNullTime(result.ValidMeasurementUnitArchivedAt),
					Name:          result.ValidMeasurementUnitName,
					IconPath:      result.ValidMeasurementUnitIconPath,
					ID:            result.ValidMeasurementUnitID,
					Description:   result.ValidMeasurementUnitDescription,
					PluralName:    result.ValidMeasurementUnitPluralName,
					Slug:          result.ValidMeasurementUnitSlug,
					Volumetric:    nullable.BoolFromNullBool(result.ValidMeasurementUnitVolumetric),
					Universal:     result.ValidMeasurementUnitUniversal,
					Metric:        result.ValidMeasurementUnitMetric,
					Imperial:      result.ValidMeasurementUnitImperial,
				},
				MinQuantity: conversions.Value(nullable.Float32FromString(result.MinimumQuantityValue)),
				MaxQuantity: conversions.Value(nullable.Float32PointerFromNullString(result.MaximumQuantityValue)),
				Index:       uint16(result.Index),
				OptionIndex: uint16(result.OptionIndex),
				Optional:    result.Optional,
				ToTaste:     result.ToTaste,
			}
			if result.ValidIngredientID.Valid {
				recipeStepIngredient.Ingredient = &mealplanning.ValidIngredient{
					CreatedAt:                      result.ValidIngredientCreatedAt.Time,
					LastUpdatedAt:                  nullable.TimePointerFromNullTime(result.ValidIngredientLastUpdatedAt),
					ArchivedAt:                     nullable.TimePointerFromNullTime(result.ValidIngredientArchivedAt),
					MinStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidIngredientMinimumIdealStorageTemperatureInCelsius)),
					MaxStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidIngredientMaximumIdealStorageTemperatureInCelsius)),
					IconPath:                       result.ValidIngredientIconPath.String,
					Warning:                        result.ValidIngredientWarning.String,
					PluralName:                     result.ValidIngredientPluralName.String,
					StorageInstructions:            result.ValidIngredientStorageInstructions.String,
					Name:                           result.ValidIngredientName.String,
					ID:                             result.ValidIngredientID.String,
					Description:                    result.ValidIngredientDescription.String,
					Slug:                           result.ValidIngredientSlug.String,
					ShoppingSuggestions:            result.ValidIngredientShoppingSuggestions.String,
					ContainsShellfish:              result.ValidIngredientContainsShellfish.Bool,
					IsLiquid:                       nullable.BoolFromNullBool(result.ValidIngredientIsLiquid),
					ContainsPeanut:                 result.ValidIngredientContainsPeanut.Bool,
					ContainsTreeNut:                result.ValidIngredientContainsTreeNut.Bool,
					ContainsEgg:                    result.ValidIngredientContainsEgg.Bool,
					ContainsWheat:                  result.ValidIngredientContainsWheat.Bool,
					ContainsSoy:                    result.ValidIngredientContainsSoy.Bool,
					AnimalDerived:                  result.ValidIngredientAnimalDerived.Bool,
					RestrictToPreparations:         result.ValidIngredientRestrictToPreparations.Bool,
					ContaminatesEquipment:          result.ValidIngredientContaminatesEquipment.Bool,
					ContainsSesame:                 result.ValidIngredientContainsSesame.Bool,
					ContainsFish:                   result.ValidIngredientContainsFish.Bool,
					ContainsGluten:                 result.ValidIngredientContainsGluten.Bool,
					ContainsDairy:                  result.ValidIngredientContainsDairy.Bool,
					ContainsAlcohol:                result.ValidIngredientContainsAlcohol.Bool,
					AnimalFlesh:                    result.ValidIngredientAnimalFlesh.Bool,
					IsStarch:                       result.ValidIngredientIsStarch.Bool,
					IsProtein:                      result.ValidIngredientIsProtein.Bool,
					IsGrain:                        result.ValidIngredientIsGrain.Bool,
					IsFruit:                        result.ValidIngredientIsFruit.Bool,
					IsSalt:                         result.ValidIngredientIsSalt.Bool,
					IsFat:                          result.ValidIngredientIsFat.Bool,
					IsAcid:                         result.ValidIngredientIsAcid.Bool,
					IsHeat:                         result.ValidIngredientIsHeat.Bool,
				}
			}
			return recipeStepIngredient
		},
		func(result *generated.GetRecipeStepIngredientsRow) (int64, int64) {
			return result.FilteredCount, result.TotalCount
		},
		func(t *mealplanning.RecipeStepIngredient) string {
			return t.ID
		},
		filter,
	)

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return x, nil
}

// createRecipeStepIngredient creates a recipe step ingredient in the database.
func (q *repository) createRecipeStepIngredient(ctx context.Context, db database.SQLQueryExecutor, input *mealplanning.RecipeStepIngredientDatabaseCreationInput) (*mealplanning.RecipeStepIngredient, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}

	// create the recipe step ingredient.
	var measurementUnit sql.NullString
	if input.MeasurementUnitID != "" {
		measurementUnit = nullable.NullStringFromString(input.MeasurementUnitID)
	}
	// Convert empty string to nil for RecipeStepProductRecipeID to avoid foreign key constraint violations
	// Empty string is used as a sentinel value to indicate cross-recipe references that will be resolved later
	var recipeStepProductRecipeID *string
	if input.RecipeStepProductRecipeID != nil && *input.RecipeStepProductRecipeID != "" {
		recipeStepProductRecipeID = input.RecipeStepProductRecipeID
	}
	if err := q.generatedQuerier.CreateRecipeStepIngredient(ctx, db, &generated.CreateRecipeStepIngredientParams{
		QuantityNotes:             input.QuantityNotes,
		Name:                      input.Name,
		BelongsToRecipeStep:       input.BelongsToRecipeStep,
		IngredientNotes:           input.IngredientNotes,
		ID:                        input.ID,
		MinimumQuantityValue:      nullable.StringFromFloat32(input.MinQuantity),
		RecipeStepProductID:       nullable.NullStringFromStringPointer(input.RecipeStepProductID),
		MaximumQuantityValue:      nullable.NullStringFromFloat32Pointer(input.MaxQuantity),
		MeasurementUnit:           measurementUnit,
		IngredientID:              nullable.NullStringFromStringPointer(input.IngredientID),
		ProductPercentageToUse:    nullable.NullStringFromFloat32Pointer(input.ProductPercentageToUse),
		RecipeStepProductRecipeID: nullable.NullStringFromStringPointer(recipeStepProductRecipeID),
		VesselIndex:               nullable.NullInt32FromUint16Pointer(input.VesselIndex),
		Index:                     int32(input.Index),
		OptionIndex:               int32(input.OptionIndex),
		ToTaste:                   input.ToTaste,
		Optional:                  input.Optional,
		ScaleFactor:               nullable.StringFromFloat32(input.ScaleFactor),
	}); err != nil {
		return nil, observability.PrepareError(err, span, "performing recipe step ingredient creation query")
	}

	x := &mealplanning.RecipeStepIngredient{
		ID:                        input.ID,
		Name:                      input.Name,
		Optional:                  input.Optional,
		MeasurementUnit:           mealplanning.ValidMeasurementUnit{ID: input.MeasurementUnitID},
		MinQuantity:               input.MinQuantity,
		MaxQuantity:               input.MaxQuantity,
		QuantityNotes:             input.QuantityNotes,
		IngredientNotes:           input.IngredientNotes,
		BelongsToRecipeStep:       input.BelongsToRecipeStep,
		RecipeStepProductID:       input.RecipeStepProductID,
		Index:                     input.Index,
		OptionIndex:               input.OptionIndex,
		ToTaste:                   input.ToTaste,
		ProductPercentageToUse:    input.ProductPercentageToUse,
		VesselIndex:               input.VesselIndex,
		RecipeStepProductRecipeID: input.RecipeStepProductRecipeID,
		ScaleFactor:               input.ScaleFactor,
		CreatedAt:                 q.CurrentTime(),
	}

	if input.IngredientID != nil {
		x.Ingredient = &mealplanning.ValidIngredient{ID: *input.IngredientID}
	}

	tracing.AttachToSpan(span, mealplanningkeys.RecipeStepIngredientIDKey, x.ID)

	return x, nil
}

// CreateRecipeStepIngredient creates a recipe step ingredient in the database.
func (q *repository) CreateRecipeStepIngredient(ctx context.Context, recipeID string, input *mealplanning.RecipeStepIngredientDatabaseCreationInput) (*mealplanning.RecipeStepIngredient, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}

	var created *mealplanning.RecipeStepIngredient

	// The write and its event share a transaction.
	if err := q.withEvent(ctx, q.logger, mealplanning.RecipeStepIngredientCreatedServiceEventType, "", map[string]any{
		mealplanningkeys.RecipeIDKey:               recipeID,
		mealplanningkeys.RecipeStepIDKey:           input.BelongsToRecipeStep,
		mealplanningkeys.RecipeStepIngredientIDKey: input.ID,
	}, func(tx database.Tx) error {
		var createErr error
		created, createErr = q.createRecipeStepIngredient(ctx, tx, input)

		return createErr
	}); err != nil {
		return nil, err
	}

	return created, nil
}

// UpdateRecipeStepIngredient updates a particular recipe step ingredient.
func (q *repository) UpdateRecipeStepIngredient(ctx context.Context, recipeID string, updated *mealplanning.RecipeStepIngredient) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if updated == nil {
		return platformerrors.ErrNilInputParameter
	}
	logger := q.logger.WithValue(mealplanningkeys.RecipeStepIngredientIDKey, updated.ID)
	tracing.AttachToSpan(span, mealplanningkeys.RecipeStepIngredientIDKey, updated.ID)

	var ingredientID *string
	if updated.Ingredient != nil {
		ingredientID = &updated.Ingredient.ID
	}

	if err := q.withEvent(ctx, logger, mealplanning.RecipeStepIngredientUpdatedServiceEventType, "", map[string]any{
		mealplanningkeys.RecipeIDKey:               recipeID,
		mealplanningkeys.RecipeStepIDKey:           updated.BelongsToRecipeStep,
		mealplanningkeys.RecipeStepIngredientIDKey: updated.ID,
	}, func(tx database.Tx) error {
		_, updateErr := q.generatedQuerier.UpdateRecipeStepIngredient(ctx, tx, &generated.UpdateRecipeStepIngredientParams{
			IngredientID:              nullable.NullStringFromStringPointer(ingredientID),
			Name:                      updated.Name,
			Optional:                  updated.Optional,
			MeasurementUnit:           nullable.NullStringFromString(updated.MeasurementUnit.ID),
			MinimumQuantityValue:      nullable.StringFromFloat32(updated.MinQuantity),
			MaximumQuantityValue:      nullable.NullStringFromFloat32Pointer(updated.MaxQuantity),
			QuantityNotes:             updated.QuantityNotes,
			RecipeStepProductID:       nullable.NullStringFromStringPointer(updated.RecipeStepProductID),
			IngredientNotes:           updated.IngredientNotes,
			Index:                     int32(updated.Index),
			OptionIndex:               int32(updated.OptionIndex),
			ToTaste:                   updated.ToTaste,
			ProductPercentageToUse:    nullable.NullStringFromFloat32Pointer(updated.ProductPercentageToUse),
			VesselIndex:               nullable.NullInt32FromUint16Pointer(updated.VesselIndex),
			RecipeStepProductRecipeID: nullable.NullStringFromStringPointer(updated.RecipeStepProductRecipeID),
			BelongsToRecipeStep:       updated.BelongsToRecipeStep,
			ID:                        updated.ID,
			ScaleFactor:               nullable.StringFromFloat32(updated.ScaleFactor),
		})

		return updateErr
	}); err != nil {
		return observability.PrepareAndLogError(err, logger, span, "updating recipe step ingredient")
	}

	logger.Info("recipe step ingredient updated")

	return nil
}

// ArchiveRecipeStepIngredient archives a recipe step ingredient from the database by its ID.
func (q *repository) ArchiveRecipeStepIngredient(ctx context.Context, recipeID, recipeStepID, recipeStepIngredientID string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.RecipeStepIDKey, recipeStepID},
		idArg{mealplanningkeys.RecipeStepIngredientIDKey, recipeStepIngredientID},
	)
	if err != nil {
		return err
	}

	if err = q.withEvent(ctx, logger, mealplanning.RecipeStepIngredientArchivedServiceEventType, "", map[string]any{
		mealplanningkeys.RecipeIDKey:               recipeID,
		mealplanningkeys.RecipeStepIDKey:           recipeStepID,
		mealplanningkeys.RecipeStepIngredientIDKey: recipeStepIngredientID,
	}, func(tx database.Tx) error {
		rowsAffected, archiveErr := q.generatedQuerier.ArchiveRecipeStepIngredient(ctx, tx, &generated.ArchiveRecipeStepIngredientParams{
			BelongsToRecipeStep: recipeStepID,
			ID:                  recipeStepIngredientID,
		})
		if archiveErr != nil {
			return observability.PrepareAndLogError(archiveErr, logger, span, "archiving recipe step ingredient")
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

// recipeStepIngredientFromRow maps a recipe step ingredient row and its measurement unit to the
// domain type; the optional ingredient is attached by the caller, because GetRecipeStepIngredient
// and getRecipeStepIngredientsForRecipe test for its presence differently. Both queries select the
// same columns, so the latter's row type converts to generated.GetRecipeStepIngredientRow. The
// paginated read's row also carries counts and keeps its own mapping.
func recipeStepIngredientFromRow(conversions *nullable.Conversions, result *generated.GetRecipeStepIngredientRow) *mealplanning.RecipeStepIngredient {
	scaleFactor := conversions.Value(nullable.Float32FromString(result.ScaleFactor))
	if scaleFactor <= 0 {
		scaleFactor = 1.0
	}
	recipeStepIngredient := &mealplanning.RecipeStepIngredient{
		CreatedAt:                 result.CreatedAt,
		RecipeStepProductID:       nullable.StringPointerFromNullString(result.RecipeStepProductID),
		ArchivedAt:                nullable.TimePointerFromNullTime(result.ArchivedAt),
		LastUpdatedAt:             nullable.TimePointerFromNullTime(result.LastUpdatedAt),
		VesselIndex:               conversions.Value(nullable.Uint16PointerFromNullInt32(result.VesselIndex)),
		ProductPercentageToUse:    conversions.Value(nullable.Float32PointerFromNullString(result.ProductPercentageToUse)),
		RecipeStepProductRecipeID: nullable.StringPointerFromNullString(result.RecipeStepProductRecipeID),
		QuantityNotes:             result.QuantityNotes,
		ID:                        result.ID,
		BelongsToRecipeStep:       result.BelongsToRecipeStep,
		IngredientNotes:           result.IngredientNotes,
		Name:                      result.Name,
		ScaleFactor:               scaleFactor,
		MeasurementUnit: mealplanning.ValidMeasurementUnit{
			CreatedAt:     result.ValidMeasurementUnitCreatedAt,
			LastUpdatedAt: nullable.TimePointerFromNullTime(result.ValidMeasurementUnitLastUpdatedAt),
			ArchivedAt:    nullable.TimePointerFromNullTime(result.ValidMeasurementUnitArchivedAt),
			Name:          result.ValidMeasurementUnitName,
			IconPath:      result.ValidMeasurementUnitIconPath,
			ID:            result.ValidMeasurementUnitID,
			Description:   result.ValidMeasurementUnitDescription,
			PluralName:    result.ValidMeasurementUnitPluralName,
			Slug:          result.ValidMeasurementUnitSlug,
			Volumetric:    nullable.BoolFromNullBool(result.ValidMeasurementUnitVolumetric),
			Universal:     result.ValidMeasurementUnitUniversal,
			Metric:        result.ValidMeasurementUnitMetric,
			Imperial:      result.ValidMeasurementUnitImperial,
		},
		MinQuantity: conversions.Value(nullable.Float32FromString(result.MinimumQuantityValue)),
		MaxQuantity: conversions.Value(nullable.Float32PointerFromNullString(result.MaximumQuantityValue)),
		Index:       uint16(result.Index),
		OptionIndex: uint16(result.OptionIndex),
		Optional:    result.Optional,
		ToTaste:     result.ToTaste,
	}

	return recipeStepIngredient
}

// recipeStepIngredientIngredientFromRow maps the joined valid ingredient columns of a recipe step
// ingredient row. Callers only use it once they have established the ingredient is present, since
// every column is nullable on the join. Like recipeStepIngredientFromRow, it takes
// generated.GetRecipeStepIngredientRow, which the recipe-wide read's row converts to.
func recipeStepIngredientIngredientFromRow(conversions *nullable.Conversions, result *generated.GetRecipeStepIngredientRow) *mealplanning.ValidIngredient {
	return &mealplanning.ValidIngredient{
		CreatedAt:                      result.ValidIngredientCreatedAt.Time,
		LastUpdatedAt:                  nullable.TimePointerFromNullTime(result.ValidIngredientLastUpdatedAt),
		ArchivedAt:                     nullable.TimePointerFromNullTime(result.ValidIngredientArchivedAt),
		MinStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidIngredientMinimumIdealStorageTemperatureInCelsius)),
		MaxStorageTemperatureInCelsius: conversions.Value(nullable.Float32PointerFromNullString(result.ValidIngredientMaximumIdealStorageTemperatureInCelsius)),
		IconPath:                       result.ValidIngredientIconPath.String,
		Warning:                        result.ValidIngredientWarning.String,
		PluralName:                     result.ValidIngredientPluralName.String,
		StorageInstructions:            result.ValidIngredientStorageInstructions.String,
		Name:                           result.ValidIngredientName.String,
		ID:                             result.ValidIngredientID.String,
		Description:                    result.ValidIngredientDescription.String,
		Slug:                           result.ValidIngredientSlug.String,
		ShoppingSuggestions:            result.ValidIngredientShoppingSuggestions.String,
		ContainsShellfish:              result.ValidIngredientContainsShellfish.Bool,
		IsLiquid:                       nullable.BoolFromNullBool(result.ValidIngredientIsLiquid),
		ContainsPeanut:                 result.ValidIngredientContainsPeanut.Bool,
		ContainsTreeNut:                result.ValidIngredientContainsTreeNut.Bool,
		ContainsEgg:                    result.ValidIngredientContainsEgg.Bool,
		ContainsWheat:                  result.ValidIngredientContainsWheat.Bool,
		ContainsSoy:                    result.ValidIngredientContainsSoy.Bool,
		AnimalDerived:                  result.ValidIngredientAnimalDerived.Bool,
		RestrictToPreparations:         result.ValidIngredientRestrictToPreparations.Bool,
		ContaminatesEquipment:          result.ValidIngredientContaminatesEquipment.Bool,
		ContainsSesame:                 result.ValidIngredientContainsSesame.Bool,
		ContainsFish:                   result.ValidIngredientContainsFish.Bool,
		ContainsGluten:                 result.ValidIngredientContainsGluten.Bool,
		ContainsDairy:                  result.ValidIngredientContainsDairy.Bool,
		ContainsAlcohol:                result.ValidIngredientContainsAlcohol.Bool,
		AnimalFlesh:                    result.ValidIngredientAnimalFlesh.Bool,
		IsStarch:                       result.ValidIngredientIsStarch.Bool,
		IsProtein:                      result.ValidIngredientIsProtein.Bool,
		IsGrain:                        result.ValidIngredientIsGrain.Bool,
		IsFruit:                        result.ValidIngredientIsFruit.Bool,
		IsSalt:                         result.ValidIngredientIsSalt.Bool,
		IsFat:                          result.ValidIngredientIsFat.Bool,
		IsAcid:                         result.ValidIngredientIsAcid.Bool,
		IsHeat:                         result.ValidIngredientIsHeat.Bool,
	}
}

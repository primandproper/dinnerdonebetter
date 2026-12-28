package mealplanning

import (
	"context"
	"database/sql"
	"errors"
	"sort"

	"github.com/primandproper/dinnerdonebetter/backend/internal/domain/mealplanning"
	mealplanningkeys "github.com/primandproper/dinnerdonebetter/backend/internal/domain/mealplanning/keys"
	"github.com/primandproper/dinnerdonebetter/backend/internal/repositories/postgres/mealplanning/generated"

	"github.com/primandproper/primitives-go/v3/database"
	"github.com/primandproper/primitives-go/v3/database/nullable"
	platformerrors "github.com/primandproper/primitives-go/v3/errors"
	"github.com/primandproper/primitives-go/v3/filtering"
	"github.com/primandproper/primitives-go/v3/identifiers"
	"github.com/primandproper/primitives-go/v3/observability"
	platformkeys "github.com/primandproper/primitives-go/v3/observability/keys"
	"github.com/primandproper/primitives-go/v3/observability/tracing"
)

var (
	_ mealplanning.MealDataManager = (*repository)(nil)
)

// FindMealWithSameComponents finds an existing meal by the creator with the same name and components.
// Returns nil, ErrNoMatchingMeal if no match is found (callers should treat ErrNoMatchingMeal as "no duplicate").
func (q *repository) FindMealWithSameComponents(ctx context.Context, creatorID string, input *mealplanning.MealCreationRequestInput) (*mealplanning.Meal, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if input == nil || creatorID == "" {
		return nil, mealplanning.ErrNoMatchingMeal
	}
	if input.Name == "" || len(input.Components) == 0 {
		return nil, mealplanning.ErrNoMatchingMeal
	}

	logger := q.logger.WithValue(mealplanningkeys.MealIDKey, "find_dup").WithValue("meal.name", input.Name)
	tracing.AttachToSpan(span, "meal.name", input.Name)

	rows, err := q.generatedQuerier.GetMealsByCreatorAndName(ctx, q.readDB, &generated.GetMealsByCreatorAndNameParams{
		CreatedByUser: creatorID,
		Name:          input.Name,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "fetching meals by creator and name")
	}
	if len(rows) == 0 {
		return nil, mealplanning.ErrNoMatchingMeal
	}

	// Group rows by meal ID and build component slices for comparison
	mealsByID := map[string][]*generated.GetMealsByCreatorAndNameRow{}
	for _, row := range rows {
		mealsByID[row.ID] = append(mealsByID[row.ID], row)
	}

	for mealID, componentRows := range mealsByID {
		if len(componentRows) != len(input.Components) {
			continue
		}
		// Sort componentRows by (recipe_id, type, scale) and build a matching sorted input
		// so we compare the same logical components regardless of physical order.
		sort.Slice(componentRows, func(i, j int) bool {
			ri, rj := componentRows[i], componentRows[j]
			if ri.ComponentRecipeID != rj.ComponentRecipeID {
				return ri.ComponentRecipeID < rj.ComponentRecipeID
			}
			if ri.ComponentMealComponentType != rj.ComponentMealComponentType {
				return string(ri.ComponentMealComponentType) < string(rj.ComponentMealComponentType)
			}
			return ri.ComponentRecipeScale < rj.ComponentRecipeScale
		})
		sortedInput := make([]*mealplanning.MealComponentCreationRequestInput, len(input.Components))
		copy(sortedInput, input.Components)
		sort.Slice(sortedInput, func(i, j int) bool {
			ci, cj := sortedInput[i], sortedInput[j]
			if ci == nil || cj == nil {
				return false
			}
			if ci.RecipeID != cj.RecipeID {
				return ci.RecipeID < cj.RecipeID
			}
			if ci.ComponentType != cj.ComponentType {
				return ci.ComponentType < cj.ComponentType
			}
			return ci.RecipeScale < cj.RecipeScale
		})
		componentsMatch := true
		for i, row := range componentRows {
			c := sortedInput[i]
			if c == nil {
				componentsMatch = false
				break
			}
			rowScale, scaleErr := nullable.Float32FromString(row.ComponentRecipeScale)
			if scaleErr != nil {
				return nil, observability.PrepareAndLogError(scaleErr, logger, span, "converting meal component scale")
			}
			if row.ComponentRecipeID != c.RecipeID ||
				string(row.ComponentMealComponentType) != c.ComponentType ||
				rowScale != c.RecipeScale {
				componentsMatch = false
				break
			}
		}
		if componentsMatch {
			return q.GetMeal(ctx, mealID)
		}
	}

	return nil, mealplanning.ErrNoMatchingMeal
}

// MealExists fetches whether a meal exists from the database.
func (q *repository) MealExists(ctx context.Context, mealID string) (exists bool, err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.MealIDKey, mealID})
	if err != nil {
		return false, err
	}

	result, err := q.generatedQuerier.CheckMealExistence(ctx, q.readDB, mealID)
	if err != nil {
		return false, observability.PrepareAndLogError(err, logger, span, "performing meal existence check")
	}

	return result, nil
}

// GetMeal fetches a meal from the database.
func (q *repository) GetMeal(ctx context.Context, mealID string) (*mealplanning.Meal, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.MealIDKey, mealID})
	if err != nil {
		return nil, err
	}

	results, err := q.generatedQuerier.GetMeal(ctx, q.readDB, mealID)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing meal retrieval query")
	}

	var meal *mealplanning.Meal
	var conversions nullable.Conversions

	for _, result := range results {
		if meal == nil {
			meal = mealFromRow(&conversions, result)
		}

		recipe, recipeErr := q.getRecipe(ctx, result.ComponentRecipeID)
		if recipeErr != nil {
			return nil, observability.PrepareAndLogError(recipeErr, logger, span, "getting recipe")
		}

		meal.Components = append(meal.Components, &mealplanning.MealComponent{
			ComponentType: string(result.ComponentMealComponentType),
			Recipe:        *recipe,
			RecipeScale:   conversions.Value(nullable.Float32FromString(result.ComponentRecipeScale)),
		})
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	if meal == nil || meal.ID == "" || len(meal.Components) == 0 {
		return nil, sql.ErrNoRows
	}

	for i, mealComponent := range meal.Components {
		var r *mealplanning.Recipe
		r, err = q.getRecipe(ctx, mealComponent.Recipe.ID)
		if err != nil {
			return nil, observability.PrepareError(err, span, "fetching recipe for meal")
		}

		meal.Components[i].Recipe = *r
	}

	return meal, nil
}

// recipeSummaryFromGetMealsRow builds a meal component's recipe out of the columns
// GetMeals selects, rather than hydrating it with a getRecipe call each. The nested
// collections stay empty on purpose: GetMealsResponse carries a RecipeSummary per
// component, so steps, prep tasks, media and associated recipes are dropped at the
// converter anyway. Fetch the meal by ID for components carrying whole recipes.
//
// Every column is nullable because the join reaching them is a LEFT one; the caller
// only gets here once it has established the recipe row is present.
func recipeSummaryFromGetMealsRow(conversions *nullable.Conversions, row *generated.GetMealsRow) mealplanning.Recipe {
	return mealplanning.Recipe{
		CreatedAt:            row.ComponentRecipeCreatedAt.Time,
		LastUpdatedAt:        nullable.TimePointerFromNullTime(row.ComponentRecipeLastUpdatedAt),
		ArchivedAt:           nullable.TimePointerFromNullTime(row.ComponentRecipeArchivedAt),
		InspiredByRecipeID:   nullable.StringPointerFromNullString(row.ComponentRecipeInspiredByRecipeID),
		ID:                   row.ComponentRecipeID.String,
		Name:                 row.ComponentRecipeName.String,
		Slug:                 row.ComponentRecipeSlug.String,
		Source:               row.ComponentRecipeSource.String,
		SourceISBN:           row.ComponentRecipeSourceIsbn.String,
		Description:          row.ComponentRecipeDescription.String,
		Status:               string(row.ComponentRecipeStatus.RecipeStatus),
		PortionName:          row.ComponentRecipePortionName.String,
		PluralPortionName:    row.ComponentRecipePluralPortionName.String,
		CreatedByUser:        row.ComponentRecipeCreatedByUser.String,
		YieldsComponentType:  string(row.ComponentRecipeYieldsComponentType.ComponentType),
		MinEstimatedPortions: conversions.Value(nullable.Float32FromNullString(row.ComponentRecipeMinEstimatedPortions)),
		MaxEstimatedPortions: conversions.Value(nullable.Float32PointerFromNullString(row.ComponentRecipeMaxEstimatedPortions)),
		EligibleForMeals:     row.ComponentRecipeEligibleForMeals.Bool,
		Steps:                []*mealplanning.RecipeStep{},
		Media:                []*mealplanning.RecipeMedia{},
		PrepTasks:            []*mealplanning.RecipePrepTask{},
		AssociatedRecipes:    []*mealplanning.Recipe{},
	}
}

// recipeSummaryFromSearchForMealsRow is recipeSummaryFromGetMealsRow for the search
// query's row. SearchForMeals reaches recipes through inner joins, so its columns are
// not nullable and the two rows cannot share a type.
func recipeSummaryFromSearchForMealsRow(conversions *nullable.Conversions, row *generated.SearchForMealsRow) mealplanning.Recipe {
	return mealplanning.Recipe{
		CreatedAt:            row.ComponentRecipeCreatedAt,
		LastUpdatedAt:        nullable.TimePointerFromNullTime(row.ComponentRecipeLastUpdatedAt),
		ArchivedAt:           nullable.TimePointerFromNullTime(row.ComponentRecipeArchivedAt),
		InspiredByRecipeID:   nullable.StringPointerFromNullString(row.ComponentRecipeInspiredByRecipeID),
		ID:                   row.ComponentRecipeID,
		Name:                 row.ComponentRecipeName,
		Slug:                 row.ComponentRecipeSlug,
		Source:               row.ComponentRecipeSource,
		SourceISBN:           row.ComponentRecipeSourceIsbn,
		Description:          row.ComponentRecipeDescription,
		Status:               string(row.ComponentRecipeStatus),
		PortionName:          row.ComponentRecipePortionName,
		PluralPortionName:    row.ComponentRecipePluralPortionName,
		CreatedByUser:        row.ComponentRecipeCreatedByUser,
		YieldsComponentType:  string(row.ComponentRecipeYieldsComponentType),
		MinEstimatedPortions: conversions.Value(nullable.Float32FromString(row.ComponentRecipeMinEstimatedPortions)),
		MaxEstimatedPortions: conversions.Value(nullable.Float32PointerFromNullString(row.ComponentRecipeMaxEstimatedPortions)),
		EligibleForMeals:     row.ComponentRecipeEligibleForMeals,
		Steps:                []*mealplanning.RecipeStep{},
		Media:                []*mealplanning.RecipeMedia{},
		PrepTasks:            []*mealplanning.RecipePrepTask{},
		AssociatedRecipes:    []*mealplanning.Recipe{},
	}
}

// GetMeals fetches a list of meals from the database that meet a particular filter.
func (q *repository) GetMeals(ctx context.Context, filter *filtering.QueryFilter) (x *filtering.QueryFilteredResult[mealplanning.Meal], err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	filter, logger = filtering.Observe(ctx, logger, filter)

	var (
		data          []*mealplanning.Meal
		filteredCount uint64
		totalCount    uint64
	)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.GetMeals(ctx, q.readDB, &generated.GetMealsParams{
		CreatedBefore:   filterArgs.CreatedBefore,
		CreatedAfter:    filterArgs.CreatedAfter,
		UpdatedBefore:   filterArgs.UpdatedBefore,
		UpdatedAfter:    filterArgs.UpdatedAfter,
		PageCursor:      filterArgs.Cursor,
		ResultLimit:     filterArgs.ResultLimit,
		IncludeArchived: filterArgs.IncludeArchived,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing meals list retrieval query")
	}

	var meal *mealplanning.Meal
	var conversions nullable.Conversions

	for _, result := range results {
		if meal != nil && meal.ID != result.ID {
			data = append(data, meal)
			meal = nil
		}

		if meal == nil {
			meal = &mealplanning.Meal{
				CreatedAt:            result.CreatedAt,
				ArchivedAt:           nullable.TimePointerFromNullTime(result.ArchivedAt),
				LastUpdatedAt:        nullable.TimePointerFromNullTime(result.LastUpdatedAt),
				ID:                   result.ID,
				Description:          result.Description,
				CreatedByUser:        result.CreatedByUser,
				Name:                 result.Name,
				Components:           []*mealplanning.MealComponent{},
				MinEstimatedPortions: conversions.Value(nullable.Float32FromString(result.MinEstimatedPortions)),
				MaxEstimatedPortions: conversions.Value(nullable.Float32PointerFromNullString(result.MaxEstimatedPortions)),
				EligibleForMealPlans: result.EligibleForMealPlans,
			}
		}

		if result.ComponentRecipeID.Valid {
			// A null recipe name means the recipes LEFT JOIN found nothing: the recipe is
			// archived, or the reference is orphaned. Skip the component so the listing
			// still succeeds, which is what this did when it hydrated each recipe with its
			// own query and got no rows back.
			if !result.ComponentRecipeName.Valid {
				logger.WithValue(mealplanningkeys.MealIDKey, result.ID).
					WithValue(mealplanningkeys.RecipeIDKey, result.ComponentRecipeID.String).
					Info("skipping meal component with missing or archived recipe")
				continue
			}

			componentType := ""
			if result.ComponentMealComponentType.Valid {
				componentType = string(result.ComponentMealComponentType.ComponentType)
			}
			recipeScale := float32(0)
			if result.ComponentRecipeScale.Valid {
				recipeScale = conversions.Value(nullable.Float32FromString(result.ComponentRecipeScale.String))
			}

			meal.Components = append(meal.Components, &mealplanning.MealComponent{
				ComponentType: componentType,
				Recipe:        recipeSummaryFromGetMealsRow(&conversions, result),
				RecipeScale:   recipeScale,
			})
		}

		filteredCount = uint64(result.FilteredCount)
		totalCount = uint64(result.TotalCount)
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	if meal != nil {
		data = append(data, meal)
	}

	x = filtering.NewQueryFilteredResult(
		data,
		filteredCount,
		totalCount,
		func(m *mealplanning.Meal) string { return m.ID },
		filter,
	)

	return x, nil
}

// GetMealsCreatedByUser fetches a list of meals from the database that meet a particular filter.
func (q *repository) GetMealsCreatedByUser(ctx context.Context, userID string, filter *filtering.QueryFilter) (x *filtering.QueryFilteredResult[mealplanning.Meal], err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	filter, logger = filtering.Observe(ctx, logger, filter)

	var (
		data          []*mealplanning.Meal
		filteredCount uint64
		totalCount    uint64
	)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.GetMealsCreatedByUser(ctx, q.readDB, &generated.GetMealsCreatedByUserParams{
		CreatedByUser:   userID,
		CreatedBefore:   filterArgs.CreatedBefore,
		CreatedAfter:    filterArgs.CreatedAfter,
		UpdatedBefore:   filterArgs.UpdatedBefore,
		UpdatedAfter:    filterArgs.UpdatedAfter,
		PageCursor:      filterArgs.Cursor,
		ResultLimit:     filterArgs.ResultLimit,
		IncludeArchived: filterArgs.IncludeArchived,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing meals list retrieval query")
	}

	var meal *mealplanning.Meal
	var conversions nullable.Conversions

	for _, result := range results {
		if meal != nil && meal.ID != result.ID {
			data = append(data, meal)
			meal = nil
		}

		if meal == nil {
			meal = &mealplanning.Meal{
				CreatedAt:            result.CreatedAt,
				ArchivedAt:           nullable.TimePointerFromNullTime(result.ArchivedAt),
				LastUpdatedAt:        nullable.TimePointerFromNullTime(result.LastUpdatedAt),
				ID:                   result.ID,
				Description:          result.Description,
				CreatedByUser:        result.CreatedByUser,
				Name:                 result.Name,
				Components:           []*mealplanning.MealComponent{},
				MinEstimatedPortions: conversions.Value(nullable.Float32FromString(result.MinEstimatedPortions)),
				MaxEstimatedPortions: conversions.Value(nullable.Float32PointerFromNullString(result.MaxEstimatedPortions)),
				EligibleForMealPlans: result.EligibleForMealPlans,
			}
		}

		if result.ComponentRecipeID.Valid {
			recipe, recipeErr := q.getRecipe(ctx, result.ComponentRecipeID.String)
			if recipeErr != nil {
				if errors.Is(recipeErr, sql.ErrNoRows) {
					logger.WithValue(mealplanningkeys.MealIDKey, result.ID).
						WithValue(mealplanningkeys.RecipeIDKey, result.ComponentRecipeID.String).
						Info("skipping meal component with missing or archived recipe")
					continue
				}
				return nil, observability.PrepareAndLogError(recipeErr, logger, span, "getting recipe for meal component")
			}

			componentType := ""
			if result.ComponentMealComponentType.Valid {
				componentType = string(result.ComponentMealComponentType.ComponentType)
			}
			recipeScale := float32(0)
			if result.ComponentRecipeScale.Valid {
				recipeScale = conversions.Value(nullable.Float32FromString(result.ComponentRecipeScale.String))
			}

			meal.Components = append(meal.Components, &mealplanning.MealComponent{
				ComponentType: componentType,
				Recipe:        *recipe,
				RecipeScale:   recipeScale,
			})
		}

		filteredCount = uint64(result.FilteredCount)
		totalCount = uint64(result.TotalCount)
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	if meal != nil {
		data = append(data, meal)
	}

	x = filtering.NewQueryFilteredResult(
		data,
		filteredCount,
		totalCount,
		func(m *mealplanning.Meal) string { return m.ID },
		filter,
	)

	return x, nil
}

// GetMealsWithIDs fetches a list of meals from the database that have IDs within a given set.
func (q *repository) GetMealsWithIDs(ctx context.Context, ids []string) ([]*mealplanning.Meal, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	if len(ids) == 0 {
		return []*mealplanning.Meal{}, nil
	}

	results, err := q.generatedQuerier.GetMealsWithIDs(ctx, q.readDB, ids)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing meals list retrieval by ids")
	}

	mealsByID := map[string]*mealplanning.Meal{}
	var conversions nullable.Conversions

	for _, result := range results {
		m, exists := mealsByID[result.ID]
		if !exists {
			m = mealFromRow(&conversions, (*generated.GetMealRow)(result))
			mealsByID[result.ID] = m
		}

		recipe, recipeErr := q.getRecipe(ctx, result.ComponentRecipeID)
		if recipeErr != nil {
			if errors.Is(recipeErr, sql.ErrNoRows) {
				logger.WithValue(mealplanningkeys.MealIDKey, result.ID).
					WithValue(mealplanningkeys.RecipeIDKey, result.ComponentRecipeID).
					Info("skipping meal component with missing or archived recipe")
				continue
			}
			return nil, observability.PrepareAndLogError(recipeErr, logger, span, "getting recipe for meal component")
		}

		m.Components = append(m.Components, &mealplanning.MealComponent{
			ComponentType: string(result.ComponentMealComponentType),
			Recipe:        *recipe,
			RecipeScale:   conversions.Value(nullable.Float32FromString(result.ComponentRecipeScale)),
		})
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	meals := make([]*mealplanning.Meal, 0, len(mealsByID))
	for _, m := range mealsByID {
		meals = append(meals, m)
	}

	return meals, nil
}

// ScanMealIDsForReindex returns up to limit IDs sorting strictly after `after`, in ascending byte order.
//
// It is the source half of a search reindex: searchsync.Reindexer walks this to find every
// document that should exist, and prunes the index of anything it does not name. It replaces
// the "IDs that need indexing" sampler platform-go v10 removed, which asked a different and
// weaker question — which rows look stale — and could only ever be probabilistically right,
// because a row the sampler had not reached was a row the index was wrong about.
func (q *repository) ScanMealIDsForReindex(ctx context.Context, after string, limit int) ([]string, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	results, err := q.generatedQuerier.ScanMealIDsForReindex(ctx, q.readDB, &generated.ScanMealIDsForReindexParams{
		ReindexCursor: after,
		ResultLimit:   limit,
	})
	if err != nil {
		return nil, observability.PrepareError(err, span, "executing meals reindex scan query")
	}

	return results, nil
}

// SearchForMeals fetches a list of recipes from the database that match a query.
func (q *repository) SearchForMeals(ctx context.Context, mealNameQuery string, filter *filtering.QueryFilter) (x *filtering.QueryFilteredResult[mealplanning.Meal], err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	filter, logger = filtering.Observe(ctx, logger, filter)

	var (
		data          []*mealplanning.Meal
		filteredCount uint64
		totalCount    uint64
	)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.SearchForMeals(ctx, q.readDB, &generated.SearchForMealsParams{
		Query:           mealNameQuery,
		CreatedBefore:   filterArgs.CreatedBefore,
		CreatedAfter:    filterArgs.CreatedAfter,
		UpdatedBefore:   filterArgs.UpdatedBefore,
		UpdatedAfter:    filterArgs.UpdatedAfter,
		PageCursor:      filterArgs.Cursor,
		ResultLimit:     filterArgs.ResultLimit,
		IncludeArchived: filterArgs.IncludeArchived,
	})
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing meals list retrieval query")
	}

	var meal *mealplanning.Meal
	var conversions nullable.Conversions

	for _, result := range results {
		if meal != nil && meal.ID != result.ID {
			data = append(data, meal)
			meal = nil
		}

		if meal == nil {
			meal = &mealplanning.Meal{
				CreatedAt:            result.CreatedAt,
				ArchivedAt:           nullable.TimePointerFromNullTime(result.ArchivedAt),
				LastUpdatedAt:        nullable.TimePointerFromNullTime(result.LastUpdatedAt),
				ID:                   result.ID,
				Description:          result.Description,
				CreatedByUser:        result.CreatedByUser,
				Name:                 result.Name,
				Components:           []*mealplanning.MealComponent{},
				MinEstimatedPortions: conversions.Value(nullable.Float32FromString(result.MinEstimatedPortions)),
				MaxEstimatedPortions: conversions.Value(nullable.Float32PointerFromNullString(result.MaxEstimatedPortions)),
				EligibleForMealPlans: result.EligibleForMealPlans,
			}
		}

		// The recipes join is an inner one here, so a component whose recipe is
		// archived never reaches this loop at all.
		meal.Components = append(meal.Components, &mealplanning.MealComponent{
			ComponentType: string(result.ComponentMealComponentType),
			Recipe:        recipeSummaryFromSearchForMealsRow(&conversions, result),
			RecipeScale:   conversions.Value(nullable.Float32FromString(result.ComponentRecipeScale)),
		})

		filteredCount = uint64(result.FilteredCount)
		totalCount = uint64(result.TotalCount)
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	if meal != nil {
		data = append(data, meal)
	}

	x = filtering.NewQueryFilteredResult(
		data,
		filteredCount,
		totalCount,
		func(m *mealplanning.Meal) string { return m.ID },
		filter,
	)

	return x, nil
}

// CreateMeal creates a meal in the database.
func (q *repository) createMeal(ctx context.Context, querier database.Tx, input *mealplanning.MealDatabaseCreationInput) (*mealplanning.Meal, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}
	logger := q.logger.WithValue(mealplanningkeys.MealIDKey, input.ID).WithValue("meal.name", input.Name)

	// create the meal.
	if err := q.generatedQuerier.CreateMeal(ctx, querier, &generated.CreateMealParams{
		ID:                   input.ID,
		Name:                 input.Name,
		Description:          input.Description,
		MinEstimatedPortions: nullable.StringFromFloat32(input.MinEstimatedPortions),
		CreatedByUser:        input.CreatedByUser,
		MaxEstimatedPortions: nullable.NullStringFromFloat32Pointer(input.MaxEstimatedPortions),
		EligibleForMealPlans: input.EligibleForMealPlans,
	}); err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "performing meal creation query")
	}

	x := &mealplanning.Meal{
		ID:                   input.ID,
		Name:                 input.Name,
		Description:          input.Description,
		MinEstimatedPortions: input.MinEstimatedPortions,
		MaxEstimatedPortions: input.MaxEstimatedPortions,
		EligibleForMealPlans: input.EligibleForMealPlans,
		CreatedByUser:        input.CreatedByUser,
		CreatedAt:            q.CurrentTime(),
	}

	for _, recipeID := range input.Components {
		if err := q.createMealComponent(ctx, querier, x.ID, recipeID); err != nil {
			return nil, observability.PrepareAndLogError(err, logger, span, "creating meal recipe")
		}
	}

	tracing.AttachToSpan(span, mealplanningkeys.MealIDKey, x.ID)
	logger.Info("meal created")

	return x, nil
}

// CreateMeal creates a meal in the database.
func (q *repository) CreateMeal(ctx context.Context, input *mealplanning.MealDatabaseCreationInput) (*mealplanning.Meal, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}

	var x *mealplanning.Meal
	if err := q.WithTransaction(ctx, func(tx database.Tx) error {
		created, err := q.createMeal(ctx, tx, input)
		if err != nil {
			return observability.PrepareError(err, span, "creating meal")
		}

		x = created

		// The event is another statement in this transaction, so it commits with the
		// rows it describes.
		if emitErr := q.emit(ctx, tx, q.logger, mealplanning.MealCreatedServiceEventType, "", map[string]any{
			mealplanningkeys.MealIDKey: input.ID,
		}); emitErr != nil {
			return observability.PrepareError(emitErr, span, "enqueuing data change event")
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return x, nil
}

// createMealComponent creates a meal component in the database.
func (q *repository) createMealComponent(ctx context.Context, querier database.Tx, mealID string, input *mealplanning.MealComponentDatabaseCreationInput) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	if input == nil {
		return platformerrors.ErrNilInputParameter
	}

	logger, err := guardIDs(logger, span, idArg{mealplanningkeys.MealIDKey, mealID})
	if err != nil {
		return err
	}

	// create the meal.
	if err = q.generatedQuerier.CreateMealComponent(ctx, querier, &generated.CreateMealComponentParams{
		ID:                identifiers.New(),
		BelongsToMeal:     mealID,
		RecipeID:          input.RecipeID,
		MealComponentType: generated.ComponentType(input.ComponentType),
		RecipeScale:       nullable.StringFromFloat32(input.RecipeScale),
	}); err != nil {
		return observability.PrepareAndLogError(err, logger, span, "creating meal component")
	}

	return nil
}

// MarkMealsAsIndexed stamps last_indexed_at on the rows behind the documents an index has taken.
//
// It is the write half of search/sync's Stamper: the ids arrive already coalesced and ordered
// by the batching.Buffer the syncer stamps through, so this is one statement per flush rather
// than one per document. It is deliberately not guarded on archived_at — the syncer applies a
// vanished row as a delete and stamps nothing, and a row archived between apply and flush is
// harmless to stamp.
func (q *repository) MarkMealsAsIndexed(ctx context.Context, ids []string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if len(ids) == 0 {
		return nil
	}

	logger := q.logger.Clone().WithValue("id_count", len(ids))
	tracing.AttachToSpan(span, "id_count", len(ids))

	if _, err := q.generatedQuerier.MarkMealsAsIndexed(ctx, q.writeDB, ids); err != nil {
		return observability.PrepareAndLogError(err, logger, span, "marking meals as indexed")
	}

	return nil
}

// ArchiveMeal archives a meal from the database by its ID.
func (q *repository) ArchiveMeal(ctx context.Context, mealID, userID string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span,
		idArg{mealplanningkeys.MealIDKey, mealID},
		idArg{platformkeys.UserIDKey, userID},
	)
	if err != nil {
		return err
	}

	if err = q.withEvent(ctx, logger, mealplanning.MealArchivedServiceEventType, "", map[string]any{
		mealplanningkeys.MealIDKey: mealID,
	}, func(tx database.Tx) error {
		rowsAffected, archiveErr := q.generatedQuerier.ArchiveMeal(ctx, tx, &generated.ArchiveMealParams{
			CreatedByUser: userID,
			ID:            mealID,
		})
		if archiveErr != nil {
			return observability.PrepareAndLogError(archiveErr, logger, span, "archiving meal")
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

// AddMealImage adds an uploaded media image to a meal.
func (q *repository) AddMealImage(ctx context.Context, mealID, uploadedMediaID, uploadedByUser string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if mealID == "" {
		return platformerrors.ErrInvalidIDProvided
	}
	if uploadedMediaID == "" {
		return platformerrors.ErrEmptyInputProvided
	}
	if uploadedByUser == "" {
		return platformerrors.ErrInvalidIDProvided
	}
	logger := q.logger.WithValue(mealplanningkeys.MealIDKey, mealID)
	tracing.AttachToSpan(span, mealplanningkeys.MealIDKey, mealID)

	if err := q.withEvent(ctx, logger, mealplanning.MealImageCreatedServiceEventType, "", map[string]any{
		mealplanningkeys.MealIDKey:          mealID,
		mealplanningkeys.UploadedMediaIDKey: uploadedMediaID,
	}, func(tx database.Tx) error {
		return q.generatedQuerier.CreateMealImage(ctx, tx, &generated.CreateMealImageParams{
			ID:              identifiers.New(),
			BelongsToMeal:   mealID,
			UploadedMediaID: uploadedMediaID,
			UploadedByUser:  uploadedByUser,
		})
	}); err != nil {
		return observability.PrepareAndLogError(err, logger, span, "creating meal image")
	}

	return nil
}

// mealFromRow maps the meal columns of a by-ID meal read to its domain type, leaving Components
// nil for the caller to hydrate. GetMeal and GetMealsWithIDs select the same columns, so the
// latter's row converts to generated.GetMealRow. The paginated reads cannot come through here:
// each reaches components through a different join, so their rows differ in nullability and
// share no type.
func mealFromRow(conversions *nullable.Conversions, result *generated.GetMealRow) *mealplanning.Meal {
	return &mealplanning.Meal{
		CreatedAt:            result.CreatedAt,
		ArchivedAt:           nullable.TimePointerFromNullTime(result.ArchivedAt),
		LastUpdatedAt:        nullable.TimePointerFromNullTime(result.LastUpdatedAt),
		ID:                   result.ID,
		Description:          result.Description,
		CreatedByUser:        result.CreatedByUser,
		Name:                 result.Name,
		Components:           nil,
		MinEstimatedPortions: conversions.Value(nullable.Float32FromString(result.MinEstimatedPortions)),
		MaxEstimatedPortions: conversions.Value(nullable.Float32PointerFromNullString(result.MaxEstimatedPortions)),
		EligibleForMealPlans: result.EligibleForMealPlans,
	}
}

package mealplanning

import (
	"database/sql"
	"strconv"
	"testing"

	"github.com/primandproper/dinnerdonebetter/backend/internal/repositories/postgres/mealplanning/generated"

	"github.com/primandproper/primitives-go/v3/database/nullable"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecipeSummaryFromGetMealsRow(T *testing.T) {
	T.Parallel()

	T.Run("standard", func(t *testing.T) {
		t.Parallel()

		var conversions nullable.Conversions

		actual := recipeSummaryFromGetMealsRow(&conversions, &generated.GetMealsRow{
			ComponentRecipeMinEstimatedPortions: sql.NullString{String: "2.5", Valid: true},
		})

		require.NoError(t, conversions.Err())
		assert.InDelta(t, 2.5, actual.MinEstimatedPortions, 0)
	})

	T.Run("with a meal that has no recipe", func(t *testing.T) {
		t.Parallel()

		var conversions nullable.Conversions

		actual := recipeSummaryFromGetMealsRow(&conversions, &generated.GetMealsRow{})

		require.NoError(t, conversions.Err())
		assert.Zero(t, actual.MinEstimatedPortions)
		assert.Nil(t, actual.MaxEstimatedPortions)
	})
}

func TestCollecting(T *testing.T) {
	T.Parallel()

	T.Run("standard", func(t *testing.T) {
		t.Parallel()

		var conversions nullable.Conversions

		actual := collecting(&conversions, validPreparationFromListRow)(&generated.GetValidPreparationsRow{
			MaximumVesselCount: sql.NullInt32{Int32: 3, Valid: true},
		})

		require.NoError(t, conversions.Err())
		assert.Equal(t, uint16(3), *actual.MaxVesselCount)
	})

	T.Run("with values that do not fit", func(t *testing.T) {
		t.Parallel()

		var conversions nullable.Conversions

		convert := collecting(&conversions, recipeStepProductFromListRow)
		convert(&generated.GetRecipeStepProductsRow{MaximumItemQuantityValue: sql.NullString{String: "1e99", Valid: true}})
		convert(&generated.GetRecipeStepProductsRow{MaximumStorageDurationInSeconds: sql.NullInt32{Int32: -1, Valid: true}})

		require.ErrorIs(t, conversions.Err(), strconv.ErrRange)
		assert.Len(t, conversions.Err().(interface{ Unwrap() []error }).Unwrap(), 2)
	})
}

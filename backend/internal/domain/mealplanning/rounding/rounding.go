// Package rounding holds the one float rounding mealplanning's quantities use.
package rounding

import "math"

// ToDecimalPlaces rounds half away from zero, in float64 so that a large value
// or a high precision does not overflow.
func ToDecimalPlaces(value float32, precision uint8) float32 {
	multiplier := math.Pow(10, float64(precision))

	return float32(math.Round(float64(value)*multiplier) / multiplier)
}

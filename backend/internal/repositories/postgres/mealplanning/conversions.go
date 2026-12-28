package mealplanning

import (
	"github.com/primandproper/primitives-go/v3/database/nullable"
)

// collecting adapts a row mapper that records its conversion errors to the shape filtering.Drain
// takes, which has nowhere to return one. The caller checks conversions.Err after the drain.
func collecting[Row, T any](conversions *nullable.Conversions, convert func(*nullable.Conversions, Row) *T) func(Row) *T {
	return func(row Row) *T {
		return convert(conversions, row)
	}
}

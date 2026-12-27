package mealplanning

import (
	"database/sql"

	"github.com/primandproper/primitives-go/v3/database/nullable"
)

// WORKAROUND(primitives-go v3): the lossy conversions in database/nullable return an error, which
// cannot be written inside the struct literals this package maps rows with. These keep v2's
// signatures and v2's answers: a value the target cannot hold reads as nil or zero, unreported.
//
// Every column behind them is a NUMERIC or an INTEGER this package wrote from the same Go type, so
// a failure means a row somebody edited by hand. Reporting one means collecting an error across
// each literal, which is a change to every mapper here rather than part of moving to v3.

func float32PointerFromNullString(s sql.NullString) *float32 {
	return orNil(nullable.Float32PointerFromNullString(s))
}

func uint16PointerFromNullInt32(i sql.NullInt32) *uint16 {
	return orNil(nullable.Uint16PointerFromNullInt32(i))
}

func uint32PointerFromNullInt32(i sql.NullInt32) *uint32 {
	return orNil(nullable.Uint32PointerFromNullInt32(i))
}

func uint32PointerFromNullInt64(i sql.NullInt64) *uint32 {
	return orNil(nullable.Uint32PointerFromNullInt64(i))
}

func float32FromString(s string) float32 {
	f, err := nullable.Float32FromString(s)
	if err != nil {
		return 0
	}

	return f
}

func float32FromNullString(s sql.NullString) float32 {
	f, err := nullable.Float32FromNullString(s)
	if err != nil {
		return 0
	}

	return f
}

func nullInt32FromUint32Pointer(i *uint32) sql.NullInt32 {
	n, err := nullable.NullInt32FromUint32Pointer(i)
	if err != nil {
		return sql.NullInt32{}
	}

	return n
}

func orNil[T any](value *T, err error) *T {
	if err != nil {
		return nil
	}

	return value
}

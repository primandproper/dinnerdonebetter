package mealplanning

import (
	"context"
	"database/sql"
	"fmt"

	types "github.com/primandproper/dinnerdonebetter/backend/internal/domain/mealplanning"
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
	_ types.ValidVesselDataManager = (*repository)(nil)
)

// ValidVesselExists fetches whether a valid vessel exists from the database.
func (q *repository) ValidVesselExists(ctx context.Context, validVesselID string) (exists bool, err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.ValidVesselIDKey, validVesselID})
	if err != nil {
		return false, err
	}

	result, err := q.generatedQuerier.CheckValidVesselExistence(ctx, q.readDB, validVesselID)
	if err != nil {
		return false, observability.PrepareAndLogError(err, logger, span, "performing valid vessel existence check")
	}

	return result, nil
}

// GetValidVessel fetches a valid vessel from the database.
func (q *repository) GetValidVessel(ctx context.Context, validVesselID string) (*types.ValidVessel, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.ValidVesselIDKey, validVesselID})
	if err != nil {
		return nil, err
	}

	result, err := q.generatedQuerier.GetValidVessel(ctx, q.readDB, validVesselID)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "getting valid vessels")
	}

	var conversions nullable.Conversions

	validVessel := &types.ValidVessel{
		CreatedAt:     result.CreatedAt,
		ArchivedAt:    nullable.TimePointerFromNullTime(result.ArchivedAt),
		LastUpdatedAt: nullable.TimePointerFromNullTime(result.LastUpdatedAt),
		CapacityUnit: &types.ValidMeasurementUnit{
			CreatedAt:     result.ValidMeasurementUnitCreatedAt.Time,
			LastUpdatedAt: nullable.TimePointerFromNullTime(result.ValidMeasurementUnitLastUpdatedAt),
			ArchivedAt:    nullable.TimePointerFromNullTime(result.ValidMeasurementUnitArchivedAt),
			Name:          result.ValidMeasurementUnitName.String,
			IconPath:      result.ValidMeasurementUnitIconPath.String,
			ID:            result.ValidMeasurementUnitID.String,
			Description:   result.ValidMeasurementUnitDescription.String,
			PluralName:    result.ValidMeasurementUnitPluralName.String,
			Slug:          result.ValidMeasurementUnitSlug.String,
			Volumetric:    nullable.BoolFromNullBool(result.ValidMeasurementUnitVolumetric),
			Universal:     result.ValidMeasurementUnitUniversal.Bool,
			Metric:        result.ValidMeasurementUnitMetric.Bool,
			Imperial:      result.ValidMeasurementUnitImperial.Bool,
		},
		IconPath:                       result.IconPath,
		PluralName:                     result.PluralName,
		Description:                    result.Description,
		Name:                           result.Name,
		Slug:                           result.Slug,
		Shape:                          string(result.Shape),
		ID:                             result.ID,
		WidthInMillimeters:             conversions.Value(nullable.Float32FromNullString(result.WidthInMillimeters)),
		LengthInMillimeters:            conversions.Value(nullable.Float32FromNullString(result.LengthInMillimeters)),
		HeightInMillimeters:            conversions.Value(nullable.Float32FromNullString(result.HeightInMillimeters)),
		Capacity:                       conversions.Value(nullable.Float32FromString(result.Capacity)),
		IncludeInGeneratedInstructions: result.IncludeInGeneratedInstructions,
		DisplayInSummaryLists:          result.DisplayInSummaryLists,
		UsableForStorage:               result.UsableForStorage,
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return validVessel, nil
}

// GetRandomValidVessel fetches a valid vessel from the database.
func (q *repository) GetRandomValidVessel(ctx context.Context) (*types.ValidVessel, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	result, err := q.generatedQuerier.GetRandomValidVessel(ctx, q.readDB)
	if err != nil {
		return nil, observability.PrepareError(err, span, "querying for random valid vessel")
	}

	var conversions nullable.Conversions

	validVessel := &types.ValidVessel{
		CreatedAt:     result.CreatedAt,
		ArchivedAt:    nullable.TimePointerFromNullTime(result.ArchivedAt),
		LastUpdatedAt: nullable.TimePointerFromNullTime(result.LastUpdatedAt),
		CapacityUnit: &types.ValidMeasurementUnit{
			CreatedAt:     result.CreatedAt,
			LastUpdatedAt: nullable.TimePointerFromNullTime(result.LastUpdatedAt),
			ArchivedAt:    nullable.TimePointerFromNullTime(result.ArchivedAt),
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
		IconPath:                       result.IconPath,
		PluralName:                     result.PluralName,
		Description:                    result.Description,
		Name:                           result.Name,
		Slug:                           result.Slug,
		Shape:                          string(result.Shape),
		ID:                             result.ID,
		WidthInMillimeters:             conversions.Value(nullable.Float32FromNullString(result.WidthInMillimeters)),
		LengthInMillimeters:            conversions.Value(nullable.Float32FromNullString(result.LengthInMillimeters)),
		HeightInMillimeters:            conversions.Value(nullable.Float32FromNullString(result.HeightInMillimeters)),
		Capacity:                       conversions.Value(nullable.Float32FromString(result.Capacity)),
		IncludeInGeneratedInstructions: result.IncludeInGeneratedInstructions,
		DisplayInSummaryLists:          result.DisplayInSummaryLists,
		UsableForStorage:               result.UsableForStorage,
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareError(conversionErr, span, "converting query results")
	}

	return validVessel, nil
}

// SearchForValidVessels fetches a valid vessel from the database.
func (q *repository) SearchForValidVessels(ctx context.Context, query string, filter *filtering.QueryFilter) (*filtering.QueryFilteredResult[types.ValidVessel], error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	if query == "" {
		return nil, platformerrors.ErrEmptyInputProvided
	}
	logger = logger.WithValue(platformkeys.SearchQueryKey, query)
	tracing.AttachToSpan(span, mealplanningkeys.ValidVesselIDKey, query)

	filter, logger = filtering.Observe(ctx, logger, filter)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.SearchForValidVessels(ctx, q.readDB, &generated.SearchForValidVesselsParams{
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
		return nil, observability.PrepareError(err, span, "querying for valid vessel")
	}

	var (
		data                      = []*types.ValidVessel{}
		filteredCount, totalCount uint64
	)

	var conversions nullable.Conversions

	for _, result := range results {
		validVessel := validVesselFromListRow(&conversions, (*generated.GetValidVesselsRow)(result))

		if result.CapacityUnit.Valid && result.CapacityUnit.String != "" {
			validVessel.CapacityUnit, err = q.GetValidMeasurementUnit(ctx, result.CapacityUnit.String)
			if err != nil {
				return nil, observability.PrepareAndLogError(err, logger, span, "getting valid measurement unit")
			}
		}

		data = append(data, validVessel)
		filteredCount = uint64(result.FilteredCount)
		totalCount = uint64(result.TotalCount)
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	if len(data) == 0 {
		return nil, sql.ErrNoRows
	}

	x := filtering.NewQueryFilteredResult(data, filteredCount, totalCount, func(vv *types.ValidVessel) string { return vv.ID }, filter)

	return x, nil
}

// GetValidVessels fetches a list of valid vessels from the database that meet a particular filter.
func (q *repository) GetValidVessels(ctx context.Context, filter *filtering.QueryFilter) (x *filtering.QueryFilteredResult[types.ValidVessel], err error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	filter, logger = filtering.Observe(ctx, logger, filter)

	filterArgs := filtering.ToSQLArgs(filter)

	results, err := q.generatedQuerier.GetValidVessels(ctx, q.readDB, &generated.GetValidVesselsParams{
		CreatedBefore:   filterArgs.CreatedBefore,
		CreatedAfter:    filterArgs.CreatedAfter,
		UpdatedBefore:   filterArgs.UpdatedBefore,
		UpdatedAfter:    filterArgs.UpdatedAfter,
		PageCursor:      filterArgs.Cursor,
		ResultLimit:     filterArgs.ResultLimit,
		IncludeArchived: filterArgs.IncludeArchived,
	})
	if err != nil {
		return nil, observability.PrepareError(err, span, "querying for valid vessels")
	}

	var (
		data          []*types.ValidVessel
		filteredCount uint64
		totalCount    uint64
	)

	var conversions nullable.Conversions

	for _, result := range results {
		if totalCount == 0 {
			filteredCount = uint64(result.FilteredCount)
			totalCount = uint64(result.TotalCount)
		}
		validVessel := validVesselFromListRow(&conversions, result)

		if result.CapacityUnit.Valid && result.CapacityUnit.String != "" {
			validVessel.CapacityUnit, err = q.GetValidMeasurementUnit(ctx, result.CapacityUnit.String)
			if err != nil {
				return nil, observability.PrepareAndLogError(err, logger, span, "getting valid measurement unit")
			}
		}

		data = append(data, validVessel)
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	x = filtering.NewQueryFilteredResult(
		data,
		filteredCount,
		totalCount,
		func(vv *types.ValidVessel) string { return vv.ID },
		filter,
	)

	return x, nil
}

// GetValidVesselsWithIDs fetches a list of valid vessels from the database that meet a particular filter.
func (q *repository) GetValidVesselsWithIDs(ctx context.Context, ids []string) ([]*types.ValidVessel, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger := q.logger.Clone()

	if len(ids) == 0 {
		return nil, sql.ErrNoRows
	}

	results, err := q.generatedQuerier.GetValidVesselsWithIDs(ctx, q.readDB, ids)
	if err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "executing valid vessels id list retrieval query")
	}

	validVessels := []*types.ValidVessel{}
	var conversions nullable.Conversions

	for _, result := range results {
		validVessels = append(validVessels, &types.ValidVessel{
			CreatedAt:     result.CreatedAt,
			ArchivedAt:    nullable.TimePointerFromNullTime(result.ArchivedAt),
			LastUpdatedAt: nullable.TimePointerFromNullTime(result.LastUpdatedAt),
			CapacityUnit: &types.ValidMeasurementUnit{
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
			IconPath:                       result.IconPath,
			PluralName:                     result.PluralName,
			Description:                    result.Description,
			Name:                           result.Name,
			Slug:                           result.Slug,
			Shape:                          string(result.Shape),
			ID:                             result.ID,
			WidthInMillimeters:             conversions.Value(nullable.Float32FromNullString(result.WidthInMillimeters)),
			LengthInMillimeters:            conversions.Value(nullable.Float32FromNullString(result.LengthInMillimeters)),
			HeightInMillimeters:            conversions.Value(nullable.Float32FromNullString(result.HeightInMillimeters)),
			Capacity:                       conversions.Value(nullable.Float32FromString(result.Capacity)),
			IncludeInGeneratedInstructions: result.IncludeInGeneratedInstructions,
			DisplayInSummaryLists:          result.DisplayInSummaryLists,
			UsableForStorage:               result.UsableForStorage,
		})
	}

	if conversionErr := conversions.Err(); conversionErr != nil {
		return nil, observability.PrepareAndLogError(conversionErr, logger, span, "converting query results")
	}

	return validVessels, nil
}

// ScanValidVesselIDsForReindex returns up to limit IDs sorting strictly after `after`, in ascending byte order.
//
// It is the source half of a search reindex: searchsync.Reindexer walks this to find every
// document that should exist, and prunes the index of anything it does not name. It replaces
// the "IDs that need indexing" sampler platform-go v10 removed, which asked a different and
// weaker question — which rows look stale — and could only ever be probabilistically right,
// because a row the sampler had not reached was a row the index was wrong about.
func (q *repository) ScanValidVesselIDsForReindex(ctx context.Context, after string, limit int) ([]string, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	results, err := q.generatedQuerier.ScanValidVesselIDsForReindex(ctx, q.readDB, &generated.ScanValidVesselIDsForReindexParams{
		ReindexCursor: after,
		ResultLimit:   limit,
	})
	if err != nil {
		return nil, observability.PrepareError(err, span, "executing valid vessels reindex scan query")
	}

	return results, nil
}

// CreateValidVessel creates a valid vessel in the database.
func (q *repository) CreateValidVessel(ctx context.Context, input *types.ValidVesselDatabaseCreationInput) (*types.ValidVessel, error) {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if input == nil {
		return nil, platformerrors.ErrNilInputParameter
	}
	logger := q.logger.WithValue(mealplanningkeys.ValidVesselIDKey, input.ID)

	// create the valid vessel.
	if err := q.withEvent(ctx, logger, types.ValidVesselCreatedServiceEventType, "", map[string]any{
		mealplanningkeys.ValidVesselIDKey: input.ID,
	}, func(tx database.Tx) error {
		return q.generatedQuerier.CreateValidVessel(ctx, tx, &generated.CreateValidVesselParams{
			Slug:                           input.Slug,
			ID:                             input.ID,
			PluralName:                     input.PluralName,
			Description:                    input.Description,
			IconPath:                       input.IconPath,
			Shape:                          generated.VesselShape(input.Shape),
			Name:                           input.Name,
			Capacity:                       nullable.StringFromFloat32(input.Capacity),
			CapacityUnit:                   nullable.NullStringFromStringPointer(input.CapacityUnitID),
			WidthInMillimeters:             nullable.NullStringFromFloat32(input.WidthInMillimeters),
			LengthInMillimeters:            nullable.NullStringFromFloat32(input.LengthInMillimeters),
			HeightInMillimeters:            nullable.NullStringFromFloat32(input.HeightInMillimeters),
			IncludeInGeneratedInstructions: input.IncludeInGeneratedInstructions,
			DisplayInSummaryLists:          input.DisplayInSummaryLists,
			UsableForStorage:               input.UsableForStorage,
		})
	}); err != nil {
		return nil, observability.PrepareAndLogError(err, logger, span, "performing valid vessel creation query")
	}

	x := &types.ValidVessel{
		ID:                             input.ID,
		Name:                           input.Name,
		PluralName:                     input.PluralName,
		Description:                    input.Description,
		IconPath:                       input.IconPath,
		Slug:                           input.Slug,
		Shape:                          input.Shape,
		WidthInMillimeters:             input.WidthInMillimeters,
		LengthInMillimeters:            input.LengthInMillimeters,
		HeightInMillimeters:            input.HeightInMillimeters,
		Capacity:                       input.Capacity,
		IncludeInGeneratedInstructions: input.IncludeInGeneratedInstructions,
		DisplayInSummaryLists:          input.DisplayInSummaryLists,
		UsableForStorage:               input.UsableForStorage,
		CreatedAt:                      q.CurrentTime(),
	}

	if input.CapacityUnitID != nil {
		x.CapacityUnit = &types.ValidMeasurementUnit{ID: *input.CapacityUnitID}
	}

	tracing.AttachToSpan(span, mealplanningkeys.ValidVesselIDKey, x.ID)
	logger.Info("valid vessel created")

	return x, nil
}

// UpdateValidVessel updates a particular valid vessel.
func (q *repository) UpdateValidVessel(ctx context.Context, updated *types.ValidVessel) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if updated == nil {
		return platformerrors.ErrNilInputParameter
	}
	logger := q.logger.WithValue(mealplanningkeys.ValidVesselIDKey, updated.ID)
	tracing.AttachToSpan(span, mealplanningkeys.ValidVesselIDKey, updated.ID)

	if updated.CapacityUnit == nil {
		return fmt.Errorf("capacity unit: %w", platformerrors.ErrNilInputParameter)
	}

	if err := q.withEvent(ctx, logger, types.ValidVesselUpdatedServiceEventType, "", map[string]any{
		mealplanningkeys.ValidVesselIDKey: updated.ID,
	}, func(tx database.Tx) error {
		_, updateErr := q.generatedQuerier.UpdateValidVessel(ctx, tx, &generated.UpdateValidVesselParams{
			Name:                           updated.Name,
			PluralName:                     updated.PluralName,
			Description:                    updated.Description,
			IconPath:                       updated.IconPath,
			UsableForStorage:               updated.UsableForStorage,
			Slug:                           updated.Slug,
			DisplayInSummaryLists:          updated.DisplayInSummaryLists,
			IncludeInGeneratedInstructions: updated.IncludeInGeneratedInstructions,
			Capacity:                       nullable.StringFromFloat32(updated.Capacity),
			CapacityUnit:                   nullable.NullStringFromString(updated.CapacityUnit.ID),
			WidthInMillimeters:             nullable.NullStringFromFloat32(updated.WidthInMillimeters),
			LengthInMillimeters:            nullable.NullStringFromFloat32(updated.LengthInMillimeters),
			HeightInMillimeters:            nullable.NullStringFromFloat32(updated.HeightInMillimeters),
			Shape:                          generated.VesselShape(updated.Shape),
			ID:                             updated.ID,
		})

		return updateErr
	}); err != nil {
		return observability.PrepareAndLogError(err, logger, span, "updating valid vessel")
	}

	logger.Info("valid vessel updated")

	return nil
}

// MarkValidVesselsAsIndexed stamps last_indexed_at on the rows behind the documents an index has taken.
//
// It is the write half of search/sync's Stamper: the ids arrive already coalesced and ordered
// by the batching.Buffer the syncer stamps through, so this is one statement per flush rather
// than one per document. It is deliberately not guarded on archived_at — the syncer applies a
// vanished row as a delete and stamps nothing, and a row archived between apply and flush is
// harmless to stamp.
func (q *repository) MarkValidVesselsAsIndexed(ctx context.Context, ids []string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	if len(ids) == 0 {
		return nil
	}

	logger := q.logger.Clone().WithValue("id_count", len(ids))
	tracing.AttachToSpan(span, "id_count", len(ids))

	if _, err := q.generatedQuerier.MarkValidVesselsAsIndexed(ctx, q.writeDB, ids); err != nil {
		return observability.PrepareAndLogError(err, logger, span, "marking valid vessels as indexed")
	}

	return nil
}

// ArchiveValidVessel archives a valid vessel from the database by its ID.
func (q *repository) ArchiveValidVessel(ctx context.Context, validVesselID string) error {
	ctx, span := q.tracer.StartSpan(ctx)
	defer span.End()

	logger, err := guardIDs(q.logger.Clone(), span, idArg{mealplanningkeys.ValidVesselIDKey, validVesselID})
	if err != nil {
		return err
	}

	return q.withEvent(ctx, logger, types.ValidVesselArchivedServiceEventType, "", map[string]any{
		mealplanningkeys.ValidVesselIDKey: validVesselID,
	}, func(tx database.Tx) error {
		rowsAffected, archiveErr := q.generatedQuerier.ArchiveValidVessel(ctx, tx, validVesselID)
		if archiveErr != nil {
			return observability.PrepareAndLogError(archiveErr, logger, span, "archiving valid vessel")
		}

		if rowsAffected == 0 {
			return sql.ErrNoRows
		}

		return nil
	})
}

// validVesselFromListRow maps a paginated valid vessel row to its domain type, without its capacity
// unit: these rows carry only the unit's ID, and the callers fetch the unit themselves. The search
// row converts to generated.GetValidVesselsRow, so both paginated reads come through here.
//
// The by-ID, random and with-IDs reads each map the joined capacity unit differently, so they keep
// their own literals.
func validVesselFromListRow(conversions *nullable.Conversions, result *generated.GetValidVesselsRow) *types.ValidVessel {
	return &types.ValidVessel{
		CreatedAt:                      result.CreatedAt,
		ArchivedAt:                     nullable.TimePointerFromNullTime(result.ArchivedAt),
		LastUpdatedAt:                  nullable.TimePointerFromNullTime(result.LastUpdatedAt),
		IconPath:                       result.IconPath,
		PluralName:                     result.PluralName,
		Description:                    result.Description,
		Name:                           result.Name,
		Slug:                           result.Slug,
		Shape:                          string(result.Shape),
		ID:                             result.ID,
		WidthInMillimeters:             conversions.Value(nullable.Float32FromNullString(result.WidthInMillimeters)),
		LengthInMillimeters:            conversions.Value(nullable.Float32FromNullString(result.LengthInMillimeters)),
		HeightInMillimeters:            conversions.Value(nullable.Float32FromNullString(result.HeightInMillimeters)),
		Capacity:                       conversions.Value(nullable.Float32FromString(result.Capacity)),
		IncludeInGeneratedInstructions: result.IncludeInGeneratedInstructions,
		DisplayInSummaryLists:          result.DisplayInSummaryLists,
		UsableForStorage:               result.UsableForStorage,
	}
}

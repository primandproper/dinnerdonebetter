Now the other direction. `SearchForValidIngredients` is a thin handler, and the three things it does each constrain what a client can ask of the index.

**It decodes the filter.** `decodeQueryFilter` turns the proto filter into a `filtering.QueryFilter`: page size (50 when omitted, clamped at 250) and an opaque cursor. `archivedIfHeld` decides whether the caller may ask for archived rows. On the index path that decision has no effect, because the hydration query in the next step always excludes archived rows.

**It passes `request.UseSearchService` straight through.** The client chooses the backend per request. `false` runs the repository's `SearchForValidIngredients` SQL, and `true` goes to the index. `docs/search-pagination.md` is the contract for what that means to a paging client: the cursor is the last row's ID on one path and an index-issued token on the other, the two are not interchangeable, and a client must keep the flag constant for a whole walk.

**It maps a manager error to `codes.Internal` only by default.** `PrepareAndLogGRPCStatus` (primitives-go's `errors/grpc`) runs `MapToGRPC` first, which consults the central mapper before any default. The pagination doc names the two sentinels that matter here: a cursor the index did not issue becomes `InvalidArgument`, and paging past Elasticsearch's result window becomes `OutOfRange`. The doc explains why the second is not an empty last page: "there are no more results" and "we will not serve results this deep" are different facts.

The response carries whole `ValidIngredient` records and a `pagination` block. Unlike recipe and meal searches, which return summaries to stay inside the 4 MiB gRPC message bound, a valid ingredient is flat and is returned whole.

The call to follow is `s.mealPlanningManager.SearchValidIngredients`.

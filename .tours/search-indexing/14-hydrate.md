With `useSearchService` set, the whole read is the `searchpagination.Hydrated` call (primitives-go's `search/pagination`). It does two things in order:

1. **Ask the index for one page.** The query string, the filter's page size as the limit, and the filter's cursor go to `m.validIngredientSearchIndex`, a client the manager built at construction from the API's text search config, for the same index name the Syncer writes. Hits come back as `ValidIngredientSearchSubset` values: the five-field document from the source step.
2. **Hydrate from Postgres.** The hit IDs go to `m.db.GetValidIngredientsWithIDs`, and the rows it returns are the response.

So the index decides which IDs match and the database decides what each result is. Everything the tour said about staleness lands here:

- **A stale document body is never shown.** The client sees the row, not the document. Staleness can only affect which rows match and how they rank.
- **A stranded document is filtered out.** `GetValidIngredientsWithIDs` selects `archived_at IS NULL`, so a hit for an archived row hydrates to nothing and the page comes back one short. That is the cost of the lost delete from the edge case: a shorter page, not a wrong result.
- **A row the index has not heard about is absent** until its event is applied or the rebuild reaches it.
- **Relevance order is not preserved.** The page is in the order the hydration query returns, and that query has no `ORDER BY`. `Hydrated`'s own comment says restoring relevance order is the hydrate function's job where it matters.

Pagination, as the result carries it: the cursor is the index's token and is empty only when the index says the set is exhausted, the total is reported as 0 (unknown), and a short page is not the end. Both backends cap a page at 200, and hydration can shorten one further. An empty page of hits skips the repository call entirely.

There is no database fallback on this path. The pagination doc lists valid ingredients among the seven index-backed searches that surface index errors directly; only `SearchRecipes` and `SearchMeals` fall back to SQL when the index errors or returns an empty first page. With the `noop` provider from the provider step, an index-backed valid ingredient search returns an empty page and no error (the noop index answers every search with zero hits), so a local client that wants results sends `useSearchService: false`.

After hydration the loop attaches media to each ingredient, a read through platform's media registry that is outside this tour.

That closes the loop: the ID a repository write put in a context map is the ID the rule read, the ID the outbox keyed on, the ID the Syncer fetched and indexed under, and the ID this function hands back to the same repository.

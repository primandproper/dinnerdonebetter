The whole definition of "a valid ingredient document" is these four arguments: the index name, how to read one row (`repo.GetValidIngredient`), how to page over IDs for a rebuild (`repo.ScanValidIngredientIDsForReindex`), and how to turn a row into what is indexed (`ConvertValidIngredientToValidIngredientSearchSubset`).

The converter keeps five fields: `id`, `name`, `pluralName`, `description` and `shoppingSuggestions`. Allergen flags, storage temperatures and the rest are not in the index, so they are not searchable and a change to only those fields still reindexes an identical document.

When the pool hands the Syncer an event, platform's `Syncer.apply` does one of two things:

- **`delete`**: remove the document by ID. No read.
- **`upsert`**: call the source's `Fetch` with the ID, which calls `GetValidIngredient` and the converter, then write the result to the index and hand the ID to the stamp buffer.

The upsert never uses anything from the event but the ID. That one indirection is the delivery story:

- **A duplicate** (relay republish, pool retry) reads the row again and writes the same document again.
- **Events out of order** each index the row as it is when they are applied, not as it was when they were written. Whichever lands last writes current state.
- **The cost** is one Postgres read per event. Platform's documentation calls that read the thing the correctness rests on.

Honest limits. The target contract is last-write-wins by ID, and two handlers can hold the same ID at once, so a handler that read the row just before a newer commit and wrote just after a faster handler can leave the older body in place. Nothing in the pipeline detects that; the next write to the row or the rebuild corrects it. Also, the fetch goes through the repository's `readDB`. If the reader connection is ever a replica that lags the writer, the read-back can see the row from before the change that caused the event.

`syncsource.Source` implements the rebuild's scan in terms of this same fetch, so the change feed and the rebuild cannot produce differently shaped documents. The package comment notes this replaced a 200-line switch over an index-type string with eight declarations the compiler checks.

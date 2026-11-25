Suppose an operator updates an ingredient and archives it a moment later, and the async worker is behind. Two index events are in flight for one document ID: an `upsert` from the update and a `delete` from the archive (`ArchiveValidIngredient` emits `valid_ingredient_archived`, and that rule's op is `OpDelete`).

**In order.** The upsert is applied first. Its fetch lands here, in `GetValidIngredient`. The generated query selects `WHERE archived_at IS NULL`, the row is already archived, and the query returns `sql.ErrNoRows`. `syncsource.Source.Fetch` treats that as "the row is gone" and omits it. The Syncer sees zero documents for an upsert, counts it in `search_sync_documents_vanished`, and deletes the document. Then the delete event arrives and deletes an absent document, which is not an error. Result: no document.

**Out of order.** The delete is applied first and removes the document. The upsert arrives late, fetches, finds nothing, and deletes again. Result: no document.

Both orders converge because archived rows are invisible to the fetch. That is a property of this query, not of platform: the same filter is on the reindex scan (`ScanValidIngredientIDsForReindex`) and on the read side's hydration query.

Three things follow from the code as written:

- **The vanished path logs an error.** `GetValidIngredient` wraps every failure with `PrepareAndLogError`, so each upsert that finds an archived row writes an error-level log line here before the source swallows it as expected. The metric is the accurate signal; the log line is noise.
- **Stamps are not guarded on `archived_at`.** `MarkValidIngredientsAsIndexed` lower in this file says so deliberately: a vanished row stamps nothing, and a row archived between the index write and the buffered flush is harmless to stamp.
- **The dangerous event to lose is the delete, not the upsert.** If the archive's delete event dead-letters and no upsert for that ID follows it, the document stays in the index. The next two steps cover what that does and does not break.

There is no un-archive path that emits an event for valid ingredients in this file, so a document does not need to come back after a delete.

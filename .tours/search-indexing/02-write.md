`UpdateValidIngredient` passes `withEvent` four things besides the SQL closure: a logger, the event type `valid_ingredient_updated`, an account ID, and a one-entry context map holding the row's ID under `ValidIngredientIDKey`.

That map is the whole of this write's contribution to search. The key it uses is the contract with the rule table two steps on: the rule for this event type names the same key, and the document ID is read from under it.

Nothing in this function says the write owes an index event, and that is deliberate. The `internal/indexevents` package comment records what this replaced: every repository method that touched an indexed entity used to pass `WithIndexUpsert` or `WithIndexDelete` by hand, at forty call sites, and one that forgot compiled, reviewed clean and left the index stale until the next rebuild. The obligation was moved off the call site so it cannot be omitted.

The account ID is `""` because the enumeration tables are global catalog data owned by no account (the comment on `withEvent` says so).

`CreateValidIngredient` and `ArchiveValidIngredient` in this file have the same shape with their own event types. The archive one matters later.

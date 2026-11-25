A rule is four values: the event type it matches, the topic the derived event is published to, the context key the document ID travels under, and the operation. The `rule` helper at the top of this file passes the index name as the topic, so `IndexTypeValidIngredients` (`"valid_ingredients"`) is at once the index's name and the queue topic its events arrive on.

For the update this tour follows, the middle row matches: `valid_ingredient_updated`, read `ValidIngredientIDKey` out of the context, upsert. The side effect emits a `searchsync.Event` with three fields (`documentID`, `op`, `occurredAt`) as an outbox message on topic `valid_ingredients`, keyed by the document ID. The event names the row. It does not carry the row.

Three properties of the table worth holding:

- **A matched rule with no ID fails the write.** If the context has no string under the rule's key, the side effect returns `ErrMissingDocumentID` and the caller's transaction rolls back. The `indexevents` comment gives the reason: skipping would put back the silent staleness this design removes.
- **An event type with no row derives nothing**, which is the normal case for most events.
- **Created and updated are both upserts; only archiving the indexed entity is a delete.** The comment on `IndexRules` spells out the two traps for recipes: archiving a recipe step is an upsert of the recipe (the document changes, it does not go away), and every recipe sub-entity row reads `RecipeIDKey`, because the recipe document embeds their names.

Each domain keeps its own rows beside its index names. `internal/indexevents` only concatenates the tables (identity's users index, then meal planning's eight), and platform refuses a duplicate row at construction, so no row can shadow another.

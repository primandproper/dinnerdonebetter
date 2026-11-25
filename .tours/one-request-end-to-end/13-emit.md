The last statement inside the transaction is `q.emit(ctx, tx, logger, mealplanning.RecipeCreatedServiceEventType, "", ...)`, and this is `emit`. The comment at the call site gives the reason it is in the closure: the event is another statement in this transaction, so it commits with the rows it describes.

Two lines, two decisions.

**The payload.** `datachanges.Event` builds this application's `datachanges.Message`: the event type, the context map (here just the recipe's ID), and the user and account read off the session on the context. `CreateRecipe` passes `""` for the account. In `Event` an empty argument does not clear the account, it only declines to override it, so the message keeps the session's active account.

**The scope.** `datachanges.Scope(msg.AccountID)` becomes the `tenancy.Scope` handed to platform's `webhooks.Emitter`. So a recipe, which no account owns, still emits its event in the scope of the account the creator was signed into. This is the third place the token's account reaches. The emitter writes the envelope to the outbox and fans the event out to that scope's webhook subscribers, all on `tx`.

**No audit entry.** `emit` announces; it does not audit. The audited path is `record`, a few lines below in this file, which hands platform's `recording.Recorder` the audit entries and the event together. `CreateRecipe` calls `emit`, so creating a recipe leaves an outbox event and nothing in the audit log. Meal plan writes take the other path: `CreateMealPlan` in `meal_plans.go` calls `record` with an audit entry for the plan and one for each event created with it, and what those writes go on to do is the sibling tour on the meal planning lifecycle. `TestEveryWriteIsRecorded` holds every exported write in this package to one of the two.

**What the event sets off.** Nothing here mentions the search index, deliberately. The struct comment above says the index obligation is registered on the outbox writer and derived from this event; `recipe_created` is a rule in `internal/domain/mealplanning/searchindex/rules.go` that upserts the recipe's document. [How a row reaches the search index](docent:tour/search-indexing.tour#write) follows it from there.

After the closure returns nil the transaction commits, and the request unwinds: repository, manager (which reads the recipe back), handler, interceptors, SvelteKit, and a redirect to `/recipes/<id>`.

The manager is where the rules live. Everything in this function is either a check or a conversion until the two repository calls at the bottom.

A creation passes two gates, and the comment in the middle of the function explains the split:

1. **`input.ValidateWithContext`**: rules about the request's own shape, needing no read. A recipe with fewer than two steps stops here.
2. **`m.checkRecipeForCreation`** (in `recipe_validation.go`): rules that need a read. It checks that the bridge rows a step names agree with the step, and that the recipes this one draws products from do not, somewhere down the line, draw on it.

Both gates join their error with `mealplanning.ErrInvalidRecipeInput` using `%w: %w`. The comment says why it is joined and not replaced: the sentinel is what the error mapper reads to answer `InvalidArgument`, and the validation's own message is what says which rule broke. A caller needs both.

Between the gates:

- `ValidateRecipeCreationRequestInputIsDAG` rejects a recipe whose steps depend on each other in a cycle.
- The converter builds the `RecipeDatabaseCreationInput` and mints the recipe's ID (`identifiers.New()`), so the ID exists before any SQL runs and is on the span and the logger from here down.
- `convertedInput.CreatedByUser = creatorID` is where the session's user, passed down by the handler, lands on the row.

Then the write, `m.db.CreateRecipe`, and a second call, `m.db.GetRecipe`, whose result is what the caller receives. `m.db` is the `mealplanning.Repository` interface. The two calls are separate: the write commits inside the first, and the read-back runs afterwards on the repository's reader connection, outside that transaction.

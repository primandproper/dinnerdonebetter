The repository method, and the first line of SQL. `q.WithTransaction` is the embedded `database.Client`'s, so **the repository opens the transaction**. That is the opposite of platform-go's store convention, where a write takes the caller's `database.Tx`. The consequence is visible one layer up: the manager cannot put two repository writes in one transaction, and anything that must be atomic with the recipe has to happen inside this closure.

Quite a lot does. Past the highlighted range, on the same `tx`:

- every step, through `q.createRecipeStep`, which also writes the step's ingredients, products and the rest of its children;
- every prep task;
- a meal wrapping the recipe, when the input asked for one (`AlsoCreateMeal`);
- the data change event, which is the next step.

A recipe is therefore all-or-nothing across every table it touches.

`q.generatedQuerier.CreateRecipe(ctx, tx, ...)` is sqlc output. The statement is in `sqlc_queries/recipes.generated.sql`, which is itself rendered by `cmd/tools/codegen/queries` and compiled by `make querier`. Neither layer is edited by hand.

Why hand-written methods over generated queries at all: `backend/docs/writing_go.md` ("Should This Be Generic?") records that a generic CRUD kit was built, vetted and rejected, and that a store platform does not ship is hand-rolled against sqlc the way this package is.

One detail in the parameters: `Status: mealplanning.RecipeStatusSubmitted`. The status is not taken from the input, so every created recipe starts as submitted whatever the client sent. `ListRecipes` in the manager defaults to approved recipes, so a new recipe is absent from that default listing until its status changes.

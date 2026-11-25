This line is the contract both ends were generated from. `make proto`, run from the repo root, turns the files in `proto/mealplanning/` into three clients and one server interface:

- Go, under `backend/internal/grpc/generated/` (the server interface the handler implements);
- TypeScript, under `frontend/packages/api-client/src/` (the method definition from the last step);
- Swift, under `ios/ios/Generated/`.

The messages are in `mealplanning_service_types.proto` beside this file. `CreateRecipeRequest` has exactly one field, `RecipeCreationRequestInput input`, and `CreateRecipeResponse` returns the created `Recipe` with a `ResponseDetails` carrying the trace ID.

What the request does not have is the point. There is no field for who is asking and none for which account they are acting in. A client cannot name either, so both have to come from the token, and the next four steps are where that happens.

The full method name this line produces, `/mealplanning.MealPlanningService/CreateRecipe`, is also a key: the permission table and the interceptors look the method up by that string.

`CLAUDE.md` states that nothing is deployed and there are no downstream consumers, so a breaking change to this surface costs nothing in compatibility terms.

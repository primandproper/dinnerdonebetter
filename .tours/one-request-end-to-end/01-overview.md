This tour follows one write from a button in a web app to the rows it commits, in the order the data moves: a SvelteKit form action, the gRPC call it makes, the proto contract, the interceptor chain, the service handler, the domain manager, the repository, and the event that leaves in the same transaction.

The write is **creating a recipe**, `MealPlanningService.CreateRecipe`, submitted from the admin app's `/recipes/new` page.

Why that one, and not a meal plan or a vote: the consumer web app triggers no mealplanning write today. Its meal plan pages are static pointers to the iOS app, its `/api/mealplanning/*` routes are all searches, and although `frontend/consumer/src/lib/grpc/clients.ts` declares a `createRecipe` binding, no consumer route calls it. Creating a recipe from the admin app is the only mealplanning write with a complete browser-to-database path. Both web apps build their calls from the same shared package, so everything from the client binding onward is what a consumer write will look like once one exists.

By the end you should be able to say:

- where the login lives in a web request, and why the browser never holds a token;
- which interceptor decides who is calling and which decides what they may do;
- where the account a request acts in comes from, given that no request message names one;
- which layer opens the transaction for a mealplanning write, and what commits inside it;
- how a domain error picks its gRPC code without the handler naming it.

One thing to know before starting: `CreateRecipe` announces itself with a data change event and writes no audit entry. The step on the way out shows where an audited write differs.

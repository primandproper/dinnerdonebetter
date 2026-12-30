The same service has a second client. The iOS app reaches `MealPlanningService` through generated Swift stubs (`client.mealPlanning` in `ios/ios/Services/Networking/Client.swift`), and every authenticated call goes through this one function.

It plays the role `createCaller` plays in the web apps: the `Session` supplies the credentials as call metadata, refreshing ahead of expiry and retrying once on `UNAUTHENTICATED`. Two things differ. The app is the gRPC client itself, with no server in between, so the device holds the token. And mutations are never retried (`idempotent` defaults to `false`), so a write is not silently sent twice.

The iOS app does not call `CreateRecipe`. Its mealplanning writes, such as `createMealPlan` in `CreateMealPlanViewModel.swift`, arrive at the interceptor chain exactly as this tour's request did and take the same path from there: session, permission table, handler, manager, repository, event.

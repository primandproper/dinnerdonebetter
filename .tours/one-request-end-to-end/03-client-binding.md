`createRecipe` is one line: `authed` applied to a generated method definition. This file is each web app's list of the API calls it makes.

Three pieces sit behind the line.

**The generated client.** `MealPlanningServiceService.createRecipe` comes from `frontend/packages/api-client/src/mealplanning/mealplanning_service.ts`, which `make proto` generates from the proto files. It is a plain description of the method: the path `/mealplanning.MealPlanningService/CreateRecipe`, plus the functions that encode the request and decode the response. It holds no connection and no credentials.

**The transport.** At the top of this file, `createPlatformTransport` dials `GRPC_API_SERVER_URL` with `@grpc/grpc-js`. That is a Node gRPC channel read from a private environment variable, one per process. It cannot run in a browser, so every API call from the web apps is server-side by construction.

**The token.** `authed` comes from `createCaller` in `frontend/packages/session/src/caller.ts`, a package both web apps share. It is `call` bound to one method, and `call` is `session.call(method, request)` with two redirects wrapped around it: to `/login` when the login is over, and to `/change_password` when the server says a password change is owed.

`Session` is `@primandproper/platform-client`'s. Per `docs/auth-flow.md`, it keeps the whole issued token (access and refresh) sealed with AES-256-GCM under `COOKIE_ENCRYPTION_KEY` in one HTTP-only cookie. `Session.call` sends the access token as `Authorization: Bearer <token>`, refreshes it when it is within thirty seconds of expiry, and on `Unauthenticated` refreshes and retries once, writing the successor back to the cookie. The web apps send the sign-in token itself and never exchange it for an OAuth2 token.

The consequence for a mental model: the browser holds an opaque encrypted cookie, and the SvelteKit server is the API client. There is no token for a script on the page to read.

The consumer app's `clients.ts` is the same file in miniature, built on the same `createCaller`, and declares the same `createRecipe` binding with no caller yet.

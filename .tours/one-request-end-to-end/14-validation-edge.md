The edge case: a recipe the domain refuses. Suppose a client sends one step. The web form guards against it, but any other client of this API does not pass through that TypeScript.

Follow the error back up:

1. The manager's first gate fails and returns the validation error joined with `mealplanning.ErrInvalidRecipeInput`. No transaction was opened.
2. The handler calls `PrepareAndLogGRPCStatus(err, logger, span, codes.Internal, "creating recipe")`. In primitives-go that function calls `MapToGRPC(err, defaultCode)`, which asks `PlatformMapper` first and then each registered domain mapper, using `errors.Is` over the chain.
3. This function is one of those mappers. `init` above it registers it, and `service.go` in the gRPC package imports this package for that side effect alone (the blank import). The `ErrInvalidRecipeInput` case answers `InvalidArgument`, and the handler's `Internal` never applies.

So the place a domain error gets its gRPC code is here, not in the handler. A handler names only the default. Adding a refusal with a specific code means adding a sentinel in `internal/domain/mealplanning/errors.go` and a case in this switch.

The comment on the case records why it exists: without it, a malformed recipe reached a client as `Internal`, which says the server broke when what broke was the request.

On the way out, the two outermost interceptors from the chain step apply. The encoder re-runs the same mapping over the preserved chain and writes a client-safe message; the strip interceptor removes the encoded chain. Per the comment on `ErrInvalidRecipeInput`, the detail (which step, which rule) stays in logs and traces and does not reach the client.

Then the web app flattens it. The form action's `catch` treats every error that is not a redirect the same way and returns `fail(500, 'Failed to create recipe. Please try again.')`. The API distinguishes `InvalidArgument`, `PermissionDenied` and `Internal`; the admin page currently shows one message for all three.

The other switch arms are meal plan refusals (duplicates, an already finalized plan, a vote on an ineligible event) and take the same route.

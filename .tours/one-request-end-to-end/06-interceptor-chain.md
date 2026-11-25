This is the unary chain, outermost first. primitives-go's server installs two more ahead of it (recovery, then logging), per the comment above the function.

Read it as the order the request passes on the way in, and the reverse on the way out:

1. **Strip the encoded error chain.** Outermost of this server's own, so nothing below it can reach a client with the full wrapped error attached. The comment above the function gives the reason: the iOS app and the web frontend dial this server directly, nothing that calls it decodes the chain, and the chain is unredacted.
2. **Encode errors.** Turns whatever error comes back into a status with a client-safe message. It sits outside authentication so a refusal made by an interceptor is encoded the same way a handler's is.
3. **Throttle** the anonymous doors. `CreateRecipe` is not one, so this is a pass-through here.
4. **Authenticate.** Decides who is calling.
5. **Authorize.** Decides what they may do. It runs after authentication because it reads the session that step attached, and its comment is explicit that it is the only permission check.
6. **Idempotency.** After auth because its key is scoped to the authenticated principal, and inside the error encoder because it records the handler's status code, not a rendered one.

The split between 4 and 5 is the thing to hold on to. `AuthInterceptor` used to make its own permission check; `authorization.go` beside this file records that it was deleted in favor of the enforcer, and that a test (`TestAuthorizationEnforcerMatchesTheMethodPermissionTable`) holds the enforcer's verdicts to the merged table.

Steps 1 and 2 matter again at the end of the tour, when an error travels back out through them.

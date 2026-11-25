`authorize` is the part of authentication that is this application's. Despite the name it grants nothing: it turns a caller somebody else already resolved into this application's session.

The somebody else is platform-go. `UnaryServerInterceptor`, above in this file, wraps platform's `signingrpc.PrincipalExtractor` around this function. The doc comment on `AuthInterceptor` lists what the extractor has done by the time this line runs: verified the bearer token, checked that its login is still live, read the principal, refused a user whose status does not admit sign-in, and granted service roles only to a token minted through the administrative door. (The admin app signs in through `AdminLoginForToken`, the administrative door. The comment on `sessionFor` spells out the other side: an operator's password typed into the consumer app's login form carries none of the operator's grants.)

The login is checked on every request. `docs/auth-flow.md` gives the reason: a sign-out or an ended login stops the access token on its next request, not when it expires.

What is left for `authorize`:

- `signingrpc.PrincipalFromContext(ctx)`: read what the extractor resolved. For a required method like `CreateRecipe`, the extractor has already refused an anonymous caller, so the `!ok` branch is only reachable on an optional method.
- `s.sessionFor(ctx, principal)`: render the principal as a `sessions.ContextData`.
- `sessions.AttachToContext`: put it on the context. Every layer below reads the caller from there.

A method that no permission table names never gets this far. `buildRequirements`, earlier in the file, declares only the methods the table lists, and the extractor refuses an undeclared method as `PermissionDenied` before reading a credential.

This line is the entire authorization rule for the call: `CreateRecipe` requires `create.recipes`.

How the line gets enforced:

- `ProvideMethodPermissions` is the mealplanning fragment. The `surfaces` list merges it with every other surface's fragment and this deployment's overrides into one table.
- `ProvideAuthorizationEnforcer` (in `internal/build/services/api/grpc/authorization.go`) declares that table to primitives-go's `Enforcer`, the fifth interceptor in the chain.
- The enforcer reads the caller's grants through `sessions.GrantsFromContext`. That function returns up to two permission sets, and its comment says why two: this application resolves authority at two levels, what the service role grants regardless of account, and what the **active account's** membership grants within it.

That is the second place the account scope bites. `create.recipes` is in `AccountMemberPermissions` (`internal/authorization/permissions.go`), so an ordinary user holds it through membership in the account their login is signed into. A caller whose active account grants nothing contributes one set instead of two.

The enforcer takes no resolver and does no I/O. The comment on `ProvideAuthorizationEnforcer` describes the split: resolving roles into permissions may do I/O and happens once per session (the previous step); checks never fail and happen per call.

If the grant is missing, the enforcer answers `PermissionDenied` with the message "permission denied" (read in primitives-go v2.15.0, `authorization/grpc/interceptor.go`) and the handler never runs. In the web app that error is not a redirect, so it falls into the form action's `catch` and the operator sees the generic failure message.

A method mapped to an empty permission slice means "any authenticated caller" and is declared `Public` to the enforcer; a method in no table is denied.

`sessionFor` calls `SessionBuilder.SessionForPrincipal`, which is this function. It is where the request acquires its account.

`ActiveAccountID: principal.ActiveAccountID` is the whole answer to "which account is this request against". It comes off the principal the extractor resolved from the token. `docs/auth-flow.md` lists `account_id` among the access token's claims, and moving a login to another household is `SignInService.SwitchAccount`, which mints a successor token. So the account is a property of the login, fixed for the life of the token, and never a request field.

The loop above it builds a permission checker for **every** account the user belongs to, not only the active one. The comment gives the reason: the map answers "may they do this in that account", and one holding only the active account would refuse every cross-account read the API deliberately allows.

The principal is not read again here. The doc comment on `SessionForPrincipal` says a second read would be a second query for an answer the request already holds, and a second place for the service roles to come back un-narrowed. What is resolved is what the role names grant, through the policy resolver (`PermissionsForRoles`), once for the service roles and once per membership.

The result is the `sessions.ContextData` the handler will read:

- `Requester`: the user's ID, name, status and service-level permissions;
- `ActiveAccountID`: the account this request acts in;
- `AccountPermissions`: account ID to permission checker.

For `CreateRecipe` the handler uses only the user ID. The active account still matters twice: in the permission check that comes next, and in the scope of the event the write emits.

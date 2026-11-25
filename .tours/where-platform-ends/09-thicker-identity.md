Same shape as comments (platform's server, the store, the client, the principal extractor), 374 non-test lines in the package against comments' 180. Three things make it thicker.

**More seams are filled.** Platform's identity server asks its consumer questions the comments server does not:

- `WithTargetAuthorizer(memberships)`: whether the caller may act on the account a request names, answered from a live membership.
- `WithOperatorRecorder` (with the same grants extractor comments takes): operators share no account with the people they act on, so two grants let them past the membership rule, and every such admission is written to the audit log first.
- `WithOperatorPermission(...)`: the two grant names, stated here although they equal platform's defaults, so the name the role grid grants and the name the server checks are one declaration.
- `WithPermissionResolver`: what `GetPrincipal` reports the caller may do, off the same policy the session's grants come from.

**The recording goes in through hooks on a service, not on a store.** `identitystore.RegisterIdentityStore` registers the store undecorated. Its comment gives the reason: registering somebody is three writes in one transaction, which a per-write store hook cannot record as one operation, so the `Hooks` are given to `platformidentity.NewService`.

**A local rule is wrapped around one RPC.** The provider returns `&settlesAccountsOnArchival{...}`, not `server`. The type, in `archival.go`, embeds `identitypb.IdentityServiceServer` and overrides `ArchiveUser`. Platform refuses to archive a user who still owns an account. That is right for a directory, and a problem here because registration mints every user an account they own alone, so no user could ever be deactivated. The decorator settles the user's households first (transfer to the longest-tenured member, or archive a solo one) through `internal/domain/identity/succession`, then calls platform's method.

Below the highlight, `PermissionOverrides` gates the eight self-service RPCs that platform leaves public behind grants of this application's own.

The other thick wirings are thick for the same kinds of reason. `build/waitlists` (239 lines) writes a `SignupAuthorizer` and mints confirmation links. `build/signin` is mostly a statement of which RPCs are exposed, because the interceptor denies any method no table names. `build/sagas` holds no policy at all: it is the registry the domain puts its one saga definition on, plus a store for a process with no `Saga` block.

A wiring is thin when platform's defaults are this application's rule, and thick in proportion to the number of rules platform declined to guess.

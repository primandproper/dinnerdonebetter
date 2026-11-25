The call has reached the Go process. This list is every gRPC surface the API server mounts, and the highlighted entry is the only one that belongs to this repository's domain. The `// Domain: mealplanning` marker is deliberate: `backend/CLAUDE.md` says every site outside the three mealplanning roots that names the domain carries it, and `TestDomainMarkerCensus` holds the composition root to that.

Each entry contributes two things, and the comment on `surface` explains why they travel together: the registration funcs and the permission tables are both built from this one list, so adding or removing a surface is one entry.

- `mount` is `mealplanningregistration.MountGRPC`. It resolves the service implementation from the DI container when called, so a surface that cannot be built fails the server's assembly and not its first request.
- `permissions` is `mealplanningregistration.GRPCPermissions`, the table that says what each method requires. It comes back two steps from now.

Most of the other entries are platform-go surfaces (identity, sign-in, comments, settings, webhooks and the rest) mounted beside this one on the same server. Where that boundary sits, and why, is the subject of the sibling tour on where platform ends and DDB begins.

Mounting a method does not make it callable. Every call first passes the interceptor chain this same package assembles.

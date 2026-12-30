Line 85 is the seam this tour is named for.

`service.Register(i, &cfg.Service)` registers what platform owns for this process. The doc comment above the function lists it: the pillars, the database, the broker, the outbound HTTP client, the feature flag manager, both servers and the encoding they speak, the health registry, and the transport mappings for every platform error sentinel.

Validation comes first because presence in `cfg.Service` is the composition decision. Env parsing allocates every block, and `service.Config.ValidateWithContext` is what releases the ones nobody configured. An unvalidated config would register every subsystem platform ships.

Everything from line 87 to the end of the function (scroll to line 205) is DDB registering by hand. Read it in four groups:

- **Platform subsystems kept out of `Service`**: operations, data privacy, metering, entitlements, the saga store. Each is registered through platform's own `*cfg.Register*` bridges or a constructor, because the block would also register a worker that runs in the scheduler.
- **Platform stores under DDB's prefix**: `commentsrepo.RegisterCommentsRepository`, `identitystore.RegisterIdentityStore`, `waitlistsrepo.RegisterWaitlistsRepository` and nine more. These are the thin wirings. One registration in the same run is not one: `internalopsrepo.RegisterInternalOpsRepository` is a hand-written sqlc store for the queue probe's test messages, so "every non-mealplanning store" is true with one small exception.
- **Platform surfaces**: the `*build.Register*Service` calls, one per gRPC service.
- **The domain**: one line, `mealplanningregistration.RegisterForGRPCAPI(i)`, under a `// Domain: mealplanning` marker.

So the claim in `CLAUDE.md` is about the second and third groups. `service.Config` at v16.0.0 has 57 optional blocks, including comments, identity, waitlists, settings and billing. The rendered API config sets seven of them, and `docs/configuration.md` says why the domain stores are not among those: the stores are "wired with this application's table prefix and recording, and moving each onto its block is its own change". The next step is the config side of that sentence.

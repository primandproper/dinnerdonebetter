Scroll up to line 128 before reading the highlight. `privacyadapters.Register` takes one struct and registers platform's adapters for thirteen domains: comments, issue reports, settings, waitlists, media registry, OAuth2 clients, passkeys, sign-in devices, password reset, identity, notifications, audit, billing. For each, DDB supplies the store it already built and a scope resolver, usually `FixedScopes(tenancy.Global())`, which is the tenancy decision from the domain residue step restated as a value.

The highlighted map is everything else. Mealplanning is, in the comment's words, "the domain this application is and has no platform counterpart", so it answers for itself. `internal/domain/mealplanning/privacy` is one 119-line `Collector` implementing platform's `dataprivacy.Collector`: it pages four user-owned reads through platform's `CollectAll`, resolves the subject's accounts, pages two account-owned reads, and returns one JSON fragment through platform's `Fragment`.

There is no mealplanning eraser. Erasure of the domain's rows rides the foreign keys: `docs/data-privacy.md` describes the identity eraser's single delete of the user row as the erasure for every table that carries `ON DELETE CASCADE` to it. Platform's stores hold a user ID as a bare column (the module does not know what a consumer calls its user table), so re-creating those keys at adoption is DDB's job, done in `internal/repositories/postgres/migrations` and pinned by `erasure_cascade_test.go`.

Two local pieces are in front of platform's adapters rather than beside them:

- `identityprivacy.SuccessionStep`, passed as the identity adapter's `BeforeErase`. Platform added that seam so the household succession rule could run inside the erasure's transaction.
- `platformdataprivacycfg.RegisterAuditEraser` at line 264, a platform config flag for whether this deployment erases audit records at all.

The request store, the state machine, the artifact encryption, the fulfiller, the expiry sweep and the HTTP surface are all platform's. This file is 298 lines and is the full cost of a subject access request to this repo, apart from the collector.

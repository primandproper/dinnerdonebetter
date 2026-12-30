This is the store half of a thin wiring, and the file has nothing else in it. The package holds no SQL, no types and no generated querier: `platformcomments.NewSQLStore` is the whole data layer, including the schema, which `internal/repositories/postgres/migrations` renders from platform's `comments/migrations` under the same prefix.

What this application supplies is the option list:

- `WithTablePrefix(branding.TablePrefix)`: the constant from the last step.
- `WithHooks(hooks)`: platform's own `RecordingHooks`, built over the `*recording.Recorder` this process registered. They write an audit entry and emit an event for every write, on the write's transaction. DDB writes no recording code for comments; it chooses which Recorder.
- `WithTargets(targets)`: the one parameter that is an application opinion. Platform cannot see what a comment is about, so it takes the vocabulary as a catalog and a store built without one accepts no writes. The catalog is merged in `internal/build/comments/targets.go` from each domain's contribution: `issuereports.CommentTargets` and, under a domain marker, mealplanning's recipes, meals and meal plans with an existence check where the manager can answer one from an ID.
- The three pillars.

The return type is `platformcomments.Store`, platform's interface. Nothing in this repo wraps it, so callers hold the platform type directly.

Every other adopted store has this shape. Counting non-test lines per package under `internal/repositories/postgres`: waitlists 79, issue reports 80, comments 87, settings 90, uploaded media 91, payments 99, identity store 110, notifications 115, webhooks 125, audit log 136. That is the "~100 lines of wiring" `backend/CLAUDE.md` promises, and it holds for the store half.

If comments were a `Service.Comments` block, platform's bridge would do all of this from a config whose only field is the table prefix. The prefix rule is what keeps these 87 lines here.

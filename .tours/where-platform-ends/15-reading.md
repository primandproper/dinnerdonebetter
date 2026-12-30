The direction is that this repo should end up as imports plus mealplanning, and the yardstick for platform work is consumer lines deleted. Here is where that stood when it was measured, at commit `edbf65653`, just before the move to platform-go v16.

**How I counted.** Every `.go` file under `backend/` in `git ls-tree main`, physical lines (`wc -l`), so comments and blank lines are included. A file is generated if it is under a `generated/`, `mock/` or `mocks/` directory, ends `_mock.go` or `.pb.go`, or carries a `Code generated` header. A file is a test if it ends `_test.go`. "Mealplanning" is the three roots: `internal/domain/mealplanning`, `internal/repositories/postgres/mealplanning`, `internal/services/mealplanning`. Numbers are rough by construction: the buckets below are my reading of each package, not a property of the code.

Hand-written, non-test Go that ships in the `ddb` binary:

| | Lines | Files |
| --- | --- | --- |
| Mealplanning (three roots) | 50,392 | 246 |
| Everything else under `internal/` plus `cmd/ddb` | 25,126 | 257 |

So one hand-written line in three is not the domain. Not counted in either row: 132,463 generated lines (sqlc output and protobuf, almost all mealplanning's), about 85,000 lines of tests, and `cmd/tools` (13,834 lines of dev tooling that never deploys).

The 25,126 by what kind of thing they are:

| Bucket | Lines | Packages |
| --- | --- | --- |
| Composition and wiring | 7,947 | `build`, non-mealplanning `repositories`, `cmd/ddb`, `recordingspine`, `searchindexes`, `indexevents` |
| Policy and vocabulary | 6,294 | `authorization`, `authentication`, non-mealplanning `domain`, `entitlements`, `metering`, `queues`, `branding` |
| Application services and consumers | 4,987 | non-mealplanning `services`, `functions`, `mcpserver`, `mcptools` |
| Config | 3,017 | `config` |
| Migrations, dev and test support | 2,881 | `migrations`, `repositories/postgres/testing`, `localdev`, `grpc/converters`, `testutils` |

Stripping blank and comment-only lines takes the 25,126 down to 15,617. Close to 40 percent of what remains outside the domain is prose recording why a decision was made, which fits what the code is: mostly decisions.

**What is already true.** In the narrow sense of the `CLAUDE.md` sentence, the claim holds. Outside mealplanning there is one hand-written store (`internalops`, 142 lines) and one hand-written gRPC service (also `internalops`). Every other table, schema, state machine, RPC and worker loop named in this tour is platform's. The process lifecycle is platform's in four of the seven workloads, and in three of the four long-lived ones.

**What is not true yet.** "Imports plus mealplanning" would put the second row of the first table near zero, and it is half the size of the domain. Reading the buckets against what this tour found:

- The wiring bucket is where platform work has the most left to delete, and each piece traces to something specific. The fourteen surface packages and `surfaces.go` exist beside an unused `service.RegisterTransports`. The twelve platform store packages exist because the table prefix is deliberately not configuration and the stores record through a hand-assembled spine. The spine was written around one missing writer option (platform-go#1147), which has since shipped and is not yet used here. The API server uses seven of `service.Config`'s 57 optional blocks.
- The policy bucket mostly stays. A permission vocabulary, password and registration rules, the succession rule and the analytics allowlist are answers only this application can give. The repeated tenancy and subject decisions are the exception: they are the same answer written once per adopted store. Not all of it is non-domain, either: `authorization/mealplanning_permissions.go` (523 lines) is the domain's by content and sits outside the three roots, as do the two `mealplanning_*` files in `config` (148 lines).
- The services bucket is mixed. The auth interceptor, the data change consumer and the emails are application behavior over platform events. `mcptools` names its own replacement (platform-go#1162), which the pinned platform now exports, and the MCP server is the one long-lived process not yet composed by `service`.
- Config shrinks only as blocks move into `Service`.

Three places where the docs and the code disagreed while I read, which bear on trusting the docs for this question:

- `docs/configuration.md` says platform's `dataprivacy/http`, `mediaregistry/http` and `operations/http` are refused; `internal/build/services/api/http/platform_surfaces.go` mounts all three.
- The same doc says every long-lived process is composed by `service`; the MCP server is not.
- `docs/writing_go.md` still draws the pre-`cmd/ddb` directory tree and names `platform-go/v2`.

A fair one-line reading: the data layer and the API surface are imports plus mealplanning today; the composition root and the policy around it are not, and roughly a third of the non-domain code is wiring that sits beside a platform mechanism it does not use yet.

What the domain does behind this door over time is [The life of a meal plan](docent:tour/meal-plan-lifecycle.tour#overview).

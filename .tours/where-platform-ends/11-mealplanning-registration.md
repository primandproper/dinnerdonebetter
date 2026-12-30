The builders in `internal/build` do not import the domain's packages. They import this one, and take the domain as an entry in each list they range over. The package comment states the intent: swapping the domain is replacing this package and the list entries that name it. `TestDomainMarkerCensus` (in `census_test.go`) enforces the other half: every file under the composition root that imports a domain package must carry `// Domain: mealplanning`. The marker string is on 35 lines of the backend today.

Each exported function here is the domain's answer to one platform seam or one DDB list:

| Function | Fills |
| --- | --- |
| `RegisterForGRPCAPI`, `RegisterForScheduler`, `RegisterForDataChangeHandler`, `RegisterForMCP` | The per-process component set, called once from each `BuildInjector`. |
| `MountGRPC`, `GRPCPermissions` | The domain's row in `surfaces()`. |
| `CommentTargets`, `CheckedCommentTargets` | Its contribution to platform's comment target catalog. |
| `ScheduledJobs` | `[]jobs.Job` for the primitives scheduler `service.New` runs. |
| `Runners` | `[]service.Runner`, joined to the lifecycle through `service.WithRunners`. |
| `RegisterIndexes` | Eight indexes into platform's `searchsync.Registry`. |
| `MCPTools`, `OutboundNotifications` | Its toolset for the MCP server, and the mail its events imply. |

Two more entries live beside what they describe: `searchindex.IndexRules` (merged by `internal/indexevents`) and `mealplanning.AnalyticsEventTypes`. The saga definition is registered from `internal/build/sagas`, and the privacy collector from `internal/build/dataprivacy`.

Two platform seams are registered in the API server and not used by the domain at all. `internal/metering` declares exactly one meter, `uploaded_media_bytes`, and it is recorded from `internal/build/mediaregistry`, not from mealplanning. `internal/entitlements` registers a catalog and a checker, and the comment in `BuildInjector` says "Nothing consults the checker yet". Both are wired and idle as far as the domain is concerned.

The highlighted `registerRepository` is where the domain's writes meet platform. `RegisterMealPlanningRepository` builds the domain's hand-rolled sqlc repository (17,744 non-test lines at the top level of its package, beside the sqlc output in `generated/`). It takes platform's `*webhooks.Emitter`, `*recording.Recorder` and `*outbox.Writer`, and every write goes through one of them on its own transaction. Those three come from the call on line 71.

Press `j` to follow `recordingspine.Register`.

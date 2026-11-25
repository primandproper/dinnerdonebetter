The consumer is `ddb worker async-messages`. `cmd/ddb/worker.go` builds its injector with `datachangemessagehandlerbuild.BuildInjector`, subscribes the pools before running the service (a refused subscription would otherwise be a healthy-looking process that drains nothing), and on shutdown closes the handler first.

`poolSpecs` lists every topic the process drains. The first four are fixed. This loop appends one `jobs.PoolSpec` per search index, each with the index's topic and its Syncer's `Handle` as the handler. The comment explains the shape: platform identifies an index event by the topic it arrived on (there is no index-type field in the payload), so one index's backlog does not sit behind another's and a poison message dead-letters for its own index alone.

`a.searchSyncers` is not a list kept here. `searchSyncers` in `do.go` reads it off the `searchindexes.Registry`, so which indexes this process drains is decided where the registry is built: `searchindexes.Register(ctx, i, identityindexing.RegisterIndexes, mealplanningregistration.RegisterIndexes)` in the build package.

What the pool adds to delivery, since the Syncer owns no goroutine and no retry:

- All nine index pools share `poolsConfig.SearchIndexRequests`. The default is 8 concurrent handlers, a 30 second handler timeout, and 3 attempts with backoff from 100ms.
- A message that exhausts its attempts goes to the dead-letter topic (required config, built at construction so a broken one fails startup). An undecodable payload or an event with no document ID is marked unretryable by the Syncer and dead-letters at once.
- Concurrency 8 means two events for the same ingredient can be in two handlers at the same time, whatever order the relay published them in. The design does not prevent that. It makes it not matter, which is the next two steps.

Nothing replays the dead-letter topic into an index in this repo. A dead-lettered upsert is repaired by the next write to the same row or by the rebuild.

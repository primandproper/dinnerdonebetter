The Syncer writes through a `textsearch.IndexManager`, and this function is where one is built. `textsearchcfg.NewIndex` (primitives-go) switches on the config's `Provider`: `elasticsearch`, `algolia` or `noop`. The backend is wrapped in a circuit breaker from the same config. An unknown provider is an error.

There is one `*textsearchcfg.Config` per process, and each process provides its own: `Search` on the async handler's and scheduler's configs, `TextSearch` on the API's. `RegisterSearchers` above builds eight clients from it that differ only in the index name they are given. The comment there says as much.

Which backend that is today:

| Environment | Provider |
| --- | --- |
| prod (`internal/config/environments/prod.go`) | `algolia` |
| localdev, integration tests | `noop` |
| MCP server | `noop`, pinned in code |

So in local development the whole write path in this tour runs (rules, outbox rows, relay, pools, fetch) and the last hop indexes nothing. The MCP server's `noop` is pinned with a comment: its tools search the database, and the API's Algolia credentials have no business in a process that never calls Algolia.

`searchsync.TextTarget` adapts the client to the two operations the Syncer needs. `Upsert` calls `Index(ctx, id, body)` once per document, and `Delete` treats an ID the index does not hold as success. Those two properties (replace by ID, tolerant delete) are what the pipeline relies on in place of a deduplication key.

The three processes each build their own clients for the same index name: the API to search, the async worker to write, the scheduler to rebuild. Nothing checks that their configs point at the same backend.

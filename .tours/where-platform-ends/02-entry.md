`cmd/ddb/README.md` gives the reason for one binary: one image, built and tagged once per release, so a deployment cannot drift to a commit its neighbors are not running. Each subcommand still loads only its own config struct from `CONFIGURATION_FILEPATH`.

The five commands here expand to seven workloads, and they do not all meet platform the same way:

| Workload | Config struct | Composed by |
| --- | --- | --- |
| `serve` | `APIServiceConfig` | `service.Register` + `service.New` |
| `worker scheduler` | `SchedulerConfig` | `service.Register` + `service.New` |
| `worker async-messages` | `AsyncMessageHandlerConfig` | `service.Register` + `service.New` |
| `job db-cleaner` | `DBCleanerConfig` | `service.Register` + `service.New` |
| `serve mcp` | `MCPServiceConfig` | by hand, in `internal/build/services/mcp` |
| `job email-deliverability` | `EmailDeliverabilityTestConfig` | by hand |
| `migrate` | flags only | by hand |

`service` is platform's composition package: `Register` walks a config and registers a lazy provider for every block present, and `New` builds everything registered and returns a `*service.Service` that owns the run loop and the shutdown order.

For the four composed workloads, the files in `cmd/ddb` do the same three things: load the config, call a `BuildInjector` under `internal/build`, and hand the container to `service.New`. `worker.go` adds `service.WithRunners(...)`, which is the one slot `service.Service` offers an application's own long-lived components.

The MCP server is the exception among long-lived processes. `MCPServiceConfig` carries no `Service` field; its builder registers the observability providers and the database client one by one. `docs/configuration.md` says every long-lived process is composed by `service`, which is not true of this one today.

The rest of the tour follows `serve`.

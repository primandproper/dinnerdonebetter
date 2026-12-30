`Service` is platform's `service.Config`, embedded with no `envPrefix` so each block keeps the env name platform gives it (`DATABASE_`, `GRPC_SERVER_`, `MESSAGE_QUEUE_`). `ValidateWithContext`, below the struct, validates `Service` first and then requires seven blocks by name (`Database`, `MessageQueue`, `GRPCServer`, `HTTPServer`, `Encoding`, `FeatureFlags`, `HTTPClient`). The rendered configs in `internal/config/environments` set exactly those seven, plus `Name` and `Observability`. For the API server, that is everything platform composes from config.

Every other field is a subsystem that stays out of `Service`. Most are platform or primitives config types (`linkscfg`, `meteringcfg`, `entitlementscfg`, `operationscfg`, `webhookscfg`, `routingcfg`), so the type is imported and the registration is local. `docs/configuration.md` gives the rule: a block stays out when `service.Register` would build the wrong thing. The reasons it records:

| Kept out | Why |
| --- | --- |
| `Routing` | This server builds its router with its routes on it; the block would register a second, empty one. |
| `Operations`, `Webhooks` (also `DataPrivacy`, `Saga`) | Each block registers its worker too, and the workers run in the scheduler. |
| `Outbox` | Every outbox row goes through a writer carrying the search index side effect, and platform's `outbox/config` is said to build its writer from configuration alone. That reason is out of date: `outbox/config` takes registered `WriterOptions` (platform-go#1147, closed), and DDB has not adopted them. The spine step comes back to this. |
| `Audit` | The doc says DDB's recorder attaches the impersonating administrator to each entry. The code no longer does that: `auditlogentries/client.go` builds a plain platform recorder with only the table prefix, and its comment says platform's recorder reads the impersonator off the context. The doc's stated reason is out of date. |
| `PushNotifications` | `service.Config` validates every block it holds, and the APNs credentials only arrive from the environment at startup. |

`Metering` and `Entitlements` are not in that table. Their field comments say only that the API server holds the ingest and decision halves; the consequence is that both are registered through `internal/metering` and `internal/entitlements` rather than from a block.

Two rules keep the hand-wired half from colliding with the composed half:

- A field beside a block it could be confused with uses a prefix that cannot reach it (`OUTBOX_RELAY_`, `AUDIT_LOG_` in the scheduler's config). An env var that switched on `Service.Outbox` would register a second writer, and `samber/do` panics on a second provider for a type.
- The table prefix is never configuration. It comes from one constant, `branding.TablePrefix`, read by both the migration renderer and each store, so the two cannot disagree. That rule is why every prefix-only platform config package is refused, and it is most of why the domain stores are not blocks.

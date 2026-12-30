The recording spine is three platform types: an `outbox.Writer`, a `webhooks.Emitter` that publishes an event and fans it out to subscribers, and a `recording.Recorder` that writes an audit entry and the event for the same write. Every platform store's `RecordingHooks` and every mealplanning write record through them, which is how an event lives or dies with its row.

`service.Register` builds the spine itself when `Audit`, `Webhooks` and `Outbox` are all present in `service.Config`. This function exists because DDB does not use that path, and the recorded reason is one option:

- `NewWriter` (line 114) passes `outbox.WithWriterSideEffect(indexevents.SideEffectName, effect)`. The side effect derives search index events from every enqueued message, so a repository method cannot forget to produce one.
- When this was written, platform's `outbox/config` built its writer from configuration alone, with no way to hand it a side effect. Configuring `Service.Outbox` would register that bare writer beside this one, which `samber/do` refuses.

So `Outbox` stays out of `Service`, the spine goes with it, and it is assembled here. The comment on `SchedulerConfig.OutboxRelay` names platform-go#1147 as the upstream fix.

That fix has shipped, and the comment has not caught up. `outbox/config` now exports `WriterOptions`: register a value of that type and `RegisterWriter` applies it, side effects included. At the pinned v16.0.0 nothing upstream blocks moving the writer onto `Service.Outbox`; the move has not been made.

What DDB decides inside the assembly:

- `sessions.PrincipalFromContext` as the `callers.PrincipalExtractor`: who the Recorder names as the actor.
- `FileBy: recordingcfg.FileBySubject`: an entry is filed under the person it is about where it names one.
- `catalog.Catalog()`: the webhook event catalog, generated Go, because what an event means cannot be expressed in the environment.
- The topic, from the queues config or a default.

The last line is platform's own `recordingcfg.Register`. Everything above it supplies the three inputs that call needs.

The package has a second entry point, `New`, that builds the same three by hand for localdev, the integration fixtures and the one-shot tools. The package comment says the two must agree and that this file is the one place the parts are named twice.

This file is 249 lines whose stated reason for existing was a missing option upstream, and the option is there now. It is the clearest example in the repo of glue waiting on adoption here, not on platform.

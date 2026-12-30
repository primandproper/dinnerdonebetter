```docent-sequence
title: From commit to document
participants:
  - { id: api, label: "ddb serve" }
  - { id: db, label: Postgres }
  - { id: relay, label: "scheduler: relay" }
  - { id: broker, label: "valid_ingredients topic" }
  - { id: worker, label: "async-messages: Syncer" }
  - { id: index, label: "Search index" }
messages:
  - { from: api, to: db, label: "UPDATE row + 2 outbox rows, COMMIT", step: with-event }
  - { from: relay, to: db, label: "claim unpublished rows" }
  - { from: relay, to: broker, label: "publish index event", async: true }
  - { from: relay, to: db, label: "mark published" }
  - { from: broker, to: worker, label: "deliver (at least once)", async: true, step: pools }
  - { from: worker, to: db, label: "read the row back", step: source }
  - { from: worker, to: index, label: "upsert document", step: provider }
  - { from: worker, to: db, label: "stamp last_indexed_at (buffered)" }
```

After the commit there are two outbox rows for this write: the data change envelope on `data_changes`, and the index event on `valid_ingredients`. The API process is finished. It holds a writer and no relay.

The relay is registered here, in the scheduler's build, so it runs in `ddb worker scheduler`. The function comment gives two reasons: it is a polling loop that must not be tied to a request, and one place keeps its claim contention predictable (it adds that `ClaimSkipLocked` would make several replicas correct too). It is registered by hand for the reason the previous step gave about the writer, and `service.New` still finds it by type and starts and drains it with the scheduler's other loops.

What the relay promises, per platform's `outbox` package:

- **At-least-once.** It publishes, then marks the row published in a separate write. A crash between the two republishes the message when the lease lapses.
- **Per-key order up to the publish call.** The index event is keyed by document ID, so a second event for the same ingredient is not claimed while an earlier one is still unpublished. After the publish, order is the broker's business.
- **A dependency on this process being up.** A process with no broker (the comment on `DefaultDataChangesTopicName` covers this) still writes outbox rows, and they wait for the worker that has one. If the scheduler is down, writes succeed and the index stops moving. Platform names `outbox_backlog_age_seconds` as the signal for that.

The relay resolves a publisher for whatever topic a row names, so the topic string from the rule table is all that routes this event.

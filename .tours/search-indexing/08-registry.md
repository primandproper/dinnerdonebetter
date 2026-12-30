Every index in the application is registered through this function. It turns a source, an index client and a stamp function into one `searchsync.IndexSpec`, and platform's `RegisterIndex` builds three things from it together:

- **a Syncer**, whose `Handle` is what the pool in the previous step calls,
- **a Reindexer**, which the scheduler's rebuild job runs,
- **a stamp buffer** behind the Syncer, which batches writes of `last_indexed_at`.

`Name` and `Topic` are both `source.Name()`. That is the consuming half of the convention the rule table set on the producing half: the index name is the topic. The two halves run in different processes and agree only through that string.

They are built as a set on purpose. The comment on meal planning's `RegisterIndexes` gives the reasoning: a Syncer with no Reindexer has no way back from an index that was already wrong, and a Reindexer with no Syncer is the old sampler on a longer timer. Each process registers the whole set and uses its half: the async worker reads `PoolSpecs`, the scheduler calls `ReindexAll`.

Two details in the highlighted code:

- **The Reindexer gets no stamp.** The comment says why: it writes every document there is, so stamping it would make `last_indexed_at` read as when the last rebuild ran and not how current each document is.
- **The spec sets no `Pruner`.** Platform's rebuild can delete index documents whose rows are gone only if it is given an enumerator for the index. None is passed here, so every rebuild in this application is upsert-only. The reindex step returns to what that costs.

The stamp buffer owns a goroutine, which is why `searchindexes.Registry` wraps platform's registry with a `Shutdown`. The async worker's `HandlerRunner.Close` retires it after the pools have drained and before the database client is released, so the last stamps are flushed and not raced.

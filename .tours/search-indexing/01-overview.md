A row in Postgres and a document in a search index share no commit. This tour follows one concrete write, an update to a **valid ingredient**, from the transaction that changes the row to the document in the `valid_ingredients` index, and then follows one search query back out. Valid ingredients are the simplest of the nine indexed entities: one row is one document. Recipes take the same path with one twist (a write to a step reindexes its parent recipe), noted where it matters.

Almost none of the machinery is this repo's. The outbox, the relay, the Syncer and the Reindexer are platform-go's `outbox` and `searchsync` packages (pinned at `v15.1.0` in `backend/go.mod`), and the index clients and pagination helper are primitives-go's. What lives here is the wiring and four application opinions:

| This repo decides | Where |
| --- | --- |
| which event types feed which index | a rule table per domain, merged in `internal/indexevents` |
| what a document contains | the `*SearchSubset` types and converters in `mealplanning/searchindex` |
| which process does which half | `internal/build`, selected by `ddb` subcommand |
| what a search returns | the manager, which hydrates index hits from Postgres |

The path, in the order the data moves:

1. The repository updates the row and emits a data change event in one transaction.
2. A side effect on the outbox writer derives an index event from that message, in the same transaction.
3. The scheduler's relay publishes the index event to the `valid_ingredients` topic.
4. The async worker's pool hands it to a Syncer, which reads the row back and writes the document.
5. The row is archived before its upsert event arrives (the edge case).
6. A scheduled rebuild walks the whole table as a backstop.
7. A search RPC asks the index for IDs and Postgres for the rows.

Three processes take part, all the same `ddb` binary: `ddb serve` writes and searches, `ddb worker scheduler` relays and rebuilds, `ddb worker async-messages` consumes.

By the end you should be able to say which line guarantees an index event exists for a write, why a duplicate or reordered event does no harm, and which failures the rebuild does not repair.

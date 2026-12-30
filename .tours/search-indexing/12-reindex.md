The change feed keeps up in the ordinary case. This is the backstop for the rest: `ReindexAll` walks every index in the registry against its source table, one after another.

It is the job named `search_data_index_scheduler`, registered a few lines above in `RegisterJobs`. The comment there records the history: this job used to be the only thing keeping the indexes current, as a sampler that published an index request for rows that looked stale, and it is now "the slow half of a pair". The default schedule is every ten minutes between 06:00 and 11:59, plus once at startup, with a five minute timeout. Platform's scheduler holds a distributed lock per job so one replica runs it.

Per index, the Reindexer pages `ScanValidIngredientIDsForReindex` (non-archived IDs in `COLLATE "C"` order, which platform checks page by page), fetches each through the same source the Syncer uses, and upserts. The comments here give the two decisions:

- **Sequential, not concurrent**: the walk is proportional to the tables, and running nine at once would multiply that load on one database for a job with a whole tick to finish in.
- **A failure does not stop the others**: the indexes are independent, and `ReindexAll` joins the errors so the job still reports failed.

What a rebuild repairs: any missed or dead-lettered upsert, a document left stale by the race in the source step, an index that started empty, a change to the converter.

What it does not repair: a document whose row is archived or gone. The scan never returns that ID, and with no pruner registered the rebuild never asks the index what it holds. A stranded document stays until something deletes it by ID.

The manual version is `cmd/tools/search_index_initializer`. It builds the same registry through the same registrars and calls the same `ReindexAll`, so a hand-built index and a scheduled rebuild are the same code over the same source. Its `--wipe` flag empties every index before the walk, and that is the only path in this repo that clears stranded documents in bulk. The tool's comment notes it can no longer rebuild a subset of indexes or set a batch size, and points at platform-go#1166 for both. That issue has since shipped (`Registry.Reindex` and `Registry.Wipe` take index names, and `WithReindexBatchSize` sets the batch), and the tool has not picked it up.

The rebuild writes to the index directly. It does not go through the outbox or the topics.

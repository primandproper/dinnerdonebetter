```docent-sequence
title: Two ways into the pipeline
participants:
  - { id: member, label: "Member" }
  - { id: manager, label: "Manager (API)" }
  - { id: starter, label: "Starter" }
  - { id: db, label: "meal_plans + saga_instances" }
  - { id: worker, label: "Saga worker" }
messages:
  - { from: member, to: manager, label: "FinalizeMealPlan", step: finalize-procedure }
  - { from: manager, to: db, label: "tally recorded, status finalized" }
  - { from: manager, to: starter, label: "EnsureStarted (best effort)" }
  - { from: starter, to: db, label: "instance row + claim, one transaction", step: starter }
  - { from: starter, to: db, label: "every minute: unclaimed plans owed work", step: scheduling }
  - { from: db, to: worker, label: "poll for due instances", async: true }
  - { from: worker, to: db, label: "finalize, tasks, grocery list", step: saga-finalize }
```

`GetMealPlansAwaitingFinalizationSaga` is the pipeline's working set. A live plan with no `finalization_saga_id` qualifies on either of two arms:

- `awaiting_votes` with a voting deadline behind the database's clock, or
- `finalized` with `tasks_created` or `grocery_list_initialized` still false.

The comment on the query (in the generator, `cmd/tools/codegen/queries/mealplanning_meal_plans.go`) says the second arm covers plans finalized by a member's request and also serves as the migration from the three jobs this replaced: a half-processed plan matches the same predicate and the saga skips what it already has.

For each candidate, `start` calls the repository's `AttachMealPlanFinalizationSaga` with a closure. Inside one transaction the closure writes the saga instance (`StartInTransaction`), then a conditional `UPDATE` sets `finalization_saga_id` where it is still null. If that update matches no row, the function returns `ErrFinalizationSagaAlreadyAttached` and the instance row rolls back with it. The `MealPlanFinalizationSagaStarter` type's comment gives the reason for the shape: a saga started in its own transaction after the claim committed would, on a crash in between, leave a plan claimed by a saga that does not exist, and the claim is exactly what this query filters on. A partial unique index on the column is the backstop for two different sagas attaching at once.

So losing the race is the `continue` in the highlight with no log line, and one plan that cannot be claimed is recorded and skipped without costing the batch.

`candidateBatchSize` caps a tick at 100. Its comment is specific that this bounds the first tick after a deploy, not throughput.

`EnsureStarted`, just below, is the same `start` for one plan. It is what the manager calls, which is why the API process registers a starter and a saga store but no saga worker.

The claim is never cleared. No query in the repository sets `finalization_saga_id` back to null, so a plan gets one saga for its lifetime.

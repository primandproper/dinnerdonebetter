Follow a plan with one two-option event through everything above, with no member ever voting.

1. **Created** `awaiting_votes`, neither option chosen.
2. **Deadline passes.** Within a minute the starter's first arm selects it and writes a saga instance.
3. **Finalize step.** `TallyMealPlan` sees every member missing, but the deadline has passed, so it calls `decideEventWinner`. With no vote rows the candidate set is empty and it returns `chosen = false`. The tally has zero decisions and `Finalized = true`. The repository writes the status and emits `meal_plan_finalized`. The doc comment on `TallyMealPlan` states this outcome: an event nobody voted on chooses nothing, and the plan finalizes around it.
4. **Create tasks step.** No option is chosen, so there are no recipes and no inputs. `CreateMealPlanTasksForMealPlan` inserts nothing and sets `tasks_created`.
5. **Grocery list step.** The creator finds no chosen option, returns no items, and the flag is set.
6. The saga completes. No reminders are ever discovered, because there are no tasks.

The highlighted comment is where the code anticipates this plan. The state keeps `TasksCreated` and `GroceryListInitialized` as booleans separate from the ID slices because, in its words, a plan with no chosen options legitimately produces zero tasks, and "this step created nothing" must stay distinguishable from "this step found the work done and skipped". An `Undo` that read an empty slice as nothing to undo would be wrong for one of those.

The result is a finalized plan with an event that has no meal, and nothing can repair it through the plan's own lifecycle: new votes are refused because the status is no longer `awaiting_votes`, a second tally returns `ErrAlreadyFinalized`, and the saga has run. An option can still be edited or added, but nothing will mark one chosen.

This is where the code and `docs/meal_planning.md` part ways. The doc's voting section says that if no one votes, all options are considered tied and one is chosen and marked tiebroken. Its own finalization section, and the code, say the event chooses nothing. The tiebreak path is reached only when at least one vote row exists, for example when every member abstains.

A mixed plan behaves the same way per event: single-option events were chosen at creation and get their tasks and groceries, and the unvoted event contributes nothing.

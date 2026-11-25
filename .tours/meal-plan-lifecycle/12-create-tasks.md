The step re-reads the plan and checks `TasksCreated` before doing anything. The comment explains the guard: the flag commits with the tasks it describes, so a plan that carries it had its tasks written by an earlier attempt or by the job this saga replaced. Returning without setting `state.TasksCreated` is deliberate, because it tells the compensation that this instance is not the one that wrote them.

Then the work:

1. `GetFinalizedMealPlanOptionsForMealPlan` returns the chosen options of this plan with the recipe IDs of each option's meal components. The query requires `status = 'finalized'` and `chosen IS TRUE`.
2. Each recipe is loaded and handed to the analyzer's `GenerateMealPlanTasksForRecipe`.
3. `CreateMealPlanTasksForMealPlan` inserts every task, emits a `meal_plan_task_created` event per task, and sets `tasks_created`, all in one transaction.

The analyzer produces two kinds of task per recipe:

- One for each `RecipePrepTask` on the recipe (`recipe_prep_tasks.go`): the advance preparation a recipe author declared, with its storage type, temperature range and the time window before the recipe in which it may be done. The meal plan task points back at it by ID.
- One ad hoc thaw task for each recipe step that uses an ingredient whose minimum storage temperature is at or below freezing. These have no backing prep task.

Tasks are created unassigned (`AssignedToUser` is nil) and are attached to the option, not the event.

The repository function's comment records the bug that shaped it: with the flag written separately, a failure between the two left tasks committed against a plan still advertising that it needed them, the next run created the whole set again, and meal plan tasks have no unique constraint to catch that.

After the write, the step stores the created IDs in the saga state. Those IDs are the only rows `undoCreateTasks` may delete. There is a narrow window the flag covers: if the process dies after the repository commits and before the worker persists the state, the retry sees `TasksCreated` on the plan and skips, so the tasks exist but this instance never records owning them, and a later compensation would leave them in place.

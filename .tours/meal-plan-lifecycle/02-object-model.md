The plan is the root of a tree, and the account is its owner. The migration that creates `meal_plans` says why none of the child tables carry an account column: the whole household votes on a plan, so authorization resolves every child through its parent chain to `belongs_to_account` here.

```mermaid
flowchart TD
    plan[MealPlan] --> event[MealPlanEvent]
    event --> option[MealPlanOption]
    option --> vote[MealPlanOptionVote]
    option --> meal[Meal]
    meal --> component[MealComponent]
    component --> recipe[Recipe]
    recipe --> prep[RecipePrepTask]
    option --> selection[MealPlanRecipeOptionSelection]
    option --> task[MealPlanTask]
    plan --> grocery[MealPlanGroceryListItem]
```

- An **event** is a time slot (`StartsAt`, `EndsAt`, a meal name such as dinner).
- An **option** proposes one `Meal` for that slot, at a `MealScale`. It carries the two fields voting writes: `Chosen` and `TieBroken`.
- A **vote** is one member's rank for one option (`Rank`, `Abstain`, `ByUser`). A member's ballot for an event is the set of their vote rows across its options.
- A **meal** is components, each a recipe with its own `RecipeScale`. Recipes carry the `PrepTasks` that later become meal plan tasks.
- A **selection** picks one alternative of a recipe's option group. It is stored against an option, but `Selections` is read back onto the plan as a flat list.

On the plan itself, three fields say how far along it is: `Status`, `TasksCreated` and `GroceryListInitialized`. A fourth, the `finalization_saga_id` column, is not on this struct at all. It exists only in the table and in two queries, and it is the claim that keeps a plan from entering the pipeline twice.

`ElectionMethod` accepts `schulze` and `instant-runoff` at validation. Nothing downstream reads it: the tally always runs Schulze.

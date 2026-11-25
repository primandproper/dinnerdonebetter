```docent-state
title: Meal plan status
states:
  - { id: new, label: "(not yet created)" }
  - { id: awaiting_votes, label: "awaiting_votes" }
  - { id: finalized, label: "finalized" }
transitions:
  - { from: new, to: awaiting_votes, on: "created, some event offers a choice" }
  - { from: new, to: finalized, on: "created, no event offers a choice" }
  - { from: awaiting_votes, to: awaiting_votes, on: "vote cast" }
  - { from: awaiting_votes, to: awaiting_votes, on: "tallied, a ballot still missing" }
  - { from: awaiting_votes, to: finalized, on: "tallied, every member has voted" }
  - { from: awaiting_votes, to: finalized, on: "tallied after the deadline" }
run:
  - "created, some event offers a choice"
  - "vote cast"
  - "tallied, a ballot still missing"
  - "vote cast"
  - "tallied after the deadline"
```

These two constants, mirrored by the `meal_plan_status` Postgres enum, are every status a plan can have. `new` in the visual is not a status; it stands for the moment before the row exists, because a plan has two possible first statuses.

There is no transition table and no `CanTransition` function. The machine is implicit in four places:

| Move | Decided by |
| --- | --- |
| first status | `InitialMealPlanStatus` in `meal_plan_tally.go` |
| `awaiting_votes` to `finalized` | `TallyMealPlan`, in the line that sets `tally.Finalized` |
| refusing to leave `finalized` | `TallyMealPlan` returning `ErrAlreadyFinalized` |
| refusing ballots once finalized | the `MealPlanEventIsEligibleForVoting` query |

The write itself is the repository's `RecordMealPlanTally`, which sets the status only when the tally says so. `finalized` has no exit: nothing reopens a plan. Archiving is orthogonal (`archived_at`) and can happen from either status.

One hole in that table: `UpdateMealPlan` writes `status` back from the struct it read, so it never changes it, but the SQL would accept any value. Nothing in the domain calls it with a different one.

After `finalized` the plan keeps moving, but the status does not record it. That progress lives in `tasks_created`, `grocery_list_initialized` and the saga instance, which the second half of this tour covers.

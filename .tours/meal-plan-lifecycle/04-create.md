The status is not an input. `InitialMealPlanStatus` looks at the events: if any one of them offers more than one option the plan starts in `awaiting_votes`, otherwise there is nothing to vote on and it starts `finalized`.

The repository does the matching half of that when it inserts options: an event created with exactly one option gets that option written with `chosen = true`. So a single-option event is already decided on the day it is created, in either kind of plan, and the tally later skips it.

Two checks run before this, and they are split on purpose. `ValidateWithContext` checks shape, including that the voting deadline is before every event's start. `ValidateVotingDeadline` takes the manager's clock, because whether a deadline is still ahead depends on when the question is asked.

The last lines of the highlight are the first appearance of the pipeline. A plan born finalized is handed to `startFinalizationPipeline`, which asks the saga starter to claim it right away. That call is best effort: its comment says a failure is acknowledged and not returned, because the scheduled starter also selects finalized plans that have no saga, so the worst case is that the pipeline begins a minute later.

Selections supplied at creation are matched to an option by recipe: the repository attaches each one to an option whose meal contains that recipe (whichever its map iteration finds first), and logs and skips any that match none.

Creation also emits `meal_plan_created` in the same transaction. That event is the only one in this domain that produces mail: the async handler sends one message to every verified member of the account, worded as an invitation to vote when any event has more than one option.

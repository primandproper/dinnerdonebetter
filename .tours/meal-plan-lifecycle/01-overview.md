A meal plan has two statuses, `awaiting_votes` and `finalized`, and most of what happens to it over its life is not recorded in either. This tour follows one plan through time and names, at each point, the row or flag that says where it is and the function that moved it there.

The path:

1. **Shape.** What hangs off a plan, and the three fields that are its entire progress record.
2. **Creation.** The starting status is computed, not defaulted, and some plans are born finalized.
3. **Voting.** What a ballot is and what gates it.
4. **The tally.** One pure function decides which events are settled and whether the plan is finalized. Schulze picks each winner.
5. **Finalization.** Two triggers (a member asking, a scheduled job noticing the deadline) and one procedure behind both.
6. **The pipeline.** A three-step saga: finalize, create prep tasks, build the grocery list. Then a separate job sends prep task reminders.
7. **An edge case.** The deadline passes with no votes at all.

Three processes take part. The API server handles member requests and can start a saga but never advances one. The scheduler process (`ddb worker scheduler`) runs the periodic jobs and the saga worker. The async message handler consumes the events these writes emit; it is covered by other tours and appears here only where it sends mail.

By the end you should be able to say, for any plan in the database, what will happen to it next, which process will do it, and what stops that from happening twice.

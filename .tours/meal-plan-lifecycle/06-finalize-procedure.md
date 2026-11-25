There are two ways a plan gets finalized, and the comment above this function says why they share it: so the two cannot disagree about what finalizing means.

- **A member asks.** The manager's `FinalizeMealPlan` calls this with its own clock and `RandomTiebreak`, logs the tally, and returns `tally.Finalized` to the caller. If the plan did finalize, it calls `startFinalizationPipeline`, the same best-effort saga start that creation used.
- **The deadline passes.** The saga's first step calls this from the scheduler process. That step comes later in the tour.

The procedure is four moves: read the electorate, read the plan, tally, record.

**The electorate is a seam.** `MealPlanElectorate` is an interface because, per its comment, who belongs to an account is identity's to say, and the tally that needs it is a rule and not a query. Both callers pass `identity.AccountRoster`, which walks the platform's member list to the end so that voting is not decided on the first page of members.

**The tally decides, the repository writes.** `RecordMealPlanTally` opens one transaction and does three things in it: marks each decided option `chosen` (with its `tiebroken` flag), and, only if `tally.Finalized`, sets the plan's status and enqueues the `meal_plan_finalized` event. Its comment explains why the event is emitted there and not by either caller: only inside that transaction can the event commit with the plan it describes.

Note what a member's request can do short of finalizing. Called before the deadline with some ballots missing, the tally may still return decisions for the leading events, and those are recorded. The plan stays `awaiting_votes` with some options already `chosen`.

There is no lock between the read and the write. Two concurrent calls on one plan can both tally an unfinalized plan and both record. Each would pick its own random tiebreak, and each would emit a finalized event.

A request carries a member's votes for one event: one row per option, each with a `Rank` and an `Abstain` flag. `ByUser` is overwritten with the caller, so a ballot can only be cast as yourself.

The gate is the eligibility query, and its predicate is `meal_plans.status = 'awaiting_votes'` on a live plan and event. It does not look at `voting_deadline`. The consequence: between the deadline passing and the next starter tick finalizing the plan (up to about a minute by default), new ballots are still accepted and still counted.

The loop after it resolves every named option through the plan and event the caller was just confirmed to own. Its comment gives the reason: that is what rejects an option ID from another account.

What is not gated:

- `UpdateMealPlanOptionVote` and `ArchiveMealPlanOptionVote`, further down this file, check account access and nothing about status. A vote can be changed or removed on a finalized plan. It has no effect, since a finalized plan is never tallied again.
- Voting on an event that an early tally already decided (the next steps show how that happens) is accepted for the same reason and ignored for the same reason.

`docs/meal_planning.md` carries a TODO to add validation here, so this is known and unimplemented, not an oversight of the tour.

No tally runs when a vote is cast. A plan whose last member has just voted stays `awaiting_votes` until someone asks for finalization or the deadline passes.

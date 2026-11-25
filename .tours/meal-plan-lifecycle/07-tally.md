Everything this function needs arrives as an argument, including the time and the tiebreak. Its comment says the tiebreak is a parameter so the tally is a pure function of its inputs; the tests pass a deterministic one.

The first check is the terminal guard: a plan whose status is already `finalized` returns `ErrAlreadyFinalized`. That one line is why `finalized` has no way out.

Then one pass over the events, in order:

- An event with no options, or one where some option is already `Chosen`, is skipped. This covers single-option events (chosen at creation) and events an earlier tally settled.
- `membersWithoutBallots` lists electorate members with no vote row on any of the event's options. An abstention is a vote row, so abstaining counts as having voted.
- `waiting` is sticky. Once any event is missing a ballot, that event and every later one are left undecided for as long as the deadline is ahead. The doc comment states the rule: the first event still waiting holds every later one open.
- Once the deadline has passed, `waiting` no longer blocks anything and every open event is decided on the ballots it has.

The last line is the transition: `tally.Finalized = deadlinePassed || !waiting`. A plan finalizes early only when every member has voted on every open event.

Three consequences worth holding:

1. Before the deadline, the result can be partial. Events ahead of the first incomplete one get decisions; the plan does not finalize.
2. The electorate only answers "who is missing". Ballots are counted from the vote rows, so a vote from someone who has since left the account still counts, as the docs note.
3. `deadlinePassed` compares against the caller's clock, while the scheduled starter's query uses the database's `CURRENT_TIMESTAMP`. The two agree only as well as those clocks do.

`AwaitingVotesFrom` is diagnostic. Its comment says it is for telling somebody why a plan did not finalize and decides nothing; today the only reader is the manager's log line.

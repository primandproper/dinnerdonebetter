Each event is a separate election run with `resenje.org/schulze`.

**Building ballots.** Vote rows are grouped by `ByUser` into one ballot per member, mapping option ID to rank. In that library the lowest number is the highest preference, and a candidate missing from a ballot ranks below every candidate on it. An abstaining row adds the option to the candidate set but leaves it off that member's ballot, so abstaining on an option is the same as ranking it last.

The candidate set is built from vote rows, not from the event's options. An option that received no vote row from anyone is not in the election and cannot win.

**What Schulze buys over plurality.** Plurality reads only each member's first choice, so two similar meals split their supporters and a third meal most people ranked last can win. Schulze compares every pair of options across all ballots and prefers the option that beats each other one head to head, following the strongest chain of pairwise wins when preferences cycle. A household's second choices count, which is the point of asking for a ranking. `docs/meal_planning.md` records that it was chosen after comparing tallying schemes and carries a TODO for an instant-runoff fallback for groups of two or three; no such fallback exists in this function.

**Determinism.** Candidates are sorted before the election, and the comment says why: the same ballots must produce the same results in the same order, so that the tiebreak is the only source of chance.

**Ties.** `Compute` reports a tie when there is more than one winner. `breakTie` then collects every result with the highest `Wins` count and returns `leaders[tiebreak(len(leaders))]`. In production `tiebreak` is `RandomTiebreak`, a non-cryptographic `rand.IntN`; its comment argues chance is the fairest arbiter and nothing about it needs to be unpredictable to an adversary. The winner is returned with `tiebroken = true`, which is stored on the option so clients can say so.

Two ballots that reach the tie path often in practice: a two-member household that disagrees, and an event where everyone abstained (every candidate has zero wins).

The early return when `candidateSet` is empty, `chosen = false`, is the case with no vote rows at all. The tour comes back to it at the end.

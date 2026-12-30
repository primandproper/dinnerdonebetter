What reaches a person over a plan's life is less than the event names suggest:

| Moment | What is sent |
| --- | --- |
| plan created by a person | one email to each verified account member (`internal/services/mealplanning/outbound`) |
| plan finalized | no email, no push. `meal_plan_finalized` goes to the outbox, is in the webhook catalog and the analytics allowlist, and no handler in this repo turns it into a message |
| prep task due | one push per task, from this worker |

The package comment on `outbound` says so directly: one event produces mail today. That is at odds with the comment on the saga's `steps`, which describes members as having already been notified of a finalized plan.

The reminder job is the second scheduled job from the scheduling step. Its default schedule is hourly from 08:00 to 21:00 US Central; the config comment says it carries its own zone because its correctness is a fact about people, and that per-user time zones are the real answer.

One `Work` call does three things in order:

1. **Discover.** A query selects tasks that are incomplete, have no `notification_sent_at`, and whose event has not started. Their IDs are enqueued on a platform work queue keyed by task ID.
2. **Claim.** Up to 100 tasks are leased for five minutes.
3. **Notify,** the highlighted function, for each claimed task.

The highlight is the guard. A lease can lapse while its holder is only slow, so two passes can briefly hold one task, and reading `MealPlanTaskNotificationHasBeenSent` first is what keeps that from being a second push. The stamp is written at the end of this function, after the push, under the same lease. The package doc explains why the send happens under the lease: the stamp is what makes a task stop being discoverable, so "complete" in the queue and "sent" in the database must be the same fact.

Recipients are the task's assignee, or every account member when it has none, which today is every generated task. A task with no reachable device is stamped and completed, because no number of attempts produces a phone. A task where devices exist and all refused is released and retried.

One thing re-arms a reminder: changing an event's start time, or swapping two events, clears `notification_sent_at` for its incomplete tasks, so the next pass discovers them again.

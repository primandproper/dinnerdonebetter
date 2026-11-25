Nothing so far happens on its own. A plan whose deadline passes sits in `awaiting_votes` until this job runs.

The domain hands the scheduler two jobs from `ScheduledJobs`: the finalization starter, highlighted, and the prep task reminder job below it. The composition root in `internal/build/jobs/scheduler` appends them to the application's own jobs, and `ddb worker scheduler` (`cmd/ddb/worker.go`) runs the result in one long-lived process alongside the outbox relay and the saga worker.

How a job is kept to one run across replicas, from the code and the primitives `jobs` package it is built on:

- The comment on the name constants at the top of this file: job names are also the distributed lock keys, so renaming one lets an old and a new replica both run it during a rollout.
- Every replica ticks; the one that takes the lock runs the job and the others skip.

The starter's default schedule (`internal/config/mealplanning_environment.go`) is an interval of one minute, a two minute timeout and a five minute lease. The comment there explains the choice: the job writes one row per plan and does none of the pipeline work, so it can run every minute where the finalizer it replaced ran every five, and that interval is the whole of the pipeline's scheduling latency.

The lock is the first of three layers, and the weakest. The next step shows the second (a claim on the plan row), and the saga steps show the third (a flag committed with each step's work). The design does not depend on the job lock holding: the starter's own code treats two replicas reading the same candidates as an ordinary outcome.

Each job resolves its worker from the container inside the closure, at tick time. The comment on `ScheduledJobs` gives the trade: a dependency that stopped being registered is a failed run, not a failed boot, and an integration test resolves them for that reason.

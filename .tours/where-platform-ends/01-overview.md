The root `CLAUDE.md` describes this repo in one sentence: one domain on top of an imported platform, where "every non-mealplanning store here is a thin wiring of a platform package". The platform is `github.com/primandproper/platform-go/v15` (pinned at v15.1.0 in `backend/go.mod`) over `primitives-go/v2` (v2.15.0). The domain is `internal/domain/mealplanning`.

This tour tests that sentence against the code, from the binary inward:

1. `cmd/ddb`, the one binary, and which of its workloads platform composes.
2. The composition root: the single call where platform's half of the container ends.
3. The config struct, which embeds platform's `service.Config` and keeps a row of blocks outside it.
4. One thin wiring (comments), store and surface, and the list that shows the same shape fourteen times.
5. One thicker wiring (identity) and what makes it thicker.
6. What is left in the `internal/domain/*` packages that are not mealplanning.
7. How mealplanning plugs into platform's seams: its registration package, the recording spine, the privacy registry.
8. The packages DDB still owns outright that are neither wiring nor the domain.
9. A measured reading of how far the repo is from "imports plus mealplanning".

Platform and primitives code is described here, never shown: every highlighted line is in this repo.

By the end you should be able to look at any file under `backend/internal` and say which of four things it is: platform's work reached through a constructor, a decision platform left to its consumer, glue that exists because of a specific gap in platform, or the domain.

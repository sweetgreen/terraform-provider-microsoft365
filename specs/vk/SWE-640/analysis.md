# Analysis: spec, plan and tasks cross-check

| # | Finding | Severity | Resolution |
|---|---|---|---|
| A1 | Learn documents only `Published` for `catalogStatus`. `Unpublished` is unverified on beta | Medium | Accepted in the validator because the brief asks for it. Acceptance tests 02, 03 and 04 create or PATCH `Unpublished`, so the run against sweetgreen-test confirms it before the upstream PR leaves draft |
| A2 | Learn's update page lists only `displayName` and `description` | Medium | PATCH also sends `isExternallyVisible` and `catalogStatus`. Acceptance test 03 confirms they apply. If Graph ignores them, the predicate times out with an error and state is never wrong |
| A3 | The constitution's post-write rule asks the error to name the stale attribute | Low | Upstream's `AttributesMatchPredicate` logs the path at debug level. Recorded as a deviation in `plan.md` (R2 forbids new shared helpers) |
| A4 | The pipeline's `/speckit.*` commands and `codex-review` skill aren't installed in this harness | Info | Artifacts written by hand from the `.specify/templates`. The review ran with `codex review --base <upstream sha>` |
| A5 | `make unittest` and `make lint` run across the whole module, and a local build of msgraph-beta-sdk-go needs about 10 GB | Info | Package-scoped runs: fork CI `pr-tests.yml` and `go-lint.yml` with `base_ref=0ecad605`, and a local `go test` on the package |
| A6 | `/docs` is generated. Upstream's `generate-docs.yml` also regenerates it weekly | Info | Run `make userdocs` when a full build fits. Otherwise the PR ships the template and examples, and the weekly job generates the page |

Every functional requirement has a task and a test: FR-1 is covered by tests 02, 03 and 10; FR-2
by 01, 08, 09 and 10; FR-3 by 04 and 11; FR-4 by 05; FR-5 by 14; FR-6 by the docs template.

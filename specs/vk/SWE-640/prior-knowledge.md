# SWE-640 prior knowledge

Taken from `knowledge/` on fork `main`, which is read-only for this stage.

## Upstreaming fork fixes (`knowledge/topics/upstreaming-fork-fixes.md`)

- Upstream PRs branch from `upstream/main` and are pushed to `origin`. Agents can't open PRs on
  deploymenttheory: every fine-grained PAT gets a 403. So save the body and hand David the compare link.
- Title regex: `^(feat|fix|docs|style|refactor|test|chore|build|ci|perf)(\(.+\))?: .+$`. Upstream
  squash-merges, so the title becomes the changelog line.
- Commits need a `@sweetgreen.com` author and committer email (ruleset GH013). Set `GIT_AUTHOR_*` and
  `GIT_COMMITTER_*`; don't change the shared git config.
- A local `go test` needs about 10 GB to compile msgraph-beta-sdk-go and stalls on this host. Run
  `pr-tests.yml` in the fork with `base_ref=<upstream sha>` instead. On fork runs the Codecov step
  always fails and golangci-lint can time out, so judge by the per-package `ok`/`FAIL` lines.

## Reading back after a Graph write (`knowledge/topics/entra-read-after-write-consistency.md`)

- Entra can serve a stale object straight after POST or PATCH. Poll with a `ConsistencyPredicate`
  and never sleep.
- Test it with a mock that serves the pre-write object for N reads, then expect an empty plan.
- Upstream now ships `crud.AttributesMatchPredicate` and `crud.NewReadWithRetryOptions`. Use those
  rather than a resource-local tracker, because R2 forbids new shared helpers and resource-local
  duplication is unnecessary.

## Graph group PATCH behaviour (`knowledge/topics/graph-group-patch-behaviour.md`)

- A successful PATCH returns 204 with no body, so never read the ID from the PATCH response.
  The catalog follows the same rule: Update keeps the ID from state.

## Precedent in upstream: `connected_organization` (#4844, IGV-01)

- It already calls `IdentityGovernance().EntitlementManagement()` on beta. It sends `""` to clear
  `description` and maps `""` back to null, and has a delete-outcome table test and an `acc-test-`
  acceptance suite with `CheckDestroyedAllFunc`. The catalog package copies this structure.

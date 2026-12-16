# SWE-640 implementation plan

1. **Fetch.** Run `git fetch origin upstream` and record `origin/main` (`0b162b1b`) and
   `upstream/main` (`0ecad605`, v1.8.0+14).
2. **Back up.** Push `0b162b1b` to `origin sg/main-pre-v1.8.0-rebase` and confirm with
   `git ls-remote` that it matches `origin/main`.
3. **Rebase.** Run `git rebase --onto upstream/main upstream/main` on a temporary branch, with the
   committer set to the sweetgreen identity. Resolve the conflicts, keeping the fork's runners and
   signing.
4. **Force-update.** Run `git push --force-with-lease=main:0b162b1b origin HEAD:main`. Stop if a
   ruleset rejects it.
5. **Branch.** Create `feat/access-package-catalog` from `upstream/main`.
6. **Verify the API.** Check Learn beta pages for the resource, create, get, update and delete,
   and check the SDK v0.169.0 `AccessPackageCatalog` getters and setters.
7. **Package.** Build the package from `_resource_template` and `connected_organization`:
   `resource.go`, `model.go`, `construct.go`, `state.go`, `crud.go` and `resource_test_helper.go`.
8. **Register.** Add the resource to `internal/provider/resources.go` and regenerate
   `provider_factories_test.go` with `scripts/pipeline/generate_test_factories.py`.
9. **Tests.**
   - `mocks/responders.go`: stateful, records request bodies, rejects null or read-only
     properties, and can serve stale reads after PATCH.
   - `resource_test.go`: minimal, maximal, both update directions, stale read, errors, invalid
     status and identity import.
   - `construct_test.go`: request body omission and description clearing.
   - `delete_test.go`: delete outcomes.
   - `create_test.go`: partial state when the read-back fails.
   - `resource_acceptance_test.go` with `acc-test-` fixtures.
10. **Docs.** Add the template under `templates/resources/` and the example `resource.tf` and
    `import.sh`. Run `make userdocs` when a build is possible.
11. **Verify.** Run `pr-tests.yml` and `go-lint.yml` in the fork with `base_ref=0ecad605`. Locally,
    run `go test` on the package when memory allows.
12. **Review.** Run a Codex review of the diff and fix what it confirms.
13. **Hand-off.** Push the branch, save `upstream-pr-body.md`, and give David the compare link. Ask
    for the go-ahead on acceptance tests against sweetgreen-test.

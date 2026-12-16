# Tasks: access package catalog resource

`[P]` marks tasks that can run in parallel within a layer.

## Layer 0: fork

- [x] T001 Back up `origin/main` to `sg/main-pre-v1.8.0-rebase` and confirm the SHA
- [x] T002 Rebase the 9 fork commits onto `upstream/main` and resolve the conflict in `tf-registry-goreleaser.yml`
- [x] T003 Force-update `origin/main` with a lease

## Layer 1: research

- [x] T010 [P] Check the beta Learn pages (resource, create, get, update, delete)
- [x] T011 [P] Check the SDK model and request builders
- [x] T012 [P] Search upstream issues and PRs for an existing catalog effort (none found)

## Layer 2: package

- [x] T020 [P] `resource.go` (schema, permissions, identity, import)
- [x] T021 [P] `model.go`
- [x] T022 [P] `construct.go`
- [x] T023 [P] `state.go`
- [x] T024 `crud.go` (needs T020 to T023)
- [x] T025 [P] `resource_test_helper.go`
- [x] T026 Register in `internal/provider/resources.go` and generate `provider_factories_test.go`

## Layer 3: tests and docs

- [x] T030 [P] `mocks/responders.go` and the fixtures
- [x] T031 [P] `resource_test.go` (unit tests 01 to 07)
- [x] T032 [P] `construct_test.go` (08 to 12)
- [x] T033 [P] `delete_test.go` (13) and `create_test.go` (14)
- [x] T034 [P] `resource_acceptance_test.go` and the acceptance HCL
- [x] T035 [P] Docs template and examples (`resource.tf`, `import.sh`)

## Layer 4: verification

- [x] T040 Codex review, with fixes applied (partial state on create, identity import)
- [x] T041 Unit tests and lint pass (fork CI: 14/14 tests pass with 86.1% coverage; lint 0 issues)
- [ ] T042 `make userdocs` (needs a full provider build; not possible on this host, so left to upstream's weekly docs job)
- [ ] T043 Acceptance tests against sweetgreen-test (needs David's go-ahead)

# Pull Request Description

## Summary

Adds `microsoft365_graph_beta_identity_and_access_access_package_catalog`, the first entitlement management catalog resource. It manages access package catalogs through the beta `/identityGovernance/entitlementManagement/accessPackageCatalogs` endpoint, with full CRUD and import by ID or by import-block identity.

| Attribute | Graph beta property | Kind |
|---|---|---|
| `display_name` | `displayName` | Required |
| `description` | `description` | Optional. Removing it clears it |
| `is_externally_visible` | `isExternallyVisible` | Optional + Computed (Graph default when unset) |
| `catalog_status` | `catalogStatus` | Optional + Computed: `Published` or `Unpublished` |
| `catalog_type` | `catalogType` | Computed (`UserManaged` / `ServiceDefault`) |
| `id`, `created_date_time`, `modified_date_time` | `id`, `createdDateTime`, `modifiedDateTime` | Computed |

Every property name comes from the beta [accessPackageCatalog resource type](https://learn.microsoft.com/en-us/graph/api/resources/accesspackagecatalog?view=graph-rest-beta). The v1.0 resource calls the status `state`. This resource uses the beta `catalogStatus` name.

Behaviour:

- **Request bodies:** unset or unknown optional properties are left out, never sent as `null` (R4). Read-only `catalogType` and the timestamps are never sent. On update, an unset `description` is sent as `""` so that removing it clears it, and `""` reads back as null, the same as `connected_organization`.
- **Read after write:** Create and Update read back through `crud.ReadWithRetry` with `crud.AttributesMatchPredicate` on `display_name`, `description`, `is_externally_visible` and `catalog_status` (ADR-002, ADR-003). A stale read after a write is retried rather than stored. There are no sleeps.
- **Partial state:** Create records the new catalog with `crud.SetPartialState` before the read-back, so a failed read doesn't orphan it.
- **Import:** `ImportStatePassthroughWithIdentity` supports both `terraform import` and `import { identity = { id = ... } }`.
- **Delete:** `crud.DeleteWithRetry`, which treats 404 as already deleted.

Built from `_resource_template` and modelled on `connected_organization` (#4844). It is registered in `internal/provider/resources.go`. There are no new shared helpers.

### Issue Reference

No existing issue or PR. Searching issues and PRs for "access package catalog", "accessPackageCatalog", "access_package_catalog" and "entitlement management catalog" returned nothing. This extends epic #4801 (Identity governance) with the first catalog-side resource. Happy to open an `[IGV-NN] Add microsoft365_graph_beta_identity_and_access_access_package_catalog resource` issue if you'd like one to track it.

### Motivation and Context

The provider has no entitlement management catalog, access package, assignment policy or role assignment resources, so these have to be managed with `azuread` even in configurations that use this provider for everything else in Entra. The catalog comes first because the others depend on it. Each will follow as its own PR, one resource per PR as in the #4799 backlog.

Microsoft Learn references (beta):

- [accessPackageCatalog resource type](https://learn.microsoft.com/en-us/graph/api/resources/accesspackagecatalog?view=graph-rest-beta)
- [Create accessPackageCatalog](https://learn.microsoft.com/en-us/graph/api/entitlementmanagement-post-accesspackagecatalogs?view=graph-rest-beta): `POST`, returns `201 Created`
- [Get accessPackageCatalog](https://learn.microsoft.com/en-us/graph/api/accesspackagecatalog-get?view=graph-rest-beta): `GET`, returns `200 OK`
- [Update accessPackageCatalog](https://learn.microsoft.com/en-us/graph/api/accesspackagecatalog-update?view=graph-rest-beta): `PATCH`, returns `204 No Content`
- [Delete accessPackageCatalog](https://learn.microsoft.com/en-us/graph/api/accesspackagecatalog-delete?view=graph-rest-beta): `DELETE`, returns `204 No Content`

**Permissions** (least privileged on every page above; no higher-privileged permission is listed):

- `ReadPermissions`: `EntitlementManagement.Read.All`
- `WritePermissions`: `EntitlementManagement.ReadWrite.All`

Both are listed in the generated docs. Entitlement management needs Microsoft Entra ID Governance or Entra ID P2 on the tenant.

Two notes on the Learn pages:

- The resource page documents `Published` as the value of `catalogStatus` and names no other value. The resource also accepts `Unpublished`, the other status the entitlement management catalog APIs use. The maximal acceptance test creates an `Unpublished` catalog.
- The update page's table lists `displayName` and `description`. The resource also sends `isExternallyVisible` and `catalogStatus` on PATCH. Acceptance test 03 (minimal to maximal) changes both in place, and the consistency predicate would fail the apply if Graph ignored either.

### Dependencies

None. msgraph-beta-sdk-go v0.169.0 already has `AccessPackageCatalogs()`.

## Type of Change

- [ ] 🐛 Bug fix (non-breaking change which fixes an issue)
- [x] ✨ New feature (non-breaking change which adds functionality)
- [ ] 💥 Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] 📝 Documentation update (Wiki/README/Code comments)
- [ ] ♻️ Refactor (code improvement without functional changes)
- [ ] 🎨 Style update (formatting, renaming)
- [ ] 🔧 Configuration change
- [ ] 📦 Dependency update

## Testing

- [x] I have added unit tests that prove my fix is effective or that my feature works
  - `TestUnitResourceAccessPackageCatalog_01` to `_07` run against stateful httpmock responders in `mocks/responders.go`. The mock records request bodies and returns 400 for any property sent as `null` and for read-only properties.
    - 01: minimal. The POST body omits `description`, `isExternallyVisible` and `catalogStatus`. Covers import by ID and by identity.
    - 02: maximal.
    - 03 and 04: update in both directions. 04 checks that the PATCH sends `description: ""`.
    - 05: Graph serves the pre-PATCH catalog for two reads. State still ends with the new values, and the next plan is empty.
    - 06: 403 error handling.
    - 07: an invalid `catalog_status` fails validation.
  - `_08` to `_12` test `constructResource` and the state mapping directly. 08 shows that an unset `description` is left out of the create body.
  - `_13` covers delete outcomes (503 retry, 404, 403, 400, deadline, retry limit).
  - `_14` shows that a failed read-back after create keeps the ID in state with no unknown values.
- [x] New and existing unit tests pass with my changes (run in CI on our fork; see Additional Notes)
- [ ] I have tested this code in the following browsers/environments: `TestAccResourceAccessPackageCatalog_01` to `_04` (`acc-test-` catalogs, `CheckDestroyedAllFunc`): _pending a run against our test tenant_

## Quality Checklist

- [x] I have reviewed my own code before requesting review
- [x] I have verified there are no other open Pull Requests for the same update/change
- [x] All CI/CD pipelines pass without errors or warnings (`pr-tests.yml` and `go-lint.yml`, dispatched on our fork)
- [x] My code follows the established style guidelines of this project
- [x] I have added necessary documentation (if appropriate)
- [x] I have commented my code, particularly in complex areas
- [x] I have made corresponding changes to the README and other relevant documentation
- [x] My changes generate no new warnings
- [x] I have performed a self-review of my own code
- [x] My code is properly formatted according to project standards

## Additional Notes

- Docs: `templates/resources/graph_beta_identity_and_access_access_package_catalog.md.tmpl` and `examples/resources/microsoft365_graph_beta_identity_and_access_access_package_catalog/` (`resource.tf`, `import.sh`).
- Test results, on `pr-tests.yml` and `go-lint.yml` dispatched on our fork with `base_ref=0ecad605`:
  - `ok .../identity_and_access/graph_beta/access_package_catalog` with 14/14 `TestUnitResourceAccessPackageCatalog_*` passing and **86.1%** statement coverage. Race detection passed.
  - golangci-lint 2.15.0 reports **0 issues** on `access_package_catalog` and `access_package_catalog/mocks`, and the provider registry lint passed.
- `/docs` is not included. A local `make userdocs` needs a full provider build, which our build host couldn't fit in memory. The weekly `generate-docs.yml` run will generate the page from the template, or I can push the generated file if you'd prefer it in this PR.

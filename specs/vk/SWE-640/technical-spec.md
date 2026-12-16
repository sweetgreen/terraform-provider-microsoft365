# SWE-640 technical spec: access package catalog resource

## Problem

terraform-infrastructure manages Entra groups with the microsoft365 provider, but its
entitlement-management catalogs ("Business Applications", CSEQ-4243; "OpsAgent Grantable
Access", CSEQ-4294) live on `azuread`. The reason is that neither the fork (0.44.0-alpha) nor
upstream (1.8.0) has any entitlement-management catalog resource. This task adds the first one
upstream, through the fork.

## Part 1: rebase the fork

- Back up `sweetgreen:main` (`0b162b1b`) as `sg/main-pre-v1.8.0-rebase`, and confirm it matches before
  touching `main`.
- Rebase the 9 fork-only commits onto `upstream/main` (`0ecad605`, v1.8.0+14). When there is a conflict,
  take upstream's version, except for the fork's runner, signing and release settings.
- Force-update `main` with a lease on the old SHA. Stop if a ruleset blocks it.
- Commit as `@sweetgreen.com` with `GIT_*` environment variables, because of ruleset GH013.

## Part 2: resource

| Item | Value |
|---|---|
| Resource | `microsoft365_graph_beta_identity_and_access_access_package_catalog` |
| Package | `internal/services/resources/identity_and_access/graph_beta/access_package_catalog/` (`graphBetaIdentityAndAccessAccessPackageCatalog`) |
| Endpoint | beta `/identityGovernance/entitlementManagement/accessPackageCatalogs[/{id}]` (POST 201, GET 200, PATCH 204, DELETE 204) |
| SDK | `IdentityGovernance().EntitlementManagement().AccessPackageCatalogs()` in msgraph-beta-sdk-go v0.169.0, model `AccessPackageCatalog` |
| Permissions | Read `EntitlementManagement.Read.All`; Write `EntitlementManagement.ReadWrite.All` (least privileged on every Learn page) |
| Import | By ID, and by `identity = { id = ... }` in an import block |

### Schema (beta property names, checked against Learn)

| Attribute | Graph property | Kind | Notes |
|---|---|---|---|
| `id` | `id` | Computed | GUID, `UseStateForUnknown` |
| `display_name` | `displayName` | Required | |
| `description` | `description` | Optional | Left out of the POST when unset. Sent as `""` on PATCH to clear it; `""` reads back as null |
| `is_externally_visible` | `isExternallyVisible` | Optional+Computed | Graph supplies the default when unset |
| `catalog_status` | `catalogStatus` | Optional+Computed | `Published` or `Unpublished`. v1.0 calls this `state`; the beta name is used |
| `catalog_type` | `catalogType` | Computed | `UserManaged` or `ServiceDefault`. Never sent |
| `created_date_time` | `createdDateTime` | Computed | `UseStateForUnknown` |
| `modified_date_time` | `modifiedDateTime` | Computed | |

Out of scope: `createdBy`, `modifiedBy`, `privilegeLevel` and `uniqueName` (not in the brief), and
every navigation property.

### Behaviour

- Unset or unknown optional values are never sent, and never sent as null (R4).
- Create and Update read back through `crud.ReadWithRetry` with
  `crud.AttributesMatchPredicate(plan, display_name, description, is_externally_visible, catalog_status)`.
  `id` must be populated (ADR-002/003). There are no sleeps.
- Create records partial state (`crud.SetPartialState`) before the read-back, so a failed read
  doesn't orphan the catalog.
- Delete uses `crud.DeleteWithRetry` and treats 404 as already deleted.
- Graph errors go through `errors.HandleKiotaGraphError` with the resource's permissions.

## Part 3: PR

- Branch `feat/access-package-catalog` from `upstream/main`, pushed to the fork.
- Title: `feat: add microsoft365_graph_beta_identity_and_access_access_package_catalog resource`.
- Body: upstream template, with Learn links and permissions. Saved as `upstream-pr-body.md`.

## Acceptance

- `TestUnitResourceAccessPackageCatalog_*` pass. One of them proves an unset `description` is left
  out of the POST body, checked against the captured HTTP request and the serialized model.
- Lint is clean on the changed package.
- Acceptance tests (`TestAccResourceAccessPackageCatalog_*`) run against sweetgreen-test only with
  David's go-ahead. They create, update, import and delete `acc-test-` catalogs, and
  `CheckDestroyedAllFunc` confirms nothing is left behind.

---
title: Entitlement management access package catalogs (Graph beta)
tags: [graph, entitlement-management, identity-governance, upstream, task-SWE-640]
updated: 2026-12-16
---

# Entitlement management access package catalogs

## Where it lives

- The provider had no entitlement management catalog resource up to upstream 1.8.0. SWE-640 adds
  `microsoft365_graph_beta_identity_and_access_access_package_catalog` in
  `internal/services/resources/identity_and_access/graph_beta/access_package_catalog/`.
  It is on fork branch `feat/access-package-catalog`, cut from `upstream/main`, and the upstream PR
  is still to be opened by a human.
- The pattern to copy for the next entitlement management resources (access package, assignment
  policy, catalog role assignment) is `connected_organization` and this catalog package.

## Graph facts (beta)

- Path: `/identityGovernance/entitlementManagement/accessPackageCatalogs`. The SDK call is
  `IdentityGovernance().EntitlementManagement().AccessPackageCatalogs().ByAccessPackageCatalogId(id)`
  (msgraph-beta-sdk-go v0.169.0).
- POST returns 201 with the object. GET returns 200. PATCH and DELETE return **204 with no body**.
- Property names: beta uses `catalogStatus` (`Published`, or `Unpublished` for the portal's
  "Enabled = No") and `catalogType` (`UserManaged` / `ServiceDefault`). **v1.0 calls the status
  `state`.** Don't mix the two.
- In the SDK, `catalogStatus` and `catalogType` are plain `*string`, not enums.
- Learn's update page lists only `displayName` and `description`. Whether PATCH applies
  `isExternallyVisible` and `catalogStatus` is checked by acceptance test 03 and still needs a
  live run.
- Permissions: `EntitlementManagement.Read.All` and `EntitlementManagement.ReadWrite.All`, the least
  privileged on every page. Licence: Entra ID Governance or P2.

## Provider patterns used

- Post-write consistency: upstream now has `crud.AttributesMatchPredicate(req.Plan, ...)` with
  `crud.NewReadWithRetryOptions`. Use it instead of a resource-local tracker. Unknown plan values
  (Optional+Computed left unset) are skipped automatically.
- Call `crud.SetPartialState` before the read-back in Create, so a failed read leaves the ID in
  state and no unknowns. (Codex flagged its absence.)
- A resource that implements `IdentitySchema` should import with
  `resource.ImportStatePassthroughWithIdentity(ctx, path.Root("id"), path.Root("id"), req, resp)`.
  Plain `ImportStatePassthroughID` leaves `id` null for `import { identity = {...} }` blocks.
  (Also flagged by Codex.) `connected_organization` still has this gap upstream.
- Mock pattern: record POST and PATCH bodies (`mocks.Requests()`) so a unit test can assert that a
  property was **omitted** at the HTTP level, not just in the serialized model.

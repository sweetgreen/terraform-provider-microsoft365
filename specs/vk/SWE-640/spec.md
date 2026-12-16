# Feature spec: entitlement management access package catalog resource

**Task**: SWE-640 · **Branch**: `feat/access-package-catalog` (from `upstream/main`)

## Why

Practitioners who manage Entra with this provider can't manage entitlement-management catalogs,
so Sweetgreen keeps those catalogs on `azuread`. A catalog resource is the first building block.
Access packages, policies and catalog role assignments each depend on it, and each follows in a
separate PR.

## User stories

1. **(P1) Create a catalog.** As an operator, I declare a catalog with a name and get a catalog in
   Entra whose ID I can reference from other resources.
   *Acceptance:* apply creates it, and the plan straight after apply is empty.
2. **(P1) Change a catalog in place.** Changing the name, description, external visibility or
   status updates the same catalog, with no replacement.
3. **(P1) Adopt an existing catalog.** `terraform import` with the catalog ID, or an import
   block with `identity = { id = ... }`, brings it under management with no diff.
4. **(P2) Delete a catalog.** Destroy removes it, and a catalog already gone counts as deleted.

## Functional requirements

- FR-1: Use the beta `accessPackageCatalog` property names, including `catalogStatus` (not v1.0's
  `state`).
- FR-2: Leave unset optional values out of request bodies. Never send null. Never send read-only
  properties.
- FR-3: Removing `description` from configuration clears it in Graph.
- FR-4: After a write, state must reflect the written values even if Graph serves a stale read first.
- FR-5: A catalog Graph has created must remain in state if the read-back fails.
- FR-6: Declare and document least-privilege permissions (`EntitlementManagement.Read.All` and
  `EntitlementManagement.ReadWrite.All`).

## Clarifications (resolved)

- *Unset `is_externally_visible` and `catalog_status`: default them or let Graph decide?* Let Graph
  decide. Both are Optional+Computed with `UseStateForUnknown`. Graph's create example returns
  `catalogStatus: Published`, and a guessed default would fight existing catalogs on import.
- *Is `Unpublished` valid on beta?* Learn names only `Published`. `Unpublished` is the other value
  the entitlement-management APIs have used, and the brief asks for it. The maximal acceptance test
  creates an `Unpublished` catalog to confirm it against a live tenant before merge.
- *Learn's update page lists only `displayName` and `description`. Should `isExternallyVisible` and
  `catalogStatus` be PATCHed?* Yes. The resource sends them, and acceptance test 03 (minimal to
  maximal) confirms Graph applies them. If Graph ignores them, the consistency predicate fails the
  apply rather than storing a wrong state.
- *Catalog role assignment in the same PR?* No. One resource per PR, as in upstream's backlog.

## Success criteria

- The unit tests prove FR-1 to FR-5 offline.
- Lint is clean on the package.
- The acceptance suite (with go-ahead) creates, updates, imports and deletes `acc-test-` catalogs
  and leaves none behind.

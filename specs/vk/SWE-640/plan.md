# Technical plan: access package catalog resource

## Context

- Go, terraform-plugin-framework, msgraph-beta-sdk-go v0.169.0 and httpmock. There are no new
  dependencies.
- Structure: one package per resource (R1), built from `_resource_template` and modelled on
  `identity_and_access/graph_beta/connected_organization`.

## Research

| Question | Answer | Source |
|---|---|---|
| Beta property names | `displayName`, `description`, `isExternallyVisible`, `catalogStatus`, `catalogType`, `createdDateTime`, `modifiedDateTime` | [accessPackageCatalog (beta)](https://learn.microsoft.com/en-us/graph/api/resources/accesspackagecatalog?view=graph-rest-beta) |
| Create | `POST .../accessPackageCatalogs` returns 201 with the object; the body takes displayName, description and isExternallyVisible | [Create](https://learn.microsoft.com/en-us/graph/api/entitlementmanagement-post-accesspackagecatalogs?view=graph-rest-beta) |
| Read | `GET .../accessPackageCatalogs/{id}` returns 200 | [Get](https://learn.microsoft.com/en-us/graph/api/accesspackagecatalog-get?view=graph-rest-beta) |
| Update | `PATCH .../accessPackageCatalogs/{id}` returns 204 with no body | [Update](https://learn.microsoft.com/en-us/graph/api/accesspackagecatalog-update?view=graph-rest-beta) |
| Delete | `DELETE .../accessPackageCatalogs/{id}` returns 204 | [Delete](https://learn.microsoft.com/en-us/graph/api/accesspackagecatalog-delete?view=graph-rest-beta) |
| Permissions | Read `EntitlementManagement.Read.All`; write `EntitlementManagement.ReadWrite.All`; no higher privilege listed | Each page's permissions table |
| SDK | `AccessPackageCatalogs().ByAccessPackageCatalogId(id)`; status and type are `*string`, not enums | msgraph-beta-sdk-go v0.169.0 |
| Consistency | `crud.AttributesMatchPredicate` against the plan; unknown expected values are skipped | `internal/services/common/crud/consistency_predicate.go`, ADR-002 |

## Data model

`AccessPackageCatalogResourceModel` has `ID`, `DisplayName`, `Description`, `IsExternallyVisible`,
`CatalogStatus`, `CatalogType`, `CreatedDateTime`, `ModifiedDateTime` and `Timeouts`.

## Contracts

- **POST body:** `displayName`, plus `description`, `isExternallyVisible` and `catalogStatus` when
  they are known and not null.
- **PATCH body:** the same, except that `description` is `""` when it is null.
- **State:** `description` of `""` maps to null. Everything else maps directly.
- **Mock:** rejects null values or read-only properties with a 400, records bodies, and can serve
  the pre-PATCH object for N reads.

## Constitution check

- IV Upstream first: the branch is cut from `upstream/main` and holds only this change.
- V Evidence: every property and status code cites Learn, and the open `Unpublished` and PATCH
  questions go to acceptance tests.
- VI Mock tests: the unit tests run offline.
- Post-write consistency constraint: met with upstream's shared predicate. It logs the stale path
  at debug level, but the final error doesn't name the attribute. This is a recorded deviation:
  R2 forbids a new shared helper, and upstream's own resources use this predicate.

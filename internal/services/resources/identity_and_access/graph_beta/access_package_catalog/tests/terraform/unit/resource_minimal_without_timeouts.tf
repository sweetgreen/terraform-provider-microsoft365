# Same catalog as resource_minimal.tf without timeouts: an import block plans against this config,
# and timeouts are never imported, so leaving them out lets the import plan be a no-op.
resource "microsoft365_graph_beta_identity_and_access_access_package_catalog" "test" {
  display_name = "unit-test-access-package-catalog-minimal"
}

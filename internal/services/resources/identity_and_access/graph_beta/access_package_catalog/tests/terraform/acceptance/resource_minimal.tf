# ==============================================================================
# Random Suffix for Unique Resource Names
# ==============================================================================

resource "random_string" "suffix" {
  length  = 8
  special = false
  upper   = false
}

# ==============================================================================
# Access Package Catalog - Minimal
# ==============================================================================

resource "microsoft365_graph_beta_identity_and_access_access_package_catalog" "test" {
  display_name = "acc-test-access-package-catalog-${random_string.suffix.result}"

  timeouts = {
    create = "180s"
    read   = "180s"
    update = "180s"
    delete = "180s"
  }
}

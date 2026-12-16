# ==============================================================================
# Random Suffix for Unique Resource Names
# ==============================================================================

resource "random_string" "suffix" {
  length  = 8
  special = false
  upper   = false
}

# ==============================================================================
# Access Package Catalog - Maximal
# ==============================================================================

resource "microsoft365_graph_beta_identity_and_access_access_package_catalog" "test" {
  display_name          = "acc-test-access-package-catalog-maximal-${random_string.suffix.result}"
  description           = "Access package catalog managed by Terraform acceptance tests"
  is_externally_visible = false
  catalog_status        = "Unpublished"

  timeouts = {
    create = "180s"
    read   = "180s"
    update = "180s"
    delete = "180s"
  }
}

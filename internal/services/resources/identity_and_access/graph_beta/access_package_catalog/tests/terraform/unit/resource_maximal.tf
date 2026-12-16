resource "microsoft365_graph_beta_identity_and_access_access_package_catalog" "test" {
  display_name          = "unit-test-access-package-catalog-maximal"
  description           = "Access package catalog managed by Terraform unit tests"
  is_externally_visible = false
  catalog_status        = "Unpublished"

  timeouts = {
    create = "180s"
    read   = "180s"
    update = "180s"
    delete = "180s"
  }
}

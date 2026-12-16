resource "microsoft365_graph_beta_identity_and_access_access_package_catalog" "test" {
  display_name = "unit-test-access-package-catalog-minimal"

  timeouts = {
    create = "180s"
    read   = "180s"
    update = "180s"
    delete = "180s"
  }
}

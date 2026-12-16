# Access package catalog for business applications.
# Access packages in this catalog can only be requested by users in the tenant.
resource "microsoft365_graph_beta_identity_and_access_access_package_catalog" "example" {
  display_name          = "Business Applications"
  description           = "Access packages for line-of-business applications"
  is_externally_visible = false
  catalog_status        = "Published"

  timeouts = {
    create = "180s"
    read   = "180s"
    update = "180s"
    delete = "180s"
  }
}

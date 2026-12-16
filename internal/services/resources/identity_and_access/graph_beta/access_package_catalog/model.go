// REF: https://learn.microsoft.com/en-us/graph/api/resources/accesspackagecatalog?view=graph-rest-beta
package graphBetaIdentityAndAccessAccessPackageCatalog

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// AccessPackageCatalogResourceModel represents the schema for the AccessPackageCatalog resource
type AccessPackageCatalogResourceModel struct {
	ID                  types.String   `tfsdk:"id"`
	DisplayName         types.String   `tfsdk:"display_name"`
	Description         types.String   `tfsdk:"description"`
	IsExternallyVisible types.Bool     `tfsdk:"is_externally_visible"`
	CatalogStatus       types.String   `tfsdk:"catalog_status"`
	CatalogType         types.String   `tfsdk:"catalog_type"`
	CreatedDateTime     types.String   `tfsdk:"created_date_time"`
	ModifiedDateTime    types.String   `tfsdk:"modified_date_time"`
	Timeouts            timeouts.Value `tfsdk:"timeouts"`
}

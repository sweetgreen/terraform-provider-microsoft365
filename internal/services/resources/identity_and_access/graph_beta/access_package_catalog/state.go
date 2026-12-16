package graphBetaIdentityAndAccessAccessPackageCatalog

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteResourceStateToTerraform maps the remote access package catalog from Kiota SDK to Terraform state
func MapRemoteResourceStateToTerraform(ctx context.Context, data AccessPackageCatalogResourceModel, remote graphmodels.AccessPackageCatalogable) AccessPackageCatalogResourceModel {
	if remote == nil {
		tflog.Debug(ctx, "Remote resource is nil")
		return data
	}

	tflog.Debug(ctx, "Starting to map remote state to Terraform state", map[string]any{
		"resourceName": remote.GetDisplayName(),
		"resourceId":   remote.GetId(),
	})

	data.ID = convert.GraphToFrameworkString(remote.GetId())
	data.DisplayName = convert.GraphToFrameworkString(remote.GetDisplayName())
	data.IsExternallyVisible = convert.GraphToFrameworkBool(remote.GetIsExternallyVisible())
	data.CatalogStatus = convert.GraphToFrameworkString(remote.GetCatalogStatus())
	data.CatalogType = convert.GraphToFrameworkString(remote.GetCatalogType())
	data.CreatedDateTime = convert.GraphToFrameworkTime(remote.GetCreatedDateTime())
	data.ModifiedDateTime = convert.GraphToFrameworkTime(remote.GetModifiedDateTime())

	// Graph keeps a cleared description as "" (see constructResource); both "" and null mean no description.
	if description := remote.GetDescription(); description != nil && *description != "" {
		data.Description = types.StringValue(*description)
	} else {
		data.Description = types.StringNull()
	}

	tflog.Debug(ctx, "Finished mapping remote state to Terraform state", map[string]any{
		"resourceId": data.ID.ValueString(),
	})

	return data
}

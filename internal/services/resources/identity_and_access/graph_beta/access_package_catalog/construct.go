package graphBetaIdentityAndAccessAccessPackageCatalog

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/constructors"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource converts the Terraform resource model to a Kiota SDK model.
//
// Unset or unknown optional fields are omitted rather than sent as null. On update (isUpdate true) an
// unset description is sent as an empty string so that removing it from configuration clears it;
// Graph stores it as "" and the state mapping reads "" back as null. catalogType is read-only and never sent.
func constructResource(ctx context.Context, data *AccessPackageCatalogResourceModel, isUpdate bool) graphmodels.AccessPackageCatalogable {
	tflog.Debug(ctx, fmt.Sprintf("Constructing %s resource from model", ResourceName))

	requestBody := graphmodels.NewAccessPackageCatalog()

	convert.FrameworkToGraphString(data.DisplayName, requestBody.SetDisplayName)

	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		convert.FrameworkToGraphString(data.Description, requestBody.SetDescription)
	} else if isUpdate && data.Description.IsNull() {
		empty := ""
		requestBody.SetDescription(&empty)
	}

	convert.FrameworkToGraphBool(data.IsExternallyVisible, requestBody.SetIsExternallyVisible)
	convert.FrameworkToGraphString(data.CatalogStatus, requestBody.SetCatalogStatus)

	if err := constructors.DebugLogGraphObject(ctx, fmt.Sprintf("Final JSON to be sent to Graph API for resource %s", ResourceName), requestBody); err != nil {
		tflog.Error(ctx, "Failed to debug log object", map[string]any{
			"error": err.Error(),
		})
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished constructing %s resource", ResourceName))

	return requestBody
}

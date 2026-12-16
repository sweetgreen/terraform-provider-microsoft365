package graphBetaIdentityAndAccessAccessPackageCatalog

import (
	"context"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/exists"
)

// AccessPackageCatalogTestResource implements the types.TestResource interface for access package catalogs
type AccessPackageCatalogTestResource struct{}

// Exists checks whether the access package catalog exists in Microsoft Graph
func (r AccessPackageCatalogTestResource) Exists(ctx context.Context, _ any, state *terraform.InstanceState) (*bool, error) {
	//nolint:wrapcheck // Direct pass-through to generic helper with contextual errors
	return exists.CheckResourceExists(ctx, state, func(client *msgraphbetasdk.GraphServiceClient, ctx context.Context, state *terraform.InstanceState) error {
		_, err := client.IdentityGovernance().EntitlementManagement().AccessPackageCatalogs().ByAccessPackageCatalogId(state.ID).Get(ctx, nil)
		return err
	})
}

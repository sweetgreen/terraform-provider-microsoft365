package graphBetaIdentityAndAccessAccessPackageCatalog

import (
	"context"
	"net/http"
	"testing"
	"testing/synctest"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/require"

	providerclient "github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
)

// A catalog Graph created must stay in state even when the read-back fails, with the ID set and
// computed values null rather than unknown, so the next apply can manage or destroy it.
func TestUnitResourceAccessPackageCatalog_14_CreateKeepsPartialStateWhenReadFails(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const id = "22222222-2222-2222-2222-222222222222"
		transport := httpmock.NewMockTransport()
		transport.RegisterResponder("POST", "https://graph.microsoft.com/beta/identityGovernance/entitlementManagement/accessPackageCatalogs",
			httpmock.NewJsonResponderOrPanic(201, map[string]any{"id": id, "displayName": "catalog"}))
		transport.RegisterResponder("GET", "https://graph.microsoft.com/beta/identityGovernance/entitlementManagement/accessPackageCatalogs/"+id,
			httpmock.NewJsonResponderOrPanic(403, map[string]any{"error": map[string]string{"code": "Authorization_RequestDenied", "message": "Insufficient privileges"}}))

		r := NewAccessPackageCatalogResource().(*AccessPackageCatalogResource)
		r.client = providerclient.NewMockGraphClients(&http.Client{Transport: transport}).MockBetaClient

		ctx := context.Background()
		var schema resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &schema)

		model := minimalModel()
		model.ID = types.StringUnknown()
		model.IsExternallyVisible = types.BoolUnknown()
		model.CatalogStatus = types.StringUnknown()
		model.CatalogType = types.StringUnknown()
		model.CreatedDateTime = types.StringUnknown()
		model.ModifiedDateTime = types.StringUnknown()
		model.Timeouts = timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType, "read": types.StringType, "update": types.StringType, "delete": types.StringType,
		})}
		plan := tfsdk.Plan{Schema: schema.Schema}
		require.False(t, plan.Set(ctx, model).HasError())

		response := resource.CreateResponse{State: tfsdk.State{Schema: schema.Schema, Raw: tftypes.NewValue(schema.Schema.Type().TerraformType(ctx), nil)}}
		r.Create(ctx, resource.CreateRequest{Plan: plan}, &response)

		require.True(t, response.Diagnostics.HasError(), "a failed read-back must be reported")
		require.True(t, response.State.Raw.IsFullyKnown(), "state must not contain unknown values")

		var state AccessPackageCatalogResourceModel
		require.False(t, response.State.Get(ctx, &state).HasError())
		require.Equal(t, id, state.ID.ValueString())
		require.Equal(t, "catalog", state.DisplayName.ValueString())
		require.True(t, state.CatalogType.IsNull())
	})
}

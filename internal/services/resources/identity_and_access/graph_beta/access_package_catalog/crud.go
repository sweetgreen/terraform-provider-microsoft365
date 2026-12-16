package graphBetaIdentityAndAccessAccessPackageCatalog

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/crud"
	errors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/errors/kiota"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
)

// writeVisible returns the read options for the read-back after a write. Entitlement management can serve
// a stale catalog straight after a POST or PATCH, so the read retries until it reflects every configured
// value in the plan (ADR-002). Values Graph computes are unknown in the plan and are skipped.
func writeVisible(operation string, plan tfsdk.Plan) crud.ReadWithRetryOptions {
	matchOptions := crud.AttributeMatchOptions{
		Paths:        crud.RootPaths("display_name", "description", "is_externally_visible", "catalog_status"),
		RequireKnown: crud.RootPaths("id"),
	}
	return crud.NewReadWithRetryOptions(operation, ResourceName, crud.ReadWithConsistencyPredicate(crud.AttributesMatchPredicate(plan, matchOptions)))
}

// Create handles the Create operation for access package catalog resources.
//
// Operation: Creates a new access package catalog
// API Calls:
//   - POST /identityGovernance/entitlementManagement/accessPackageCatalogs
//
// Reference: https://learn.microsoft.com/en-us/graph/api/entitlementmanagement-post-accesspackagecatalogs?view=graph-rest-beta
func (r *AccessPackageCatalogResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var object AccessPackageCatalogResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting creation of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.Plan.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Create, CreateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	requestBody := constructResource(ctx, &object, false)

	createdResource, err := r.client.IdentityGovernance().EntitlementManagement().AccessPackageCatalogs().Post(ctx, requestBody, nil)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationCreate, r.WritePermissions)
		return
	}

	if createdResource == nil || createdResource.GetId() == nil || *createdResource.GetId() == "" {
		resp.Diagnostics.AddError(
			"Error extracting resource ID",
			fmt.Sprintf("Could not extract ID from created resource: %s. The API may not return the full resource on creation.", ResourceName),
		)
		return
	}

	object.ID = types.StringValue(*createdResource.GetId())

	tflog.Debug(ctx, fmt.Sprintf("Successfully created %s with ID: %s", ResourceName, object.ID.ValueString()))

	// Keep the created catalog in state, with unknown computed values as nulls, if the read-back below fails.
	resp.Diagnostics.Append(crud.SetPartialState(ctx, &resp.State, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	stateContainer := &crud.CreateResponseContainer{CreateResponse: resp}

	err = crud.ReadWithRetry(ctx, r.Read, readReq, stateContainer, writeVisible(constants.TfOperationCreate, req.Plan))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading resource state after create",
			fmt.Sprintf("Could not read resource state: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Create Method: %s", ResourceName))
}

// Read handles the Read operation for access package catalog resources.
//
// Operation: Retrieves an access package catalog by ID
// API Calls:
//   - GET /identityGovernance/entitlementManagement/accessPackageCatalogs/{id}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/accesspackagecatalog-get?view=graph-rest-beta
func (r *AccessPackageCatalogResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var object AccessPackageCatalogResourceModel
	var identity sharedmodels.ResourceIdentity

	tflog.Debug(ctx, fmt.Sprintf("Starting Read method for: %s", ResourceName))

	operation := constants.TfOperationRead
	if ctxOp := ctx.Value("retry_operation"); ctxOp != nil {
		if opStr, ok := ctxOp.(string); ok {
			operation = opStr
		}
	}

	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Reading %s with ID: %s", ResourceName, object.ID.ValueString()))

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Read, ReadTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	identity.ID = object.ID.ValueString()

	if resp.Identity != nil {
		resp.Diagnostics.Append(resp.Identity.Set(ctx, identity)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	remoteResource, err := r.client.IdentityGovernance().EntitlementManagement().AccessPackageCatalogs().ByAccessPackageCatalogId(object.ID.ValueString()).Get(ctx, nil)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, operation, r.ReadPermissions)
		return
	}

	object = MapRemoteResourceStateToTerraform(ctx, object, remoteResource)

	resp.Diagnostics.Append(resp.State.Set(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished Read Method: %s", ResourceName))
}

// Update handles the Update operation for access package catalog resources.
//
// Operation: Updates an existing access package catalog
// API Calls:
//   - PATCH /identityGovernance/entitlementManagement/accessPackageCatalogs/{id}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/accesspackagecatalog-update?view=graph-rest-beta
func (r *AccessPackageCatalogResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AccessPackageCatalogResourceModel
	var state AccessPackageCatalogResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Updating %s with ID: %s", ResourceName, state.ID.ValueString()))

	ctx, cancel := crud.HandleTimeout(ctx, plan.Timeouts.Update, UpdateTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	requestBody := constructResource(ctx, &plan, true)

	_, err := r.client.IdentityGovernance().EntitlementManagement().AccessPackageCatalogs().ByAccessPackageCatalogId(state.ID.ValueString()).Patch(ctx, requestBody, nil)
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationUpdate, r.WritePermissions)
		return
	}

	resp.Diagnostics.Append(crud.SetTimeoutsFromPlan(ctx, req.Plan, &resp.State)...)
	readReq := resource.ReadRequest{State: resp.State, ProviderMeta: req.ProviderMeta}
	stateContainer := &crud.UpdateResponseContainer{UpdateResponse: resp}

	err = crud.ReadWithRetry(ctx, r.Read, readReq, stateContainer, writeVisible(constants.TfOperationUpdate, req.Plan))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading resource state after update",
			fmt.Sprintf("Could not read resource state: %s: %s", ResourceName, err.Error()),
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished updating %s with ID: %s", ResourceName, state.ID.ValueString()))
}

// Delete handles the Delete operation for access package catalog resources.
//
// Operation: Deletes an access package catalog
// API Calls:
//   - DELETE /identityGovernance/entitlementManagement/accessPackageCatalogs/{id}
//
// Reference: https://learn.microsoft.com/en-us/graph/api/accesspackagecatalog-delete?view=graph-rest-beta
// Note: Deletion is permanent; there is no deleted items container for access package catalogs.
func (r *AccessPackageCatalogResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var object AccessPackageCatalogResourceModel

	tflog.Debug(ctx, fmt.Sprintf("Starting deletion of resource: %s", ResourceName))

	resp.Diagnostics.Append(req.State.Get(ctx, &object)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := crud.HandleTimeout(ctx, object.Timeouts.Delete, DeleteTimeout*time.Second, &resp.Diagnostics)
	if cancel == nil {
		return
	}
	defer cancel()

	catalogId := object.ID.ValueString()

	tflog.Info(ctx, fmt.Sprintf("Deleting %s with ID: %s", ResourceName, catalogId))

	deleteOptions := crud.DefaultDeleteWithRetryOptions()
	deleteOptions.ResourceTypeName = ResourceName
	deleteOptions.ResourceID = catalogId
	deleteOptions.RetryInterval = 5 * time.Second

	err := crud.DeleteWithRetry(ctx, func(ctx context.Context) error {
		deleteErr := r.client.IdentityGovernance().EntitlementManagement().AccessPackageCatalogs().ByAccessPackageCatalogId(catalogId).Delete(ctx, nil)
		if deleteErr != nil && errors.GraphError(ctx, deleteErr).StatusCode != 404 {
			return fmt.Errorf("failed to delete access package catalog %s: %w", catalogId, deleteErr)
		}
		return nil
	}, deleteOptions)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		errors.HandleKiotaGraphError(ctx, err, resp, constants.TfOperationDelete, r.WritePermissions)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Removing %s from Terraform state", ResourceName))

	resp.State.RemoveResource(ctx)

	tflog.Debug(ctx, fmt.Sprintf("Finished Delete Method: %s", ResourceName))
}

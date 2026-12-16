package graphBetaIdentityAndAccessAccessPackageCatalog

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
)

const (
	ResourceName  = "microsoft365_graph_beta_identity_and_access_access_package_catalog"
	CreateTimeout = 180
	UpdateTimeout = 180
	ReadTimeout   = 180
	DeleteTimeout = 180
)

// Values of the beta accessPackageCatalog catalogStatus property.
const (
	CatalogStatusPublished   = "Published"
	CatalogStatusUnpublished = "Unpublished"
)

var (
	// Basic resource interface (CRUD operations)
	_ resource.Resource = &AccessPackageCatalogResource{}

	// Allows the resource to be configured with the provider client
	_ resource.ResourceWithConfigure = &AccessPackageCatalogResource{}

	// Enables import functionality
	_ resource.ResourceWithImportState = &AccessPackageCatalogResource{}

	// Enables identity schema for list resource support
	_ resource.ResourceWithIdentity = &AccessPackageCatalogResource{}
)

// NewAccessPackageCatalogResource creates the access package catalog resource.
//
// Reference: https://learn.microsoft.com/en-us/graph/api/entitlementmanagement-post-accesspackagecatalogs?view=graph-rest-beta#permissions
func NewAccessPackageCatalogResource() resource.Resource {
	return &AccessPackageCatalogResource{
		ReadPermissions: []string{
			"EntitlementManagement.Read.All",
		},
		WritePermissions: []string{
			"EntitlementManagement.ReadWrite.All",
		},
		ResourcePath: "/identityGovernance/entitlementManagement/accessPackageCatalogs",
	}
}

// AccessPackageCatalogResource defines the Microsoft Graph client and permissions for the access package catalog resource.
type AccessPackageCatalogResource struct {
	client           *msgraphbetasdk.GraphServiceClient
	ReadPermissions  []string
	WritePermissions []string
	ResourcePath     string
}

// Metadata returns the resource type name.
func (r *AccessPackageCatalogResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

// Configure sets the client for the resource.
func (r *AccessPackageCatalogResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = client.SetGraphBetaClientForResource(ctx, req, resp, ResourceName)
}

// ImportState imports the resource state from either an import ID or an import block identity.
func (r *AccessPackageCatalogResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughWithIdentity(ctx, path.Root("id"), path.Root("id"), req, resp)
}

// IdentitySchema defines the identity schema used by list operations to uniquely identify instances.
func (r *AccessPackageCatalogResource) IdentitySchema(ctx context.Context, req resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

// Schema defines the schema for the resource.
func (r *AccessPackageCatalogResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages entitlement management access package catalogs in Microsoft Entra ID Governance using the `/identityGovernance/entitlementManagement/accessPackageCatalogs` endpoint. " +
			"A catalog is a container of access packages and the resources they grant access to. " +
			"See the [accessPackageCatalog resource type](https://learn.microsoft.com/en-us/graph/api/resources/accesspackagecatalog?view=graph-rest-beta).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique identifier of the access package catalog.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(constants.GuidRegex),
						"must be a valid GUID in the format '00000000-0000-0000-0000-000000000000'",
					),
				},
			},
			"display_name": schema.StringAttribute{
				MarkdownDescription: "The display name of the access package catalog.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the access package catalog. Removing it from configuration clears the description in Microsoft Graph.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"is_externally_visible": schema.BoolAttribute{
				MarkdownDescription: "Whether the access packages in this catalog can be requested by users outside of the tenant. " +
					"When not set, Microsoft Graph applies its default and the value is read back into state.",
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"catalog_status": schema.StringAttribute{
				MarkdownDescription: "Whether the access packages in this catalog are available for management. " +
					"Possible values are: `Published`, `Unpublished`. When not set, Microsoft Graph applies its default (`Published`) and the value is read back into state.",
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(CatalogStatusPublished, CatalogStatusUnpublished),
				},
			},
			"catalog_type": schema.StringAttribute{
				MarkdownDescription: "The type of the catalog. One of `UserManaged` or `ServiceDefault`. Catalogs created through this resource are `UserManaged`.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_date_time": schema.StringAttribute{
				MarkdownDescription: "The date and time the access package catalog was created, in ISO 8601 format in UTC.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"modified_date_time": schema.StringAttribute{
				MarkdownDescription: "The date and time the access package catalog was last modified, in ISO 8601 format in UTC.",
				Computed:            true,
			},
			"timeouts": commonschema.ResourceTimeouts(ctx),
		},
	}
}

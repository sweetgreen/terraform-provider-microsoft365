package graphBetaIdentityAndAccessAccessPackageCatalog

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	jsonserialization "github.com/microsoft/kiota-serialization-json-go"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"
)

func serializeCatalog(t *testing.T, body graphmodels.AccessPackageCatalogable) string {
	t.Helper()
	writer := jsonserialization.NewJsonSerializationWriter()
	if err := writer.WriteObjectValue("", body); err != nil {
		t.Fatalf("serialize access package catalog: %v", err)
	}
	content, err := writer.GetSerializedContent()
	if err != nil {
		t.Fatalf("read serialized access package catalog: %v", err)
	}
	return string(content)
}

func minimalModel() *AccessPackageCatalogResourceModel {
	return &AccessPackageCatalogResourceModel{
		DisplayName:         types.StringValue("catalog"),
		Description:         types.StringNull(),
		IsExternallyVisible: types.BoolNull(),
		CatalogStatus:       types.StringNull(),
		CatalogType:         types.StringNull(),
		CreatedDateTime:     types.StringNull(),
		ModifiedDateTime:    types.StringNull(),
	}
}

func assertOmitted(t *testing.T, body string, fields ...string) {
	t.Helper()
	for _, field := range fields {
		if strings.Contains(body, `"`+field+`"`) {
			t.Errorf("expected %s to be omitted, got %s", field, body)
		}
	}
}

func assertPresent(t *testing.T, body string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(body, fragment) {
			t.Errorf("expected %s in body, got %s", fragment, body)
		}
	}
}

// An unset description, and every other unset optional property, is left out of the create body rather than sent as null.
func TestUnitResourceAccessPackageCatalog_08_ConstructCreateOmitsUnsetDescription(t *testing.T) {
	json := serializeCatalog(t, constructResource(context.Background(), minimalModel(), false))

	assertOmitted(t, json, "description", "isExternallyVisible", "catalogStatus", "catalogType", "createdDateTime", "modifiedDateTime")
	assertPresent(t, json, `"displayName":"catalog"`)
	if strings.Contains(json, "null") {
		t.Errorf("expected no null values, got %s", json)
	}
}

// Unknown optional values are omitted too, on create and on update.
func TestUnitResourceAccessPackageCatalog_09_ConstructOmitsUnknownValues(t *testing.T) {
	data := minimalModel()
	data.Description = types.StringUnknown()
	data.IsExternallyVisible = types.BoolUnknown()
	data.CatalogStatus = types.StringUnknown()

	for _, isUpdate := range []bool{false, true} {
		json := serializeCatalog(t, constructResource(context.Background(), data, isUpdate))
		assertOmitted(t, json, "description", "isExternallyVisible", "catalogStatus")
	}
}

// Every configured writable property is sent; read-only catalogType is never sent.
func TestUnitResourceAccessPackageCatalog_10_ConstructSendsConfiguredValues(t *testing.T) {
	data := minimalModel()
	data.Description = types.StringValue("described")
	data.IsExternallyVisible = types.BoolValue(false)
	data.CatalogStatus = types.StringValue(CatalogStatusUnpublished)
	data.CatalogType = types.StringValue("UserManaged")

	json := serializeCatalog(t, constructResource(context.Background(), data, false))
	assertPresent(t, json, `"description":"described"`, `"isExternallyVisible":false`, `"catalogStatus":"Unpublished"`)
	assertOmitted(t, json, "catalogType")
}

// On update an unset description is sent as an empty string so Graph clears it.
func TestUnitResourceAccessPackageCatalog_11_ConstructUpdateClearsDescription(t *testing.T) {
	json := serializeCatalog(t, constructResource(context.Background(), minimalModel(), true))
	assertPresent(t, json, `"description":""`, `"displayName":"catalog"`)
}

// Graph returns a cleared description as ""; state reads it as null so the plan stays empty.
func TestUnitResourceAccessPackageCatalog_12_StateMapsEmptyDescriptionToNull(t *testing.T) {
	remote := graphmodels.NewAccessPackageCatalog()
	id := "11111111-1111-1111-1111-111111111111"
	empty := ""
	remote.SetId(&id)
	remote.SetDescription(&empty)

	got := MapRemoteResourceStateToTerraform(context.Background(), *minimalModel(), remote)
	if !got.Description.IsNull() {
		t.Errorf("expected null description, got %s", got.Description)
	}
	if got.ID.ValueString() != id {
		t.Errorf("expected id %s, got %s", id, got.ID)
	}

	unchanged := MapRemoteResourceStateToTerraform(context.Background(), *minimalModel(), nil)
	if unchanged.DisplayName.ValueString() != "catalog" {
		t.Errorf("expected a nil remote resource to leave state unchanged, got %s", unchanged.DisplayName)
	}
}

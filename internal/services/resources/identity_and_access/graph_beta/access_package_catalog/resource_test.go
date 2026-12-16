package graphBetaIdentityAndAccessAccessPackageCatalog_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	catalogMocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/access_package_catalog/mocks"
)

func setupMockEnvironment(catalogMock *catalogMocks.AccessPackageCatalogMock) *catalogMocks.AccessPackageCatalogMock {
	httpmock.Activate()
	mockClient := mocks.NewMocks()
	mockClient.AuthMocks.RegisterMocks()
	catalogMock.RegisterMocks()
	return catalogMock
}

func setupErrorMockEnvironment() *catalogMocks.AccessPackageCatalogMock {
	httpmock.Activate()
	mockClient := mocks.NewMocks()
	mockClient.AuthMocks.RegisterMocks()
	catalogMock := &catalogMocks.AccessPackageCatalogMock{}
	catalogMock.RegisterErrorMocks()
	return catalogMock
}

func loadUnitTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/unit/" + filename)
	if err != nil {
		panic("failed to load unit test config " + filename + ": " + err.Error())
	}
	return config
}

var unitTestResourceName = resourceType + ".test"

// lastRequestOmits checks that the most recent request with the given method did not carry the given properties.
func lastRequestOmits(method string, properties ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		requests := catalogMocks.Requests()
		for i := len(requests) - 1; i >= 0; i-- {
			if requests[i].Method != method {
				continue
			}
			for _, property := range properties {
				if value, ok := requests[i].Body[property]; ok {
					return fmt.Errorf("expected %s body to omit %s, got %v", method, property, value)
				}
			}
			return nil
		}
		return fmt.Errorf("no %s request was sent", method)
	}
}

// lastRequestHas checks a property value on the most recent request with the given method.
func lastRequestHas(method, property string, want any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		requests := catalogMocks.Requests()
		for i := len(requests) - 1; i >= 0; i-- {
			if requests[i].Method != method {
				continue
			}
			if got, ok := requests[i].Body[property]; !ok || got != want {
				return fmt.Errorf("expected %s body %s=%v, got %v (present: %t)", method, property, want, got, ok)
			}
			return nil
		}
		return fmt.Errorf("no %s request was sent", method)
	}
}

// Minimal configuration: only display_name. Unset optional properties are left out of the POST body
// and Graph's defaults for is_externally_visible and catalog_status are read back into state.
func TestUnitResourceAccessPackageCatalog_01_Minimal(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	catalogMock := setupMockEnvironment(&catalogMocks.AccessPackageCatalogMock{})
	defer httpmock.DeactivateAndReset()
	defer catalogMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_minimal.tf"),
				Check: resource.ComposeTestCheckFunc(
					lastRequestOmits("POST", "description", "isExternallyVisible", "catalogStatus", "catalogType"),
					lastRequestHas("POST", "displayName", "unit-test-access-package-catalog-minimal"),
					check.That(unitTestResourceName).Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(unitTestResourceName).Key("display_name").HasValue("unit-test-access-package-catalog-minimal"),
					check.That(unitTestResourceName).Key("description").DoesNotExist(),
					check.That(unitTestResourceName).Key("is_externally_visible").HasValue("true"),
					check.That(unitTestResourceName).Key("catalog_status").HasValue("Published"),
					check.That(unitTestResourceName).Key("catalog_type").HasValue("UserManaged"),
					check.That(unitTestResourceName).Key("created_date_time").IsSet(),
					check.That(unitTestResourceName).Key("modified_date_time").IsSet(),
				),
			},
			{
				ResourceName:            unitTestResourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// An import block with identity = { id = ... } supplies the ID through the resource identity, not the import ID.
				// Import blocks plan against the config, and timeouts are never imported, so this config has none.
				Config:          loadUnitTestTerraform("resource_minimal_without_timeouts.tf"),
				ResourceName:    unitTestResourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
		},
	})
}

// Maximal configuration: every writable property is sent on create.
func TestUnitResourceAccessPackageCatalog_02_Maximal(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	catalogMock := setupMockEnvironment(&catalogMocks.AccessPackageCatalogMock{})
	defer httpmock.DeactivateAndReset()
	defer catalogMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_maximal.tf"),
				Check: resource.ComposeTestCheckFunc(
					lastRequestHas("POST", "description", "Access package catalog managed by Terraform unit tests"),
					lastRequestHas("POST", "isExternallyVisible", false),
					lastRequestHas("POST", "catalogStatus", "Unpublished"),
					lastRequestOmits("POST", "catalogType"),
					check.That(unitTestResourceName).Key("display_name").HasValue("unit-test-access-package-catalog-maximal"),
					check.That(unitTestResourceName).Key("description").HasValue("Access package catalog managed by Terraform unit tests"),
					check.That(unitTestResourceName).Key("is_externally_visible").HasValue("false"),
					check.That(unitTestResourceName).Key("catalog_status").HasValue("Unpublished"),
					check.That(unitTestResourceName).Key("catalog_type").HasValue("UserManaged"),
				),
			},
			{
				ResourceName:            unitTestResourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// Minimal to maximal is an in-place PATCH.
func TestUnitResourceAccessPackageCatalog_03_MinimalToMaximal(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	catalogMock := setupMockEnvironment(&catalogMocks.AccessPackageCatalogMock{})
	defer httpmock.DeactivateAndReset()
	defer catalogMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_minimal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(unitTestResourceName).Key("catalog_status").HasValue("Published"),
					check.That(unitTestResourceName).Key("description").DoesNotExist(),
				),
			},
			{
				Config: loadUnitTestTerraform("resource_maximal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(unitTestResourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					lastRequestHas("PATCH", "displayName", "unit-test-access-package-catalog-maximal"),
					lastRequestHas("PATCH", "catalogStatus", "Unpublished"),
					lastRequestOmits("PATCH", "catalogType"),
					check.That(unitTestResourceName).Key("display_name").HasValue("unit-test-access-package-catalog-maximal"),
					check.That(unitTestResourceName).Key("description").HasValue("Access package catalog managed by Terraform unit tests"),
					check.That(unitTestResourceName).Key("is_externally_visible").HasValue("false"),
					check.That(unitTestResourceName).Key("catalog_status").HasValue("Unpublished"),
				),
			},
			{
				ResourceName:            unitTestResourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// Maximal to minimal clears the description with an empty string. is_externally_visible and
// catalog_status are Optional and Computed, so removing them from configuration keeps the current values.
func TestUnitResourceAccessPackageCatalog_04_MaximalToMinimal(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	catalogMock := setupMockEnvironment(&catalogMocks.AccessPackageCatalogMock{})
	defer httpmock.DeactivateAndReset()
	defer catalogMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_maximal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(unitTestResourceName).Key("description").HasValue("Access package catalog managed by Terraform unit tests"),
				),
			},
			{
				Config: loadUnitTestTerraform("resource_minimal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(unitTestResourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					lastRequestHas("PATCH", "description", ""),
					check.That(unitTestResourceName).Key("display_name").HasValue("unit-test-access-package-catalog-minimal"),
					check.That(unitTestResourceName).Key("description").DoesNotExist(),
					check.That(unitTestResourceName).Key("is_externally_visible").HasValue("false"),
					check.That(unitTestResourceName).Key("catalog_status").HasValue("Unpublished"),
				),
			},
			{
				ResourceName:            unitTestResourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// After a PATCH, Graph serves the old catalog for a few reads. The consistency predicate keeps reading
// until the update is visible, so state never records the stale values and the next plan is empty.
func TestUnitResourceAccessPackageCatalog_05_StaleReadAfterUpdate(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	catalogMock := setupMockEnvironment(&catalogMocks.AccessPackageCatalogMock{StaleReadsAfterUpdate: 2})
	defer httpmock.DeactivateAndReset()
	defer catalogMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_minimal.tf"),
			},
			{
				Config: loadUnitTestTerraform("resource_maximal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(unitTestResourceName).Key("display_name").HasValue("unit-test-access-package-catalog-maximal"),
					check.That(unitTestResourceName).Key("description").HasValue("Access package catalog managed by Terraform unit tests"),
					check.That(unitTestResourceName).Key("catalog_status").HasValue("Unpublished"),
				),
			},
			{
				Config: loadUnitTestTerraform("resource_maximal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

// Graph errors surface through the error handler.
func TestUnitResourceAccessPackageCatalog_06_ErrorHandling(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	catalogMock := setupErrorMockEnvironment()
	defer httpmock.DeactivateAndReset()
	defer catalogMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_minimal.tf"),
				ExpectError: regexp.MustCompile(`(?i)forbidden|insufficient privileges|403`),
			},
		},
	})
}

// An unsupported catalog_status value fails schema validation.
func TestUnitResourceAccessPackageCatalog_07_InvalidCatalogStatus(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	catalogMock := setupMockEnvironment(&catalogMocks.AccessPackageCatalogMock{})
	defer httpmock.DeactivateAndReset()
	defer catalogMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_invalid_status.tf"),
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
		},
	})
}

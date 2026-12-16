package graphBetaIdentityAndAccessAccessPackageCatalog_test

import (
	"regexp"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/destroy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/testlog"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	graphBetaIdentityAndAccessAccessPackageCatalog "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/access_package_catalog"
)

var (
	// Resource type name from the resource package
	resourceType = graphBetaIdentityAndAccessAccessPackageCatalog.ResourceName

	// testResource is the test resource implementation for access package catalogs
	testResource = graphBetaIdentityAndAccessAccessPackageCatalog.AccessPackageCatalogTestResource{}

	accTestResourceName = resourceType + ".test"
)

// Helper function to load test configs from acceptance directory
func loadAcceptanceTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/acceptance/" + filename)
	if err != nil {
		panic("failed to load acceptance config " + filename + ": " + err.Error())
	}
	return config
}

// accTestCase builds a test case with the shared pre-check, providers and destroy check.
func accTestCase(t *testing.T, steps []resource.TestStep) resource.TestCase {
	return resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: destroy.CheckDestroyedAllFunc(
			testResource,
			resourceType,
			10*time.Second,
		),
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {
				Source:            "hashicorp/random",
				VersionConstraint: constants.ExternalProviderRandomVersion,
			},
		},
		Steps: steps,
	}
}

func importStep(description string) resource.TestStep {
	return resource.TestStep{
		PreConfig: func() {
			testlog.StepAction(resourceType, description)
		},
		ResourceName:            accTestResourceName,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"timeouts"},
	}
}

func minimalChecks() resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		check.That(accTestResourceName).ExistsInGraph(testResource),
		check.That(accTestResourceName).Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
		check.That(accTestResourceName).Key("display_name").MatchesRegex(regexp.MustCompile(`^acc-test-access-package-catalog-[a-z0-9]{8}$`)),
		check.That(accTestResourceName).Key("description").DoesNotExist(),
		check.That(accTestResourceName).Key("is_externally_visible").IsSet(),
		check.That(accTestResourceName).Key("catalog_status").IsSet(),
		check.That(accTestResourceName).Key("catalog_type").HasValue("UserManaged"),
		check.That(accTestResourceName).Key("created_date_time").IsSet(),
		check.That(accTestResourceName).Key("modified_date_time").IsSet(),
	)
}

func maximalChecks() resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		check.That(accTestResourceName).ExistsInGraph(testResource),
		check.That(accTestResourceName).Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
		check.That(accTestResourceName).Key("display_name").MatchesRegex(regexp.MustCompile(`^acc-test-access-package-catalog-maximal-[a-z0-9]{8}$`)),
		check.That(accTestResourceName).Key("description").HasValue("Access package catalog managed by Terraform acceptance tests"),
		check.That(accTestResourceName).Key("is_externally_visible").HasValue("false"),
		check.That(accTestResourceName).Key("catalog_status").HasValue("Unpublished"),
		check.That(accTestResourceName).Key("catalog_type").HasValue("UserManaged"),
	)
}

// Minimal: display name only.
func TestAccResourceAccessPackageCatalog_01_Minimal(t *testing.T) {
	resource.Test(t, accTestCase(t, []resource.TestStep{
		{
			PreConfig: func() {
				testlog.StepAction(resourceType, "Creating minimal access package catalog")
			},
			Config: loadAcceptanceTestTerraform("resource_minimal.tf"),
			Check:  minimalChecks(),
		},
		importStep("Importing minimal access package catalog"),
	}))
}

// Maximal: description, external visibility, catalog status and timeouts.
func TestAccResourceAccessPackageCatalog_02_Maximal(t *testing.T) {
	resource.Test(t, accTestCase(t, []resource.TestStep{
		{
			PreConfig: func() {
				testlog.StepAction(resourceType, "Creating maximal access package catalog")
			},
			Config: loadAcceptanceTestTerraform("resource_maximal.tf"),
			Check:  maximalChecks(),
		},
		importStep("Importing maximal access package catalog"),
	}))
}

// Minimal to maximal: in-place update of every writable property.
func TestAccResourceAccessPackageCatalog_03_MinimalToMaximal(t *testing.T) {
	resource.Test(t, accTestCase(t, []resource.TestStep{
		{
			PreConfig: func() {
				testlog.StepAction(resourceType, "Creating minimal access package catalog")
			},
			Config: loadAcceptanceTestTerraform("resource_minimal.tf"),
			Check:  minimalChecks(),
		},
		{
			PreConfig: func() {
				testlog.StepAction(resourceType, "Updating access package catalog to maximal")
			},
			Config: loadAcceptanceTestTerraform("resource_maximal.tf"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(accTestResourceName, plancheck.ResourceActionUpdate),
				},
			},
			Check: maximalChecks(),
		},
		importStep("Importing updated access package catalog"),
	}))
}

// Maximal to minimal: in-place update that clears the description.
func TestAccResourceAccessPackageCatalog_04_MaximalToMinimal(t *testing.T) {
	resource.Test(t, accTestCase(t, []resource.TestStep{
		{
			PreConfig: func() {
				testlog.StepAction(resourceType, "Creating maximal access package catalog")
			},
			Config: loadAcceptanceTestTerraform("resource_maximal.tf"),
			Check:  maximalChecks(),
		},
		{
			PreConfig: func() {
				testlog.StepAction(resourceType, "Updating access package catalog to minimal")
			},
			Config: loadAcceptanceTestTerraform("resource_minimal.tf"),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(accTestResourceName, plancheck.ResourceActionUpdate),
				},
			},
			Check: resource.ComposeTestCheckFunc(
				minimalChecks(),
				check.That(accTestResourceName).Key("is_externally_visible").HasValue("false"),
				check.That(accTestResourceName).Key("catalog_status").HasValue("Unpublished"),
			),
		},
		importStep("Importing updated access package catalog"),
	}))
}

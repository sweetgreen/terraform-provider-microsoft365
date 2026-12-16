package mocks

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
)

const (
	collectionURL = "https://graph.microsoft.com/beta/identityGovernance/entitlementManagement/accessPackageCatalogs"
	itemURLRegex  = `=~^https://graph\.microsoft\.com/beta/identityGovernance/entitlementManagement/accessPackageCatalogs/[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`

	// unitTestDisplayNamePrefix prefixes every unit test display name; the remainder selects the response fixture.
	unitTestDisplayNamePrefix = "unit-test-access-package-catalog-"

	notFoundBody   = `{"error":{"code":"NotFound","message":"The access package catalog was not found."}}`
	forbiddenBody  = `{"error":{"code":"Authorization_RequestDenied","message":"Insufficient privileges to complete the operation."}}`
	badRequestBody = `{"error":{"code":"BadRequest","message":"Invalid request"}}`
)

var mockState struct {
	sync.Mutex
	catalogs map[string]map[string]any
	// staleReads holds, per catalog, the object as it was before the last PATCH and how many more
	// GETs serve it, to imitate entitlement management's eventual consistency.
	staleReads map[string]staleRead
	// requests records every POST and PATCH body in the order received.
	requests []RecordedRequest
}

type staleRead struct {
	object    map[string]any
	remaining int
}

// RecordedRequest is a POST or PATCH body the mock received.
type RecordedRequest struct {
	Method string
	Body   map[string]any
}

func init() {
	resetState()
	mocks.GlobalRegistry.Register("identity_and_access_access_package_catalog", &AccessPackageCatalogMock{})
}

func resetState() {
	mockState.Lock()
	defer mockState.Unlock()
	mockState.catalogs = make(map[string]map[string]any)
	mockState.staleReads = make(map[string]staleRead)
	mockState.requests = nil
}

// AccessPackageCatalogMock provides stateful httpmock responders for access package catalogs.
type AccessPackageCatalogMock struct {
	// StaleReadsAfterUpdate is how many GETs after each PATCH return the catalog as it was before the update.
	StaleReadsAfterUpdate int
}

var _ mocks.MockRegistrar = (*AccessPackageCatalogMock)(nil)

// Requests returns a copy of the POST and PATCH bodies received since the mock state was last reset.
func Requests() []RecordedRequest {
	mockState.Lock()
	defer mockState.Unlock()
	return append([]RecordedRequest(nil), mockState.requests...)
}

// getJSONFileForDisplayName determines which JSON file to load based on the catalog's display name.
// "unit-test-access-package-catalog-minimal" loads "post_access_package_catalog_minimal_success.json".
func getJSONFileForDisplayName(displayName string) string {
	if !strings.HasPrefix(displayName, unitTestDisplayNamePrefix) {
		return ""
	}

	scenario := strings.ReplaceAll(strings.TrimPrefix(displayName, unitTestDisplayNamePrefix), "-", "_")
	if scenario == "" {
		return ""
	}

	return fmt.Sprintf("post_access_package_catalog_%s_success.json", scenario)
}

// badRequest builds a Graph-style 400 response.
func badRequest(code, message string) *http.Response {
	resp, _ := httpmock.NewJsonResponse(400, map[string]any{"error": map[string]any{"code": code, "message": message}})
	return resp
}

// decodeAndRecord decodes a request body, records it, and rejects properties sent as null or read-only ones.
func decodeAndRecord(req *http.Request) (map[string]any, *http.Response) {
	var requestBody map[string]any
	if err := json.NewDecoder(req.Body).Decode(&requestBody); err != nil {
		return nil, badRequest("BadRequest", "Invalid request body")
	}

	mockState.Lock()
	mockState.requests = append(mockState.requests, RecordedRequest{Method: req.Method, Body: requestBody})
	mockState.Unlock()

	for key, value := range requestBody {
		if value == nil {
			return nil, badRequest("BadRequest", fmt.Sprintf("Property %s must be omitted rather than sent as null.", key))
		}
	}
	for _, readOnly := range []string{"catalogType", "createdDateTime", "modifiedDateTime", "createdBy", "modifiedBy"} {
		if _, ok := requestBody[readOnly]; ok {
			return nil, badRequest("BadRequest", fmt.Sprintf("Property %s is read-only.", readOnly))
		}
	}
	return requestBody, nil
}

func itemID(req *http.Request) string {
	parts := strings.Split(req.URL.Path, "/")
	return parts[len(parts)-1]
}

// RegisterMocks registers HTTP responders for successful resource operations.
func (m *AccessPackageCatalogMock) RegisterMocks() {
	resetState()
	staleReads := m.StaleReadsAfterUpdate

	// Create access package catalog - POST /identityGovernance/entitlementManagement/accessPackageCatalogs
	httpmock.RegisterResponder("POST", collectionURL, func(req *http.Request) (*http.Response, error) {
		requestBody, errResp := decodeAndRecord(req)
		if errResp != nil {
			return errResp, nil
		}

		displayName, ok := requestBody["displayName"].(string)
		if !ok {
			return badRequest("BadRequest", "displayName is required"), nil
		}

		jsonFileName := getJSONFileForDisplayName(displayName)
		if jsonFileName == "" {
			return badRequest("BadRequest", fmt.Sprintf("Unable to determine JSON file for displayName: %s", displayName)), nil
		}

		jsonData, err := helpers.ParseJSONFile("../tests/responses/validate_create/" + jsonFileName)
		if err != nil {
			return httpmock.NewStringResponse(500, fmt.Sprintf(`{"error":{"code":"InternalServerError","message":"Failed to load JSON response file: %s"}}`, err.Error())), nil
		}

		var responseObj map[string]any
		if err := json.Unmarshal([]byte(jsonData), &responseObj); err != nil {
			return httpmock.NewStringResponse(500, fmt.Sprintf(`{"error":{"code":"InternalServerError","message":"Failed to parse JSON response: %s"}}`, err.Error())), nil
		}

		// Graph stores what was sent; the fixture supplies its defaults for what was not.
		maps.Copy(responseObj, requestBody)

		newId := uuid.New().String()
		responseObj["id"] = newId

		mockState.Lock()
		mockState.catalogs[newId] = responseObj
		mockState.Unlock()

		return httpmock.NewJsonResponse(201, responseObj)
	})

	// Get access package catalog - GET /identityGovernance/entitlementManagement/accessPackageCatalogs/{id}
	httpmock.RegisterResponder("GET", itemURLRegex, func(req *http.Request) (*http.Response, error) {
		id := itemID(req)

		mockState.Lock()
		defer mockState.Unlock()

		if stale, ok := mockState.staleReads[id]; ok && stale.remaining > 0 {
			stale.remaining--
			mockState.staleReads[id] = stale
			return httpmock.NewJsonResponse(200, stale.object)
		}

		catalog, exists := mockState.catalogs[id]
		if !exists {
			return httpmock.NewStringResponse(404, notFoundBody), nil
		}

		return httpmock.NewJsonResponse(200, catalog)
	})

	// Update access package catalog - PATCH /identityGovernance/entitlementManagement/accessPackageCatalogs/{id}
	httpmock.RegisterResponder("PATCH", itemURLRegex, func(req *http.Request) (*http.Response, error) {
		id := itemID(req)

		requestBody, errResp := decodeAndRecord(req)
		if errResp != nil {
			return errResp, nil
		}

		mockState.Lock()
		defer mockState.Unlock()

		catalog, exists := mockState.catalogs[id]
		if !exists {
			return httpmock.NewStringResponse(404, notFoundBody), nil
		}

		if staleReads > 0 {
			mockState.staleReads[id] = staleRead{object: maps.Clone(catalog), remaining: staleReads}
		}

		maps.Copy(catalog, requestBody)
		catalog["modifiedDateTime"] = "2026-01-02T00:00:00Z"
		mockState.catalogs[id] = catalog

		return httpmock.NewStringResponse(204, ""), nil
	})

	// Delete access package catalog - DELETE /identityGovernance/entitlementManagement/accessPackageCatalogs/{id}
	httpmock.RegisterResponder("DELETE", itemURLRegex, func(req *http.Request) (*http.Response, error) {
		id := itemID(req)

		mockState.Lock()
		defer mockState.Unlock()

		if _, exists := mockState.catalogs[id]; exists {
			delete(mockState.catalogs, id)
			delete(mockState.staleReads, id)
			return httpmock.NewStringResponse(204, ""), nil
		}

		return httpmock.NewStringResponse(404, notFoundBody), nil
	})
}

// RegisterErrorMocks registers HTTP responders for API error responses.
func (m *AccessPackageCatalogMock) RegisterErrorMocks() {
	httpmock.RegisterResponder("POST", collectionURL, httpmock.NewStringResponder(403, forbiddenBody))
	httpmock.RegisterResponder("GET", itemURLRegex, httpmock.NewStringResponder(404, notFoundBody))
	httpmock.RegisterResponder("PATCH", itemURLRegex, httpmock.NewStringResponder(400, badRequestBody))
	httpmock.RegisterResponder("DELETE", itemURLRegex, httpmock.NewStringResponder(400, badRequestBody))
}

// CleanupMockState clears the resource mock state between tests.
func (m *AccessPackageCatalogMock) CleanupMockState() {
	resetState()
}

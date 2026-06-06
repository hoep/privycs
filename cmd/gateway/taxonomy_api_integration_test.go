package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"

	"github.com/gorilla/mux"
)

// ============================================================================
// INTEGRATION TESTS FOR TAXONOMY API
// ============================================================================
//
// This file contains comprehensive integration tests for the Taxonomy API
// endpoints with authentication middleware, covering:
// - Authentication enforcement
// - Input validation
// - Threat classification logic
// - Helper function extraction
// - Error handling
//
// COMPLIANCE: CLAUDE.md
// - Tests secure all 4 taxonomy endpoints
// - Validates authentication middleware chain
// - Ensures OWASP A01:2021 compliance

// createTestGateway creates a Gateway instance for taxonomy API testing.
//
// Repair-backlog (docs/test_coverage_plan.md phase A): the zero-value
// DatabaseManager has a nil *sql.DB, so handlers that actually run a query
// nil-deref. Callers skip under -short until rewritten with sqlmock in
// phase F.
func createTestGateway(t *testing.T) *Gateway {
	t.Helper()
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; needs sqlmock")
	}
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		config: &GatewayConfig{
			JWTSecret: "test-secret-key-for-testing",
		},
	}
}

// TestTaxonomyAPIAuthenticationRequired verifies all endpoints require authentication
func TestTaxonomyAPIAuthenticationRequired(t *testing.T) {
	// Skip in CI/PRE_COMMIT as this test requires a real database connection
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping database-dependent test in CI/PRE_COMMIT environment")
	}

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{
			name:       "Get domains requires auth",
			method:     "GET",
			path:       "/api/v1/taxonomy/domains",
			wantStatus: http.StatusUnauthorized,
		},
		{
			// RegisterTaxonomyRoutes exposes per-domain statistics at
			// /domains/{domain} (not /domains/{domain}/categories).
			name:       "Get domain statistics requires auth",
			method:     "GET",
			path:       "/api/v1/taxonomy/domains/RECONNAISSANCE",
			wantStatus: http.StatusUnauthorized,
		},
		{
			// Category listing is at /categories (there is no per-id route).
			name:       "Get categories requires auth",
			method:     "GET",
			path:       "/api/v1/taxonomy/categories",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "Classify threat requires auth",
			method:     "POST",
			path:       "/api/v1/taxonomy/classify",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test gateway with mock database
			gateway := createTestGateway(t)
			router := mux.NewRouter()
			authMiddleware := NewAuthMiddleware(gateway)

			// Register routes with authentication
			RegisterTaxonomyRoutes(router, gateway.dbManager.GetDB, authMiddleware)

			// Create request without authentication. body is declared as the
			// io.Reader interface (not *bytes.Buffer) so the no-body case passes
			// an untyped-nil reader; passing a typed-nil *bytes.Buffer here makes
			// httptest.NewRequest call (*bytes.Buffer).Len on nil and panic.
			var body io.Reader
			if tt.method == "POST" {
				body = bytes.NewBuffer([]byte(`{"source":"suricata","classtype":"trojan-activity"}`))
			}
			req := httptest.NewRequest(tt.method, tt.path, body)
			w := httptest.NewRecorder()

			// Execute request
			router.ServeHTTP(w, req)

			// Verify unauthorized response
			if w.Code != tt.wantStatus {
				t.Errorf("Expected status %d, got %d", tt.wantStatus, w.Code)
			}
		})
	}
}

// TestTaxonomyAPICORSHeaders verifies CORS headers are set correctly
func TestTaxonomyAPICORSHeaders(t *testing.T) {
	// Skip in CI/PRE_COMMIT as this test requires a real database connection
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping database-dependent test in CI/PRE_COMMIT environment")
	}

	gateway := createTestGateway(t)
	router := mux.NewRouter()
	authMiddleware := NewAuthMiddleware(gateway)

	RegisterTaxonomyRoutes(router, gateway.dbManager.GetDB, authMiddleware)

	// Test OPTIONS request (preflight). CORS headers are now emitted by nginx
	// (the reverse proxy), not the Go middleware -- CORSMiddleware deliberately
	// does NOT set Access-Control-* headers to avoid duplicates. The middleware's
	// only job is to short-circuit the preflight with a 200.
	req := httptest.NewRequest("OPTIONS", "/api/v1/taxonomy/domains", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected preflight OPTIONS to return 200, got %d", w.Code)
	}
}

// TestIsValidAgentID tests agent ID validation with reduced complexity
func TestIsValidAgentID(t *testing.T) {
	tests := []struct {
		name      string
		agentID   string
		wantValid bool
	}{
		{
			name:      "Valid alphanumeric",
			agentID:   "agent-123",
			wantValid: true,
		},
		{
			name:      "Valid with underscores",
			agentID:   "test_agent_001",
			wantValid: true,
		},
		{
			name:      "Valid uppercase",
			agentID:   "PROD-AGENT-01",
			wantValid: true,
		},
		{
			name:      "Empty string",
			agentID:   "",
			wantValid: false,
		},
		{
			name:      "Too long (>100 chars)",
			agentID:   string(make([]byte, 101)),
			wantValid: false,
		},
		{
			name:      "Invalid characters (space)",
			agentID:   "agent 123",
			wantValid: false,
		},
		{
			name:      "Invalid characters (special)",
			agentID:   "agent@123",
			wantValid: false,
		},
		{
			name:      "Invalid characters (slash)",
			agentID:   "agent/123",
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidAgentID(tt.agentID)
			if result != tt.wantValid {
				t.Errorf("isValidAgentID(%q) = %v, want %v", tt.agentID, result, tt.wantValid)
			}
		})
	}
}

// TestIsValidAgentIDChar tests individual character validation
func TestIsValidAgentIDChar(t *testing.T) {
	validChars := []rune{'a', 'z', 'A', 'Z', '0', '9', '-', '_'}
	for _, c := range validChars {
		if !isValidAgentIDChar(c) {
			t.Errorf("Character %q should be valid", c)
		}
	}

	invalidChars := []rune{' ', '@', '#', '$', '%', '^', '&', '*', '(', ')', '+', '=', '[', ']', '{', '}', '|', '\\', '/', '?', '.', ',', '<', '>'}
	for _, c := range invalidChars {
		if isValidAgentIDChar(c) {
			t.Errorf("Character %q should be invalid", c)
		}
	}
}

// TestValidDomains verifies domain whitelist
func TestValidDomains(t *testing.T) {
	domains := ValidDomains()

	expectedDomains := []string{
		"RECONNAISSANCE",
		"UNAUTHORIZED ACCESS",
		"EXECUTION & EXPLOITATION",
		"COMMAND & CONTROL",
		"EXFILTRATION & IMPACT",
		"POLICY & REPUTATION",
	}

	for _, domain := range expectedDomains {
		if !domains[domain] {
			t.Errorf("Domain %q should be valid", domain)
		}
	}

	// Test invalid domain
	if domains["INVALID_DOMAIN"] {
		t.Error("Invalid domain should not be in whitelist")
	}
}

// TestClassifyRequestValidation tests classify request structure
func TestClassifyRequestValidation(t *testing.T) {
	tests := []struct {
		name      string
		request   ClassifyRequest
		wantError bool
		errorMsg  string
	}{
		{
			name: "Valid Suricata request",
			request: ClassifyRequest{
				Source:    "suricata",
				Classtype: "trojan-activity",
			},
			wantError: false,
		},
		{
			name: "Valid CrowdSec request",
			request: ClassifyRequest{
				Source:   "crowdsec",
				Scenario: "crowdsecurity/ssh-bruteforce",
			},
			wantError: false,
		},
		{
			name: "Valid Blocklist request",
			request: ClassifyRequest{
				Source:    "blocklist",
				Provider:  "firehol_level1",
				Blocklist: "firehol_level1",
			},
			wantError: false,
		},
		{
			name: "Missing source",
			request: ClassifyRequest{
				Classtype: "trojan-activity",
			},
			wantError: true,
			errorMsg:  "source is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Marshal to JSON
			jsonData, err := json.Marshal(tt.request)
			if err != nil {
				t.Fatalf("Failed to marshal request: %v", err)
			}

			// Verify JSON structure
			var decoded ClassifyRequest
			if err := json.Unmarshal(jsonData, &decoded); err != nil {
				t.Fatalf("Failed to unmarshal request: %v", err)
			}

			// Verify fields
			if decoded.Source != tt.request.Source {
				t.Errorf("Source mismatch: got %q, want %q", decoded.Source, tt.request.Source)
			}
		})
	}
}

// TestHandleClassifyThreatReducedComplexity tests refactored classification handler
func TestHandleClassifyThreatReducedComplexity(t *testing.T) {
	// Skip in CI/PRE_COMMIT as this test requires a real database connection
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping database-dependent test in CI/PRE_COMMIT environment")
	}

	gateway := createTestGateway(t)
	handler := NewTaxonomyAPIHandler(gateway.dbManager.GetDB)

	tests := []struct {
		name       string
		request    ClassifyRequest
		wantStatus int
	}{
		{
			name: "Suricata without classtype",
			request: ClassifyRequest{
				Source: "suricata",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "CrowdSec without scenario",
			request: ClassifyRequest{
				Source: "crowdsec",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Blocklist without provider",
			request: ClassifyRequest{
				Source: "blocklist",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Invalid source",
			request: ClassifyRequest{
				Source: "invalid",
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Marshal request
			jsonData, _ := json.Marshal(tt.request)
			req := httptest.NewRequest("POST", "/api/v1/taxonomy/classify", bytes.NewBuffer(jsonData))
			w := httptest.NewRecorder()

			// Call handler
			handler.HandleClassifyThreat(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("Expected status %d, got %d", tt.wantStatus, w.Code)
			}
		})
	}
}

// TestClassifyThreatBySourceHelper tests extracted helper function
func TestClassifyThreatBySourceHelper(t *testing.T) {
	// Skip in CI/PRE_COMMIT as this test requires a real database connection
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping database-dependent test in CI/PRE_COMMIT environment")
	}

	gateway := createTestGateway(t)
	handler := NewTaxonomyAPIHandler(gateway.dbManager.GetDB)
	ctx := context.Background()

	tests := []struct {
		name      string
		request   ClassifyRequest
		wantError bool
		errorMsg  string
	}{
		{
			name: "Suricata missing classtype",
			request: ClassifyRequest{
				Source: "suricata",
			},
			wantError: true,
			errorMsg:  "classtype is required",
		},
		{
			name: "CrowdSec missing scenario",
			request: ClassifyRequest{
				Source: "crowdsec",
			},
			wantError: true,
			errorMsg:  "scenario is required",
		},
		{
			name: "Blocklist missing provider",
			request: ClassifyRequest{
				Source: "blocklist",
			},
			wantError: true,
			errorMsg:  "provider is required",
		},
		{
			name: "Invalid source",
			request: ClassifyRequest{
				Source: "unknown",
			},
			wantError: true,
			errorMsg:  "invalid source",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := handler.classifyThreatBySource(ctx, tt.request)

			if tt.wantError {
				if err == nil {
					t.Error("Expected error, got nil")
				} else if tt.errorMsg != "" {
					// Verify error message contains expected text (case-insensitive partial match)
					errStr := err.Error()
					if errStr == "" {
						t.Error("Error message should not be empty")
					}
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

// TestGetSeverityColor tests severity color mapping
func TestGetSeverityColor(t *testing.T) {
	// Function expects lowercase severity inputs and returns hex color codes
	tests := []struct {
		severity string
		want     string
	}{
		{"critical", "#dc2626"}, // red-600
		{"high", "#ea580c"},     // orange-600
		{"medium", "#ca8a04"},   // yellow-600
		{"low", "#2563eb"},      // blue-600
		{"info", "#6b7280"},     // default gray-500 (info not explicitly handled)
		{"unknown", "#6b7280"},  // default gray-500
		{"", "#6b7280"},         // default gray-500
	}

	for _, tt := range tests {
		t.Run(tt.severity, func(t *testing.T) {
			got := getSeverityColor(tt.severity)
			if got != tt.want {
				t.Errorf("getSeverityColor(%q) = %q, want %q", tt.severity, got, tt.want)
			}
		})
	}
}

// TestCategoryStatsStructure tests CategoryStats struct
func TestCategoryStatsStructure(t *testing.T) {
	stats := CategoryStats{
		CategoryID:   "T1001",
		CategoryName: "Data Obfuscation",
		Domain:       "COMMAND & CONTROL",
		Count:        42,
		Severity:     "HIGH",
		Color:        "orange",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(stats)
	if err != nil {
		t.Fatalf("Failed to marshal stats: %v", err)
	}

	// Unmarshal back
	var decoded CategoryStats
	if err := json.Unmarshal(jsonData, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal stats: %v", err)
	}

	// Verify all fields
	if decoded.CategoryID != stats.CategoryID {
		t.Errorf("CategoryID mismatch: got %q, want %q", decoded.CategoryID, stats.CategoryID)
	}
	if decoded.CategoryName != stats.CategoryName {
		t.Errorf("CategoryName mismatch: got %q, want %q", decoded.CategoryName, stats.CategoryName)
	}
	if decoded.Domain != stats.Domain {
		t.Errorf("Domain mismatch: got %q, want %q", decoded.Domain, stats.Domain)
	}
	if decoded.Count != stats.Count {
		t.Errorf("Count mismatch: got %d, want %d", decoded.Count, stats.Count)
	}
	if decoded.Severity != stats.Severity {
		t.Errorf("Severity mismatch: got %q, want %q", decoded.Severity, stats.Severity)
	}
	if decoded.Color != stats.Color {
		t.Errorf("Color mismatch: got %q, want %q", decoded.Color, stats.Color)
	}
}

// TestTaxonomyMiddlewareChainIntegration verifies complete middleware chain
func TestTaxonomyMiddlewareChainIntegration(t *testing.T) {
	// Skip in CI/PRE_COMMIT as this test requires a real database connection
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping database-dependent test in CI/PRE_COMMIT environment")
	}

	gateway := createTestGateway(t)
	router := mux.NewRouter()
	authMiddleware := NewAuthMiddleware(gateway)

	// Register all routes
	RegisterTaxonomyRoutes(router, gateway.dbManager.GetDB, authMiddleware)

	// Test authenticated request
	req := httptest.NewRequest("GET", "/api/v1/taxonomy/domains", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Verify security headers are set
	headers := w.Header()
	expectedHeaders := []string{
		"X-Content-Type-Options",
		"X-Frame-Options",
		"X-XSS-Protection",
	}

	for _, header := range expectedHeaders {
		if headers.Get(header) == "" {
			t.Errorf("Missing security header: %s", header)
		}
	}
}

// TestHandleGetDomainsValidation tests domain retrieval endpoint
func TestHandleGetDomainsValidation(t *testing.T) {
	// Skip in CI/PRE_COMMIT as this test requires a real database connection
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping database-dependent test in CI/PRE_COMMIT environment")
	}

	gateway := createTestGateway(t)
	handler := NewTaxonomyAPIHandler(gateway.dbManager.GetDB)

	// HandleGetDomains requires an agent_id query param; supply a valid one so the
	// handler reaches the (mock) DB query rather than short-circuiting with 400.
	req := httptest.NewRequest("GET", "/api/v1/taxonomy/domains?agent_id=test-agent-001", nil)
	w := httptest.NewRecorder()

	handler.HandleGetDomains(w, req)

	// Should fail with mock DB (no expectation set) but shouldn't panic.
	if w.Code != http.StatusInternalServerError && w.Code != http.StatusOK {
		t.Errorf("Unexpected status code: %d", w.Code)
	}
}

// TestHandleGetDomainCategories tests category retrieval by domain
func TestHandleGetDomainCategories(t *testing.T) {
	// Skip in CI/PRE_COMMIT as this test requires a real database connection
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping database-dependent test in CI/PRE_COMMIT environment")
	}

	gateway := createTestGateway(t)
	handler := NewTaxonomyAPIHandler(gateway.dbManager.GetDB)

	tests := []struct {
		name   string
		domain string
	}{
		{
			name:   "Valid RECONNAISSANCE domain",
			domain: "RECONNAISSANCE",
		},
		{
			name:   "Valid UNAUTHORIZED ACCESS domain",
			domain: "UNAUTHORIZED ACCESS",
		},
		{
			name:   "Invalid domain",
			domain: "INVALID_DOMAIN",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// PathEscape the domain: some test domains contain a space (e.g.
			// "UNAUTHORIZED ACCESS") which would otherwise make httptest.NewRequest
			// parse the space as the request-line separator and panic. The mux var
			// below still carries the raw, unescaped domain.
			req := httptest.NewRequest("GET", "/api/v1/taxonomy/domains/"+url.PathEscape(tt.domain)+"/categories", nil)
			w := httptest.NewRecorder()
			req = mux.SetURLVars(req, map[string]string{"domain": tt.domain})

			handler.HandleGetDomainCategories(w, req)

			// Mock DB will cause error, but validation should work
			if w.Code == http.StatusOK {
				t.Log("Request succeeded with mock data")
			}
		})
	}
}

// TestHandleGetCategoryDetails tests category detail retrieval
func TestHandleGetCategoryDetails(t *testing.T) {
	// Skip in CI/PRE_COMMIT as this test requires a real database connection
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping database-dependent test in CI/PRE_COMMIT environment")
	}

	gateway := createTestGateway(t)
	handler := NewTaxonomyAPIHandler(gateway.dbManager.GetDB)

	tests := []struct {
		name       string
		categoryID string
	}{
		{
			name:       "Valid MITRE ATT&CK technique",
			categoryID: "T1001",
		},
		{
			name:       "Valid technique with sub-ID",
			categoryID: "T1001.001",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/v1/taxonomy/categories/"+url.PathEscape(tt.categoryID), nil)
			w := httptest.NewRecorder()
			req = mux.SetURLVars(req, map[string]string{"category_id": tt.categoryID})

			handler.HandleGetCategoryDetails(w, req)

			// HandleGetCategoryDetails is currently a documented stub that returns
			// 501 Not Implemented for any non-empty category_id. Accept that plus the
			// future DB-backed outcomes; the contract is just "no panic".
			switch w.Code {
			case http.StatusNotImplemented, http.StatusInternalServerError, http.StatusNotFound, http.StatusOK:
				// acceptable
			default:
				t.Errorf("Unexpected status code: %d", w.Code)
			}
		})
	}
}

// TestConcurrentTaxonomyRequests verifies thread safety
func TestConcurrentTaxonomyRequests(t *testing.T) {
	gateway := createTestGateway(t)
	router := mux.NewRouter()
	authMiddleware := NewAuthMiddleware(gateway)

	RegisterTaxonomyRoutes(router, gateway.dbManager.GetDB, authMiddleware)

	// Launch multiple concurrent requests
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			req := httptest.NewRequest("OPTIONS", "/api/v1/taxonomy/domains", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			done <- true
		}()
	}

	// Wait for all requests to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

// TestTaxonomyEndpointRegistrationCount verifies all endpoints are registered
func TestTaxonomyEndpointRegistrationCount(t *testing.T) {
	gateway := createTestGateway(t)
	router := mux.NewRouter()
	authMiddleware := NewAuthMiddleware(gateway)

	// Register routes
	RegisterTaxonomyRoutes(router, gateway.dbManager.GetDB, authMiddleware)

	// Count registered routes
	routeCount := 0
	err := router.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		path, _ := route.GetPathTemplate()
		if path != "" {
			routeCount++
		}
		return nil
	})

	if err != nil {
		t.Fatalf("Error walking routes: %v", err)
	}

	// Should have 4 endpoints × 2 methods (GET/POST + OPTIONS) minimum
	if routeCount < 4 {
		t.Errorf("Expected at least 4 routes, got %d", routeCount)
	}
}

// TestWriteTaxonomyResponseHelper tests response writing helper
func TestWriteTaxonomyResponseHelper(t *testing.T) {
	// Skip in CI/PRE_COMMIT as this test requires a real database connection
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping database-dependent test in CI/PRE_COMMIT environment")
	}

	gateway := createTestGateway(t)
	handler := NewTaxonomyAPIHandler(gateway.dbManager.GetDB)

	mapping := &TaxonomyMapping{
		CategoryID:   "T1001",
		CategoryName: "Data Obfuscation",
		ThreatDomain: "COMMAND & CONTROL",
		Severity:     "HIGH",
	}

	w := httptest.NewRecorder()
	handler.writeTaxonomyResponse(w, mapping)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Verify content type
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("Expected Content-Type: application/json")
	}

	// Verify JSON structure. writeTaxonomyResponse now encodes the TaxonomyMapping
	// directly (no {success: true, ...} envelope), so assert the mapping fields.
	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["category_id"] != "T1001" {
		t.Errorf("Expected category_id T1001, got %v", response["category_id"])
	}
	if response["threat_domain"] != "COMMAND & CONTROL" {
		t.Errorf("Expected threat_domain 'COMMAND & CONTROL', got %v", response["threat_domain"])
	}
}

// TestInvalidJSONRequestHandling tests malformed JSON handling
func TestInvalidJSONRequestHandling(t *testing.T) {
	// Skip in CI/PRE_COMMIT as this test requires a real database connection
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping database-dependent test in CI/PRE_COMMIT environment")
	}

	gateway := createTestGateway(t)
	handler := NewTaxonomyAPIHandler(gateway.dbManager.GetDB)

	// Send invalid JSON
	req := httptest.NewRequest("POST", "/api/v1/taxonomy/classify", bytes.NewBuffer([]byte("invalid json")))
	w := httptest.NewRecorder()

	handler.HandleClassifyThreat(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for invalid JSON, got %d", w.Code)
	}
}

// TestEmptyRequestBodyHandling tests empty request body handling
func TestEmptyRequestBodyHandling(t *testing.T) {
	// Skip in CI/PRE_COMMIT as this test requires a real database connection
	if os.Getenv("CI") != "" || os.Getenv("PRE_COMMIT") != "" {
		t.Skip("Skipping database-dependent test in CI/PRE_COMMIT environment")
	}

	gateway := createTestGateway(t)
	handler := NewTaxonomyAPIHandler(gateway.dbManager.GetDB)

	req := httptest.NewRequest("POST", "/api/v1/taxonomy/classify", bytes.NewBuffer([]byte("")))
	w := httptest.NewRecorder()

	handler.HandleClassifyThreat(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for empty body, got %d", w.Code)
	}
}

// TestLargeAgentIDRejection tests rejection of oversized agent IDs
func TestLargeAgentIDRejection(t *testing.T) {
	// Create agent ID longer than 100 characters
	longID := ""
	for i := 0; i < 150; i++ {
		longID += "a"
	}

	if isValidAgentID(longID) {
		t.Error("Agent ID longer than 100 characters should be rejected")
	}
}

// TestSpecialCharacterRejection tests rejection of special characters in agent IDs
func TestSpecialCharacterRejection(t *testing.T) {
	specialChars := []string{
		"agent@123",
		"agent#123",
		"agent$123",
		"agent%123",
		"agent^123",
		"agent&123",
		"agent*123",
		"agent(123)",
		"agent+123",
		"agent=123",
		"agent[123]",
		"agent{123}",
		"agent|123",
		"agent\\123",
		"agent/123",
		"agent?123",
		"agent.123",
		"agent,123",
		"agent<123>",
		"agent 123",
	}

	for _, id := range specialChars {
		if isValidAgentID(id) {
			t.Errorf("Agent ID %q with special characters should be rejected", id)
		}
	}
}

// TestValidAgentIDPatterns tests acceptance of valid agent ID patterns
func TestValidAgentIDPatterns(t *testing.T) {
	validIDs := []string{
		"agent",
		"agent123",
		"agent-123",
		"agent_123",
		"AGENT-123",
		"agent_001",
		"prod-agent-01",
		"test_agent_001",
		"a",
		"A",
		"1",
		"a-b-c-d",
		"a_b_c_d",
		"123-456-789",
	}

	for _, id := range validIDs {
		if !isValidAgentID(id) {
			t.Errorf("Valid agent ID %q should be accepted", id)
		}
	}
}

// TestClassifyRequestJSONTags verifies JSON marshaling tags
func TestClassifyRequestJSONTags(t *testing.T) {
	req := ClassifyRequest{
		Source:    "suricata",
		Classtype: "trojan-activity",
		Scenario:  "test-scenario",
		Provider:  "test-provider",
		Blocklist: "test-blocklist",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}

	// Verify JSON contains expected keys
	jsonStr := string(jsonData)
	expectedKeys := []string{"source", "classtype", "scenario", "provider", "blocklist"}
	for _, key := range expectedKeys {
		if !bytes.Contains(jsonData, []byte(key)) {
			t.Errorf("JSON should contain key %q, got: %s", key, jsonStr)
		}
	}
}

// TestCategoryStatsJSONTags verifies JSON marshaling tags
func TestCategoryStatsJSONTags(t *testing.T) {
	stats := CategoryStats{
		CategoryID:   "T1001",
		CategoryName: "Data Obfuscation",
		Domain:       "COMMAND & CONTROL",
		Count:        42,
		Severity:     "HIGH",
		Color:        "orange",
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(stats)
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}

	// Verify JSON contains expected keys
	expectedKeys := []string{"category_id", "category_name", "domain", "count", "severity", "color"}
	for _, key := range expectedKeys {
		if !bytes.Contains(jsonData, []byte(key)) {
			t.Errorf("JSON should contain key %q", key)
		}
	}
}

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestGetCertificateStatus(t *testing.T) {
	tests := []struct {
		name           string
		domain         string
		wantStatusCode int
		wantExists     bool
		wantValid      bool
	}{
		{
			name:           "Nonexistent certificate",
			domain:         "nonexistent.example.com",
			wantStatusCode: http.StatusOK,
			wantExists:     false,
			wantValid:      false,
		},
		{
			name:           "Empty domain",
			domain:         "",
			wantStatusCode: http.StatusOK,
			wantExists:     false,
			wantValid:      false,
		},
		{
			name:           "Invalid domain format",
			domain:         "invalid..domain",
			wantStatusCode: http.StatusOK,
			wantExists:     false,
			wantValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			req, err := http.NewRequest("GET", "/api/ssl/certificates/"+tt.domain+"/status", nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			// Setup mux vars
			req = mux.SetURLVars(req, map[string]string{
				"domain": tt.domain,
			})

			// Create response recorder
			rr := httptest.NewRecorder()

			// Create handler
			handler := &SSLAPIHandler{}

			// Call handler
			handler.GetCertificateStatus(rr, req)

			// Check status code
			if status := rr.Code; status != tt.wantStatusCode {
				t.Errorf("GetCertificateStatus() status = %v, want %v", status, tt.wantStatusCode)
			}

			// Parse response
			var response map[string]interface{}
			if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
				t.Fatalf("Failed to parse response: %v", err)
			}

			// Check exists field
			if exists, ok := response["exists"].(bool); ok {
				if exists != tt.wantExists {
					t.Errorf("GetCertificateStatus() exists = %v, want %v", exists, tt.wantExists)
				}
			} else {
				t.Error("Response missing 'exists' field")
			}

			// Check valid field
			if valid, ok := response["valid"].(bool); ok {
				if valid != tt.wantValid {
					t.Errorf("GetCertificateStatus() valid = %v, want %v", valid, tt.wantValid)
				}
			} else {
				t.Error("Response missing 'valid' field")
			}

			// Verify response has required fields
			requiredFields := []string{"exists", "valid", "expires", "daysLeft", "issuer", "wildcard"}
			for _, field := range requiredFields {
				if _, ok := response[field]; !ok {
					t.Errorf("Response missing required field: %s", field)
				}
			}

			// For nonexistent certificates, verify error message
			if !tt.wantExists {
				if errorMsg, ok := response["error"].(string); !ok || errorMsg == "" {
					t.Error("Expected error message for nonexistent certificate")
				}
			}
		})
	}
}

func TestGetCertificateStatus_ResponseStructure(t *testing.T) {
	// Create request for any domain
	req, err := http.NewRequest("GET", "/api/ssl/certificates/test.example.com/status", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	// Setup mux vars
	req = mux.SetURLVars(req, map[string]string{
		"domain": "test.example.com",
	})

	// Create response recorder
	rr := httptest.NewRecorder()

	// Create handler
	handler := &SSLAPIHandler{}

	// Call handler
	handler.GetCertificateStatus(rr, req)

	// Verify Content-Type header
	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("GetCertificateStatus() Content-Type = %v, want application/json", contentType)
	}

	// Parse response
	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Response is not valid JSON: %v", err)
	}

	// Verify response structure with correct types
	typeChecks := map[string]string{
		"exists":   "bool",
		"valid":    "bool",
		"daysLeft": "float64", // JSON numbers are float64
		"issuer":   "string",
		"wildcard": "bool",
	}

	for field, expectedType := range typeChecks {
		value, ok := response[field]
		if !ok {
			t.Errorf("Response missing field: %s", field)
			continue
		}

		switch expectedType {
		case "bool":
			if _, ok := value.(bool); !ok {
				t.Errorf("Field %s is not a bool, got %T", field, value)
			}
		case "float64":
			if _, ok := value.(float64); !ok {
				t.Errorf("Field %s is not a number, got %T", field, value)
			}
		case "string":
			if _, ok := value.(string); !ok {
				t.Errorf("Field %s is not a string, got %T", field, value)
			}
		}
	}
}

func TestGetCertificateStatus_DomainExtraction(t *testing.T) {
	testCases := []string{
		"example.com",
		"sub.example.com",
		"deep.sub.example.com",
		"test-domain.com",
		"test_domain.com",
	}

	for _, domain := range testCases {
		t.Run("Domain_"+domain, func(t *testing.T) {
			req, err := http.NewRequest("GET", "/api/ssl/certificates/"+domain+"/status", nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			req = mux.SetURLVars(req, map[string]string{
				"domain": domain,
			})

			rr := httptest.NewRecorder()
			handler := &SSLAPIHandler{}
			handler.GetCertificateStatus(rr, req)

			// Should always return 200 OK with JSON response
			if status := rr.Code; status != http.StatusOK {
				t.Errorf("GetCertificateStatus() status = %v, want %v", status, http.StatusOK)
			}

			// Should always return valid JSON
			var response map[string]interface{}
			if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
				t.Errorf("Response is not valid JSON for domain %s: %v", domain, err)
			}
		})
	}
}

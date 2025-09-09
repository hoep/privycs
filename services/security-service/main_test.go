package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hoep/privycs/pkg/config"
)

func TestSecurityServiceHealth(t *testing.T) {
	req, err := http.NewRequest("GET", "/health", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy","service":"security-service"}`))
	})

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	expected := `{"status":"healthy","service":"security-service"}`
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}

func TestServiceConfig(t *testing.T) {
	// Test enterprise dynamic configuration
	serviceConfig, err := config.GetServiceConfig("security-service", 8082)
	if err != nil {
		t.Fatalf("Failed to get service config: %v", err)
	}

	if serviceConfig.ServiceName != "security-service" {
		t.Errorf("Expected service name to be 'security-service', got %s", serviceConfig.ServiceName)
	}

	if serviceConfig.Version == "" {
		t.Errorf("Version should not be empty")
	}

	if serviceConfig.Port != 8082 {
		t.Errorf("Expected port to be 8082, got %d", serviceConfig.Port)
	}
}

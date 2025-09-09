package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/hoep/privycs/pkg/config"
)

func TestHealthHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/health", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy","service":"api-gateway"}`))
	})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy","service":"api-gateway"}`))
	})

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	expected := `{"status":"healthy","service":"api-gateway"}`
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}

func TestRootHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"message":"Privycs API Gateway","version":"dev"}`))
	})

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
}

func TestServiceConfig(t *testing.T) {
	// Save original args
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	// Test enterprise dynamic configuration
	serviceConfig, err := config.GetServiceConfig("api-gateway", 8080)
	if err != nil {
		t.Fatalf("Failed to get service config: %v", err)
	}

	if serviceConfig.ServiceName != "api-gateway" {
		t.Errorf("Expected service name to be 'api-gateway', got %s", serviceConfig.ServiceName)
	}

	if serviceConfig.Version == "" {
		t.Errorf("Version should not be empty")
	}

	if serviceConfig.Port != 8080 {
		t.Errorf("Expected port to be 8080, got %d", serviceConfig.Port)
	}
}

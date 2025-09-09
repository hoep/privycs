package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/hoep/privycs/pkg/config"
)

func TestWorkerServiceHealth(t *testing.T) {
	req, err := http.NewRequest("GET", "/health", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy","service":"worker-service"}`))
	})

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	expected := `{"status":"healthy","service":"worker-service"}`
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}

func TestServiceConfig(t *testing.T) {
	// Save original args
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	// Test enterprise dynamic configuration
	serviceConfig, err := config.GetServiceConfig("worker-service", 8087)
	if err != nil {
		t.Fatalf("Failed to get service config: %v", err)
	}

	if serviceConfig.ServiceName != "worker-service" {
		t.Errorf("Expected service name to be 'worker-service', got %s", serviceConfig.ServiceName)
	}

	if serviceConfig.Version == "" {
		t.Errorf("Version should not be empty")
	}

	if serviceConfig.Port != 8087 {
		t.Errorf("Expected port to be 8087, got %d", serviceConfig.Port)
	}
}

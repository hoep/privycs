package main

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	// Create temporary config file
	configData := `{
		"server": {"host": "localhost", "port": "8082"},
		"providers": {"test": "example.com"},
		"monitoring": {"interval_seconds": 30, "ping_count": 2, "ping_timeout_ms": 1000},
		"frontend_origins": ["http://localhost:3000"]
	}`

	tmpFile, err := os.CreateTemp("", "test-config-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(configData)); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	// Set environment variable
	os.Setenv("LATENCY_CONFIG_PATH", tmpFile.Name())
	defer os.Unsetenv("LATENCY_CONFIG_PATH")

	config, err := loadConfig()
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}

	if config.Server.Host != "localhost" {
		t.Errorf("Expected host localhost, got %s", config.Server.Host)
	}
	if config.Server.Port != "8082" {
		t.Errorf("Expected port 8082, got %s", config.Server.Port)
	}
	if config.Monitoring.IntervalSeconds != 30 {
		t.Errorf("Expected interval 30, got %d", config.Monitoring.IntervalSeconds)
	}
}

func TestNewLatencyMonitor(t *testing.T) {
	config := &Config{
		Providers: map[string]string{"test": "example.com"},
	}

	monitor := NewLatencyMonitor(config)
	if monitor.config != config {
		t.Error("Config not set correctly")
	}
	if monitor.data == nil {
		t.Error("Data map not initialized")
	}
}

func TestLatencyData(t *testing.T) {
	data := &LatencyData{
		Provider:   "test",
		Host:       "example.com",
		Latency:    10.5,
		Status:     "ok",
		LastUpdate: time.Now(),
	}

	// Test JSON serialization
	jsonData, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("JSON marshal failed: %v", err)
	}

	var unmarshaled LatencyData
	if err := json.Unmarshal(jsonData, &unmarshaled); err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}

	if unmarshaled.Provider != data.Provider {
		t.Errorf("Expected provider %s, got %s", data.Provider, unmarshaled.Provider)
	}
}

func TestGetLatencyData(t *testing.T) {
	config := &Config{
		Providers: map[string]string{"test": "example.com"},
	}

	monitor := NewLatencyMonitor(config)

	// Add test data
	testData := &LatencyData{
		Provider: "test",
		Host:     "example.com",
		Latency:  15.0,
		Status:   "ok",
	}

	monitor.mutex.Lock()
	monitor.data["test"] = testData
	monitor.mutex.Unlock()

	result := monitor.getLatencyData()

	if len(result) != 1 {
		t.Errorf("Expected 1 result, got %d", len(result))
	}

	if result["test"].Latency != 15.0 {
		t.Errorf("Expected latency 15.0, got %f", result["test"].Latency)
	}
}

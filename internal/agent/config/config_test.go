package config

import (
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg == nil {
		t.Fatal("DefaultConfig returned nil")
	}

	if cfg.Agent.Environment != "production" {
		t.Errorf("Expected production environment, got %s", cfg.Agent.Environment)
	}

	if cfg.Agent.MaxMemoryMB != 50 {
		t.Errorf("Expected MaxMemoryMB 50, got %d", cfg.Agent.MaxMemoryMB)
	}
}

func TestLoad(t *testing.T) {
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load with empty path failed: %v", err)
	}
	if cfg == nil {
		t.Fatal("Load returned nil config")
	}
}

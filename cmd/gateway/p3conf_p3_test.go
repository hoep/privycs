package main

// Coverage for cmd/gateway/config.go.
//
// PURE: LoadConfig, applySecretOverrides, loadConfigFromFile
//
// Uses t.Setenv (auto-restores + serializes with other env-mutating tests;
// none of these call t.Parallel()) to control PRIVYCS_CONFIG /
// PRIVYCS_CONFIG_PATH resolution and the secret-override env vars, and
// t.TempDir for scratch config files. No network, no real DB.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ===========================================================================
// loadConfigFromFile
// ===========================================================================

func TestP3ConfLoadConfigFromFile_MissingFileReturnsError(t *testing.T) {
	t.Setenv("PRIVYCS_CONFIG", filepath.Join(t.TempDir(), "does-not-exist.json"))
	t.Setenv("PRIVYCS_CONFIG_PATH", "")

	cfg, err := loadConfigFromFile()

	if err == nil {
		t.Fatal("expected an error for a missing config file, got nil")
	}
	if cfg != nil {
		t.Errorf("expected nil config on error, got %+v", cfg)
	}
}

func TestP3ConfLoadConfigFromFile_MissingGatewaySectionReturnsError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "privycs.json")
	if err := os.WriteFile(path, []byte(`{"environment":"development"}`), 0o600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG", path)
	t.Setenv("PRIVYCS_CONFIG_PATH", "")

	cfg, err := loadConfigFromFile()

	if err == nil {
		t.Fatal("expected an error when 'gateway' section is missing, got nil")
	}
	if cfg != nil {
		t.Errorf("expected nil config on error, got %+v", cfg)
	}
	if !strings.Contains(err.Error(), "gateway section not found") {
		t.Errorf("error = %q, want to mention missing gateway section", err.Error())
	}
}

func TestP3ConfLoadConfigFromFile_InvalidJSONReturnsError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "privycs.json")
	if err := os.WriteFile(path, []byte(`{not-json`), 0o600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG", path)
	t.Setenv("PRIVYCS_CONFIG_PATH", "")

	if _, err := loadConfigFromFile(); err == nil {
		t.Fatal("expected an error for malformed JSON, got nil")
	}
}

func TestP3ConfLoadConfigFromFile_ParsesGatewayDatabaseAndSecuritySections(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "privycs.json")
	content := `{
		"gateway": {
			"host": "0.0.0.0",
			"port": 9091,
			"tls_enabled": true,
			"cert_file": "/tmp/cert.pem",
			"key_file": "/tmp/key.pem"
		},
		"database": {
			"host": "db.internal",
			"port": 5432,
			"name": "privycs",
			"username": "privycsuser",
			"password": "p@ss/word",
			"ssl_mode": "disable"
		},
		"logging": {
			"level": "debug",
			"enable_debug": true
		},
		"security": {
			"jwt_secret": "file-jwt-secret"
		}
	}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG", path)
	t.Setenv("PRIVYCS_CONFIG_PATH", "")

	cfg, err := loadConfigFromFile()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected non-nil config")
	}
	if cfg.Host != "0.0.0.0" {
		t.Errorf("Host = %q, want 0.0.0.0", cfg.Host)
	}
	if cfg.Port != 9091 {
		t.Errorf("Port = %d, want 9091", cfg.Port)
	}
	if !cfg.TLSEnabled {
		t.Error("TLSEnabled = false, want true")
	}
	if !strings.Contains(cfg.DatabaseURL, "db.internal:5432/privycs") {
		t.Errorf("DatabaseURL = %q, want to contain db.internal:5432/privycs", cfg.DatabaseURL)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want debug", cfg.LogLevel)
	}
	if !cfg.EnableDebug {
		t.Error("EnableDebug = false, want true")
	}
	if cfg.JWTSecret != "file-jwt-secret" {
		t.Errorf("JWTSecret = %q, want file-jwt-secret", cfg.JWTSecret)
	}
}

// ===========================================================================
// applySecretOverrides
// ===========================================================================

func TestP3ConfApplySecretOverrides_JWTAndMasterKeyFromEnv(t *testing.T) {
	t.Setenv("PRIVYCS_JWT_SECRET", "env-jwt-secret")
	t.Setenv("PRIVYCS_MASTER_KEY", "env-master-key")
	t.Setenv("PRIVYCS_DB_PASSWORD", "")

	cfg := &GatewayConfig{JWTSecret: "old", AgentEncryptionMasterKey: "old-key"}
	applySecretOverrides(cfg)

	if cfg.JWTSecret != "env-jwt-secret" {
		t.Errorf("JWTSecret = %q, want env-jwt-secret", cfg.JWTSecret)
	}
	if cfg.AgentEncryptionMasterKey != "env-master-key" {
		t.Errorf("AgentEncryptionMasterKey = %q, want env-master-key", cfg.AgentEncryptionMasterKey)
	}
}

func TestP3ConfApplySecretOverrides_DBPasswordReplacesURLPassword(t *testing.T) {
	t.Setenv("PRIVYCS_DB_PASSWORD", "newpass123")
	t.Setenv("PRIVYCS_JWT_SECRET", "")
	t.Setenv("PRIVYCS_MASTER_KEY", "")

	cfg := &GatewayConfig{DatabaseURL: "postgres://privycsuser:oldpass@localhost:5432/privycs?sslmode=disable"}
	applySecretOverrides(cfg)

	if strings.Contains(cfg.DatabaseURL, "oldpass") {
		t.Errorf("DatabaseURL still contains old password: %q", cfg.DatabaseURL)
	}
	if !strings.Contains(cfg.DatabaseURL, "newpass123") {
		t.Errorf("DatabaseURL = %q, want to contain newpass123", cfg.DatabaseURL)
	}
}

func TestP3ConfApplySecretOverrides_NoEnvLeavesConfigUnchanged(t *testing.T) {
	t.Setenv("PRIVYCS_DB_PASSWORD", "")
	t.Setenv("PRIVYCS_JWT_SECRET", "")
	t.Setenv("PRIVYCS_MASTER_KEY", "")

	cfg := &GatewayConfig{
		JWTSecret:                "unchanged-jwt",
		AgentEncryptionMasterKey: "unchanged-key",
		DatabaseURL:              "postgres://user:pass@localhost:5432/db?sslmode=disable",
	}
	applySecretOverrides(cfg)

	if cfg.JWTSecret != "unchanged-jwt" {
		t.Errorf("JWTSecret was modified: %q", cfg.JWTSecret)
	}
	if cfg.AgentEncryptionMasterKey != "unchanged-key" {
		t.Errorf("AgentEncryptionMasterKey was modified: %q", cfg.AgentEncryptionMasterKey)
	}
	if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/db?sslmode=disable" {
		t.Errorf("DatabaseURL was modified: %q", cfg.DatabaseURL)
	}
}

// ===========================================================================
// LoadConfig
// ===========================================================================

func TestP3ConfLoadConfig_FallsBackAndAppliesSecretOverride(t *testing.T) {
	t.Setenv("PRIVYCS_CONFIG", filepath.Join(t.TempDir(), "does-not-exist.json"))
	t.Setenv("PRIVYCS_CONFIG_PATH", "")
	t.Setenv("PRIVYCS_JWT_SECRET", "loadconfig-override-secret")
	t.Setenv("PRIVYCS_MASTER_KEY", "")
	t.Setenv("PRIVYCS_DB_PASSWORD", "")

	cfg, err := LoadConfig()

	if err != nil {
		t.Fatalf("LoadConfig should never return an error, got: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected non-nil config")
	}
	if cfg.JWTSecret != "loadconfig-override-secret" {
		t.Errorf("JWTSecret = %q, want loadconfig-override-secret (env override)", cfg.JWTSecret)
	}
}

func TestP3ConfLoadConfig_LoadsFromFileWhenPresent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "privycs.json")
	content := `{"gateway": {"host": "127.0.0.1", "port": 8123}}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG", path)
	t.Setenv("PRIVYCS_CONFIG_PATH", "")
	t.Setenv("PRIVYCS_JWT_SECRET", "")
	t.Setenv("PRIVYCS_MASTER_KEY", "")
	t.Setenv("PRIVYCS_DB_PASSWORD", "")

	cfg, err := LoadConfig()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Host != "127.0.0.1" {
		t.Errorf("Host = %q, want 127.0.0.1", cfg.Host)
	}
	if cfg.Port != 8123 {
		t.Errorf("Port = %d, want 8123", cfg.Port)
	}
}

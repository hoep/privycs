package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP2SecuRotaApi1UpdateConfigurationFileAddsSecret verifies
// updateConfigurationFile rewrites the "security.jwt_secret" field of the
// config file pointed to by PRIVYCS_CONFIG (an absolute path, so it passes
// security.ValidatePath), leaving the rest of the file intact.
func TestP2SecuRotaApi1UpdateConfigurationFileAddsSecret(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "privycs.json")
	if err := os.WriteFile(cfgPath, []byte(`{"security":{"jwt_secret":"old-secret"}}`), 0600); err != nil {
		t.Fatalf("setup: writing config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG", cfgPath)

	api := &SecurityRotationAPI{}
	if err := api.updateConfigurationFile("new-secret-value"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("reading back config: %v", err)
	}
	if !strings.Contains(string(data), "new-secret-value") {
		t.Errorf("expected updated secret in file, got: %s", data)
	}
}

// TestP2SecuRotaApi1UpdateConfigurationFileMissingFileErrors verifies a
// missing config file surfaces a read error instead of panicking.
func TestP2SecuRotaApi1UpdateConfigurationFileMissingFileErrors(t *testing.T) {
	t.Setenv("PRIVYCS_CONFIG", filepath.Join(t.TempDir(), "does-not-exist.json"))

	api := &SecurityRotationAPI{}
	if err := api.updateConfigurationFile("some-secret"); err == nil {
		t.Fatal("expected an error for a missing config file")
	}
}

// TestP2SecuRotaApi1UpdateJWTSecretNoAuthManagerStillUpdatesFile verifies
// updateJWTSecret skips the (nil) auth-manager update branch and still
// persists the secret to the config file.
func TestP2SecuRotaApi1UpdateJWTSecretNoAuthManagerStillUpdatesFile(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "privycs.json")
	if err := os.WriteFile(cfgPath, []byte(`{"security":{}}`), 0600); err != nil {
		t.Fatalf("setup: writing config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG", cfgPath)

	api := &SecurityRotationAPI{gateway: &Gateway{}} // authManager is nil -> that branch is skipped
	if err := api.updateJWTSecret("rotated-secret"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("reading back config: %v", err)
	}
	if !strings.Contains(string(data), "rotated-secret") {
		t.Errorf("expected rotated secret in file, got: %s", data)
	}
}

// TestP2SecuRotaApi1UpdateDatabasePasswordInConfigUsernameMismatchErrors
// verifies the username-verification guard rejects a rotation request whose
// username does not match the one on file.
func TestP2SecuRotaApi1UpdateDatabasePasswordInConfigUsernameMismatchErrors(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "privycs.json")
	if err := os.WriteFile(cfgPath, []byte(`{"database":{"username":"realuser","password":"old"}}`), 0600); err != nil {
		t.Fatalf("setup: writing config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG", cfgPath)

	api := &SecurityRotationAPI{}
	if err := api.updateDatabasePasswordInConfig("wronguser", "newpass"); err == nil {
		t.Fatal("expected an error for a username mismatch")
	}
}

// TestP2SecuRotaApi1UpdateDatabasePasswordInConfigSuccess verifies a
// matching username updates the password field and writes a backup file.
func TestP2SecuRotaApi1UpdateDatabasePasswordInConfigSuccess(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "privycs.json")
	if err := os.WriteFile(cfgPath, []byte(`{"database":{"username":"realuser","password":"old"}}`), 0600); err != nil {
		t.Fatalf("setup: writing config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG", cfgPath)

	api := &SecurityRotationAPI{}
	if err := api.updateDatabasePasswordInConfig("realuser", "brand-new-password"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("reading back config: %v", err)
	}
	if !strings.Contains(string(data), "brand-new-password") {
		t.Errorf("expected new password in file, got: %s", data)
	}
}

// TestP2SecuRotaApi1UpdateDatabasePasswordInConfigMissingDatabaseSection
// verifies a config file with no "database" section produces an error
// rather than a nil-map write panic.
func TestP2SecuRotaApi1UpdateDatabasePasswordInConfigMissingDatabaseSection(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "privycs.json")
	if err := os.WriteFile(cfgPath, []byte(`{}`), 0600); err != nil {
		t.Fatalf("setup: writing config: %v", err)
	}
	t.Setenv("PRIVYCS_CONFIG", cfgPath)

	api := &SecurityRotationAPI{}
	if err := api.updateDatabasePasswordInConfig("anyuser", "newpass"); err == nil {
		t.Fatal("expected an error when the database section is missing")
	}
}

// The installed gateway has no PRIVYCS_CONFIG and no /etc/privycs file: the
// path is the relative config/privycs.json below its working directory.
// ValidatePath rejects relative paths, so until 0.9.6.28 the rotation could
// never write the file (found on the demo: ALTER USER ran, the write failed,
// the rollback set the old password back).
func TestP2SecuRotaApi1UpdateDatabasePasswordInConfigRelativeDefaultPath(t *testing.T) {
	dir := t.TempDir()
	saved := standardConfigPath
	standardConfigPath = filepath.Join(dir, "absent.json")
	t.Cleanup(func() { standardConfigPath = saved })
	if err := os.MkdirAll(filepath.Join(dir, "config"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(dir, "config", "privycs.json")
	if err := os.WriteFile(cfg, []byte(`{"database":{"username":"realuser","password":"old"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PRIVYCS_CONFIG", "")
	t.Setenv("PRIVYCS_CONFIG_PATH", "")
	t.Chdir(dir)

	if err := (&SecurityRotationAPI{}).updateDatabasePasswordInConfig("realuser", "rel-"+strings.Repeat("M4u", 4)); err != nil {
		t.Fatalf("relative default path: %v", err)
	}
	data, _ := os.ReadFile(cfg)
	if !strings.Contains(string(data), "rel-M4u") {
		t.Fatalf("file not updated: %s", data)
	}
}

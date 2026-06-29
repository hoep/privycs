package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestPrivycsBasePath verifies the install-root resolver: env override wins, and
// without it the root is derived from the executable (two dirs up from the
// binary) — never a compiled-in dev path.
func TestPrivycsBasePath(t *testing.T) {
	t.Setenv("PRIVYCS_BASE_PATH", "/custom/root")
	if got := privycsBasePath(); got != "/custom/root" {
		t.Fatalf("env override: got %q want /custom/root", got)
	}

	if err := os.Unsetenv("PRIVYCS_BASE_PATH"); err != nil {
		t.Fatalf("unsetenv: %v", err)
	}
	got := privycsBasePath()
	if got == "/home/privycs/projects/privycs" && os.Getenv("PRIVYCS_BASE_PATH") == "" {
		// only acceptable if that genuinely IS where the test binary lives
		exe, _ := os.Executable()
		if filepath.Dir(filepath.Dir(exe)) != "/home/privycs/projects/privycs" {
			t.Fatalf("derived a hardcoded dev path that is not the real base: %q", got)
		}
	}
	if got == "" {
		t.Fatal("privycsBasePath returned empty")
	}
}

// TestDetectEnvironmentEnvVar verifies env detection is deployment-agnostic:
// explicit config wins, then PRIVYCS_ENV — no dev-box hostname/brand-domain probe.
func TestDetectEnvironmentEnvVar(t *testing.T) {
	if got := detectEnvironment(map[string]interface{}{"environment": "staging"}); got != "staging" {
		t.Fatalf("config override: got %q want staging", got)
	}
	t.Setenv("PRIVYCS_ENV", "production")
	if got := detectEnvironment(map[string]interface{}{}); got != "production" {
		t.Fatalf("env override: got %q want production", got)
	}
	t.Setenv("PRIVYCS_ENV", "development")
	if got := detectEnvironment(map[string]interface{}{}); got != "development" {
		t.Fatalf("env override dev: got %q want development", got)
	}
}

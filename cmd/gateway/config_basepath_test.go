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

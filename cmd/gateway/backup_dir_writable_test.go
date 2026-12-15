package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// These tests swap package globals (gatewayBackupDir, backupDirSudo), so they
// do not run in parallel.

func withBackupDirGlobals(t *testing.T, dir string, sudo func(args ...string) error) {
	t.Helper()
	oldDir, oldSudo := gatewayBackupDir, backupDirSudo
	gatewayBackupDir, backupDirSudo = dir, sudo
	t.Cleanup(func() { gatewayBackupDir, backupDirSudo = oldDir, oldSudo })
}

func skipIfRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
}

func TestEnsureBackupDirWritable_WritableDirNeedsNoSudo(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "backups")
	called := false
	withBackupDirGlobals(t, dir, func(...string) error { called = true; return nil })
	if err := ensureBackupDirWritable(dir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called {
		t.Error("sudo must not run for a writable directory")
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		t.Fatalf("directory not created: %v", err)
	}
}

// The agent creates the default directory root-owned; the gateway takes it over.
func TestEnsureBackupDirWritable_RepairsDefaultDir(t *testing.T) {
	skipIfRoot(t)
	dir := filepath.Join(t.TempDir(), "backups")
	if err := os.Mkdir(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	var got []string
	withBackupDirGlobals(t, dir, func(args ...string) error {
		got = args
		return os.Chmod(dir, 0o750) // what install -d -o <uid> does for us
	})
	if err := ensureBackupDirWritable(dir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"install", "-d", "-m", "0750", "-o", strconv.Itoa(os.Getuid()), "-g", strconv.Itoa(os.Getgid()), dir}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("sudo args = %v, want %v", got, want)
	}
}

// A configured location such as a remote mount is never taken over.
func TestEnsureBackupDirWritable_LeavesOtherLocationsAlone(t *testing.T) {
	skipIfRoot(t)
	base := t.TempDir()
	other := filepath.Join(base, "mount")
	if err := os.Mkdir(other, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(other, 0o700) })
	called := false
	withBackupDirGlobals(t, filepath.Join(base, "default"), func(...string) error { called = true; return nil })
	err := ensureBackupDirWritable(other)
	if err == nil || !strings.Contains(err.Error(), "not writable") {
		t.Fatalf("want not-writable error, got %v", err)
	}
	if called {
		t.Error("sudo must not run for a configured location")
	}
}

func TestEnsureBackupDirWritable_ReportsFailedRepair(t *testing.T) {
	skipIfRoot(t)
	dir := filepath.Join(t.TempDir(), "backups")
	if err := os.Mkdir(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	withBackupDirGlobals(t, dir, func(...string) error { return os.ErrPermission })
	if err := ensureBackupDirWritable(dir); err == nil || !strings.Contains(err.Error(), "could not be repaired") {
		t.Fatalf("want repair error, got %v", err)
	}
}

func TestBackupDirSudo_RefusesInTests(t *testing.T) {
	if err := backupDirSudo("true"); err == nil {
		t.Fatal("backupDirSudo must refuse to run sudo under go test")
	}
}

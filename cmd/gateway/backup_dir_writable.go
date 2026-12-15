package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

// The database dump is written by the gateway process itself (pg_dump | gzip >
// file), unlike the config backups, which go through sudo tar. The default
// directory /var/backups/privycs sits in a root-owned parent, so the gateway
// user cannot create it, and when the agent on the same host creates it first
// (sudo mkdir) it is root-owned and the dump fails with "Permission denied".
// ensureBackupDirWritable creates the directory and, for the default local
// directory only, gives it to the gateway user. A user-configured location
// (for example a remote mount) is never changed: it only reports the error.

// backupDirSudo runs a privileged command; tests replace it.
var backupDirSudo = func(args ...string) error {
	if testing.Testing() {
		return fmt.Errorf("backupDirSudo: refusing to run sudo in tests")
	}
	// #nosec G204 -- fixed command (install) with a constant path and numeric ids
	out, err := exec.Command("sudo", append([]string{"-n"}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, out)
	}
	return nil
}

// backupDirIsWritable reports whether the gateway user can create a file in dir.
func backupDirIsWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".privycs-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func ensureBackupDirWritable(dir string) error {
	if err := os.MkdirAll(dir, 0750); err == nil && backupDirIsWritable(dir) {
		return nil
	}
	if filepath.Clean(dir) != filepath.Clean(gatewayBackupDir) {
		return fmt.Errorf("backup directory %s is not writable by the gateway user", dir)
	}
	uid, gid := strconv.Itoa(os.Getuid()), strconv.Itoa(os.Getgid())
	if err := backupDirSudo("install", "-d", "-m", "0750", "-o", uid, "-g", gid, dir); err != nil {
		return fmt.Errorf("backup directory %s is not writable and could not be repaired: %w", dir, err)
	}
	if !backupDirIsWritable(dir) {
		return fmt.Errorf("backup directory %s is still not writable by the gateway user", dir)
	}
	return nil
}

package openvpn

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests cover the manager-level lifecycle entry points (Start/Stop,
// monitorLoop and GetAllInstances) using a temp-dir manager. They never touch
// systemd/exec: Start only creates directories, scans config files and spawns
// monitorLoop, which is stopped immediately. newTempManager lives in
// manager_lifecycle_test.go in this package.

// TestStart_CreatesDirsLoadsInstancesAndRunsLoop verifies that Start() prepares
// the on-disk layout, ingests pre-existing .conf files, and starts a monitor
// goroutine that can be torn down cleanly via Stop().
func TestStart_CreatesDirsLoadsInstancesAndRunsLoop(t *testing.T) {
	m := newTempManager(t)
	// Make the monitor tick almost never so the loop just selects and waits;
	// we only care that the goroutine starts and exits on Stop.
	m.checkInterval = time.Hour

	serverDir := filepath.Join(m.configDir, "server")
	require.NoError(t, os.MkdirAll(serverDir, 0750))
	require.NoError(t, os.WriteFile(filepath.Join(serverDir, "vpn0.conf"), []byte("dev tun\n"), 0600))

	require.NoError(t, m.Start())

	// Directories were created by ensureDirectories.
	info, err := os.Stat(m.pkiDir)
	require.NoError(t, err)
	assert.True(t, info.IsDir())

	// The pre-existing config was loaded.
	assert.Len(t, m.GetAllInstances(), 1)

	// Stop closes stopChan; monitorLoop must return without blocking.
	m.Stop()

	// Give the goroutine a moment to observe the closed channel. Re-closing
	// would panic, so guard the assertion by reading the closed channel.
	select {
	case <-m.stopChan:
		// channel observed closed - loop has its exit signal
	case <-time.After(time.Second):
		t.Fatal("stopChan was not closed by Stop()")
	}
}

// TestStart_FailsWhenConfigDirIsAFile exercises the ensureDirectories error
// path: when the config dir path already exists as a regular file, MkdirAll
// fails and Start propagates the wrapped error.
func TestStart_FailsWhenConfigDirIsAFile(t *testing.T) {
	root := t.TempDir()
	filePath := filepath.Join(root, "not-a-dir")
	require.NoError(t, os.WriteFile(filePath, []byte("x"), 0600))

	m := NewOpenVPNManager("agent-err", filePath, filepath.Join(root, "pki"))
	err := m.Start()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to ensure directories")
}

// TestGetAllInstances_ReflectsMapContents confirms the accessor returns a
// snapshot slice of all managed instances regardless of insertion order.
func TestGetAllInstances_ReflectsMapContents(t *testing.T) {
	m := newTempManager(t)

	assert.Empty(t, m.GetAllInstances())

	m.instances["a"] = &Instance{Name: "a"}
	m.instances["b"] = &Instance{Name: "b"}

	got := m.GetAllInstances()
	assert.Len(t, got, 2)

	names := map[string]bool{}
	for _, inst := range got {
		names[inst.Name] = true
	}
	assert.True(t, names["a"])
	assert.True(t, names["b"])
}

// TestMonitorLoop_ExitsOnStop runs monitorLoop directly with a fast ticker and
// verifies that closing stopChan terminates it promptly.
func TestMonitorLoop_ExitsOnStop(t *testing.T) {
	m := newTempManager(t)
	m.checkInterval = 5 * time.Millisecond

	done := make(chan struct{})
	go func() {
		m.monitorLoop()
		close(done)
	}()

	// Let at least one tick fire so the ticker branch is exercised before exit.
	time.Sleep(15 * time.Millisecond)
	close(m.stopChan)

	select {
	case <-done:
		// loop returned as expected
	case <-time.After(time.Second):
		t.Fatal("monitorLoop did not exit after stopChan close")
	}
}

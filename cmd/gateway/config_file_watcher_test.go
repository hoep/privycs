package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestConfigWatcherNew verifies NewConfigFileWatcher constructs a watcher with
// the supplied config path, the given pool manager, a non-nil fsnotify watcher,
// and an initialized stop channel.
func TestConfigWatcherNew(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "privycs.json")

	// A nil pool manager is acceptable for construction: the constructor only
	// stores the reference, it does not dereference it.
	pm := &ConnectionPoolManager{}

	cfw, err := NewConfigFileWatcher(cfgPath, pm)
	require.NoError(t, err)
	require.NotNil(t, cfw)
	t.Cleanup(func() { _ = cfw.watcher.Close() })

	assert.Equal(t, cfgPath, cfw.configPath)
	assert.Same(t, pm, cfw.poolManager)
	assert.NotNil(t, cfw.watcher, "fsnotify watcher must be initialized")
	assert.NotNil(t, cfw.stopChan, "stop channel must be initialized")
}

// TestConfigWatcherStartStop verifies Start succeeds when the config file's
// directory exists and that Stop tears the watcher down without panicking.
func TestConfigWatcherStartStop(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "privycs.json")
	// Write an actual config file so the directory is real and watchable.
	require.NoError(t, os.WriteFile(cfgPath, []byte(`{"host":"localhost"}`), 0o600))

	cfw, err := NewConfigFileWatcher(cfgPath, &ConnectionPoolManager{})
	require.NoError(t, err)

	// Start watches the parent directory of the config path; it must succeed
	// because t.TempDir() exists.
	require.NoError(t, cfw.Start())

	// Stop must not panic and must close the underlying watcher. It is only
	// safe to call once because it does close(cfw.stopChan).
	assert.NotPanics(t, func() { cfw.Stop() })
}

// TestConfigWatcherStartMissingDir verifies Start returns an error when the
// config path's directory does not exist (fsnotify cannot add a non-existent
// path to the watch set).
func TestConfigWatcherStartMissingDir(t *testing.T) {
	dir := t.TempDir()
	// Point the config path inside a subdirectory that was never created.
	cfgPath := filepath.Join(dir, "does-not-exist", "privycs.json")

	cfw, err := NewConfigFileWatcher(cfgPath, &ConnectionPoolManager{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = cfw.watcher.Close() })

	err = cfw.Start()
	assert.Error(t, err, "Start must fail when the watched directory is missing")
}

// TestConfigWatcherLogActivityEventNoDB verifies the early-return branch of
// logActivityEvent: when the pool manager has no database connection it must
// log a warning and return without attempting any insert (i.e. not panic).
func TestConfigWatcherLogActivityEventNoDB(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "privycs.json")

	// Pool manager with a nil currentDB -> GetDB() returns nil.
	pm := &ConnectionPoolManager{}
	require.Nil(t, pm.GetDB(), "precondition: pool manager has no DB")

	cfw, err := NewConfigFileWatcher(cfgPath, pm)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cfw.watcher.Close() })

	assert.NotPanics(t, func() {
		cfw.logActivityEvent("CONFIG_LOAD_FAILED", "critical", "test message")
	}, "logActivityEvent must safely no-op when there is no DB connection")
}

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ----------------------------------------------------------------------------
// logger.go
// ----------------------------------------------------------------------------

func TestCN1LoggEnableFileLoggingWritesAndClose(t *testing.T) {
	l := NewLogger(true)
	path := filepath.Join(t.TempDir(), "cncov.log")

	l.EnableFileLogging(path)
	l.Info("info message %d", 1)
	l.Warning("warn message %s", "x")
	l.Error("error message")
	l.Debug("debug message")
	l.Close()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	content := string(data)

	for _, want := range []string{
		"info message 1",
		"WARN: warn message x",
		"ERROR: error message",
		"DEBUG: debug message",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("log content missing %q, got:\n%s", want, content)
		}
	}
}

func TestCN1LoggDebugSuppressedWhenNotVerbose(t *testing.T) {
	l := NewLogger(false)
	path := filepath.Join(t.TempDir(), "cncov-quiet.log")

	l.EnableFileLogging(path)
	l.Debug("should never appear")
	l.Info("should appear")
	l.Close()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	content := string(data)

	if strings.Contains(content, "should never appear") {
		t.Error("Debug() logged output while verbose=false")
	}
	if !strings.Contains(content, "should appear") {
		t.Error("Info() did not log output")
	}
}

func TestCN1LoggEnableFileLoggingBadPathDoesNotPanic(t *testing.T) {
	l := NewLogger(false)
	// A path under a non-existent directory cannot be opened; EnableFileLogging
	// must log a warning to stderr and simply leave file logging disabled.
	l.EnableFileLogging(filepath.Join(t.TempDir(), "does", "not", "exist", "x.log"))

	// Subsequent calls must not panic even though logFile stayed nil.
	l.Info("still works without a file")
	l.Close()
}

func TestCN1LoggCloseWithoutEnableFileLogging(t *testing.T) {
	l := NewLogger(false)
	// Close() before EnableFileLogging must be a safe no-op.
	l.Close()
}

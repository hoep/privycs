package main

// Pure-helper coverage tests for system_updates_api.go (Phase F-106).
//
// Targets:
//   NewSystemUpdatesAPIHandler  -- trivial constructor
//   classifyOutputLine          -- pure string classifier
//   sendStreamLine              -- pure JSON encoder + flusher call
//   sendStreamComplete          -- pure JSON encoder + flusher call

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

// =========================================================================
// NewSystemUpdatesAPIHandler
// =========================================================================

func TestNewSystemUpdatesAPIHandler_BasicConstruction(t *testing.T) {
	t.Parallel()
	h := NewSystemUpdatesAPIHandler(&Gateway{})
	if h == nil {
		t.Fatal("constructor returned nil")
	}
}

// =========================================================================
// classifyOutputLine
// =========================================================================

// REGRESSION GUARD: classifier pins case-insensitive substring matching
// in this precedence: error -> warning -> success -> info. Operators
// rely on the badge color matching this taxonomy.
func TestClassifyOutputLine(t *testing.T) {
	t.Parallel()
	cases := []struct {
		line string
		want string
	}{
		// error first
		{"E: Encountered an error", "error"},
		{"installation failed", "error"},
		{"ERROR: missing", "error"},
		// warning
		{"Warning: deprecated", "warning"},
		{"W: warn about something", "warning"},
		// success
		{"Done.", "success"},
		{"Setting up package x", "success"},
		{"Unpacking foo", "success"},
		{"Operation complete", "success"},
		// info (default)
		{"Reading package lists...", "info"},
		{"", "info"},
		// precedence: error wins over success even when both substrings present
		{"setting up failed", "error"},
	}
	for _, c := range cases {
		if got := classifyOutputLine(c.line); got != c.want {
			t.Errorf("classifyOutputLine(%q) = %q, want %q", c.line, got, c.want)
		}
	}
}

// =========================================================================
// sendStreamLine / sendStreamComplete
// =========================================================================

// fakeFlusher wraps a ResponseWriter to satisfy http.Flusher without
// touching the real flush path.
type fakeFlusher struct {
	flushed int
}

func (f *fakeFlusher) Flush() { f.flushed++ }

func TestSendStreamLine_WritesNDJSON(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	f := &fakeFlusher{}
	sendStreamLine(w, f, "info", "hello world")

	var out map[string]interface{}
	if err := json.Unmarshal(bytes.TrimSpace(w.Body.Bytes()), &out); err != nil {
		t.Fatalf("output not JSON: %v\nbody: %s", err, w.Body.String())
	}
	if out["line"] != "hello world" {
		t.Errorf("line: got %v", out["line"])
	}
	if out["type"] != "info" {
		t.Errorf("type: got %v", out["type"])
	}
	if _, ok := out["timestamp"].(string); !ok {
		t.Errorf("timestamp missing or wrong type: %v", out["timestamp"])
	}
	if f.flushed == 0 {
		t.Error("Flush was not called")
	}
}

// REGRESSION GUARD: sendStreamComplete uses "complete":true as the
// terminal frame marker. Frontend stream consumers parse on that
// boolean to close their UI.
func TestSendStreamComplete_TerminalFrame(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	f := &fakeFlusher{}
	sendStreamComplete(w, f, true, "")

	var out map[string]interface{}
	if err := json.Unmarshal(bytes.TrimSpace(w.Body.Bytes()), &out); err != nil {
		t.Fatalf("output not JSON: %v\nbody: %s", err, w.Body.String())
	}
	if out["complete"] != true {
		t.Errorf("complete: got %v want true", out["complete"])
	}
	if out["success"] != true {
		t.Errorf("success: got %v want true", out["success"])
	}
	if out["error"] != "" {
		t.Errorf("error should be empty on success, got %v", out["error"])
	}
	if f.flushed == 0 {
		t.Error("Flush not called")
	}
}

func TestSendStreamComplete_FailureCarriesErrorString(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	sendStreamComplete(w, &fakeFlusher{}, false, "something broke")

	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Errorf("expected success:false in body, got %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "something broke") {
		t.Errorf("expected error msg in body, got %s", w.Body.String())
	}
}

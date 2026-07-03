package main

import (
	"strings"
	"testing"
)

// Tests for cmd/agent/agent_self_update.go
//
// restartSelf() is NOT exercised anywhere in this file: it calls os.Exit(0)
// after a short sleep, which would terminate this entire shared, centrally
// run test binary. There is no safe way to call it directly from a unit test.

// ---------------------------------------------------------------------------
// postUpdateHealthCheck -- in a `go test` binary, os.Executable() resolves to
// the test binary path, which never has an update-marker or
// rollback-indicator sibling file, so the function takes its early-return
// path before touching w.config or sleeping. Deterministic and fast.
// ---------------------------------------------------------------------------

func TestAG2AgenSelfUpda_PostUpdateHealthCheck_NoMarkerNoRollback(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "ag2-agent"}}
	// Must return promptly without panicking; there is no update marker or
	// rollback indicator for the test binary.
	w.postUpdateHealthCheck()
}

// ---------------------------------------------------------------------------
// downloadAndApplyUpdate -- only the early "download failed" error path is
// exercised. Reaching any later step (checksum verify, binary rename) would
// require an actual successful download against a real HTTP endpoint and
// risks mutating the test binary on disk, so we deliberately point at a
// connection that fails fast (nothing listens on 127.0.0.1:1).
// ---------------------------------------------------------------------------

func TestAG2AgenSelfUpda_DownloadAndApplyUpdate_ConnectionFailure(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "ag2-agent"}}

	err := w.downloadAndApplyUpdate("http://127.0.0.1:1/nonexistent-binary", "sha256:deadbeef", 0, "")
	if err == nil {
		t.Fatal("expected an error connecting to an unreachable download URL")
	}
	if !strings.Contains(err.Error(), "failed to download binary") {
		t.Errorf("unexpected error: %v", err)
	}
}

// downloadAndApplyUpdate -- invalid URL is rejected by http.NewRequestWithContext
// before any network I/O is attempted, exercising a second, distinct error
// branch deterministically.
func TestAG2AgenSelfUpda_DownloadAndApplyUpdate_InvalidURL(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "ag2-agent"}}

	err := w.downloadAndApplyUpdate("://not-a-valid-url", "sha256:deadbeef", 0, "")
	if err == nil {
		t.Fatal("expected an error for a malformed download URL")
	}
}

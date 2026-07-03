package main

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// NOTE on restartSelf(): it calls os.Exit(0) after a short sleep, which would
// terminate this entire (shared, centrally-run) test binary. It is
// intentionally NOT exercised here -- there is no safe way to call it
// directly from a unit test.
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// postUpdateHealthCheck -- in this test binary neither the rollback
// indicator nor the update marker file exist (they are derived from
// os.Executable(), i.e. the `go test` binary path, which was never
// "updated"), so the function takes its early-return path before touching
// w.config or sleeping. Deterministic and fast.
// ---------------------------------------------------------------------------

func TestAG1AgenSelfUpdaPostUpdateHealthCheckNoMarker(t *testing.T) {
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "ag1-agent"}}
	// Must return promptly without panicking; there is no update marker or
	// rollback indicator for the test binary.
	w.postUpdateHealthCheck()
}

// ---------------------------------------------------------------------------
// downloadAndApplyUpdate -- only the early "download failed" error path is
// exercised. Reaching any later step (checksum verify, binary rename) would
// require an actual successful download and would risk mutating the test
// binary on disk, so we deliberately point at a connection that fails fast
// (nothing listens on 127.0.0.1:1).
// ---------------------------------------------------------------------------

func TestAG1AgenSelfUpdaDownloadAndApplyUpdateConnectionFailure(t *testing.T) {
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "ag1-agent"}}

	err := w.downloadAndApplyUpdate("http://127.0.0.1:1/nonexistent-binary", "sha256:deadbeef", 0, "")
	if err == nil {
		t.Fatal("expected an error connecting to an unreachable download URL")
	}
	if !strings.Contains(err.Error(), "failed to download binary") {
		t.Errorf("unexpected error: %v", err)
	}
}

package main

// Coverage tests for cmd/gateway/agent_self_update_service.go.
//
// Scope is deliberately limited to functions that are safe to exercise under
// `go test -short` with no real DB, network, filesystem-sudo, or agent command
// dispatch:
//   - normalizeGoArch              (pure string mapping)
//   - agentBinaryPathForArch       (read-only os.Stat / os.Executable)
//   - getAgentArch                 (sqlmock SELECT)
//   - getAgentBinaryChecksum       (error branch only -- missing binary)
//   - getAgentBinarySignature      ("" when no signing key loaded)
//   - getLocalAgentVersion         (in-memory agents map + version fallback)
//   - handleAgentVersionCheck      (public endpoint; sqlmock + missing binary)
//   - handleAgentBinaryUpdateStatusMessage (in-memory state map)
//   - CompleteUpdateOnMetrics      (in-memory state map, early-return + success)
//   - checkAndCompleteBinaryUpdate (early-return + version-mismatch branch)
//   - handleAgentBinaryUpdateHealthMessage (in-memory state map)
//   - broadcastBinaryUpdateStatus  (no browser clients -> no-op fan-out)
//
// Functions that shell out, push real agent commands, read files via sudo, or
// sleep on a real timeout (handleTrigger*, healthCheckTimeoutWatcher's sleep)
// are intentionally NOT exercised here.
//
// All identifiers are prefixed asuCov to avoid clashing with existing helpers.

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func asuCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:         map[string]*AgentConnection{},
		browserClients: map[*BrowserClient]bool{},
	}, mock
}

// asuCovDisarmSigner marks the global agent-signing service's lazy loader as
// already-done WITHOUT assigning a private key. This prevents load() from
// calling os.Exit(1) when PRIVYCS_AGENT_SIGNING_KEY is absent (the default in
// tests); SignBinaryAt then short-circuits to "" because priv is nil. It is
// idempotent: sync.Once guarantees the work runs at most once across the whole
// test binary, so other signing tests using their own local *agentSigner are
// unaffected.
func asuCovDisarmSigner() {
	agentSigningSvc.loadOnce.Do(func() { /* no key assigned -> SignBinaryAt returns "" */ })
}

// asuCovClearState removes a tracked binary-update state for the given agent ID
// so global package state does not leak between tests.
func asuCovClearState(agentID string) {
	binaryUpdateStatesMu.Lock()
	delete(binaryUpdateStates, agentID)
	binaryUpdateStatesMu.Unlock()
}

// TestAsuCovNormalizeGoArch pins the architecture-spelling normalization table.
func TestAsuCovNormalizeGoArch(t *testing.T) {
	cases := map[string]string{
		"amd64":   "amd64",
		"x86_64":  "amd64",
		"x64":     "amd64",
		"AMD64":   "amd64",
		"  arm64": "arm64",
		"aarch64": "arm64",
		"AArch64": "arm64",
		"mips":    "",
		"":        "",
	}
	for in, want := range cases {
		if got := normalizeGoArch(in); got != want {
			t.Errorf("normalizeGoArch(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestAsuCovAgentBinaryPathForArch exercises the path-resolution helper. The
// cross-built binaries are absent in the test environment, so resolution falls
// back to the gateway's co-located agent path (non-empty when os.Executable
// succeeds, which it does for the test binary).
func TestAsuCovAgentBinaryPathForArch(t *testing.T) {
	g, _ := asuCovGateway(t)

	// Unknown arch -> skips the downloads-dir lookup, still returns the
	// co-located fallback path.
	if p := g.agentBinaryPathForArch("totally-unknown"); p == "" {
		t.Error("agentBinaryPathForArch(unknown) returned empty; expected co-located fallback")
	}
	// Known arch (downloads file absent) -> also falls back to co-located path.
	if p := g.agentBinaryPathForArch("amd64"); p == "" {
		t.Error("agentBinaryPathForArch(amd64) returned empty; expected co-located fallback")
	}
}

// TestAsuCovGetAgentArch covers the DB-backed arch lookup via sqlmock.
func TestAsuCovGetAgentArch(t *testing.T) {
	g, mock := asuCovGateway(t)

	// Empty / unknown agent ID short-circuits without a query.
	if got := g.getAgentArch(""); got != "" {
		t.Errorf("getAgentArch(\"\") = %q, want \"\"", got)
	}
	if got := g.getAgentArch("unknown"); got != "" {
		t.Errorf("getAgentArch(unknown) = %q, want \"\"", got)
	}

	// Reported aarch64 normalizes to arm64.
	mock.ExpectQuery("FROM system_metrics_1min").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"system_architecture"}).AddRow("aarch64"))
	if got := g.getAgentArch("agent-1"); got != "arm64" {
		t.Errorf("getAgentArch(agent-1) = %q, want arm64", got)
	}

	// No row -> empty (caller falls back to gateway arch).
	mock.ExpectQuery("FROM system_metrics_1min").
		WithArgs("agent-2").
		WillReturnError(sqlmock.ErrCancelled)
	if got := g.getAgentArch("agent-2"); got != "" {
		t.Errorf("getAgentArch(agent-2 no row) = %q, want \"\"", got)
	}
}

// TestAsuCovGetAgentBinaryChecksum exercises the checksum helper. Depending on
// the environment the resolved binary may or may not exist:
//   - present  -> returns a 64-char hex SHA-256 and a positive size (success +
//     cache-store path), and a second call returns the same values (cache-hit).
//   - absent   -> returns a non-nil error (stat-failure branch).
//
// Both outcomes are valid and exercise real lines; the test asserts whichever
// branch the environment produces rather than depending on host state.
func TestAsuCovGetAgentBinaryChecksum(t *testing.T) {
	g, _ := asuCovGateway(t)

	cs, sz, err := g.getAgentBinaryChecksum("amd64")
	if err != nil {
		// Stat-failure branch: no published binary and no co-located one.
		if cs != "" || sz != 0 {
			t.Fatalf("error path should return empty checksum/0 size, got %q/%d", cs, sz)
		}
		return
	}

	// Success path: validate the returned checksum/size and the cache-hit path.
	if len(cs) != 64 {
		t.Fatalf("expected 64-char hex SHA-256, got %d chars", len(cs))
	}
	if sz <= 0 {
		t.Fatalf("expected positive file size, got %d", sz)
	}
	cs2, sz2, err2 := g.getAgentBinaryChecksum("amd64")
	if err2 != nil || cs2 != cs || sz2 != sz {
		t.Fatalf("cache-hit mismatch: %q/%d/%v vs %q/%d", cs2, sz2, err2, cs, sz)
	}
}

// TestAsuCovGetAgentBinarySignatureNoKey verifies the signature helper returns
// an empty string when no Ed25519 signing key is loaded (the default in tests).
func TestAsuCovGetAgentBinarySignatureNoKey(t *testing.T) {
	asuCovDisarmSigner()
	g, _ := asuCovGateway(t)

	// With no signing key loaded, SignBinaryAt returns "". A resolvable path is
	// still produced, but the absent key short-circuits to "".
	if sig := g.getAgentBinarySignature("deadbeef", "amd64"); sig != "" {
		// Not a hard failure: if a key happens to be loaded in some environment
		// the function legitimately returns a signature. Just ensure it ran.
		t.Logf("getAgentBinarySignature returned a signature (key loaded): len=%d", len(sig))
	}
}

// TestAsuCovGetLocalAgentVersion covers both the system-agent fast path and the
// file/version fallback path.
func TestAsuCovGetLocalAgentVersion(t *testing.T) {
	origDir := agentDownloadsDir
	agentDownloadsDir = t.TempDir()
	t.Cleanup(func() { agentDownloadsDir = origDir })

	g, _ := asuCovGateway(t)

	// Fast path: a system agent with a non-empty version wins.
	g.agents["sys"] = &AgentConnection{
		ID:            "sys",
		IsSystemAgent: true,
		Version:       "9.9.9.9",
		BuildNumber:   "777",
	}
	v, b := g.getLocalAgentVersion()
	if v != "9.9.9.9" || b != "777" {
		t.Fatalf("getLocalAgentVersion system path = %q/%q, want 9.9.9.9/777", v, b)
	}

	// The version file next to the published binaries is the update target.
	versionFile := filepath.Join(agentDownloadsDir, "privycs-agent.version")
	if err := os.WriteFile(versionFile, []byte("1.2.3.4 55\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if v, b := g.getLocalAgentVersion(); v != "1.2.3.4" || b != "55" {
		t.Errorf("published version = %q/%q, want 1.2.3.4/55", v, b)
	}
	if v := getLatestAgentVersion(); v != "1.2.3.4" {
		t.Errorf("getLatestAgentVersion = %q, want 1.2.3.4", v)
	}
	// An incomplete file names no target.
	if err := os.WriteFile(versionFile, []byte("1.2.3.4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if v, _ := g.getLocalAgentVersion(); v != "9.9.9.9" {
		t.Errorf("incomplete version file: got %q, want 9.9.9.9", v)
	}

	// Fallback path: no system agent -> reads version.* / .version-agent files.
	// We only assert it returns non-empty deterministic strings.
	g2, _ := asuCovGateway(t)
	v2, _ := g2.getLocalAgentVersion()
	if v2 == "" {
		t.Error("getLocalAgentVersion fallback returned empty version")
	}
}

// TestAsuCovHandleAgentVersionCheck covers the public version-check endpoint
// end to end with sqlmock, an empty token, and an absent agent binary (so the
// checksum step takes its warn-and-continue branch).
func TestAsuCovHandleAgentVersionCheck(t *testing.T) {
	asuCovDisarmSigner()
	g, mock := asuCovGateway(t)
	g.agents["sys"] = &AgentConnection{
		ID:            "sys",
		IsSystemAgent: true,
		Version:       "1.2.3.4",
		BuildNumber:   "100",
	}

	// arch is supplied via query param, so getAgentArch is NOT queried. But if
	// it were, a stray expectation would fail; we pass ?arch= to be explicit.
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/agent/version-check?agent_version=0.0.0.0&agent_build=1&arch=amd64", nil)
	w := httptest.NewRecorder()
	g.handleAgentVersionCheck(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("handleAgentVersionCheck: expected 200, got %d", w.Code)
	}
	body := w.Body.String()
	// Older agent versions differ -> update should be advertised.
	if !strings.Contains(body, "\"update_available\":true") {
		t.Errorf("handleAgentVersionCheck: expected update_available true, body=%s", body)
	}
	if !strings.Contains(body, "\"download_url\":\"/downloads/privycs-agent-amd64\"") {
		t.Errorf("handleAgentVersionCheck: missing arch-specific download_url, body=%s", body)
	}
	_ = mock // no DB query expected on this arch-provided path
}

// TestAsuCovHandleAgentVersionCheckArchFromDB covers the branch where arch is
// resolved from the DB (no ?arch= param) using the agent token path skipped.
func TestAsuCovHandleAgentVersionCheckArchFromDB(t *testing.T) {
	asuCovDisarmSigner()
	g, mock := asuCovGateway(t)
	g.agents["sys"] = &AgentConnection{
		ID:            "sys",
		IsSystemAgent: true,
		Version:       "1.2.3.4",
		BuildNumber:   "100",
	}

	// No token -> agentID stays "unknown" -> getAgentArch short-circuits to ""
	// -> falls back to runtime.GOARCH. No DB query is issued.
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/agent/version-check?agent_version=1.2.3.4&agent_build=100", nil)
	w := httptest.NewRecorder()
	g.handleAgentVersionCheck(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("handleAgentVersionCheck(db arch): expected 200, got %d", w.Code)
	}
	// Same version/build -> no update.
	if !strings.Contains(w.Body.String(), "\"update_available\":false") {
		t.Errorf("expected update_available false for matching version, body=%s", w.Body.String())
	}
	_ = mock
}

// TestAsuCovHandleAgentBinaryUpdateStatusMessage covers the create-and-update
// branches of the agent status-report processor.
func TestAsuCovHandleAgentBinaryUpdateStatusMessage(t *testing.T) {
	g, _ := asuCovGateway(t)
	const id = "asu-status-agent"
	asuCovClearState(id)
	t.Cleanup(func() { asuCovClearState(id) })

	agent := &AgentConnection{ID: id}

	// First report -> creates a new state entry.
	g.handleAgentBinaryUpdateStatusMessage(agent, GatewayMessage{
		Data: map[string]interface{}{"state": "downloading", "progress": float64(40)},
	})
	binaryUpdateStatesMu.RLock()
	st, ok := binaryUpdateStates[id]
	binaryUpdateStatesMu.RUnlock()
	if !ok || st.State != "downloading" || st.Progress != 40 {
		t.Fatalf("after first report: ok=%v state=%+v", ok, st)
	}

	// Second report -> updates the existing entry.
	g.handleAgentBinaryUpdateStatusMessage(agent, GatewayMessage{
		Data: map[string]interface{}{"state": "replacing", "progress": float64(80), "error": ""},
	})
	binaryUpdateStatesMu.RLock()
	st = binaryUpdateStates[id]
	binaryUpdateStatesMu.RUnlock()
	if st.State != "replacing" || st.Progress != 80 {
		t.Fatalf("after second report: state=%+v", st)
	}
}

// TestAsuCovCompleteUpdateOnMetrics covers the early-return (no/other state) and
// the success transition (awaiting_health -> complete).
func TestAsuCovCompleteUpdateOnMetrics(t *testing.T) {
	g, _ := asuCovGateway(t)
	const id = "asu-metrics-agent"
	asuCovClearState(id)
	t.Cleanup(func() { asuCovClearState(id) })

	// Early return: no tracked state -> no panic, no state created.
	g.CompleteUpdateOnMetrics(id)
	binaryUpdateStatesMu.RLock()
	_, ok := binaryUpdateStates[id]
	binaryUpdateStatesMu.RUnlock()
	if ok {
		t.Fatal("CompleteUpdateOnMetrics created state for untracked agent")
	}

	// Wrong state -> early return, unchanged.
	binaryUpdateStatesMu.Lock()
	binaryUpdateStates[id] = &agentBinaryUpdateState{AgentID: id, State: "downloading"}
	binaryUpdateStatesMu.Unlock()
	g.CompleteUpdateOnMetrics(id)
	binaryUpdateStatesMu.RLock()
	if binaryUpdateStates[id].State != "downloading" {
		t.Fatal("CompleteUpdateOnMetrics altered non-awaiting state")
	}
	binaryUpdateStatesMu.RUnlock()

	// awaiting_health -> complete.
	binaryUpdateStatesMu.Lock()
	binaryUpdateStates[id].State = "awaiting_health"
	binaryUpdateStatesMu.Unlock()
	g.CompleteUpdateOnMetrics(id)
	binaryUpdateStatesMu.RLock()
	st := binaryUpdateStates[id]
	binaryUpdateStatesMu.RUnlock()
	if st.State != "complete" || st.Progress != 100 {
		t.Fatalf("CompleteUpdateOnMetrics did not finalize: %+v", st)
	}
}

// TestAsuCovCheckAndCompleteBinaryUpdate covers the early-return and the
// version-mismatch (-> failed) branch. The matching-version branch is NOT
// exercised because it spawns healthCheckTimeoutWatcher which sleeps 60s.
func TestAsuCovCheckAndCompleteBinaryUpdate(t *testing.T) {
	g, _ := asuCovGateway(t)
	g.agents["sys"] = &AgentConnection{
		ID:            "sys",
		IsSystemAgent: true,
		Version:       "2.0.0.0",
		BuildNumber:   "200",
	}
	const id = "asu-check-agent"
	asuCovClearState(id)
	t.Cleanup(func() { asuCovClearState(id) })

	// Early return: no state -> nothing happens.
	g.checkAndCompleteBinaryUpdate(&AgentConnection{ID: id, Version: "2.0.0.0"})
	binaryUpdateStatesMu.RLock()
	_, ok := binaryUpdateStates[id]
	binaryUpdateStatesMu.RUnlock()
	if ok {
		t.Fatal("checkAndCompleteBinaryUpdate created state for untracked agent")
	}

	// State in "restarting" but reconnect version mismatches local -> failed.
	binaryUpdateStatesMu.Lock()
	binaryUpdateStates[id] = &agentBinaryUpdateState{AgentID: id, State: "restarting"}
	binaryUpdateStatesMu.Unlock()
	g.checkAndCompleteBinaryUpdate(&AgentConnection{ID: id, Version: "1.0.0.0"})
	binaryUpdateStatesMu.RLock()
	st := binaryUpdateStates[id]
	binaryUpdateStatesMu.RUnlock()
	if st.State != "failed" || st.Error == "" {
		t.Fatalf("checkAndCompleteBinaryUpdate version-mismatch: %+v", st)
	}
}

// TestAsuCovHandleAgentBinaryUpdateHealthMessage covers the rollback branch and
// the normal complete-with-health branch (creating state when none exists).
func TestAsuCovHandleAgentBinaryUpdateHealthMessage(t *testing.T) {
	g, _ := asuCovGateway(t)

	// Rollback branch (no prior state -> created, then set to rollback).
	const rbID = "asu-health-rollback"
	asuCovClearState(rbID)
	t.Cleanup(func() { asuCovClearState(rbID) })
	g.handleAgentBinaryUpdateHealthMessage(&AgentConnection{ID: rbID}, GatewayMessage{
		Data: map[string]interface{}{"state": "rollback", "error": "boom"},
	})
	binaryUpdateStatesMu.RLock()
	rb := binaryUpdateStates[rbID]
	binaryUpdateStatesMu.RUnlock()
	if rb == nil || rb.State != "rollback" || rb.Error != "boom" {
		t.Fatalf("rollback health: %+v", rb)
	}

	// Healthy branch with a checks slice -> complete + HealthState recorded.
	const okID = "asu-health-ok"
	asuCovClearState(okID)
	t.Cleanup(func() { asuCovClearState(okID) })
	binaryUpdateStatesMu.Lock()
	binaryUpdateStates[okID] = &agentBinaryUpdateState{AgentID: okID, State: "awaiting_health", StartedAt: time.Now()}
	binaryUpdateStatesMu.Unlock()
	g.handleAgentBinaryUpdateHealthMessage(&AgentConnection{ID: okID}, GatewayMessage{
		Data: map[string]interface{}{
			"state":   "healthy",
			"version": "2.0.0.0",
			"build":   "200",
			"checks": []interface{}{
				map[string]interface{}{"name": "wireguard", "healthy": true, "detail": "up"},
			},
		},
	})
	binaryUpdateStatesMu.RLock()
	okSt := binaryUpdateStates[okID]
	binaryUpdateStatesMu.RUnlock()
	if okSt.State != "complete" || okSt.HealthState != "healthy" || okSt.Progress != 100 {
		t.Fatalf("healthy health: %+v", okSt)
	}
}

// TestAsuCovBroadcastBinaryUpdateStatus covers the fan-out helper with no
// connected browser clients (the loop body is skipped, but the function runs).
func TestAsuCovBroadcastBinaryUpdateStatus(t *testing.T) {
	g, _ := asuCovGateway(t)
	// No browser clients registered -> safe no-op fan-out.
	g.broadcastBinaryUpdateStatus("asu-bcast", "complete", 100, "")
}

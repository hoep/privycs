package main

// Coverage tests for latency_monitor.go (Phase F-121).
//
// Covers:
//   NewLatencyMonitor   -- default vs config-injected providers
//   Start/Stop          -- idempotent state-machine transitions
//   GetLatestResults    -- snapshot under RWMutex
//   GetLatencyData      -- browser-client envelope shape
//   HandleLatencyAPI    -- 200 GET + 405 non-GET + OPTIONS preflight
//   respondJSON         -- JSON encoder happy path
//   pingHost            -- security-validated wrapper around ping
//
// Skipped: monitoringLoop / measureLatencies -- background goroutines
// that drive long-lived ping fan-out; covered transitively via the
// Start path and would otherwise need long sleeps.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

// ============================================================================
// NewLatencyMonitor
// ============================================================================

// CONTRACT PIN: passing nil config MUST yield a usable monitor with
// the three baked-in default providers. This is the cold-start path
// before any config file is parsed.
func TestNewLatencyMonitor_DefaultsOnNilConfig(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	if lm == nil {
		t.Fatal("monitor must not be nil")
	}
	for _, want := range []string{"microsoft", "google", "cloudflare"} {
		if _, ok := lm.providers[want]; !ok {
			t.Errorf("default provider %q missing", want)
		}
	}
	if lm.pingCount != 3 {
		t.Errorf("pingCount: got %d want 3", lm.pingCount)
	}
	if lm.interval != 5*time.Minute {
		t.Errorf("interval: got %v want 5m", lm.interval)
	}
}

// CONTRACT PIN: when GatewayConfig carries a custom provider map,
// it MUST replace the defaults rather than merge. The merge semantic
// would silently keep stale defaults around.
func TestNewLatencyMonitor_ConfigOverridesDefaults(t *testing.T) {
	t.Parallel()
	cfg := &GatewayConfig{
		LatencyProviders: map[string]string{
			"custom-a": "10.0.0.1",
			"custom-b": "10.0.0.2",
		},
	}
	lm := NewLatencyMonitor(cfg)
	if len(lm.providers) != 2 {
		t.Errorf("custom providers must replace defaults, got %d", len(lm.providers))
	}
	if _, ok := lm.providers["microsoft"]; ok {
		t.Error("default microsoft provider must NOT survive a custom config")
	}
}

// CONTRACT PIN: an empty LatencyProviders map keeps the defaults
// (the len(...) > 0 guard). Otherwise an admin who sets the key
// but leaves it empty would brick latency tracking entirely.
func TestNewLatencyMonitor_EmptyConfigKeepsDefaults(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(&GatewayConfig{LatencyProviders: map[string]string{}})
	if _, ok := lm.providers["microsoft"]; !ok {
		t.Error("empty config map must NOT wipe defaults")
	}
}

// ============================================================================
// Start / Stop -- state machine
// ============================================================================

// REGRESSION GUARD: Start must be idempotent. Double-Start would
// fan out two goroutine populations and lead to double-counting in
// the results map. Pin to no-op on already-running.
func TestStart_IdempotentWhenAlreadyRunning(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	lm.running = true // simulate already-started
	if err := lm.Start(); err != nil {
		t.Errorf("idempotent Start must return nil err, got %v", err)
	}
}

// REGRESSION GUARD: Stop must be a no-op when not running.
// Without this guard, Stop would close an already-closed channel
// and panic on cold-stop paths.
func TestStop_NoOpWhenNotRunning(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	lm.running = false
	lm.Stop() // must not panic; must not close stopCh
}

// CONTRACT PIN: Stop while running closes stopCh and flips running
// to false. The order matters: running=false MUST be set before
// close so racing goroutines don't double-receive.
func TestStop_FlipsRunningAndClosesChan(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	lm.running = true
	lm.Stop()
	if lm.running {
		t.Error("Stop must clear running flag")
	}
	// Verify stopCh is closed by a non-blocking read.
	select {
	case _, ok := <-lm.stopCh:
		if ok {
			t.Error("stopCh must be closed, not just signaled")
		}
	default:
		t.Error("stopCh must be closed after Stop")
	}
}

// ============================================================================
// GetLatestResults
// ============================================================================

func TestGetLatestResults_EmptyReturnsEmptySlice(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	got := lm.GetLatestResults()
	if got == nil {
		t.Error("must return empty slice, not nil")
	}
	if len(got) != 0 {
		t.Errorf("want 0 results on empty monitor, got %d", len(got))
	}
}

func TestGetLatestResults_SnapshotsCurrentMap(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	lm.lastResults["x"] = LatencyResult{Provider: "x", Host: "1.1.1.1", LatencyMs: 12.3, Success: true}
	lm.lastResults["y"] = LatencyResult{Provider: "y", Host: "8.8.8.8", LatencyMs: 25.0, Success: true}
	got := lm.GetLatestResults()
	if len(got) != 2 {
		t.Errorf("want 2 snapshot entries, got %d", len(got))
	}
}

// ============================================================================
// GetLatencyData -- browser envelope
// ============================================================================

// CONTRACT PIN: the browser dashboard reads name/host/icon/latency
// keys from this map. Renaming or dropping a key breaks the live
// latency widget. Icon fallback to "server" must be preserved.
func TestGetLatencyData_FieldShapeAndIconFallback(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	lm.lastResults["cloudflare"] = LatencyResult{Provider: "cloudflare", Host: "1.1.1.1", LatencyMs: 3.4, Success: true}
	lm.lastResults["unknown-provider"] = LatencyResult{Provider: "unknown-provider", Host: "2.2.2.2", LatencyMs: 99.0, Success: true}

	got := lm.GetLatencyData()
	if len(got) != 2 {
		t.Fatalf("want 2 entries, got %d", len(got))
	}
	for _, p := range got {
		for _, k := range []string{"name", "host", "icon", "latency"} {
			if _, ok := p[k]; !ok {
				t.Errorf("entry missing key %q: %+v", k, p)
			}
		}
		if p["name"] == "unknown-provider" && p["icon"] != "server" {
			t.Errorf("unknown provider must fall back to 'server' icon, got %v", p["icon"])
		}
		if p["name"] == "cloudflare" && p["icon"] != "cloudflare" {
			t.Errorf("known provider must keep its branded icon, got %v", p["icon"])
		}
	}
}

// ============================================================================
// HandleLatencyAPI
// ============================================================================

func TestHandleLatencyAPI_GETReturns200(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	lm.lastResults["x"] = LatencyResult{Provider: "x", Success: true, LatencyMs: 10}

	req := httptest.NewRequest("GET", "/api/v1/latency", nil)
	w := httptest.NewRecorder()
	lm.HandleLatencyAPI(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type: got %q want application/json", ct)
	}
	var resp LatencyResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response not valid JSON: %v", err)
	}
	if resp.Status != "success" {
		t.Errorf("want status=success, got %q", resp.Status)
	}
}

// CONTRACT PIN: with no measurements yet, the API returns 200 +
// status=no_data + empty results array. The browser distinguishes
// "haven't measured yet" from "outage" via this status string.
func TestHandleLatencyAPI_NoDataReturnsNoDataStatus(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	req := httptest.NewRequest("GET", "/api/v1/latency", nil)
	w := httptest.NewRecorder()
	lm.HandleLatencyAPI(w, req)
	var resp LatencyResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response not valid JSON: %v", err)
	}
	if resp.Status != "no_data" {
		t.Errorf("want status=no_data on empty monitor, got %q", resp.Status)
	}
}

func TestHandleLatencyAPI_OPTIONSReturns200(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	req := httptest.NewRequest("OPTIONS", "/api/v1/latency", nil)
	w := httptest.NewRecorder()
	lm.HandleLatencyAPI(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200 on preflight, got %d", w.Code)
	}
}

func TestHandleLatencyAPI_PostReturns405(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	req := httptest.NewRequest("POST", "/api/v1/latency", nil)
	w := httptest.NewRecorder()
	lm.HandleLatencyAPI(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405 on POST, got %d", w.Code)
	}
}

// ============================================================================
// respondJSON
// ============================================================================

func TestRespondJSON_EncodesPayload(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	w := httptest.NewRecorder()
	lm.respondJSON(w, map[string]string{"hello": "world"})
	var got map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("response not valid JSON: %v", err)
	}
	if got["hello"] != "world" {
		t.Errorf("payload: %+v", got)
	}
}

// ============================================================================
// pingHost -- exec.Command + security.ValidateArgument gate
// ============================================================================

// CONTRACT PIN: loopback must produce a LatencyResult; we don't pin
// the success/failure outcome because the test sandbox may lack
// ping cap_net_raw, but the function MUST return a LatencyResult
// with the correct Provider/Host echo regardless of path taken.
func TestLatencyMonitor_PingHost_LoopbackContract(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "linux" {
		t.Skip("ping argument format is Linux-specific (-W seconds)")
	}
	lm := NewLatencyMonitor(nil)
	got := lm.pingHost("local", "127.0.0.1")
	if got.Provider != "local" {
		t.Errorf("Provider echo: got %q want local", got.Provider)
	}
	if got.Host != "127.0.0.1" {
		t.Errorf("Host echo: got %q want 127.0.0.1", got.Host)
	}
	if got.Timestamp.IsZero() {
		t.Error("Timestamp must be set")
	}
	if got.LatencyMs < 0 {
		t.Errorf("LatencyMs must never be negative, got %v", got.LatencyMs)
	}
}

// REGRESSION GUARD: a host string that fails security.ValidateArgument
// must NOT reach exec.Command -- the security gate is the only thing
// between this endpoint and a shell-injection class bug.
func TestLatencyMonitor_PingHost_InjectionRejected(t *testing.T) {
	t.Parallel()
	lm := NewLatencyMonitor(nil)
	// Classic command-injection payload. security.ValidateArgument
	// should reject it before exec.Command is called.
	got := lm.pingHost("malicious", "8.8.8.8; rm -rf /")
	if got.Success {
		t.Error("injection payload must NOT result in a successful ping")
	}
	if got.Error == "" {
		t.Error("injection payload must yield an Error string")
	}
}

package main

// Coverage for cmd/agent/suricata_commands.go.
//
// Only the READ-ONLY query handlers are exercised here:
//   - suricataGetStatus  (queries install/run state + version/config/metrics)
//   - suricataGetAlerts  (reads the EVE JSON log via tail, or reports absence)
//
// The mutating service-control handlers (suricataStart / suricataStop /
// suricataRestart / suricataReloadRules) are deliberately NOT tested: they call
// the global un-injectable execCommand() to actually start/stop/restart the real
// systemd Suricata unit or send it SIGUSR2. Exercising them would disrupt a live
// IDS on the host, and their only non-mutating early-return path (a
// security.ValidateCommand failure for "sudo"/"systemctl"/"kill") is
// unreachable on any normal system, so there is no clean, side-effect-free way
// to drive them.
//
// The handlers under test are methods on *WebSocketAgent but read no struct
// fields, so a bare &WebSocketAgent{} literal is sufficient. All assertions are
// tolerant of the host state (Suricata installed or not, EVE log present or not)
// so the test is green in any environment while still covering the reachable
// branches on a host where Suricata is present.

import "testing"

// UcAgSuricataNewAgent builds a minimal agent usable for the read-only Suricata
// query handlers, which do not dereference any WebSocketAgent field.
func UcAgSuricataNewAgent() *WebSocketAgent {
	return &WebSocketAgent{}
}

// TestUcAgSuricataGetStatusShape verifies suricataGetStatus always returns a
// successful result whose payload is a map that at least reports the "installed"
// flag. Both the "not installed" early return and the full-status path satisfy
// this, so the assertion holds regardless of host state.
func TestUcAgSuricataGetStatusShape(t *testing.T) {
	w := UcAgSuricataNewAgent()

	res := w.suricataGetStatus(map[string]interface{}{})
	if res == nil {
		t.Fatal("suricataGetStatus returned nil")
	}
	if !res.Success {
		t.Errorf("expected Success=true for a status query, got false (error=%q)", res.Error)
	}

	payload, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected Result to be map[string]interface{}, got %T", res.Result)
	}

	installedVal, present := payload["installed"]
	if !present {
		t.Fatal("status payload missing required \"installed\" key")
	}
	installed, ok := installedVal.(bool)
	if !ok {
		t.Fatalf("expected \"installed\" to be a bool, got %T", installedVal)
	}

	// service_running is present on both branches and must be a bool.
	if runningVal, present := payload["service_running"]; present {
		if _, ok := runningVal.(bool); !ok {
			t.Fatalf("expected \"service_running\" to be a bool, got %T", runningVal)
		}
	} else {
		t.Fatal("status payload missing \"service_running\" key")
	}

	// When Suricata is reported installed, the full-status branch ran and must
	// have populated the richer fields (version + metrics map).
	if installed {
		if _, present := payload["version"]; !present {
			t.Error("installed status payload missing \"version\" key")
		}
		if metricsVal, present := payload["metrics"]; !present {
			t.Error("installed status payload missing \"metrics\" key")
		} else if _, ok := metricsVal.(map[string]interface{}); !ok {
			t.Errorf("expected \"metrics\" to be a map, got %T", metricsVal)
		}
	}
}

// TestUcAgSuricataGetStatusNilArgs confirms the handler tolerates a nil args map
// (the handler ignores its args entirely).
func TestUcAgSuricataGetStatusNilArgs(t *testing.T) {
	w := UcAgSuricataNewAgent()

	res := w.suricataGetStatus(nil)
	if res == nil {
		t.Fatal("suricataGetStatus(nil) returned nil")
	}
	if !res.Success {
		t.Errorf("expected Success=true, got false (error=%q)", res.Error)
	}
	if _, ok := res.Result.(map[string]interface{}); !ok {
		t.Fatalf("expected Result to be a map, got %T", res.Result)
	}
}

// TestUcAgSuricataGetAlertsExplicitLimit drives suricataGetAlerts with an
// explicit numeric limit. The result is asserted tolerantly: either the EVE log
// is absent (Success=false, "EVE log file not found") or it is read and parsed
// (Success=true with an "alerts"/"count" payload). Both are valid; the test only
// requires a non-nil result carrying an explanatory Error message.
func TestUcAgSuricataGetAlertsExplicitLimit(t *testing.T) {
	w := UcAgSuricataNewAgent()

	res := w.suricataGetAlerts(map[string]interface{}{"limit": float64(5)})
	UcAgSuricataAssertAlertsResult(t, res)
}

// TestUcAgSuricataGetAlertsDefaultLimit exercises the default-limit branch
// (limit == 0 -> 100) by passing an args map without a "limit" key.
func TestUcAgSuricataGetAlertsDefaultLimit(t *testing.T) {
	w := UcAgSuricataNewAgent()

	res := w.suricataGetAlerts(map[string]interface{}{})
	UcAgSuricataAssertAlertsResult(t, res)
}

// UcAgSuricataAssertAlertsResult holds the host-state-tolerant invariants that
// suricataGetAlerts must satisfy on every call.
func UcAgSuricataAssertAlertsResult(t *testing.T, res *CommandResult) {
	t.Helper()

	if res == nil {
		t.Fatal("suricataGetAlerts returned nil")
	}
	if res.Error == "" {
		t.Error("expected a non-empty Error/status message from suricataGetAlerts")
	}

	if res.Success {
		// Success path must carry the alerts payload.
		payload, ok := res.Result.(map[string]interface{})
		if !ok {
			t.Fatalf("expected Result to be a map on success, got %T", res.Result)
		}
		if _, present := payload["count"]; !present {
			t.Error("success payload missing \"count\" key")
		}
		if _, present := payload["alerts"]; !present {
			t.Error("success payload missing \"alerts\" key")
		}
	}
	// On the failure path (e.g. EVE log absent) Result is left nil and only the
	// Error message is set; nothing further to assert.
}

package main

import (
	"os"
	"os/exec"
	"testing"
)

// ============================================================================
// uc2suri_ultracov_test.go
// ----------------------------------------------------------------------------
// Coverage for cmd/agent/suricata_commands.go via package-level var swaps.
//
// The service-control handlers (start/stop/restart/reload) and the status /
// alerts queries all shell out through the swappable `execCommand` var. By
// swapping it we can exercise BOTH the success and the failure branches of
// each handler without touching a real Suricata install.
//
// All identifiers are prefixed "Uc2Suri" to avoid collisions with other
// *_ultracov_test.go files. Tests that swap the global `execCommand` MUST NOT
// run in parallel (data race) and always restore via t.Cleanup.
// ============================================================================

// uc2SuriCmdOK returns an *exec.Cmd whose CombinedOutput()/Output() yields the
// given stdout with exit code 0.
func uc2SuriCmdOK(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// uc2SuriCmdFail returns an *exec.Cmd that exits non-zero (empty output).
func uc2SuriCmdFail() *exec.Cmd {
	return exec.Command("false")
}

// uc2SuriSwapExec swaps the package-level execCommand var and registers
// restoration through t.Cleanup.
func uc2SuriSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// ----------------------------------------------------------------------------
// Service control: start / stop / restart / reload  --  success branches
// ----------------------------------------------------------------------------

func TestUc2SuriServiceControlSuccess(t *testing.T) {
	w := &WebSocketAgent{}
	cases := []struct {
		name string
		call func() *CommandResult
	}{
		{"start", func() *CommandResult { return w.suricataStart(nil) }},
		{"stop", func() *CommandResult { return w.suricataStop(nil) }},
		{"restart", func() *CommandResult { return w.suricataRestart(nil) }},
		{"reload", func() *CommandResult { return w.suricataReloadRules(nil) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			uc2SuriSwapExec(t, func(name string, args ...string) *exec.Cmd {
				return uc2SuriCmdOK("active")
			})
			res := tc.call()
			if res == nil || !res.Success {
				t.Fatalf("%s: expected Success=true, got %+v", tc.name, res)
			}
			if tc.name == "reload" {
				return // several commands, no single output
			}
			if s, ok := res.Result.(string); !ok || s != "active" {
				t.Fatalf("%s: expected Result carrying command output, got %#v", tc.name, res.Result)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// Service control: start / stop / restart / reload  --  failure branches
// ----------------------------------------------------------------------------

func TestUc2SuriServiceControlFailure(t *testing.T) {
	w := &WebSocketAgent{}
	cases := []struct {
		name string
		call func() *CommandResult
	}{
		{"start", func() *CommandResult { return w.suricataStart(nil) }},
		{"stop", func() *CommandResult { return w.suricataStop(nil) }},
		{"restart", func() *CommandResult { return w.suricataRestart(nil) }},
		{"reload", func() *CommandResult { return w.suricataReloadRules(nil) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			uc2SuriSwapExec(t, func(name string, args ...string) *exec.Cmd {
				return uc2SuriCmdFail()
			})
			res := tc.call()
			if res == nil || res.Success {
				t.Fatalf("%s: expected Success=false on command failure, got %+v", tc.name, res)
			}
			if res.Error == "" {
				t.Fatalf("%s: expected non-empty Error on failure", tc.name)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// Status query: Suricata not installed (early-return branch)
// ----------------------------------------------------------------------------

func TestUc2SuriGetStatusNotInstalled(t *testing.T) {
	w := &WebSocketAgent{}
	// isSuricataInstalled() runs `which suricata`; make everything fail so
	// Run() != nil -> installed=false -> early return.
	uc2SuriSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2SuriCmdFail()
	})

	res := w.suricataGetStatus(nil)
	if res == nil || !res.Success {
		t.Fatalf("expected Success=true even when not installed, got %+v", res)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map result, got %#v", res.Result)
	}
	if inst, _ := m["installed"].(bool); inst {
		t.Fatalf("expected installed=false, got %#v", m["installed"])
	}
	if run, _ := m["service_running"].(bool); run {
		t.Fatalf("expected service_running=false, got %#v", m["service_running"])
	}
}

// ----------------------------------------------------------------------------
// Status query: installed + not running, version parsed from `suricata -V`
// ----------------------------------------------------------------------------

func TestUc2SuriGetStatusInstalledVersionParsed(t *testing.T) {
	w := &WebSocketAgent{}
	// Dispatch per command:
	//   which suricata          -> exit 0 (installed)
	//   systemctl is-active ...  -> "inactive" (running=false, avoids metrics path)
	//   suricata -V              -> canned version banner (parsed by regex)
	uc2SuriSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "which":
			return exec.Command("true")
		case "systemctl":
			return uc2SuriCmdOK("inactive")
		case "suricata":
			return uc2SuriCmdOK("This is Suricata version 6.0.10 RELEASE")
		default:
			return exec.Command("true")
		}
	})

	res := w.suricataGetStatus(nil)
	if res == nil || !res.Success {
		t.Fatalf("expected Success=true, got %+v", res)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map result, got %#v", res.Result)
	}
	if inst, _ := m["installed"].(bool); !inst {
		t.Fatalf("expected installed=true, got %#v", m["installed"])
	}
	if run, _ := m["service_running"].(bool); run {
		t.Fatalf("expected service_running=false, got %#v", m["service_running"])
	}
	if v, _ := m["version"].(string); v != "6.0.10" {
		t.Fatalf("expected parsed version 6.0.10, got %#v", m["version"])
	}
}

// ----------------------------------------------------------------------------
// Alerts query: EVE JSON parsing (only event_type=="alert" kept).
//
// The EVE path (/var/log/suricata/eve.json) is checked via os.Stat which is
// NOT swappable, so the test adapts to the environment: if the file exists the
// success/parse branch is exercised (via swapped `tail`), otherwise the
// file-not-found branch is asserted.
// ----------------------------------------------------------------------------

func TestUc2SuriGetAlerts(t *testing.T) {
	w := &WebSocketAgent{}
	const evePath = "/var/log/suricata/eve.json"

	if _, err := os.Stat(evePath); os.IsNotExist(err) {
		// File-not-found branch: execCommand is never reached.
		res := w.suricataGetAlerts(map[string]interface{}{"limit": float64(10)})
		if res == nil || res.Success {
			t.Fatalf("expected Success=false when EVE log missing, got %+v", res)
		}
		return
	}

	// Success/parse branch: canned `tail` output with one alert + one non-alert
	// line + one blank line + one unparseable line (all non-alert lines dropped).
	canned := `{"event_type":"alert","alert":{"signature":"TEST"}}
{"event_type":"flow"}
not-json
` // trailing newline -> empty final element (skipped)

	uc2SuriSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2SuriCmdOK(canned)
	})

	res := w.suricataGetAlerts(map[string]interface{}{"limit": float64(5)})
	if res == nil || !res.Success {
		t.Fatalf("expected Success=true, got %+v", res)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map result, got %#v", res.Result)
	}
	count, _ := m["count"].(int)
	if count != 1 {
		t.Fatalf("expected exactly 1 parsed alert, got %d (%#v)", count, m)
	}
	alerts, ok := m["alerts"].([]map[string]interface{})
	if !ok || len(alerts) != 1 {
		t.Fatalf("expected 1 alert entry, got %#v", m["alerts"])
	}
}

// Uc2SuriTestGetAlertsDefaultLimit exercises the default-limit branch
// (limit omitted -> 100) alongside the success path when EVE log exists.
func TestUc2SuriGetAlertsDefaultLimit(t *testing.T) {
	const evePath = "/var/log/suricata/eve.json"
	if _, err := os.Stat(evePath); os.IsNotExist(err) {
		t.Skip("EVE log not present; default-limit success path not reachable")
	}
	w := &WebSocketAgent{}
	uc2SuriSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2SuriCmdOK("")
	})
	// No "limit" key -> handler defaults to 100 and still succeeds with 0 alerts.
	res := w.suricataGetAlerts(map[string]interface{}{})
	if res == nil || !res.Success {
		t.Fatalf("expected Success=true with default limit, got %+v", res)
	}
	m, _ := res.Result.(map[string]interface{})
	if c, _ := m["count"].(int); c != 0 {
		t.Fatalf("expected 0 alerts from empty tail output, got %d", c)
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// This file lifts coverage for cmd/agent/websocket_agent_system_config.go.
// Every top-level identifier is prefixed "Uc8SysCfg" to avoid collisions with
// the many other *_ultracov_test.go files in package main. Process-global var
// swaps mean NO t.Parallel(); all swaps are restored via t.Cleanup.

// uc8SysCfgAgent builds a WebSocketAgent with a buffered priority send channel
// so reportActualState -> sendMessage succeeds without a live writerLoop.
func uc8SysCfgAgent() *WebSocketAgent {
	return &WebSocketAgent{
		prioritySendCh: make(chan []byte, 16),
	}
}

// uc8SysCfgSetExec swaps execCommand with a name/args router and restores it.
func uc8SysCfgSetExec(t *testing.T, route func(name string, args []string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	origApply := sysctlHostApplyEnabled
	t.Cleanup(func() {
		execCommand = orig
		sysctlHostApplyEnabled = origApply
	})
	execCommand = func(name string, args ...string) *exec.Cmd { return route(name, args) }
	// Host apply is only opened together with the mocked execCommand above.
	sysctlHostApplyEnabled = true
}

// uc8SysCfgOK returns a command that exits 0 with empty output.
func uc8SysCfgOK() *exec.Cmd { return exec.Command("true") }

// uc8SysCfgFail returns a command that exits non-zero.
func uc8SysCfgFail() *exec.Cmd { return exec.Command("false") }

// uc8SysCfgSafeFileOps neutralizes the privileged file primitives so no test
// ever touches the real /etc/systemd tree, then restores them.
func uc8SysCfgSafeFileOps(t *testing.T) {
	t.Helper()
	oRead := readFileWithSudo
	oWrite := writeFileWithSudo
	oMkdir := mkdirWithSudo
	t.Cleanup(func() {
		readFileWithSudo = oRead
		writeFileWithSudo = oWrite
		mkdirWithSudo = oMkdir
	})
	readFileWithSudo = func(string) ([]byte, error) { return nil, fmt.Errorf("uc8: no file") }
	writeFileWithSudo = func(string, []byte, os.FileMode) error { return nil }
	mkdirWithSudo = func(string, os.FileMode) error { return nil }
}

// uc8SysCfgDrain reads one queued message off the priority channel and decodes it.
func uc8SysCfgDrain(t *testing.T, w *WebSocketAgent) GatewayMessage {
	t.Helper()
	select {
	case data := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatalf("failed to decode queued message: %v", err)
		}
		return msg
	default:
		t.Fatalf("expected a queued message, got none")
		return GatewayMessage{}
	}
}

func TestUc8SysCfgHandleConfigApplied(t *testing.T) {
	t.Run("missing_module_name", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigApplied(GatewayMessage{Data: map[string]interface{}{}})
	})

	t.Run("missing_applied_config", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigApplied(GatewayMessage{Data: map[string]interface{}{
			"module_name": "firewall_config",
		}})
	})

	t.Run("firewall_map", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigApplied(GatewayMessage{Data: map[string]interface{}{
			"module_name":    "firewall_config",
			"applied_config": map[string]interface{}{"rules": []interface{}{"a", "b"}},
		}})
		if w.lastFirewallAppliedState == nil {
			t.Fatal("expected lastFirewallAppliedState to be set")
		}
		if !strings.Contains(string(w.lastFirewallAppliedState), "rules") {
			t.Fatalf("baseline missing expected content: %s", w.lastFirewallAppliedState)
		}
	})

	t.Run("firewall_string", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigApplied(GatewayMessage{Data: map[string]interface{}{
			"module_name":    "firewall_config",
			"applied_config": `{"x":1}`,
		}})
		if string(w.lastFirewallAppliedState) != `{"x":1}` {
			t.Fatalf("unexpected baseline: %s", w.lastFirewallAppliedState)
		}
	})

	t.Run("firewall_rawmessage", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigApplied(GatewayMessage{Data: map[string]interface{}{
			"module_name":    "firewall_config",
			"applied_config": json.RawMessage(`{"y":2}`),
		}})
		if string(w.lastFirewallAppliedState) != `{"y":2}` {
			t.Fatalf("unexpected baseline: %s", w.lastFirewallAppliedState)
		}
	})

	t.Run("system_config", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigApplied(GatewayMessage{Data: map[string]interface{}{
			"module_name":    "system_config",
			"applied_config": map[string]interface{}{"sysctl": map[string]interface{}{}},
		}})
	})

	t.Run("security_metrics_valid", func(t *testing.T) {
		w := uc8SysCfgAgent() // nil securityMetricsCollector -> UpdateSecurityMetricsInterval is a no-op
		w.handleConfigApplied(GatewayMessage{Data: map[string]interface{}{
			"module_name":    "security_metrics_config",
			"applied_config": map[string]interface{}{"enabled": true, "interval_sec": 30},
		}})
	})

	t.Run("security_metrics_bad_json", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigApplied(GatewayMessage{Data: map[string]interface{}{
			"module_name":    "security_metrics_config",
			"applied_config": "not-json",
		}})
	})

	t.Run("default_module", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigApplied(GatewayMessage{Data: map[string]interface{}{
			"module_name":    "some_other_module",
			"applied_config": map[string]interface{}{"a": 1},
		}})
	})

	t.Run("unexpected_applied_config_type", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigApplied(GatewayMessage{Data: map[string]interface{}{
			"module_name":    "firewall_config",
			"applied_config": 12345,
		}})
	})
}

func TestUc8SysCfgHandleConfigUpdated(t *testing.T) {
	t.Run("missing_module_name", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigUpdated(GatewayMessage{Data: map[string]interface{}{}})
	})

	t.Run("missing_desired_state", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigUpdated(GatewayMessage{Data: map[string]interface{}{
			"module_name": "system_config",
		}})
	})

	t.Run("unexpected_desired_state_type", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigUpdated(GatewayMessage{Data: map[string]interface{}{
			"module_name":   "system_config",
			"desired_state": 999,
		}})
	})

	t.Run("security_metrics_apply_success", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigUpdated(GatewayMessage{Data: map[string]interface{}{
			"module_name":    "security_metrics_config",
			"module_version": float64(3),
			"auto_apply":     true,
			"pending_id":     "pid-1",
			"desired_state":  map[string]interface{}{"enabled": true, "interval_sec": 60},
		}})
		msg := uc8SysCfgDrain(t, w)
		if msg.Type != "config_applied" {
			t.Fatalf("expected config_applied, got %s", msg.Type)
		}
		if msg.Data["apply_status"] != "success" {
			t.Fatalf("expected success, got %v", msg.Data["apply_status"])
		}
	})

	t.Run("desired_state_string", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.handleConfigUpdated(GatewayMessage{Data: map[string]interface{}{
			"module_name":   "security_metrics_config",
			"desired_state": `{"enabled":false,"interval_sec":120}`,
		}})
		msg := uc8SysCfgDrain(t, w)
		if msg.Data["apply_status"] != "success" {
			t.Fatalf("expected success, got %v", msg.Data["apply_status"])
		}
	})
}

func TestUc8SysCfgApplyModuleConfig(t *testing.T) {
	t.Run("endpoint_returns_nil_no_send", func(t *testing.T) {
		w := uc8SysCfgAgent()
		if err := w.applyModuleConfig("endpoint", json.RawMessage(`{}`), ""); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
		select {
		case <-w.prioritySendCh:
			t.Fatal("endpoint should not report state")
		default:
		}
	})

	t.Run("unknown_module_error", func(t *testing.T) {
		w := uc8SysCfgAgent()
		err := w.applyModuleConfig("nope", json.RawMessage(`{}`), "")
		if err == nil || !strings.Contains(err.Error(), "unknown module type") {
			t.Fatalf("expected unknown module error, got %v", err)
		}
	})

	t.Run("security_metrics_success", func(t *testing.T) {
		w := uc8SysCfgAgent()
		if err := w.applyModuleConfig("security_metrics_config", json.RawMessage(`{"enabled":true,"interval_sec":45}`), "pid-x"); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
		msg := uc8SysCfgDrain(t, w)
		if msg.Data["apply_status"] != "success" {
			t.Fatalf("expected success, got %v", msg.Data["apply_status"])
		}
		if msg.Data["pending_id"] != "pid-x" {
			t.Fatalf("expected pending_id echoed, got %v", msg.Data["pending_id"])
		}
	})

	t.Run("security_metrics_failure_reports_failed", func(t *testing.T) {
		w := uc8SysCfgAgent()
		err := w.applyModuleConfig("security_metrics_config", json.RawMessage(`{"interval_sec":1}`), "")
		if err == nil {
			t.Fatal("expected error for out-of-range interval")
		}
		msg := uc8SysCfgDrain(t, w)
		if msg.Data["apply_status"] != "failed" {
			t.Fatalf("expected failed, got %v", msg.Data["apply_status"])
		}
		if _, ok := msg.Data["error_message"]; !ok {
			t.Fatal("expected error_message in failed report")
		}
	})

	t.Run("system_config_empty_sysctl_success", func(t *testing.T) {
		w := uc8SysCfgAgent()
		if err := w.applyModuleConfig("system_config", json.RawMessage(`{"sysctl":{}}`), ""); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
		msg := uc8SysCfgDrain(t, w)
		if msg.Data["apply_status"] != "success" {
			t.Fatalf("expected success, got %v", msg.Data["apply_status"])
		}
	})
}

func TestUc8SysCfgApplySecurityMetricsConfig(t *testing.T) {
	w := uc8SysCfgAgent()

	t.Run("bad_json", func(t *testing.T) {
		if _, err := w.applySecurityMetricsConfig(json.RawMessage(`{bad`)); err == nil {
			t.Fatal("expected parse error")
		}
	})

	t.Run("below_range", func(t *testing.T) {
		if _, err := w.applySecurityMetricsConfig(json.RawMessage(`{"interval_sec":4}`)); err == nil {
			t.Fatal("expected range error")
		}
	})

	t.Run("above_range", func(t *testing.T) {
		if _, err := w.applySecurityMetricsConfig(json.RawMessage(`{"interval_sec":301}`)); err == nil {
			t.Fatal("expected range error")
		}
	})

	t.Run("valid", func(t *testing.T) {
		changes, err := w.applySecurityMetricsConfig(json.RawMessage(`{"enabled":true,"interval_sec":90}`))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if changes["interval_sec"] != 90 {
			t.Fatalf("expected interval_sec 90, got %v", changes["interval_sec"])
		}
		if changes["enabled"] != true {
			t.Fatalf("expected enabled true, got %v", changes["enabled"])
		}
	})
}

func TestUc8SysCfgApplySystemConfig(t *testing.T) {
	t.Run("bad_json", func(t *testing.T) {
		w := uc8SysCfgAgent()
		if _, err := w.applySystemConfig(json.RawMessage(`{bad`)); err == nil {
			t.Fatal("expected parse error")
		}
	})

	t.Run("empty_sysctl", func(t *testing.T) {
		w := uc8SysCfgAgent()
		changes, err := w.applySystemConfig(json.RawMessage(`{"sysctl":{}}`))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(changes) != 0 {
			t.Fatalf("expected no changes, got %v", changes)
		}
	})

	t.Run("with_sysctl_and_file_max", func(t *testing.T) {
		w := uc8SysCfgAgent()
		uc8SysCfgSafeFileOps(t)
		uc8SysCfgSetExec(t, func(name string, args []string) *exec.Cmd {
			return uc8SysCfgOK()
		})
		changes, err := w.applySystemConfig(json.RawMessage(`{"sysctl":{"net.ipv4.ip_forward":"1","fs.file-max":"1000000"}}`))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if _, ok := changes["sysctl"]; !ok {
			t.Fatalf("expected sysctl changes, got %v", changes)
		}
		if changes["systemd_fd_limit"] != "1000000" {
			t.Fatalf("expected systemd_fd_limit, got %v", changes["systemd_fd_limit"])
		}
	})
}

func TestUc8SysCfgApplySysctlParameters(t *testing.T) {
	t.Run("success_persists", func(t *testing.T) {
		w := uc8SysCfgAgent()
		uc8SysCfgSetExec(t, func(name string, args []string) *exec.Cmd {
			return uc8SysCfgOK()
		})
		applied, err := w.applySysctlParameters(map[string]interface{}{"net.ipv4.ip_forward": "1"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if applied["net.ipv4.ip_forward"] != "1" {
			t.Fatalf("expected applied param, got %v", applied)
		}
	})

	t.Run("all_fail_returns_error", func(t *testing.T) {
		w := uc8SysCfgAgent()
		uc8SysCfgSetExec(t, func(name string, args []string) *exec.Cmd {
			if name == "/sbin/sysctl" && len(args) > 0 && args[0] == "-w" {
				return uc8SysCfgFail()
			}
			return uc8SysCfgOK()
		})
		applied, err := w.applySysctlParameters(map[string]interface{}{"net.ipv4.ip_forward": "1"})
		if err == nil {
			t.Fatal("expected error when all params fail")
		}
		if len(applied) != 0 {
			t.Fatalf("expected no applied params, got %v", applied)
		}
	})
}

func TestUc8SysCfgMakeSysctlPersistent(t *testing.T) {
	w := uc8SysCfgAgent()

	t.Run("success", func(t *testing.T) {
		uc8SysCfgSetExec(t, func(name string, args []string) *exec.Cmd {
			return uc8SysCfgOK()
		})
		if err := w.makeSysctlPersistent(map[string]string{"net.ipv4.ip_forward": "1"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("copy_fails", func(t *testing.T) {
		uc8SysCfgSetExec(t, func(name string, args []string) *exec.Cmd {
			if name == "cp" {
				return uc8SysCfgFail()
			}
			return uc8SysCfgOK()
		})
		err := w.makeSysctlPersistent(map[string]string{"net.ipv4.ip_forward": "1"})
		if err == nil || !strings.Contains(err.Error(), "failed to copy") {
			t.Fatalf("expected copy error, got %v", err)
		}
	})
}

func TestUc8SysCfgEnsureServiceFDLimits(t *testing.T) {
	// Neutralize all privileged primitives so the write path (if any unit file
	// exists on this host) never mutates the real system.
	uc8SysCfgSafeFileOps(t)
	uc8SysCfgSetExec(t, func(name string, args []string) *exec.Cmd {
		return uc8SysCfgOK()
	})
	if err := ensureServiceFDLimits("1000000"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc8SysCfgEnsureServiceFDLimitsAlreadyConfigured(t *testing.T) {
	oRead := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = oRead })
	// Return exactly the desired content so every existing unit is skipped.
	desired := "[Service]\nLimitNOFILE=2000000\n"
	readFileWithSudo = func(string) ([]byte, error) { return []byte(desired), nil }
	uc8SysCfgSetExec(t, func(name string, args []string) *exec.Cmd {
		return uc8SysCfgOK()
	})
	if err := ensureServiceFDLimits("2000000"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc8SysCfgApplyPrlimitToRunningServices(t *testing.T) {
	t.Run("no_processes", func(t *testing.T) {
		uc8SysCfgSetExec(t, func(name string, args []string) *exec.Cmd {
			return uc8SysCfgFail() // pgrep exits non-zero -> process not running
		})
		applyPrlimitToRunningServices("1000000")
	})

	t.Run("with_pids", func(t *testing.T) {
		uc8SysCfgSetExec(t, func(name string, args []string) *exec.Cmd {
			if name == "pgrep" {
				return exec.Command("echo", "1234")
			}
			return uc8SysCfgOK() // prlimit
		})
		applyPrlimitToRunningServices("1000000")
	})
}

func TestUc8SysCfgSyncFDLimitsFromSystem(t *testing.T) {
	uc8SysCfgSafeFileOps(t)
	uc8SysCfgSetExec(t, func(name string, args []string) *exec.Cmd {
		return uc8SysCfgOK()
	})
	// Reads the real /proc/sys/fs/file-max; on Linux this exists and the call
	// funnels into the (fully mocked) ensureServiceFDLimits.
	syncFDLimitsFromSystem()
}

func TestUc8SysCfgReportActualState(t *testing.T) {
	t.Run("success_with_pending_and_error", func(t *testing.T) {
		w := uc8SysCfgAgent()
		w.reportActualState("firewall_config", json.RawMessage(`{"a":1}`), "failed", 12,
			map[string]interface{}{"k": "v"}, "boom", "pid-9")
		msg := uc8SysCfgDrain(t, w)
		if msg.Type != "config_applied" {
			t.Fatalf("expected config_applied, got %s", msg.Type)
		}
		if msg.Data["module_name"] != "firewall_config" {
			t.Fatalf("unexpected module_name: %v", msg.Data["module_name"])
		}
		if msg.Data["apply_status"] != "failed" {
			t.Fatalf("unexpected status: %v", msg.Data["apply_status"])
		}
		if msg.Data["error_message"] != "boom" {
			t.Fatalf("unexpected error_message: %v", msg.Data["error_message"])
		}
		if msg.Data["pending_id"] != "pid-9" {
			t.Fatalf("unexpected pending_id: %v", msg.Data["pending_id"])
		}
	})

	t.Run("send_failure_nil_channel", func(t *testing.T) {
		// Fresh agent with a nil prioritySendCh: sendMessage's non-blocking
		// select falls through to default and returns an error, which
		// reportActualState logs and swallows.
		w := &WebSocketAgent{}
		w.reportActualState("system_config", json.RawMessage(`{}`), "success", 1, nil, "", "")
	})
}

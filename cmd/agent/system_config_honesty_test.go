package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// An interval change must keep the ticker whose channel Start's loop is
// reading. Replacing it (Stop + NewTicker) silently stopped collection.
func TestSecurityMetricsUpdateIntervalKeepsTickerChannel(t *testing.T) {
	c := NewSecurityMetricsCollector("agent-honesty", nil)
	c.ticker = time.NewTicker(time.Hour)
	t.Cleanup(c.ticker.Stop)
	loopChan := c.ticker.C
	loopTicker := c.ticker

	c.UpdateInterval(30)

	if c.ticker != loopTicker || c.ticker.C != loopChan {
		t.Fatal("UpdateInterval replaced the ticker; the collection loop would wait on a dead channel")
	}
	if c.collectionIntervalSec != 30 {
		t.Fatalf("interval = %d, want 30", c.collectionIntervalSec)
	}
}

// enabled=false must stop the collection cycles; enabled=true resumes them.
func TestSecurityMetricsSetEnabledSkipsCycles(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Error(w, "test", http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)

	c := NewSecurityMetricsCollector("agent-honesty", nil)
	c.crowdsecEnabled = true
	c.crowdsecMetricsURL = srv.URL

	c.SetEnabled(false)
	c.collectAndSendMetrics()
	if n := hits.Load(); n != 0 {
		t.Fatalf("disabled collector fetched metrics %d times", n)
	}

	c.SetEnabled(true)
	c.collectAndSendMetrics()
	if n := hits.Load(); n == 0 {
		t.Fatal("re-enabled collector did not fetch metrics")
	}
}

// Without the explicit opt-in (which only comes with a mocked execCommand),
// no sysctl or systemd mutation may run under go test.
func TestSysctlHostApplyFailsClosedUnderTest(t *testing.T) {
	if sysctlHostApplyEnabled {
		t.Fatal("sysctlHostApplyEnabled must default to false under go test")
	}
	var calls atomic.Int32
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		calls.Add(1)
		return exec.Command("true")
	}

	w := uc8SysCfgAgent()
	if _, err := w.applySysctlParameters(map[string]interface{}{"net.ipv4.ip_forward": "1"}); err != errSysctlHostApplyDisabled {
		t.Fatalf("applySysctlParameters err = %v, want errSysctlHostApplyDisabled", err)
	}
	if err := w.makeSysctlPersistent(map[string]string{"net.ipv4.ip_forward": "1"}); err != errSysctlHostApplyDisabled {
		t.Fatalf("makeSysctlPersistent err = %v, want errSysctlHostApplyDisabled", err)
	}
	if err := ensureServiceFDLimits("1000"); err != errSysctlHostApplyDisabled {
		t.Fatalf("ensureServiceFDLimits err = %v, want errSysctlHostApplyDisabled", err)
	}
	applyPrlimitToRunningServices("1000")
	if n := calls.Load(); n != 0 {
		t.Fatalf("%d commands ran with host apply disabled", n)
	}
}

// A partially applied sysctl set is a success (the applied part is live and
// persisted) that carries the per-key failures in the format the UI parses.
func TestSystemConfigPartialApplyReportsFailedKeys(t *testing.T) {
	uc8SysCfgSafeFileOps(t)
	uc8SysCfgSetExec(t, func(name string, args []string) *exec.Cmd {
		if name == "/sbin/sysctl" && len(args) == 2 && args[0] == "-w" && strings.HasPrefix(args[1], "vm.swappiness=") {
			return exec.Command("sh", "-c", `echo 'sysctl: permission denied on key "vm.swappiness"'; exit 1`)
		}
		return uc8SysCfgOK()
	})

	w := uc8SysCfgAgent()
	desired := json.RawMessage(`{"sysctl":{"net.ipv4.ip_forward":"1","vm.swappiness":"10"}}`)
	if err := w.applyModuleConfig("system_config", desired, "pid-partial"); err != nil {
		t.Fatalf("partial apply must not be an error, got %v", err)
	}
	msg := uc8SysCfgDrain(t, w)
	if msg.Data["apply_status"] != "success" {
		t.Fatalf("apply_status = %v, want success", msg.Data["apply_status"])
	}
	errMsg, _ := msg.Data["error_message"].(string)
	if !strings.HasPrefix(errMsg, "failed to apply some parameters: vm.swappiness: ") {
		t.Fatalf("error_message = %q, want the failed key list", errMsg)
	}
	if strings.Contains(errMsg, "net.ipv4.ip_forward") {
		t.Fatalf("applied key reported as failed: %q", errMsg)
	}
}

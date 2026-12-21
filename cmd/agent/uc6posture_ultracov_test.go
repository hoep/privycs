package main

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// Helpers (all prefixed Uc6Posture to avoid collisions with other *_ultracov
// test files in package main).
// ---------------------------------------------------------------------------

// uc6PostureCmdOut returns a *exec.Cmd that prints s verbatim (exit 0). Using
// "%s" avoids printf format interpretation of the payload.
func uc6PostureCmdOut(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// uc6PostureCmdFail returns a *exec.Cmd that fails to start (non-ExitError), so
// classifyExecError maps it to "exec_error".
func uc6PostureCmdFail() *exec.Cmd { return exec.Command("/nonexistent/uc6posture/binary") }

// uc6PostureExpiredCtx returns a context whose deadline is already in the past,
// so ctx.Err() == context.DeadlineExceeded immediately. Used to exercise the
// "timeout" branches of exec-backed probes without waiting.
func uc6PostureExpiredCtx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Hour))
	t.Cleanup(cancel)
	return ctx
}

func uc6PostureNewCollector() *PostureCollector {
	return NewPostureCollector("uc6-agent", nil)
}

// uc6PostureSwapCtxExec swaps execCommandContext to always return the given cmd
// and restores it on cleanup. Process-global swap => callers must NOT run in
// parallel.
func uc6PostureSwapCtxExec(t *testing.T, factory func() *exec.Cmd) {
	t.Helper()
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(_ context.Context, _ string, _ ...string) *exec.Cmd {
		return factory()
	}
}

// ---------------------------------------------------------------------------
// Pure functions
// ---------------------------------------------------------------------------

func TestUc6PostureClassifyExecError(t *testing.T) {
	// Deadline exceeded wins even when err is nil.
	if got := classifyExecError(uc6PostureExpiredCtx(t), nil); got != "timeout" {
		t.Errorf("expired ctx: got %q want timeout", got)
	}
	// nil error, live ctx => empty.
	if got := classifyExecError(context.Background(), nil); got != "" {
		t.Errorf("nil err: got %q want empty", got)
	}
	// ExitError (non-zero exit) is a legitimate reading, not an error.
	exitErr := exec.Command("false").Run()
	if _, ok := exitErr.(*exec.ExitError); !ok {
		t.Fatalf("expected *exec.ExitError from `false`, got %T", exitErr)
	}
	if got := classifyExecError(context.Background(), exitErr); got != "" {
		t.Errorf("exit error: got %q want empty", got)
	}
	// A real exec failure (binary missing) => exec_error.
	startErr := exec.Command("/nonexistent/uc6posture/binary").Run()
	if got := classifyExecError(context.Background(), startErr); got != "exec_error" {
		t.Errorf("start error: got %q want exec_error", got)
	}
}

func TestUc6PostureParseAntivirusComposite(t *testing.T) {
	cases := []struct {
		in         string
		wantActive string
		wantName   string
	}{
		{"", "", ""},
		{"true|ClamAV", "true", "ClamAV"},
		{"false|none", "false", "none"},
		{"solo", "solo", ""},
		{"true|A, B", "true", "A, B"},
	}
	for _, c := range cases {
		a, n := parseAntivirusComposite(c.in)
		if a != c.wantActive || n != c.wantName {
			t.Errorf("parseAntivirusComposite(%q) = (%q,%q) want (%q,%q)", c.in, a, n, c.wantActive, c.wantName)
		}
	}
}

func TestUc6PostureDetectDistroFamily(t *testing.T) {
	fam := detectDistroFamily()
	switch fam {
	case "debian", "rhel", "suse", "alpine", "other":
	default:
		t.Errorf("detectDistroFamily returned unexpected value %q", fam)
	}
	// getDistroFamily caches and must agree with the direct call.
	c := uc6PostureNewCollector()
	if got := c.getDistroFamily(); got != fam {
		t.Errorf("getDistroFamily=%q direct=%q mismatch", got, fam)
	}
	// Second call hits the cached path.
	if got := c.getDistroFamily(); got != fam {
		t.Errorf("getDistroFamily cached=%q want %q", got, fam)
	}
}

// ---------------------------------------------------------------------------
// File-backed getters (read real /etc and /proc; assert non-empty contract)
// ---------------------------------------------------------------------------

func TestUc6PostureFileGetters(t *testing.T) {
	c := uc6PostureNewCollector()
	if c.getOSName() == "" {
		t.Error("getOSName returned empty")
	}
	if c.getOSVersion() == "" {
		t.Error("getOSVersion returned empty")
	}
	if c.getKernelVersion() == "" {
		t.Error("getKernelVersion returned empty")
	}
	if c.getUptime() == "" {
		t.Error("getUptime returned empty")
	}
	// getLoadAverage1 reads /proc/loadavg; must be >= 0 and not panic.
	if l := c.getLoadAverage1(); l < 0 {
		t.Errorf("getLoadAverage1 negative: %v", l)
	}
}

// ---------------------------------------------------------------------------
// Lifecycle: constructor, interval, stop, trigger
// ---------------------------------------------------------------------------

func TestUc6PostureLifecycle(t *testing.T) {
	c := uc6PostureNewCollector()
	if c.getInterval() != 5*time.Minute {
		t.Errorf("default interval = %v want 5m", c.getInterval())
	}
	c.UpdateInterval(30 * time.Second)
	if c.getInterval() != 30*time.Second {
		t.Errorf("after update interval = %v want 30s", c.getInterval())
	}
	// UpdateInterval again to exercise the non-blocking restartCh default case
	// (channel already has a pending value).
	c.UpdateInterval(45 * time.Second)
	if c.getInterval() != 45*time.Second {
		t.Errorf("after second update interval = %v want 45s", c.getInterval())
	}
	// Stop is idempotent.
	c.Stop()
	c.Stop()
}

func TestUc6PostureHandlePostureConfig(t *testing.T) {
	c := uc6PostureNewCollector()
	w := &WebSocketAgent{}
	w.postureCollector = c
	// Valid interval_seconds updates the collector interval.
	w.handlePostureConfig(GatewayMessage{Data: map[string]interface{}{"interval_seconds": float64(120)}})
	if c.getInterval() != 120*time.Second {
		t.Errorf("interval after config = %v want 120s", c.getInterval())
	}
	// Missing / wrong-typed field is a no-op (does not panic).
	w.handlePostureConfig(GatewayMessage{Data: map[string]interface{}{}})
	w.handlePostureConfig(GatewayMessage{Data: map[string]interface{}{"interval_seconds": "nope"}})
	if c.getInterval() != 120*time.Second {
		t.Errorf("interval must be unchanged, got %v", c.getInterval())
	}
}

// ---------------------------------------------------------------------------
// probeServiceActive (execCommandContext swap) — all branches
// ---------------------------------------------------------------------------

func TestUc6PostureProbeServiceActive(t *testing.T) {
	c := uc6PostureNewCollector()

	// active => true
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("active") })
	if r := c.probeServiceActive(context.Background(), "svc"); r.Value != "true" || r.Error != "" {
		t.Errorf("active: got %+v", r)
	}

	// inactive => false
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("inactive") })
	if r := c.probeServiceActive(context.Background(), "svc"); r.Value != "false" || r.Error != "" {
		t.Errorf("inactive: got %+v", r)
	}

	// failed => false
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("failed") })
	if r := c.probeServiceActive(context.Background(), "svc"); r.Value != "false" {
		t.Errorf("failed: got %+v", r)
	}

	// empty/no-error output => conservative false
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("") })
	if r := c.probeServiceActive(context.Background(), "svc"); r.Value != "false" {
		t.Errorf("empty: got %+v", r)
	}

	// exec failure with unexpected status => exec_error
	uc6PostureSwapCtxExec(t, uc6PostureCmdFail)
	if r := c.probeServiceActive(context.Background(), "svc"); r.Error != "exec_error" {
		t.Errorf("fail: got %+v want exec_error", r)
	}

	// deadline exceeded => timeout (cmd still runs, but expired ctx wins)
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("active") })
	if r := c.probeServiceActive(uc6PostureExpiredCtx(t), "svc"); r.Error != "timeout" {
		t.Errorf("timeout: got %+v want timeout", r)
	}
}

// ---------------------------------------------------------------------------
// Firewall probes (execCommandContext swap)
// ---------------------------------------------------------------------------

func TestUc6PostureFirewallProbes(t *testing.T) {
	c := uc6PostureNewCollector()
	fiveLines := "a\nb\nc\nd\ne"

	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut(fiveLines) })
	if r := c.probeFirewallEnabled(context.Background()); r.Value != "true" {
		t.Errorf("firewall enabled (5 lines): got %+v", r)
	}
	if r := c.probeFirewallRuleCount(context.Background()); r.Value != "5" {
		t.Errorf("firewall rule count: got %+v want 5", r)
	}

	// <= 3 lines => not configured
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("x\ny") })
	if r := c.probeFirewallEnabled(context.Background()); r.Value != "false" {
		t.Errorf("firewall enabled (2 lines): got %+v", r)
	}

	// exec failure => exec_error
	uc6PostureSwapCtxExec(t, uc6PostureCmdFail)
	if r := c.probeFirewallEnabled(context.Background()); r.Error != "exec_error" {
		t.Errorf("firewall enabled fail: got %+v", r)
	}
	if r := c.probeFirewallRuleCount(context.Background()); r.Error != "exec_error" {
		t.Errorf("firewall count fail: got %+v", r)
	}

	// timeout branch
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut(fiveLines) })
	if r := c.probeFirewallEnabled(uc6PostureExpiredCtx(t)); r.Error != "timeout" {
		t.Errorf("firewall enabled timeout: got %+v", r)
	}
	if r := c.probeFirewallRuleCount(uc6PostureExpiredCtx(t)); r.Error != "timeout" {
		t.Errorf("firewall count timeout: got %+v", r)
	}
}

func TestUc6PostureDiskEncryption(t *testing.T) {
	c := uc6PostureNewCollector()

	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("disk\npart\ncrypt\n") })
	if r := c.probeDiskEncryption(context.Background()); r.Value != "true" {
		t.Errorf("crypt present: got %+v", r)
	}

	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("disk\npart\n") })
	if r := c.probeDiskEncryption(context.Background()); r.Value != "false" {
		t.Errorf("no crypt: got %+v", r)
	}

	uc6PostureSwapCtxExec(t, uc6PostureCmdFail)
	if r := c.probeDiskEncryption(context.Background()); r.Error != "exec_error" {
		t.Errorf("disk enc fail: got %+v", r)
	}

	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("crypt") })
	if r := c.probeDiskEncryption(uc6PostureExpiredCtx(t)); r.Error != "timeout" {
		t.Errorf("disk enc timeout: got %+v", r)
	}
}

// ---------------------------------------------------------------------------
// Antivirus (composite over probeServiceActive)
// ---------------------------------------------------------------------------

func TestUc6PostureAntivirus(t *testing.T) {
	c := uc6PostureNewCollector()

	// All services active => composite "true|<names>"
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("active") })
	r := c.probeAntivirus(context.Background())
	if r.Error != "" {
		t.Errorf("av active error: %+v", r)
	}
	active, name := parseAntivirusComposite(r.Value)
	if active != "true" || name == "" {
		t.Errorf("av active composite: %q -> (%q,%q)", r.Value, active, name)
	}

	// All inactive => "false|none"
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("inactive") })
	r = c.probeAntivirus(context.Background())
	if a, n := parseAntivirusComposite(r.Value); a != "false" || n != "none" {
		t.Errorf("av inactive composite: %q -> (%q,%q)", r.Value, a, n)
	}

	// All exec failures => surfaced error
	uc6PostureSwapCtxExec(t, uc6PostureCmdFail)
	r = c.probeAntivirus(context.Background())
	if r.Error != "exec_error" {
		t.Errorf("av all-fail: got %+v want exec_error", r)
	}
}

// ---------------------------------------------------------------------------
// Auto-updates (chained probeServiceActive)
// ---------------------------------------------------------------------------

func TestUc6PostureAutoUpdatesEnabled(t *testing.T) {
	c := uc6PostureNewCollector()

	// unattended-upgrades active => true (first check short-circuits)
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("active") })
	if r := c.probeAutoUpdatesEnabled(context.Background()); r.Value != "true" {
		t.Errorf("auto-updates active: got %+v", r)
	}

	// both inactive => falls through to apt-daily.timer result "false"
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("inactive") })
	if r := c.probeAutoUpdatesEnabled(context.Background()); r.Value != "false" || r.Error != "" {
		t.Errorf("auto-updates inactive: got %+v", r)
	}

	// both error => exec_error
	uc6PostureSwapCtxExec(t, uc6PostureCmdFail)
	if r := c.probeAutoUpdatesEnabled(context.Background()); r.Error != "exec_error" {
		t.Errorf("auto-updates fail: got %+v", r)
	}
}

func TestUc6PostureAuditdEnabled(t *testing.T) {
	c := uc6PostureNewCollector()
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("active") })
	if r := c.probeAuditdEnabled(context.Background()); r.Value != "true" {
		t.Errorf("auditd active: got %+v", r)
	}
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("inactive") })
	if r := c.probeAuditdEnabled(context.Background()); r.Value != "false" {
		t.Errorf("auditd inactive: got %+v", r)
	}
}

// ---------------------------------------------------------------------------
// SSH root-login (execCommandContext swap)
// ---------------------------------------------------------------------------

func TestUc6PostureSSHRootLoginDisabled(t *testing.T) {
	c := uc6PostureNewCollector()

	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("port 22\npermitrootlogin no\n") })
	if r := c.probeSSHRootLoginDisabled(context.Background()); r.Value != "true" {
		t.Errorf("root login no: got %+v", r)
	}

	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("permitrootlogin prohibit-password") })
	if r := c.probeSSHRootLoginDisabled(context.Background()); r.Value != "true" {
		t.Errorf("root login prohibit-password: got %+v", r)
	}

	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("permitrootlogin yes") })
	if r := c.probeSSHRootLoginDisabled(context.Background()); r.Value != "false" {
		t.Errorf("root login yes: got %+v", r)
	}

	// Unparseable output (no permitrootlogin line) => exec_error
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("nothing useful here") })
	if r := c.probeSSHRootLoginDisabled(context.Background()); r.Error != "exec_error" {
		t.Errorf("root login unparseable: got %+v", r)
	}

	// exec failure => exec_error
	uc6PostureSwapCtxExec(t, uc6PostureCmdFail)
	if r := c.probeSSHRootLoginDisabled(context.Background()); r.Error != "exec_error" {
		t.Errorf("root login fail: got %+v", r)
	}

	// timeout
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("permitrootlogin no") })
	if r := c.probeSSHRootLoginDisabled(uc6PostureExpiredCtx(t)); r.Error != "timeout" {
		t.Errorf("root login timeout: got %+v", r)
	}
}

// ---------------------------------------------------------------------------
// SSH bouncer chain (probeServiceActive + os.Stat)
// ---------------------------------------------------------------------------

func TestUc6PostureSSHBouncerActive(t *testing.T) {
	c := uc6PostureNewCollector()

	// Bouncer inactive => false, no stat needed.
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("inactive") })
	if r := c.probeSSHBouncerActive(context.Background()); r.Value != "false" {
		t.Errorf("bouncer inactive: got %+v", r)
	}

	// Bouncer probe errors => error surfaced.
	uc6PostureSwapCtxExec(t, uc6PostureCmdFail)
	if r := c.probeSSHBouncerActive(context.Background()); r.Error != "exec_error" {
		t.Errorf("bouncer error: got %+v", r)
	}

	// Bouncer active but crowdsec config files absent on this host => false.
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("active") })
	r := c.probeSSHBouncerActive(context.Background())
	if r.Error != "" {
		t.Errorf("bouncer active unexpected error: %+v", r)
	}
	if r.Value != "true" && r.Value != "false" {
		t.Errorf("bouncer active: unexpected value %+v", r)
	}
}

// ---------------------------------------------------------------------------
// CrowdSec decision count (LookPath guard)
// ---------------------------------------------------------------------------

func TestUc6PostureCrowdSecDecisionCount(t *testing.T) {
	c := uc6PostureNewCollector()
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("[]") })
	r := c.probeCrowdSecDecisionCount(context.Background())
	if _, err := exec.LookPath("cscli"); err != nil {
		// cscli not installed => not_supported (typical CI/dev host)
		if r.Error != "not_supported" {
			t.Errorf("cscli missing: got %+v want not_supported", r)
		}
	} else {
		// Installed: swapped exec returns "[]" => "0"
		if r.Error != "" && r.Error != "timeout" {
			t.Errorf("cscli present unexpected: %+v", r)
		}
	}
}

// ---------------------------------------------------------------------------
// Direct-exec probes (not swappable): call for coverage; assert no-panic and a
// well-formed checkResult. Heavy ones use an expired ctx so they return via the
// timeout / dispatch path quickly.
// ---------------------------------------------------------------------------

func uc6PostureAssertResult(t *testing.T, label string, r checkResult) {
	t.Helper()
	if r.Value == "" && r.Error == "" {
		t.Errorf("%s: indeterminate result with no error (empty value + empty error)", label)
	}
}

func TestUc6PostureDirectExecProbes(t *testing.T) {
	c := uc6PostureNewCollector()
	ctx := context.Background()

	// probeCommandAvailable: an always-present binary and a bogus one.
	if r := c.probeCommandAvailable(ctx, "sh"); r.Value != "true" {
		t.Errorf("command available sh: got %+v want true", r)
	}
	if r := c.probeCommandAvailable(ctx, "uc6-definitely-not-a-real-binary"); r.Value != "false" {
		t.Errorf("command available bogus: got %+v want false", r)
	}

	// probeHostname: real hostname is instant and non-empty.
	if r := c.probeHostname(ctx); r.Error != "" || r.Value == "" {
		t.Errorf("hostname: got %+v", r)
	}

	// probeIPForwarding: reads /proc, must yield true/false.
	if r := c.probeIPForwarding(ctx); r.Value != "true" && r.Value != "false" {
		t.Errorf("ip forwarding: got %+v", r)
	}

	// probeDiskFreeRoot: real df, expect a numeric free-percent value.
	uc6PostureAssertResult(t, "disk free root", c.probeDiskFreeRoot(ctx))

	// probeMACMode / probeTimeSynced / probeRebootRequired / probeDaysSince /
	// probeSecurityUpdatesPending: call and assert well-formed. Heavy exec ones
	// get an expired ctx to hit the fast timeout/dispatch path.
	uc6PostureAssertResult(t, "mac mode", c.probeMACMode(ctx))
	uc6PostureAssertResult(t, "time synced", c.probeTimeSynced(uc6PostureExpiredCtx(t)))
	uc6PostureAssertResult(t, "reboot required", c.probeRebootRequired(ctx))
	uc6PostureAssertResult(t, "days since update", c.probeDaysSinceLastUpdate(ctx))
	uc6PostureAssertResult(t, "security updates", c.probeSecurityUpdatesPending(uc6PostureExpiredCtx(t)))
}

// ---------------------------------------------------------------------------
// Full aggregation: collectPosture with execCommandContext swapped to a fast,
// deterministic "inactive" so the systemctl/iptables-backed probes stay quick.
// ---------------------------------------------------------------------------

func TestUc6PostureCollectPosture(t *testing.T) {
	c := uc6PostureNewCollector()
	uc6PostureSwapCtxExec(t, func() *exec.Cmd { return uc6PostureCmdOut("inactive") })

	report := c.collectPosture()

	for _, key := range []string{
		"os_name", "os_version", "kernel_version", "uptime", "client_version",
		"hostname", "antivirus_active", "antivirus_name",
		"_errors", "_degraded", "_collection_duration_ms", "_load_average_1", "_load_factor",
	} {
		if _, ok := report[key]; !ok {
			t.Errorf("collectPosture report missing key %q", key)
		}
	}
	if _, ok := report["_errors"].(map[string]string); !ok {
		t.Errorf("_errors is not map[string]string: %T", report["_errors"])
	}
	if _, ok := report["_degraded"].(bool); !ok {
		t.Errorf("_degraded is not bool: %T", report["_degraded"])
	}
}

// ---------------------------------------------------------------------------
// handlePostureEnforcement: execCommand swap; exercise every action branch.
// ---------------------------------------------------------------------------

func TestUc6PostureHandleEnforcement(t *testing.T) {
	w := &WebSocketAgent{}

	// Success path (printf exits 0) for block/quarantine/none.
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// "-D" fails so "none" stops after the first attempt (it removes until
	// nothing is left).
	execCommand = func(_ string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "-D" {
			return exec.Command("false")
		}
		return uc6PostureCmdOut("ok")
	}

	for _, action := range []string{"block", "quarantine", "none", "unknown-action"} {
		w.handlePostureEnforcement(GatewayMessage{Data: map[string]interface{}{"action": action}})
	}

	// Failure path (non-zero exit) to hit the error-logging branches.
	execCommand = func(_ string, _ ...string) *exec.Cmd { return exec.Command("false") }
	for _, action := range []string{"block", "quarantine", "none"} {
		w.handlePostureEnforcement(GatewayMessage{Data: map[string]interface{}{"action": action}})
	}

	// Missing action key => default branch, no panic.
	w.handlePostureEnforcement(GatewayMessage{Data: map[string]interface{}{}})
}

// fakePostureIptables keeps a count of posture rules per binary+comment and
// answers -C/-I/-D like iptables does.
func fakePostureIptables(t *testing.T, rules map[string]int) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(bin string, args ...string) *exec.Cmd {
		key := bin + "|" + args[5]
		switch args[0] {
		case "-C":
			if rules[key] > 0 {
				return exec.Command("true")
			}
			return exec.Command("false")
		case "-I":
			rules[key]++
			return exec.Command("true")
		case "-D":
			if rules[key] > 0 {
				rules[key]--
				return exec.Command("true")
			}
			return exec.Command("false")
		}
		return exec.Command("false")
	}
}

// Repeated blocks keep exactly one rule; before, every enforcement inserted
// another, and lifting removed only one, so the site stayed blocked.
func TestPostureEnforcement_RepeatedBlockKeepsOneRule(t *testing.T) {
	rules := map[string]int{}
	fakePostureIptables(t, rules)
	w := &WebSocketAgent{}
	for i := 0; i < 5; i++ {
		w.handlePostureEnforcement(GatewayMessage{Data: map[string]interface{}{"action": "block"}})
	}
	if rules["iptables|privycs-posture-block"] != 1 || rules["ip6tables|privycs-posture-block"] != 1 {
		t.Fatalf("want one rule per family, got %v", rules)
	}
	w.handlePostureEnforcement(GatewayMessage{Data: map[string]interface{}{"action": "none"}})
	for k, n := range rules {
		if n != 0 {
			t.Errorf("%s: %d rule(s) left after lifting", k, n)
		}
	}
}

// Lifting removes rules stacked by older agents, including quarantine rules.
func TestPostureEnforcement_LiftRemovesStackedRules(t *testing.T) {
	rules := map[string]int{
		"iptables|privycs-posture-block":       6,
		"ip6tables|privycs-posture-block":      6,
		"iptables|privycs-posture-quarantine":  2,
		"ip6tables|privycs-posture-quarantine": 2,
	}
	fakePostureIptables(t, rules)
	(&WebSocketAgent{}).handlePostureEnforcement(GatewayMessage{Data: map[string]interface{}{"action": "none"}})
	for k, n := range rules {
		if n != 0 {
			t.Errorf("%s: %d rule(s) left after lifting", k, n)
		}
	}
}

// An old gateway's quarantine is applied as a block.
func TestPostureEnforcement_QuarantineAppliesBlock(t *testing.T) {
	rules := map[string]int{}
	fakePostureIptables(t, rules)
	(&WebSocketAgent{}).handlePostureEnforcement(GatewayMessage{Data: map[string]interface{}{"action": "quarantine"}})
	if rules["iptables|privycs-posture-block"] != 1 || rules["iptables|privycs-posture-quarantine"] != 0 {
		t.Fatalf("want a block rule and no quarantine rule, got %v", rules)
	}
}

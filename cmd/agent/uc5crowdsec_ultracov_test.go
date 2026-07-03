package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Test helpers (all prefixed Uc5Crowdsec to avoid collisions with the many
// other *_ultracov_test.go files in this package).
// ============================================================================

// uc5CrowdsecOK returns a *exec.Cmd whose Run()/Output()/CombinedOutput()
// succeeds (exit 0) and emits the given stdout byte-exact via printf.
func uc5CrowdsecOK(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// uc5CrowdsecFail returns a *exec.Cmd that exits non-zero so callers take their
// error branch.
func uc5CrowdsecFail() *exec.Cmd {
	return exec.Command("false")
}

// uc5CrowdsecSwapExec swaps the package-level execCommand var for the test and
// restores it via t.Cleanup. NEVER call t.Parallel in tests that use this.
func uc5CrowdsecSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc5CrowdsecSwapRead swaps readFileWithSudo and restores it via t.Cleanup.
func uc5CrowdsecSwapRead(t *testing.T, fn func(path string) ([]byte, error)) {
	t.Helper()
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = fn
}

// uc5CrowdsecSwapWrite swaps writeFileWithSudo and restores it via t.Cleanup.
func uc5CrowdsecSwapWrite(t *testing.T, fn func(path string, data []byte, perm os.FileMode) error) {
	t.Helper()
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = fn
}

// uc5CrowdsecAgent builds a WebSocketAgent with a non-nil config so the status /
// progress senders (which read w.config.AgentID directly) do not nil-panic. The
// send itself no-ops on the unauthenticated/nil-channel agent, exercising the
// error-log branch harmlessly.
func uc5CrowdsecAgent() *WebSocketAgent {
	return &WebSocketAgent{config: &GatewayClientConfig{AgentID: "uc5-agent"}}
}

// uc5CrowdsecReadOSRelease returns a readFileWithSudo stub yielding an
// os-release with the given ID= line.
func uc5CrowdsecReadOSRelease(id string) func(string) ([]byte, error) {
	return func(string) ([]byte, error) {
		return []byte("NAME=Test\nID=" + id + "\nVERSION_ID=1\n"), nil
	}
}

// ============================================================================
// Pure default / builder helpers
// ============================================================================

func TestUc5CrowdsecSetDefaults(t *testing.T) {
	if got := setDecisionTypeDefault(""); got != "ban" {
		t.Errorf("setDecisionTypeDefault(empty) = %q, want ban", got)
	}
	if got := setDecisionTypeDefault("captcha"); got != "captcha" {
		t.Errorf("setDecisionTypeDefault(captcha) = %q", got)
	}
	if got := setDurationDefault(""); got != "4h" {
		t.Errorf("setDurationDefault(empty) = %q, want 4h", got)
	}
	if got := setDurationDefault("2h"); got != "2h" {
		t.Errorf("setDurationDefault(2h) = %q", got)
	}
	if got := setReasonDefault(""); got != "Manual block via Privycs Gateway" {
		t.Errorf("setReasonDefault(empty) = %q", got)
	}
	if got := setReasonDefault("boom"); got != "boom" {
		t.Errorf("setReasonDefault(boom) = %q", got)
	}
	if got := setScenarioDefault(""); got != "manual/privycs" {
		t.Errorf("setScenarioDefault(empty) = %q", got)
	}
	if got := setScenarioDefault("s"); got != "s" {
		t.Errorf("setScenarioDefault(s) = %q", got)
	}
}

func TestUc5CrowdsecConvertPermanentDuration(t *testing.T) {
	ip := "1.2.3.4"
	if got := convertPermanentDuration("0", &ip, "ban", "r"); got != "876000h" {
		t.Errorf("permanent = %q, want 876000h", got)
	}
	if got := convertPermanentDuration("4h", &ip, "ban", "r"); got != "4h" {
		t.Errorf("non-permanent = %q, want 4h", got)
	}
}

func TestUc5CrowdsecBuildCscliCommand(t *testing.T) {
	// Single IP with scenario -> scenario prepended to --reason.
	ipArgs := buildCscliCommand("1.2.3.4", true, false, "ban", "4h", "abuse", "manual/privycs")
	joined := strings.Join(ipArgs, " ")
	if !strings.Contains(joined, "--ip 1.2.3.4") {
		t.Errorf("expected --ip flag, got %v", ipArgs)
	}
	if !strings.Contains(joined, "manual/privycs: abuse") {
		t.Errorf("expected combined reason, got %v", ipArgs)
	}

	// CIDR without scenario -> --range and raw reason.
	cidrArgs := buildCscliCommand("10.0.0.0/24", false, true, "ban", "4h", "abuse", "")
	cj := strings.Join(cidrArgs, " ")
	if !strings.Contains(cj, "--range 10.0.0.0/24") {
		t.Errorf("expected --range flag, got %v", cidrArgs)
	}
	if strings.Contains(cj, ": abuse") {
		t.Errorf("no scenario should not prepend colon, got %v", cidrArgs)
	}
}

func TestUc5CrowdsecBuildBlockCommand(t *testing.T) {
	// Valid single IP.
	args, err := buildBlockCommand("1.2.3.4", "ban", "4h", "reason", "manual/privycs")
	if err != nil {
		t.Fatalf("buildBlockCommand(ip) err = %v", err)
	}
	if len(args) == 0 || args[0] != "cscli" {
		t.Errorf("expected cscli command, got %v", args)
	}

	// Valid CIDR.
	if _, err := buildBlockCommand("10.0.0.0/8", "ban", "4h", "reason", ""); err != nil {
		t.Fatalf("buildBlockCommand(cidr) err = %v", err)
	}

	// Invalid IP/CIDR -> error.
	if _, err := buildBlockCommand("not-an-ip", "ban", "4h", "reason", ""); err == nil {
		t.Error("expected error for invalid IP/CIDR")
	}
}

func TestUc5CrowdsecParseAvailableVersionApt(t *testing.T) {
	out := "crowdsec:\n  Installed: 1.5.5\n  Candidate: 1:1.5.6-1\n  Version table:\n"
	if got := parseAvailableVersionFromApt(out); got != "1.5.6" {
		t.Errorf("apt version = %q, want 1.5.6", got)
	}
	if got := parseAvailableVersionFromApt("no candidate here"); got != "unknown" {
		t.Errorf("apt version(missing) = %q, want unknown", got)
	}
}

func TestUc5CrowdsecParseAvailableVersionYum(t *testing.T) {
	out := "Available Packages\ncrowdsec.x86_64    1.7.1-1    crowdsec\n"
	if got := parseAvailableVersionFromYum(out); got != "1.7.1" {
		t.Errorf("yum version = %q, want 1.7.1", got)
	}
	if got := parseAvailableVersionFromYum("nothing"); got != "unknown" {
		t.Errorf("yum version(missing) = %q, want unknown", got)
	}
}

// ============================================================================
// exec-driven small helpers
// ============================================================================

func TestUc5CrowdsecGetIPSetSize(t *testing.T) {
	out := "Name: crowdsec-blacklists\nType: hash:ip\nHeader: family inet\n" +
		"Size in memory: 200\nReferences: 1\nNumber of entries: 2\nMembers:\n" +
		"1.2.3.4 timeout 100\n2001:db8::1 timeout 50\n\n"
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK(out)
	})
	// "Members:" contains a colon so it also counts; two IP lines plus it = 3.
	if got := getIPSetSize("crowdsec-blacklists"); got != 3 {
		t.Errorf("getIPSetSize = %d, want 3", got)
	}

	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecFail()
	})
	if got := getIPSetSize("crowdsec-blacklists"); got != 0 {
		t.Errorf("getIPSetSize(err) = %d, want 0", got)
	}
}

func TestUc5CrowdsecGetServiceStatus(t *testing.T) {
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("active")
	})
	if !getCrowdSecServiceStatus() {
		t.Error("expected service running (exit 0)")
	}
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecFail()
	})
	if getCrowdSecServiceStatus() {
		t.Error("expected service not running (non-zero exit)")
	}
}

func TestUc5CrowdsecGetBouncerMode(t *testing.T) {
	// grep succeeds -> parsed mode from "mode: ipset".
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "grep" {
			return uc5CrowdsecOK("mode: ipset\n")
		}
		return uc5CrowdsecOK("")
	})
	if got := getCrowdSecBouncerMode(); got != "ipset" {
		t.Errorf("bouncer mode = %q, want ipset", got)
	}

	// grep fails everywhere and no ipset -> unknown (fallback exhausted).
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecFail()
	})
	if got := getCrowdSecBouncerMode(); got != "unknown" {
		t.Errorf("bouncer mode(fail) = %q, want unknown", got)
	}

	// grep config fails but ipset exists -> ipset via fallback.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "ipset" {
			return uc5CrowdsecOK("Members:\n")
		}
		return uc5CrowdsecFail()
	})
	if got := getCrowdSecBouncerMode(); got != "ipset" {
		t.Errorf("bouncer mode(ipset fallback) = %q, want ipset", got)
	}
}

func TestUc5CrowdsecGetVersion(t *testing.T) {
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("version: v1.7.1-debian-pragmatic-amd64-259d0f2e\n")
	})
	if got := getCrowdSecVersion(); got != "1.7.1" {
		t.Errorf("version = %q, want 1.7.1", got)
	}

	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecFail()
	})
	if got := getCrowdSecVersion(); got != "unknown" {
		t.Errorf("version(err) = %q, want unknown", got)
	}

	// Output without a version: line -> unknown.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("no version info here\n")
	})
	if got := getCrowdSecVersion(); got != "unknown" {
		t.Errorf("version(no line) = %q, want unknown", got)
	}
}

func TestUc5CrowdsecDetectDistribution(t *testing.T) {
	cases := map[string]string{
		"ubuntu":    "debian",
		"debian":    "debian",
		"rocky":     "rhel",
		"almalinux": "rhel",
		"arch":      "arch", // unknown passthrough
	}
	for id, want := range cases {
		uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease(id))
		if got := detectDistribution(); got != want {
			t.Errorf("detectDistribution(%s) = %q, want %q", id, got, want)
		}
	}

	// Read error -> unknown.
	uc5CrowdsecSwapRead(t, func(string) ([]byte, error) {
		return nil, os.ErrNotExist
	})
	if got := detectDistribution(); got != "unknown" {
		t.Errorf("detectDistribution(read err) = %q, want unknown", got)
	}

	// No ID line -> unknown.
	uc5CrowdsecSwapRead(t, func(string) ([]byte, error) {
		return []byte("NAME=Test\nVERSION_ID=1\n"), nil
	})
	if got := detectDistribution(); got != "unknown" {
		t.Errorf("detectDistribution(no ID) = %q, want unknown", got)
	}
}

// ============================================================================
// Block / Unblock
// ============================================================================

func TestUc5CrowdsecBlockIP(t *testing.T) {
	// Empty IP -> validation error, no exec needed.
	if r := uc5CrowdsecAgent().crowdsecBlockIP(map[string]interface{}{}); r.Success {
		t.Error("expected failure for missing ip_address")
	}

	// Not installed -> which fails.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecFail()
	})
	r := uc5CrowdsecAgent().crowdsecBlockIP(map[string]interface{}{"ip_address": "1.2.3.4"})
	if r.Success || !strings.Contains(r.Error, "not installed") {
		t.Errorf("expected not-installed error, got %+v", r)
	}

	// Installed + cscli succeeds -> success.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("Decision added")
	})
	r = uc5CrowdsecAgent().crowdsecBlockIP(map[string]interface{}{
		"ip_address": "1.2.3.4", "duration": "0", "scenario": "manual/privycs",
	})
	if !r.Success {
		t.Errorf("expected block success, got %+v", r)
	}

	// Installed but cscli command fails -> failure. which(ok), cscli(fail).
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "cscli" {
			return uc5CrowdsecFail()
		}
		return uc5CrowdsecOK("")
	})
	r = uc5CrowdsecAgent().crowdsecBlockIP(map[string]interface{}{"ip_address": "9.9.9.9"})
	if r.Success || !strings.Contains(r.Error, "cscli command failed") {
		t.Errorf("expected cscli failure, got %+v", r)
	}

	// Installed but invalid IP -> buildBlockCommand error.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("")
	})
	r = uc5CrowdsecAgent().crowdsecBlockIP(map[string]interface{}{"ip_address": "bogus"})
	if r.Success {
		t.Errorf("expected invalid-IP failure, got %+v", r)
	}
}

func TestUc5CrowdsecUnblockIP(t *testing.T) {
	// Empty IP.
	if r := uc5CrowdsecAgent().crowdsecUnblockIP(map[string]interface{}{}); r.Success {
		t.Error("expected failure for missing ip_address")
	}

	// Not installed.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecFail()
	})
	r := uc5CrowdsecAgent().crowdsecUnblockIP(map[string]interface{}{"ip_address": "1.2.3.4"})
	if r.Success || !strings.Contains(r.Error, "not installed") {
		t.Errorf("expected not-installed error, got %+v", r)
	}

	// Installed, cscli succeeds -> success.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("Decision deleted")
	})
	r = uc5CrowdsecAgent().crowdsecUnblockIP(map[string]interface{}{"ip_address": "1.2.3.4"})
	if !r.Success {
		t.Errorf("expected unblock success, got %+v", r)
	}

	// Installed, invalid IP -> validation error (which ok).
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("")
	})
	r = uc5CrowdsecAgent().crowdsecUnblockIP(map[string]interface{}{"ip_address": "bogus"})
	if r.Success || !strings.Contains(r.Error, "invalid IP address") {
		t.Errorf("expected invalid IP error, got %+v", r)
	}

	// Installed, cscli reports "no decision found" -> treated as success.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "cscli" {
			// exit non-zero but with the benign message on stdout.
			return exec.Command("sh", "-c", "echo no decision found; exit 1")
		}
		return uc5CrowdsecOK("")
	})
	r = uc5CrowdsecAgent().crowdsecUnblockIP(map[string]interface{}{"ip_address": "1.2.3.4"})
	if !r.Success {
		t.Errorf("expected success for 'no decision found', got %+v", r)
	}

	// Installed, cscli hard failure -> failure.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "cscli" {
			return uc5CrowdsecFail()
		}
		return uc5CrowdsecOK("")
	})
	r = uc5CrowdsecAgent().crowdsecUnblockIP(map[string]interface{}{"ip_address": "1.2.3.4"})
	if r.Success || !strings.Contains(r.Error, "cscli command failed") {
		t.Errorf("expected cscli failure, got %+v", r)
	}
}

// ============================================================================
// Service management
// ============================================================================

func TestUc5CrowdsecServiceLifecycleSuccess(t *testing.T) {
	// which(ok) => installed; systemctl(ok) => command + status ok.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("active")
	})
	a := uc5CrowdsecAgent()
	if r := a.crowdsecServiceStart(); !r.Success {
		t.Errorf("start success expected, got %+v", r)
	}
	if r := a.crowdsecServiceStop(); !r.Success {
		t.Errorf("stop success expected, got %+v", r)
	}
	if r := a.crowdsecServiceRestart(); !r.Success {
		t.Errorf("restart success expected, got %+v", r)
	}
	if r := a.crowdsecServiceEnable(); !r.Success {
		t.Errorf("enable success expected, got %+v", r)
	}
	if r := a.crowdsecServiceDisable(); !r.Success {
		t.Errorf("disable success expected, got %+v", r)
	}
}

func TestUc5CrowdsecServiceNotInstalled(t *testing.T) {
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecFail() // which fails everywhere
	})
	a := uc5CrowdsecAgent()
	for _, r := range []*CommandResult{
		a.crowdsecServiceStart(), a.crowdsecServiceStop(), a.crowdsecServiceRestart(),
		a.crowdsecServiceEnable(), a.crowdsecServiceDisable(),
	} {
		if r.Success || !strings.Contains(r.Error, "not installed") {
			t.Errorf("expected not-installed failure, got %+v", r)
		}
	}
}

func TestUc5CrowdsecServiceCommandError(t *testing.T) {
	// which(ok) => installed; systemctl(fail) => command error branch.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" {
			return uc5CrowdsecFail()
		}
		return uc5CrowdsecOK("")
	})
	a := uc5CrowdsecAgent()
	if r := a.crowdsecServiceStart(); r.Success {
		t.Errorf("start should fail on systemctl error, got %+v", r)
	}
	if r := a.crowdsecServiceEnable(); r.Success {
		t.Errorf("enable should fail on systemctl error, got %+v", r)
	}
}

func TestUc5CrowdsecHandleServiceControl(t *testing.T) {
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("active")
	})
	a := uc5CrowdsecAgent()
	for _, action := range []string{"start", "stop", "restart", "enable", "disable", "bogus"} {
		a.handleCrowdSecServiceControl(GatewayMessage{Data: map[string]interface{}{"action": action}})
	}
	// Missing / wrong-typed action -> early return, must not panic.
	a.handleCrowdSecServiceControl(GatewayMessage{Data: map[string]interface{}{}})
	a.handleCrowdSecServiceControl(GatewayMessage{Data: map[string]interface{}{"action": 123}})
}

func TestUc5CrowdsecStatusAndProgressSenders(t *testing.T) {
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("active")
	})
	a := uc5CrowdsecAgent()
	// Both send paths no-op on the nil-channel/unauthenticated agent; assert
	// they run without panic and touch getCrowdSecServiceStatus/BouncerMode.
	a.sendCrowdSecStatusUpdate("start")
	a.sendCrowdSecDeployProgress("check", 5, "checking", "in_progress")
}

// ============================================================================
// Install / configure helpers
// ============================================================================

func TestUc5CrowdsecInstallPackageDispatch(t *testing.T) {
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("")
	})
	uc5CrowdsecSwapWrite(t, func(string, []byte, os.FileMode) error { return nil })

	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("debian"))
	if err := installCrowdSecPackage(); err != nil {
		t.Errorf("installCrowdSecPackage(debian) err = %v", err)
	}

	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("rocky"))
	if err := installCrowdSecPackage(); err != nil {
		t.Errorf("installCrowdSecPackage(rhel) err = %v", err)
	}

	// Unsupported distro -> error.
	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("arch"))
	if err := installCrowdSecPackage(); err == nil {
		t.Error("expected error for unsupported distribution")
	}
}

func TestUc5CrowdsecInstallBouncer(t *testing.T) {
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("")
	})

	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("ubuntu"))
	if err := installCrowdSecBouncer(); err != nil {
		t.Errorf("installCrowdSecBouncer(debian) err = %v", err)
	}

	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("almalinux"))
	if err := installCrowdSecBouncer(); err != nil {
		t.Errorf("installCrowdSecBouncer(rhel) err = %v", err)
	}

	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("arch"))
	if err := installCrowdSecBouncer(); err == nil {
		t.Error("expected error for unsupported distribution")
	}
}

func TestUc5CrowdsecInstallBouncerError(t *testing.T) {
	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("debian"))
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecFail() // apt-get install bouncer fails
	})
	if err := installCrowdSecBouncer(); err == nil {
		t.Error("expected error when bouncer install fails")
	}
}

func TestUc5CrowdsecConfigureIPSetMode(t *testing.T) {
	// sed(ok) + grep(ok) -> nil.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "grep" {
			return uc5CrowdsecOK("mode: ipset\n")
		}
		return uc5CrowdsecOK("")
	})
	if err := configureCrowdSecIPSetMode(); err != nil {
		t.Errorf("configureCrowdSecIPSetMode err = %v", err)
	}

	// sed fails -> error.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecFail()
	})
	if err := configureCrowdSecIPSetMode(); err == nil {
		t.Error("expected error when sed fails")
	}
}

func TestUc5CrowdsecInstallRedHatWritesRepo(t *testing.T) {
	wrote := false
	uc5CrowdsecSwapWrite(t, func(path string, _ []byte, _ os.FileMode) error {
		if strings.Contains(path, "crowdsec.repo") {
			wrote = true
		}
		return nil
	})
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "rpm":
			return uc5CrowdsecOK("9")
		case "uname":
			return uc5CrowdsecOK("x86_64")
		default:
			return uc5CrowdsecOK("")
		}
	})
	if err := installCrowdSecRedHat(); err != nil {
		t.Errorf("installCrowdSecRedHat err = %v", err)
	}
	if !wrote {
		t.Error("expected repo file to be written")
	}
}

// ============================================================================
// Deploy / update
// ============================================================================

func TestUc5CrowdsecDeployAlreadyInstalled(t *testing.T) {
	// which(ok) => installed; bouncer is-active => "active" => already installed.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("active")
	})
	r := uc5CrowdsecAgent().crowdsecDeploy(map[string]interface{}{})
	if r.Success || !strings.Contains(r.Error, "already installed") {
		t.Errorf("expected already-installed failure, got %+v", r)
	}
}

func TestUc5CrowdsecDeployFullDebian(t *testing.T) {
	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("debian"))
	uc5CrowdsecSwapWrite(t, func(string, []byte, os.FileMode) error { return nil })
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "which" {
			return uc5CrowdsecFail() // not installed -> proceed
		}
		if name == "grep" {
			return uc5CrowdsecOK("mode: ipset\n")
		}
		return uc5CrowdsecOK("v1.7.1")
	})
	r := uc5CrowdsecAgent().crowdsecDeploy(map[string]interface{}{
		"configure_ipset": true,
		"start_service":   false, // avoid the 2s sleep + infra bootstrap
	})
	if !r.Success {
		t.Errorf("expected deploy success, got %+v", r)
	}
}

func TestUc5CrowdsecDeployPackageFailure(t *testing.T) {
	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("debian"))
	uc5CrowdsecSwapWrite(t, func(string, []byte, os.FileMode) error { return nil })
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "which" {
			return uc5CrowdsecFail() // not installed
		}
		if name == "apt-get" {
			return uc5CrowdsecFail() // package install fails
		}
		return uc5CrowdsecOK("")
	})
	r := uc5CrowdsecAgent().crowdsecDeploy(map[string]interface{}{})
	if r.Success || !strings.Contains(r.Error, "Failed to install CrowdSec package") {
		t.Errorf("expected package failure, got %+v", r)
	}
}

func TestUc5CrowdsecCheckUpdate(t *testing.T) {
	// Not installed.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecFail()
	})
	if r := uc5CrowdsecAgent().crowdsecCheckUpdate(map[string]interface{}{}); r.Success {
		t.Errorf("expected not-installed failure, got %+v", r)
	}

	// Debian: current 1.5.5, candidate 1.5.6 -> update available.
	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("debian"))
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "crowdsec":
			return uc5CrowdsecOK("version: v1.5.5-debian\n")
		case "apt-cache":
			return uc5CrowdsecOK("crowdsec:\n  Installed: 1.5.5\n  Candidate: 1.5.6-1\n")
		default:
			return uc5CrowdsecOK("") // which
		}
	})
	r := uc5CrowdsecAgent().crowdsecCheckUpdate(map[string]interface{}{})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if m["update_available"].(bool) != true {
		t.Errorf("expected update_available true, got %+v", m)
	}

	// RHEL branch.
	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("rocky"))
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "crowdsec":
			return uc5CrowdsecOK("version: v1.7.0-rhel\n")
		case "yum":
			return uc5CrowdsecOK("Available Packages\ncrowdsec.x86_64 1.7.1-1 crowdsec\n")
		default:
			return uc5CrowdsecOK("")
		}
	})
	if r := uc5CrowdsecAgent().crowdsecCheckUpdate(map[string]interface{}{}); !r.Success {
		t.Errorf("expected rhel success, got %+v", r)
	}

	// Unsupported distro.
	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("arch"))
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "crowdsec" {
			return uc5CrowdsecOK("version: v1.0.0\n")
		}
		return uc5CrowdsecOK("")
	})
	if r := uc5CrowdsecAgent().crowdsecCheckUpdate(map[string]interface{}{}); r.Success {
		t.Errorf("expected unsupported-distro failure, got %+v", r)
	}
}

func TestUc5CrowdsecPerformUpdate(t *testing.T) {
	// Not installed.
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecFail()
	})
	if r := uc5CrowdsecAgent().crowdsecPerformUpdate(map[string]interface{}{}); r.Success {
		t.Errorf("expected not-installed failure, got %+v", r)
	}

	// Debian success path.
	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("debian"))
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "crowdsec" {
			return uc5CrowdsecOK("version: v1.7.1\n")
		}
		return uc5CrowdsecOK("")
	})
	if r := uc5CrowdsecAgent().crowdsecPerformUpdate(map[string]interface{}{}); !r.Success {
		t.Errorf("expected debian update success, got %+v", r)
	}

	// RHEL success path.
	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("rocky"))
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "crowdsec" {
			return uc5CrowdsecOK("version: v1.7.1\n")
		}
		return uc5CrowdsecOK("")
	})
	if r := uc5CrowdsecAgent().crowdsecPerformUpdate(map[string]interface{}{}); !r.Success {
		t.Errorf("expected rhel update success, got %+v", r)
	}

	// Unsupported distro.
	uc5CrowdsecSwapRead(t, uc5CrowdsecReadOSRelease("arch"))
	uc5CrowdsecSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc5CrowdsecOK("")
	})
	if r := uc5CrowdsecAgent().crowdsecPerformUpdate(map[string]interface{}{}); r.Success {
		t.Errorf("expected unsupported-distro failure, got %+v", r)
	}
}

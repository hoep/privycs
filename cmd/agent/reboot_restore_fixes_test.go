package main

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

// execAppendOnce skips the append when -C finds the rule, and appends
// otherwise; the check uses the same argv with -A swapped for -C.
func TestExecAppendOnce(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	var calls []string
	exists := true
	execCommand = func(name string, args ...string) *exec.Cmd {
		calls = append(calls, name+" "+strings.Join(args, " "))
		for _, a := range args {
			if a == "-C" && !exists {
				return exec.Command("false")
			}
		}
		return exec.Command("true")
	}
	_ = execAppendOnce("ip", "netns", "exec", "ns1", "iptables", "-t", "nat", "-A", "POSTROUTING", "-o", "wg0", "-j", "MASQUERADE").Run()
	if len(calls) != 2 || !strings.Contains(calls[0], "-C POSTROUTING") || calls[1] != "true " {
		t.Fatalf("existing rule must only be checked: %q", calls)
	}
	calls, exists = nil, false
	_ = execAppendOnce("iptables", "-A", "FORWARD", "-i", "v0-1", "-j", "ACCEPT").Run()
	if len(calls) != 2 || !strings.HasPrefix(calls[1], "iptables -A FORWARD") {
		t.Fatalf("missing rule must be appended: %q", calls)
	}
}

func TestCrowdSecProgressiveDurationExpr(t *testing.T) {
	got := crowdsecProgressiveDurationExpr("168", 4)
	want := "Sprintf('%dh', int(min(168 * (4 ^ GetDecisionsCount(Alert.GetValue())), 596)))"
	if got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
}

func TestAutoUpdateAndBlocklistUnchanged(t *testing.T) {
	m := &suricataAutoUpdateManager{state: suricataAutoUpdateState{Enabled: false, Frequency: "1d", Hour: 3, Minute: 0}}
	if !m.unchanged(false, "1d", 3, 0) {
		t.Error("same disabled schedule must be unchanged")
	}
	if m.unchanged(true, "1d", 3, 0) || m.unchanged(false, "12h", 3, 0) {
		t.Error("a different schedule must count as changed")
	}
	m.state.Enabled = true
	if m.unchanged(true, "1d", 3, 0) {
		t.Error("enabled schedule without a running timer must be re-armed")
	}
	b := &dnsBlocklistManager{state: dnsBlocklistState{Enabled: false, Sources: "a", Frequency: "1d"}}
	if !b.unchanged(false, "a", "1d", "", "") || b.unchanged(false, "b", "1d", "", "") {
		t.Error("blocklist unchanged comparison wrong")
	}
}

func TestMigrateAgentSysctlFileNameGuarded(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		t.Fatalf("must not touch the host under test: %s %v", name, args)
		return nil
	}
	migrateAgentSysctlFileName() // sysctlHostApplyEnabled is false under go test
}

// Outside the boot window nothing is scheduled; the latest sync is recorded.
func TestScheduleBootNetworkAccessReapplyOutsideBootWindow(t *testing.T) {
	origUp := systemUptime
	t.Cleanup(func() { systemUptime = origUp })
	systemUptime = func() (time.Duration, error) { return 2 * time.Hour, nil }
	w := &WebSocketAgent{}
	rules := []NetworkAccessRuleAgent{{UserName: "u"}}
	w.scheduleBootNetworkAccessReapply(rules, []string{"10.8.0.0/24"})
	lastNetworkAccess.Lock()
	defer lastNetworkAccess.Unlock()
	if len(lastNetworkAccess.rules) != 1 || lastNetworkAccess.subnets[0] != "10.8.0.0/24" {
		t.Fatalf("latest sync not recorded: %+v", lastNetworkAccess.rules)
	}
}

// An iptables-mode bouncer is switched to ipset mode and gets the start
// drop-in; an ipset-mode host with the hand-installed drop-in is left alone.
func TestEnsureBouncerIPSetMode(t *testing.T) {
	origExec, origEnabled := execCommand, crowdsecBouncerSetupEnabled
	t.Cleanup(func() { execCommand, crowdsecBouncerSetupEnabled = origExec, origEnabled })
	crowdsecBouncerSetupEnabled = true

	run := func(ipsetMode, legacyDropIn bool) (bool, []string) {
		var calls []string
		execCommand = func(name string, args ...string) *exec.Cmd {
			c := name + " " + strings.Join(args, " ")
			calls = append(calls, c)
			switch {
			case strings.HasPrefix(c, "grep -q ^mode: ipset"):
				if !ipsetMode {
					return exec.Command("false")
				}
			case c == "test -f "+legacyBouncerDropIn:
				if !legacyDropIn {
					return exec.Command("false")
				}
			case c == "test -f "+privycsBouncerDropIn:
				return exec.Command("false")
			case name == "tee":
				return exec.Command("cat") // swallow the content, no host write
			}
			return exec.Command("true")
		}
		changed := ensureBouncerIPSetMode()
		return changed, calls
	}

	changed, calls := run(false, false)
	all := strings.Join(calls, "\n")
	if !changed || !strings.Contains(all, "sed -i s/^mode:.*/mode: ipset/") ||
		!strings.Contains(all, "tee "+privycsBouncerDropIn) || !strings.Contains(all, "systemctl daemon-reload") {
		t.Fatalf("iptables-mode host not converted:\n%s", all)
	}
	changed, calls = run(true, true)
	all = strings.Join(calls, "\n")
	if changed || strings.Contains(all, "sed -i") || strings.Contains(all, "tee ") {
		t.Fatalf("ipset-mode host with drop-in must stay untouched:\n%s", all)
	}
}

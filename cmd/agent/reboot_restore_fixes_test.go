package main

import (
	"os/exec"
	"strings"
	"testing"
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
	want := "Sprintf('%dh', int(min(168 * (4 ^ GetDecisionsCount(Alert.GetValue())), 8760)))"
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

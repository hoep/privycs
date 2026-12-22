package main

import (
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// Tests for the snapshot/restore of the Firewall page's chains
// (config_firewall.go). execCommand is faked: nothing reaches iptables.
// Process-global swap, so no t.Parallel.

type fwRestoreFake struct {
	mu    sync.Mutex
	calls [][]string
	// snapshot is what "-S <chain>" prints per PRIVYCS-USER chain.
	snapshot map[string]string
	// fail reports whether a call must exit non-zero.
	fail func(argv []string) bool
}

func (f *fwRestoreFake) install(t *testing.T) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		argv := append([]string{name}, args...)
		f.mu.Lock()
		f.calls = append(f.calls, argv)
		f.mu.Unlock()
		if len(args) == 2 && args[0] == "-S" {
			if out, ok := f.snapshot[args[1]]; ok {
				return exec.Command("printf", "%s", out) // #nosec G204 -- test fake, fixed program
			}
			return exec.Command("true")
		}
		if f.fail != nil && f.fail(argv) {
			return exec.Command("false")
		}
		return exec.Command("true")
	}
}

func (f *fwRestoreFake) callsFrom(start int) [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([][]string(nil), f.calls[start:]...)
}

func fwRestoreContains(calls [][]string, want []string) bool {
	for _, c := range calls {
		if reflect.DeepEqual(c, want) {
			return true
		}
	}
	return false
}

const fwRestoreRuleLine = `-A PRIVYCS-USER-INPUT -s 10.0.0.0/8 -p tcp -m comment --comment "my rule" -j ACCEPT`

var fwRestoreRuleArgv = []string{"iptables", "-A", "PRIVYCS-USER-INPUT", "-s", "10.0.0.0/8", "-p", "tcp", "-m", "comment", "--comment", "my rule", "-j", "ACCEPT"}

func TestFwRestore_unquoteIptablesArg(t *testing.T) {
	cases := map[string]string{
		`"my rule"`: "my rule",
		`""`:        "",
		`"`:         `"`,
		`plain`:     "plain",
		`"half`:     `"half`,
		`half"`:     `half"`,
	}
	for in, want := range cases {
		if got := unquoteIptablesArg(in); got != want {
			t.Errorf("unquoteIptablesArg(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFwRestore_snapshotKeepsOnlyAppendLines(t *testing.T) {
	f := &fwRestoreFake{snapshot: map[string]string{
		"PRIVYCS-USER-INPUT":   "-N PRIVYCS-USER-INPUT\n" + fwRestoreRuleLine + "\n",
		"PRIVYCS-USER-FORWARD": "-N PRIVYCS-USER-FORWARD\n",
		// OUTPUT: no entry -> "true" with no output (chain empty)
	}}
	f.install(t)

	snap := snapshotUserChains("iptables")
	if got := snap["PRIVYCS-USER-INPUT"]; !reflect.DeepEqual(got, []string{fwRestoreRuleLine}) {
		t.Fatalf("INPUT snapshot = %#v", got)
	}
	if len(snap["PRIVYCS-USER-FORWARD"]) != 0 || len(snap["PRIVYCS-USER-OUTPUT"]) != 0 {
		t.Fatalf("expected no rules for FORWARD/OUTPUT, got %#v", snap)
	}
}

func TestFwRestore_snapshotSkipsMissingChain(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// "-S" on a chain that does not exist exits non-zero.
	execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command("false") }
	if snap := snapshotUserChains("iptables"); len(snap) != 0 {
		t.Fatalf("expected empty snapshot, got %#v", snap)
	}
}

func TestFwRestore_restoreFlushesAndReAdds(t *testing.T) {
	f := &fwRestoreFake{}
	f.install(t)
	snap := map[string][]string{"PRIVYCS-USER-INPUT": {fwRestoreRuleLine}}

	if err := restoreUserChains("ip6tables", snap); err != nil {
		t.Fatalf("restore: %v", err)
	}
	calls := f.callsFrom(0)
	for _, uc := range []string{"PRIVYCS-USER-INPUT", "PRIVYCS-USER-FORWARD", "PRIVYCS-USER-OUTPUT"} {
		if !fwRestoreContains(calls, []string{"ip6tables", "-F", uc}) {
			t.Errorf("chain %s not flushed; calls=%v", uc, calls)
		}
	}
	want := append([]string{"ip6tables"}, fwRestoreRuleArgv[1:]...)
	if !fwRestoreContains(calls, want) {
		t.Fatalf("rule not re-added with unquoted comment; calls=%v", calls)
	}
	for _, c := range calls {
		for _, a := range c {
			if strings.Contains(a, `"`) {
				t.Fatalf("quote reached iptables: %v", c)
			}
		}
	}
}

func TestFwRestore_restoreReportsFailures(t *testing.T) {
	f := &fwRestoreFake{fail: func(argv []string) bool {
		return len(argv) > 1 && argv[1] == "-A"
	}}
	f.install(t)
	err := restoreUserChains("iptables", map[string][]string{"PRIVYCS-USER-INPUT": {fwRestoreRuleLine}})
	if err == nil || !strings.Contains(err.Error(), fwRestoreRuleLine) {
		t.Fatalf("expected the failed line in the error, got %v", err)
	}
}

func TestFwRestore_replaceRestoresOnFailedRule(t *testing.T) {
	f := &fwRestoreFake{
		snapshot: map[string]string{"PRIVYCS-USER-INPUT": "-N PRIVYCS-USER-INPUT\n" + fwRestoreRuleLine + "\n"},
		fail: func(argv []string) bool {
			// The new rule (and its legacy -D clean-up) fails.
			for _, a := range argv {
				if a == "10.99.0.0/16" {
					return true
				}
			}
			return false
		},
	}
	f.install(t)

	w := &WebSocketAgent{}
	applied, err := w.replaceIptablesRules("iptables", []IptablesRule{
		{Chain: "INPUT", Source: "10.99.0.0/16", Action: "accept", Comment: "new rule"},
	})
	if err == nil || !strings.Contains(err.Error(), "the previous rules were restored") {
		t.Fatalf("expected restored error, got %v", err)
	}
	if applied != nil {
		t.Fatalf("applied must be nil after a restore, got %v", applied)
	}

	// Find the failed new rule, then the restore must re-add the snapshot.
	calls := f.callsFrom(0)
	failedAt := -1
	for i, c := range calls {
		if len(c) > 4 && c[1] == "-A" && c[2] == "PRIVYCS-USER-INPUT" && c[3] == "-s" && c[4] == "10.99.0.0/16" {
			failedAt = i
		}
	}
	if failedAt < 0 {
		t.Fatalf("new rule never attempted; calls=%v", calls)
	}
	after := calls[failedAt+1:]
	if !fwRestoreContains(after, []string{"iptables", "-F", "PRIVYCS-USER-INPUT"}) {
		t.Fatalf("restore did not flush the chain; calls after failure=%v", after)
	}
	if !fwRestoreContains(after, fwRestoreRuleArgv) {
		t.Fatalf("restore did not re-add the snapshot rule; calls after failure=%v", after)
	}
}

// A failure while preparing the chains (the jump insert) must restore the
// chains already flushed in that loop.
func TestFwRestore_replaceRestoresOnFailedPrepare(t *testing.T) {
	failedOnce := false
	f := &fwRestoreFake{
		snapshot: map[string]string{"PRIVYCS-USER-INPUT": "-N PRIVYCS-USER-INPUT\n" + fwRestoreRuleLine + "\n"},
		fail: func(argv []string) bool {
			if !failedOnce && len(argv) > 1 && argv[1] == "-I" {
				failedOnce = true
				return true
			}
			return false
		},
	}
	f.install(t)

	w := &WebSocketAgent{}
	_, err := w.replaceIptablesRules("iptables", nil)
	if err == nil || !strings.Contains(err.Error(), "the previous rules were restored") {
		t.Fatalf("expected restored error, got %v", err)
	}
	if !fwRestoreContains(f.callsFrom(0), fwRestoreRuleArgv) {
		t.Fatalf("snapshot rule not re-added; calls=%v", f.callsFrom(0))
	}
}

package main

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// recordIPCommands replaces execCommand with a recorder that succeeds and
// returns every `ip ...` invocation as one joined string.
func recordIPCommands(t *testing.T) *[]string {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	calls := []string{}
	execCommand = func(name string, args ...string) *exec.Cmd {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return exec.Command("true")
	}
	return &calls
}

func TestParseIPRuleTokens_OwnerProto(t *testing.T) {
	if r := parseIPRuleTokens("from 198.51.100.0/24 lookup 100 proto 201"); !r.Owned || r.Action != "lookup" {
		t.Errorf("tagged rule: %+v", r)
	}
	for _, line := range []string{"from all lookup 220", "from all lookup main proto kernel", "from all lookup 100 proto 2010"} {
		if parseIPRuleTokens(line).Owned {
			t.Errorf("%q must not count as owned", line)
		}
	}
}

func TestReconcileIPRules_AddsWithOwnerTag(t *testing.T) {
	calls := recordIPCommands(t)
	w := Uc9IpRulesNewAgent()
	desired := []AgentIPRule{{RuleName: "r", Priority: 31999, Action: "lookup", TableID: Uc9IpRulesInt(100), FromCIDR: "198.51.100.0/24"}}
	applied, removed, errs := w.reconcileIPRules(desired, nil)
	want := []string{"ip rule add from 198.51.100.0/24 pref 31999 lookup 100 protocol 201"}
	if applied != 1 || removed != 0 || len(errs) != 0 || !reflect.DeepEqual(*calls, want) {
		t.Errorf("applied=%d removed=%d errs=%v calls=%v", applied, removed, errs, *calls)
	}
}

// Delete, disable and a priority change all leave our tagged rule without a
// desired counterpart; it must be removed, and only with the tag.
func TestReconcileIPRules_RemovesOwnedRuleNoLongerDesired(t *testing.T) {
	calls := recordIPCommands(t)
	w := Uc9IpRulesNewAgent()
	current := []kernelIPRule{
		{Priority: 31999, Action: "lookup", TableID: Uc9IpRulesInt(100), FromCIDR: "198.51.100.0/24", Owned: true},
	}
	desired := []AgentIPRule{{RuleName: "moved", Priority: 31998, Action: "lookup", TableID: Uc9IpRulesInt(100), FromCIDR: "198.51.100.0/24"}}
	applied, removed, errs := w.reconcileIPRules(desired, current)
	want := []string{
		"ip rule del from 198.51.100.0/24 pref 31999 lookup 100 protocol 201",
		"ip rule add from 198.51.100.0/24 pref 31998 lookup 100 protocol 201",
	}
	if applied != 1 || removed != 1 || len(errs) != 0 || !reflect.DeepEqual(*calls, want) {
		t.Errorf("applied=%d removed=%d errs=%v calls=%v", applied, removed, errs, *calls)
	}

	*calls = nil
	if _, removed, _ := w.reconcileIPRules(nil, current); removed != 1 || len(*calls) != 1 {
		t.Errorf("empty desired set must remove the owned rule: removed=%d calls=%v", removed, *calls)
	}
}

// Rules of other subsystems (untagged) are never removed for being absent,
// and a non-matching untagged rule at the same priority is left alone.
func TestReconcileIPRules_NeverRemovesUntaggedRules(t *testing.T) {
	calls := recordIPCommands(t)
	w := Uc9IpRulesNewAgent()
	current := []kernelIPRule{
		{Priority: 100, Action: "lookup", TableID: Uc9IpRulesInt(100), FromCIDR: "10.8.0.0/24"},
		{Priority: 750, Action: "lookup", TableID: Uc9IpRulesInt(200), Fwmark: Uc9IpRulesInt64(0x10)},
	}
	if _, removed, _ := w.reconcileIPRules(nil, current); removed != 0 || len(*calls) != 0 {
		t.Fatalf("untagged rules touched: removed=%d calls=%v", removed, *calls)
	}
	desired := []AgentIPRule{{RuleName: "same-slot", Priority: 750, Action: "blackhole", ToCIDR: "203.0.113.0/24"}}
	w.reconcileIPRules(desired, current)
	for _, c := range *calls {
		if strings.Contains(c, " del ") {
			t.Errorf("foreign rule at the same priority deleted: %v", *calls)
		}
	}
}

// A rule added before the tag existed is adopted: replaced by its tagged form.
func TestReconcileIPRules_AdoptsLegacyExactMatch(t *testing.T) {
	calls := recordIPCommands(t)
	w := Uc9IpRulesNewAgent()
	current := []kernelIPRule{{Priority: 2000, Action: "blackhole", ToCIDR: "203.0.113.0/24"}}
	desired := []AgentIPRule{{RuleName: "old", Priority: 2000, Action: "blackhole", ToCIDR: "203.0.113.0/24"}}
	applied, removed, errs := w.reconcileIPRules(desired, current)
	want := []string{
		"ip rule del to 203.0.113.0/24 pref 2000 blackhole",
		"ip rule add to 203.0.113.0/24 pref 2000 blackhole protocol 201",
	}
	if applied != 1 || removed != 0 || len(errs) != 0 || !reflect.DeepEqual(*calls, want) {
		t.Errorf("applied=%d removed=%d errs=%v calls=%v", applied, removed, errs, *calls)
	}
}

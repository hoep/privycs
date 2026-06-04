package services

import (
	"strings"
	"testing"
)

// Builder tests migrated from cmd/gateway/firewall_rule_generator_test.go when
// the pure FirewallRule builders moved here. Contract pins preserved verbatim.

// CONTRACT PIN: full-access rule is a single FORWARD ACCEPT, no
// port/protocol restrictions. The comment field carries
// "type:full" so audit tooling can identify the source.
func TestGenerateFullAccessRule(t *testing.T) {
	t.Parallel()
	r := GenerateFullAccessRule("10.0.0.1", "192.168.1.0/24", "alice", "office", 100)
	if r.Chain != "FORWARD" {
		t.Errorf("Chain: got %q", r.Chain)
	}
	if r.Action != "ACCEPT" {
		t.Errorf("Action: got %q", r.Action)
	}
	if !strings.Contains(r.Comment, "type:full") {
		t.Errorf("Comment must carry 'type:full', got %q", r.Comment)
	}
}

// CONTRACT PIN: SSH-only emits exactly 2 rules in the order [allow, deny].
// Reversing would silently let all traffic through.
func TestGenerateSSHOnlyRules_OrderAndCount(t *testing.T) {
	t.Parallel()
	rs := GenerateSSHOnlyRules("10.0.0.1", "192.168.1.0/24", "alice", "office", 100)
	if len(rs) != 2 {
		t.Fatalf("want 2 rules, got %d", len(rs))
	}
	if rs[0].Action != "ACCEPT" || rs[0].DestinationPort != 22 {
		t.Errorf("rule 0 should be ACCEPT/22, got %+v", rs[0])
	}
	if rs[1].Action != "DROP" {
		t.Errorf("rule 1 should be DROP, got %+v", rs[1])
	}
	if rs[1].Priority != rs[0].Priority+1 {
		t.Errorf("deny rule priority must be parent+1")
	}
}

// CONTRACT PIN: web-only emits 3 rules: ACCEPT 80, ACCEPT 443, DROP rest.
// Order matters because iptables stops at the first match.
func TestGenerateWebOnlyRules_OrderAndCount(t *testing.T) {
	t.Parallel()
	rs := GenerateWebOnlyRules("10.0.0.1", "192.168.1.0/24", "alice", "office", 100)
	if len(rs) != 3 {
		t.Fatalf("want 3 rules, got %d", len(rs))
	}
	if rs[0].DestinationPort != 80 {
		t.Errorf("rule 0 should be port 80, got %d", rs[0].DestinationPort)
	}
	if rs[1].DestinationPort != 443 {
		t.Errorf("rule 1 should be port 443, got %d", rs[1].DestinationPort)
	}
	if rs[2].Action != "DROP" {
		t.Errorf("rule 2 should be DROP, got %+v", rs[2])
	}
}

func TestGenerateRDPOnlyRules_OrderAndCount(t *testing.T) {
	t.Parallel()
	rs := GenerateRDPOnlyRules("10.0.0.1", "192.168.1.0/24", "alice", "office", 100)
	if len(rs) != 2 {
		t.Fatalf("want 2 rules, got %d", len(rs))
	}
	if rs[0].DestinationPort != 3389 {
		t.Errorf("rule 0 should be port 3389, got %d", rs[0].DestinationPort)
	}
}

// CONTRACT PIN: defaults protocols=tcp when empty. Without the
// default the cross-product would yield zero rules, silently
// allowing all traffic through the lack of explicit denies.
func TestGenerateCustomRules_DefaultProtocolTCP(t *testing.T) {
	t.Parallel()
	rs := GenerateCustomRules("10.0.0.1", "192.168.1.0/24",
		nil /* no protocols */, []int{443}, "alice", "office", 100)
	for _, r := range rs {
		if r.Protocol != "tcp" && r.Action == "ACCEPT" {
			t.Errorf("default protocol should be tcp, got %q", r.Protocol)
		}
	}
}

// CONTRACT PIN: default deny rule has priority 9999 -- the lowest
// (last evaluated). A higher-priority deny would short-circuit
// the user's other allow rules.
func TestGenerateDefaultDenyRule_LowestPriority(t *testing.T) {
	t.Parallel()
	r := GenerateDefaultDenyRule("10.0.0.1", "alice")
	if r.Action != "DROP" {
		t.Errorf("Action: got %q", r.Action)
	}
	if r.Priority != 9999 {
		t.Errorf("Priority must be 9999 (lowest), got %d", r.Priority)
	}
	if r.DestinationCIDR != "0.0.0.0/0" {
		t.Errorf("DestinationCIDR: got %q", r.DestinationCIDR)
	}
}

// CONTRACT PIN: duplicate rules (same chain/src/dst/proto/port/action)
// collapse to one. The lower-priority-number (= higher priority)
// wins. Pin both the dedup and the priority-tiebreak.
func TestOptimizeRules_DedupKeepsLowerPriorityNumber(t *testing.T) {
	t.Parallel()
	rs := []FirewallRule{
		{Chain: "FORWARD", SourceIP: "10.0.0.1", DestinationCIDR: "0.0.0.0/0", Protocol: "tcp", DestinationPort: 22, Action: "ACCEPT", Priority: 500},
		{Chain: "FORWARD", SourceIP: "10.0.0.1", DestinationCIDR: "0.0.0.0/0", Protocol: "tcp", DestinationPort: 22, Action: "ACCEPT", Priority: 100}, // higher priority
		{Chain: "FORWARD", SourceIP: "10.0.0.1", DestinationCIDR: "0.0.0.0/0", Protocol: "tcp", DestinationPort: 22, Action: "ACCEPT", Priority: 900},
	}
	got := OptimizeRules(rs)
	if len(got) != 1 {
		t.Fatalf("want 1 deduped rule, got %d", len(got))
	}
	if got[0].Priority != 100 {
		t.Errorf("kept priority: got %d want 100 (lowest number)", got[0].Priority)
	}
}

func TestOptimizeRules_SortByPriority(t *testing.T) {
	t.Parallel()
	rs := []FirewallRule{
		{Chain: "FORWARD", SourceIP: "10.0.0.1", DestinationCIDR: "1.0.0.0/8", Action: "ACCEPT", Priority: 500},
		{Chain: "FORWARD", SourceIP: "10.0.0.1", DestinationCIDR: "2.0.0.0/8", Action: "ACCEPT", Priority: 100},
		{Chain: "FORWARD", SourceIP: "10.0.0.1", DestinationCIDR: "3.0.0.0/8", Action: "ACCEPT", Priority: 300},
	}
	got := OptimizeRules(rs)
	if got[0].Priority != 100 || got[1].Priority != 300 || got[2].Priority != 500 {
		t.Errorf("sort wrong: %+v", []int{got[0].Priority, got[1].Priority, got[2].Priority})
	}
}

// CONTRACT PIN: the restore-format MUST contain *filter, the
// chain declaration, the link to FORWARD, and COMMIT. iptables-
// restore aborts the whole apply if any of these is missing.
func TestGenerateIPTablesRestoreFormat_StructuralElements(t *testing.T) {
	t.Parallel()
	got := GenerateIPTablesRestoreFormat("user-1", []FirewallRule{})

	for _, want := range []string{
		"*filter\n",
		":PRIVYCS_USER_user_1 - [0:0]\n",
		"-A FORWARD -j PRIVYCS_USER_user_1\n",
		"COMMIT\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in output:\n%s", want, got)
		}
	}
}

// CONTRACT PIN: "iptables -A FORWARD" is replaced with "-A <chain>".
// This is what bridges the human-readable rule template to the
// iptables-restore wire format.
func TestConvertToRestoreFormat(t *testing.T) {
	t.Parallel()
	got := convertToRestoreFormat(FirewallRule{
		RuleContent: "iptables -A FORWARD -s 10.0.0.1 -j DROP",
	}, "MYCHAIN")
	if got != "-A MYCHAIN -s 10.0.0.1 -j DROP" {
		t.Errorf("got %q", got)
	}
}

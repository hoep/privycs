package main

// Coverage tests for firewall_service.go (Phase F-127).
//
// Covers:
//   NewFirewallService              -- trivial constructor + default mode
//   NewFirewallRulesCacheRepository -- trivial constructor
//   ruleToIPTablesArgs              -- pure rule -> argv translator
//
// ruleToIPTablesArgs is the pure half of the firewall service: it
// produces the iptables argv slice that the exec layer hands to the
// kernel. Pin this contract densely because a malformed argv either
// silently drops rules or worse, opens unintended traffic paths.

import (
	"reflect"
	"testing"

	"github.com/hoep/privycs/internal/gateway/services"
)

// ============================================================================
// Constructors
// ============================================================================

// CONTRACT PIN: default mode MUST be "iptables", not "nftables" or
// empty. Several downstream branches read this field and would
// behave wrongly with the wrong default.
func TestNewFirewallService_DefaultsToIPTablesMode(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	if s == nil {
		t.Fatal("svc must not be nil")
	}
	if s.mode != "iptables" {
		t.Errorf("default mode: got %q want iptables", s.mode)
	}
}

func TestNewFirewallService_DependenciesStoredByReference(t *testing.T) {
	t.Parallel()
	rg := &FirewallRuleGenerator{}
	cache := &FirewallRulesCacheRepository{}
	s := NewFirewallService(nil, rg, cache)
	if s.ruleGenerator != rg {
		t.Error("ruleGenerator dependency lost")
	}
	if s.firewallCacheRepo != cache {
		t.Error("firewallCacheRepo dependency lost")
	}
}

func TestNewFirewallRulesCacheRepository_Constructor(t *testing.T) {
	t.Parallel()
	r := NewFirewallRulesCacheRepository(nil)
	if r == nil {
		t.Fatal("repo must not be nil")
	}
}

// ============================================================================
// ruleToIPTablesArgs -- pure translator
// ============================================================================

// CONTRACT PIN: a minimal accept-everything rule produces just
// ["-A", chain, "-j", action]. Any extra args here would silently
// narrow the rule's match.
func TestRuleToIPTablesArgs_MinimalAcceptEverything(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("USER_alice", services.FirewallRule{
		Action: "ACCEPT",
	})
	want := []string{"-A", "USER_alice", "-j", "ACCEPT"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

// CONTRACT PIN: 0.0.0.0/0 in DestinationCIDR is interpreted as
// "any destination" and MUST be elided from the argv. Otherwise
// iptables happily matches it, but it's redundant noise that bloats
// the chain and slows hot-path packet inspection.
func TestRuleToIPTablesArgs_OmitsAnyDestinationCIDR(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("c", services.FirewallRule{
		DestinationCIDR: "0.0.0.0/0",
		Action:          "DROP",
	})
	for _, a := range got {
		if a == "-d" {
			t.Errorf("0.0.0.0/0 should be elided, but argv contains -d: %v", got)
		}
	}
}

// CONTRACT PIN: a destination port without a protocol MUST NOT be
// emitted (iptables requires -p before --dport). Otherwise the rule
// would be rejected by iptables-restore and the chain would be
// left in an inconsistent state mid-sync.
func TestRuleToIPTablesArgs_PortWithoutProtocolNotEmitted(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("c", services.FirewallRule{
		DestinationPort: 443,
		Action:          "ACCEPT",
	})
	for _, a := range got {
		if a == "--dport" {
			t.Errorf("port without protocol should not be emitted: %v", got)
		}
	}
}

// CONTRACT PIN: protocol "all" is the magic value meaning "no -p
// arg". This matches iptables semantics where -p all is the default.
func TestRuleToIPTablesArgs_AllProtocolElided(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("c", services.FirewallRule{
		Protocol: "all",
		Action:   "ACCEPT",
	})
	for _, a := range got {
		if a == "-p" {
			t.Errorf("Protocol=all should be elided, got argv: %v", got)
		}
	}
}

// Happy path: full rule with all optional fields populated.
func TestRuleToIPTablesArgs_FullRule(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("USER_bob", services.FirewallRule{
		SourceIP:        "10.0.0.42",
		DestinationCIDR: "192.168.1.0/24",
		Protocol:        "tcp",
		DestinationPort: 443,
		Action:          "ACCEPT",
		Comment:         "user-bob-https",
	})
	want := []string{
		"-A", "USER_bob",
		"-s", "10.0.0.42",
		"-d", "192.168.1.0/24",
		"-p", "tcp",
		"--dport", "443",
		"-j", "ACCEPT",
		"-m", "comment", "--comment", "user-bob-https",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got: %v\nwant: %v", got, want)
	}
}

// CONTRACT PIN: an empty Comment must NOT emit `-m comment` at all.
// Otherwise iptables would reject the unmatched `--comment ""`.
func TestRuleToIPTablesArgs_EmptyCommentNoCommentArgs(t *testing.T) {
	t.Parallel()
	s := NewFirewallService(nil, nil, nil)
	got := s.ruleToIPTablesArgs("c", services.FirewallRule{
		Action:  "ACCEPT",
		Comment: "",
	})
	for _, a := range got {
		if a == "-m" || a == "--comment" {
			t.Errorf("empty comment must not emit -m/--comment: %v", got)
		}
	}
}

package main

// Pins the PORT-MATCH precision of the drift monitor's ownership rules.
//
// The exclusion that keeps the DNS open-resolver rules out of the audit used to
// be a substring test: strings.Contains(ruleStr, "--dport 53"). iptables-save
// renders a port as its own token, so the shorter port is a PREFIX of the longer
// one and that test also swallowed --dport 5353 (CoreDNS listens on 5353 on this
// deployment), 530, 5300 and 53000.
//
// The consequence was not merely a cosmetic mis-labelling. Ownership is applied
// symmetrically to the baseline and to the live ruleset, so a mis-attributed
// agent-owned rule is dropped from BOTH sides: its removal off the box becomes
// invisible, AND it stops contributing its chain to the managed-chain set, so
// hand-added rules in that chain stop being reported as well. An over-broad
// exclusion in a monitor is a silent monitor.

import "testing"

// GUARANTEE: only the real DNS port is attributed to the open-resolver
// subsystem. A port that merely STARTS with 53 stays inside the audit scope.
func TestFirewallRuleOwner_DestPortIsMatchedAsAWholeToken(t *testing.T) {
	inScope := []string{
		"INPUT -p udp --dport 5353 -j ACCEPT", // CoreDNS
		"INPUT -p tcp --dport 5300 -j ACCEPT",
		"INPUT -p tcp --dport 53000 -j ACCEPT",
		"INPUT -p tcp --dport 530 -j ACCEPT",
	}
	for _, ruleStr := range inScope {
		if owner := firewallRuleOwner("INPUT", ruleStr, "", ""); owner != "" {
			t.Errorf("firewallRuleOwner(%q) = %q, want \"\" (in scope): a port that merely starts with 53 is not the DNS port, and excluding it hides the removal of a rule this module owns",
				ruleStr, owner)
		}
	}

	// The rules the exclusion actually exists for are still excluded. These are
	// emitted as discrete args ("-p", proto, "--dport", "53") in
	// websocket_agent_domain_routing.go and re-asserted on every DNS config push.
	outOfScope := []string{
		"INPUT -p udp --dport 53 -j DROP",
		"INPUT -s 10.100.0.0/16 -p tcp --dport 53 -j ACCEPT",
	}
	for _, ruleStr := range outOfScope {
		if owner := firewallRuleOwner("INPUT", ruleStr, "", ""); owner != ownerDNSOpenResolver {
			t.Errorf("firewallRuleOwner(%q) = %q, want %q: the open-resolver rules must stay excluded or the drift flood returns",
				ruleStr, owner, ownerDNSOpenResolver)
		}
	}
}

// GUARANTEE: an agent-owned rule on a 53-prefixed port drifts like any other --
// its deletion is reported, and it still marks its chain as managed so a
// hand-added rule alongside it is reported too.
func TestCompareRuleSets_OwnedRuleOnA53PrefixedPortStillDrifts(t *testing.T) {
	w := &WebSocketAgent{}

	baseline := ruleList(rule("INPUT", "-p udp --dport 5353 -j ACCEPT"))
	// Someone deleted the CoreDNS accept and opened RDP by hand.
	live := ruleList(rule("INPUT", "-p tcp --dport 3389 -j ACCEPT"))

	items := w.compareRuleSets(baseline, live, "ipv4_rules")

	var added, removed int
	for _, item := range items {
		switch item.DriftType {
		case "added":
			added++
		case "removed":
			removed++
		}
	}
	if removed != 1 {
		t.Errorf("the deletion of an agent-owned --dport 5353 rule must be reported as removed; got: %s", driftTypes(items))
	}
	if added != 1 {
		t.Errorf("a hand-added rule in INPUT must be reported; an over-broad port exclusion empties the managed-chain set and silences it; got: %s", driftTypes(items))
	}
}

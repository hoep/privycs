package main

// Pins the SCOPE of the firewall drift monitor.
//
// The bug: on agent-privycs-dev the monitor logged "Firewall drift detected:
// 6190 change(s) found" every 30 seconds, forever, while agent_config_drift held
// 22 rows for that agent. It was auditing rules it does not own -- the
// PRIVYCS-ACCESS ACL chain, the overlay/veth FORWARD rules of 98 exit
// namespaces, CrowdSec's ipset blocklists, the DNS open-resolver rules -- all of
// which are rewritten continuously by OTHER subsystems on their own schedule.
// Nothing this module does could ever make one of them go away, so every cycle
// re-reported the same ~6,190 phantom "added" rules and every cycle fired
// contending UPDATEs at the same handful of rows.
//
// Two properties have to hold TOGETHER, and the tests below pin both, because
// either one alone is trivially satisfiable by a broken monitor:
//
//	1. It must NOT report rules it does not own      (a monitor that screams
//	                                                  every 30 s is noise)
//	2. It MUST still report real drift on its own    (a monitor that reports
//	   rules                                          nothing is not a monitor)

import (
	"encoding/json"
	"strings"
	"testing"
)

// ============================================================================
// helpers
// ============================================================================

// rule builds one live-iptables rule entry in the shape buildRuleMap consumes:
// the "rule" string is the map key, and parseIptablesRule stores it with the
// leading "-A " removed, so it always begins with its chain name.
func rule(chain, body string, ifaces ...string) map[string]interface{} {
	r := map[string]interface{}{
		"chain": chain,
		"rule":  chain + " " + body,
	}
	if len(ifaces) > 0 && ifaces[0] != "" {
		r["in_interface"] = ifaces[0]
	}
	if len(ifaces) > 1 && ifaces[1] != "" {
		r["out_interface"] = ifaces[1]
	}
	return r
}

func ruleList(rules ...map[string]interface{}) []interface{} {
	list := make([]interface{}, 0, len(rules))
	for _, r := range rules {
		list = append(list, r)
	}
	return list
}

// driftTypes summarises what a comparison reported, so a failure message says
// WHAT was wrongly reported instead of just a count.
func driftTypes(items []DriftItem) string {
	if len(items) == 0 {
		return "(none)"
	}
	var b strings.Builder
	for _, item := range items {
		b.WriteString("\n  " + item.DriftType + " " + item.ResourcePath)
	}
	return b.String()
}

// ============================================================================
// 1. ownership: the monitor must not report what it cannot own
// ============================================================================

// GUARANTEE: every rule population that another subsystem rewrites on its own
// schedule is attributed to that subsystem and therefore excluded from the audit.
// These are the exact families that made up the 6,190-item flood on
// agent-privycs-dev.
func TestFirewallRuleOwner_ForeignRulePopulationsAreAttributed(t *testing.T) {
	tests := []struct {
		name      string
		chain     string
		ruleStr   string
		inIface   string
		outIface  string
		wantOwner string
	}{
		{
			name:      "crowdsec ipset blocklist is rewritten on every decision",
			chain:     "INPUT",
			ruleStr:   "INPUT -m set --match-set crowdsec-blacklists src -j DROP",
			wantOwner: ownerCrowdSec,
		},
		{
			name:      "docker owns its own chains",
			chain:     "DOCKER-USER",
			ruleStr:   "DOCKER-USER -j RETURN",
			wantOwner: ownerDocker,
		},
		{
			name:      "docker owns the interfaces it forwards across",
			chain:     "FORWARD",
			ruleStr:   "FORWARD -o docker0 -j ACCEPT",
			outIface:  "docker0",
			wantOwner: ownerDocker,
		},
		{
			name:      "rules inside the ACL chain belong to the network-access subsystem",
			chain:     "PRIVYCS-ACCESS",
			ruleStr:   "PRIVYCS-ACCESS -s 10.100.113.5/32 -d 192.168.1.0/24 -j ACCEPT",
			wantOwner: ownerNetworkAccess,
		},
		{
			name:      "the jump INTO the ACL chain is placed by the same subsystem",
			chain:     "FORWARD",
			ruleStr:   "FORWARD -j PRIVYCS-ACCESS",
			wantOwner: ownerNetworkAccess,
		},
		{
			name:      "the DNS enforcement chain belongs to dns_enforcement.go",
			chain:     "PRIVYCS_DNS_ENFORCE",
			ruleStr:   "PRIVYCS_DNS_ENFORCE -p tcp --dport 853 -j DROP",
			wantOwner: ownerDNSEnforcement,
		},
		{
			name:      "open-resolver protection is re-asserted on every DNS config push",
			chain:     "INPUT",
			ruleStr:   "INPUT -p udp --dport 53 -j DROP",
			wantOwner: ownerDNSOpenResolver,
		},
		{
			name:      "overlay veth FORWARD rules belong to the namespace routing managers",
			chain:     "FORWARD",
			ruleStr:   "FORWARD -i v0-nordvpn-de -o eth0 -j ACCEPT",
			inIface:   "v0-nordvpn-de",
			wantOwner: ownerOverlayRouting,
		},
		{
			name:      "VPN data-plane FORWARD rules likewise",
			chain:     "FORWARD",
			ruleStr:   "FORWARD -i wgShield1 -o wg0 -j ACCEPT",
			inIface:   "wgShield1",
			outIface:  "wg0",
			wantOwner: ownerOverlayRouting,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := firewallRuleOwner(tt.chain, tt.ruleStr, tt.inIface, tt.outIface)
			if got != tt.wantOwner {
				t.Errorf("firewallRuleOwner(%q) = %q, want %q -- an unattributed foreign rule is re-reported as drift on every 30 s cycle, forever",
					tt.ruleStr, got, tt.wantOwner)
			}
		})
	}
}

// GUARANTEE (the other direction): an ordinary rule in a builtin chain has NO
// other owner and therefore stays INSIDE the audit scope. Without this, the
// "stop the flood" fix could be a blanket exclusion that silences real drift too.
func TestFirewallRuleOwner_OrdinaryRulesRemainInScope(t *testing.T) {
	tests := []struct {
		name    string
		chain   string
		ruleStr string
	}{
		{"ssh accept in INPUT", "INPUT", "INPUT -p tcp --dport 22 -j ACCEPT"},
		{"custom source accept", "INPUT", "INPUT -s 10.0.0.1/32 -j ACCEPT"},
		{"output rule", "OUTPUT", "OUTPUT -p tcp --dport 443 -j ACCEPT"},
		{"policy drop", "INPUT", "INPUT -j DROP"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if owner := firewallRuleOwner(tt.chain, tt.ruleStr, "", ""); owner != "" {
				t.Errorf("firewallRuleOwner(%q) = %q, want \"\" (in scope) -- excluding a rule firewall_config manages means real drift is never reported",
					tt.ruleStr, owner)
			}
		})
	}
}

// ============================================================================
// 2. convergence: foreign rules must never surface as drift
// ============================================================================

// GUARANTEE: this is the flood, reproduced in miniature. The baseline holds no
// rules (agent-privycs-dev's applied_state is
// {"iptables":{"ipv4_rules":null,"ipv6_rules":null}}) and the live box is full of
// foreign rules. Every one of them used to be reported as "added", on every
// cycle. The comparison must now report NOTHING: there is nothing here this
// module owns.
func TestCompareRuleSets_ForeignRulesAreNeverReportedAsDrift(t *testing.T) {
	w := &WebSocketAgent{}

	live := ruleList(
		rule("INPUT", "-m set --match-set crowdsec-blacklists src -j DROP"),
		rule("PRIVYCS-ACCESS", "-s 10.100.113.5/32 -d 192.168.1.0/24 -j ACCEPT"),
		rule("PRIVYCS-ACCESS", "-s 10.100.113.6/32 -d 192.168.1.0/24 -j ACCEPT"),
		rule("FORWARD", "-j PRIVYCS-ACCESS"),
		rule("FORWARD", "-i v0-exit-01 -o eth0 -j ACCEPT", "v0-exit-01", "eth0"),
		rule("FORWARD", "-i wgShield1 -o wg0 -j ACCEPT", "wgShield1", "wg0"),
		rule("INPUT", "-p udp --dport 53 -j DROP"),
		rule("DOCKER-USER", "-j RETURN"),
	)

	items := w.compareRuleSets(nil, live, "ipv4_rules")

	if len(items) != 0 {
		t.Fatalf("a box full of rules owned by OTHER subsystems produced %d drift item(s); this is the 6,190-per-cycle flood: %s",
			len(items), driftTypes(items))
	}
}

// GUARANTEE: the comparison CONVERGES. Running it twice over an unchanged live
// ruleset must produce the same (empty) result -- the flood's defining symptom
// was that the same items were re-reported every single cycle and never settled.
func TestCompareRuleSets_RepeatedCyclesConverge(t *testing.T) {
	w := &WebSocketAgent{}

	baseline := ruleList(rule("INPUT", "-p tcp --dport 22 -j ACCEPT"))
	live := ruleList(
		rule("INPUT", "-p tcp --dport 22 -j ACCEPT"),
		rule("PRIVYCS-ACCESS", "-s 10.100.113.5/32 -j ACCEPT"),
		rule("FORWARD", "-i v0-exit-01 -j ACCEPT", "v0-exit-01", ""),
	)

	for cycle := 1; cycle <= 3; cycle++ {
		items := w.compareRuleSets(baseline, live, "ipv4_rules")
		if len(items) != 0 {
			t.Fatalf("cycle %d reported %d drift item(s) for an unchanged, in-compliance ruleset: %s",
				cycle, len(items), driftTypes(items))
		}
	}
}

// GUARANTEE: a rule that appears in a chain the module places NOTHING in is not
// this module's business. This is what structurally keeps the 98 exit namespaces'
// FORWARD rules out of the audit without having to enumerate them -- including
// the per-client rules that carry no interface at all and cannot be attributed by
// inspection.
func TestCompareRuleSets_AddedRulesOnlyInChainsTheModuleManages(t *testing.T) {
	w := &WebSocketAgent{}

	// The baseline places rules in INPUT only -- so INPUT is the managed chain.
	baseline := ruleList(rule("INPUT", "-p tcp --dport 22 -j ACCEPT"))

	live := ruleList(
		rule("INPUT", "-p tcp --dport 22 -j ACCEPT"),
		// A per-client overlay rule with NO interface: unattributable by inspection,
		// but it sits in a chain this module manages nothing in.
		rule("FORWARD", "-s 10.100.113.5/32 -j ACCEPT"),
		// Same for an unrelated OUTPUT rule.
		rule("OUTPUT", "-p tcp --dport 443 -j ACCEPT"),
	)

	items := w.compareRuleSets(baseline, live, "ipv4_rules")

	for _, item := range items {
		if strings.Contains(item.ResourcePath, "FORWARD") || strings.Contains(item.ResourcePath, "OUTPUT") {
			t.Errorf("reported drift in a chain the module manages nothing in: %s %s", item.DriftType, item.ResourcePath)
		}
	}
	if len(items) != 0 {
		t.Fatalf("expected no drift, got: %s", driftTypes(items))
	}
}

// ============================================================================
// 3. real drift must STILL be reported
// ============================================================================

// GUARANTEE: a rule the module applied that has been REMOVED from the box is
// still reported. This is the drift that actually matters, and no amount of
// scope-narrowing may swallow it.
func TestCompareRuleSets_RemovedOwnRuleIsStillReported(t *testing.T) {
	w := &WebSocketAgent{}

	baseline := ruleList(
		rule("INPUT", "-p tcp --dport 22 -j ACCEPT"),
		rule("INPUT", "-s 10.0.0.1/32 -j ACCEPT"),
	)
	// Someone flushed the second rule off the box.
	live := ruleList(
		rule("INPUT", "-p tcp --dport 22 -j ACCEPT"),
		// plus the usual foreign noise, which must not distract the comparison
		rule("PRIVYCS-ACCESS", "-s 10.100.113.5/32 -j ACCEPT"),
	)

	items := w.compareRuleSets(baseline, live, "ipv4_rules")

	var removed []DriftItem
	for _, item := range items {
		if item.DriftType == "removed" {
			removed = append(removed, item)
		}
	}
	if len(removed) != 1 {
		t.Fatalf("a firewall_config rule that vanished from the box must be reported as removed exactly once; got: %s", driftTypes(items))
	}
	if !strings.Contains(removed[0].ResourcePath, "10.0.0.1") {
		t.Errorf("the removed rule must be identifiable from its resource path, got %q", removed[0].ResourcePath)
	}
}

// GUARANTEE: a rule ADDED by hand into a chain the module manages is still
// reported. Narrowing the added-direction to managed chains must not narrow it to
// nothing.
func TestCompareRuleSets_AddedOwnRuleInManagedChainIsStillReported(t *testing.T) {
	w := &WebSocketAgent{}

	baseline := ruleList(rule("INPUT", "-p tcp --dport 22 -j ACCEPT"))
	live := ruleList(
		rule("INPUT", "-p tcp --dport 22 -j ACCEPT"),
		rule("INPUT", "-p tcp --dport 3389 -j ACCEPT"), // someone opened RDP by hand
	)

	items := w.compareRuleSets(baseline, live, "ipv4_rules")

	var added []DriftItem
	for _, item := range items {
		if item.DriftType == "added" {
			added = append(added, item)
		}
	}
	if len(added) != 1 {
		t.Fatalf("a hand-added rule in a chain the module manages must be reported; got: %s", driftTypes(items))
	}
	if !strings.Contains(added[0].ResourcePath, "3389") {
		t.Errorf("the added rule must be identifiable from its resource path, got %q", added[0].ResourcePath)
	}
}

// GUARANTEE: a rule the module applied that was MODIFIED on the box is reported.
func TestCompareRuleSets_ModifiedOwnRuleIsStillReported(t *testing.T) {
	w := &WebSocketAgent{}

	const ruleStr = "INPUT -p tcp --dport 22 -j ACCEPT"
	baseline := ruleList(map[string]interface{}{"chain": "INPUT", "rule": ruleStr, "action": "ACCEPT"})
	live := ruleList(map[string]interface{}{"chain": "INPUT", "rule": ruleStr, "action": "DROP"})

	items := w.compareRuleSets(baseline, live, "ipv4_rules")

	if len(items) != 1 || items[0].DriftType != "modified" {
		t.Fatalf("a modified firewall_config rule must be reported as modified; got: %s", driftTypes(items))
	}
}

// ============================================================================
// 4. the drift ROWS: one row per drifted rule, not one row per rule type
// ============================================================================

// GUARANTEE: each drifted rule gets its OWN resource path. The gateway dedups on
// (agent_id, module_name, drift_type, resource_type, resource_path) and the DB
// enforces it with a unique index, so a shared path collapsed N reported items
// onto ONE row -- each item issuing its own UPDATE against the same tuple. That
// is why 6,190 reported items produced 22 rows, why the stored rule changed every
// cycle, and why the backends piled up on the same row lock.
func TestDriftResourcePath_IsUniquePerRule(t *testing.T) {
	first := driftResourcePath("ipv4_rules", "INPUT -p tcp --dport 22 -j ACCEPT")
	second := driftResourcePath("ipv4_rules", "INPUT -p tcp --dport 3389 -j ACCEPT")

	if first == second {
		t.Fatalf("two different drifted rules share the resource path %q; they will collapse onto one agent_config_drift row and contend on its lock every cycle", first)
	}
	if !strings.HasPrefix(first, "firewall_config.iptables.ipv4_rules.") {
		t.Errorf("resource path lost its module/rule-type prefix: %q", first)
	}
}

// GUARANTEE: the path is STABLE for the same rule across cycles -- otherwise the
// upsert is not idempotent and a rule that keeps drifting inserts a new row every
// 30 s.
func TestDriftResourcePath_IsStableAcrossCycles(t *testing.T) {
	const r = "INPUT -p tcp --dport 22 -j ACCEPT"
	if driftResourcePath("ipv4_rules", r) != driftResourcePath("ipv4_rules", r) {
		t.Fatal("the resource path of a rule must not change between cycles")
	}
}

// GUARANTEE: an over-long rule still yields a path the column can hold
// (agent_config_drift.resource_path is varchar(500)) and distinct rules still get
// distinct paths -- a truncation would silently merge two different drifts.
func TestDriftResourcePath_FitsTheColumnAndStaysDistinct(t *testing.T) {
	longA := "INPUT " + strings.Repeat("-s 10.0.0.1/32 ", 60) + "-j ACCEPT"
	longB := "INPUT " + strings.Repeat("-s 10.0.0.1/32 ", 60) + "-j DROP"

	pathA := driftResourcePath("ipv4_rules", longA)
	pathB := driftResourcePath("ipv4_rules", longB)

	if len(pathA) > driftResourcePathMaxLen {
		t.Errorf("resource path is %d chars, exceeds the %d-char column", len(pathA), driftResourcePathMaxLen)
	}
	if pathA == pathB {
		t.Error("two distinct long rules collapsed onto the same resource path")
	}
}

// ============================================================================
// 5. the baseline: null is NOT "zero rules applied"
// ============================================================================

// GUARANTEE: a baseline of `null` (never recorded) is told apart from `[]`
// (recorded, and the module applied nothing). Coercing null to "zero rules
// applied" is what made every live rule on the box look like an addition.
func TestBaselineRules_NullIsUnknownNotEmpty(t *testing.T) {
	var section map[string]interface{}
	// The applied_state actually stored for agent-privycs-dev.
	if err := json.Unmarshal([]byte(`{"ipv4_rules": null, "ipv6_rules": null}`), &section); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	rules, recorded := baselineRules(section, "ipv4_rules")
	if recorded {
		t.Error("a null rule list means the baseline was NEVER RECORDED; reporting it as 'recorded, zero rules' turns every live rule on the box into a phantom addition")
	}
	if len(rules) != 0 {
		t.Errorf("expected no rules from a null baseline, got %d", len(rules))
	}
}

// GUARANTEE: an EMPTY array is a real, recorded baseline -- the module applied no
// rules, and that is knowledge, not ignorance.
func TestBaselineRules_EmptyArrayIsARecordedBaseline(t *testing.T) {
	var section map[string]interface{}
	if err := json.Unmarshal([]byte(`{"ipv4_rules": []}`), &section); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	rules, recorded := baselineRules(section, "ipv4_rules")
	if !recorded {
		t.Error("an empty array is a recorded baseline: the module applied zero rules")
	}
	if len(rules) != 0 {
		t.Errorf("expected zero rules, got %d", len(rules))
	}
}

// GUARANTEE (end to end): the exact production state -- a null baseline plus a
// live box full of foreign rules -- produces ZERO drift items. This is the
// 6,190-per-cycle flood, run through the real entry point.
func TestCompareFirewallStates_NullBaselineAndForeignRulesProduceNoDrift(t *testing.T) {
	w := &WebSocketAgent{}

	var baseline map[string]interface{}
	if err := json.Unmarshal([]byte(`{"mode":"iptables","iptables":{"ipv4_rules":null,"ipv6_rules":null}}`), &baseline); err != nil {
		t.Fatalf("unmarshal baseline: %v", err)
	}

	current := map[string]interface{}{
		"mode": "iptables",
		"iptables": map[string]interface{}{
			"ipv4_rules": ruleList(
				rule("PRIVYCS-ACCESS", "-s 10.100.113.5/32 -j ACCEPT"),
				rule("FORWARD", "-i v0-exit-01 -o eth0 -j ACCEPT", "v0-exit-01", "eth0"),
				rule("INPUT", "-m set --match-set crowdsec-blacklists src -j DROP"),
			),
			"ipv6_rules": ruleList(
				rule("FORWARD", "-i wgShield1 -j ACCEPT", "wgShield1", ""),
			),
		},
	}

	items := w.compareFirewallStates(baseline, current)

	if len(items) != 0 {
		t.Fatalf("the production state (null baseline + foreign rules) still reports %d drift item(s): %s", len(items), driftTypes(items))
	}
}

// ============================================================================
// 6. the empty agent_id rows
// ============================================================================

// GUARANTEE: nothing is reported while the agent is not authenticated. The
// gateway persists a drift report against the CONNECTION's agent ID, which is ""
// until authentication completes -- that is how agent_config_drift ended up with
// two rows carrying an EMPTY agent_id, which can never be resolved because
// ResolveCheckingDrifts filters on WHERE agent_id = $1.
//
// A disconnected agent must enqueue NOTHING. Delete the guard and the message
// lands in the send channel, and this test fails.
func TestReportFirewallDrift_SendsNothingWhileUnauthenticated(t *testing.T) {
	w := &WebSocketAgent{
		config:         &GatewayClientConfig{AgentID: "agent-privycs-dev"},
		prioritySendCh: make(chan []byte, 4),
		// conn == nil and authenticated == false -> IsConnected() is false
	}

	w.reportFirewallDrift([]DriftItem{{
		DriftType:    "added",
		ResourceType: "iptables_rule",
		ResourcePath: "firewall_config.iptables.ipv4_rules.INPUT -p tcp --dport 22 -j ACCEPT",
	}})

	if len(w.prioritySendCh) != 0 {
		t.Fatal("a drift report was enqueued while unauthenticated; the gateway keys it on the connection's agent ID, which is still empty -- that is what produced the orphaned agent_id='' rows")
	}
}

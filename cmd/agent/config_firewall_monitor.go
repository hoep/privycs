package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ---------------------------------------------------------------------------
// RULE OWNERSHIP
//
// firewall_config does NOT exclusively own any iptables chain. It appends its
// rules into the builtin INPUT/FORWARD/OUTPUT chains, which on a Privycs host
// are shared with several other subsystems that rewrite their rules
// continuously and independently of this module.
//
// Auditing those foreign rules is what produced the drift flood: with an empty
// baseline the detector reported every live rule as drift_type="added" on every
// 30 s cycle (measured on agent-privycs-dev: 6,190 phantom items per cycle,
// 4,637 IPv4 + 1,553 IPv6), forever, because nothing this module does can ever
// make a rule it does not own disappear.
//
// The rule sets below are therefore excluded from drift detection. Each entry
// documents WHY the rule is not firewall_config's to own -- i.e. which
// component is authoritative for it and re-asserts it on its own schedule.
// DO NOT re-add these to the audit scope without also giving firewall_config a
// way to own the rules; otherwise the flood comes straight back.
// ---------------------------------------------------------------------------

const (
	// ownerCrowdSec: the CrowdSec bouncer maintains ipset-backed block rules and
	// rewrites them on every decision. External tool, not Privycs config.
	ownerCrowdSec = "crowdsec"

	// ownerDocker: the Docker daemon owns its DOCKER* chains and recreates them
	// on every container start/stop. External tool, not Privycs config.
	ownerDocker = "docker"

	// ownerNetworkAccess: the network-access/ACL subsystem
	// (cmd/agent/websocket_agent_network_access.go, driven by
	// cmd/gateway/network_access_sync.go) atomically REBUILDS the whole
	// PRIVYCS-ACCESS chain on every peer connect/disconnect and every ACL sync.
	// It is the single largest rule population on a busy host (5,469 rules on
	// agent-privycs-dev) and it is correct for it to churn -- it tracks live
	// peers. firewall_config never writes this chain.
	ownerNetworkAccess = "network-access-acl"

	// ownerDNSEnforcement: cmd/agent/dns_enforcement.go owns the
	// PRIVYCS_DNS_ENFORCE chain (DoT/DoH blocking) and the FORWARD jump into it.
	ownerDNSEnforcement = "dns-enforcement"

	// ownerDNSOpenResolver: cmd/agent/websocket_agent_domain_routing.go inserts
	// the open-resolver protection rules directly into INPUT (port 53 DROP plus
	// per-source ACCEPT exceptions) and re-asserts them on every DNS config
	// push. iptables INPUT is the only layer where open-resolver protection can
	// be enforced, so these necessarily live in a builtin chain.
	ownerDNSOpenResolver = "dns-open-resolver"

	// ownerOverlayRouting: the overlay/shield/namespace routing managers
	// (overlay_endpoint_routes.go, websocket_agent_overlay_client_routing.go,
	// ipsec_namespace_manager.go, websocket_agent_cross_protocol_routing.go, ...)
	// own the FORWARD rules that stitch VPN/veth data-plane interfaces together.
	// One exit namespace = its own veth pair + its own FORWARD rules; they appear
	// and vanish as exits and clients come and go (701 rules on agent-privycs-dev).
	ownerOverlayRouting = "overlay-routing"

	// ownerPortForward: the inbound port-forwarding / ingress subsystem
	// (cmd/agent/port_forward_sync_handler.go, driven by the Gateway's
	// port_forward_sync push) owns the PRIVYCS-PORTFWD (nat), PRIVYCS-PORTFWD-FWD
	// (filter) and PRIVYCS-PORTFWD-MARK (mangle) chains, the jump rules into them,
	// and the comment-tagged MASQUERADE/CONNMARK rules it places in the builtin
	// POSTROUTING/PREROUTING/OUTPUT chains. It re-asserts its whole rule set on
	// every sync push, so firewall_config must never treat these as drift.
	ownerPortForward = "port-forward"
)

// privycsSubsystemChains maps a custom chain to the Privycs subsystem that owns
// it. Rules INSIDE these chains -- and the jump rules INTO them -- belong to
// that subsystem, never to firewall_config.
var privycsSubsystemChains = map[string]string{
	"PRIVYCS-ACCESS":       ownerNetworkAccess,
	"PRIVYCS_DNS_ENFORCE":  ownerDNSEnforcement,
	"PRIVYCS-PORTFWD":      ownerPortForward,
	"PRIVYCS-PORTFWD-FWD":  ownerPortForward,
	"PRIVYCS-PORTFWD-MARK": ownerPortForward,
}

// overlayDataPlanePrefixes lists the interface-name families of the VPN/overlay
// data plane. FORWARD rules referencing one of these interfaces are placed by
// the overlay routing managers. Mirrors the canonical VPN-interface family list
// in local_subnets.go (vpnPrefixes); kept as a literal here because that list is
// a function-local variable and cannot be imported.
var overlayDataPlanePrefixes = []string{
	"v0-", "v1-", "ns-", "veth", "wg", "awg", "tun", "tap", "xfrm", "ipsec",
}

// firewallRuleOwner returns the name of the subsystem that owns a live iptables
// rule, or "" when the rule has no other known owner -- i.e. when it falls
// inside firewall_config's own audit scope.
//
// Ownership is a pure function of the rule, so a rule is classified identically
// whether it is seen in the baseline or in the live ruleset. That symmetry is
// what keeps the comparison sound: an excluded rule disappears from BOTH sides
// and can therefore never be misreported as "added" or as "removed".
//
// KNOWN LIMITATION: the overlay routing managers also emit per-client FORWARD
// rules that carry no interface at all (e.g. "FORWARD -s 10.100.113.5/32 -j
// ACCEPT"), which cannot be attributed by inspection. They are harmless today
// because firewall_config manages no FORWARD rules anywhere in the fleet, and
// the added-direction is restricted to chains the module actually manages (see
// compareRuleSets). The complete fix is an ownership marker written at apply
// time (an -m comment tag in applyIptablesRules, config_firewall.go), which
// would let this function key on the tag instead of on inference.
// hasDestPort reports whether the rule matches the given destination port as a
// WHOLE token.
//
// A substring test (strings.Contains(ruleStr, "--dport 53")) also matches
// "--dport 5353", "--dport 530", "--dport 53000": iptables-save renders the port
// as its own token, so the shorter port is a prefix of the longer one. That
// collision excludes agent-owned rules from the audit -- and CoreDNS listens on
// 5353 on this deployment -- which both hides their removal AND drops INPUT out
// of the managed-chain set, so hand-added INPUT rules stop being reported too.
// The rules this is meant to catch are emitted as discrete args
// ("-p", proto, "--dport", "53" -- websocket_agent_domain_routing.go:2181), so a
// token-exact match still excludes every one of them.
func hasDestPort(ruleStr, port string) bool {
	fields := strings.Fields(ruleStr)
	for i := 0; i+1 < len(fields); i++ {
		if fields[i] == "--dport" && fields[i+1] == port {
			return true
		}
	}
	return false
}

func firewallRuleOwner(chain, ruleStr, inIface, outIface string) string {
	lowerRule := strings.ToLower(ruleStr)

	// CrowdSec: ipset-backed blocklists, rewritten on every decision.
	if strings.Contains(lowerRule, ownerCrowdSec) {
		return ownerCrowdSec
	}

	// Port-forwarding: the MASQUERADE (nat POSTROUTING) and CONNMARK
	// (mangle PREROUTING/OUTPUT) rules the ingress subsystem places in the
	// BUILTIN chains carry the "privycs-portfwd:<id>" comment tag. They live
	// outside our custom chains, so the chain/jump checks below miss them; the
	// tag is the unambiguous, collision-free owner marker.
	if strings.Contains(lowerRule, portForwardCommentPrefix) {
		return ownerPortForward
	}

	// Docker: owns its own chains and the interfaces it forwards across.
	if strings.HasPrefix(chain, "DOCKER") ||
		inIface == "docker0" || outIface == "docker0" ||
		strings.HasPrefix(inIface, "br-") || strings.HasPrefix(outIface, "br-") {
		return ownerDocker
	}

	// Rules inside a chain owned by another Privycs subsystem.
	if owner, ok := privycsSubsystemChains[chain]; ok {
		return owner
	}
	if isAccessPart(chain) {
		return ownerNetworkAccess
	}

	// The jump rules that hook those chains into the builtin chains are placed
	// and re-asserted by the same subsystems.
	for subsystemChain, owner := range privycsSubsystemChains {
		if strings.Contains(ruleStr, "-j "+subsystemChain) {
			return owner
		}
	}

	// Open-resolver protection lives directly in INPUT and is re-asserted on
	// every DNS config push. Consequence of matching on the port rather than on
	// an ownership tag: a firewall_config rule that itself targets INPUT port 53
	// would be treated as foreign and not audited. That is the safe direction
	// (under-report rather than flood), and it disappears once rules carry an
	// ownership tag.
	if chain == "INPUT" && hasDestPort(ruleStr, "53") {
		return ownerDNSOpenResolver
	}

	// FORWARD rules across the VPN/overlay data plane.
	if chain == "FORWARD" {
		for _, prefix := range overlayDataPlanePrefixes {
			if (inIface != "" && strings.HasPrefix(inIface, prefix)) ||
				(outIface != "" && strings.HasPrefix(outIface, prefix)) {
				return ownerOverlayRouting
			}
		}
	}

	// No other owner: this rule is firewall_config's business.
	return ""
}

// filterSystemManagedRules filters out rules managed by external systems (CrowdSec, Docker, etc.)
// These rules are dynamically managed and should not be considered drift
func filterSystemManagedRules(rules []IptablesRule) []IptablesRule {
	filtered := make([]IptablesRule, 0, len(rules))

	for _, rule := range rules {
		// Skip CrowdSec-managed rules (ipset-based blocking)
		if strings.Contains(rule.Rule, "crowdsec") ||
			strings.Contains(strings.ToLower(rule.Rule), "crowdsec-blacklists") ||
			strings.Contains(strings.ToLower(rule.Rule), "crowdsec6-blacklists") {
			logger.Debug("Filtering CrowdSec rule from drift detection: %s", rule.Rule)
			continue
		}

		// Skip Docker-managed chains
		if strings.HasPrefix(rule.Chain, "DOCKER") {
			logger.Debug("Filtering Docker chain rule from drift detection: %s (chain: %s)", rule.Rule, rule.Chain)
			continue
		}

		// Keep this rule
		filtered = append(filtered, rule)
	}

	if len(filtered) != len(rules) {
		logger.Info("Filtered %d system-managed rules from drift detection (%d → %d)",
			len(rules)-len(filtered), len(rules), len(filtered))
	}

	return filtered
}

// startFirewallMonitoring starts periodic firewall drift detection
func (w *WebSocketAgent) startFirewallMonitoring(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	logger.Info("Firewall drift detection started (checking every %v)", interval)

	for {
		select {
		case <-ticker.C:
			logger.Debug("Firewall drift detection: Running periodic check")
			w.checkFirewallDrift()
			// The loop starts before the gateway's system_config arrives, so
			// follow firewall_drift_check_interval changes on every tick.
			interval = w.followFirewallDriftInterval(ticker, interval)
		case <-w.stopCh:
			logger.Info("Firewall drift detection stopped")
			return
		}
	}
}

// followFirewallDriftInterval resets the running ticker when the configured
// firewall drift interval differs from the current one and returns the
// interval now in effect. Non-positive values are ignored (Reset would panic).
func (w *WebSocketAgent) followFirewallDriftInterval(ticker *time.Ticker, current time.Duration) time.Duration {
	want := w.GetFirewallDriftCheckInterval()
	if want <= 0 || want == current {
		return current
	}
	ticker.Reset(want)
	logger.Info("Firewall drift detection interval changed: %v -> %v", current, want)
	return want
}

// checkFirewallDrift compares current iptables rules with last known state
func (w *WebSocketAgent) checkFirewallDrift() {
	// First: Ensure CrowdSec ipset infrastructure exists (if installed and in ipset mode)
	w.ensureCrowdSecInfrastructure()

	// Skip if we don't have a baseline state yet
	if len(w.lastFirewallAppliedState) == 0 {
		logger.Debug("Firewall drift detection: No baseline state yet, skipping check")
		return
	}

	// Do not scan or report while unauthenticated. The gateway keys a drift
	// report on the CONNECTION's agent ID, which is the empty string until
	// authentication completes -- a report sent before then is persisted with
	// agent_id='' and is orphaned forever (agent_config_drift rows 264/265 on
	// this deployment were created exactly this way: they can never be resolved
	// because ResolveCheckingDrifts filters on WHERE agent_id = $1).
	// Scanning ~6,700 live rules while disconnected is also pure waste.
	if !w.IsConnected() {
		logger.Debug("Firewall drift detection: Not authenticated with gateway yet, skipping check")
		return
	}

	// Get current rules and build state
	currentState, err := w.getCurrentFirewallState()
	if err != nil {
		logger.Warning("Failed to get current firewall state: %v", err)
		return
	}

	// Parse baseline state
	var baselineState map[string]interface{}
	if err := json.Unmarshal(w.lastFirewallAppliedState, &baselineState); err != nil {
		logger.Error("Failed to parse baseline firewall state: %v", err)
		return
	}

	// Compare and report drift
	driftItems := w.compareFirewallStates(baselineState, currentState)
	w.logAndReportDrift(driftItems)
}

// getCurrentFirewallState reads current iptables rules and builds state structure
func (w *WebSocketAgent) getCurrentFirewallState() (map[string]interface{}, error) {
	// Read current iptables rules from system
	currentIPv4Rules, err := w.getActiveIptablesRules("iptables")
	if err != nil {
		return nil, fmt.Errorf("failed to read IPv4 rules: %w", err)
	}

	currentIPv6Rules, err := w.getActiveIptablesRules("ip6tables")
	if err != nil {
		return nil, fmt.Errorf("failed to read IPv6 rules: %w", err)
	}

	// Filter out system-managed rules (CrowdSec, Docker, etc.)
	currentIPv4Rules = filterSystemManagedRules(currentIPv4Rules)
	currentIPv6Rules = filterSystemManagedRules(currentIPv6Rules)

	// Build and return current state
	return w.buildFirewallStateFromRules(currentIPv4Rules, currentIPv6Rules), nil
}

// buildFirewallStateFromRules converts rules to state structure
func (w *WebSocketAgent) buildFirewallStateFromRules(ipv4Rules, ipv6Rules []IptablesRule) map[string]interface{} {
	ipv4RulesInterface := w.convertRulesToInterfaceSlice(ipv4Rules)
	ipv6RulesInterface := w.convertRulesToInterfaceSlice(ipv6Rules)

	return map[string]interface{}{
		"mode": "iptables",
		"iptables": map[string]interface{}{
			"ipv4_rules": ipv4RulesInterface,
			"ipv6_rules": ipv6RulesInterface,
		},
	}
}

// convertRulesToInterfaceSlice converts IptablesRule slice to interface{} slice
func (w *WebSocketAgent) convertRulesToInterfaceSlice(rules []IptablesRule) []interface{} {
	result := make([]interface{}, len(rules))
	for i, rule := range rules {
		result[i] = map[string]interface{}{
			"chain":            rule.Chain,
			"in_interface":     rule.InInterface,
			"out_interface":    rule.OutInterface,
			"protocol":         rule.Protocol,
			"source":           rule.Source,
			"destination":      rule.Destination,
			"source_port":      rule.SourcePort,
			"destination_port": rule.DestinationPort,
			"action":           rule.Action,
			"rule":             rule.Rule,
			"comment":          rule.Comment,
		}
	}
	return result
}

// logAndReportDrift logs drift status and reports to gateway
func (w *WebSocketAgent) logAndReportDrift(driftItems []DriftItem) {
	if len(driftItems) > 0 {
		logger.Warning("Firewall drift detected: %d change(s) found", len(driftItems))
	} else {
		logger.Debug("Firewall drift detection: No drift detected, firewall state matches baseline")
	}
	w.reportFirewallDrift(driftItems)
}

// baselineWarnLatch remembers whether we have already warned about an
// unrecorded baseline, so the warning is logged on transition instead of on
// every 30 s cycle. Package-level because the agent runs a single
// WebSocketAgent per process and WebSocketAgent's fields are defined in
// websocket_agent_types.go.
var baselineWarnLatch struct {
	sync.Mutex
	warned bool
}

// baselineRules extracts one rule list from the baseline's iptables section.
//
// It distinguishes two states that the previous implementation silently
// conflated by swallowing the failed type assertion with `, _`:
//
//	[]   -> recorded, and the module applied no rules  (recorded = true)
//	null -> NEVER RECORDED; we do not know what was applied (recorded = false)
//
// A nil Go slice marshals to JSON null, and getActiveIptablesRules returns a nil
// slice when it parses nothing (config_firewall.go), so a baseline captured on
// the rule-deletion path can be persisted as {"ipv4_rules": null}. That is
// exactly the applied_state stored for agent-privycs-dev:
//
//	{"mode": "iptables", "iptables": {"ipv4_rules": null, "ipv6_rules": null}}
//
// Coercing that null to "the module applied zero rules" is what made every live
// rule on the box look like an addition. Treating it as "unknown" instead means
// we report what we can attribute and say loudly that the baseline is missing.
func baselineRules(section map[string]interface{}, key string) (rules []interface{}, recorded bool) {
	raw, present := section[key]
	if !present || raw == nil {
		return nil, false
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, false
	}
	return list, true
}

// compareFirewallStates compares two firewall states and returns drift items
func (w *WebSocketAgent) compareFirewallStates(baseline, current map[string]interface{}) []DriftItem {
	var driftItems []DriftItem

	// Extract iptables sections
	baselineIPTables, _ := baseline["iptables"].(map[string]interface{})
	currentIPTables, _ := current["iptables"].(map[string]interface{})

	// Compare IPv4 rules
	baselineIPv4, v4Recorded := baselineRules(baselineIPTables, "ipv4_rules")
	currentIPv4, _ := currentIPTables["ipv4_rules"].([]interface{})
	driftItems = append(driftItems, w.compareRuleSets(baselineIPv4, currentIPv4, "ipv4_rules")...)

	// Compare IPv6 rules
	baselineIPv6, v6Recorded := baselineRules(baselineIPTables, "ipv6_rules")
	currentIPv6, _ := currentIPTables["ipv6_rules"].([]interface{})
	driftItems = append(driftItems, w.compareRuleSets(baselineIPv6, currentIPv6, "ipv6_rules")...)

	w.reportBaselineHealth(v4Recorded || v6Recorded)

	return driftItems
}

// reportBaselineHealth logs -- once per transition, not once per cycle -- whether
// the module has a usable baseline. Without one, no rule this module applied can
// be checked for removal or modification: re-apply the firewall_config module to
// record a real applied_state.
func (w *WebSocketAgent) reportBaselineHealth(recorded bool) {
	baselineWarnLatch.Lock()
	defer baselineWarnLatch.Unlock()

	if !recorded {
		if !baselineWarnLatch.warned {
			logger.Warning("Firewall drift detection: baseline holds no rule list " +
				"(applied_state.iptables.ipv4_rules/ipv6_rules are null, not arrays). " +
				"NO drift of any kind can be detected for this module until it is " +
				"applied again to record a real baseline: with no recorded rule there " +
				"is no rule to miss (removed/modified) and no chain this module is " +
				"known to manage (added). This check is effectively INERT.")
			baselineWarnLatch.warned = true
		}
		return
	}
	if baselineWarnLatch.warned {
		logger.Info("Firewall drift detection: baseline recorded again, full drift detection restored")
		baselineWarnLatch.warned = false
	}
}

// ruleChain returns the chain a rule belongs to. It prefers the structured
// "chain" field and falls back to the first token of the raw rule string, which
// parseIptablesRule stores with the leading "-A " removed -- so a rule string
// always begins with its chain name.
func (w *WebSocketAgent) ruleChain(rule interface{}) string {
	ruleMap, ok := rule.(map[string]interface{})
	if !ok {
		return ""
	}
	if chain := w.getStringField(ruleMap, "chain"); chain != "" {
		return chain
	}
	if fields := strings.Fields(w.getStringField(ruleMap, "rule")); len(fields) > 0 {
		return fields[0]
	}
	return ""
}

// scopeToOwnedRules drops every rule that another subsystem owns, returning the
// rules firewall_config is entitled to audit plus a per-owner tally of what was
// excluded. Applied to the baseline and to the live ruleset alike, so a rule is
// classified the same on both sides and an excluded rule can never surface as a
// phantom "added" or a phantom "removed".
func (w *WebSocketAgent) scopeToOwnedRules(rules map[string]interface{}) (map[string]interface{}, map[string]int) {
	owned := make(map[string]interface{}, len(rules))
	excluded := make(map[string]int)

	for ruleStr, rule := range rules {
		ruleMap, ok := rule.(map[string]interface{})
		if !ok {
			continue
		}
		owner := firewallRuleOwner(
			w.ruleChain(rule),
			ruleStr,
			w.getStringField(ruleMap, "in_interface"),
			w.getStringField(ruleMap, "out_interface"),
		)
		if owner != "" {
			excluded[owner]++
			continue
		}
		owned[ruleStr] = rule
	}

	return owned, excluded
}

// chainsInRuleSet returns the set of chains a rule set actually places rules in.
func (w *WebSocketAgent) chainsInRuleSet(rules map[string]interface{}) map[string]bool {
	chains := make(map[string]bool)
	for _, rule := range rules {
		if chain := w.ruleChain(rule); chain != "" {
			chains[chain] = true
		}
	}
	return chains
}

// restrictToChains keeps only the rules that sit in one of the given chains.
func (w *WebSocketAgent) restrictToChains(rules map[string]interface{}, chains map[string]bool) map[string]interface{} {
	restricted := make(map[string]interface{}, len(rules))
	for ruleStr, rule := range rules {
		if chains[w.ruleChain(rule)] {
			restricted[ruleStr] = rule
		}
	}
	return restricted
}

// compareRuleSets compares two sets of iptables rules.
//
// Scoping, in the order it is applied:
//
//  1. OWNERSHIP -- rules owned by another subsystem (see firewallRuleOwner) are
//     removed from BOTH sides. They churn on their own schedule and this module
//     can neither fix nor keep them; auditing them produced 6,190 phantom items
//     per cycle on agent-privycs-dev.
//
//  2. MANAGED CHAINS -- the added-direction is evaluated only for chains in
//     which the baseline actually places a rule. You can only police a chain you
//     manage: firewall_config appends into the shared builtin chains, so a rule
//     appearing in a chain it puts nothing into belongs to someone else by
//     definition. This is what structurally excludes the FORWARD population
//     (overlay veth rules, per-client /32 ACCEPTs) without having to enumerate
//     it. Removal and modification of the module's OWN rules are unaffected and
//     are still reported in full -- that is the drift that actually matters.
func (w *WebSocketAgent) compareRuleSets(baseline, current []interface{}, ruleType string) []DriftItem {
	baselineMap := w.buildRuleMap(baseline, "Baseline")
	currentMap := w.buildRuleMap(current, "Current")

	ownedBaseline, _ := w.scopeToOwnedRules(baselineMap)
	ownedCurrent, excluded := w.scopeToOwnedRules(currentMap)

	managedChains := w.chainsInRuleSet(ownedBaseline)
	addedCandidates := w.restrictToChains(ownedCurrent, managedChains)

	logger.Debug("compareRuleSets(%s): baseline=%d (owned %d), current=%d (owned %d), "+
		"managed chains=%v, excluded by owner=%v",
		ruleType, len(baseline), len(ownedBaseline), len(current), len(ownedCurrent),
		managedChains, excluded)

	var driftItems []DriftItem
	driftItems = append(driftItems, w.findAddedRules(ownedBaseline, addedCandidates, ruleType)...)
	driftItems = append(driftItems, w.findRemovedRules(ownedBaseline, ownedCurrent, ruleType)...)
	driftItems = append(driftItems, w.findModifiedRules(ownedBaseline, ownedCurrent, ruleType)...)

	return driftItems
}

// buildRuleMap converts rule slice to map with rule string as key
func (w *WebSocketAgent) buildRuleMap(rules []interface{}, label string) map[string]interface{} {
	ruleMap := make(map[string]interface{})
	for _, rule := range rules {
		if ruleMapItem, ok := rule.(map[string]interface{}); ok {
			if ruleStr, ok := ruleMapItem["rule"].(string); ok {
				ruleMap[ruleStr] = rule
				logger.Debug("%s rule: %s", label, ruleStr)
			}
		}
	}
	return ruleMap
}

// driftResourcePathMaxLen is the width of agent_config_drift.resource_path
// (character varying(500)). A path longer than this would be rejected by the
// database, so an over-long rule falls back to a stable fingerprint.
const driftResourcePathMaxLen = 500

// driftResourcePath builds a per-RULE resource path.
//
// Previously every drift item of a given rule type shared one path
// ("firewall_config.iptables.ipv4_rules"). The gateway dedups drift on
// (agent_id, module_name, drift_type, resource_type, resource_path) and the
// database ENFORCES that with a unique index (unique_active_drift), so N items
// collapsed onto a SINGLE row: each one issued its own UPDATE against the same
// tuple, overwriting expected/actual with whatever rule the randomized Go map
// iteration happened to visit last. That is why 6,190 reported items produced
// only two rows, why the stored rule changed on every cycle, and why the
// updates contended on the same row lock 30 s after 30 s without ever settling.
//
// Keying the path on the rule itself gives each drifted rule its own row, makes
// the gateway's upsert idempotent, and lets a rule that stops drifting be
// auto-resolved instead of being permanently overwritten by another.
func driftResourcePath(ruleType, ruleStr string) string {
	base := fmt.Sprintf("firewall_config.iptables.%s.", ruleType)
	if len(base)+len(ruleStr) <= driftResourcePathMaxLen {
		return base + ruleStr
	}
	// Rule too long for the column: a truncation could collide and silently
	// merge two distinct drifts, so key on a stable digest instead.
	digest := sha256.Sum256([]byte(ruleStr))
	return base + hex.EncodeToString(digest[:16])
}

// findAddedRules finds rules in current but not in baseline
func (w *WebSocketAgent) findAddedRules(baselineMap, currentMap map[string]interface{}, ruleType string) []DriftItem {
	var driftItems []DriftItem
	for ruleStr, currentRule := range currentMap {
		if _, exists := baselineMap[ruleStr]; !exists {
			driftItems = append(driftItems, DriftItem{
				DriftType:     "added",
				ResourceType:  "iptables_rule",
				ResourcePath:  driftResourcePath(ruleType, ruleStr),
				ExpectedValue: nil,
				ActualValue:   currentRule,
			})
		}
	}
	return driftItems
}

// findRemovedRules finds rules in baseline but not in current
func (w *WebSocketAgent) findRemovedRules(baselineMap, currentMap map[string]interface{}, ruleType string) []DriftItem {
	var driftItems []DriftItem
	for ruleStr, baselineRule := range baselineMap {
		if _, exists := currentMap[ruleStr]; !exists {
			driftItems = append(driftItems, DriftItem{
				DriftType:     "removed",
				ResourceType:  "iptables_rule",
				ResourcePath:  driftResourcePath(ruleType, ruleStr),
				ExpectedValue: baselineRule,
				ActualValue:   nil,
			})
		}
	}
	return driftItems
}

// findModifiedRules finds rules with same string but different attributes
func (w *WebSocketAgent) findModifiedRules(baselineMap, currentMap map[string]interface{}, ruleType string) []DriftItem {
	var driftItems []DriftItem
	for ruleStr, baselineRule := range baselineMap {
		if currentRule, exists := currentMap[ruleStr]; exists {
			if !w.rulesAreEqual(baselineRule, currentRule) {
				driftItems = append(driftItems, DriftItem{
					DriftType:     "modified",
					ResourceType:  "iptables_rule",
					ResourcePath:  driftResourcePath(ruleType, ruleStr),
					ExpectedValue: baselineRule,
					ActualValue:   currentRule,
				})
			}
		}
	}
	return driftItems
}

// reportFirewallDrift sends drift notification to gateway.
//
// An EMPTY item list is still sent, and must be: the gateway marks every
// unresolved drift for this agent+module as "checking", upserts whatever the
// report contains, and auto-resolves anything left in "checking"
// (handleDriftDetected -> ResolveCheckingDrifts). A report with zero items is
// therefore how a drift that has stopped drifting gets closed out.
func (w *WebSocketAgent) reportFirewallDrift(driftItems []DriftItem) {
	logger.Info("Reporting %d firewall drift item(s) to gateway", len(driftItems))

	// Prepare drift report
	driftReport := map[string]interface{}{
		"module_name": "firewall_config",
		"drift_items": driftItems,
		"detected_at": time.Now().Format(time.RFC3339),
	}

	// Send via WebSocket (using sendMessage to avoid concurrent write panic).
	// Stamp the agent ID: the low-level sendMessage does not fill it in (unlike
	// the exported SendMessage), so the report went out with an empty AgentID.
	msg := GatewayMessage{
		Type: "drift_detected",
		Data: driftReport,
	}
	if w.config != nil {
		msg.AgentID = w.config.AgentID
	}

	// Never report while unauthenticated: the gateway persists drift against the
	// connection's agent ID, which is "" until auth completes, producing
	// unresolvable agent_id='' rows. checkFirewallDrift already gates on this;
	// this is the guard for the send path itself.
	if !w.IsConnected() {
		logger.Debug("Skipping firewall drift report: not authenticated with gateway")
		return
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to send firewall drift report: %v", err)
		return
	}

	logger.Info("Firewall drift report sent to gateway")
}

// rulesAreEqual compares two iptables rules, ignoring empty string fields
// This prevents false positives when comparing baseline (only set fields) with current (all fields)
func (w *WebSocketAgent) rulesAreEqual(baseline, current interface{}) bool {
	baselineMap, ok1 := baseline.(map[string]interface{})
	currentMap, ok2 := current.(map[string]interface{})

	if !ok1 || !ok2 {
		return reflect.DeepEqual(baseline, current)
	}

	// List of fields to compare
	fields := []string{
		"chain", "in_interface", "out_interface", "protocol",
		"source", "destination", "source_port", "destination_port",
		"action", "comment", "rule",
	}

	for _, field := range fields {
		baselineVal := w.getStringField(baselineMap, field)
		currentVal := w.getStringField(currentMap, field)

		// Compare non-empty values, treat missing and empty as equivalent
		if baselineVal != "" || currentVal != "" {
			if baselineVal != currentVal {
				return false
			}
		}
	}

	return true
}

// getStringField safely extracts a string field from a map, returning empty string if not found
func (w *WebSocketAgent) getStringField(m map[string]interface{}, field string) string {
	if val, ok := m[field]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

// DriftItem represents a single configuration drift
type DriftItem struct {
	DriftType     string      `json:"drift_type"`     // "added", "removed", "modified"
	ResourceType  string      `json:"resource_type"`  // "iptables_rule"
	ResourcePath  string      `json:"resource_path"`  // "firewall_config.iptables.ipv4_rules"
	ExpectedValue interface{} `json:"expected_value"` // Baseline value
	ActualValue   interface{} `json:"actual_value"`   // Current value
}

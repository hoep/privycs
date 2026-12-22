package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// FirewallConfig represents complete firewall configuration
type FirewallConfig struct {
	Mode     string          `json:"mode"` // always "iptables"
	Iptables *IptablesConfig `json:"iptables,omitempty"`
}

// IptablesConfig represents iptables configuration
type IptablesConfig struct {
	IPv4Rules []IptablesRule  `json:"ipv4_rules"`
	IPv6Rules []IptablesRule  `json:"ipv6_rules"`
	Persist   IptablesPersist `json:"persist"`
}

// IptablesRule represents a single iptables rule
type IptablesRule struct {
	Chain           string `json:"chain"`
	InInterface     string `json:"in_interface,omitempty"`
	OutInterface    string `json:"out_interface,omitempty"`
	Protocol        string `json:"protocol,omitempty"`
	Source          string `json:"source,omitempty"`
	Destination     string `json:"destination,omitempty"`
	SourcePort      string `json:"source_port,omitempty"`
	DestinationPort string `json:"destination_port,omitempty"`
	Action          string `json:"action"`
	Rule            string `json:"rule,omitempty"` // Raw rule string (fallback)
	Comment         string `json:"comment,omitempty"`
}

// IptablesPersist represents iptables persistence configuration
type IptablesPersist struct {
	Enabled bool   `json:"enabled"`
	Method  string `json:"method"` // iptables-persistent, netfilter-persistent
	Path    string `json:"path"`
}

// NFTablesConfig represents nftables configuration (future)
type NFTablesConfig struct {
	Enabled bool `json:"enabled"`
}

// applyFirewallConfig applies firewall configuration (iptables only)
// Returns: changesApplied (for logging), error
// Sets w.lastFirewallAppliedState for reportActualState
func (w *WebSocketAgent) applyFirewallConfig(desiredState json.RawMessage) (map[string]interface{}, error) {
	var config FirewallConfig

	if err := json.Unmarshal(desiredState, &config); err != nil {
		return nil, fmt.Errorf("failed to parse firewall config: %w", err)
	}

	changesApplied := make(map[string]interface{})

	// Apply iptables rules
	if config.Iptables != nil {
		logger.Info("Applying iptables configuration: %d IPv4 rules, %d IPv6 rules",
			len(config.Iptables.IPv4Rules), len(config.Iptables.IPv6Rules))
		iptablesChanges, err := w.applyIptablesConfig(config.Iptables)
		if err != nil {
			return changesApplied, fmt.Errorf("iptables: %w", err)
		}
		changesApplied["iptables"] = iptablesChanges
		logger.Info("Applied iptables configuration")

		// Build applied_state with actual active rules
		activeIPv4, ok := iptablesChanges["ipv4_rules_active"].([]IptablesRule)
		if !ok || activeIPv4 == nil {
			activeIPv4 = []IptablesRule{} // Ensure empty array, not nil
		}
		activeIPv6, ok := iptablesChanges["ipv6_rules_active"].([]IptablesRule)
		if !ok || activeIPv6 == nil {
			activeIPv6 = []IptablesRule{} // Ensure empty array, not nil
		}

		appliedState := map[string]interface{}{
			"mode": "iptables",
			"iptables": map[string]interface{}{
				"ipv4_rules": activeIPv4,
				"ipv6_rules": activeIPv6,
			},
		}

		// Store for use in reportActualState
		appliedStateJSON, _ := json.Marshal(appliedState)
		w.lastFirewallAppliedState = appliedStateJSON

	} else {
		logger.Warning("No iptables configuration provided")
	}

	return changesApplied, nil
}

// IPTABLES MANAGEMENT
// ============================================================================

// applyIptablesConfig applies iptables configuration
func (w *WebSocketAgent) applyIptablesConfig(config *IptablesConfig) (map[string]interface{}, error) {
	changes := make(map[string]interface{})

	// The IPv4 rules as they are now: a failed IPv6 apply puts them back, so
	// a save is applied completely or not at all.
	ipv4Before := snapshotUserChains("iptables")

	// Apply IPv4 rules (replaces all existing rules)
	logger.Info("Applying %d iptables IPv4 rules (replacing existing)", len(config.IPv4Rules))
	ipv4Applied, err := w.replaceIptablesRules("iptables", config.IPv4Rules)
	if err != nil {
		return changes, fmt.Errorf("failed to apply IPv4 rules: %w", err)
	}
	changes["ipv4_rules_applied"] = ipv4Applied

	// Apply IPv6 rules (replaces all existing rules)
	logger.Info("Applying %d iptables IPv6 rules (replacing existing)", len(config.IPv6Rules))
	ipv6Applied, err := w.replaceIptablesRules("ip6tables", config.IPv6Rules)
	if err != nil {
		if rerr := restoreUserChains("iptables", ipv4Before); rerr != nil {
			return changes, fmt.Errorf("failed to apply IPv6 rules: %w; restoring the previous IPv4 rules failed: %v", err, rerr)
		}
		return changes, fmt.Errorf("failed to apply IPv6 rules: %w; the previous IPv4 rules were restored", err)
	}
	changes["ipv6_rules_applied"] = ipv6Applied

	// Make rules persistent if requested
	if config.Persist.Enabled {
		if err := w.makeIptablesPersistent(config.Persist.Method); err != nil {
			logger.Warning("Failed to make iptables rules persistent: %v", err)
			changes["persistence"] = "failed"
		} else {
			changes["persistence"] = "success"
		}
	}

	// Read back active rules from system
	logger.Info("Reading active iptables rules from system")
	activeIPv4Rules, err := w.getActiveIptablesRules("iptables")
	if err != nil {
		logger.Warning("Failed to read active IPv4 rules: %v", err)
		activeIPv4Rules = []IptablesRule{} // Empty array instead of nil
	}
	changes["ipv4_rules_active"] = activeIPv4Rules
	logger.Info("Read %d active IPv4 rules", len(activeIPv4Rules))

	activeIPv6Rules, err := w.getActiveIptablesRules("ip6tables")
	if err != nil {
		logger.Warning("Failed to read active IPv6 rules: %v", err)
		activeIPv6Rules = []IptablesRule{} // Empty array instead of nil
	}
	changes["ipv6_rules_active"] = activeIPv6Rules
	logger.Info("Read %d active IPv6 rules", len(activeIPv6Rules))

	return changes, nil
}

// userFirewallChains are the chains the per-agent Firewall page owns. Its
// rules live there, jumped to from the top of the built-in chain, so a save
// replaces exactly these rules.
var userFirewallChains = map[string]string{
	"INPUT":   "PRIVYCS-USER-INPUT",
	"FORWARD": "PRIVYCS-USER-FORWARD",
	"OUTPUT":  "PRIVYCS-USER-OUTPUT",
}

// replaceIptablesRules replaces the Firewall page's rules.
//
// Until v0.9.6.39 it flushed the built-in INPUT, FORWARD and OUTPUT chains and
// set their policies to ACCEPT, then re-added only the page's rules. Every
// rule other parts of Privycs keep there went with it: CrowdSec jumps, VPN
// forwarding, per-client access rules, port forwards, DNS enforcement. Now
// only the page's own chains are flushed, and policies are left alone.
func (w *WebSocketAgent) replaceIptablesRules(command string, rules []IptablesRule) ([]string, error) {
	if err := security.ValidateCommand(command); err != nil {
		return nil, fmt.Errorf("command validation failed for %s: %w", command, err)
	}
	run := func(args ...string) error { return runIptables(command, args...) }

	// The page's rules as they are now, put back when the new set fails
	// part-way (the chains are flushed below, so a failed rule used to leave
	// the site with neither the old nor the new rules).
	before := snapshotUserChains(command)
	restoreAfter := func(cause error) error {
		if rerr := restoreUserChains(command, before); rerr != nil {
			return fmt.Errorf("%w; restoring the previous rules failed: %v", cause, rerr)
		}
		return fmt.Errorf("%w; the previous rules were restored", cause)
	}

	for _, builtin := range []string{"INPUT", "FORWARD", "OUTPUT"} {
		uc := userFirewallChains[builtin]
		_ = run("-N", uc) // fails when it exists already
		if err := run("-F", uc); err != nil {
			return nil, restoreAfter(fmt.Errorf("prepare chain %s: %w", uc, err))
		}
		// The jump goes below the ban rules (CrowdSec and other ipset DROPs):
		// at position 1 it sat above them, so an ACCEPT on this page let a
		// banned address through.
		listing, _ := execCommand(command, "-S", builtin).Output() // #nosec G204 -- command validated above, chain is a constant
		pos, jumpPos := userChainJumpPosition(string(listing), uc)
		if jumpPos > 0 && jumpPos < pos {
			_ = run("-D", builtin, "-j", uc)
			pos--
			jumpPos = 0
		}
		if jumpPos == 0 {
			if err := run("-I", builtin, strconv.Itoa(pos), "-j", uc); err != nil {
				return nil, restoreAfter(fmt.Errorf("jump %s -> %s: %w", builtin, uc, err))
			}
		}
	}

	mapped := make([]IptablesRule, 0, len(rules))
	for _, r := range rules {
		if uc, ok := userFirewallChains[r.Chain]; ok {
			// Earlier versions put the page's rules straight into the built-in
			// chain; remove such copies so the rule is not there twice.
			for i := 0; i < 10; i++ {
				if run(append([]string{"-D", r.Chain}, iptablesRuleSpec(r)...)...) != nil {
					break
				}
			}
			r.Chain = uc
		}
		mapped = append(mapped, r)
	}

	applied, err := w.applyIptablesRules(command, mapped)
	if err != nil {
		return nil, restoreAfter(fmt.Errorf("failed to apply the firewall page rules: %w", err))
	}
	logger.Info("Replaced %s Firewall page rules: %d applied in the PRIVYCS-USER chains", command, len(applied))
	return applied, nil
}

// iptablesRuleSpec is the rule's arguments after "-A <chain>".
func iptablesRuleSpec(rule IptablesRule) []string {
	if rule.Rule != "" {
		return strings.Fields(rule.Rule)
	}
	var args []string
	if rule.InInterface != "" {
		args = append(args, "-i", rule.InInterface)
	}
	if rule.OutInterface != "" {
		args = append(args, "-o", rule.OutInterface)
	}
	if rule.Protocol != "" {
		args = append(args, "-p", rule.Protocol)
	}
	if rule.Source != "" {
		args = append(args, "-s", rule.Source)
	}
	if rule.Destination != "" {
		args = append(args, "-d", rule.Destination)
	}
	if rule.SourcePort != "" {
		args = append(args, "--sport", rule.SourcePort)
	}
	if rule.DestinationPort != "" {
		args = append(args, "--dport", rule.DestinationPort)
	}
	if rule.Action != "" {
		args = append(args, "-j", strings.ToUpper(rule.Action))
	}
	if rule.Comment != "" {
		args = append(args, "-m", "comment", "--comment", rule.Comment)
	}
	return args
}

// applyIptablesRules applies iptables rules (IPv4 or IPv6)
func (w *WebSocketAgent) applyIptablesRules(command string, rules []IptablesRule) ([]string, error) {
	var applied []string

	// Validate command (iptables or ip6tables)
	if err := security.ValidateCommand(command); err != nil {
		return nil, fmt.Errorf("command validation failed for %s: %w", command, err)
	}

	for i, rule := range rules {
		// Use raw rule if provided (backward compatibility)
		if rule.Rule != "" {
			args := append([]string{command, "-A", rule.Chain}, strings.Fields(rule.Rule)...)

			// Validate all arguments
			if err := security.ValidateArguments(args); err != nil {
				return applied, fmt.Errorf("argument validation failed for rule %d: %w", i, err)
			}

			cmd := execCommand(args[0], args[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
			output, err := cmd.CombinedOutput()
			if err != nil {
				return applied, fmt.Errorf("failed to apply rule %d: %w (output: %s)", i, err, string(output))
			}
			applied = append(applied, rule.Rule)
			logger.Info("Applied %s rule: %s", command, rule.Rule)
			continue
		}

		// Build structured rule (same arguments a removal uses)
		args := append([]string{command, "-A", rule.Chain}, iptablesRuleSpec(rule)...)

		// Validate all arguments
		if err := security.ValidateArguments(args); err != nil {
			return applied, fmt.Errorf("argument validation failed for rule %d: %w", i, err)
		}

		cmd := execCommand(args[0], args[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
		output, err := cmd.CombinedOutput()
		if err != nil {
			return applied, fmt.Errorf("failed to apply rule %d: %w (output: %s)", i, err, string(output))
		}

		ruleStr := strings.Join(args[3:], " ") // Skip "iptables -A CHAIN"
		applied = append(applied, ruleStr)
		logger.Info("Applied %s rule to %s: %s", command, rule.Chain, ruleStr)
	}

	return applied, nil
}

// makeIptablesPersistent makes iptables rules persistent across reboots
func (w *WebSocketAgent) makeIptablesPersistent(method string) error {
	// Try iptables-save based persistence
	if method == "" || method == "iptables-persistent" {
		// Save IPv4 rules (capture output, write via tee as argument — no shell interpolation)
		saveCmd := execCommand("iptables-save")
		ipv4Rules, err := saveCmd.Output()
		if err != nil {
			logger.Warning("Failed to run iptables-save: %v", err)
		} else {
			writeCmd := execCommand("tee", "/etc/iptables/rules.v4")
			writeCmd.Stdin = strings.NewReader(string(ipv4Rules))
			writeCmd.Stdout = nil
			if output, err := writeCmd.CombinedOutput(); err != nil {
				logger.Warning("Failed to save IPv4 iptables rules: %v (output: %s)", err, string(output))
			} else {
				logger.Info("IPv4 iptables rules saved to /etc/iptables/rules.v4")
			}
		}

		// Save IPv6 rules
		save6Cmd := execCommand("ip6tables-save")
		ipv6Rules, err := save6Cmd.Output()
		if err != nil {
			logger.Warning("Failed to run ip6tables-save: %v", err)
		} else {
			write6Cmd := execCommand("tee", "/etc/iptables/rules.v6")
			write6Cmd.Stdin = strings.NewReader(string(ipv6Rules))
			write6Cmd.Stdout = nil
			if output, err := write6Cmd.CombinedOutput(); err != nil {
				logger.Warning("Failed to save IPv6 iptables rules: %v (output: %s)", err, string(output))
			} else {
				logger.Info("IPv6 iptables rules saved to /etc/iptables/rules.v6")
			}
		}

		// The rules match on ipsets; without them the boot restore fails.
		persistIPSets()
	}

	// Try netfilter-persistent service
	if method == "netfilter-persistent" {
		cmd := execCommand("netfilter-persistent", "save")
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Warning("netfilter-persistent save failed: %v (output: %s)", err, string(output))
		} else {
			logger.Info("iptables rules saved via netfilter-persistent")
		}
	}

	return nil
}

// getActiveIptablesRules retrieves currently active iptables rules from the system
func (w *WebSocketAgent) getActiveIptablesRules(command string) ([]IptablesRule, error) {
	var rules []IptablesRule

	// Get all rules in save format (easier to parse)
	cmd := execCommand(command, "-S")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get %s rules: %w (output: %s)", command, err, string(output))
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines and policy lines (-P)
		if line == "" || strings.HasPrefix(line, "-P ") || strings.HasPrefix(line, "#") {
			continue
		}

		// Only process append rules (-A)
		if !strings.HasPrefix(line, "-A ") {
			continue
		}

		// Parse the rule
		rule := w.parseIptablesRule(line)
		if rule != nil {
			rules = append(rules, *rule)
		}
	}

	return rules, nil
}

// getCurrentFirewallRules reads current iptables rules from system
func (w *WebSocketAgent) getCurrentFirewallRules() ([]IptablesRule, []IptablesRule) {
	// Read current iptables rules from system
	ipv4Rules, err := w.getActiveIptablesRules("iptables")
	if err != nil {
		logger.Error("Failed to read active IPv4 rules: %v", err)
		ipv4Rules = []IptablesRule{}
	}

	ipv6Rules, err := w.getActiveIptablesRules("ip6tables")
	if err != nil {
		logger.Error("Failed to read active IPv6 rules: %v", err)
		ipv6Rules = []IptablesRule{}
	}

	return ipv4Rules, ipv6Rules
}

// handleGetActiveFirewallRules handles requests to get current iptables rules from system
func (w *WebSocketAgent) handleGetActiveFirewallRules(msg GatewayMessage) {
	requestID, _ := msg.Data["request_id"].(string)

	logger.Info("Received request to get active firewall rules (request_id: %s)", requestID)

	// Read current iptables rules from system
	ipv4Rules, err := w.getActiveIptablesRules("iptables")
	if err != nil {
		logger.Error("Failed to read active IPv4 rules: %v", err)
		ipv4Rules = []IptablesRule{}
	}

	ipv6Rules, err := w.getActiveIptablesRules("ip6tables")
	if err != nil {
		logger.Error("Failed to read active IPv6 rules: %v", err)
		ipv6Rules = []IptablesRule{}
	}

	logger.Info("Read %d IPv4 rules and %d IPv6 rules from system (before filtering)", len(ipv4Rules), len(ipv6Rules))

	// CRITICAL: Filter out dynamically managed rules (WireGuard, CrowdSec, Docker, etc.)
	// These should NOT be adopted into static config as they break server connectivity
	ipv4Rules = filterDynamicFirewallRules(ipv4Rules)
	ipv6Rules = filterDynamicFirewallRules(ipv6Rules)

	logger.Info("After filtering: %d IPv4 rules and %d IPv6 rules (safe for adoption)", len(ipv4Rules), len(ipv6Rules))

	// Send response back to gateway
	response := GatewayMessage{
		Type: "active_firewall_rules_response",
		Data: map[string]interface{}{
			"request_id": requestID,
			"mode":       "iptables",
			"ipv4_rules": ipv4Rules,
			"ipv6_rules": ipv6Rules,
			"read_at":    time.Now().Format(time.RFC3339),
		},
	}

	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send active firewall rules response: %v", err)
		return
	}

	logger.Info("Sent active firewall rules response (request_id: %s)", requestID)
}

// handleRemoveFirewallRule handles requests to remove a specific iptables rule
func (w *WebSocketAgent) handleRemoveFirewallRule(msg GatewayMessage) {
	requestID, _ := msg.Data["request_id"].(string)
	command, _ := msg.Data["command"].(string) // iptables or ip6tables
	ruleData, _ := msg.Data["rule"].(map[string]interface{})

	logger.Info("Received request to remove firewall rule (request_id: %s, command: %s)", requestID, command)

	// Build iptables delete command from rule structure
	args := []string{command, "-D"} // Use -D for delete instead of -A for append

	// Extract rule fields
	chain, _ := ruleData["chain"].(string)
	if chain == "" {
		chain = "INPUT"
	}
	args = append(args, chain)

	// Add rule parameters in correct order
	if inInterface, ok := ruleData["in_interface"].(string); ok && inInterface != "" {
		args = append(args, "-i", inInterface)
	}
	if outInterface, ok := ruleData["out_interface"].(string); ok && outInterface != "" {
		args = append(args, "-o", outInterface)
	}
	if protocol, ok := ruleData["protocol"].(string); ok && protocol != "" {
		args = append(args, "-p", protocol)
	}
	if source, ok := ruleData["source"].(string); ok && source != "" {
		args = append(args, "-s", source)
	}
	if destination, ok := ruleData["destination"].(string); ok && destination != "" {
		args = append(args, "-d", destination)
	}
	if sourcePort, ok := ruleData["source_port"].(string); ok && sourcePort != "" {
		args = append(args, "--sport", sourcePort)
	}
	if destinationPort, ok := ruleData["destination_port"].(string); ok && destinationPort != "" {
		args = append(args, "--dport", destinationPort)
	}
	if action, ok := ruleData["action"].(string); ok && action != "" {
		args = append(args, "-j", strings.ToUpper(action))
	}
	if comment, ok := ruleData["comment"].(string); ok && comment != "" {
		args = append(args, "-m", "comment", "--comment", comment)
	}

	logger.Info("Executing: sudo %s", strings.Join(args, " "))

	// Validate command
	if err := security.ValidateCommand(command); err != nil {
		errorMessage := fmt.Sprintf("command validation failed: %v", err)
		logger.Error("%s", errorMessage)

		// Send error response
		response := GatewayMessage{
			Type: "remove_firewall_rule_response",
			Data: map[string]interface{}{
				"request_id": requestID,
				"success":    false,
				"error":      errorMessage,
				"rule":       ruleData,
			},
		}
		if err := w.sendMessage(response); err != nil {
			logger.Error("Failed to send error response for rule parsing failure: %v", err)
		}
		return
	}

	// Validate arguments
	if err := security.ValidateArguments(args); err != nil {
		errorMessage := fmt.Sprintf("argument validation failed: %v", err)
		logger.Error("%s", errorMessage)

		// Send error response
		response := GatewayMessage{
			Type: "remove_firewall_rule_response",
			Data: map[string]interface{}{
				"request_id": requestID,
				"success":    false,
				"error":      errorMessage,
				"rule":       ruleData,
			},
		}
		if err := w.sendMessage(response); err != nil {
			logger.Error("Failed to send error response for validation failure: %v", err)
		}
		return
	}

	// Execute the delete command
	cmd := execCommand(args[0], args[1:]...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.CombinedOutput()

	var success bool
	var errorMessage string

	if err != nil {
		logger.Error("Failed to remove firewall rule: %v (output: %s)", err, string(output))
		errorMessage = fmt.Sprintf("Failed to remove rule: %v (output: %s)", err, string(output))
		success = false
	} else {
		logger.Info("Firewall rule removed successfully")
		success = true

		// Update baseline: Read current iptables rules and set as new baseline
		ipv4Rules, ipv6Rules := w.getCurrentFirewallRules()
		newBaseline := map[string]interface{}{
			"mode": "iptables",
			"iptables": map[string]interface{}{
				"ipv4_rules": ipv4Rules,
				"ipv6_rules": ipv6Rules,
			},
		}

		// Update baseline in agent memory
		newBaselineJSON, _ := json.Marshal(newBaseline)
		w.lastFirewallAppliedState = newBaselineJSON
		logger.Info("Updated local firewall baseline after rule deletion (%d IPv4 rules, %d IPv6 rules)", len(ipv4Rules), len(ipv6Rules))

		// Report updated baseline to gateway (for database update)
		w.reportActualState("firewall_config", newBaselineJSON, "success", 0, map[string]interface{}{
			"action":       "rule_deleted",
			"ipv4_rules":   len(ipv4Rules),
			"ipv6_rules":   len(ipv6Rules),
			"deleted_rule": ruleData,
		}, "", "")

		// Trigger immediate drift check to resolve any existing drift
		go func() {
			time.Sleep(500 * time.Millisecond) // Small delay to ensure gateway processed the baseline update
			logger.Info("Triggering immediate drift check after rule deletion")
			w.checkFirewallDrift()
		}()
	}

	// Send response back to gateway
	response := GatewayMessage{
		Type: "remove_firewall_rule_response",
		Data: map[string]interface{}{
			"request_id": requestID,
			"success":    success,
			"error":      errorMessage,
			"rule":       ruleData,
		},
	}

	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send remove firewall rule response: %v", err)
		return
	}

	logger.Info("Sent remove firewall rule response (request_id: %s, success: %v)", requestID, success)
}

// filterDynamicFirewallRules filters out dynamically managed rules that should NOT be adopted
// These rules are managed by external systems (WireGuard, CrowdSec, Docker) and adopting
// them into static config causes server lockout when they are flushed and reapplied
func filterDynamicFirewallRules(rules []IptablesRule) []IptablesRule {
	filtered := make([]IptablesRule, 0, len(rules))
	var filteredCount int

	for _, rule := range rules {
		shouldFilter := false
		filterReason := ""

		// Filter WireGuard interface rules (wg*, postrouting/nat rules)
		if strings.HasPrefix(rule.InInterface, "wg") ||
			strings.HasPrefix(rule.OutInterface, "wg") ||
			strings.Contains(rule.Rule, " wg") {
			shouldFilter = true
			filterReason = "WireGuard interface rule"
		}

		// Filter NAT/MASQUERADE rules (typically managed by VPN systems)
		if rule.Chain == "POSTROUTING" ||
			strings.Contains(rule.Action, "MASQUERADE") ||
			strings.Contains(rule.Action, "SNAT") ||
			strings.Contains(rule.Action, "DNAT") {
			shouldFilter = true
			filterReason = "NAT/MASQUERADE rule (VPN-managed)"
		}

		// Filter CrowdSec ipset-based rules
		if strings.Contains(rule.Rule, "crowdsec") ||
			strings.Contains(strings.ToLower(rule.Rule), "crowdsec-blacklists") ||
			strings.Contains(strings.ToLower(rule.Rule), "crowdsec6-blacklists") ||
			strings.Contains(rule.Rule, "match-set") {
			shouldFilter = true
			filterReason = "CrowdSec ipset rule"
		}

		// Filter Docker-managed chains
		if strings.HasPrefix(rule.Chain, "DOCKER") ||
			strings.Contains(rule.Rule, "docker") {
			shouldFilter = true
			filterReason = "Docker-managed rule"
		}

		// Filter system default rules that are auto-created
		if strings.Contains(rule.Comment, "systemd") ||
			strings.Contains(rule.Comment, "auto-generated") {
			shouldFilter = true
			filterReason = "Auto-generated system rule"
		}

		if shouldFilter {
			logger.Debug("Excluding %s: %s (chain: %s)", filterReason, rule.Rule, rule.Chain)
			filteredCount++
			continue
		}

		// Keep this rule - it's safe to adopt
		filtered = append(filtered, rule)
	}

	if filteredCount > 0 {
		logger.Info("Filtered %d dynamic firewall rules (unsafe for adoption)", filteredCount)
		logger.Info("Remaining %d rules are safe for static configuration", len(filtered))
	}

	return filtered
}

// parseIptablesRule parses an iptables rule from save format
func (w *WebSocketAgent) parseIptablesRule(line string) *IptablesRule {
	// Remove "-A " prefix
	line = strings.TrimPrefix(line, "-A ")

	// Quote-aware: iptables -S prints a comment with spaces as one quoted
	// argument ("ui fw test"); splitting on spaces kept only its first word,
	// and adopting such a rule into the configuration stored that word.
	parts := splitIptablesArgs(line)
	if len(parts) < 2 {
		return nil
	}

	rule := &IptablesRule{
		Chain: parts[0],
		Rule:  line, // Keep raw rule for reference
	}

	// Parse structured fields
	for i := 1; i < len(parts); i++ {
		switch parts[i] {
		case "-i":
			if i+1 < len(parts) {
				rule.InInterface = parts[i+1]
				i++
			}
		case "-o":
			if i+1 < len(parts) {
				rule.OutInterface = parts[i+1]
				i++
			}
		case "-p":
			if i+1 < len(parts) {
				rule.Protocol = parts[i+1]
				i++
			}
		case "-s":
			if i+1 < len(parts) {
				rule.Source = parts[i+1]
				i++
			}
		case "-d":
			if i+1 < len(parts) {
				rule.Destination = parts[i+1]
				i++
			}
		case "--sport":
			if i+1 < len(parts) {
				rule.SourcePort = parts[i+1]
				i++
			}
		case "--dport":
			if i+1 < len(parts) {
				rule.DestinationPort = parts[i+1]
				i++
			}
		case "-j":
			if i+1 < len(parts) {
				rule.Action = parts[i+1]
				i++
			}
		case "--comment":
			if i+1 < len(parts) {
				// Remove quotes from comment
				rule.Comment = strings.Trim(parts[i+1], "\"")
				i++
			}
		}
	}

	return rule
}

// splitIptablesArgs splits an iptables -S rule line into its arguments,
// keeping a double-quoted argument (with its quotes) as one, as iptables -S
// prints it; a backslash escapes the next character inside quotes.
func splitIptablesArgs(line string) []string {
	var args []string
	var cur strings.Builder
	inQuotes, escaped, started := false, false, false
	for _, r := range line {
		switch {
		case escaped:
			cur.WriteRune(r)
			escaped = false
		case inQuotes && r == '\\':
			escaped = true
		case r == '"':
			inQuotes = !inQuotes
			cur.WriteRune(r)
			started = true
		case !inQuotes && (r == ' ' || r == '\t'):
			if started {
				args = append(args, cur.String())
				cur.Reset()
				started = false
			}
		default:
			cur.WriteRune(r)
			started = true
		}
	}
	if started {
		args = append(args, cur.String())
	}
	return args
}

// userChainJumpPosition reads `iptables -S <chain>` and returns the rule
// position to insert the jump to userChain at -- just below the last ipset
// DROP (CrowdSec bans), else 1 -- and the jump's current position (0 when it
// is not there). Positions count rules from 1; -P and -N lines are skipped.
func userChainJumpPosition(listing, userChain string) (insertAt, jumpAt int) {
	insertAt = 1
	n := 0
	for _, line := range strings.Split(listing, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "-A ") {
			continue
		}
		n++
		if strings.Contains(line, "--match-set") && strings.HasSuffix(line, "-j DROP") {
			insertAt = n + 1
		}
		if strings.HasSuffix(line, "-j "+userChain) && jumpAt == 0 {
			jumpAt = n
		}
	}
	return insertAt, jumpAt
}

// runIptables runs one validated iptables/ip6tables command.
func runIptables(command string, args ...string) error {
	full := append([]string{command}, args...)
	if err := security.ValidateArguments(full); err != nil {
		return err
	}
	out, err := execCommand(full[0], full[1:]...).CombinedOutput() // #nosec G204 -- arguments validated by security.ValidateArguments
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// snapshotUserChains reads the rules of the Firewall page's chains, as the
// "-A ..." lines iptables -S prints. A chain that does not exist yet has none.
func snapshotUserChains(command string) map[string][]string {
	snap := make(map[string][]string, len(userFirewallChains))
	for _, uc := range userFirewallChains {
		out, err := execCommand(command, "-S", uc).Output() // #nosec G204 -- command is iptables/ip6tables, chain is a constant
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(line, "-A ") {
				snap[uc] = append(snap[uc], line)
			}
		}
	}
	return snap
}

// restoreUserChains puts the page's chains back to a snapshot.
func restoreUserChains(command string, snap map[string][]string) error {
	var failed []string
	for _, uc := range userFirewallChains {
		_ = runIptables(command, "-N", uc) // fails when it exists already
		if err := runIptables(command, "-F", uc); err != nil {
			failed = append(failed, fmt.Sprintf("flush %s: %v", uc, err))
			continue
		}
		for _, line := range snap[uc] {
			args := splitIptablesArgs(line)
			for i := range args {
				args[i] = unquoteIptablesArg(args[i])
			}
			if err := runIptables(command, args...); err != nil {
				failed = append(failed, fmt.Sprintf("%s: %v", line, err))
			}
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("%s", strings.Join(failed, "; "))
	}
	logger.Info("Restored the previous %s Firewall page rules", command)
	return nil
}

// unquoteIptablesArg removes the double quotes iptables -S puts around an
// argument with spaces (a comment); the quotes are not part of the value.
func unquoteIptablesArg(a string) string {
	if len(a) >= 2 && a[0] == '"' && a[len(a)-1] == '"' {
		return a[1 : len(a)-1]
	}
	return a
}

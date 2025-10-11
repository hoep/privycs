package main

import (
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"strings"
	"time"
)

// filterSystemManagedRules filters out rules managed by external systems (CrowdSec, Docker, etc.)
// These rules are dynamically managed and should not be considered drift
func filterSystemManagedRules(rules []IptablesRule) []IptablesRule {
	filtered := make([]IptablesRule, 0, len(rules))

	for _, rule := range rules {
		// Skip CrowdSec-managed rules (ipset-based blocking)
		if strings.Contains(rule.Rule, "crowdsec") ||
			strings.Contains(strings.ToLower(rule.Rule), "crowdsec-blacklists") ||
			strings.Contains(strings.ToLower(rule.Rule), "crowdsec6-blacklists") {
			log.Printf("[DEBUG] Filtering CrowdSec rule from drift detection: %s", rule.Rule)
			continue
		}

		// Skip Docker-managed chains
		if strings.HasPrefix(rule.Chain, "DOCKER") {
			log.Printf("[DEBUG] Filtering Docker chain rule from drift detection: %s (chain: %s)", rule.Rule, rule.Chain)
			continue
		}

		// Keep this rule
		filtered = append(filtered, rule)
	}

	if len(filtered) != len(rules) {
		log.Printf("[INFO] Filtered %d system-managed rules from drift detection (%d → %d)",
			len(rules)-len(filtered), len(rules), len(filtered))
	}

	return filtered
}

// startFirewallMonitoring starts periodic firewall drift detection
func (w *WebSocketAgent) startFirewallMonitoring(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("[INFO] Firewall drift detection started (checking every %v)", interval)

	for {
		select {
		case <-ticker.C:
			log.Printf("[DEBUG] Firewall drift detection: Running periodic check")
			w.checkFirewallDrift()
		case <-w.stopCh:
			log.Printf("[INFO] Firewall drift detection stopped")
			return
		}
	}
}

// checkFirewallDrift compares current iptables rules with last known state
func (w *WebSocketAgent) checkFirewallDrift() {
	// First: Ensure CrowdSec ipset infrastructure exists (if installed and in ipset mode)
	w.ensureCrowdSecInfrastructure()

	// Skip if we don't have a baseline state yet
	if len(w.lastFirewallAppliedState) == 0 {
		log.Printf("[DEBUG] Firewall drift detection: No baseline state yet, skipping check")
		return
	}

	// Get current rules and build state
	currentState, err := w.getCurrentFirewallState()
	if err != nil {
		log.Printf("[WARNING] Failed to get current firewall state: %v", err)
		return
	}

	// Parse baseline state
	var baselineState map[string]interface{}
	if err := json.Unmarshal(w.lastFirewallAppliedState, &baselineState); err != nil {
		log.Printf("[ERROR] Failed to parse baseline firewall state: %v", err)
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
		log.Printf("[WARNING] Firewall drift detected: %d change(s) found", len(driftItems))
	} else {
		log.Printf("[DEBUG] Firewall drift detection: No drift detected, firewall state matches baseline")
	}
	w.reportFirewallDrift(driftItems)
}

// compareFirewallStates compares two firewall states and returns drift items
func (w *WebSocketAgent) compareFirewallStates(baseline, current map[string]interface{}) []DriftItem {
	var driftItems []DriftItem

	// Extract iptables sections
	baselineIPTables, _ := baseline["iptables"].(map[string]interface{})
	currentIPTables, _ := current["iptables"].(map[string]interface{})

	// Compare IPv4 rules
	baselineIPv4, _ := baselineIPTables["ipv4_rules"].([]interface{})
	currentIPv4, _ := currentIPTables["ipv4_rules"].([]interface{})
	driftItems = append(driftItems, w.compareRuleSets(baselineIPv4, currentIPv4, "ipv4_rules")...)

	// Compare IPv6 rules
	baselineIPv6, _ := baselineIPTables["ipv6_rules"].([]interface{})
	currentIPv6, _ := currentIPTables["ipv6_rules"].([]interface{})
	driftItems = append(driftItems, w.compareRuleSets(baselineIPv6, currentIPv6, "ipv6_rules")...)

	return driftItems
}

// compareRuleSets compares two sets of iptables rules
func (w *WebSocketAgent) compareRuleSets(baseline, current []interface{}, ruleType string) []DriftItem {
	log.Printf("[DEBUG] compareRuleSets(%s): baseline=%d items, current=%d items", ruleType, len(baseline), len(current))

	baselineMap := w.buildRuleMap(baseline, "Baseline")
	currentMap := w.buildRuleMap(current, "Current")

	var driftItems []DriftItem
	driftItems = append(driftItems, w.findAddedRules(baselineMap, currentMap, ruleType)...)
	driftItems = append(driftItems, w.findRemovedRules(baselineMap, currentMap, ruleType)...)
	driftItems = append(driftItems, w.findModifiedRules(baselineMap, currentMap, ruleType)...)

	return driftItems
}

// buildRuleMap converts rule slice to map with rule string as key
func (w *WebSocketAgent) buildRuleMap(rules []interface{}, label string) map[string]interface{} {
	ruleMap := make(map[string]interface{})
	for _, rule := range rules {
		if ruleMapItem, ok := rule.(map[string]interface{}); ok {
			if ruleStr, ok := ruleMapItem["rule"].(string); ok {
				ruleMap[ruleStr] = rule
				log.Printf("[DEBUG] %s rule: %s", label, ruleStr)
			}
		}
	}
	return ruleMap
}

// findAddedRules finds rules in current but not in baseline
func (w *WebSocketAgent) findAddedRules(baselineMap, currentMap map[string]interface{}, ruleType string) []DriftItem {
	var driftItems []DriftItem
	for ruleStr, currentRule := range currentMap {
		if _, exists := baselineMap[ruleStr]; !exists {
			driftItems = append(driftItems, DriftItem{
				DriftType:     "added",
				ResourceType:  "iptables_rule",
				ResourcePath:  fmt.Sprintf("firewall_config.iptables.%s", ruleType),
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
				ResourcePath:  fmt.Sprintf("firewall_config.iptables.%s", ruleType),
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
					ResourcePath:  fmt.Sprintf("firewall_config.iptables.%s", ruleType),
					ExpectedValue: baselineRule,
					ActualValue:   currentRule,
				})
			}
		}
	}
	return driftItems
}

// reportFirewallDrift sends drift notification to gateway
func (w *WebSocketAgent) reportFirewallDrift(driftItems []DriftItem) {
	log.Printf("[INFO] Reporting %d firewall drift item(s) to gateway", len(driftItems))

	// Prepare drift report
	driftReport := map[string]interface{}{
		"module_name": "firewall_config",
		"drift_items": driftItems,
		"detected_at": time.Now().Format(time.RFC3339),
	}

	// Send via WebSocket (using sendMessage to avoid concurrent write panic)
	msg := GatewayMessage{
		Type: "drift_detected",
		Data: driftReport,
	}

	if err := w.sendMessage(msg); err != nil {
		log.Printf("[ERROR] Failed to send firewall drift report: %v", err)
		return
	}

	log.Printf("[SUCCESS] Firewall drift report sent to gateway")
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

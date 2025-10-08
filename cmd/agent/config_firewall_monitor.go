package main

import (
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"time"
)

// startFirewallMonitoring starts periodic firewall drift detection
func (w *WebSocketAgent) startFirewallMonitoring() {
	ticker := time.NewTicker(5 * time.Minute) // Check every 5 minutes
	defer ticker.Stop()

	log.Printf("[INFO] Firewall drift detection started (checking every 5 minutes)")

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
	// Skip if we don't have a baseline state yet
	if w.lastFirewallAppliedState == nil || len(w.lastFirewallAppliedState) == 0 {
		log.Printf("[DEBUG] Firewall drift detection: No baseline state yet, skipping check")
		return
	}

	// Read current iptables rules from system
	currentIPv4Rules, err := w.getActiveIptablesRules("iptables")
	if err != nil {
		log.Printf("[WARNING] Failed to read current IPv4 rules for drift detection: %v", err)
		return
	}

	currentIPv6Rules, err := w.getActiveIptablesRules("ip6tables")
	if err != nil {
		log.Printf("[WARNING] Failed to read current IPv6 rules for drift detection: %v", err)
		return
	}

	// Build current state - convert []IptablesRule to []interface{}
	ipv4RulesInterface := make([]interface{}, len(currentIPv4Rules))
	for i, rule := range currentIPv4Rules {
		ipv4RulesInterface[i] = map[string]interface{}{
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

	ipv6RulesInterface := make([]interface{}, len(currentIPv6Rules))
	for i, rule := range currentIPv6Rules {
		ipv6RulesInterface[i] = map[string]interface{}{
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

	currentState := map[string]interface{}{
		"mode": "iptables",
		"iptables": map[string]interface{}{
			"ipv4_rules": ipv4RulesInterface,
			"ipv6_rules": ipv6RulesInterface,
		},
	}

	// Parse baseline state
	var baselineState map[string]interface{}
	if err := json.Unmarshal(w.lastFirewallAppliedState, &baselineState); err != nil {
		log.Printf("[ERROR] Failed to parse baseline firewall state: %v", err)
		return
	}

	// Compare states and detect drift
	log.Printf("[DEBUG] Baseline state: %d IPv4 rules, %d IPv6 rules",
		len(currentIPv4Rules), len(currentIPv6Rules))
	log.Printf("[DEBUG] Baseline JSON: %s", string(w.lastFirewallAppliedState))
	log.Printf("[DEBUG] Current state: IPv4=%v, IPv6=%v", currentIPv4Rules, currentIPv6Rules)

	driftItems := w.compareFirewallStates(baselineState, currentState)

	if len(driftItems) > 0 {
		log.Printf("[WARNING] Firewall drift detected: %d change(s) found", len(driftItems))
		w.reportFirewallDrift(driftItems)
	} else {
		log.Printf("[DEBUG] Firewall drift detection: No drift detected, firewall state matches baseline")
	}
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
	var driftItems []DriftItem

	log.Printf("[DEBUG] compareRuleSets(%s): baseline=%d items, current=%d items", ruleType, len(baseline), len(current))

	// Convert to maps for easier comparison (using rule as key)
	baselineMap := make(map[string]interface{})
	currentMap := make(map[string]interface{})

	for _, rule := range baseline {
		if ruleMap, ok := rule.(map[string]interface{}); ok {
			if ruleStr, ok := ruleMap["rule"].(string); ok {
				baselineMap[ruleStr] = rule
				log.Printf("[DEBUG] Baseline rule: %s", ruleStr)
			}
		}
	}

	for _, rule := range current {
		if ruleMap, ok := rule.(map[string]interface{}); ok {
			if ruleStr, ok := ruleMap["rule"].(string); ok {
				currentMap[ruleStr] = rule
				log.Printf("[DEBUG] Current rule: %s", ruleStr)
			}
		}
	}

	// Find added rules (in current but not in baseline)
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

	// Find removed rules (in baseline but not in current)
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

	// Find modified rules (same rule string but different attributes)
	for ruleStr, baselineRule := range baselineMap {
		if currentRule, exists := currentMap[ruleStr]; exists {
			if !reflect.DeepEqual(baselineRule, currentRule) {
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
		"module_name":  "firewall_config",
		"drift_items":  driftItems,
		"detected_at":  time.Now().Format(time.RFC3339),
	}

	// Send via WebSocket
	msg := GatewayMessage{
		Type: "drift_detected",
		Data: driftReport,
	}

	if err := w.conn.WriteJSON(msg); err != nil {
		log.Printf("[ERROR] Failed to send firewall drift report: %v", err)
		return
	}

	log.Printf("[SUCCESS] Firewall drift report sent to gateway")
}

// DriftItem represents a single configuration drift
type DriftItem struct {
	DriftType     string      `json:"drift_type"`     // "added", "removed", "modified"
	ResourceType  string      `json:"resource_type"`  // "iptables_rule"
	ResourcePath  string      `json:"resource_path"`  // "firewall_config.iptables.ipv4_rules"
	ExpectedValue interface{} `json:"expected_value"` // Baseline value
	ActualValue   interface{} `json:"actual_value"`   // Current value
}

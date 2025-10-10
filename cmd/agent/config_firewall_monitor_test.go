package main

import (
	"encoding/json"
	"testing"
)

// TestFilterSystemManagedRules tests system-managed rule filtering
func TestFilterSystemManagedRules(t *testing.T) {
	tests := []struct {
		name     string
		rules    []IptablesRule
		expected int
	}{
		{
			name: "filter CrowdSec IPv4 rule",
			rules: []IptablesRule{
				{Chain: "INPUT", Rule: "INPUT -m set --match-set crowdsec-blacklists src -j DROP"},
				{Chain: "INPUT", Rule: "INPUT -s 10.0.0.1 -j ACCEPT"},
			},
			expected: 1,
		},
		{
			name: "filter CrowdSec IPv6 rule",
			rules: []IptablesRule{
				{Chain: "INPUT", Rule: "INPUT -m set --match-set crowdsec6-blacklists src -j DROP"},
				{Chain: "INPUT", Rule: "INPUT -s 10.0.0.1 -j ACCEPT"},
			},
			expected: 1,
		},
		{
			name: "filter Docker chain",
			rules: []IptablesRule{
				{Chain: "DOCKER", Rule: "DOCKER -d 172.17.0.2 -j ACCEPT"},
				{Chain: "INPUT", Rule: "INPUT -s 10.0.0.1 -j ACCEPT"},
			},
			expected: 1,
		},
		{
			name: "no filtering needed",
			rules: []IptablesRule{
				{Chain: "INPUT", Rule: "INPUT -s 10.0.0.1 -j ACCEPT"},
				{Chain: "INPUT", Rule: "INPUT -s 10.0.0.2 -j ACCEPT"},
			},
			expected: 2,
		},
		{
			name:     "empty rules",
			rules:    []IptablesRule{},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered := filterSystemManagedRules(tt.rules)
			if len(filtered) != tt.expected {
				t.Errorf("filterSystemManagedRules() = %d rules, want %d", len(filtered), tt.expected)
			}
		})
	}
}

// TestBuildRuleMap tests rule map building
func TestBuildRuleMap(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name     string
		rules    []interface{}
		expected int
	}{
		{
			name: "build map from valid rules",
			rules: []interface{}{
				map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
				map[string]interface{}{"rule": "INPUT -s 10.0.0.2 -j ACCEPT"},
			},
			expected: 2,
		},
		{
			name: "handle invalid rules",
			rules: []interface{}{
				map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
				map[string]interface{}{"invalid": "field"},
			},
			expected: 1,
		},
		{
			name:     "empty rules",
			rules:    []interface{}{},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ruleMap := w.buildRuleMap(tt.rules, "Test")
			if len(ruleMap) != tt.expected {
				t.Errorf("buildRuleMap() = %d rules, want %d", len(ruleMap), tt.expected)
			}
		})
	}
}

// TestFindAddedRules tests added rule detection
func TestFindAddedRules(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name        string
		baselineMap map[string]interface{}
		currentMap  map[string]interface{}
		ruleType    string
		expected    int
	}{
		{
			name: "detect added rule",
			baselineMap: map[string]interface{}{
				"INPUT -s 10.0.0.1 -j ACCEPT": map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
			},
			currentMap: map[string]interface{}{
				"INPUT -s 10.0.0.1 -j ACCEPT": map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
				"INPUT -s 10.0.0.2 -j ACCEPT": map[string]interface{}{"rule": "INPUT -s 10.0.0.2 -j ACCEPT"},
			},
			ruleType: "ipv4_rules",
			expected: 1,
		},
		{
			name: "no added rules",
			baselineMap: map[string]interface{}{
				"INPUT -s 10.0.0.1 -j ACCEPT": map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
			},
			currentMap: map[string]interface{}{
				"INPUT -s 10.0.0.1 -j ACCEPT": map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
			},
			ruleType: "ipv4_rules",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			driftItems := w.findAddedRules(tt.baselineMap, tt.currentMap, tt.ruleType)
			if len(driftItems) != tt.expected {
				t.Errorf("findAddedRules() = %d drift items, want %d", len(driftItems), tt.expected)
			}
		})
	}
}

// TestFindRemovedRules tests removed rule detection
func TestFindRemovedRules(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name        string
		baselineMap map[string]interface{}
		currentMap  map[string]interface{}
		ruleType    string
		expected    int
	}{
		{
			name: "detect removed rule",
			baselineMap: map[string]interface{}{
				"INPUT -s 10.0.0.1 -j ACCEPT": map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
				"INPUT -s 10.0.0.2 -j ACCEPT": map[string]interface{}{"rule": "INPUT -s 10.0.0.2 -j ACCEPT"},
			},
			currentMap: map[string]interface{}{
				"INPUT -s 10.0.0.1 -j ACCEPT": map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
			},
			ruleType: "ipv4_rules",
			expected: 1,
		},
		{
			name: "no removed rules",
			baselineMap: map[string]interface{}{
				"INPUT -s 10.0.0.1 -j ACCEPT": map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
			},
			currentMap: map[string]interface{}{
				"INPUT -s 10.0.0.1 -j ACCEPT": map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
			},
			ruleType: "ipv4_rules",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			driftItems := w.findRemovedRules(tt.baselineMap, tt.currentMap, tt.ruleType)
			if len(driftItems) != tt.expected {
				t.Errorf("findRemovedRules() = %d drift items, want %d", len(driftItems), tt.expected)
			}
		})
	}
}

// TestRulesAreEqual tests rule equality comparison
func TestRulesAreEqual(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name     string
		baseline interface{}
		current  interface{}
		expected bool
	}{
		{
			name: "identical rules",
			baseline: map[string]interface{}{
				"rule":   "INPUT -s 10.0.0.1 -j ACCEPT",
				"chain":  "INPUT",
				"action": "ACCEPT",
			},
			current: map[string]interface{}{
				"rule":   "INPUT -s 10.0.0.1 -j ACCEPT",
				"chain":  "INPUT",
				"action": "ACCEPT",
			},
			expected: true,
		},
		{
			name: "different actions",
			baseline: map[string]interface{}{
				"rule":   "INPUT -s 10.0.0.1 -j ACCEPT",
				"action": "ACCEPT",
			},
			current: map[string]interface{}{
				"rule":   "INPUT -s 10.0.0.1 -j DROP",
				"action": "DROP",
			},
			expected: false,
		},
		{
			name: "empty vs set value",
			baseline: map[string]interface{}{
				"rule":    "INPUT -s 10.0.0.1 -j ACCEPT",
				"comment": "",
			},
			current: map[string]interface{}{
				"rule":    "INPUT -s 10.0.0.1 -j ACCEPT",
				"comment": "test comment",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := w.rulesAreEqual(tt.baseline, tt.current)
			if result != tt.expected {
				t.Errorf("rulesAreEqual() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestConvertRulesToInterfaceSlice tests rule conversion
func TestConvertRulesToInterfaceSlice(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name     string
		rules    []IptablesRule
		expected int
	}{
		{
			name: "convert multiple rules",
			rules: []IptablesRule{
				{Chain: "INPUT", Rule: "INPUT -s 10.0.0.1 -j ACCEPT", Action: "ACCEPT"},
				{Chain: "INPUT", Rule: "INPUT -s 10.0.0.2 -j ACCEPT", Action: "ACCEPT"},
			},
			expected: 2,
		},
		{
			name:     "convert empty rules",
			rules:    []IptablesRule{},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := w.convertRulesToInterfaceSlice(tt.rules)
			if len(result) != tt.expected {
				t.Errorf("convertRulesToInterfaceSlice() = %d rules, want %d", len(result), tt.expected)
			}
		})
	}
}

// TestBuildFirewallStateFromRules tests state building
func TestBuildFirewallStateFromRules(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name      string
		ipv4Rules []IptablesRule
		ipv6Rules []IptablesRule
	}{
		{
			name: "build state with rules",
			ipv4Rules: []IptablesRule{
				{Chain: "INPUT", Rule: "INPUT -s 10.0.0.1 -j ACCEPT"},
			},
			ipv6Rules: []IptablesRule{
				{Chain: "INPUT", Rule: "INPUT -s ::1 -j ACCEPT"},
			},
		},
		{
			name:      "build state with empty rules",
			ipv4Rules: []IptablesRule{},
			ipv6Rules: []IptablesRule{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := w.buildFirewallStateFromRules(tt.ipv4Rules, tt.ipv6Rules)

			if state["mode"] != "iptables" {
				t.Errorf("mode = %v, want iptables", state["mode"])
			}

			iptables, ok := state["iptables"].(map[string]interface{})
			if !ok {
				t.Error("iptables section not found")
			}

			ipv4, ok := iptables["ipv4_rules"].([]interface{})
			if !ok || len(ipv4) != len(tt.ipv4Rules) {
				t.Errorf("ipv4_rules count mismatch")
			}

			ipv6, ok := iptables["ipv6_rules"].([]interface{})
			if !ok || len(ipv6) != len(tt.ipv6Rules) {
				t.Errorf("ipv6_rules count mismatch")
			}
		})
	}
}

// TestCompareFirewallStates tests complete state comparison
func TestCompareFirewallStates(t *testing.T) {
	w := &WebSocketAgent{}

	baseline := map[string]interface{}{
		"mode": "iptables",
		"iptables": map[string]interface{}{
			"ipv4_rules": []interface{}{
				map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
			},
			"ipv6_rules": []interface{}{},
		},
	}

	current := map[string]interface{}{
		"mode": "iptables",
		"iptables": map[string]interface{}{
			"ipv4_rules": []interface{}{
				map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
				map[string]interface{}{"rule": "INPUT -s 10.0.0.2 -j ACCEPT"},
			},
			"ipv6_rules": []interface{}{},
		},
	}

	tests := []struct {
		name     string
		baseline map[string]interface{}
		current  map[string]interface{}
		expected int
	}{
		{
			name:     "detect drift with added rule",
			baseline: baseline,
			current:  current,
			expected: 1,
		},
		{
			name:     "no drift when states match",
			baseline: baseline,
			current:  baseline,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			driftItems := w.compareFirewallStates(tt.baseline, tt.current)
			if len(driftItems) != tt.expected {
				t.Errorf("compareFirewallStates() = %d drift items, want %d", len(driftItems), tt.expected)
			}
		})
	}
}

// TestGetStringField tests string field extraction
func TestGetStringField(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name     string
		m        map[string]interface{}
		field    string
		expected string
	}{
		{
			name: "extract existing string field",
			m: map[string]interface{}{
				"action": "ACCEPT",
			},
			field:    "action",
			expected: "ACCEPT",
		},
		{
			name: "extract missing field",
			m: map[string]interface{}{
				"action": "ACCEPT",
			},
			field:    "comment",
			expected: "",
		},
		{
			name: "extract non-string field",
			m: map[string]interface{}{
				"port": 80,
			},
			field:    "port",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := w.getStringField(tt.m, tt.field)
			if result != tt.expected {
				t.Errorf("getStringField() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// TestDriftItemJSON tests DriftItem JSON serialization
func TestDriftItemJSON(t *testing.T) {
	item := DriftItem{
		DriftType:     "added",
		ResourceType:  "iptables_rule",
		ResourcePath:  "firewall_config.iptables.ipv4_rules",
		ExpectedValue: nil,
		ActualValue:   map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
	}

	data, err := json.Marshal(item)
	if err != nil {
		t.Errorf("Failed to marshal DriftItem: %v", err)
	}

	var decoded DriftItem
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Errorf("Failed to unmarshal DriftItem: %v", err)
	}

	if decoded.DriftType != item.DriftType {
		t.Errorf("DriftType mismatch: got %s, want %s", decoded.DriftType, item.DriftType)
	}
}

// BenchmarkFilterSystemManagedRules benchmarks rule filtering
func BenchmarkFilterSystemManagedRules(b *testing.B) {
	rules := []IptablesRule{
		{Chain: "INPUT", Rule: "INPUT -m set --match-set crowdsec-blacklists src -j DROP"},
		{Chain: "INPUT", Rule: "INPUT -s 10.0.0.1 -j ACCEPT"},
		{Chain: "DOCKER", Rule: "DOCKER -d 172.17.0.2 -j ACCEPT"},
	}

	for i := 0; i < b.N; i++ {
		filterSystemManagedRules(rules)
	}
}

// BenchmarkCompareRuleSets benchmarks rule set comparison
func BenchmarkCompareRuleSets(b *testing.B) {
	w := &WebSocketAgent{}

	baseline := []interface{}{
		map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
		map[string]interface{}{"rule": "INPUT -s 10.0.0.2 -j ACCEPT"},
	}

	current := []interface{}{
		map[string]interface{}{"rule": "INPUT -s 10.0.0.1 -j ACCEPT"},
		map[string]interface{}{"rule": "INPUT -s 10.0.0.3 -j ACCEPT"},
	}

	for i := 0; i < b.N; i++ {
		w.compareRuleSets(baseline, current, "ipv4_rules")
	}
}

package entities

import (
	"testing"
)

// High-impact firewall tests to boost coverage significantly

func TestNewFirewallRule_Coverage(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		ruleName  string
		action    FirewallAction
		direction FirewallDirection
		protocol  FirewallProtocol
		wantErr   bool
	}{
		{"valid tcp rule", "rule-1", "TCP Rule", ActionAccept, DirectionInbound, ProtocolTCP, false},
		{"valid udp rule", "rule-2", "UDP Rule", ActionDrop, DirectionOutbound, ProtocolUDP, false},
		{"valid icmp rule", "rule-3", "ICMP Rule", ActionReject, DirectionInbound, ProtocolICMP, false},
		{"empty id", "", "Test Rule", ActionAccept, DirectionInbound, ProtocolTCP, false},
		{"empty name", "rule-4", "", ActionAccept, DirectionInbound, ProtocolTCP, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := NewFirewallRule(tt.id, tt.ruleName, tt.action, tt.direction, tt.protocol)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewFirewallRule() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("NewFirewallRule() unexpected error: %v", err)
				return
			}

			if rule == nil {
				t.Error("NewFirewallRule() returned nil rule")
				return
			}

			// Validate rule properties
			if rule.ID != tt.id {
				t.Errorf("NewFirewallRule() ID = %v, want %v", rule.ID, tt.id)
			}

			if rule.Name != tt.ruleName {
				t.Errorf("NewFirewallRule() Name = %v, want %v", rule.Name, tt.ruleName)
			}

			if rule.Action != tt.action {
				t.Errorf("NewFirewallRule() Action = %v, want %v", rule.Action, tt.action)
			}
		})
	}
}

func TestFirewallRule_Validate_Coverage(t *testing.T) {
	// Test valid rule
	rule, _ := NewFirewallRule("test-rule", "Test Rule", ActionAccept, DirectionInbound, ProtocolTCP)
	if rule != nil {
		err := rule.Validate()
		if err != nil {
			t.Errorf("Validate() unexpected error for valid rule: %v", err)
		}
	}

	// Test invalid rule - manually create to test validation
	invalidRule := &FirewallRule{
		ID:        "", // Invalid empty ID
		Name:      "Test Rule",
		Action:    ActionAccept,
		Direction: DirectionInbound,
		Protocol:  ProtocolTCP,
	}

	err := invalidRule.Validate()
	if err == nil {
		t.Error("Validate() expected error for invalid rule, got nil")
	}
}

func TestNewSecurityPolicy_Coverage(t *testing.T) {
	tests := []struct {
		name            string
		id              string
		policyName      string
		interfaceID     string
		defaultInbound  FirewallAction
		defaultOutbound FirewallAction
		wantErr         bool
	}{
		{"valid policy", "policy-1", "Test Policy", "wg0", ActionDrop, ActionAccept, false},
		{"another valid policy", "policy-2", "Another Policy", "eth0", ActionAccept, ActionDrop, false},
		{"empty id", "", "Test Policy", "wg0", ActionDrop, ActionAccept, false},
		{"empty name", "policy-3", "", "wg0", ActionDrop, ActionAccept, false},
		{"empty interface", "policy-4", "Test Policy", "", ActionDrop, ActionAccept, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy, err := NewSecurityPolicy(tt.id, tt.policyName, tt.interfaceID, tt.defaultInbound, tt.defaultOutbound)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewSecurityPolicy() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("NewSecurityPolicy() unexpected error: %v", err)
				return
			}

			if policy == nil {
				t.Error("NewSecurityPolicy() returned nil policy")
				return
			}

			// Validate policy properties
			if policy.ID != tt.id {
				t.Errorf("NewSecurityPolicy() ID = %v, want %v", policy.ID, tt.id)
			}

			if policy.Name != tt.policyName {
				t.Errorf("NewSecurityPolicy() Name = %v, want %v", policy.Name, tt.policyName)
			}

			if policy.InterfaceID != tt.interfaceID {
				t.Errorf("NewSecurityPolicy() InterfaceID = %v, want %v", policy.InterfaceID, tt.interfaceID)
			}
		})
	}
}

func TestSecurityPolicy_Validate_Coverage(t *testing.T) {
	// Test valid policy
	policy, _ := NewSecurityPolicy("test-policy", "Test Policy", "wg0", ActionDrop, ActionAccept)
	if policy != nil {
		err := policy.Validate()
		if err != nil {
			t.Errorf("Validate() unexpected error for valid policy: %v", err)
		}
	}

	// Test invalid policy - manually create to test validation
	invalidPolicy := &SecurityPolicy{
		ID:                    "", // Invalid empty ID
		Name:                  "Test Policy",
		InterfaceID:           "wg0",
		DefaultInboundAction:  ActionDrop,
		DefaultOutboundAction: ActionAccept,
	}

	err := invalidPolicy.Validate()
	if err == nil {
		t.Error("Validate() expected error for invalid policy, got nil")
	}
}

func TestSecurityPolicy_AddRule_Coverage(t *testing.T) {
	policy, _ := NewSecurityPolicy("test-policy", "Test Policy", "wg0", ActionDrop, ActionAccept)
	rule, _ := NewFirewallRule("test-rule", "Test Rule", ActionAccept, DirectionInbound, ProtocolTCP)

	if policy != nil && rule != nil {
		err := policy.AddRule(*rule)
		if err != nil {
			t.Errorf("AddRule() unexpected error: %v", err)
		}

		if len(policy.Rules) != 1 {
			t.Errorf("AddRule() rules count = %d, want 1", len(policy.Rules))
		}
	}
}

func TestSecurityPolicy_RemoveRule_Coverage(t *testing.T) {
	policy, _ := NewSecurityPolicy("test-policy", "Test Policy", "wg0", ActionDrop, ActionAccept)
	rule, _ := NewFirewallRule("test-rule", "Test Rule", ActionAccept, DirectionInbound, ProtocolTCP)

	if policy != nil && rule != nil {
		// Add rule first
		policy.AddRule(*rule)

		// Then remove it
		err := policy.RemoveRule(rule.ID)
		if err != nil {
			t.Errorf("RemoveRule() unexpected error: %v", err)
		}

		if len(policy.Rules) != 0 {
			t.Errorf("RemoveRule() rules count = %d, want 0", len(policy.Rules))
		}

		// Test removing non-existent rule
		err = policy.RemoveRule("non-existent-id")
		if err == nil {
			t.Error("RemoveRule() expected error for non-existent rule, got nil")
		}
	}
}

func TestSecurityPolicy_GetRuleByID_Coverage(t *testing.T) {
	policy, _ := NewSecurityPolicy("test-policy", "Test Policy", "wg0", ActionDrop, ActionAccept)
	rule, _ := NewFirewallRule("test-rule", "Test Rule", ActionAccept, DirectionInbound, ProtocolTCP)

	if policy != nil && rule != nil {
		// Add rule first
		policy.AddRule(*rule)

		// Get the rule
		foundRule, err := policy.GetRuleByID(rule.ID)
		if err != nil {
			t.Errorf("GetRuleByID() unexpected error: %v", err)
		}

		if foundRule == nil || foundRule.ID != rule.ID {
			t.Errorf("GetRuleByID() ID = %v, want %v", foundRule.ID, rule.ID)
		}

		// Test getting non-existent rule
		_, err = policy.GetRuleByID("non-existent-id")
		if err == nil {
			t.Error("GetRuleByID() should return error for non-existent rule")
		}
	}
}

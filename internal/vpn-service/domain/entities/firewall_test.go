package entities

import (
	"net"
	"testing"
	"time"
)

func TestNewFirewallRule(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		ruleName  string
		action    FirewallAction
		direction FirewallDirection
		protocol  FirewallProtocol
		wantErr   bool
	}{
		{
			name:      "valid firewall rule",
			id:        "rule-1",
			ruleName:  "Allow SSH",
			action:    ActionAccept,
			direction: DirectionInbound,
			protocol:  ProtocolTCP,
			wantErr:   false,
		},
		{
			name:      "valid drop rule",
			id:        "rule-2",
			ruleName:  "Drop malicious traffic",
			action:    ActionDrop,
			direction: DirectionOutbound,
			protocol:  ProtocolUDP,
			wantErr:   false,
		},
		{
			name:      "valid reject rule",
			id:        "rule-3",
			ruleName:  "Reject ICMP",
			action:    ActionReject,
			direction: DirectionInbound,
			protocol:  ProtocolICMP,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := NewFirewallRule(tt.id, tt.ruleName, tt.action, tt.direction, tt.protocol)

			if tt.wantErr && err == nil {
				t.Errorf("NewFirewallRule() expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("NewFirewallRule() unexpected error: %v", err)
			}
			if !tt.wantErr && rule != nil {
				if rule.ID != tt.id {
					t.Errorf("NewFirewallRule() ID = %v, want %v", rule.ID, tt.id)
				}
				if rule.Name != tt.ruleName {
					t.Errorf("NewFirewallRule() Name = %v, want %v", rule.Name, tt.ruleName)
				}
				if rule.Action != tt.action {
					t.Errorf("NewFirewallRule() Action = %v, want %v", rule.Action, tt.action)
				}
				if rule.Direction != tt.direction {
					t.Errorf("NewFirewallRule() Direction = %v, want %v", rule.Direction, tt.direction)
				}
				if rule.Protocol != tt.protocol {
					t.Errorf("NewFirewallRule() Protocol = %v, want %v", rule.Protocol, tt.protocol)
				}
				if !rule.Enabled {
					t.Errorf("NewFirewallRule() rule should be enabled by default")
				}
				if rule.Priority != 100 {
					t.Errorf("NewFirewallRule() Priority = %v, want 100", rule.Priority)
				}
			}
		})
	}
}

func TestNewSecurityPolicy(t *testing.T) {
	tests := []struct {
		name            string
		id              string
		policyName      string
		interfaceID     string
		defaultInbound  FirewallAction
		defaultOutbound FirewallAction
		wantErr         bool
	}{
		{
			name:            "valid security policy",
			id:              "policy-1",
			policyName:      "Web Server Policy",
			interfaceID:     "wg0",
			defaultInbound:  ActionDrop,
			defaultOutbound: ActionAccept,
			wantErr:         false,
		},
		{
			name:            "strict security policy",
			id:              "policy-2",
			policyName:      "Strict Policy",
			interfaceID:     "wg1",
			defaultInbound:  ActionDrop,
			defaultOutbound: ActionDrop,
			wantErr:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy, err := NewSecurityPolicy(tt.id, tt.policyName, tt.interfaceID, tt.defaultInbound, tt.defaultOutbound)

			if tt.wantErr && err == nil {
				t.Errorf("NewSecurityPolicy() expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("NewSecurityPolicy() unexpected error: %v", err)
			}
			if !tt.wantErr && policy != nil {
				if policy.ID != tt.id {
					t.Errorf("NewSecurityPolicy() ID = %v, want %v", policy.ID, tt.id)
				}
				if policy.Name != tt.policyName {
					t.Errorf("NewSecurityPolicy() Name = %v, want %v", policy.Name, tt.policyName)
				}
				if policy.InterfaceID != tt.interfaceID {
					t.Errorf("NewSecurityPolicy() InterfaceID = %v, want %v", policy.InterfaceID, tt.interfaceID)
				}
				if policy.DefaultInboundAction != tt.defaultInbound {
					t.Errorf("NewSecurityPolicy() DefaultInboundAction = %v, want %v", policy.DefaultInboundAction, tt.defaultInbound)
				}
				if policy.DefaultOutboundAction != tt.defaultOutbound {
					t.Errorf("NewSecurityPolicy() DefaultOutboundAction = %v, want %v", policy.DefaultOutboundAction, tt.defaultOutbound)
				}
				if !policy.Enabled {
					t.Errorf("NewSecurityPolicy() policy should be enabled by default")
				}
				if len(policy.Rules) != 0 {
					t.Errorf("NewSecurityPolicy() should start with empty rules")
				}
			}
		})
	}
}

func TestFirewallRule_Validate(t *testing.T) {
	tests := []struct {
		name    string
		setup   func() *FirewallRule
		wantErr bool
		errType error
	}{
		{
			name: "valid rule",
			setup: func() *FirewallRule {
				rule, _ := NewFirewallRule("rule-1", "Valid Rule", ActionAccept, DirectionInbound, ProtocolTCP)
				return rule
			},
			wantErr: false,
		},
		{
			name: "empty ID",
			setup: func() *FirewallRule {
				rule, _ := NewFirewallRule("", "Valid Rule", ActionAccept, DirectionInbound, ProtocolTCP)
				return rule
			},
			wantErr: true,
			errType: ErrInvalidID,
		},
		{
			name: "empty name",
			setup: func() *FirewallRule {
				rule, _ := NewFirewallRule("rule-1", "", ActionAccept, DirectionInbound, ProtocolTCP)
				return rule
			},
			wantErr: true,
			errType: ErrInvalidName,
		},
		{
			name: "negative priority",
			setup: func() *FirewallRule {
				rule, _ := NewFirewallRule("rule-1", "Valid Rule", ActionAccept, DirectionInbound, ProtocolTCP)
				rule.Priority = -1
				return rule
			},
			wantErr: true,
			errType: ErrInvalidPriority,
		},
		{
			name: "priority too high",
			setup: func() *FirewallRule {
				rule, _ := NewFirewallRule("rule-1", "Valid Rule", ActionAccept, DirectionInbound, ProtocolTCP)
				rule.Priority = 1001
				return rule
			},
			wantErr: true,
			errType: ErrInvalidPriority,
		},
		{
			name: "valid priority range",
			setup: func() *FirewallRule {
				rule, _ := NewFirewallRule("rule-1", "Valid Rule", ActionAccept, DirectionInbound, ProtocolTCP)
				rule.Priority = 500
				return rule
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := tt.setup()
			err := rule.Validate()

			if tt.wantErr && err == nil {
				t.Errorf("FirewallRule.Validate() expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("FirewallRule.Validate() unexpected error: %v", err)
			}
			if tt.wantErr && tt.errType != nil && err != tt.errType {
				t.Errorf("FirewallRule.Validate() error = %v, want %v", err, tt.errType)
			}
		})
	}
}

func TestSecurityPolicy_Validate(t *testing.T) {
	tests := []struct {
		name    string
		setup   func() *SecurityPolicy
		wantErr bool
		errType error
	}{
		{
			name: "valid policy",
			setup: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("policy-1", "Valid Policy", "wg0", ActionDrop, ActionAccept)
				return policy
			},
			wantErr: false,
		},
		{
			name: "empty ID",
			setup: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("", "Valid Policy", "wg0", ActionDrop, ActionAccept)
				return policy
			},
			wantErr: true,
			errType: ErrInvalidID,
		},
		{
			name: "empty name",
			setup: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("policy-1", "", "wg0", ActionDrop, ActionAccept)
				return policy
			},
			wantErr: true,
			errType: ErrInvalidName,
		},
		{
			name: "empty interface ID",
			setup: func() *SecurityPolicy {
				policy, _ := NewSecurityPolicy("policy-1", "Valid Policy", "", ActionDrop, ActionAccept)
				return policy
			},
			wantErr: true,
			errType: ErrInvalidInterfaceID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := tt.setup()
			err := policy.Validate()

			if tt.wantErr && err == nil {
				t.Errorf("SecurityPolicy.Validate() expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("SecurityPolicy.Validate() unexpected error: %v", err)
			}
			if tt.wantErr && tt.errType != nil && err != tt.errType {
				t.Errorf("SecurityPolicy.Validate() error = %v, want %v", err, tt.errType)
			}
		})
	}
}

func TestSecurityPolicy_AddRule(t *testing.T) {
	policy, _ := NewSecurityPolicy("policy-1", "Test Policy", "wg0", ActionDrop, ActionAccept)

	tests := []struct {
		name    string
		rule    func() FirewallRule
		wantErr bool
	}{
		{
			name: "add valid rule",
			rule: func() FirewallRule {
				rule, _ := NewFirewallRule("rule-1", "SSH Allow", ActionAccept, DirectionInbound, ProtocolTCP)
				rule.DestinationPort = 22
				return *rule
			},
			wantErr: false,
		},
		{
			name: "add rule with invalid ID",
			rule: func() FirewallRule {
				rule, _ := NewFirewallRule("", "SSH Allow", ActionAccept, DirectionInbound, ProtocolTCP)
				return *rule
			},
			wantErr: true,
		},
		{
			name: "add rule with invalid name",
			rule: func() FirewallRule {
				rule, _ := NewFirewallRule("rule-2", "", ActionAccept, DirectionInbound, ProtocolTCP)
				return *rule
			},
			wantErr: true,
		},
		{
			name: "add rule with invalid priority",
			rule: func() FirewallRule {
				rule, _ := NewFirewallRule("rule-3", "Test Rule", ActionAccept, DirectionInbound, ProtocolTCP)
				rule.Priority = -1
				return *rule
			},
			wantErr: true,
		},
	}

	initialCount := len(policy.Rules)
	validRulesAdded := 0

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldUpdatedAt := policy.UpdatedAt
			time.Sleep(time.Millisecond) // Ensure time difference

			rule := tt.rule()
			err := policy.AddRule(rule)

			if tt.wantErr && err == nil {
				t.Errorf("SecurityPolicy.AddRule() expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("SecurityPolicy.AddRule() unexpected error: %v", err)
			}
			if !tt.wantErr {
				validRulesAdded++
				if len(policy.Rules) != initialCount+validRulesAdded {
					t.Errorf("SecurityPolicy.AddRule() rule count = %v, want %v", len(policy.Rules), initialCount+validRulesAdded)
				}
				if !policy.UpdatedAt.After(oldUpdatedAt) {
					t.Errorf("SecurityPolicy.AddRule() UpdatedAt should be updated")
				}
			}
		})
	}
}

func TestSecurityPolicy_RemoveRule(t *testing.T) {
	policy, _ := NewSecurityPolicy("policy-1", "Test Policy", "wg0", ActionDrop, ActionAccept)

	// Add some test rules first
	rule1, _ := NewFirewallRule("rule-1", "SSH Allow", ActionAccept, DirectionInbound, ProtocolTCP)
	rule2, _ := NewFirewallRule("rule-2", "HTTP Allow", ActionAccept, DirectionInbound, ProtocolTCP)
	policy.AddRule(*rule1)
	policy.AddRule(*rule2)

	tests := []struct {
		name    string
		ruleID  string
		wantErr bool
		errType error
	}{
		{
			name:    "remove existing rule",
			ruleID:  "rule-1",
			wantErr: false,
		},
		{
			name:    "remove non-existent rule",
			ruleID:  "rule-999",
			wantErr: true,
			errType: ErrFirewallRuleNotFound,
		},
		{
			name:    "remove another existing rule",
			ruleID:  "rule-2",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialCount := len(policy.Rules)
			oldUpdatedAt := policy.UpdatedAt
			time.Sleep(time.Millisecond) // Ensure time difference

			err := policy.RemoveRule(tt.ruleID)

			if tt.wantErr && err == nil {
				t.Errorf("SecurityPolicy.RemoveRule() expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("SecurityPolicy.RemoveRule() unexpected error: %v", err)
			}
			if tt.wantErr && tt.errType != nil && err != tt.errType {
				t.Errorf("SecurityPolicy.RemoveRule() error = %v, want %v", err, tt.errType)
			}
			if !tt.wantErr {
				if len(policy.Rules) != initialCount-1 {
					t.Errorf("SecurityPolicy.RemoveRule() rule count = %v, want %v", len(policy.Rules), initialCount-1)
				}
				if !policy.UpdatedAt.After(oldUpdatedAt) {
					t.Errorf("SecurityPolicy.RemoveRule() UpdatedAt should be updated")
				}
			}
		})
	}
}

func TestSecurityPolicy_GetRuleByID(t *testing.T) {
	policy, _ := NewSecurityPolicy("policy-1", "Test Policy", "wg0", ActionDrop, ActionAccept)

	// Add test rule
	testRule, _ := NewFirewallRule("test-rule", "Test Rule", ActionAccept, DirectionInbound, ProtocolTCP)
	testRule.DestinationPort = 80
	policy.AddRule(*testRule)

	tests := []struct {
		name    string
		ruleID  string
		wantErr bool
		errType error
	}{
		{
			name:    "get existing rule",
			ruleID:  "test-rule",
			wantErr: false,
		},
		{
			name:    "get non-existent rule",
			ruleID:  "non-existent",
			wantErr: true,
			errType: ErrFirewallRuleNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := policy.GetRuleByID(tt.ruleID)

			if tt.wantErr && err == nil {
				t.Errorf("SecurityPolicy.GetRuleByID() expected error but got none")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("SecurityPolicy.GetRuleByID() unexpected error: %v", err)
			}
			if tt.wantErr && tt.errType != nil && err != tt.errType {
				t.Errorf("SecurityPolicy.GetRuleByID() error = %v, want %v", err, tt.errType)
			}
			if !tt.wantErr && rule != nil {
				if rule.ID != tt.ruleID {
					t.Errorf("SecurityPolicy.GetRuleByID() rule ID = %v, want %v", rule.ID, tt.ruleID)
				}
				if rule.DestinationPort != 80 {
					t.Errorf("SecurityPolicy.GetRuleByID() rule port = %v, want 80", rule.DestinationPort)
				}
			}
		})
	}
}

func TestFirewallActions(t *testing.T) {
	actions := []FirewallAction{ActionAccept, ActionDrop, ActionReject}
	expectedActions := []string{"accept", "drop", "reject"}

	for i, action := range actions {
		if string(action) != expectedActions[i] {
			t.Errorf("FirewallAction %d = %v, want %v", i, string(action), expectedActions[i])
		}
	}
}

func TestFirewallDirections(t *testing.T) {
	directions := []FirewallDirection{DirectionInbound, DirectionOutbound}
	expectedDirections := []string{"inbound", "outbound"}

	for i, direction := range directions {
		if string(direction) != expectedDirections[i] {
			t.Errorf("FirewallDirection %d = %v, want %v", i, string(direction), expectedDirections[i])
		}
	}
}

func TestFirewallProtocols(t *testing.T) {
	protocols := []FirewallProtocol{ProtocolTCP, ProtocolUDP, ProtocolICMP, ProtocolAny}
	expectedProtocols := []string{"tcp", "udp", "icmp", "any"}

	for i, protocol := range protocols {
		if string(protocol) != expectedProtocols[i] {
			t.Errorf("FirewallProtocol %d = %v, want %v", i, string(protocol), expectedProtocols[i])
		}
	}
}

func TestFirewallRuleWithNetworking(t *testing.T) {
	rule, _ := NewFirewallRule("net-rule", "Network Rule", ActionAccept, DirectionInbound, ProtocolTCP)

	// Test setting IP addresses
	rule.SourceIP = net.ParseIP("192.168.1.10")
	rule.DestinationIP = net.ParseIP("10.0.0.1")

	if rule.SourceIP.String() != "192.168.1.10" {
		t.Errorf("SourceIP = %v, want 192.168.1.10", rule.SourceIP)
	}
	if rule.DestinationIP.String() != "10.0.0.1" {
		t.Errorf("DestinationIP = %v, want 10.0.0.1", rule.DestinationIP)
	}

	// Test setting CIDR ranges
	_, sourceCIDR, _ := net.ParseCIDR("192.168.1.0/24")
	_, destCIDR, _ := net.ParseCIDR("10.0.0.0/16")

	rule.SourceCIDR = sourceCIDR
	rule.DestinationCIDR = destCIDR

	if rule.SourceCIDR.String() != "192.168.1.0/24" {
		t.Errorf("SourceCIDR = %v, want 192.168.1.0/24", rule.SourceCIDR)
	}
	if rule.DestinationCIDR.String() != "10.0.0.0/16" {
		t.Errorf("DestinationCIDR = %v, want 10.0.0.0/16", rule.DestinationCIDR)
	}

	// Test setting ports
	rule.SourcePort = 8080
	rule.DestinationPort = 443

	if rule.SourcePort != 8080 {
		t.Errorf("SourcePort = %v, want 8080", rule.SourcePort)
	}
	if rule.DestinationPort != 443 {
		t.Errorf("DestinationPort = %v, want 443", rule.DestinationPort)
	}
}

func TestSecurityPolicyComplexScenario(t *testing.T) {
	// Create a comprehensive security policy
	policy, _ := NewSecurityPolicy("comprehensive-policy", "Comprehensive Web Server Policy", "wg0", ActionDrop, ActionAccept)

	// Add multiple rules
	rules := []struct {
		id        string
		name      string
		action    FirewallAction
		direction FirewallDirection
		protocol  FirewallProtocol
		destPort  uint16
		priority  int
	}{
		{"ssh-allow", "Allow SSH", ActionAccept, DirectionInbound, ProtocolTCP, 22, 10},
		{"http-allow", "Allow HTTP", ActionAccept, DirectionInbound, ProtocolTCP, 80, 20},
		{"https-allow", "Allow HTTPS", ActionAccept, DirectionInbound, ProtocolTCP, 443, 20},
		{"dns-allow", "Allow DNS", ActionAccept, DirectionInbound, ProtocolUDP, 53, 30},
		{"icmp-drop", "Drop ICMP", ActionDrop, DirectionInbound, ProtocolICMP, 0, 100},
	}

	for _, r := range rules {
		rule, _ := NewFirewallRule(r.id, r.name, r.action, r.direction, r.protocol)
		rule.DestinationPort = r.destPort
		rule.Priority = r.priority

		err := policy.AddRule(*rule)
		if err != nil {
			t.Errorf("Failed to add rule %s: %v", r.id, err)
		}
	}

	// Verify all rules were added
	if len(policy.Rules) != 5 {
		t.Errorf("Expected 5 rules, got %d", len(policy.Rules))
	}

	// Test retrieving specific rules
	sshRule, err := policy.GetRuleByID("ssh-allow")
	if err != nil || sshRule.DestinationPort != 22 {
		t.Errorf("SSH rule not found or incorrect port")
	}

	httpsRule, err := policy.GetRuleByID("https-allow")
	if err != nil || httpsRule.DestinationPort != 443 {
		t.Errorf("HTTPS rule not found or incorrect port")
	}

	// Test removing a rule
	err = policy.RemoveRule("icmp-drop")
	if err != nil {
		t.Errorf("Failed to remove ICMP rule: %v", err)
	}

	if len(policy.Rules) != 4 {
		t.Errorf("Expected 4 rules after removal, got %d", len(policy.Rules))
	}

	// Verify the rule is actually gone
	_, err = policy.GetRuleByID("icmp-drop")
	if err == nil {
		t.Errorf("ICMP rule should have been removed")
	}
}

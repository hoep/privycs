package entities

import (
	"strings"
	"testing"
)

// Test data constants for firewall rules
var (
	testFirewallRuleName  = "Test Firewall Rule"
	testFirewallCreatedBy = "test-admin-user"
	testInterface         = "eth0"
)

// TestNewFirewallRule tests the creation of firewall rules with various inputs
func TestNewFirewallRule(t *testing.T) {
	tests := []struct {
		name         string
		ruleName     string
		description  string
		chain        FirewallChain
		protocol     Protocol
		action       FirewallAction
		createdBy    string
		wantErr      bool
		errorPattern string
	}{
		{
			name:        "valid_tcp_accept_rule",
			ruleName:    testFirewallRuleName,
			description: "Allow TCP traffic",
			chain:       ChainInput,
			protocol:    ProtocolTCP,
			action:      ActionAccept,
			createdBy:   testFirewallCreatedBy,
			wantErr:     false,
		},
		{
			name:        "valid_udp_drop_rule",
			ruleName:    "UDP Drop Rule",
			description: "Drop UDP traffic",
			chain:       ChainForward,
			protocol:    ProtocolUDP,
			action:      ActionDrop,
			createdBy:   testFirewallCreatedBy,
			wantErr:     false,
		},
		{
			name:         "empty_rule_name",
			ruleName:     "",
			description:  "Description",
			chain:        ChainInput,
			protocol:     ProtocolTCP,
			action:       ActionAccept,
			createdBy:    testFirewallCreatedBy,
			wantErr:      true,
			errorPattern: "invalid rule name",
		},
		{
			name:         "short_rule_name",
			ruleName:     "AB",
			description:  "Description",
			chain:        ChainInput,
			protocol:     ProtocolTCP,
			action:       ActionAccept,
			createdBy:    testFirewallCreatedBy,
			wantErr:      true,
			errorPattern: "name must be between 3 and 100 characters",
		},
		{
			name:         "long_rule_name",
			ruleName:     strings.Repeat("A", 101),
			description:  "Description",
			chain:        ChainInput,
			protocol:     ProtocolTCP,
			action:       ActionAccept,
			createdBy:    testFirewallCreatedBy,
			wantErr:      true,
			errorPattern: "name must be between 3 and 100 characters",
		},
		{
			name:         "empty_chain",
			ruleName:     testFirewallRuleName,
			description:  "Description",
			chain:        "",
			protocol:     ProtocolTCP,
			action:       ActionAccept,
			createdBy:    testFirewallCreatedBy,
			wantErr:      true,
			errorPattern: "chain is required",
		},
		{
			name:         "empty_protocol",
			ruleName:     testFirewallRuleName,
			description:  "Description",
			chain:        ChainInput,
			protocol:     "",
			action:       ActionAccept,
			createdBy:    testFirewallCreatedBy,
			wantErr:      true,
			errorPattern: "protocol is required",
		},
		{
			name:         "empty_action",
			ruleName:     testFirewallRuleName,
			description:  "Description",
			chain:        ChainInput,
			protocol:     ProtocolTCP,
			action:       "",
			createdBy:    testFirewallCreatedBy,
			wantErr:      true,
			errorPattern: "action is required",
		},
		{
			name:         "empty_created_by",
			ruleName:     testFirewallRuleName,
			description:  "Description",
			chain:        ChainInput,
			protocol:     ProtocolTCP,
			action:       ActionAccept,
			createdBy:    "",
			wantErr:      true,
			errorPattern: "created by is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := NewFirewallRule(tt.ruleName, tt.description, tt.chain, tt.protocol, tt.action, tt.createdBy)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewFirewallRule() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("NewFirewallRule() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("NewFirewallRule() unexpected error = %v", err)
				return
			}

			if rule == nil {
				t.Errorf("NewFirewallRule() returned nil rule")
				return
			}

			// Validate created rule
			if rule.Name != tt.ruleName {
				t.Errorf("NewFirewallRule() name = %v, want %v", rule.Name, tt.ruleName)
			}
			if rule.Chain != tt.chain {
				t.Errorf("NewFirewallRule() chain = %v, want %v", rule.Chain, tt.chain)
			}
			if rule.Protocol != tt.protocol {
				t.Errorf("NewFirewallRule() protocol = %v, want %v", rule.Protocol, tt.protocol)
			}
			if rule.Action != tt.action {
				t.Errorf("NewFirewallRule() action = %v, want %v", rule.Action, tt.action)
			}
			if rule.Status != RuleStatusPending {
				t.Errorf("NewFirewallRule() status = %v, want %v", rule.Status, RuleStatusPending)
			}
			if rule.Priority != 500 {
				t.Errorf("NewFirewallRule() priority = %v, want %v", rule.Priority, 500)
			}
			if rule.Position != 1 {
				t.Errorf("NewFirewallRule() position = %v, want %v", rule.Position, 1)
			}
		})
	}
}

// TestFirewallChains tests all firewall chain types
func TestFirewallChains(t *testing.T) {
	chains := []FirewallChain{
		ChainInput,
		ChainOutput,
		ChainForward,
		ChainPrerouting,
		ChainPostrouting,
	}

	for _, chain := range chains {
		t.Run(string(chain), func(t *testing.T) {
			rule, err := NewFirewallRule("Test Rule", "Description", chain, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
			if err != nil {
				t.Errorf("NewFirewallRule() with chain %v failed: %v", chain, err)
				return
			}

			if rule.Chain != chain {
				t.Errorf("NewFirewallRule() chain = %v, want %v", rule.Chain, chain)
			}
		})
	}
}

// TestProtocols tests all protocol types
func TestProtocols(t *testing.T) {
	protocols := []Protocol{
		ProtocolTCP,
		ProtocolUDP,
		ProtocolICMP,
		ProtocolALL,
	}

	for _, protocol := range protocols {
		t.Run(string(protocol), func(t *testing.T) {
			rule, err := NewFirewallRule("Test Rule", "Description", ChainInput, protocol, ActionAccept, testFirewallCreatedBy)
			if err != nil {
				t.Errorf("NewFirewallRule() with protocol %v failed: %v", protocol, err)
				return
			}

			if rule.Protocol != protocol {
				t.Errorf("NewFirewallRule() protocol = %v, want %v", rule.Protocol, protocol)
			}
		})
	}
}

// TestFirewallActions tests all firewall action types
func TestFirewallActions(t *testing.T) {
	actions := []FirewallAction{
		ActionAccept,
		ActionDrop,
		ActionReject,
		ActionLog,
		ActionMasquerade,
		ActionDNAT,
		ActionSNAT,
	}

	for _, action := range actions {
		t.Run(string(action), func(t *testing.T) {
			// Use appropriate chain for NAT actions
			chain := ChainInput
			if action == ActionDNAT {
				chain = ChainPrerouting
			} else if action == ActionSNAT || action == ActionMasquerade {
				chain = ChainPostrouting
			}

			rule, err := NewFirewallRule("Test Rule", "Description", chain, ProtocolTCP, action, testFirewallCreatedBy)
			if err != nil {
				t.Errorf("NewFirewallRule() with action %v failed: %v", action, err)
				return
			}

			if rule.Action != action {
				t.Errorf("NewFirewallRule() action = %v, want %v", rule.Action, action)
			}
		})
	}
}

// BenchmarkNewFirewallRule benchmarks rule creation performance
func BenchmarkNewFirewallRule(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
	}
}

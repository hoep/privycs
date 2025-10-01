package entities

import (
	"net"
	"strings"
	"testing"
)

// TestFirewallRule_GenerateIptablesCommand tests iptables command generation
func TestFirewallRule_GenerateIptablesCommand(t *testing.T) {
	tests := []struct {
		name            string
		setupRule       func() *FirewallRule
		expectedParts   []string
		unexpectedParts []string
		wantErr         bool
		errorPattern    string
	}{
		{
			name: "basic_tcp_accept_rule",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("Basic TCP Accept", "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
				return rule
			},
			expectedParts: []string{"iptables", "-A", "INPUT", "-p", "tcp", "-j", "ACCEPT"},
		},
		{
			name: "udp_drop_with_source_ip",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("UDP Drop", "Description", ChainInput, ProtocolUDP, ActionDrop, testFirewallCreatedBy)
				rule.SetSourceNetwork(net.IPv4(127, 0, 0, 0).String(), "24")
				return rule
			},
			expectedParts: []string{"iptables", "-A", "INPUT", "-p", "udp", "-s", "127.0.0.0/24", "-j", "DROP"},
		},
		{
			name: "tcp_with_destination_port",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("TCP Port 80", "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
				rule.AddDestinationPort(80, 80)
				return rule
			},
			expectedParts: []string{"iptables", "-A", "INPUT", "-p", "tcp", "--dport", "80", "-j", "ACCEPT"},
		},
		{
			name: "tcp_with_port_range",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("TCP Port Range", "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
				rule.AddDestinationPort(8000, 8999)
				return rule
			},
			expectedParts: []string{"iptables", "-A", "INPUT", "-p", "tcp", "--dport", "8000:8999", "-j", "ACCEPT"},
		},
		{
			name: "rule_with_interfaces",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("Interface Rule", "Description", ChainForward, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
				rule.SetInterfaces("eth0", "eth1")
				return rule
			},
			expectedParts: []string{"iptables", "-A", "FORWARD", "-i", "eth0", "-o", "eth1", "-j", "ACCEPT"},
		},
		{
			name: "rule_with_connection_state",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("Stateful Rule", "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
				rule.SetConnectionStates([]string{"ESTABLISHED", "RELATED"})
				return rule
			},
			expectedParts: []string{"iptables", "-m", "conntrack", "--ctstate", "ESTABLISHED,RELATED", "-j", "ACCEPT"},
		},
		{
			name: "dnat_rule_with_target",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("DNAT Rule", "Description", ChainPrerouting, ProtocolTCP, ActionDNAT, testFirewallCreatedBy)
				rule.SetNATTarget(net.IPv4(127, 0, 0, 100).String() + ":8080")
				return rule
			},
			expectedParts: []string{"iptables", "-A", "PREROUTING", "-j", "DNAT", "--to-destination", net.IPv4(127, 0, 0, 100).String() + ":8080"},
		},
		{
			name: "log_rule_with_prefix",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("Log Rule", "Description", ChainInput, ProtocolTCP, ActionLog, testFirewallCreatedBy)
				rule.SetLogOptions("FIREWALL-LOG", "info")
				return rule
			},
			expectedParts: []string{"iptables", "-j", "LOG", "--log-prefix", "\"FIREWALL-LOG\"", "--log-level", "info"},
		},
		{
			name: "icmp_rule_no_ports",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("ICMP Rule", "Description", ChainInput, ProtocolICMP, ActionAccept, testFirewallCreatedBy)
				rule.AddDestinationPort(80, 80) // Should be ignored for ICMP
				return rule
			},
			expectedParts:   []string{"iptables", "-A", "INPUT", "-p", "icmp", "-j", "ACCEPT"},
			unexpectedParts: []string{"--dport"},
		},
		{
			name: "all_protocol_rule",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("All Protocol", "Description", ChainInput, ProtocolALL, ActionAccept, testFirewallCreatedBy)
				return rule
			},
			expectedParts:   []string{"iptables", "-A", "INPUT", "-j", "ACCEPT"},
			unexpectedParts: []string{"-p"},
		},
		{
			name: "invalid_rule_validation_error",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("Invalid Rule", "Description", ChainInput, ProtocolTCP, ActionDNAT, testFirewallCreatedBy)
				// Invalid because DNAT requires a target
				return rule
			},
			wantErr:      true,
			errorPattern: "cannot generate command for invalid rule",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := tt.setupRule()

			cmd, err := rule.GenerateIptablesCommand()

			if tt.wantErr {
				if err == nil {
					t.Errorf("GenerateIptablesCommand() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("GenerateIptablesCommand() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("GenerateIptablesCommand() unexpected error = %v", err)
				return
			}

			if cmd == "" {
				t.Errorf("GenerateIptablesCommand() returned empty command")
				return
			}

			// Check for expected parts
			for _, part := range tt.expectedParts {
				if !strings.Contains(cmd, part) {
					t.Errorf("GenerateIptablesCommand() missing expected part %v in command: %v", part, cmd)
				}
			}

			// Check for unexpected parts
			for _, part := range tt.unexpectedParts {
				if strings.Contains(cmd, part) {
					t.Errorf("GenerateIptablesCommand() contains unexpected part %v in command: %v", part, cmd)
				}
			}
		})
	}
}

// TestFirewallRule_Validate tests rule validation
func TestFirewallRule_Validate(t *testing.T) {
	tests := []struct {
		name         string
		setupRule    func() *FirewallRule
		wantErr      bool
		errorPattern string
	}{
		{
			name: "valid_rule",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
				return rule
			},
			wantErr: false,
		},
		{
			name: "invalid_empty_id",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
				rule.ID = ""
				return rule
			},
			wantErr:      true,
			errorPattern: "rule ID is required",
		},
		{
			name: "invalid_dnat_without_target",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("DNAT Rule", "Description", ChainPrerouting, ProtocolTCP, ActionDNAT, testFirewallCreatedBy)
				// Don't set a target - this makes it invalid
				return rule
			},
			wantErr:      true,
			errorPattern: "NAT rules require a target",
		},
		{
			name: "invalid_snat_without_target",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule("SNAT Rule", "Description", ChainPostrouting, ProtocolTCP, ActionSNAT, testFirewallCreatedBy)
				return rule
			},
			wantErr:      true,
			errorPattern: "NAT rules require a target",
		},
		{
			name: "invalid_port_range",
			setupRule: func() *FirewallRule {
				rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
				// Add invalid port range by manipulating the slice directly
				rule.SourcePorts = []PortRange{{Start: 80, End: 70}} // Invalid: start > end
				return rule
			},
			wantErr:      true,
			errorPattern: "invalid source port range",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := tt.setupRule()

			err := rule.Validate()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("Validate() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("Validate() unexpected error = %v", err)
			}
		})
	}
}

// TestFirewallRule_ComplexScenarios tests edge cases and complex scenarios
func TestFirewallRule_ComplexScenarios(t *testing.T) {
	// Test rule with all options set
	rule, _ := NewFirewallRule("Complex Rule", "A complex firewall rule", ChainForward, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	// Set all possible options
	err := rule.SetSourceNetwork(net.IPv4(127, 0, 0, 0).String(), "8")
	if err != nil {
		t.Errorf("SetSourceNetwork() failed: %v", err)
	}

	err = rule.SetDestinationNetwork(net.IPv4(127, 0, 0, 0).String(), "16")
	if err != nil {
		t.Errorf("SetDestinationNetwork() failed: %v", err)
	}

	err = rule.AddSourcePort(1024, 65535)
	if err != nil {
		t.Errorf("AddSourcePort() failed: %v", err)
	}

	err = rule.AddDestinationPort(80, 80)
	if err != nil {
		t.Errorf("AddDestinationPort() failed: %v", err)
	}

	err = rule.AddDestinationPort(443, 443)
	if err != nil {
		t.Errorf("AddDestinationPort() second port failed: %v", err)
	}

	err = rule.SetInterfaces("eth0", "eth1")
	if err != nil {
		t.Errorf("SetInterfaces() failed: %v", err)
	}

	err = rule.SetConnectionStates([]string{"NEW", "ESTABLISHED", "RELATED"})
	if err != nil {
		t.Errorf("SetConnectionStates() failed: %v", err)
	}

	// Validate the complex rule
	err = rule.Validate()
	if err != nil {
		t.Errorf("Validate() failed for complex rule: %v", err)
	}

	// Generate iptables command
	cmd, err := rule.GenerateIptablesCommand()
	if err != nil {
		t.Errorf("GenerateIptablesCommand() failed for complex rule: %v", err)
	}

	// Verify command contains all expected parts
	expectedParts := []string{
		"iptables", "-A", "FORWARD",
		"-p", "tcp",
		"-s", "127.0.0.0/8",
		"-d", "127.0.0.0/16",
		"-i", "eth0", "-o", "eth1",
		"--sport", "1024:65535",
		"--dport", "80,443",
		"-m", "conntrack", "--ctstate", "NEW,ESTABLISHED,RELATED",
		"-j", "ACCEPT",
	}

	for _, part := range expectedParts {
		if !strings.Contains(cmd, part) {
			t.Errorf("Complex rule command missing expected part %v: %v", part, cmd)
		}
	}
}

// BenchmarkFirewallRule_GenerateIptablesCommand benchmarks iptables command generation
func BenchmarkFirewallRule_GenerateIptablesCommand(b *testing.B) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
	rule.SetSourceNetwork(net.IPv4(127, 0, 0, 0).String(), "24")
	rule.AddDestinationPort(80, 80)
	rule.SetConnectionStates([]string{"ESTABLISHED", "RELATED"})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rule.GenerateIptablesCommand()
	}
}

// BenchmarkFirewallRule_Validate benchmarks rule validation performance
func BenchmarkFirewallRule_Validate(b *testing.B) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rule.Validate()
	}
}

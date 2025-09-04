package entities

import (
	"net"
	"strings"
	"testing"
	"time"
)

// Test data constants for firewall rules
var (
	testFirewallRuleName  = "Test Firewall Rule"
	testFirewallCreatedBy = "test-admin-user"
	testValidIP           = net.IPv4(127, 0, 0, 1).String()
	testValidNetwork      = net.IPv4(127, 0, 0, 0).String()
	testValidMask         = "24"
	testInterface         = "eth0"
)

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

func TestFirewallRule_SetSourceNetwork(t *testing.T) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	tests := []struct {
		name         string
		ip           string
		mask         string
		wantErr      bool
		errorPattern string
	}{
		{
			name:    "valid_ipv4_with_cidr",
			ip:      testValidIP,
			mask:    testValidMask,
			wantErr: false,
		},
		{
			name:    "valid_ipv4_without_mask",
			ip:      testValidIP,
			mask:    "",
			wantErr: false,
		},
		{
			name:    "empty_ip_and_mask",
			ip:      "",
			mask:    "",
			wantErr: false,
		},
		{
			name:         "invalid_ip_address",
			ip:           "999.999.999.999",
			mask:         testValidMask,
			wantErr:      true,
			errorPattern: "invalid source IP",
		},
		{
			name:         "invalid_network_mask",
			ip:           testValidIP,
			mask:         "99",
			wantErr:      true,
			errorPattern: "invalid source network",
		},
		{
			name:    "mask_without_ip",
			ip:      "",
			mask:    testValidMask,
			wantErr: false, // Mask is ignored when IP is empty
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialUpdatedAt := rule.UpdatedAt
			time.Sleep(1 * time.Millisecond)

			err := rule.SetSourceNetwork(tt.ip, tt.mask)

			if tt.wantErr {
				if err == nil {
					t.Errorf("SetSourceNetwork() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("SetSourceNetwork() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("SetSourceNetwork() unexpected error = %v", err)
				return
			}

			// Verify network was set
			if rule.SourceIP != tt.ip {
				t.Errorf("SetSourceNetwork() sourceIP = %v, want %v", rule.SourceIP, tt.ip)
			}
			if rule.SourceMask != tt.mask {
				t.Errorf("SetSourceNetwork() sourceMask = %v, want %v", rule.SourceMask, tt.mask)
			}

			// Verify UpdatedAt was updated
			if !rule.UpdatedAt.After(initialUpdatedAt) {
				t.Errorf("SetSourceNetwork() UpdatedAt was not updated")
			}
		})
	}
}

func TestFirewallRule_SetDestinationNetwork(t *testing.T) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	tests := []struct {
		name         string
		ip           string
		mask         string
		wantErr      bool
		errorPattern string
	}{
		{
			name:    "valid_destination_network",
			ip:      net.IPv4(127, 0, 0, 0).String(),
			mask:    "8",
			wantErr: false,
		},
		{
			name:         "invalid_destination_ip",
			ip:           "not-an-ip",
			mask:         "24",
			wantErr:      true,
			errorPattern: "invalid destination IP",
		},
		{
			name:         "invalid_destination_network",
			ip:           net.IPv4(127, 0, 0, 1).String(),
			mask:         "50",
			wantErr:      true,
			errorPattern: "invalid destination network",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := rule.SetDestinationNetwork(tt.ip, tt.mask)

			if tt.wantErr {
				if err == nil {
					t.Errorf("SetDestinationNetwork() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("SetDestinationNetwork() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("SetDestinationNetwork() unexpected error = %v", err)
				return
			}

			if rule.DestinationIP != tt.ip {
				t.Errorf("SetDestinationNetwork() destinationIP = %v, want %v", rule.DestinationIP, tt.ip)
			}
			if rule.DestinationMask != tt.mask {
				t.Errorf("SetDestinationNetwork() destinationMask = %v, want %v", rule.DestinationMask, tt.mask)
			}
		})
	}
}

func TestFirewallRule_AddSourcePort(t *testing.T) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	tests := []struct {
		name         string
		start        int
		end          int
		wantErr      bool
		errorPattern string
	}{
		{
			name:    "valid_single_port",
			start:   80,
			end:     80,
			wantErr: false,
		},
		{
			name:    "valid_port_range",
			start:   8000,
			end:     8999,
			wantErr: false,
		},
		{
			name:         "invalid_port_too_low",
			start:        0,
			end:          80,
			wantErr:      true,
			errorPattern: "start port must be between 1 and 65535",
		},
		{
			name:         "invalid_port_too_high",
			start:        80,
			end:          70000,
			wantErr:      true,
			errorPattern: "end port must be between 1 and 65535",
		},
		{
			name:         "invalid_start_greater_than_end",
			start:        443,
			end:          80,
			wantErr:      true,
			errorPattern: "start port cannot be greater than end port",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialPortCount := len(rule.SourcePorts)

			err := rule.AddSourcePort(tt.start, tt.end)

			if tt.wantErr {
				if err == nil {
					t.Errorf("AddSourcePort() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("AddSourcePort() error = %v, want pattern %v", err, tt.errorPattern)
				}
				// Verify port count didn't change on error
				if len(rule.SourcePorts) != initialPortCount {
					t.Errorf("AddSourcePort() port count changed on error")
				}
				return
			}

			if err != nil {
				t.Errorf("AddSourcePort() unexpected error = %v", err)
				return
			}

			// Verify port was added
			if len(rule.SourcePorts) != initialPortCount+1 {
				t.Errorf("AddSourcePort() port count = %v, want %v", len(rule.SourcePorts), initialPortCount+1)
			}

			// Verify the port range was added correctly
			lastPort := rule.SourcePorts[len(rule.SourcePorts)-1]
			if lastPort.Start != tt.start {
				t.Errorf("AddSourcePort() start = %v, want %v", lastPort.Start, tt.start)
			}
			if lastPort.End != tt.end {
				t.Errorf("AddSourcePort() end = %v, want %v", lastPort.End, tt.end)
			}
		})
	}
}

func TestFirewallRule_AddDestinationPort(t *testing.T) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	err := rule.AddDestinationPort(443, 443)
	if err != nil {
		t.Errorf("AddDestinationPort() unexpected error = %v", err)
		return
	}

	if len(rule.DestinationPorts) != 1 {
		t.Errorf("AddDestinationPort() port count = %v, want 1", len(rule.DestinationPorts))
	}

	port := rule.DestinationPorts[0]
	if port.Start != 443 || port.End != 443 {
		t.Errorf("AddDestinationPort() port = %v:%v, want 443:443", port.Start, port.End)
	}
}

func TestFirewallRule_SetInterfaces(t *testing.T) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainForward, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	tests := []struct {
		name            string
		inputInterface  string
		outputInterface string
		wantErr         bool
		errorPattern    string
	}{
		{
			name:            "valid_interfaces",
			inputInterface:  "eth0",
			outputInterface: "eth1",
			wantErr:         false,
		},
		{
			name:            "empty_interfaces",
			inputInterface:  "",
			outputInterface: "",
			wantErr:         false,
		},
		{
			name:            "only_input_interface",
			inputInterface:  "wlan0",
			outputInterface: "",
			wantErr:         false,
		},
		{
			name:            "only_output_interface",
			inputInterface:  "",
			outputInterface: "tun0",
			wantErr:         false,
		},
		{
			name:            "interface_name_too_long",
			inputInterface:  strings.Repeat("a", 16),
			outputInterface: "",
			wantErr:         true,
			errorPattern:    "interface name must be between 1 and 15 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := rule.SetInterfaces(tt.inputInterface, tt.outputInterface)

			if tt.wantErr {
				if err == nil {
					t.Errorf("SetInterfaces() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("SetInterfaces() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("SetInterfaces() unexpected error = %v", err)
				return
			}

			if rule.InputInterface != tt.inputInterface {
				t.Errorf("SetInterfaces() inputInterface = %v, want %v", rule.InputInterface, tt.inputInterface)
			}
			if rule.OutputInterface != tt.outputInterface {
				t.Errorf("SetInterfaces() outputInterface = %v, want %v", rule.OutputInterface, tt.outputInterface)
			}
		})
	}
}

func TestFirewallRule_SetConnectionStates(t *testing.T) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	tests := []struct {
		name         string
		states       []string
		wantErr      bool
		errorPattern string
	}{
		{
			name:    "valid_single_state",
			states:  []string{"NEW"},
			wantErr: false,
		},
		{
			name:    "valid_multiple_states",
			states:  []string{"ESTABLISHED", "RELATED"},
			wantErr: false,
		},
		{
			name:    "case_insensitive_states",
			states:  []string{"new", "established"},
			wantErr: false,
		},
		{
			name:         "invalid_state",
			states:       []string{"INVALID_STATE"},
			wantErr:      true,
			errorPattern: "invalid connection state: INVALID_STATE",
		},
		{
			name:         "mixed_valid_invalid_states",
			states:       []string{"NEW", "INVALID_STATE"},
			wantErr:      true,
			errorPattern: "invalid connection state: INVALID_STATE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := rule.SetConnectionStates(tt.states)

			if tt.wantErr {
				if err == nil {
					t.Errorf("SetConnectionStates() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("SetConnectionStates() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("SetConnectionStates() unexpected error = %v", err)
				return
			}

			if len(rule.ConnectionState) != len(tt.states) {
				t.Errorf("SetConnectionStates() state count = %v, want %v", len(rule.ConnectionState), len(tt.states))
			}

			for i, state := range rule.ConnectionState {
				if state != tt.states[i] {
					t.Errorf("SetConnectionStates() state[%d] = %v, want %v", i, state, tt.states[i])
				}
			}
		})
	}
}

func TestFirewallRule_SetNATTarget(t *testing.T) {
	// Test DNAT rule
	dnatRule, _ := NewFirewallRule("DNAT Rule", "DNAT test", ChainPrerouting, ProtocolTCP, ActionDNAT, testFirewallCreatedBy)
	snatRule, _ := NewFirewallRule("SNAT Rule", "SNAT test", ChainPostrouting, ProtocolTCP, ActionSNAT, testFirewallCreatedBy)
	acceptRule, _ := NewFirewallRule("Accept Rule", "Accept test", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	tests := []struct {
		name         string
		rule         *FirewallRule
		target       string
		wantErr      bool
		errorPattern string
	}{
		{
			name:    "valid_dnat_target_with_port",
			rule:    dnatRule,
			target:  net.IPv4(127, 0, 0, 100).String() + ":8080",
			wantErr: false,
		},
		{
			name:    "valid_snat_target_ip_only",
			rule:    snatRule,
			target:  net.IPv4(127, 0, 0, 1).String(),
			wantErr: false,
		},
		{
			name:         "nat_target_on_non_nat_rule",
			rule:         acceptRule,
			target:       net.IPv4(127, 0, 0, 1).String(),
			wantErr:      true,
			errorPattern: "NAT target only valid for DNAT/SNAT actions",
		},
		{
			name:         "empty_nat_target",
			rule:         dnatRule,
			target:       "",
			wantErr:      true,
			errorPattern: "NAT target cannot be empty",
		},
		{
			name:         "invalid_nat_target_ip",
			rule:         dnatRule,
			target:       "invalid-ip:8080",
			wantErr:      true,
			errorPattern: "invalid NAT target",
		},
		{
			name:         "invalid_nat_target_port",
			rule:         dnatRule,
			target:       net.IPv4(127, 0, 0, 1).String() + ":99999",
			wantErr:      true,
			errorPattern: "port must be between 1 and 65535",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rule.SetNATTarget(tt.target)

			if tt.wantErr {
				if err == nil {
					t.Errorf("SetNATTarget() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("SetNATTarget() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("SetNATTarget() unexpected error = %v", err)
				return
			}

			if tt.rule.Target != tt.target {
				t.Errorf("SetNATTarget() target = %v, want %v", tt.rule.Target, tt.target)
			}
		})
	}
}

func TestFirewallRule_SetLogOptions(t *testing.T) {
	logRule, _ := NewFirewallRule("Log Rule", "Log test", ChainInput, ProtocolTCP, ActionLog, testFirewallCreatedBy)
	acceptRule, _ := NewFirewallRule("Accept Rule", "Accept test", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	tests := []struct {
		name         string
		rule         *FirewallRule
		prefix       string
		level        string
		wantErr      bool
		errorPattern string
	}{
		{
			name:    "valid_log_options",
			rule:    logRule,
			prefix:  "FIREWALL-DROP",
			level:   "info",
			wantErr: false,
		},
		{
			name:         "log_options_on_non_log_rule",
			rule:         acceptRule,
			prefix:       "PREFIX",
			level:        "info",
			wantErr:      true,
			errorPattern: "log options only valid for LOG actions",
		},
		{
			name:         "log_prefix_too_long",
			rule:         logRule,
			prefix:       strings.Repeat("A", 30),
			level:        "info",
			wantErr:      true,
			errorPattern: "log prefix cannot exceed 29 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rule.SetLogOptions(tt.prefix, tt.level)

			if tt.wantErr {
				if err == nil {
					t.Errorf("SetLogOptions() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("SetLogOptions() error = %v, want pattern %v", err, tt.errorPattern)
				}
				return
			}

			if err != nil {
				t.Errorf("SetLogOptions() unexpected error = %v", err)
				return
			}

			if tt.rule.LogPrefix != tt.prefix {
				t.Errorf("SetLogOptions() logPrefix = %v, want %v", tt.rule.LogPrefix, tt.prefix)
			}
			if tt.rule.LogLevel != tt.level {
				t.Errorf("SetLogOptions() logLevel = %v, want %v", tt.rule.LogLevel, tt.level)
			}
		})
	}
}

func TestFirewallRule_Activate(t *testing.T) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	// Create an invalid rule for testing validation failure
	invalidRule, _ := NewFirewallRule("Invalid Rule", "Description", ChainInput, ProtocolTCP, ActionDNAT, testFirewallCreatedBy)
	// Make it invalid by not setting a NAT target

	tests := []struct {
		name         string
		rule         *FirewallRule
		updatedBy    string
		wantErr      bool
		errorPattern string
	}{
		{
			name:      "valid_activation",
			rule:      rule,
			updatedBy: "test-activator",
			wantErr:   false,
		},
		{
			name:         "activation_of_invalid_rule",
			rule:         invalidRule,
			updatedBy:    "test-activator",
			wantErr:      true,
			errorPattern: "cannot activate invalid rule",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialStatus := tt.rule.Status

			err := tt.rule.Activate(tt.updatedBy)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Activate() expected error but got nil")
					return
				}
				if !strings.Contains(err.Error(), tt.errorPattern) {
					t.Errorf("Activate() error = %v, want pattern %v", err, tt.errorPattern)
				}
				// Verify status didn't change on error
				if tt.rule.Status != initialStatus {
					t.Errorf("Activate() status changed on error")
				}
				return
			}

			if err != nil {
				t.Errorf("Activate() unexpected error = %v", err)
				return
			}

			if tt.rule.Status != RuleStatusActive {
				t.Errorf("Activate() status = %v, want %v", tt.rule.Status, RuleStatusActive)
			}
			if tt.rule.UpdatedBy != tt.updatedBy {
				t.Errorf("Activate() updatedBy = %v, want %v", tt.rule.UpdatedBy, tt.updatedBy)
			}
		})
	}
}

func TestFirewallRule_Deactivate(t *testing.T) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
	rule.Activate("activator")

	updatedBy := "deactivator-user"
	rule.Deactivate(updatedBy)

	if rule.Status != RuleStatusInactive {
		t.Errorf("Deactivate() status = %v, want %v", rule.Status, RuleStatusInactive)
	}
	if rule.UpdatedBy != updatedBy {
		t.Errorf("Deactivate() updatedBy = %v, want %v", rule.UpdatedBy, updatedBy)
	}
}

func TestFirewallRule_IsActive(t *testing.T) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	// Test inactive initially
	if rule.IsActive() {
		t.Errorf("IsActive() expected false for pending rule")
	}

	// Test active after activation
	rule.Activate("activator")
	if !rule.IsActive() {
		t.Errorf("IsActive() expected true for active rule")
	}

	// Test inactive after deactivation
	rule.Deactivate("deactivator")
	if rule.IsActive() {
		t.Errorf("IsActive() expected false for inactive rule")
	}
}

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

// Test all firewall chains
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

// Test all protocols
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

// Test all firewall actions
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

// Test port range formatting
func TestFormatPortRanges(t *testing.T) {
	tests := []struct {
		name     string
		ranges   []PortRange
		expected string
	}{
		{
			name:     "single_port",
			ranges:   []PortRange{{Start: 80, End: 80}},
			expected: "80",
		},
		{
			name:     "port_range",
			ranges:   []PortRange{{Start: 8000, End: 8999}},
			expected: "8000:8999",
		},
		{
			name:     "multiple_ranges",
			ranges:   []PortRange{{Start: 80, End: 80}, {Start: 443, End: 443}, {Start: 8000, End: 8999}},
			expected: "80,443,8000:8999",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatPortRanges(tt.ranges)
			if result != tt.expected {
				t.Errorf("formatPortRanges() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// Benchmark tests for performance validation
func BenchmarkNewFirewallRule(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)
	}
}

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

func BenchmarkFirewallRule_Validate(b *testing.B) {
	rule, _ := NewFirewallRule(testFirewallRuleName, "Description", ChainInput, ProtocolTCP, ActionAccept, testFirewallCreatedBy)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rule.Validate()
	}
}

// Test edge cases and complex scenarios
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

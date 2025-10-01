package entities

import (
	"net"
	"strings"
	"testing"
)

// TestFirewallRule_SetInterfaces tests interface configuration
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

// TestFirewallRule_SetConnectionStates tests connection state configuration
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

// TestFirewallRule_SetNATTarget tests NAT target configuration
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

// TestFirewallRule_SetLogOptions tests log option configuration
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

// TestFirewallRule_Activate tests rule activation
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

// TestFirewallRule_Deactivate tests rule deactivation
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

// TestFirewallRule_IsActive tests rule status check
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

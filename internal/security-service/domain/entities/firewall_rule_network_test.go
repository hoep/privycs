package entities

import (
	"net"
	"strings"
	"testing"
	"time"
)

// Test constants for network configuration
var (
	testValidIP      = net.IPv4(127, 0, 0, 1).String()
	testValidNetwork = net.IPv4(127, 0, 0, 0).String()
	testValidMask    = "24"
)

// TestFirewallRule_SetSourceNetwork tests source network configuration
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

// TestFirewallRule_SetDestinationNetwork tests destination network configuration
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

// TestFirewallRule_AddSourcePort tests source port configuration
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

// TestFirewallRule_AddDestinationPort tests destination port configuration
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

// TestFormatPortRanges tests port range formatting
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

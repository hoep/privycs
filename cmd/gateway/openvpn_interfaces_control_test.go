package main

import (
	"testing"
)

// TestOpenvpnControlContextStruct tests the context struct
func TestOpenvpnControlContextStruct(t *testing.T) {
	tests := []struct {
		name        string
		interfaceID int
		commandType string
	}{
		{
			name:        "Start command context",
			interfaceID: 1,
			commandType: "openvpn_start",
		},
		{
			name:        "Stop command context",
			interfaceID: 2,
			commandType: "openvpn_stop",
		},
		{
			name:        "Restart command context",
			interfaceID: 3,
			commandType: "openvpn_restart",
		},
		{
			name:        "Reload command context",
			interfaceID: 4,
			commandType: "openvpn_reload",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &openvpnControlContext{
				InterfaceID: tt.interfaceID,
				CommandType: tt.commandType,
			}

			if ctx.InterfaceID != tt.interfaceID {
				t.Errorf("Expected InterfaceID=%d, got %d", tt.interfaceID, ctx.InterfaceID)
			}

			if ctx.CommandType != tt.commandType {
				t.Errorf("Expected CommandType=%s, got %s", tt.commandType, ctx.CommandType)
			}
		})
	}
}

// TestValidStatusValues verifies the status values used in control operations
func TestValidStatusValues(t *testing.T) {
	tests := []struct {
		name   string
		status string
		valid  bool
	}{
		{
			name:   "Active status",
			status: "active",
			valid:  true,
		},
		{
			name:   "Inactive status",
			status: "inactive",
			valid:  true,
		},
		{
			name:   "Error status",
			status: "error",
			valid:  true,
		},
		{
			name:   "Invalid running status",
			status: "running",
			valid:  false,
		},
		{
			name:   "Invalid stopped status",
			status: "stopped",
			valid:  false,
		},
	}

	// Valid database constraint values
	validStatuses := map[string]bool{
		"active":   true,
		"inactive": true,
		"error":    true,
		"starting": true,
		"stopping": true,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, exists := validStatuses[tt.status]

			if exists != tt.valid {
				t.Errorf("Status %s: expected valid=%v, got %v", tt.status, tt.valid, exists)
			}
		})
	}
}

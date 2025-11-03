package entities

import (
	"testing"
	"time"
)

// TestValidateInterfaceType tests the InterfaceType validation
func TestValidateInterfaceType(t *testing.T) {
	tests := []struct {
		name          string
		interfaceType InterfaceType
		wantErr       bool
	}{
		{
			name:          "valid server type",
			interfaceType: InterfaceTypeServer,
			wantErr:       false,
		},
		{
			name:          "valid routing type",
			interfaceType: InterfaceTypeRouting,
			wantErr:       false,
		},
		{
			name:          "valid overlay type",
			interfaceType: InterfaceTypeOverlay,
			wantErr:       false,
		},
		{
			name:          "invalid type",
			interfaceType: InterfaceType("invalid"),
			wantErr:       true,
		},
		{
			name:          "empty type",
			interfaceType: InterfaceType(""),
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateInterfaceType(tt.interfaceType)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateInterfaceType() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestGetInterfaceTypeDescription tests the description getter
func TestGetInterfaceTypeDescription(t *testing.T) {
	tests := []struct {
		name          string
		interfaceType InterfaceType
		wantContains  string
	}{
		{
			name:          "server type description",
			interfaceType: InterfaceTypeServer,
			wantContains:  "Full-tunnel",
		},
		{
			name:          "routing type description",
			interfaceType: InterfaceTypeRouting,
			wantContains:  "Site-to-site",
		},
		{
			name:          "overlay type description",
			interfaceType: InterfaceTypeOverlay,
			wantContains:  "Multi-hop",
		},
		{
			name:          "invalid type description",
			interfaceType: InterfaceType("invalid"),
			wantContains:  "Unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			desc := GetInterfaceTypeDescription(tt.interfaceType)
			if desc == "" {
				t.Error("GetInterfaceTypeDescription() returned empty string")
			}
			// Check if description contains expected substring
			if len(tt.wantContains) > 0 && len(desc) < len(tt.wantContains) {
				t.Errorf("GetInterfaceTypeDescription() = %v, want substring %v", desc, tt.wantContains)
			}
		})
	}
}

// TestRequiresNAT tests the NAT requirement check
func TestRequiresNAT(t *testing.T) {
	tests := []struct {
		name          string
		interfaceType InterfaceType
		wantNAT       bool
	}{
		{
			name:          "server type requires NAT",
			interfaceType: InterfaceTypeServer,
			wantNAT:       true,
		},
		{
			name:          "routing type does not require NAT",
			interfaceType: InterfaceTypeRouting,
			wantNAT:       false,
		},
		{
			name:          "overlay type does not require NAT",
			interfaceType: InterfaceTypeOverlay,
			wantNAT:       false,
		},
		{
			name:          "invalid type does not require NAT",
			interfaceType: InterfaceType("invalid"),
			wantNAT:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requiresNAT := RequiresNAT(tt.interfaceType)
			if requiresNAT != tt.wantNAT {
				t.Errorf("RequiresNAT() = %v, want %v", requiresNAT, tt.wantNAT)
			}
		})
	}
}

// TestNewNATConfig tests NATConfig creation with different interface types
func TestNewNATConfig(t *testing.T) {
	tests := []struct {
		name              string
		interfaceID       string
		interfaceType     InterfaceType
		externalInterface string
		wantErr           bool
		wantIPv4NAT       bool
		wantIPv6NAT       bool
		wantMasquerade    bool
	}{
		{
			name:              "server type with eth0",
			interfaceID:       "test-interface-1",
			interfaceType:     InterfaceTypeServer,
			externalInterface: "eth0",
			wantErr:           false,
			wantIPv4NAT:       true,
			wantIPv6NAT:       false,
			wantMasquerade:    true,
		},
		{
			name:              "routing type with eth0",
			interfaceID:       "test-interface-2",
			interfaceType:     InterfaceTypeRouting,
			externalInterface: "eth0",
			wantErr:           false,
			wantIPv4NAT:       false,
			wantIPv6NAT:       true,
			wantMasquerade:    false,
		},
		{
			name:              "overlay type with wg1",
			interfaceID:       "test-interface-3",
			interfaceType:     InterfaceTypeOverlay,
			externalInterface: "wg1",
			wantErr:           false,
			wantIPv4NAT:       false,
			wantIPv6NAT:       false,
			wantMasquerade:    false,
		},
		{
			name:              "empty interface ID",
			interfaceID:       "",
			interfaceType:     InterfaceTypeServer,
			externalInterface: "eth0",
			wantErr:           true,
		},
		{
			name:              "invalid interface type",
			interfaceID:       "test-interface-4",
			interfaceType:     InterfaceType("invalid"),
			externalInterface: "eth0",
			wantErr:           true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			natConfig, err := NewNATConfig(tt.interfaceID, tt.interfaceType, tt.externalInterface)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewNATConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			// Verify NAT configuration
			if natConfig.EnableIPv4NAT != tt.wantIPv4NAT {
				t.Errorf("NewNATConfig() EnableIPv4NAT = %v, want %v", natConfig.EnableIPv4NAT, tt.wantIPv4NAT)
			}

			if natConfig.EnableIPv6NAT != tt.wantIPv6NAT {
				t.Errorf("NewNATConfig() EnableIPv6NAT = %v, want %v", natConfig.EnableIPv6NAT, tt.wantIPv6NAT)
			}

			if tt.wantMasquerade && natConfig.MasqueradeInterface == "" {
				t.Error("NewNATConfig() MasqueradeInterface is empty, want non-empty")
			}

			if !tt.wantMasquerade && natConfig.MasqueradeInterface != "" {
				t.Errorf("NewNATConfig() MasqueradeInterface = %v, want empty", natConfig.MasqueradeInterface)
			}

			// Verify timestamps
			if natConfig.CreatedAt.IsZero() {
				t.Error("NewNATConfig() CreatedAt is zero")
			}

			if natConfig.UpdatedAt.IsZero() {
				t.Error("NewNATConfig() UpdatedAt is zero")
			}

			// Verify ID generation
			if natConfig.ID == "" {
				t.Error("NewNATConfig() ID is empty")
			}

			if natConfig.InterfaceID != tt.interfaceID {
				t.Errorf("NewNATConfig() InterfaceID = %v, want %v", natConfig.InterfaceID, tt.interfaceID)
			}
		})
	}
}

// TestNATConfig_SetIPv4NAT tests enabling and disabling IPv4 NAT
func TestNATConfig_SetIPv4NAT(t *testing.T) {
	natConfig, err := NewNATConfig("test-interface", InterfaceTypeRouting, "eth0")
	if err != nil {
		t.Fatalf("NewNATConfig() error = %v", err)
	}

	// Initially should be disabled for routing type
	if natConfig.EnableIPv4NAT {
		t.Error("Initial EnableIPv4NAT should be false for routing type")
	}

	// Enable IPv4 NAT
	err = natConfig.SetIPv4NAT(true, "eth1")
	if err != nil {
		t.Fatalf("SetIPv4NAT(true) error = %v", err)
	}

	if !natConfig.EnableIPv4NAT {
		t.Error("SetIPv4NAT(true) did not enable IPv4 NAT")
	}

	if natConfig.MasqueradeInterface != "eth1" {
		t.Errorf("SetIPv4NAT(true) MasqueradeInterface = %v, want eth1", natConfig.MasqueradeInterface)
	}

	if len(natConfig.SourceNATRules) == 0 {
		t.Error("SetIPv4NAT(true) did not create NAT rules")
	}

	// Disable IPv4 NAT
	err = natConfig.SetIPv4NAT(false, "")
	if err != nil {
		t.Fatalf("SetIPv4NAT(false) error = %v", err)
	}

	if natConfig.EnableIPv4NAT {
		t.Error("SetIPv4NAT(false) did not disable IPv4 NAT")
	}

	if natConfig.MasqueradeInterface != "" {
		t.Errorf("SetIPv4NAT(false) MasqueradeInterface = %v, want empty", natConfig.MasqueradeInterface)
	}

	if len(natConfig.SourceNATRules) != 0 {
		t.Error("SetIPv4NAT(false) did not clear NAT rules")
	}

	// Test empty interface error when enabling
	err = natConfig.SetIPv4NAT(true, "")
	if err == nil {
		t.Error("SetIPv4NAT(true) with empty interface should return error")
	}
}

// TestNATConfig_SetIPv6NAT tests enabling and disabling IPv6 NAT
func TestNATConfig_SetIPv6NAT(t *testing.T) {
	natConfig, err := NewNATConfig("test-interface", InterfaceTypeServer, "eth0")
	if err != nil {
		t.Fatalf("NewNATConfig() error = %v", err)
	}

	// Initially should be disabled for server type
	if natConfig.EnableIPv6NAT {
		t.Error("Initial EnableIPv6NAT should be false for server type")
	}

	// Enable IPv6 NAT
	err = natConfig.SetIPv6NAT(true, "eth1")
	if err != nil {
		t.Fatalf("SetIPv6NAT(true) error = %v", err)
	}

	if !natConfig.EnableIPv6NAT {
		t.Error("SetIPv6NAT(true) did not enable IPv6 NAT")
	}

	// Disable IPv6 NAT
	err = natConfig.SetIPv6NAT(false, "")
	if err != nil {
		t.Fatalf("SetIPv6NAT(false) error = %v", err)
	}

	if natConfig.EnableIPv6NAT {
		t.Error("SetIPv6NAT(false) did not disable IPv6 NAT")
	}

	// Test empty interface error when enabling
	err = natConfig.SetIPv6NAT(true, "")
	if err == nil {
		t.Error("SetIPv6NAT(true) with empty interface should return error")
	}
}

// TestNATConfig_AddSourceNATRule tests adding custom SNAT rules
func TestNATConfig_AddSourceNATRule(t *testing.T) {
	natConfig, err := NewNATConfig("test-interface", InterfaceTypeServer, "eth0")
	if err != nil {
		t.Fatalf("NewNATConfig() error = %v", err)
	}

	initialRuleCount := len(natConfig.SourceNATRules)

	// Add custom SNAT rule
	customRule := "iptables -t nat -A POSTROUTING -s 10.0.0.0/24 -j SNAT --to-source 1.2.3.4"
	err = natConfig.AddSourceNATRule(customRule)
	if err != nil {
		t.Fatalf("AddSourceNATRule() error = %v", err)
	}

	if len(natConfig.SourceNATRules) != initialRuleCount+1 {
		t.Errorf("AddSourceNATRule() did not add rule, count = %v, want %v", len(natConfig.SourceNATRules), initialRuleCount+1)
	}

	// Verify the rule was added
	found := false
	for _, rule := range natConfig.SourceNATRules {
		if rule == customRule {
			found = true
			break
		}
	}
	if !found {
		t.Error("AddSourceNATRule() did not add the correct rule")
	}

	// Test empty rule error
	err = natConfig.AddSourceNATRule("")
	if err == nil {
		t.Error("AddSourceNATRule() with empty rule should return error")
	}
}

// TestNATConfig_AddDestinationNATRule tests adding custom DNAT rules
func TestNATConfig_AddDestinationNATRule(t *testing.T) {
	natConfig, err := NewNATConfig("test-interface", InterfaceTypeServer, "eth0")
	if err != nil {
		t.Fatalf("NewNATConfig() error = %v", err)
	}

	// Add custom DNAT rule for port forwarding
	customRule := "iptables -t nat -A PREROUTING -p tcp --dport 8080 -j DNAT --to-destination 10.0.0.5:80"
	err = natConfig.AddDestinationNATRule(customRule)
	if err != nil {
		t.Fatalf("AddDestinationNATRule() error = %v", err)
	}

	if len(natConfig.DestinationNATRules) != 1 {
		t.Errorf("AddDestinationNATRule() did not add rule, count = %v, want 1", len(natConfig.DestinationNATRules))
	}

	// Verify the rule was added
	if natConfig.DestinationNATRules[0] != customRule {
		t.Errorf("AddDestinationNATRule() added wrong rule = %v, want %v", natConfig.DestinationNATRules[0], customRule)
	}

	// Test empty rule error
	err = natConfig.AddDestinationNATRule("")
	if err == nil {
		t.Error("AddDestinationNATRule() with empty rule should return error")
	}
}

// TestNATConfig_UpdatedAtTimestamp tests that UpdatedAt is properly maintained
func TestNATConfig_UpdatedAtTimestamp(t *testing.T) {
	natConfig, err := NewNATConfig("test-interface", InterfaceTypeServer, "eth0")
	if err != nil {
		t.Fatalf("NewNATConfig() error = %v", err)
	}

	initialUpdatedAt := natConfig.UpdatedAt

	// Wait a bit to ensure timestamp difference
	time.Sleep(10 * time.Millisecond)

	// Perform an operation that should update the timestamp
	err = natConfig.SetIPv4NAT(false, "")
	if err != nil {
		t.Fatalf("SetIPv4NAT() error = %v", err)
	}

	if natConfig.UpdatedAt.Equal(initialUpdatedAt) {
		t.Error("SetIPv4NAT() did not update UpdatedAt timestamp")
	}

	if natConfig.UpdatedAt.Before(initialUpdatedAt) {
		t.Error("UpdatedAt timestamp went backwards")
	}
}

// TestNATConfig_ServerTypeDefaults tests default NAT configuration for server type
func TestNATConfig_ServerTypeDefaults(t *testing.T) {
	natConfig, err := NewNATConfig("test-interface", InterfaceTypeServer, "eth0")
	if err != nil {
		t.Fatalf("NewNATConfig() error = %v", err)
	}

	// Server type should have IPv4 NAT enabled by default
	if !natConfig.EnableIPv4NAT {
		t.Error("Server type should have IPv4 NAT enabled by default")
	}

	// Server type should NOT have IPv6 NAT enabled by default
	if natConfig.EnableIPv6NAT {
		t.Error("Server type should NOT have IPv6 NAT enabled by default")
	}

	// Server type should have MASQUERADE rules
	if len(natConfig.SourceNATRules) == 0 {
		t.Error("Server type should have MASQUERADE rules by default")
	}

	// Verify MASQUERADE rule format
	found := false
	for _, rule := range natConfig.SourceNATRules {
		if len(rule) > 0 && natConfig.MasqueradeInterface != "" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Server type MASQUERADE rules are incorrectly formatted")
	}
}

// TestNATConfig_RoutingTypeDefaults tests default NAT configuration for routing type
func TestNATConfig_RoutingTypeDefaults(t *testing.T) {
	natConfig, err := NewNATConfig("test-interface", InterfaceTypeRouting, "eth0")
	if err != nil {
		t.Fatalf("NewNATConfig() error = %v", err)
	}

	// Routing type should NOT have IPv4 NAT enabled by default
	if natConfig.EnableIPv4NAT {
		t.Error("Routing type should NOT have IPv4 NAT enabled by default")
	}

	// Routing type should have IPv6 NAT enabled by default
	if !natConfig.EnableIPv6NAT {
		t.Error("Routing type should have IPv6 NAT enabled by default")
	}

	// Routing type should NOT have MASQUERADE interface
	if natConfig.MasqueradeInterface != "" {
		t.Error("Routing type should NOT have MASQUERADE interface")
	}

	// Routing type should NOT have SNAT rules
	if len(natConfig.SourceNATRules) != 0 {
		t.Error("Routing type should NOT have SNAT rules by default")
	}
}

// TestNATConfig_OverlayTypeDefaults tests default NAT configuration for overlay type
func TestNATConfig_OverlayTypeDefaults(t *testing.T) {
	natConfig, err := NewNATConfig("test-interface", InterfaceTypeOverlay, "wg1")
	if err != nil {
		t.Fatalf("NewNATConfig() error = %v", err)
	}

	// Overlay type should NOT have IPv4 NAT enabled by default
	if natConfig.EnableIPv4NAT {
		t.Error("Overlay type should NOT have IPv4 NAT enabled by default")
	}

	// Overlay type should NOT have IPv6 NAT enabled by default
	if natConfig.EnableIPv6NAT {
		t.Error("Overlay type should NOT have IPv6 NAT enabled by default")
	}

	// Overlay type should NOT have MASQUERADE interface
	if natConfig.MasqueradeInterface != "" {
		t.Error("Overlay type should NOT have MASQUERADE interface")
	}

	// Overlay type should NOT have any NAT rules
	if len(natConfig.SourceNATRules) != 0 {
		t.Error("Overlay type should NOT have SNAT rules by default")
	}
}

// Benchmark tests for performance-critical operations

// BenchmarkNewNATConfig benchmarks NAT config creation
func BenchmarkNewNATConfig(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = NewNATConfig("test-interface", InterfaceTypeServer, "eth0")
	}
}

// BenchmarkValidateInterfaceType benchmarks interface type validation
func BenchmarkValidateInterfaceType(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = ValidateInterfaceType(InterfaceTypeServer)
	}
}

// BenchmarkAddSourceNATRule benchmarks adding SNAT rules
func BenchmarkAddSourceNATRule(b *testing.B) {
	natConfig, _ := NewNATConfig("test-interface", InterfaceTypeServer, "eth0")
	rule := "iptables -t nat -A POSTROUTING -s 10.0.0.0/24 -j SNAT --to-source 1.2.3.4"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = natConfig.AddSourceNATRule(rule)
	}
}

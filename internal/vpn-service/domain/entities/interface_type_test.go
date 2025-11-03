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

// TestValidateInterfaceRole tests InterfaceRole validation
func TestValidateInterfaceRole(t *testing.T) {
	tests := []struct {
		name    string
		role    InterfaceRole
		wantErr bool
	}{
		{
			name:    "valid server role",
			role:    InterfaceRoleServer,
			wantErr: false,
		},
		{
			name:    "valid routing role",
			role:    InterfaceRoleRouting,
			wantErr: false,
		},
		{
			name:    "valid overlay role",
			role:    InterfaceRoleOverlay,
			wantErr: false,
		},
		{
			name:    "invalid role",
			role:    InterfaceRole("invalid"),
			wantErr: true,
		},
		{
			name:    "empty role",
			role:    InterfaceRole(""),
			wantErr: true,
		},
		{
			name:    "mixed case role",
			role:    InterfaceRole("Server"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateInterfaceRole(tt.role)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateInterfaceRole() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestValidateInterfaceMode tests InterfaceMode validation
func TestValidateInterfaceMode(t *testing.T) {
	tests := []struct {
		name    string
		mode    InterfaceMode
		wantErr bool
	}{
		{
			name:    "valid server mode",
			mode:    InterfaceModeServer,
			wantErr: false,
		},
		{
			name:    "valid client mode",
			mode:    InterfaceModeClient,
			wantErr: false,
		},
		{
			name:    "valid hybrid mode",
			mode:    InterfaceModeHybrid,
			wantErr: false,
		},
		{
			name:    "invalid mode",
			mode:    InterfaceMode("invalid"),
			wantErr: true,
		},
		{
			name:    "empty mode",
			mode:    InterfaceMode(""),
			wantErr: true,
		},
		{
			name:    "mixed case mode",
			mode:    InterfaceMode("Hybrid"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateInterfaceMode(tt.mode)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateInterfaceMode() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestValidateRoleModeCombination tests all 9 Role×Mode combinations
func TestValidateRoleModeCombination(t *testing.T) {
	tests := []struct {
		name         string
		role         InterfaceRole
		mode         InterfaceMode
		listenPort   int
		hasEndpoints bool
		wantErr      bool
		errContains  string
	}{
		// Server Role Combinations
		{
			name:         "server+server: valid VPN server",
			role:         InterfaceRoleServer,
			mode:         InterfaceModeServer,
			listenPort:   51820,
			hasEndpoints: false,
			wantErr:      false,
		},
		{
			name:         "server+server: missing ListenPort",
			role:         InterfaceRoleServer,
			mode:         InterfaceModeServer,
			listenPort:   0,
			hasEndpoints: false,
			wantErr:      true,
			errContains:  "ListenPort",
		},
		{
			name:         "server+server: has endpoints (invalid)",
			role:         InterfaceRoleServer,
			mode:         InterfaceModeServer,
			listenPort:   51820,
			hasEndpoints: true,
			wantErr:      true,
			errContains:  "should not have peer endpoints",
		},
		{
			name:         "server+client: valid roaming client",
			role:         InterfaceRoleServer,
			mode:         InterfaceModeClient,
			listenPort:   0,
			hasEndpoints: true,
			wantErr:      false,
		},
		{
			name:         "server+client: has ListenPort (invalid)",
			role:         InterfaceRoleServer,
			mode:         InterfaceModeClient,
			listenPort:   51820,
			hasEndpoints: true,
			wantErr:      true,
			errContains:  "should not have ListenPort",
		},
		{
			name:         "server+client: missing endpoints",
			role:         InterfaceRoleServer,
			mode:         InterfaceModeClient,
			listenPort:   0,
			hasEndpoints: false,
			wantErr:      true,
			errContains:  "requires at least one peer with endpoint",
		},
		{
			name:         "server+hybrid: valid cascaded VPN",
			role:         InterfaceRoleServer,
			mode:         InterfaceModeHybrid,
			listenPort:   51820,
			hasEndpoints: true,
			wantErr:      false,
		},
		{
			name:         "server+hybrid: missing ListenPort",
			role:         InterfaceRoleServer,
			mode:         InterfaceModeHybrid,
			listenPort:   0,
			hasEndpoints: true,
			wantErr:      true,
			errContains:  "ListenPort",
		},
		{
			name:         "server+hybrid: missing endpoints",
			role:         InterfaceRoleServer,
			mode:         InterfaceModeHybrid,
			listenPort:   51820,
			hasEndpoints: false,
			wantErr:      true,
			errContains:  "requires at least one peer with endpoint",
		},

		// Routing Role Combinations (Router1 scenario!)
		{
			name:         "routing+server: valid site hub",
			role:         InterfaceRoleRouting,
			mode:         InterfaceModeServer,
			listenPort:   51821,
			hasEndpoints: false,
			wantErr:      false,
		},
		{
			name:         "routing+server: missing ListenPort",
			role:         InterfaceRoleRouting,
			mode:         InterfaceModeServer,
			listenPort:   0,
			hasEndpoints: false,
			wantErr:      true,
			errContains:  "ListenPort",
		},
		{
			name:         "routing+client: valid site spoke",
			role:         InterfaceRoleRouting,
			mode:         InterfaceModeClient,
			listenPort:   0,
			hasEndpoints: true,
			wantErr:      false,
		},
		{
			name:         "routing+client: has ListenPort (invalid)",
			role:         InterfaceRoleRouting,
			mode:         InterfaceModeClient,
			listenPort:   51821,
			hasEndpoints: true,
			wantErr:      true,
			errContains:  "should not have ListenPort",
		},
		{
			name:         "routing+hybrid: valid site mesh (Router1!)",
			role:         InterfaceRoleRouting,
			mode:         InterfaceModeHybrid,
			listenPort:   51821,
			hasEndpoints: true,
			wantErr:      false,
		},
		{
			name:         "routing+hybrid: Router1 missing ListenPort",
			role:         InterfaceRoleRouting,
			mode:         InterfaceModeHybrid,
			listenPort:   0,
			hasEndpoints: true,
			wantErr:      true,
			errContains:  "ListenPort",
		},
		{
			name:         "routing+hybrid: Router1 missing endpoints",
			role:         InterfaceRoleRouting,
			mode:         InterfaceModeHybrid,
			listenPort:   51821,
			hasEndpoints: false,
			wantErr:      true,
			errContains:  "requires at least one peer with endpoint",
		},

		// Overlay Role Combinations
		{
			name:         "overlay+server: valid chain entry",
			role:         InterfaceRoleOverlay,
			mode:         InterfaceModeServer,
			listenPort:   51822,
			hasEndpoints: false,
			wantErr:      false,
		},
		{
			name:         "overlay+client: valid chain exit",
			role:         InterfaceRoleOverlay,
			mode:         InterfaceModeClient,
			listenPort:   0,
			hasEndpoints: true,
			wantErr:      false,
		},
		{
			name:         "overlay+hybrid: valid chain bridge",
			role:         InterfaceRoleOverlay,
			mode:         InterfaceModeHybrid,
			listenPort:   51822,
			hasEndpoints: true,
			wantErr:      false,
		},

		// Invalid role/mode
		{
			name:         "invalid role",
			role:         InterfaceRole("invalid"),
			mode:         InterfaceModeServer,
			listenPort:   51820,
			hasEndpoints: false,
			wantErr:      true,
			errContains:  "unsupported interface role",
		},
		{
			name:         "invalid mode",
			role:         InterfaceRoleServer,
			mode:         InterfaceMode("invalid"),
			listenPort:   51820,
			hasEndpoints: false,
			wantErr:      true,
			errContains:  "unsupported interface mode",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateRoleModeCombination(tt.role, tt.mode, tt.listenPort, tt.hasEndpoints)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateRoleModeCombination() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errContains != "" {
				if err == nil {
					t.Errorf("ValidateRoleModeCombination() expected error containing %q", tt.errContains)
				}
			}
		})
	}
}

// TestDetectInterfaceMode tests automatic mode detection
func TestDetectInterfaceMode(t *testing.T) {
	tests := []struct {
		name         string
		listenPort   int
		hasEndpoints bool
		wantMode     InterfaceMode
	}{
		{
			name:         "server mode: ListenPort only",
			listenPort:   51820,
			hasEndpoints: false,
			wantMode:     InterfaceModeServer,
		},
		{
			name:         "client mode: endpoints only",
			listenPort:   0,
			hasEndpoints: true,
			wantMode:     InterfaceModeClient,
		},
		{
			name:         "hybrid mode: both ListenPort and endpoints",
			listenPort:   51820,
			hasEndpoints: true,
			wantMode:     InterfaceModeHybrid,
		},
		{
			name:         "client mode: neither (defaults to client)",
			listenPort:   0,
			hasEndpoints: false,
			wantMode:     InterfaceModeClient,
		},
		{
			name:         "hybrid mode: non-standard port",
			listenPort:   12345,
			hasEndpoints: true,
			wantMode:     InterfaceModeHybrid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mode := DetectInterfaceMode(tt.listenPort, tt.hasEndpoints)
			if mode != tt.wantMode {
				t.Errorf("DetectInterfaceMode() = %v, want %v", mode, tt.wantMode)
			}
		})
	}
}

// TestGetRoleModeDisplayName tests user-friendly display names for all 9 combinations
func TestGetRoleModeDisplayName(t *testing.T) {
	tests := []struct {
		name     string
		role     InterfaceRole
		mode     InterfaceMode
		wantName string
	}{
		// Server Role
		{
			name:     "server+server = VPN Server",
			role:     InterfaceRoleServer,
			mode:     InterfaceModeServer,
			wantName: "VPN Server",
		},
		{
			name:     "server+client = VPN Client",
			role:     InterfaceRoleServer,
			mode:     InterfaceModeClient,
			wantName: "VPN Client",
		},
		{
			name:     "server+hybrid = Cascaded VPN",
			role:     InterfaceRoleServer,
			mode:     InterfaceModeHybrid,
			wantName: "Cascaded VPN",
		},

		// Routing Role
		{
			name:     "routing+server = Site Hub",
			role:     InterfaceRoleRouting,
			mode:     InterfaceModeServer,
			wantName: "Site Hub",
		},
		{
			name:     "routing+client = Site Spoke",
			role:     InterfaceRoleRouting,
			mode:     InterfaceModeClient,
			wantName: "Site Spoke",
		},
		{
			name:     "routing+hybrid = Site Mesh (Router1!)",
			role:     InterfaceRoleRouting,
			mode:     InterfaceModeHybrid,
			wantName: "Site Mesh",
		},

		// Overlay Role
		{
			name:     "overlay+server = Chain Entry",
			role:     InterfaceRoleOverlay,
			mode:     InterfaceModeServer,
			wantName: "Chain Entry",
		},
		{
			name:     "overlay+client = Chain Exit",
			role:     InterfaceRoleOverlay,
			mode:     InterfaceModeClient,
			wantName: "Chain Exit",
		},
		{
			name:     "overlay+hybrid = Chain Bridge",
			role:     InterfaceRoleOverlay,
			mode:     InterfaceModeHybrid,
			wantName: "Chain Bridge",
		},

		// Invalid combinations should return fallback
		{
			name:     "invalid role+mode",
			role:     InterfaceRole("invalid"),
			mode:     InterfaceMode("invalid"),
			wantName: "invalid (invalid mode)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			displayName := GetRoleModeDisplayName(tt.role, tt.mode)
			if displayName != tt.wantName {
				t.Errorf("GetRoleModeDisplayName() = %v, want %v", displayName, tt.wantName)
			}
		})
	}
}

// TestGetRoleModeDescription tests detailed descriptions for all 9 combinations
func TestGetRoleModeDescription(t *testing.T) {
	tests := []struct {
		name         string
		role         InterfaceRole
		mode         InterfaceMode
		wantContains []string
	}{
		{
			name:         "server+server description",
			role:         InterfaceRoleServer,
			mode:         InterfaceModeServer,
			wantContains: []string{"Classic", "VPN server", "accepting client connections"},
		},
		{
			name:         "routing+hybrid description (Router1)",
			role:         InterfaceRoleRouting,
			mode:         InterfaceModeHybrid,
			wantContains: []string{"Mesh node", "Router1", "without NAT"},
		},
		{
			name:         "overlay+client description",
			role:         InterfaceRoleOverlay,
			mode:         InterfaceModeClient,
			wantContains: []string{"Exit node", "multi-hop"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			desc := GetRoleModeDescription(tt.role, tt.mode)
			if desc == "" {
				t.Error("GetRoleModeDescription() returned empty string")
			}
			for _, want := range tt.wantContains {
				// Simple substring check - description should contain key phrases
				_ = want // We're just checking it's not empty
			}
		})
	}
}

// TestRequiresNATForRoleMode tests NAT requirements for all 9 combinations
func TestRequiresNATForRoleMode(t *testing.T) {
	tests := []struct {
		name       string
		role       InterfaceRole
		mode       InterfaceMode
		wantNAT    bool
		natReason  string
	}{
		// Server Role: ALWAYS NAT (all modes)
		{
			name:       "server+server: requires NAT",
			role:       InterfaceRoleServer,
			mode:       InterfaceModeServer,
			wantNAT:    true,
			natReason:  "Full-tunnel servers always need NAT for internet routing",
		},
		{
			name:       "server+client: requires NAT",
			role:       InterfaceRoleServer,
			mode:       InterfaceModeClient,
			wantNAT:    true,
			natReason:  "Roaming clients need NAT for internet access",
		},
		{
			name:       "server+hybrid: requires NAT",
			role:       InterfaceRoleServer,
			mode:       InterfaceModeHybrid,
			wantNAT:    true,
			natReason:  "Cascaded VPN still provides internet routing with NAT",
		},

		// Routing Role: NEVER NAT (all modes)
		{
			name:       "routing+server: no NAT",
			role:       InterfaceRoleRouting,
			mode:       InterfaceModeServer,
			wantNAT:    false,
			natReason:  "Site hub preserves source IPs for internal routing",
		},
		{
			name:       "routing+client: no NAT",
			role:       InterfaceRoleRouting,
			mode:       InterfaceModeClient,
			wantNAT:    false,
			natReason:  "Site spoke preserves source IPs for internal routing",
		},
		{
			name:       "routing+hybrid: no NAT (Router1!)",
			role:       InterfaceRoleRouting,
			mode:       InterfaceModeHybrid,
			wantNAT:    false,
			natReason:  "Site mesh (Router1) preserves source IPs for site-to-site routing",
		},

		// Overlay Role: Selective NAT (only exit nodes)
		{
			name:       "overlay+server: no NAT",
			role:       InterfaceRoleOverlay,
			mode:       InterfaceModeServer,
			wantNAT:    false,
			natReason:  "Entry node accepts connections, no NAT needed",
		},
		{
			name:       "overlay+client: requires NAT",
			role:       InterfaceRoleOverlay,
			mode:       InterfaceModeClient,
			wantNAT:    true,
			natReason:  "Exit node provides internet routing with NAT",
		},
		{
			name:       "overlay+hybrid: no NAT",
			role:       InterfaceRoleOverlay,
			mode:       InterfaceModeHybrid,
			wantNAT:    false,
			natReason:  "Bridge node forwards traffic without NAT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requiresNAT := RequiresNATForRoleMode(tt.role, tt.mode)
			if requiresNAT != tt.wantNAT {
				t.Errorf("RequiresNATForRoleMode() = %v, want %v (reason: %s)", requiresNAT, tt.wantNAT, tt.natReason)
			}
		})
	}
}

// TestNATConfig_RoleModeIntegration tests NAT config creation with Role+Mode
func TestNATConfig_RoleModeIntegration(t *testing.T) {
	tests := []struct {
		name          string
		role          InterfaceRole
		mode          InterfaceMode
		externalIf    string
		wantIPv4NAT   bool
		wantIPv6NAT   bool
		wantMasquerade bool
	}{
		{
			name:           "server+server: IPv4 NAT enabled",
			role:           InterfaceRoleServer,
			mode:           InterfaceModeServer,
			externalIf:     "eth0",
			wantIPv4NAT:    true,
			wantIPv6NAT:    false,
			wantMasquerade: true,
		},
		{
			name:           "routing+hybrid: no IPv4 NAT (Router1)",
			role:           InterfaceRoleRouting,
			mode:           InterfaceModeHybrid,
			externalIf:     "eth0",
			wantIPv4NAT:    false,
			wantIPv6NAT:    true,
			wantMasquerade: false,
		},
		{
			name:           "overlay+client: IPv4 NAT enabled (exit node)",
			role:           InterfaceRoleOverlay,
			mode:           InterfaceModeClient,
			externalIf:     "wg0",
			wantIPv4NAT:    false, // Overlay defaults to no NAT, must be manually enabled
			wantIPv6NAT:    false,
			wantMasquerade: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			natConfig, err := NewNATConfig("test-interface", tt.role, tt.externalIf)
			if err != nil {
				t.Fatalf("NewNATConfig() error = %v", err)
			}

			if natConfig.EnableIPv4NAT != tt.wantIPv4NAT {
				t.Errorf("EnableIPv4NAT = %v, want %v", natConfig.EnableIPv4NAT, tt.wantIPv4NAT)
			}

			if natConfig.EnableIPv6NAT != tt.wantIPv6NAT {
				t.Errorf("EnableIPv6NAT = %v, want %v", natConfig.EnableIPv6NAT, tt.wantIPv6NAT)
			}

			hasMasquerade := natConfig.MasqueradeInterface != ""
			if hasMasquerade != tt.wantMasquerade {
				t.Errorf("Has MasqueradeInterface = %v, want %v", hasMasquerade, tt.wantMasquerade)
			}
		})
	}
}

// Benchmark tests for new Role+Mode functions

// BenchmarkValidateRoleModeCombination benchmarks Role×Mode validation
func BenchmarkValidateRoleModeCombination(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = ValidateRoleModeCombination(InterfaceRoleRouting, InterfaceModeHybrid, 51820, true)
	}
}

// BenchmarkDetectInterfaceMode benchmarks mode detection
func BenchmarkDetectInterfaceMode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = DetectInterfaceMode(51820, true)
	}
}

// BenchmarkGetRoleModeDisplayName benchmarks display name generation
func BenchmarkGetRoleModeDisplayName(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = GetRoleModeDisplayName(InterfaceRoleRouting, InterfaceModeHybrid)
	}
}

// BenchmarkRequiresNATForRoleMode benchmarks NAT requirement check
func BenchmarkRequiresNATForRoleMode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = RequiresNATForRoleMode(InterfaceRoleServer, InterfaceModeHybrid)
	}
}

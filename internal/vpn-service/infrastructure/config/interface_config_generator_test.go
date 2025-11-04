package config

import (
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// MockExternalInterfaceDetector mocks the external interface detector for testing
type MockExternalInterfaceDetector struct {
	InterfaceName string
	Error         error
}

func (m *MockExternalInterfaceDetector) DetectExternalInterface() (string, error) {
	if m.Error != nil {
		return "", m.Error
	}
	return m.InterfaceName, nil
}

func (m *MockExternalInterfaceDetector) GetDefaultRoute() (string, error) {
	return m.DetectExternalInterface()
}

// TestNewInterfaceConfigGenerator tests constructor
func TestNewInterfaceConfigGenerator(t *testing.T) {
	t.Run("with nil detector uses default", func(t *testing.T) {
		generator := NewInterfaceConfigGenerator(nil)
		if generator == nil {
			t.Fatal("NewInterfaceConfigGenerator() returned nil")
		}
		if generator.externalInterfaceDetector == nil {
			t.Error("externalInterfaceDetector should not be nil")
		}
	})

	t.Run("with custom detector", func(t *testing.T) {
		mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
		generator := NewInterfaceConfigGenerator(mockDetector)
		if generator == nil {
			t.Fatal("NewInterfaceConfigGenerator() returned nil")
		}
		if generator.externalInterfaceDetector != mockDetector {
			t.Error("externalInterfaceDetector should match provided detector")
		}
	})
}

// TestGeneratePostUp_ServerRole tests PostUp generation for Server role
func TestGeneratePostUp_ServerRole(t *testing.T) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)

	tests := []struct {
		name              string
		mode              entities.InterfaceMode
		wantForwarding    bool
		wantMasquerade    bool
		wantForwardRules  bool
	}{
		{
			name:              "server+server: VPN Server with NAT",
			mode:              entities.InterfaceModeServer,
			wantForwarding:    true,
			wantMasquerade:    true,
			wantForwardRules:  true,
		},
		{
			name:              "server+client: VPN Client with NAT",
			mode:              entities.InterfaceModeClient,
			wantForwarding:    true,
			wantMasquerade:    true,
			wantForwardRules:  true,
		},
		{
			name:              "server+hybrid: Cascaded VPN with NAT",
			mode:              entities.InterfaceModeHybrid,
			wantForwarding:    true,
			wantMasquerade:    true,
			wantForwardRules:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listenPort := 51820
			if tt.mode == entities.InterfaceModeClient {
				listenPort = 0
			}
			iface := createTestInterface("wg0", entities.InterfaceRoleServer, tt.mode, listenPort)
			if iface.NATConfig != nil {
				iface.NATConfig.ExternalInterface = "eth0"
			}

			commands, err := generator.GeneratePostUp(iface)
			if err != nil {
				t.Fatalf("GeneratePostUp() error = %v", err)
			}

			commandsStr := strings.Join(commands, "\n")

			if tt.wantForwarding {
				if !strings.Contains(commandsStr, "net.ipv4.ip_forward=1") {
					t.Error("PostUp should enable IPv4 forwarding")
				}
			}

			if tt.wantMasquerade {
				if !strings.Contains(commandsStr, "MASQUERADE") {
					t.Error("PostUp should enable MASQUERADE for Server role")
				}
			}

			if tt.wantForwardRules {
				if !strings.Contains(commandsStr, "FORWARD") {
					t.Error("PostUp should contain FORWARD rules")
				}
			}
		})
	}
}

// TestGeneratePostUp_RoutingRole tests PostUp generation for Routing role
func TestGeneratePostUp_RoutingRole(t *testing.T) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)

	tests := []struct {
		name              string
		mode              entities.InterfaceMode
		wantForwarding    bool
		wantMasquerade    bool
		wantForwardRules  bool
	}{
		{
			name:              "routing+server: Site Hub without NAT",
			mode:              entities.InterfaceModeServer,
			wantForwarding:    true,
			wantMasquerade:    false,
			wantForwardRules:  true,
		},
		{
			name:              "routing+client: Site Spoke without NAT",
			mode:              entities.InterfaceModeClient,
			wantForwarding:    true,
			wantMasquerade:    false,
			wantForwardRules:  true,
		},
		{
			name:              "routing+hybrid: Site Mesh (Router1) without NAT",
			mode:              entities.InterfaceModeHybrid,
			wantForwarding:    true,
			wantMasquerade:    false,
			wantForwardRules:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listenPort := 51821
			if tt.mode == entities.InterfaceModeClient {
				listenPort = 0
			}
			iface := createTestInterface("wg1", entities.InterfaceRoleRouting, tt.mode, listenPort)
			iface.NATConfig = nil // Routing role has no NAT

			commands, err := generator.GeneratePostUp(iface)
			if err != nil {
				t.Fatalf("GeneratePostUp() error = %v", err)
			}

			commandsStr := strings.Join(commands, "\n")

			if tt.wantForwarding {
				if !strings.Contains(commandsStr, "net.ipv4.ip_forward=1") {
					t.Error("PostUp should enable IPv4 forwarding")
				}
			}

			if tt.wantMasquerade {
				t.Error("PostUp should NOT enable MASQUERADE for Routing role")
			} else {
				if strings.Contains(commandsStr, "MASQUERADE") {
					t.Error("PostUp should NOT contain MASQUERADE for Routing role")
				}
			}

			if tt.wantForwardRules {
				if !strings.Contains(commandsStr, "FORWARD") {
					t.Error("PostUp should contain FORWARD rules")
				}
			}
		})
	}
}

// TestGeneratePostUp_OverlayRole tests PostUp generation for Overlay role
func TestGeneratePostUp_OverlayRole(t *testing.T) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)

	tests := []struct {
		name              string
		mode              entities.InterfaceMode
		enableNAT         bool
		wantForwarding    bool
		wantMasquerade    bool
	}{
		{
			name:              "overlay+server: Chain Entry without NAT",
			mode:              entities.InterfaceModeServer,
			enableNAT:         false,
			wantForwarding:    true,
			wantMasquerade:    false,
		},
		{
			name:              "overlay+client: Chain Exit with NAT",
			mode:              entities.InterfaceModeClient,
			enableNAT:         true,
			wantForwarding:    true,
			wantMasquerade:    true,
		},
		{
			name:              "overlay+hybrid: Chain Bridge without NAT",
			mode:              entities.InterfaceModeHybrid,
			enableNAT:         false,
			wantForwarding:    true,
			wantMasquerade:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listenPort := 51822
			if tt.mode == entities.InterfaceModeClient {
				listenPort = 0
			}
			iface := createTestInterface("wg2", entities.InterfaceRoleOverlay, tt.mode, listenPort)

			if tt.enableNAT {
				iface.NATConfig.EnableIPv4NAT = true
				iface.NATConfig.ExternalInterface = "eth0"
			} else {
				iface.NATConfig = nil
			}

			commands, err := generator.GeneratePostUp(iface)
			if err != nil {
				t.Fatalf("GeneratePostUp() error = %v", err)
			}

			commandsStr := strings.Join(commands, "\n")

			if tt.wantForwarding {
				if !strings.Contains(commandsStr, "net.ipv4.ip_forward=1") {
					t.Error("PostUp should enable IPv4 forwarding")
				}
			}

			if tt.wantMasquerade {
				if !strings.Contains(commandsStr, "MASQUERADE") {
					t.Error("PostUp should enable MASQUERADE for Overlay+Client")
				}
			} else {
				if strings.Contains(commandsStr, "MASQUERADE") {
					t.Error("PostUp should NOT contain MASQUERADE for this mode")
				}
			}
		})
	}
}

// TestGeneratePostDown tests PostDown cleanup commands
func TestGeneratePostDown(t *testing.T) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)

	tests := []struct {
		name              string
		role              entities.InterfaceRole
		mode              entities.InterfaceMode
		hasNAT            bool
		wantNATCleanup    bool
		wantForwardCleanup bool
	}{
		{
			name:               "server+server: cleanup NAT rules",
			role:               entities.InterfaceRoleServer,
			mode:               entities.InterfaceModeServer,
			hasNAT:             true,
			wantNATCleanup:     true,
			wantForwardCleanup: true,
		},
		{
			name:               "routing+hybrid: cleanup forward rules only",
			role:               entities.InterfaceRoleRouting,
			mode:               entities.InterfaceModeHybrid,
			hasNAT:             false,
			wantNATCleanup:     false,
			wantForwardCleanup: true,
		},
		{
			name:               "overlay+client: cleanup NAT and forward rules",
			role:               entities.InterfaceRoleOverlay,
			mode:               entities.InterfaceModeClient,
			hasNAT:             true,
			wantNATCleanup:     true,
			wantForwardCleanup: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listenPort := 51820
			if tt.mode == entities.InterfaceModeClient {
				listenPort = 0
			}
			iface := createTestInterface("wg0", tt.role, tt.mode, listenPort)

			if tt.hasNAT {
				iface.NATConfig.EnableIPv4NAT = true
				iface.NATConfig.ExternalInterface = "eth0"
			} else {
				iface.NATConfig = nil
			}

			commands, err := generator.GeneratePostDown(iface)
			if err != nil {
				t.Fatalf("GeneratePostDown() error = %v", err)
			}

			commandsStr := strings.Join(commands, "\n")

			// Check for -D (delete) flags
			if !strings.Contains(commandsStr, " -D ") {
				t.Error("PostDown should contain delete operations (-D flag)")
			}

			if tt.wantNATCleanup {
				if !strings.Contains(commandsStr, "nat") || !strings.Contains(commandsStr, "MASQUERADE") {
					t.Error("PostDown should cleanup NAT rules")
				}
			} else {
				if strings.Contains(commandsStr, "MASQUERADE") {
					t.Error("PostDown should NOT cleanup NAT rules for this role")
				}
			}

			if tt.wantForwardCleanup {
				if !strings.Contains(commandsStr, "FORWARD") {
					t.Error("PostDown should cleanup FORWARD rules")
				}
			}
		})
	}
}

// TestGenerateInterfaceConfig tests complete config generation
func TestGenerateInterfaceConfig(t *testing.T) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)

	t.Run("valid interface with all fields", func(t *testing.T) {
		iface := createTestInterface("wg0", entities.InterfaceRoleServer, entities.InterfaceModeServer, 51820)
		iface.Config.DNS = []string{"1.1.1.1", "8.8.8.8"}
		iface.Config.MTU = 1400
		iface.Config.Table = "auto"
		iface.NATConfig.ExternalInterface = "eth0"

		config, err := generator.GenerateInterfaceConfig(iface)
		if err != nil {
			t.Fatalf("GenerateInterfaceConfig() error = %v", err)
		}

		if config == nil {
			t.Fatal("GenerateInterfaceConfig() returned nil config")
		}

		if config.Interface.PrivateKey != iface.Config.PrivateKey {
			t.Error("PrivateKey mismatch")
		}

		if len(config.Interface.Address) != len(iface.Config.Address) {
			t.Errorf("Address count = %d, want %d", len(config.Interface.Address), len(iface.Config.Address))
		}

		if len(config.Interface.PostUp) == 0 {
			t.Error("PostUp commands should be generated")
		}

		if len(config.Interface.PostDown) == 0 {
			t.Error("PostDown commands should be generated")
		}
	})

	t.Run("invalid role", func(t *testing.T) {
		iface := createTestInterface("wg0", entities.InterfaceRole("invalid"), entities.InterfaceModeServer, 51820)

		_, err := generator.GenerateInterfaceConfig(iface)
		if err == nil {
			t.Error("GenerateInterfaceConfig() should fail with invalid role")
		}
	})

	t.Run("invalid mode", func(t *testing.T) {
		iface := createTestInterface("wg0", entities.InterfaceRoleServer, entities.InterfaceMode("invalid"), 51820)

		_, err := generator.GenerateInterfaceConfig(iface)
		if err == nil {
			t.Error("GenerateInterfaceConfig() should fail with invalid mode")
		}
	})
}

// TestGenerateWireGuardConfig tests complete config file generation
func TestGenerateWireGuardConfig(t *testing.T) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)

	config := &WireGuardConfig{
		Interface: WireGuardInterface{
			PrivateKey: "test-private-key",
			Address:    []string{"10.0.0.1/24"},
			ListenPort: "51820",
			DNS:        []string{"1.1.1.1"},
			MTU:        "1420",
			PostUp:     []string{"iptables -A FORWARD -i wg0 -j ACCEPT"},
			PostDown:   []string{"iptables -D FORWARD -i wg0 -j ACCEPT"},
		},
		Peers: []WireGuardPeer{
			{
				PublicKey:           "peer-public-key",
				AllowedIPs:          []string{"10.0.0.2/32"},
				Endpoint:            "1.2.3.4:51820",
				PersistentKeepalive: "25",
			},
		},
	}

	result := generator.GenerateWireGuardConfig(config)

	if result == "" {
		t.Fatal("GenerateWireGuardConfig() returned empty string")
	}

	// Check for required sections
	if !strings.Contains(result, "[Interface]") {
		t.Error("Generated config should contain [Interface] section")
	}

	if !strings.Contains(result, "[Peer]") {
		t.Error("Generated config should contain [Peer] section")
	}

	// Check for required fields
	requiredFields := []string{
		"PrivateKey",
		"Address",
		"ListenPort",
		"DNS",
		"MTU",
		"PostUp",
		"PostDown",
		"PublicKey",
		"AllowedIPs",
		"Endpoint",
		"PersistentKeepalive",
	}

	for _, field := range requiredFields {
		if !strings.Contains(result, field) {
			t.Errorf("Generated config should contain %s field", field)
		}
	}
}

// Helper function to create test interface
func createTestInterface(name string, role entities.InterfaceRole, mode entities.InterfaceMode, listenPort int) *entities.VPNInterface {
	config := entities.InterfaceConfig{
		Address:    []string{"10.0.0.1/24"},
		ListenPort: listenPort,
		PrivateKey: "test-private-key",
		PublicKey:  "test-public-key",
		MTU:        1420,
	}

	iface, _ := entities.NewVPNInterface(
		name,
		entities.VPNTypeWireGuard,
		role,
		mode,
		config,
		"eth0",
	)

	return iface
}

// Benchmark tests

// BenchmarkGeneratePostUp benchmarks PostUp generation
func BenchmarkGeneratePostUp(b *testing.B) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)
	iface := createTestInterface("wg0", entities.InterfaceRoleServer, entities.InterfaceModeServer, 51820)
	iface.NATConfig.ExternalInterface = "eth0"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = generator.GeneratePostUp(iface)
	}
}

// BenchmarkGeneratePostDown benchmarks PostDown generation
func BenchmarkGeneratePostDown(b *testing.B) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)
	iface := createTestInterface("wg0", entities.InterfaceRoleServer, entities.InterfaceModeServer, 51820)
	iface.NATConfig.ExternalInterface = "eth0"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = generator.GeneratePostDown(iface)
	}
}

// BenchmarkGenerateInterfaceConfig benchmarks complete config generation
func BenchmarkGenerateInterfaceConfig(b *testing.B) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)
	iface := createTestInterface("wg0", entities.InterfaceRoleServer, entities.InterfaceModeServer, 51820)
	iface.NATConfig.ExternalInterface = "eth0"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = generator.GenerateInterfaceConfig(iface)
	}
}

// TestHelperFunctions tests helper methods for coverage
func TestHelperFunctions(t *testing.T) {
	generator := NewInterfaceConfigGenerator(nil)

	t.Run("getFirstSubnet with valid CIDR", func(t *testing.T) {
		subnet := generator.getFirstSubnet([]string{"10.0.0.1/24"})
		if subnet != "10.0.0.0/24" {
			t.Errorf("getFirstSubnet() = %s, want 10.0.0.0/24", subnet)
		}
	})

	t.Run("getFirstSubnet with empty addresses", func(t *testing.T) {
		subnet := generator.getFirstSubnet([]string{})
		if subnet != "0.0.0.0/0" {
			t.Errorf("getFirstSubnet() with empty = %s, want 0.0.0.0/0", subnet)
		}
	})

	t.Run("getFirstSubnet with invalid CIDR", func(t *testing.T) {
		subnet := generator.getFirstSubnet([]string{"invalid"})
		if subnet != "invalid" {
			t.Errorf("getFirstSubnet() with invalid = %s, want invalid", subnet)
		}
	})

	t.Run("getFirstIPv6Subnet with valid IPv6", func(t *testing.T) {
		subnet := generator.getFirstIPv6Subnet([]string{"10.0.0.1/24", "fd00::1/64"})
		if subnet != "fd00::1/64" {
			t.Errorf("getFirstIPv6Subnet() = %s, want fd00::1/64", subnet)
		}
	})

	t.Run("getFirstIPv6Subnet with no IPv6", func(t *testing.T) {
		subnet := generator.getFirstIPv6Subnet([]string{"10.0.0.1/24"})
		if subnet != "::/0" {
			t.Errorf("getFirstIPv6Subnet() with no IPv6 = %s, want ::/0", subnet)
		}
	})

	t.Run("getFirstIPv6Subnet with empty addresses", func(t *testing.T) {
		subnet := generator.getFirstIPv6Subnet([]string{})
		if subnet != "::/0" {
			t.Errorf("getFirstIPv6Subnet() with empty = %s, want ::/0", subnet)
		}
	})

	t.Run("getFirstIPv6Subnet with invalid CIDR", func(t *testing.T) {
		subnet := generator.getFirstIPv6Subnet([]string{"invalid"})
		if subnet != "::/0" {
			t.Errorf("getFirstIPv6Subnet() with invalid = %s, want ::/0", subnet)
		}
	})

	t.Run("formatListenPort with zero", func(t *testing.T) {
		port := generator.formatListenPort(0)
		if port != "" {
			t.Errorf("formatListenPort(0) = %s, want empty string", port)
		}
	})

	t.Run("formatListenPort with valid port", func(t *testing.T) {
		port := generator.formatListenPort(51820)
		if port != "51820" {
			t.Errorf("formatListenPort(51820) = %s, want 51820", port)
		}
	})

	t.Run("formatMTU with zero uses default", func(t *testing.T) {
		mtu := generator.formatMTU(0)
		if mtu != "1420" {
			t.Errorf("formatMTU(0) = %s, want 1420 (default)", mtu)
		}
	})

	t.Run("formatMTU with valid MTU", func(t *testing.T) {
		mtu := generator.formatMTU(1400)
		if mtu != "1400" {
			t.Errorf("formatMTU(1400) = %s, want 1400", mtu)
		}
	})
}

// TestGenerateInterfaceConfig_EdgeCases tests edge cases for complete coverage
func TestGenerateInterfaceConfig_EdgeCases(t *testing.T) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)

	t.Run("nil interface", func(t *testing.T) {
		_, err := generator.GenerateInterfaceConfig(nil)
		if err == nil {
			t.Error("GenerateInterfaceConfig() with nil should return error")
		}
	})

	t.Run("interface with custom PreUp/PostUp/PreDown/PostDown", func(t *testing.T) {
		iface := createTestInterface("wg0", entities.InterfaceRoleServer, entities.InterfaceModeServer, 51820)
		iface.Config.PreUp = []string{"echo PreUp"}
		iface.Config.PostUp = []string{"echo PostUp"}
		iface.Config.PreDown = []string{"echo PreDown"}
		iface.Config.PostDown = []string{"echo PostDown"}
		iface.NATConfig.ExternalInterface = "eth0"

		config, err := generator.GenerateInterfaceConfig(iface)
		if err != nil {
			t.Fatalf("GenerateInterfaceConfig() error = %v", err)
		}

		if len(config.Interface.PreUp) == 0 {
			t.Error("Custom PreUp should be included")
		}
		if len(config.Interface.PostUp) == 0 {
			t.Error("Custom PostUp should be included")
		}
		if len(config.Interface.PreDown) == 0 {
			t.Error("Custom PreDown should be included")
		}
		if len(config.Interface.PostDown) == 0 {
			t.Error("Custom PostDown should be included")
		}
	})
}

// TestGeneratePostUp_WithIPv6NAT tests IPv6 NAT generation
func TestGeneratePostUp_WithIPv6NAT(t *testing.T) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)

	t.Run("server role with IPv6 NAT", func(t *testing.T) {
		iface := createTestInterface("wg0", entities.InterfaceRoleServer, entities.InterfaceModeServer, 51820)
		iface.Config.Address = []string{"10.0.0.1/24", "fd00::1/64"}
		iface.NATConfig.EnableIPv6NAT = true
		iface.NATConfig.ExternalInterface = "eth0"

		commands, err := generator.GeneratePostUp(iface)
		if err != nil {
			t.Fatalf("GeneratePostUp() error = %v", err)
		}

		commandsStr := strings.Join(commands, "\n")
		if !strings.Contains(commandsStr, "ip6tables") {
			t.Error("PostUp should contain ip6tables rules for IPv6 NAT")
		}
	})

	t.Run("routing role with IPv6 NAT", func(t *testing.T) {
		iface := createTestInterface("wg1", entities.InterfaceRoleRouting, entities.InterfaceModeServer, 51821)
		iface.Config.Address = []string{"10.0.0.1/24", "fd00::1/64"}
		iface.NATConfig = &entities.NATConfig{
			EnableIPv6NAT:     true,
			ExternalInterface: "eth0",
		}

		commands, err := generator.GeneratePostUp(iface)
		if err != nil {
			t.Fatalf("GeneratePostUp() error = %v", err)
		}

		commandsStr := strings.Join(commands, "\n")
		if !strings.Contains(commandsStr, "ip6tables") {
			t.Error("PostUp should contain ip6tables rules for IPv6 NAT")
		}
		// Should NOT contain IPv4 MASQUERADE for routing role
		if strings.Count(commandsStr, "MASQUERADE") > 1 {
			t.Error("Routing role should only have IPv6 MASQUERADE, not IPv4")
		}
	})
}

// TestGeneratePostDown_WithIPv6NAT tests IPv6 NAT cleanup
func TestGeneratePostDown_WithIPv6NAT(t *testing.T) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)

	t.Run("server role IPv6 NAT cleanup", func(t *testing.T) {
		iface := createTestInterface("wg0", entities.InterfaceRoleServer, entities.InterfaceModeServer, 51820)
		iface.Config.Address = []string{"10.0.0.1/24", "fd00::1/64"}
		iface.NATConfig.EnableIPv6NAT = true
		iface.NATConfig.ExternalInterface = "eth0"

		commands, err := generator.GeneratePostDown(iface)
		if err != nil {
			t.Fatalf("GeneratePostDown() error = %v", err)
		}

		commandsStr := strings.Join(commands, "\n")
		if !strings.Contains(commandsStr, "ip6tables") {
			t.Error("PostDown should cleanup ip6tables rules")
		}
	})

	t.Run("routing role IPv6 NAT cleanup", func(t *testing.T) {
		iface := createTestInterface("wg1", entities.InterfaceRoleRouting, entities.InterfaceModeHybrid, 51821)
		iface.Config.Address = []string{"10.0.0.1/24", "fd00::1/64"}
		iface.NATConfig = &entities.NATConfig{
			EnableIPv6NAT:     true,
			ExternalInterface: "eth0",
		}

		commands, err := generator.GeneratePostDown(iface)
		if err != nil {
			t.Fatalf("GeneratePostDown() error = %v", err)
		}

		commandsStr := strings.Join(commands, "\n")
		if !strings.Contains(commandsStr, "ip6tables") {
			t.Error("PostDown should cleanup ip6tables rules")
		}
	})
}

// TestGenerateWireGuardConfig_OptionalFields tests config generation with optional fields
func TestGenerateWireGuardConfig_OptionalFields(t *testing.T) {
	mockDetector := &MockExternalInterfaceDetector{InterfaceName: "eth0"}
	generator := NewInterfaceConfigGenerator(mockDetector)

	t.Run("minimal config", func(t *testing.T) {
		config := &WireGuardConfig{
			Interface: WireGuardInterface{
				PrivateKey: "test-key",
				Address:    []string{"10.0.0.1/24"},
			},
		}

		result := generator.GenerateWireGuardConfig(config)
		if result == "" {
			t.Fatal("GenerateWireGuardConfig() returned empty string")
		}
		if !strings.Contains(result, "[Interface]") {
			t.Error("Should contain [Interface] section")
		}
	})

	t.Run("peer without keepalive", func(t *testing.T) {
		config := &WireGuardConfig{
			Interface: WireGuardInterface{
				PrivateKey: "test-key",
				Address:    []string{"10.0.0.1/24"},
			},
			Peers: []WireGuardPeer{
				{
					PublicKey:           "peer-key",
					AllowedIPs:          []string{"10.0.0.2/32"},
					PersistentKeepalive: "0",
				},
			},
		}

		result := generator.GenerateWireGuardConfig(config)
		// PersistentKeepalive should NOT be included if it's "0"
		if strings.Contains(result, "PersistentKeepalive = 0") {
			t.Error("PersistentKeepalive = 0 should not be included")
		}
	})

	t.Run("peer with preshared key", func(t *testing.T) {
		config := &WireGuardConfig{
			Interface: WireGuardInterface{
				PrivateKey: "test-key",
				Address:    []string{"10.0.0.1/24"},
			},
			Peers: []WireGuardPeer{
				{
					PublicKey:    "peer-key",
					PresharedKey: "preshared-key",
					AllowedIPs:   []string{"10.0.0.2/32"},
				},
			},
		}

		result := generator.GenerateWireGuardConfig(config)
		if !strings.Contains(result, "PresharedKey = preshared-key") {
			t.Error("Should include PresharedKey")
		}
	})
}

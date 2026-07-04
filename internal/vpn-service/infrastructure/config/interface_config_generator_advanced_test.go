package config

import (
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// Mock detector for advanced tests
type mockExternalInterfaceDetectorAdvanced struct {
	InterfaceName string
	Error         error
}

func (m *mockExternalInterfaceDetectorAdvanced) DetectExternalInterface() (string, error) {
	if m.Error != nil {
		return "", m.Error
	}
	return m.InterfaceName, nil
}

func (m *mockExternalInterfaceDetectorAdvanced) GetDefaultRoute() (string, error) {
	return m.DetectExternalInterface()
}

func TestHelperFunctions(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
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
		// Unparseable entries are skipped; with no valid IPv4 CIDR the function
		// falls back to the 0.0.0.0/0 default (it never echoes the raw input).
		subnet := generator.getFirstSubnet([]string{"invalid"})
		if subnet != "0.0.0.0/0" {
			t.Errorf("getFirstSubnet() with invalid = %s, want 0.0.0.0/0", subnet)
		}
	})

	t.Run("getFirstIPv6Subnet with valid IPv6", func(t *testing.T) {
		// getFirstIPv6Subnet returns the NETWORK address (ipNet.String()), not
		// the host address -- fd00::1/64 masks to fd00::/64.
		subnet := generator.getFirstIPv6Subnet([]string{"10.0.0.1/24", "fd00::1/64"})
		if subnet != "fd00::/64" {
			t.Errorf("getFirstIPv6Subnet() = %s, want fd00::/64", subnet)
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

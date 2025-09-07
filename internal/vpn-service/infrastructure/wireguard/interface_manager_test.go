package wireguard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

func TestNewInterfaceManager(t *testing.T) {
	im := NewInterfaceManager()

	if im == nil {
		t.Fatal("NewInterfaceManager returned nil")
	}

	if im.keyManager == nil {
		t.Error("KeyManager should be initialized")
	}

	if im.configPath != "/etc/wireguard" {
		t.Errorf("Expected config path /etc/wireguard, got %s", im.configPath)
	}
}

func TestInterfaceManager_validateInterfaceName(t *testing.T) {
	im := NewInterfaceManager()

	tests := []struct {
		name      string
		input     string
		wantError bool
	}{
		{
			name:      "valid name",
			input:     "wg0",
			wantError: false,
		},
		{
			name:      "valid name with underscore",
			input:     "wg_server",
			wantError: false,
		},
		{
			name:      "empty name",
			input:     "",
			wantError: true,
		},
		{
			name:      "too long name",
			input:     "very_long_interface_name",
			wantError: true,
		},
		{
			name:      "starts with digit",
			input:     "0wg",
			wantError: true,
		},
		{
			name:      "invalid characters",
			input:     "wg-0",
			wantError: true,
		},
		{
			name:      "special characters",
			input:     "wg@server",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := im.validateInterfaceName(tt.input)
			if (err != nil) != tt.wantError {
				t.Errorf("validateInterfaceName() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestInterfaceManager_validateInterface(t *testing.T) {
	im := NewInterfaceManager()

	validConfig := entities.InterfaceConfig{
		Address:    []string{"10.0.0.1/24"},
		ListenPort: 51820,
		DNS:        []string{"8.8.8.8"},
	}

	tests := []struct {
		name      string
		input     *entities.VPNInterface
		wantError bool
	}{
		{
			name:      "nil interface",
			input:     nil,
			wantError: true,
		},
		{
			name: "valid interface",
			input: &entities.VPNInterface{
				Name:   "wg0",
				Type:   entities.VPNTypeWireGuard,
				Config: validConfig,
			},
			wantError: false,
		},
		{
			name: "invalid interface name",
			input: &entities.VPNInterface{
				Name:   "",
				Type:   entities.VPNTypeWireGuard,
				Config: validConfig,
			},
			wantError: true,
		},
		{
			name: "wrong VPN type",
			input: &entities.VPNInterface{
				Name:   "wg0",
				Type:   entities.VPNTypeOpenVPN,
				Config: validConfig,
			},
			wantError: true,
		},
		{
			name: "no addresses",
			input: &entities.VPNInterface{
				Name: "wg0",
				Type: entities.VPNTypeWireGuard,
				Config: entities.InterfaceConfig{
					Address: []string{},
				},
			},
			wantError: true,
		},
		{
			name: "invalid address format",
			input: &entities.VPNInterface{
				Name: "wg0",
				Type: entities.VPNTypeWireGuard,
				Config: entities.InterfaceConfig{
					Address: []string{"invalid-address"},
				},
			},
			wantError: true,
		},
		{
			name: "invalid port range",
			input: &entities.VPNInterface{
				Name: "wg0",
				Type: entities.VPNTypeWireGuard,
				Config: entities.InterfaceConfig{
					Address:    []string{"10.0.0.1/24"},
					ListenPort: 70000,
				},
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := im.validateInterface(tt.input)
			if (err != nil) != tt.wantError {
				t.Errorf("validateInterface() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestInterfaceManager_buildInterfaceConfig(t *testing.T) {
	im := NewInterfaceManager()

	vpnInterface := &entities.VPNInterface{
		Name: "wg0",
		Type: entities.VPNTypeWireGuard,
		Config: entities.InterfaceConfig{
			Address:    []string{"10.0.0.1/24", "fd00::1/64"},
			ListenPort: 51820,
			DNS:        []string{"8.8.8.8", "1.1.1.1"},
			MTU:        1420,
			Table:      "auto",
			SaveConfig: true,
			PostUp:     []string{"iptables -A INPUT -p udp --dport 51820 -j ACCEPT"},
			PostDown:   []string{"iptables -D INPUT -p udp --dport 51820 -j ACCEPT"},
		},
	}

	config, err := im.buildInterfaceConfig(vpnInterface)
	if err != nil {
		t.Fatalf("buildInterfaceConfig() failed: %v", err)
	}

	if config == nil {
		t.Fatal("buildInterfaceConfig() returned nil config")
	}

	// Check interface section
	if len(config.Interface.Address) != 2 {
		t.Errorf("Expected 2 addresses, got %d", len(config.Interface.Address))
	}

	if config.Interface.ListenPort != 51820 {
		t.Errorf("Expected listen port 51820, got %d", config.Interface.ListenPort)
	}

	if len(config.Interface.DNS) != 2 {
		t.Errorf("Expected 2 DNS servers, got %d", len(config.Interface.DNS))
	}

	if config.Interface.MTU != 1420 {
		t.Errorf("Expected MTU 1420, got %d", config.Interface.MTU)
	}

	if !config.Interface.SaveConfig {
		t.Error("Expected SaveConfig to be true")
	}

	// Check that private key was generated if not provided
	if config.Interface.PrivateKey == "" {
		t.Error("Private key should be generated")
	}

	// Validate generated key
	if err := im.keyManager.ValidatePrivateKey(config.Interface.PrivateKey); err != nil {
		t.Errorf("Generated private key is invalid: %v", err)
	}
}

func TestInterfaceManager_buildInterfaceConfig_WithExistingKey(t *testing.T) {
	im := NewInterfaceManager()

	// Generate a key pair for testing
	keyPair, err := im.keyManager.GenerateKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	vpnInterface := &entities.VPNInterface{
		Name: "wg0",
		Type: entities.VPNTypeWireGuard,
		Config: entities.InterfaceConfig{
			Address:    []string{"10.0.0.1/24"},
			PrivateKey: keyPair.PrivateKey,
			ListenPort: 51820,
		},
	}

	config, err := im.buildInterfaceConfig(vpnInterface)
	if err != nil {
		t.Fatalf("buildInterfaceConfig() failed: %v", err)
	}

	if config.Interface.PrivateKey != keyPair.PrivateKey {
		t.Error("Expected existing private key to be used")
	}
}

func TestInterfaceManager_formatConfig(t *testing.T) {
	im := NewInterfaceManager()

	config := &InterfaceConfig{
		Interface: InterfaceSection{
			PrivateKey: "test-private-key",
			Address:    []string{"10.0.0.1/24", "fd00::1/64"},
			ListenPort: 51820,
			DNS:        []string{"8.8.8.8", "1.1.1.1"},
			MTU:        1420,
			Table:      "auto",
			PostUp:     []string{"iptables -A INPUT -p udp --dport 51820 -j ACCEPT"},
			PostDown:   []string{"iptables -D INPUT -p udp --dport 51820 -j ACCEPT"},
			SaveConfig: true,
		},
		Peers: []PeerSection{
			{
				PublicKey:           "peer-public-key",
				PresharedKey:        "peer-preshared-key",
				AllowedIPs:          []string{"10.0.0.2/32"},
				Endpoint:            "example.com:51820",
				PersistentKeepalive: 25,
			},
		},
	}

	result := im.formatConfig(config)

	// Check that all sections are present
	if !strings.Contains(result, "[Interface]") {
		t.Error("Config should contain [Interface] section")
	}

	if !strings.Contains(result, "[Peer]") {
		t.Error("Config should contain [Peer] section")
	}

	// Check interface fields
	if !strings.Contains(result, "PrivateKey = test-private-key") {
		t.Error("Config should contain private key")
	}

	if !strings.Contains(result, "Address = 10.0.0.1/24") {
		t.Error("Config should contain first address")
	}

	if !strings.Contains(result, "Address = fd00::1/64") {
		t.Error("Config should contain second address")
	}

	if !strings.Contains(result, "ListenPort = 51820") {
		t.Error("Config should contain listen port")
	}

	if !strings.Contains(result, "SaveConfig = true") {
		t.Error("Config should contain SaveConfig = true")
	}

	// Check peer fields
	if !strings.Contains(result, "PublicKey = peer-public-key") {
		t.Error("Config should contain peer public key")
	}

	if !strings.Contains(result, "PresharedKey = peer-preshared-key") {
		t.Error("Config should contain peer preshared key")
	}

	if !strings.Contains(result, "AllowedIPs = 10.0.0.2/32") {
		t.Error("Config should contain peer allowed IPs")
	}

	if !strings.Contains(result, "Endpoint = example.com:51820") {
		t.Error("Config should contain peer endpoint")
	}

	if !strings.Contains(result, "PersistentKeepalive = 25") {
		t.Error("Config should contain peer persistent keepalive")
	}
}

func TestInterfaceManager_getConfigFilePath(t *testing.T) {
	im := NewInterfaceManager()

	result := im.getConfigFilePath("wg0")
	expected := "/etc/wireguard/wg0.conf"

	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestInterfaceManager_writeConfigFile(t *testing.T) {
	im := NewInterfaceManager()

	// Create a temporary directory for testing
	tempDir := t.TempDir()
	im.configPath = tempDir

	config := &InterfaceConfig{
		Interface: InterfaceSection{
			PrivateKey: "test-private-key",
			Address:    []string{"10.0.0.1/24"},
			ListenPort: 51820,
		},
	}

	filePath := filepath.Join(tempDir, "wg0.conf")

	err := im.writeConfigFile(filePath, config)
	if err != nil {
		t.Fatalf("writeConfigFile() failed: %v", err)
	}

	// Check that file was created
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Fatal("Config file was not created")
	}

	// Check file permissions (should be 0600)
	info, err := os.Stat(filePath)
	if err != nil {
		t.Fatalf("Failed to stat config file: %v", err)
	}

	if info.Mode().Perm() != 0600 {
		t.Errorf("Expected file permissions 0600, got %o", info.Mode().Perm())
	}

	// Check file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "[Interface]") {
		t.Error("Config file should contain [Interface] section")
	}

	if !strings.Contains(contentStr, "PrivateKey = test-private-key") {
		t.Error("Config file should contain private key")
	}
}

func TestInterfaceManager_parseInterfaceStats(t *testing.T) {
	im := NewInterfaceManager()

	// Mock wg show output
	output := `interface: wg0
  public key: test-public-key
  private key: (hidden)
  listening port: 51820

peer: peer1-public-key
  allowed ips: 10.0.0.2/32

peer: peer2-public-key  
  allowed ips: 10.0.0.3/32`

	stats, err := im.parseInterfaceStats(output)
	if err != nil {
		t.Fatalf("parseInterfaceStats() failed: %v", err)
	}

	if stats.PeersConnected != 2 {
		t.Errorf("Expected 2 peers connected, got %d", stats.PeersConnected)
	}
}

func TestInterfaceManager_calculateInterfaceHealth(t *testing.T) {
	im := NewInterfaceManager()

	tests := []struct {
		name           string
		stats          entities.InterfaceStats
		expectedStatus entities.HealthStatus
		expectedScore  int
	}{
		{
			name: "healthy interface with peers",
			stats: entities.InterfaceStats{
				PeersConnected: 3,
				LastHandshake:  time.Now().Add(-1 * time.Minute),
			},
			expectedStatus: entities.HealthStatusHealthy,
			expectedScore:  100,
		},
		{
			name: "warning - no peers",
			stats: entities.InterfaceStats{
				PeersConnected: 0,
				LastHandshake:  time.Now().Add(-1 * time.Minute),
			},
			expectedStatus: entities.HealthStatusWarning,
			expectedScore:  70,
		},
		{
			name: "warning - old handshake",
			stats: entities.InterfaceStats{
				PeersConnected: 2,
				LastHandshake:  time.Now().Add(-5 * time.Minute),
			},
			expectedStatus: entities.HealthStatusWarning,
			expectedScore:  80,
		},
		{
			name: "critical - very old handshake",
			stats: entities.InterfaceStats{
				PeersConnected: 1,
				LastHandshake:  time.Now().Add(-15 * time.Minute),
			},
			expectedStatus: entities.HealthStatusCritical,
			expectedScore:  40,
		},
		{
			name: "critical - no peers and old handshake",
			stats: entities.InterfaceStats{
				PeersConnected: 0,
				LastHandshake:  time.Now().Add(-15 * time.Minute),
			},
			expectedStatus: entities.HealthStatusCritical,
			expectedScore:  10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			health := im.calculateInterfaceHealth(tt.stats)

			if health.Status != tt.expectedStatus {
				t.Errorf("Expected status %s, got %s", tt.expectedStatus, health.Status)
			}

			if health.Score != tt.expectedScore {
				t.Errorf("Expected score %d, got %d", tt.expectedScore, health.Score)
			}

			// Check that LastChecked is recent
			if time.Since(health.LastChecked) > time.Second {
				t.Error("LastChecked should be recent")
			}
		})
	}
}

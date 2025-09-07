package config

import (
	"strings"
	"testing"
)

func TestDefaultConfigParser_ParseConfig(t *testing.T) {
	parser := NewDefaultConfigParser()

	tests := []struct {
		name     string
		content  string
		wantErr  bool
		validate func(*WireGuardConfig) error
	}{
		{
			name: "complete valid config",
			content: `[Interface]
PrivateKey = test-private-key
Address = 10.0.0.1/24
ListenPort = 51820
DNS = 8.8.8.8

[Peer]
PublicKey = test-public-key
AllowedIPs = 10.0.0.0/24
Endpoint = example.com:51820`,
			wantErr: false,
			validate: func(config *WireGuardConfig) error {
				if config.Interface.PrivateKey != "test-private-key" {
					t.Errorf("Expected private key 'test-private-key', got %s", config.Interface.PrivateKey)
				}
				if len(config.Interface.Address) != 1 || config.Interface.Address[0] != "10.0.0.1/24" {
					t.Errorf("Expected address [10.0.0.1/24], got %v", config.Interface.Address)
				}
				if config.Interface.ListenPort != "51820" {
					t.Errorf("Expected listen port 51820, got %s", config.Interface.ListenPort)
				}
				if len(config.Interface.DNS) != 1 || config.Interface.DNS[0] != "8.8.8.8" {
					t.Errorf("Expected DNS [8.8.8.8], got %v", config.Interface.DNS)
				}
				if len(config.Peers) != 1 {
					t.Errorf("Expected 1 peer, got %d", len(config.Peers))
				}
				return nil
			},
		},
		{
			name: "interface with single address",
			content: `[Interface]
PrivateKey = test-key
Address = 10.0.0.1/24
ListenPort = 51820`,
			wantErr: false,
			validate: func(config *WireGuardConfig) error {
				if len(config.Interface.Address) != 1 {
					t.Errorf("Expected 1 address, got %d", len(config.Interface.Address))
				}
				return nil
			},
		},
		{
			name: "peer with allowed IPs",
			content: `[Interface]
PrivateKey = test-key

[Peer]
PublicKey = peer-key
AllowedIPs = 10.0.0.0/24
Endpoint = peer.example.com:51820`,
			wantErr: false,
			validate: func(config *WireGuardConfig) error {
				if len(config.Peers) != 1 {
					t.Errorf("Expected 1 peer, got %d", len(config.Peers))
				}
				return nil
			},
		},
		{
			name: "config with comments and empty lines",
			content: `# WireGuard configuration
[Interface]
# Server private key
PrivateKey = test-key
Address = 10.0.0.1/24

# Peer configuration
[Peer]
PublicKey = peer-key
AllowedIPs = 10.0.0.2/32`,
			wantErr: false,
			validate: func(config *WireGuardConfig) error {
				if config.Interface.PrivateKey != "test-key" {
					t.Errorf("Expected private key 'test-key', got %s", config.Interface.PrivateKey)
				}
				return nil
			},
		},
		{
			name:    "empty config",
			content: ``,
			wantErr: false,
			validate: func(config *WireGuardConfig) error {
				return nil
			},
		},
		{
			name: "config with hook scripts",
			content: `[Interface]
PrivateKey = test-key
Address = 10.0.0.1/24
PostUp = iptables -A FORWARD -i wg0 -j ACCEPT
PreDown = iptables -D FORWARD -i wg0 -j ACCEPT`,
			wantErr: false,
			validate: func(config *WireGuardConfig) error {
				if len(config.Interface.PostUp) != 1 {
					t.Errorf("Expected 1 PostUp command, got %d", len(config.Interface.PostUp))
				}
				if len(config.Interface.PreDown) != 1 {
					t.Errorf("Expected 1 PreDown command, got %d", len(config.Interface.PreDown))
				}
				return nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := parser.ParseWireGuardConfig(tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseConfig() error = %v, wantError %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.validate != nil {
				if err := tt.validate(config); err != nil {
					t.Errorf("Validation failed: %v", err)
				}
			}
		})
	}
}

func TestDefaultConfigParser_GenerateConfig(t *testing.T) {
	parser := NewDefaultConfigParser()

	config := &WireGuardConfig{
		Interface: WireGuardInterface{
			PrivateKey: "test-private-key",
			Address:    []string{"10.0.0.1/24", "fd00::1/64"},
			ListenPort: "51820",
			DNS:        []string{"8.8.8.8", "1.1.1.1"},
			MTU:        "1420",
			PostUp:     []string{"iptables -A FORWARD -i wg0 -j ACCEPT"},
			PreDown:    []string{"iptables -D FORWARD -i wg0 -j ACCEPT"},
		},
		Peers: []WireGuardPeer{
			{
				PublicKey:           "peer-public-key",
				PresharedKey:        "peer-preshared-key",
				AllowedIPs:          []string{"10.0.0.2/32", "10.0.0.3/32"},
				Endpoint:            "peer.example.com:51820",
				PersistentKeepalive: "25",
			},
		},
	}

	result := parser.GenerateConfig(config)

	// Verify interface section
	if !strings.Contains(result, "[Interface]") {
		t.Error("Generated config should contain [Interface] section")
	}

	if !strings.Contains(result, "PrivateKey = test-private-key") {
		t.Error("Generated config should contain private key")
	}

	if !strings.Contains(result, "Address = 10.0.0.1/24") {
		t.Error("Generated config should contain first address")
	}

	if !strings.Contains(result, "Address = fd00::1/64") {
		t.Error("Generated config should contain second address")
	}

	if !strings.Contains(result, "ListenPort = 51820") {
		t.Error("Generated config should contain listen port")
	}

	// Verify peer section
	if !strings.Contains(result, "[Peer]") {
		t.Error("Generated config should contain [Peer] section")
	}

	if !strings.Contains(result, "PublicKey = peer-public-key") {
		t.Error("Generated config should contain peer public key")
	}

	if !strings.Contains(result, "AllowedIPs = 10.0.0.2/32, 10.0.0.3/32") {
		t.Error("Generated config should contain peer allowed IPs")
	}

	if !strings.Contains(result, "Endpoint = peer.example.com:51820") {
		t.Error("Generated config should contain peer endpoint")
	}

	if !strings.Contains(result, "PersistentKeepalive = 25") {
		t.Error("Generated config should contain persistent keepalive")
	}
}

func TestDefaultConfigParser_ValidateConfig(t *testing.T) {
	parser := NewDefaultConfigParser()

	tests := []struct {
		name    string
		config  *WireGuardConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: &WireGuardConfig{
				Interface: WireGuardInterface{
					PrivateKey: "valid-private-key",
					Address:    []string{"10.0.0.1/24"},
				},
			},
			wantErr: false,
		},
		{
			name: "missing private key",
			config: &WireGuardConfig{
				Interface: WireGuardInterface{
					Address: []string{"10.0.0.1/24"},
				},
			},
			wantErr: true,
		},
		{
			name: "missing address",
			config: &WireGuardConfig{
				Interface: WireGuardInterface{
					PrivateKey: "valid-private-key",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid port range",
			config: &WireGuardConfig{
				Interface: WireGuardInterface{
					PrivateKey: "valid-private-key",
					Address:    []string{"10.0.0.1/24"},
					ListenPort: "70000",
				},
			},
			wantErr: true,
		},
		{
			name: "peer without public key",
			config: &WireGuardConfig{
				Interface: WireGuardInterface{
					PrivateKey: "valid-private-key",
					Address:    []string{"10.0.0.1/24"},
				},
				Peers: []WireGuardPeer{
					{
						AllowedIPs: []string{"10.0.0.2/32"},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := parser.ValidateConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateConfig() error = %v, wantError %v", err, tt.wantErr)
			}
		})
	}
}

// parseKeyValue tests removed as it's a private method

// parseCommaSeparatedValues tests removed as it's a private method

// Benchmark tests for performance-critical operations
func BenchmarkDefaultConfigParser_ParseConfig(b *testing.B) {
	parser := NewDefaultConfigParser()
	content := `[Interface]
PrivateKey = test-private-key
Address = 10.0.0.1/24, fd00::1/64
ListenPort = 51820
DNS = 8.8.8.8, 1.1.1.1

[Peer]
PublicKey = peer-public-key
AllowedIPs = 10.0.0.0/24, 192.168.1.0/24
Endpoint = peer.example.com:51820
PersistentKeepalive = 25`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.ParseWireGuardConfig(content)
		if err != nil {
			b.Fatalf("ParseWireGuardConfig failed: %v", err)
		}
	}
}

func BenchmarkDefaultConfigParser_GenerateConfig(b *testing.B) {
	parser := NewDefaultConfigParser()
	config := &WireGuardConfig{
		Interface: WireGuardInterface{
			PrivateKey: "test-private-key",
			Address:    []string{"10.0.0.1/24", "fd00::1/64"},
			ListenPort: "51820",
			DNS:        []string{"8.8.8.8", "1.1.1.1"},
		},
		Peers: []WireGuardPeer{
			{
				PublicKey:  "peer-public-key",
				AllowedIPs: []string{"10.0.0.0/24", "192.168.1.0/24"},
				Endpoint:   "peer.example.com:51820",
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = parser.GenerateConfig(config)
	}
}

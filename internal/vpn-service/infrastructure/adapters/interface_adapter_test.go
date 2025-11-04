package adapters

import (
	"net"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// TestToVPNInterface_ValidServerRole tests conversion for server role interfaces
func TestToVPNInterface_ValidServerRole(t *testing.T) {
	tests := []struct {
		name       string
		mode       string
		listenPort int
		peers      []PeerRequest
		wantNAT    bool
	}{
		{
			name:       "server+server with NAT",
			mode:       "server",
			listenPort: 51820,
			peers:      []PeerRequest{}, // Server mode: no endpoint required
			wantNAT:    true,
		},
		{
			name:       "server+client with NAT",
			mode:       "client",
			listenPort: 0, // Client mode: no listen port
			peers: []PeerRequest{
				{
					PublicKey:  "peer_key",
					AllowedIPs: []string{"10.8.0.0/24"},
					Endpoint:   "203.0.113.1:51820", // Client mode requires endpoint
				},
			},
			wantNAT: true,
		},
		{
			name:       "server+hybrid with NAT",
			mode:       "hybrid",
			listenPort: 51820,
			peers: []PeerRequest{
				{
					PublicKey:  "peer_key",
					AllowedIPs: []string{"10.8.0.0/24"},
					Endpoint:   "203.0.113.1:51820", // Hybrid mode requires at least one endpoint
				},
			},
			wantNAT: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := InterfaceCreateRequest{
				Name:       "wg0",
				Role:       "server",
				Mode:       tt.mode,
				PrivateKey: "cGxhY2Vob2xkZXJfcHJpdmF0ZV9rZXlfMzJfYnl0ZXNfaGVyZQ==",
				Address:    []string{"10.8.0.1/24"},
				ListenPort: tt.listenPort,
				Peers:      tt.peers,
			}

			iface, err := ToVPNInterface(req)
			if err != nil {
				t.Fatalf("ToVPNInterface() error = %v", err)
			}

			if iface.Role != entities.InterfaceRoleServer {
				t.Errorf("Role = %v, want %v", iface.Role, entities.InterfaceRoleServer)
			}

			if iface.Mode != entities.InterfaceMode(tt.mode) {
				t.Errorf("Mode = %v, want %v", iface.Mode, tt.mode)
			}

			if iface.NATConfig == nil {
				t.Fatal("NATConfig is nil")
			}

			if iface.NATConfig.EnableIPv4NAT != tt.wantNAT {
				t.Errorf("EnableIPv4NAT = %v, want %v", iface.NATConfig.EnableIPv4NAT, tt.wantNAT)
			}
		})
	}
}

// TestToVPNInterface_ValidRoutingRole tests conversion for routing role interfaces
func TestToVPNInterface_ValidRoutingRole(t *testing.T) {
	tests := []struct {
		name       string
		mode       string
		listenPort int
		peers      []PeerRequest
		wantNAT    bool
	}{
		{
			name:       "routing+server no NAT",
			mode:       "server",
			listenPort: 51820,
			peers:      []PeerRequest{},
			wantNAT:    false,
		},
		{
			name:       "routing+client no NAT",
			mode:       "client",
			listenPort: 0,
			peers: []PeerRequest{
				{
					PublicKey:  "peer_key",
					AllowedIPs: []string{"10.8.0.0/24"},
					Endpoint:   "203.0.113.1:51820",
				},
			},
			wantNAT: false,
		},
		{
			name:       "routing+hybrid no NAT",
			mode:       "hybrid",
			listenPort: 51820,
			peers: []PeerRequest{
				{
					PublicKey:  "peer_key",
					AllowedIPs: []string{"10.8.0.0/24"},
					Endpoint:   "203.0.113.1:51820",
				},
			},
			wantNAT: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := InterfaceCreateRequest{
				Name:       "wg0",
				Role:       "routing",
				Mode:       tt.mode,
				PrivateKey: "cGxhY2Vob2xkZXJfcHJpdmF0ZV9rZXlfMzJfYnl0ZXNfaGVyZQ==",
				Address:    []string{"10.8.0.1/24"},
				ListenPort: tt.listenPort,
				Peers:      tt.peers,
			}

			iface, err := ToVPNInterface(req)
			if err != nil {
				t.Fatalf("ToVPNInterface() error = %v", err)
			}

			if iface.Role != entities.InterfaceRoleRouting {
				t.Errorf("Role = %v, want %v", iface.Role, entities.InterfaceRoleRouting)
			}

			if iface.NATConfig == nil {
				t.Fatal("NATConfig is nil")
			}

			if iface.NATConfig.EnableIPv4NAT != tt.wantNAT {
				t.Errorf("EnableIPv4NAT = %v, want %v", iface.NATConfig.EnableIPv4NAT, tt.wantNAT)
			}
		})
	}
}

// TestToVPNInterface_ValidOverlayRole tests conversion for overlay role interfaces
func TestToVPNInterface_ValidOverlayRole(t *testing.T) {
	tests := []struct {
		name       string
		mode       string
		listenPort int
		peers      []PeerRequest
		wantNAT    bool
	}{
		{
			name:       "overlay+server no NAT",
			mode:       "server",
			listenPort: 51820,
			peers:      []PeerRequest{},
			wantNAT:    false,
		},
		{
			name:       "overlay+client with NAT",
			mode:       "client",
			listenPort: 0,
			peers: []PeerRequest{
				{
					PublicKey:  "peer_key",
					AllowedIPs: []string{"10.8.0.0/24"},
					Endpoint:   "203.0.113.1:51820",
				},
			},
			wantNAT: true,
		},
		{
			name:       "overlay+hybrid no NAT",
			mode:       "hybrid",
			listenPort: 51820,
			peers: []PeerRequest{
				{
					PublicKey:  "peer_key",
					AllowedIPs: []string{"10.8.0.0/24"},
					Endpoint:   "203.0.113.1:51820",
				},
			},
			wantNAT: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := InterfaceCreateRequest{
				Name:       "wg0",
				Role:       "overlay",
				Mode:       tt.mode,
				PrivateKey: "cGxhY2Vob2xkZXJfcHJpdmF0ZV9rZXlfMzJfYnl0ZXNfaGVyZQ==",
				Address:    []string{"10.8.0.1/24"},
				ListenPort: tt.listenPort,
				Peers:      tt.peers,
			}

			iface, err := ToVPNInterface(req)
			if err != nil {
				t.Fatalf("ToVPNInterface() error = %v", err)
			}

			if iface.Role != entities.InterfaceRoleOverlay {
				t.Errorf("Role = %v, want %v", iface.Role, entities.InterfaceRoleOverlay)
			}

			if iface.NATConfig == nil {
				t.Fatal("NATConfig is nil")
			}

			if iface.NATConfig.EnableIPv4NAT != tt.wantNAT {
				t.Errorf("EnableIPv4NAT = %v, want %v", iface.NATConfig.EnableIPv4NAT, tt.wantNAT)
			}
		})
	}
}

// TestToVPNInterface_BackwardCompatibility tests default Role and Mode for legacy requests
func TestToVPNInterface_BackwardCompatibility(t *testing.T) {
	t.Run("defaults to server+server when Role and Mode are empty", func(t *testing.T) {
		req := InterfaceCreateRequest{
			Name:       "wg0",
			PrivateKey: "cGxhY2Vob2xkZXJfcHJpdmF0ZV9rZXlfMzJfYnl0ZXNfaGVyZQ==",
			Address:    []string{"10.8.0.1/24"},
			ListenPort: 51820,
		}

		iface, err := ToVPNInterface(req)
		if err != nil {
			t.Fatalf("ToVPNInterface() error = %v", err)
		}

		if iface.Role != entities.InterfaceRoleServer {
			t.Errorf("Role = %v, want %v", iface.Role, entities.InterfaceRoleServer)
		}

		if iface.Mode != entities.InterfaceModeServer {
			t.Errorf("Mode = %v, want %v", iface.Mode, entities.InterfaceModeServer)
		}

		if !iface.NATConfig.EnableIPv4NAT {
			t.Error("EnableIPv4NAT should be true for default server+server")
		}
	})
}

// TestToVPNInterface_InvalidRole tests error handling for invalid roles
func TestToVPNInterface_InvalidRole(t *testing.T) {
	req := InterfaceCreateRequest{
		Name:       "wg0",
		Role:       "invalid_role",
		Mode:       "server",
		PrivateKey: "cGxhY2Vob2xkZXJfcHJpdmF0ZV9rZXlfMzJfYnl0ZXNfaGVyZQ==",
		Address:    []string{"10.8.0.1/24"},
		ListenPort: 51820,
	}

	_, err := ToVPNInterface(req)
	if err == nil {
		t.Error("ToVPNInterface() should fail with invalid role")
	}
}

// TestToVPNInterface_InvalidMode tests error handling for invalid modes
func TestToVPNInterface_InvalidMode(t *testing.T) {
	req := InterfaceCreateRequest{
		Name:       "wg0",
		Role:       "server",
		Mode:       "invalid_mode",
		PrivateKey: "cGxhY2Vob2xkZXJfcHJpdmF0ZV9rZXlfMzJfYnl0ZXNfaGVyZQ==",
		Address:    []string{"10.8.0.1/24"},
		ListenPort: 51820,
	}

	_, err := ToVPNInterface(req)
	if err == nil {
		t.Error("ToVPNInterface() should fail with invalid mode")
	}
}

// TestToVPNInterface_EmptyName tests error handling for empty interface name
func TestToVPNInterface_EmptyName(t *testing.T) {
	req := InterfaceCreateRequest{
		Role:       "server",
		Mode:       "server",
		PrivateKey: "cGxhY2Vob2xkZXJfcHJpdmF0ZV9rZXlfMzJfYnl0ZXNfaGVyZQ==",
		Address:    []string{"10.8.0.1/24"},
		ListenPort: 51820,
	}

	_, err := ToVPNInterface(req)
	if err == nil {
		t.Error("ToVPNInterface() should fail with empty name")
	}
}

// TestToVPNInterface_WithCustomNATConfig tests custom NAT configuration
func TestToVPNInterface_WithCustomNATConfig(t *testing.T) {
	req := InterfaceCreateRequest{
		Name:       "wg0",
		Role:       "server",
		Mode:       "server",
		PrivateKey: "cGxhY2Vob2xkZXJfcHJpdmF0ZV9rZXlfMzJfYnl0ZXNfaGVyZQ==",
		Address:    []string{"10.8.0.1/24"},
		ListenPort: 51820,
		NATConfig: &NATConfigRequest{
			ExternalInterface: "eth0",
			EnableIPv4NAT:     true,
			EnableIPv6NAT:     true,
		},
	}

	iface, err := ToVPNInterface(req)
	if err != nil {
		t.Fatalf("ToVPNInterface() error = %v", err)
	}

	if iface.NATConfig == nil {
		t.Fatal("NATConfig is nil")
	}

	if iface.NATConfig.ExternalInterface != "eth0" {
		t.Errorf("ExternalInterface = %v, want eth0", iface.NATConfig.ExternalInterface)
	}

	if !iface.NATConfig.EnableIPv4NAT {
		t.Error("EnableIPv4NAT should be true")
	}

	if !iface.NATConfig.EnableIPv6NAT {
		t.Error("EnableIPv6NAT should be true")
	}
}

// TestToPeerConfig tests peer conversion
func TestToPeerConfig(t *testing.T) {
	keepalive := 25
	req := PeerRequest{
		PublicKey:           "cGVlcl9wdWJsaWNfa2V5XzMyX2J5dGVzX2hlcmVfcGxhY2Vob2xkZXI=",
		AllowedIPs:          []string{"10.8.0.2/32"},
		Endpoint:            "192.0.2.1:51820",
		PersistentKeepalive: &keepalive,
	}

	peer, err := ToPeerConfig("test-interface-id", req, 0)
	if err != nil {
		t.Fatalf("ToPeerConfig() error = %v", err)
	}

	if peer.PublicKey != "cGVlcl9wdWJsaWNfa2V5XzMyX2J5dGVzX2hlcmVfcGxhY2Vob2xkZXI=" {
		t.Errorf("Peer PublicKey mismatch")
	}

	if peer.PersistentKeepalive != 25 {
		t.Errorf("PersistentKeepalive = %d, want 25", peer.PersistentKeepalive)
	}

	if len(peer.AllowedIPs) != 1 {
		t.Fatalf("AllowedIPs count = %d, want 1", len(peer.AllowedIPs))
	}

	if peer.Endpoint == nil {
		t.Fatal("Endpoint is nil")
	}

	if peer.Endpoint.Port != 51820 {
		t.Errorf("Endpoint port = %d, want 51820", peer.Endpoint.Port)
	}
}

// TestToPeerConfig_Validation tests peer validation
func TestToPeerConfig_Validation(t *testing.T) {
	t.Run("empty public key", func(t *testing.T) {
		req := PeerRequest{
			PublicKey:  "",
			AllowedIPs: []string{"10.8.0.2/32"},
		}

		_, err := ToPeerConfig("test-interface-id", req, 0)
		if err == nil {
			t.Error("ToPeerConfig() should fail with empty peer public key")
		}
	})

	t.Run("empty allowed IPs", func(t *testing.T) {
		req := PeerRequest{
			PublicKey:  "cGVlcl9wdWJsaWNfa2V5XzMyX2J5dGVzX2hlcmVfcGxhY2Vob2xkZXI=",
			AllowedIPs: []string{},
		}

		_, err := ToPeerConfig("test-interface-id", req, 0)
		if err == nil {
			t.Error("ToPeerConfig() should fail with empty allowed IPs")
		}
	})

	t.Run("invalid allowed IP format", func(t *testing.T) {
		req := PeerRequest{
			PublicKey:  "cGVlcl9wdWJsaWNfa2V5XzMyX2J5dGVzX2hlcmVfcGxhY2Vob2xkZXI=",
			AllowedIPs: []string{"invalid-ip"},
		}

		_, err := ToPeerConfig("test-interface-id", req, 0)
		if err == nil {
			t.Error("ToPeerConfig() should fail with invalid allowed IP format")
		}
	})

	t.Run("invalid endpoint format", func(t *testing.T) {
		req := PeerRequest{
			PublicKey:  "cGVlcl9wdWJsaWNfa2V5XzMyX2J5dGVzX2hlcmVfcGxhY2Vob2xkZXI=",
			AllowedIPs: []string{"10.8.0.2/32"},
			Endpoint:   "invalid-endpoint",
		}

		_, err := ToPeerConfig("test-interface-id", req, 0)
		if err == nil {
			t.Error("ToPeerConfig() should fail with invalid endpoint format")
		}
	})
}

// TestFromVPNInterface tests conversion back to API response format
func TestFromVPNInterface(t *testing.T) {
	t.Run("convert interface to API response", func(t *testing.T) {
		iface := &entities.VPNInterface{
			ID:     "wg-wg0-123456789",
			Name:   "wg0",
			Type:   entities.VPNTypeWireGuard,
			Role:   entities.InterfaceRoleServer,
			Mode:   entities.InterfaceModeServer,
			Status: entities.InterfaceStatusUp,
			Config: entities.InterfaceConfig{
				Address:    []string{"10.8.0.1/24"},
				ListenPort: 51820,
				PublicKey:  "server_public_key",
				DNS:        []string{"8.8.8.8"},
				MTU:        1420,
			},
			NATConfig: &entities.NATConfig{
				ExternalInterface: "eth0",
				EnableIPv4NAT:     true,
				EnableIPv6NAT:     false,
			},
		}

		// Create a peer with proper net types
		_, ipNet, _ := net.ParseCIDR("10.8.0.2/32")
		peer, _ := entities.NewPeer("wg-wg0-123456789", "test-peer", "peer_public_key", []net.IPNet{*ipNet})
		peer.PersistentKeepalive = 25

		postUp := []string{"sysctl -w net.ipv4.ip_forward=1"}
		postDown := []string{"sysctl -w net.ipv4.ip_forward=0"}

		result := FromVPNInterface(iface, []*entities.Peer{peer}, postUp, postDown)

		if result == nil {
			t.Fatal("FromVPNInterface() returned nil")
		}

		if result["name"] != "wg0" {
			t.Errorf("name = %v, want wg0", result["name"])
		}

		if result["role"] != "server" {
			t.Errorf("role = %v, want server", result["role"])
		}

		if result["mode"] != "server" {
			t.Errorf("mode = %v, want server", result["mode"])
		}

		if result["type"] != "wireguard" {
			t.Errorf("type = %v, want wireguard", result["type"])
		}

		peers := result["peers"].([]map[string]interface{})
		if len(peers) != 1 {
			t.Errorf("peers count = %d, want 1", len(peers))
		}
	})

	t.Run("nil interface returns nil", func(t *testing.T) {
		result := FromVPNInterface(nil, nil, nil, nil)
		if result != nil {
			t.Error("FromVPNInterface(nil) should return nil")
		}
	})
}

// TestHasAnyEndpoint tests endpoint detection in peer list
func TestHasAnyEndpoint(t *testing.T) {
	tests := []struct {
		name  string
		peers []PeerRequest
		want  bool
	}{
		{
			name:  "no peers",
			peers: []PeerRequest{},
			want:  false,
		},
		{
			name: "peer with endpoint",
			peers: []PeerRequest{
				{Endpoint: "203.0.113.1:51820"},
			},
			want: true,
		},
		{
			name: "peer without endpoint",
			peers: []PeerRequest{
				{Endpoint: ""},
			},
			want: false,
		},
		{
			name: "mixed peers",
			peers: []PeerRequest{
				{Endpoint: ""},
				{Endpoint: "203.0.113.1:51820"},
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hasAnyEndpoint(tt.peers)
			if got != tt.want {
				t.Errorf("hasAnyEndpoint() = %v, want %v", got, tt.want)
			}
		})
	}
}

// BenchmarkToVPNInterface benchmarks the adapter conversion
func BenchmarkToVPNInterface(b *testing.B) {
	req := InterfaceCreateRequest{
		Name:       "wg0",
		Role:       "server",
		Mode:       "server",
		PrivateKey: "cGxhY2Vob2xkZXJfcHJpdmF0ZV9rZXlfMzJfYnl0ZXNfaGVyZQ==",
		Address:    []string{"10.8.0.1/24"},
		ListenPort: 51820,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ToVPNInterface(req)
	}
}

package main

import (
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

func TestConvertToVPNInterface_ServerRole(t *testing.T) {
	tests := []struct {
		name      string
		req       InterfaceCreateRequest
		wantRole  entities.InterfaceRole
		wantMode  entities.InterfaceMode
		wantNAT   bool
		wantError bool
	}{
		{
			name: "server+server with NAT",
			req: InterfaceCreateRequest{
				InterfaceName: "wg0",
				InterfaceRole: "server",
				InterfaceMode: "server",
				Address:       []string{"10.8.0.1/24"},
				ListenPort:    51820,
			},
			wantRole:  entities.InterfaceRoleServer,
			wantMode:  entities.InterfaceModeServer,
			wantNAT:   true,
			wantError: false,
		},
		{
			name: "server+client with NAT",
			req: InterfaceCreateRequest{
				InterfaceName: "wg0",
				InterfaceRole: "server",
				InterfaceMode: "client",
				Address:       []string{"10.8.0.1/24"},
				ListenPort:    0,
				Peers: []PeerCreateRequest{
					{
						PublicKey:  "peer_key",
						AllowedIPs: []string{"10.8.0.0/24"},
						Endpoint:   "203.0.113.1:51820",
					},
				},
			},
			wantRole:  entities.InterfaceRoleServer,
			wantMode:  entities.InterfaceModeClient,
			wantNAT:   true,
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iface, peers, err := convertToVPNInterface(tt.req)

			if tt.wantError {
				if err == nil {
					t.Errorf("expected error, got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if iface.Role != tt.wantRole {
				t.Errorf("Role = %v, want %v", iface.Role, tt.wantRole)
			}

			if iface.Mode != tt.wantMode {
				t.Errorf("Mode = %v, want %v", iface.Mode, tt.wantMode)
			}

			if iface.NATConfig.EnableIPv4NAT != tt.wantNAT {
				t.Errorf("EnableIPv4NAT = %v, want %v", iface.NATConfig.EnableIPv4NAT, tt.wantNAT)
			}

			if len(tt.req.Peers) != len(peers) {
				t.Errorf("peer count = %d, want %d", len(peers), len(tt.req.Peers))
			}
		})
	}
}

func TestConvertToVPNInterface_RoutingRole(t *testing.T) {
	tests := []struct {
		name     string
		req      InterfaceCreateRequest
		wantRole entities.InterfaceRole
		wantMode entities.InterfaceMode
		wantNAT  bool
	}{
		{
			name: "routing+server no NAT",
			req: InterfaceCreateRequest{
				InterfaceName: "wg0",
				InterfaceRole: "routing",
				InterfaceMode: "server",
				Address:       []string{"10.8.0.1/24"},
				ListenPort:    51820,
			},
			wantRole: entities.InterfaceRoleRouting,
			wantMode: entities.InterfaceModeServer,
			wantNAT:  false,
		},
		{
			name: "routing+hybrid no NAT",
			req: InterfaceCreateRequest{
				InterfaceName: "wg0",
				InterfaceRole: "routing",
				InterfaceMode: "hybrid",
				Address:       []string{"10.8.0.1/24"},
				ListenPort:    51820,
				Peers: []PeerCreateRequest{
					{
						PublicKey:  "peer_key",
						AllowedIPs: []string{"10.8.0.0/24"},
						Endpoint:   "203.0.113.1:51820",
					},
				},
			},
			wantRole: entities.InterfaceRoleRouting,
			wantMode: entities.InterfaceModeHybrid,
			wantNAT:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iface, _, err := convertToVPNInterface(tt.req)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if iface.Role != tt.wantRole {
				t.Errorf("Role = %v, want %v", iface.Role, tt.wantRole)
			}

			if iface.Mode != tt.wantMode {
				t.Errorf("Mode = %v, want %v", iface.Mode, tt.wantMode)
			}

			if iface.NATConfig.EnableIPv4NAT != tt.wantNAT {
				t.Errorf("EnableIPv4NAT = %v, want %v", iface.NATConfig.EnableIPv4NAT, tt.wantNAT)
			}
		})
	}
}

func TestConvertToVPNInterface_OverlayRole(t *testing.T) {
	tests := []struct {
		name     string
		req      InterfaceCreateRequest
		wantRole entities.InterfaceRole
		wantMode entities.InterfaceMode
		wantNAT  bool
	}{
		{
			name: "overlay+server no NAT",
			req: InterfaceCreateRequest{
				InterfaceName: "wg0",
				InterfaceRole: "overlay",
				InterfaceMode: "server",
				Address:       []string{"10.8.0.1/24"},
				ListenPort:    51820,
			},
			wantRole: entities.InterfaceRoleOverlay,
			wantMode: entities.InterfaceModeServer,
			wantNAT:  false,
		},
		{
			name: "overlay+client with NAT (exit node)",
			req: InterfaceCreateRequest{
				InterfaceName: "wg0",
				InterfaceRole: "overlay",
				InterfaceMode: "client",
				Address:       []string{"10.8.0.1/24"},
				ListenPort:    0,
				Peers: []PeerCreateRequest{
					{
						PublicKey:  "peer_key",
						AllowedIPs: []string{"10.8.0.0/24"},
						Endpoint:   "203.0.113.1:51820",
					},
				},
			},
			wantRole: entities.InterfaceRoleOverlay,
			wantMode: entities.InterfaceModeClient,
			wantNAT:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iface, _, err := convertToVPNInterface(tt.req)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if iface.Role != tt.wantRole {
				t.Errorf("Role = %v, want %v", iface.Role, tt.wantRole)
			}

			if iface.Mode != tt.wantMode {
				t.Errorf("Mode = %v, want %v", iface.Mode, tt.wantMode)
			}

			if iface.NATConfig.EnableIPv4NAT != tt.wantNAT {
				t.Errorf("EnableIPv4NAT = %v, want %v", iface.NATConfig.EnableIPv4NAT, tt.wantNAT)
			}
		})
	}
}

func TestConvertToVPNInterface_BackwardCompatibility(t *testing.T) {
	req := InterfaceCreateRequest{
		InterfaceName: "wg0",
		Address:       []string{"10.8.0.1/24"},
		ListenPort:    51820,
		// No Role/Mode specified - should default to server+server
	}

	iface, _, err := convertToVPNInterface(req)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
		return
	}

	if iface.Role != entities.InterfaceRoleServer {
		t.Errorf("Role = %v, want %v", iface.Role, entities.InterfaceRoleServer)
	}

	if iface.Mode != entities.InterfaceModeServer {
		t.Errorf("Mode = %v, want %v", iface.Mode, entities.InterfaceModeServer)
	}

	if !iface.NATConfig.EnableIPv4NAT {
		t.Errorf("EnableIPv4NAT = false, want true for server+server")
	}
}

func TestConvertPeersToEntity(t *testing.T) {
	tests := []struct {
		name      string
		peers     []PeerCreateRequest
		wantCount int
		wantError bool
	}{
		{
			name: "valid peer with endpoint",
			peers: []PeerCreateRequest{
				{
					PublicKey:  "test_key",
					AllowedIPs: []string{"10.8.0.2/32"},
					Endpoint:   "192.168.1.1:51820",
				},
			},
			wantCount: 1,
			wantError: false,
		},
		{
			name: "peer without endpoint",
			peers: []PeerCreateRequest{
				{
					PublicKey:  "test_key",
					AllowedIPs: []string{"10.8.0.2/32"},
				},
			},
			wantCount: 1,
			wantError: false,
		},
		{
			name: "empty public key",
			peers: []PeerCreateRequest{
				{
					PublicKey:  "",
					AllowedIPs: []string{"10.8.0.2/32"},
				},
			},
			wantCount: 0,
			wantError: true,
		},
		{
			name: "invalid allowed IP",
			peers: []PeerCreateRequest{
				{
					PublicKey:  "test_key",
					AllowedIPs: []string{"invalid"},
				},
			},
			wantCount: 0,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			peers, err := convertPeersToEntity(tt.peers)

			if tt.wantError {
				if err == nil {
					t.Errorf("expected error, got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(peers) != tt.wantCount {
				t.Errorf("peer count = %d, want %d", len(peers), tt.wantCount)
			}
		})
	}
}

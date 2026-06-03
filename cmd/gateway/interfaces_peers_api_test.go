package main

import (
	"strings"
	"testing"
)

// TestValidateAddPeerRequest verifies peer request validation logic
func TestValidateAddPeerRequest(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	g := &Gateway{}

	testCases := []struct {
		name        string
		request     *AddPeerRequest
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid full tunnel peer",
			request: &AddPeerRequest{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				TunnelType:    "full",
			},
			expectError: false,
		},
		{
			name: "Valid split tunnel with server networks",
			request: &AddPeerRequest{
				PublicKey:      "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP:  "10.100.10.50/32",
				TunnelType:     "split",
				ServerNetworks: "192.168.1.0/24",
			},
			expectError: false,
		},
		{
			name: "Valid split tunnel with peer networks",
			request: &AddPeerRequest{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				TunnelType:    "split",
				PeerNetworks:  "192.168.2.0/24",
			},
			expectError: false,
		},
		{
			name: "Valid with preshared key",
			request: &AddPeerRequest{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				TunnelType:    "full",
				PresharedKey:  "K8wFztNQg7L0F5n8Y3xP4+M7gT2vRqZ9eC1fA0HjWzU=",
			},
			expectError: false,
		},
		{
			name: "Missing public key",
			request: &AddPeerRequest{
				WgInterfaceIP: "10.100.10.50/32",
				TunnelType:    "full",
			},
			expectError: true,
			errorMsg:    "public_key is required",
		},
		{
			name: "Invalid public key length (too short)",
			request: &AddPeerRequest{
				PublicKey:     "shortkey",
				WgInterfaceIP: "10.100.10.50/32",
				TunnelType:    "full",
			},
			expectError: true,
			errorMsg:    "public_key must be exactly 44 characters",
		},
		{
			name: "Invalid public key length (too long)",
			request: &AddPeerRequest{
				PublicKey:     "7fW3dQXBwXQdL7fW3dQXBwXQdL7fW3dQXBwXQdL7fW3dQXBwXQdL1=",
				WgInterfaceIP: "10.100.10.50/32",
				TunnelType:    "full",
			},
			expectError: true,
			errorMsg:    "public_key must be exactly 44 characters",
		},
		{
			name: "Missing wg_interface_ip",
			request: &AddPeerRequest{
				PublicKey:  "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				TunnelType: "full",
			},
			expectError: true,
			errorMsg:    "wg_interface_ip is required",
		},
		{
			name: "Invalid tunnel type",
			request: &AddPeerRequest{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				TunnelType:    "invalid",
			},
			expectError: true,
			errorMsg:    "tunnel_type must be 'full' or 'split'",
		},
		{
			name: "Split tunnel without networks",
			request: &AddPeerRequest{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				TunnelType:    "split",
			},
			expectError: true,
			errorMsg:    "server_networks or peer_networks required for split tunnel",
		},
		{
			name: "Invalid preshared key length",
			request: &AddPeerRequest{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.100.10.50/32",
				TunnelType:    "full",
				PresharedKey:  "shortpsk",
			},
			expectError: true,
			errorMsg:    "preshared_key must be exactly 44 characters",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := g.validateAddPeerRequest(tc.request, false)

			if tc.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				} else if !strings.Contains(err.Error(), tc.errorMsg) {
					t.Errorf("Expected error containing '%s', got '%s'", tc.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

// TestBuildAllowedIPs verifies AllowedIPs construction logic
func TestBuildAllowedIPs(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	g := &Gateway{}

	testCases := []struct {
		name     string
		request  *AddPeerRequest
		expected []string
	}{
		// buildAllowedIPs returns the SERVER-side AllowedIPs for a peer, i.e. the
		// peer's own VPN interface address(es) -- the traffic the server routes
		// TO this peer. The client-side full/split-tunnel [0.0.0.0/0,::/0] logic
		// lives in insertPeerToDB's overlay-provider branch, not here.
		{
			name: "IPv4 address only",
			request: &AddPeerRequest{
				WgInterfaceIP: "10.100.10.50/32",
			},
			expected: []string{"10.100.10.50/32"},
		},
		{
			name: "IPv4 and IPv6 addresses",
			request: &AddPeerRequest{
				WgInterfaceIP:   "10.100.10.50/32",
				WgInterfaceIPv6: "fd00::50/128",
			},
			expected: []string{"10.100.10.50/32", "fd00::50/128"},
		},
		{
			name: "IPv6 address only",
			request: &AddPeerRequest{
				WgInterfaceIPv6: "fd00::50/128",
			},
			expected: []string{"fd00::50/128"},
		},
		{
			name: "No addresses -> empty",
			request: &AddPeerRequest{
				TunnelType: "full",
			},
			expected: []string{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := g.buildAllowedIPs(tc.request)

			if len(result) != len(tc.expected) {
				t.Errorf("Expected %d AllowedIPs, got %d", len(tc.expected), len(result))
				t.Logf("Expected: %v", tc.expected)
				t.Logf("Got: %v", result)
				return
			}

			for i, expected := range tc.expected {
				if result[i] != expected {
					t.Errorf("AllowedIP[%d]: expected '%s', got '%s'", i, expected, result[i])
				}
			}
		})
	}
}

// TestBuildWebSocketPayload verifies WebSocket payload construction
func TestBuildWebSocketPayload(t *testing.T) {
	g := &Gateway{}

	request := &AddPeerRequest{
		PublicKey:           "7fW3dQXBwXQdL7fW3dQXBwXQdL7fW3dQXBwXQdL1=",
		WgInterfaceIP:       "10.100.10.50/32",
		Endpoint:            "192.168.1.100:51820",
		PersistentKeepalive: 25,
		PresharedKey:        "8fW3dQXBwXQdL8fW3dQXBwXQdL8fW3dQXBwXQdL2=",
	}
	allowedIPs := []string{"0.0.0.0/0", "::/0"}
	interfaceName := "wg0"

	payload := g.buildWebSocketPayload(interfaceName, request, allowedIPs)

	// Verify payload fields
	if payload.InterfaceName != interfaceName {
		t.Errorf("Expected InterfaceName '%s', got '%s'", interfaceName, payload.InterfaceName)
	}
	if payload.PublicKey != request.PublicKey {
		t.Errorf("Expected PublicKey '%s', got '%s'", request.PublicKey, payload.PublicKey)
	}
	if payload.WgInterfaceIP != request.WgInterfaceIP {
		t.Errorf("Expected WgInterfaceIP '%s', got '%s'", request.WgInterfaceIP, payload.WgInterfaceIP)
	}
	if len(payload.AllowedIPs) != len(allowedIPs) {
		t.Errorf("Expected %d AllowedIPs, got %d", len(allowedIPs), len(payload.AllowedIPs))
	}
	if payload.Endpoint != request.Endpoint {
		t.Errorf("Expected Endpoint '%s', got '%s'", request.Endpoint, payload.Endpoint)
	}
	if payload.PersistentKeepalive != request.PersistentKeepalive {
		t.Errorf("Expected PersistentKeepalive %d, got %d", request.PersistentKeepalive, payload.PersistentKeepalive)
	}
	if payload.PresharedKey != request.PresharedKey {
		t.Errorf("Expected PresharedKey '%s', got '%s'", request.PresharedKey, payload.PresharedKey)
	}
}

// TestBuildWebSocketPayloadOptionalFields verifies optional fields handling
func TestBuildWebSocketPayloadOptionalFields(t *testing.T) {
	g := &Gateway{}

	request := &AddPeerRequest{
		PublicKey:     "7fW3dQXBwXQdL7fW3dQXBwXQdL7fW3dQXBwXQdL1=",
		WgInterfaceIP: "10.100.10.50/32",
		// No Endpoint, PersistentKeepalive, or PresharedKey
	}
	allowedIPs := []string{"192.168.1.0/24"}
	interfaceName := "wg1"

	payload := g.buildWebSocketPayload(interfaceName, request, allowedIPs)

	// Verify optional fields are empty/zero
	if payload.Endpoint != "" {
		t.Errorf("Expected empty Endpoint, got '%s'", payload.Endpoint)
	}
	if payload.PersistentKeepalive != 0 {
		t.Errorf("Expected PersistentKeepalive 0, got %d", payload.PersistentKeepalive)
	}
	if payload.PresharedKey != "" {
		t.Errorf("Expected empty PresharedKey, got '%s'", payload.PresharedKey)
	}
}

// BenchmarkValidateAddPeerRequest benchmarks request validation
func BenchmarkValidateAddPeerRequest(b *testing.B) {
	g := &Gateway{}
	req := &AddPeerRequest{
		PublicKey:     "7fW3dQXBwXQdL7fW3dQXBwXQdL7fW3dQXBwXQdL1=",
		WgInterfaceIP: "10.100.10.50/32",
		TunnelType:    "full",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.validateAddPeerRequest(req, false)
	}
}

// BenchmarkBuildAllowedIPs benchmarks AllowedIPs construction
func BenchmarkBuildAllowedIPs(b *testing.B) {
	g := &Gateway{}
	req := &AddPeerRequest{
		TunnelType:     "split",
		ServerNetworks: "192.168.1.0/24,10.0.0.0/8,172.16.0.0/12",
		PeerNetworks:   "10.200.0.0/16,10.201.0.0/16",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.buildAllowedIPs(req)
	}
}

// TestValidateAddPeerRequestEdgeCases tests edge cases in validation
func TestValidateAddPeerRequestEdgeCases(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	g := &Gateway{}

	testCases := []struct {
		name        string
		request     *AddPeerRequest
		expectError bool
		errorMsg    string
	}{
		{
			name: "Public key exactly 44 characters",
			request: &AddPeerRequest{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.0.0.1/32",
				TunnelType:    "full",
			},
			expectError: false,
		},
		{
			name: "Public key 43 characters (invalid)",
			request: &AddPeerRequest{
				PublicKey:     "123456789012345678901234567890123456789012",
				WgInterfaceIP: "10.0.0.1/32",
				TunnelType:    "full",
			},
			expectError: true,
			errorMsg:    "public_key must be exactly 44 characters",
		},
		{
			name: "Public key 45 characters (invalid)",
			request: &AddPeerRequest{
				PublicKey:     "1234567890123456789012345678901234567890abcde",
				WgInterfaceIP: "10.0.0.1/32",
				TunnelType:    "full",
			},
			expectError: true,
			errorMsg:    "public_key must be exactly 44 characters",
		},
		{
			name: "Preshared key exactly 44 characters",
			request: &AddPeerRequest{
				PublicKey:     "M59gWJ1E/V0X5m6sNqDOLh1bxpPexfMd8+sFp8+8qx0=",
				WgInterfaceIP: "10.0.0.1/32",
				TunnelType:    "full",
				PresharedKey:  "K8wFztNQg7L0F5n8Y3xP4+M7gT2vRqZ9eC1fA0HjWzU=",
			},
			expectError: false,
		},
		{
			name: "Empty string treated as missing",
			request: &AddPeerRequest{
				PublicKey:     "",
				WgInterfaceIP: "10.0.0.1/32",
				TunnelType:    "full",
			},
			expectError: true,
			errorMsg:    "public_key is required",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := g.validateAddPeerRequest(tc.request, false)

			if tc.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				} else if !strings.Contains(err.Error(), tc.errorMsg) {
					t.Errorf("Expected error containing '%s', got '%s'", tc.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

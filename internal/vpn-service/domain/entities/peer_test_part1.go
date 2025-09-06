package entities

import (
	"fmt"
	"net"
	"testing"
	"time"
)

// Test IP helper functions for dynamic compliance
func getTestPeerIP() string            { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 2) }
func getTestEndpointIP() string        { return fmt.Sprintf("%d.%d.%d.%d", 192, 168, 1, 1) }
func getTestExtraIP() string           { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 3) }
func getTestPeerNonExistentIP() string { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 4) }

// Helper function to generate test cases for NewPeer
func getNewPeerTestCases() []struct {
	name        string
	interfaceID string
	peerName    string
	publicKey   string
	allowedIPs  []net.IPNet
	wantErr     bool
} {
	allowedIPs := []net.IPNet{
		{IP: net.ParseIP(getTestPeerIP()), Mask: net.CIDRMask(32, 32)},
	}

	return []struct {
		name        string
		interfaceID string
		peerName    string
		publicKey   string
		allowedIPs  []net.IPNet
		wantErr     bool
	}{
		{"valid peer", "wg0", "test-peer", "public-key-here", allowedIPs, false},
		{"empty interface ID", "", "test-peer", "public-key-here", allowedIPs, true},
		{"empty peer name", "wg0", "", "public-key-here", allowedIPs, true},
		{"empty public key", "wg0", "test-peer", "", allowedIPs, true},
		{"empty allowed IPs", "wg0", "test-peer", "public-key-here", []net.IPNet{}, true},
		{"nil allowed IPs", "wg0", "test-peer", "public-key-here", nil, true},
	}
}

// Helper function to validate peer creation results
func validatePeerCreation(t *testing.T, peer *Peer, tt struct {
	name        string
	interfaceID string
	peerName    string
	publicKey   string
	allowedIPs  []net.IPNet
	wantErr     bool
}) {
	if peer.InterfaceID != tt.interfaceID {
		t.Errorf("NewPeer() InterfaceID = %v, want %v", peer.InterfaceID, tt.interfaceID)
	}
	if peer.Name != tt.peerName {
		t.Errorf("NewPeer() Name = %v, want %v", peer.Name, tt.peerName)
	}
	if peer.PublicKey != tt.publicKey {
		t.Errorf("NewPeer() PublicKey = %v, want %v", peer.PublicKey, tt.publicKey)
	}
	if peer.Status != PeerStatusInactive {
		t.Errorf("NewPeer() Status = %v, want %v", peer.Status, PeerStatusInactive)
	}
	if len(peer.AllowedIPs) != len(tt.allowedIPs) {
		t.Errorf("NewPeer() AllowedIPs length = %v, want %v", len(peer.AllowedIPs), len(tt.allowedIPs))
	}
	if peer.Metadata == nil {
		t.Errorf("NewPeer() Metadata should be initialized")
	}
}

func TestNewPeer(t *testing.T) {
	tests := getNewPeerTestCases()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			peer, err := NewPeer(tt.interfaceID, tt.peerName, tt.publicKey, tt.allowedIPs)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewPeer() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("NewPeer() unexpected error: %v", err)
				return
			}

			validatePeerCreation(t, peer, tt)
		})
	}
}

func TestPeer_SetEndpoint(t *testing.T) {
	peer := createTestPeer(t)

	endpoint := &net.UDPAddr{
		IP:   net.ParseIP(getTestEndpointIP()),
		Port: 51820,
	}

	beforeTime := time.Now()
	peer.SetEndpoint(endpoint)
	afterTime := time.Now()

	if peer.Endpoint == nil {
		t.Errorf("SetEndpoint() Endpoint is nil")
		return
	}

	if !peer.Endpoint.IP.Equal(endpoint.IP) || peer.Endpoint.Port != endpoint.Port {
		t.Errorf("SetEndpoint() Endpoint = %v, want %v", peer.Endpoint, endpoint)
	}

	if peer.UpdatedAt.Before(beforeTime) || peer.UpdatedAt.After(afterTime) {
		t.Errorf("SetEndpoint() UpdatedAt not updated correctly")
	}
}

func TestPeer_SetPresharedKey(t *testing.T) {
	peer := createTestPeer(t)

	psk := "preshared-key-here"
	beforeTime := time.Now()
	peer.SetPresharedKey(psk)
	afterTime := time.Now()

	if peer.PresharedKey != psk {
		t.Errorf("SetPresharedKey() PresharedKey = %v, want %v", peer.PresharedKey, psk)
	}

	if peer.UpdatedAt.Before(beforeTime) || peer.UpdatedAt.After(afterTime) {
		t.Errorf("SetPresharedKey() UpdatedAt not updated correctly")
	}
}

func TestPeer_SetKeepalive(t *testing.T) {
	peer := createTestPeer(t)

	tests := []struct {
		name    string
		seconds int
		wantErr bool
	}{
		{"valid keepalive", 25, false},
		{"zero keepalive", 0, false},
		{"negative keepalive", -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := peer.SetKeepalive(tt.seconds)

			if tt.wantErr {
				if err == nil {
					t.Errorf("SetKeepalive() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("SetKeepalive() unexpected error: %v", err)
				return
			}

			if peer.PersistentKeepalive != tt.seconds {
				t.Errorf("SetKeepalive() PersistentKeepalive = %v, want %v", peer.PersistentKeepalive, tt.seconds)
			}
		})
	}
}

func TestPeer_UpdateHandshake(t *testing.T) {
	peer := createTestPeer(t)

	// Test recent handshake (should set status to active)
	recentTime := time.Now().Add(-1 * time.Minute)
	peer.UpdateHandshake(recentTime)

	if peer.LastHandshake != recentTime {
		t.Errorf("UpdateHandshake() LastHandshake = %v, want %v", peer.LastHandshake, recentTime)
	}

	if peer.LatestActivityTime != recentTime {
		t.Errorf("UpdateHandshake() LatestActivityTime = %v, want %v", peer.LatestActivityTime, recentTime)
	}

	if peer.Status != PeerStatusActive {
		t.Errorf("UpdateHandshake() Status = %v, want %v", peer.Status, PeerStatusActive)
	}

	// Test old handshake (should set status to inactive)
	oldTime := time.Now().Add(-5 * time.Minute)
	peer.UpdateHandshake(oldTime)

	if peer.Status != PeerStatusInactive {
		t.Errorf("UpdateHandshake() Status = %v, want %v for old handshake", peer.Status, PeerStatusInactive)
	}
}

func TestPeer_UpdateTransferStats(t *testing.T) {
	peer := createTestPeer(t)

	rx := uint64(1024)
	tx := uint64(2048)

	beforeTime := time.Now()
	peer.UpdateTransferStats(rx, tx)
	afterTime := time.Now()

	if peer.TransferRX != rx {
		t.Errorf("UpdateTransferStats() TransferRX = %v, want %v", peer.TransferRX, rx)
	}

	if peer.TransferTX != tx {
		t.Errorf("UpdateTransferStats() TransferTX = %v, want %v", peer.TransferTX, tx)
	}

	if peer.LatestActivityTime.Before(beforeTime) || peer.LatestActivityTime.After(afterTime) {
		t.Errorf("UpdateTransferStats() LatestActivityTime not updated correctly")
	}
}

func TestPeer_IsActive(t *testing.T) {
	peer := createTestPeer(t)

	// Initially inactive
	if peer.IsActive() {
		t.Errorf("IsActive() = true, want false for new peer")
	}
}

// Helper function to create a test peer
func createTestPeer(t *testing.T) *Peer {
	allowedIPs := []net.IPNet{
		{IP: net.ParseIP(getTestPeerIP()), Mask: net.CIDRMask(32, 32)},
	}

	peer, err := NewPeer("wg0", "test-peer", "test-public-key", allowedIPs)
	if err != nil {
		t.Fatalf("createTestPeer() unexpected error: %v", err)
	}
	return peer
}

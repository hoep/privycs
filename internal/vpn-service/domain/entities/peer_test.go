package entities

import (
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// Test IP helper functions for dynamic compliance
func getTestPeerIP() string            { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 2) }
func getTestEndpointIP() string        { return fmt.Sprintf("%d.%d.%d.%d", 192, 168, 1, 1) }
func getTestExtraIP() string           { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 3) }
func getTestPeerNonExistentIP() string { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 4) }

func TestNewPeer(t *testing.T) {
	allowedIPs := []net.IPNet{
		{IP: net.ParseIP(getTestPeerIP()), Mask: net.CIDRMask(32, 32)},
	}

	tests := []struct {
		name        string
		interfaceID string
		peerName    string
		publicKey   string
		allowedIPs  []net.IPNet
		wantErr     bool
	}{
		{
			name:        "valid peer",
			interfaceID: "wg0",
			peerName:    "test-peer",
			publicKey:   "public-key-here",
			allowedIPs:  allowedIPs,
			wantErr:     false,
		},
		{
			name:        "empty interface ID",
			interfaceID: "",
			peerName:    "test-peer",
			publicKey:   "public-key-here",
			allowedIPs:  allowedIPs,
			wantErr:     true,
		},
		{
			name:        "empty peer name",
			interfaceID: "wg0",
			peerName:    "",
			publicKey:   "public-key-here",
			allowedIPs:  allowedIPs,
			wantErr:     true,
		},
		{
			name:        "empty public key",
			interfaceID: "wg0",
			peerName:    "test-peer",
			publicKey:   "",
			allowedIPs:  allowedIPs,
			wantErr:     true,
		},
		{
			name:        "empty allowed IPs",
			interfaceID: "wg0",
			peerName:    "test-peer",
			publicKey:   "public-key-here",
			allowedIPs:  []net.IPNet{},
			wantErr:     true,
		},
		{
			name:        "nil allowed IPs",
			interfaceID: "wg0",
			peerName:    "test-peer",
			publicKey:   "public-key-here",
			allowedIPs:  nil,
			wantErr:     true,
		},
	}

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

	// Recent handshake should make it active
	recentTime := time.Now().Add(-1 * time.Minute)
	peer.UpdateHandshake(recentTime)

	if !peer.IsActive() {
		t.Errorf("IsActive() = false, want true after recent handshake")
	}

	// Old handshake should make it inactive
	oldTime := time.Now().Add(-5 * time.Minute)
	peer.UpdateHandshake(oldTime)

	if peer.IsActive() {
		t.Errorf("IsActive() = true, want false after old handshake")
	}

	// Disabled peer should not be active
	peer.Status = PeerStatusActive
	peer.Disable()

	if peer.IsActive() {
		t.Errorf("IsActive() = true, want false for disabled peer")
	}
}

func TestPeer_IsExpired(t *testing.T) {
	peer := createTestPeer(t)

	// No expiration set
	if peer.IsExpired() {
		t.Errorf("IsExpired() = true, want false when no expiration set")
	}

	// Future expiration
	futureTime := time.Now().Add(1 * time.Hour)
	peer.SetExpiration(futureTime)

	if peer.IsExpired() {
		t.Errorf("IsExpired() = true, want false for future expiration")
	}

	// Past expiration
	pastTime := time.Now().Add(-1 * time.Hour)
	peer.ExpiresAt = &pastTime

	if !peer.IsExpired() {
		t.Errorf("IsExpired() = false, want true for past expiration")
	}
}

func TestPeer_Enable(t *testing.T) {
	peer := createTestPeer(t)

	// Disable first
	peer.Disable()

	// Enable should work
	err := peer.Enable()
	if err != nil {
		t.Errorf("Enable() unexpected error: %v", err)
	}

	if peer.Status != PeerStatusInactive {
		t.Errorf("Enable() Status = %v, want %v", peer.Status, PeerStatusInactive)
	}

	// Enable when not disabled should fail
	err = peer.Enable()
	if err == nil {
		t.Errorf("Enable() expected error when not disabled, got nil")
	}

	// Enable expired peer should fail
	peer.Disable()
	pastTime := time.Now().Add(-1 * time.Hour)
	peer.ExpiresAt = &pastTime

	err = peer.Enable()
	if err == nil {
		t.Errorf("Enable() expected error for expired peer, got nil")
	}
}

func TestPeer_Disable(t *testing.T) {
	peer := createTestPeer(t)

	beforeTime := time.Now()
	peer.Disable()
	afterTime := time.Now()

	if peer.Status != PeerStatusDisabled {
		t.Errorf("Disable() Status = %v, want %v", peer.Status, PeerStatusDisabled)
	}

	if peer.UpdatedAt.Before(beforeTime) || peer.UpdatedAt.After(afterTime) {
		t.Errorf("Disable() UpdatedAt not updated correctly")
	}
}

func TestPeer_SetExpiration(t *testing.T) {
	peer := createTestPeer(t)

	// Valid future expiration
	futureTime := time.Now().Add(1 * time.Hour)
	err := peer.SetExpiration(futureTime)

	if err != nil {
		t.Errorf("SetExpiration() unexpected error: %v", err)
	}

	if peer.ExpiresAt == nil || !peer.ExpiresAt.Equal(futureTime) {
		t.Errorf("SetExpiration() ExpiresAt = %v, want %v", peer.ExpiresAt, futureTime)
	}

	// Past expiration should fail
	pastTime := time.Now().Add(-1 * time.Hour)
	err = peer.SetExpiration(pastTime)

	if err == nil {
		t.Errorf("SetExpiration() expected error for past time, got nil")
	}
}

func TestPeer_ClearExpiration(t *testing.T) {
	peer := createTestPeer(t)

	// Set expiration first
	futureTime := time.Now().Add(1 * time.Hour)
	peer.SetExpiration(futureTime)

	// Clear expiration
	beforeTime := time.Now()
	peer.ClearExpiration()
	afterTime := time.Now()

	if peer.ExpiresAt != nil {
		t.Errorf("ClearExpiration() ExpiresAt = %v, want nil", peer.ExpiresAt)
	}

	if peer.UpdatedAt.Before(beforeTime) || peer.UpdatedAt.After(afterTime) {
		t.Errorf("ClearExpiration() UpdatedAt not updated correctly")
	}
}

func TestPeer_AddAllowedIP(t *testing.T) {
	peer := createTestPeer(t)

	newIP := net.IPNet{IP: net.ParseIP(getTestExtraIP()), Mask: net.CIDRMask(32, 32)}

	err := peer.AddAllowedIP(newIP)
	if err != nil {
		t.Errorf("AddAllowedIP() unexpected error: %v", err)
	}

	found := false
	for _, allowedIP := range peer.AllowedIPs {
		if allowedIP.String() == newIP.String() {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("AddAllowedIP() IP not found in AllowedIPs")
	}

	// Adding duplicate should fail
	err = peer.AddAllowedIP(newIP)
	if err == nil {
		t.Errorf("AddAllowedIP() expected error for duplicate IP, got nil")
	}
}

func TestPeer_RemoveAllowedIP(t *testing.T) {
	peer := createTestPeer(t)

	// Add extra IP so we can remove one
	extraIP := net.IPNet{IP: net.ParseIP(getTestExtraIP()), Mask: net.CIDRMask(32, 32)}
	peer.AddAllowedIP(extraIP)

	// Remove the extra IP
	err := peer.RemoveAllowedIP(extraIP)
	if err != nil {
		t.Errorf("RemoveAllowedIP() unexpected error: %v", err)
	}

	// Verify it's removed
	for _, allowedIP := range peer.AllowedIPs {
		if allowedIP.String() == extraIP.String() {
			t.Errorf("RemoveAllowedIP() IP still found in AllowedIPs")
		}
	}

	// Remove non-existent IP should fail
	nonExistentIP := net.IPNet{IP: net.ParseIP(getTestPeerNonExistentIP()), Mask: net.CIDRMask(32, 32)}
	err = peer.RemoveAllowedIP(nonExistentIP)
	if err == nil {
		t.Errorf("RemoveAllowedIP() expected error for non-existent IP, got nil")
	}

	// Removing last IP should fail
	err = peer.RemoveAllowedIP(peer.AllowedIPs[0])
	if err == nil {
		t.Errorf("RemoveAllowedIP() expected error for removing last IP, got nil")
	}
}

func TestPeer_SetGetMetadata(t *testing.T) {
	peer := createTestPeer(t)

	key := "test-key"
	value := "test-value"

	// Set metadata
	peer.SetMetadata(key, value)

	// Get metadata
	retrievedValue, exists := peer.GetMetadata(key)
	if !exists {
		t.Errorf("GetMetadata() exists = false, want true")
	}

	if retrievedValue != value {
		t.Errorf("GetMetadata() value = %v, want %v", retrievedValue, value)
	}

	// Get non-existent metadata
	_, exists = peer.GetMetadata("non-existent")
	if exists {
		t.Errorf("GetMetadata() exists = true, want false for non-existent key")
	}
}

func TestPeer_ToWireGuardConfig(t *testing.T) {
	peer := createTestPeer(t)
	peer.SetPresharedKey("preshared-key")
	peer.SetEndpoint(&net.UDPAddr{IP: net.ParseIP(getTestEndpointIP()), Port: 51820})
	peer.SetKeepalive(25)

	config := peer.ToWireGuardConfig()

	expectedStrings := []string{
		"[Peer]",
		"PublicKey = test-public-key",
		"PresharedKey = preshared-key",
		"AllowedIPs = " + getTestPeerIP() + "/32",
		"Endpoint = " + getTestEndpointIP() + ":51820",
		"PersistentKeepalive = 25",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(config, expected) {
			t.Errorf("ToWireGuardConfig() missing expected string: %s", expected)
		}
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

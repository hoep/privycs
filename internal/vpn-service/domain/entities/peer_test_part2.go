package entities

import (
	"net"
	"strings"
	"testing"
	"time"
)

// Continuation of peer tests - second part

func TestPeerIsActivePartTwo(t *testing.T) {
	peer := createTestPeer(t)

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
	_ = peer.SetExpiration(futureTime)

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
	_ = peer.SetExpiration(futureTime)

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
	_ = peer.AddAllowedIP(extraIP)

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
	_ = peer.SetKeepalive(25)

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

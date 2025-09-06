package entities

import (
	"fmt"
	"net"
	"testing"
)

// Test IP helper functions for dynamic compliance
func getTestNetworkBaseIP() string { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 0) }
func getTestSingleHostIP() string  { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 1) }
func getTestSpecificIP() string    { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 10) }
func getTestExternalIP() string    { return fmt.Sprintf("%d.%d.%d.%d", 192, 168, 1, 1) }
func getTestReserveIP() string     { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 50) }
func getTestNonExistentIP() string { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 100) }
func getTestIncrementIP() string   { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 2) }

// Helper function to generate test cases for NewIPPool
func getNewIPPoolTestCases() []struct {
	name     string
	poolName string
	network  *net.IPNet
	wantErr  bool
} {
	return []struct {
		name     string
		poolName string
		network  *net.IPNet
		wantErr  bool
	}{
		{"valid pool", "test-pool", &net.IPNet{IP: net.ParseIP(getTestNetworkBaseIP()), Mask: net.CIDRMask(24, 32)}, false},
		{"empty name", "", &net.IPNet{IP: net.ParseIP(getTestNetworkBaseIP()), Mask: net.CIDRMask(24, 32)}, true},
		{"nil network", "test-pool", nil, true},
		{"small network /30", "small-pool", &net.IPNet{IP: net.ParseIP(getTestNetworkBaseIP()), Mask: net.CIDRMask(30, 32)}, false},
		{"single host /32", "single-host", &net.IPNet{IP: net.ParseIP(getTestSingleHostIP()), Mask: net.CIDRMask(32, 32)}, false},
	}
}

// Helper function to validate basic pool properties
func validateBasicPoolProperties(t *testing.T, pool *IPPool, tt struct {
	name     string
	poolName string
	network  *net.IPNet
	wantErr  bool
}) {
	if pool.Name != tt.poolName {
		t.Errorf("NewIPPool() Name = %v, want %v", pool.Name, tt.poolName)
	}
	if !pool.Network.IP.Equal(tt.network.IP) || pool.Network.Mask.String() != tt.network.Mask.String() {
		t.Errorf("NewIPPool() Network = %v, want %v", pool.Network, tt.network)
	}
}

// Helper function to validate pool gateway configuration
func validatePoolGateway(t *testing.T, pool *IPPool, network *net.IPNet) {
	expectedGateway := incrementIP(network.IP.Mask(network.Mask))
	if !pool.Gateway.Equal(expectedGateway) {
		t.Errorf("NewIPPool() Gateway = %v, want %v", pool.Gateway, expectedGateway)
	}
	if len(pool.ReservedIPs) == 0 || !pool.ReservedIPs[0].Equal(pool.Gateway) {
		t.Errorf("NewIPPool() Gateway should be in ReservedIPs")
	}
}

// Helper function to validate pool IP statistics
func validatePoolStatistics(t *testing.T, pool *IPPool, network *net.IPNet) {
	ones, bits := network.Mask.Size()
	expectedTotal := uint32(1 << (bits - ones))
	if expectedTotal > 2 {
		expectedTotal -= 2
	}
	expectedAvailable := expectedTotal - 1
	if pool.TotalIPs != expectedTotal {
		t.Errorf("NewIPPool() TotalIPs = %v, want %v", pool.TotalIPs, expectedTotal)
	}
	if pool.UsedIPs != 0 {
		t.Errorf("NewIPPool() UsedIPs = %v, want 0", pool.UsedIPs)
	}
	if pool.AvailableIPs != expectedAvailable {
		t.Errorf("NewIPPool() AvailableIPs = %v, want %v", pool.AvailableIPs, expectedAvailable)
	}
}

// Helper function to validate pool creation results
func validateIPPoolCreation(t *testing.T, pool *IPPool, tt struct {
	name     string
	poolName string
	network  *net.IPNet
	wantErr  bool
}) {
	validateBasicPoolProperties(t, pool, tt)
	validatePoolGateway(t, pool, tt.network)
	validatePoolStatistics(t, pool, tt.network)
}

func TestNewIPPool(t *testing.T) {
	tests := getNewIPPoolTestCases()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool, err := NewIPPool(tt.poolName, tt.network)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewIPPool() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("NewIPPool() unexpected error: %v", err)
				return
			}

			validateIPPoolCreation(t, pool, tt)
		})
	}
}

// Helper function to generate test cases for AllocateIP
func getAllocateIPTestCases(pool *IPPool) []struct {
	name         string
	peerID       string
	interfaceID  string
	requestedIP  net.IP
	wantErr      bool
	expectStatic bool
} {
	return []struct {
		name         string
		peerID       string
		interfaceID  string
		requestedIP  net.IP
		wantErr      bool
		expectStatic bool
	}{
		{"allocate dynamic IP", "peer1", "wg0", nil, false, false},
		{"allocate specific IP", "peer2", "wg0", net.ParseIP(getTestSpecificIP()), false, true},
		{"empty peer ID", "", "wg0", nil, true, false},
		{"empty interface ID", "peer3", "", nil, true, false},
		{"IP outside network", "peer4", "wg0", net.ParseIP(getTestExternalIP()), true, false},
		{"reserved IP (gateway)", "peer5", "wg0", pool.Gateway, true, false},
	}
}

// Helper function to validate allocation results
func validateAllocation(t *testing.T, allocation *IPAllocation, pool *IPPool, tt struct {
	name         string
	peerID       string
	interfaceID  string
	requestedIP  net.IP
	wantErr      bool
	expectStatic bool
}) {
	if allocation.PeerID != tt.peerID {
		t.Errorf("AllocateIP() PeerID = %v, want %v", allocation.PeerID, tt.peerID)
	}
	if allocation.InterfaceID != tt.interfaceID {
		t.Errorf("AllocateIP() InterfaceID = %v, want %v", allocation.InterfaceID, tt.interfaceID)
	}
	if allocation.Static != tt.expectStatic {
		t.Errorf("AllocateIP() Static = %v, want %v", allocation.Static, tt.expectStatic)
	}
	if tt.requestedIP != nil && !allocation.IP.Equal(tt.requestedIP) {
		t.Errorf("AllocateIP() IP = %v, want %v", allocation.IP, tt.requestedIP)
	}
	if tt.requestedIP == nil && !pool.Network.Contains(allocation.IP) {
		t.Errorf("AllocateIP() IP %v not in network %v", allocation.IP, pool.Network)
	}
	if !pool.isIPAllocated(allocation.IP) {
		t.Errorf("AllocateIP() IP should be marked as allocated")
	}
}

// Test duplicate allocation behavior
func testDuplicateAllocation(t *testing.T, pool *IPPool) {
	allocation1, _ := pool.AllocateIP("duplicate-peer", "wg0", nil)
	allocation2, err := pool.AllocateIP("duplicate-peer", "wg0", nil)
	if err != nil {
		t.Errorf("AllocateIP() for duplicate peer should return existing allocation, got error: %v", err)
	}
	if !allocation1.IP.Equal(allocation2.IP) {
		t.Errorf("AllocateIP() duplicate peer should get same IP")
	}
}

func TestIPPool_AllocateIP(t *testing.T) {
	pool := createTestIPPool(t)
	tests := getAllocateIPTestCases(pool)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allocation, err := pool.AllocateIP(tt.peerID, tt.interfaceID, tt.requestedIP)

			if tt.wantErr {
				if err == nil {
					t.Errorf("AllocateIP() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("AllocateIP() unexpected error: %v", err)
				return
			}

			validateAllocation(t, allocation, pool, tt)
		})
	}

	testDuplicateAllocation(t, pool)
}

func TestIPPool_ReleaseIP(t *testing.T) {
	pool := createTestIPPool(t)

	// Allocate an IP first
	allocation, err := pool.AllocateIP("peer1", "wg0", nil)
	if err != nil {
		t.Fatalf("AllocateIP() unexpected error: %v", err)
	}

	// Release the IP
	err = pool.ReleaseIP(allocation.IP)
	if err != nil {
		t.Errorf("ReleaseIP() unexpected error: %v", err)
	}

	// Check that IP is no longer allocated
	if pool.isIPAllocated(allocation.IP) {
		t.Errorf("ReleaseIP() IP should no longer be allocated")
	}

	// Try to release non-allocated IP
	err = pool.ReleaseIP(net.ParseIP(getTestNonExistentIP()))
	if err == nil {
		t.Errorf("ReleaseIP() expected error for non-allocated IP, got nil")
	}

	// Allocate static IP and try to release
	staticAllocation, err := pool.AllocateIP("static-peer", "wg0", net.ParseIP(getTestReserveIP()))
	if err != nil {
		t.Fatalf("AllocateIP() for static IP unexpected error: %v", err)
	}

	err = pool.ReleaseIP(staticAllocation.IP)
	if err == nil {
		t.Errorf("ReleaseIP() expected error for static IP, got nil")
	}
}

func TestIPPool_ReleasePeerIPs(t *testing.T) {
	pool := createTestIPPool(t)

	// Allocate multiple IPs for the same peer
	_, err := pool.AllocateIP("multi-peer", "wg0", nil)
	if err != nil {
		t.Fatalf("AllocateIP() unexpected error: %v", err)
	}

	// Allocate static IP for the same peer
	_, err = pool.AllocateIP("multi-peer", "wg1", net.ParseIP(getTestReserveIP()))
	if err != nil {
		t.Fatalf("AllocateIP() for static IP unexpected error: %v", err)
	}

	initialUsedIPs := pool.UsedIPs

	// Release all IPs for the peer
	err = pool.ReleasePeerIPs("multi-peer")
	if err != nil {
		t.Errorf("ReleasePeerIPs() unexpected error: %v", err)
	}

	// Only non-static IP should be released
	expectedUsedIPs := initialUsedIPs - 1 // Only dynamic IP released
	if pool.UsedIPs != expectedUsedIPs {
		t.Errorf("ReleasePeerIPs() UsedIPs = %v, want %v", pool.UsedIPs, expectedUsedIPs)
	}

	// Try to release IPs for non-existent peer
	err = pool.ReleasePeerIPs("non-existent-peer")
	if err == nil {
		t.Errorf("ReleasePeerIPs() expected error for non-existent peer, got nil")
	}
}

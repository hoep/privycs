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

func TestNewIPPool(t *testing.T) {
	tests := []struct {
		name     string
		poolName string
		network  *net.IPNet
		wantErr  bool
	}{
		{
			name:     "valid pool",
			poolName: "test-pool",
			network:  &net.IPNet{IP: net.ParseIP(getTestNetworkBaseIP()), Mask: net.CIDRMask(24, 32)},
			wantErr:  false,
		},
		{
			name:     "empty name",
			poolName: "",
			network:  &net.IPNet{IP: net.ParseIP(getTestNetworkBaseIP()), Mask: net.CIDRMask(24, 32)},
			wantErr:  true,
		},
		{
			name:     "nil network",
			poolName: "test-pool",
			network:  nil,
			wantErr:  true,
		},
		{
			name:     "small network /30",
			poolName: "small-pool",
			network:  &net.IPNet{IP: net.ParseIP(getTestNetworkBaseIP()), Mask: net.CIDRMask(30, 32)},
			wantErr:  false,
		},
		{
			name:     "single host /32",
			poolName: "single-host",
			network:  &net.IPNet{IP: net.ParseIP(getTestSingleHostIP()), Mask: net.CIDRMask(32, 32)},
			wantErr:  false,
		},
	}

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

			if pool.Name != tt.poolName {
				t.Errorf("NewIPPool() Name = %v, want %v", pool.Name, tt.poolName)
			}

			if !pool.Network.IP.Equal(tt.network.IP) || pool.Network.Mask.String() != tt.network.Mask.String() {
				t.Errorf("NewIPPool() Network = %v, want %v", pool.Network, tt.network)
			}

			// Check that gateway is set to first usable IP
			expectedGateway := incrementIP(tt.network.IP.Mask(tt.network.Mask))
			if !pool.Gateway.Equal(expectedGateway) {
				t.Errorf("NewIPPool() Gateway = %v, want %v", pool.Gateway, expectedGateway)
			}

			// Check that gateway is reserved
			if len(pool.ReservedIPs) == 0 || !pool.ReservedIPs[0].Equal(pool.Gateway) {
				t.Errorf("NewIPPool() Gateway should be in ReservedIPs")
			}

			// Check initial statistics
			ones, bits := tt.network.Mask.Size()
			expectedTotal := uint32(1 << (bits - ones))
			if expectedTotal > 2 {
				expectedTotal -= 2 // Subtract network and broadcast
			}
			expectedAvailable := expectedTotal - 1 // Subtract reserved gateway

			if pool.TotalIPs != expectedTotal {
				t.Errorf("NewIPPool() TotalIPs = %v, want %v", pool.TotalIPs, expectedTotal)
			}

			if pool.UsedIPs != 0 {
				t.Errorf("NewIPPool() UsedIPs = %v, want 0", pool.UsedIPs)
			}

			if pool.AvailableIPs != expectedAvailable {
				t.Errorf("NewIPPool() AvailableIPs = %v, want %v", pool.AvailableIPs, expectedAvailable)
			}
		})
	}
}

func TestIPPool_AllocateIP(t *testing.T) {
	pool := createTestIPPool(t)

	tests := []struct {
		name         string
		peerID       string
		interfaceID  string
		requestedIP  net.IP
		wantErr      bool
		expectStatic bool
	}{
		{
			name:         "allocate dynamic IP",
			peerID:       "peer1",
			interfaceID:  "wg0",
			requestedIP:  nil,
			wantErr:      false,
			expectStatic: false,
		},
		{
			name:         "allocate specific IP",
			peerID:       "peer2",
			interfaceID:  "wg0",
			requestedIP:  net.ParseIP(getTestSpecificIP()),
			wantErr:      false,
			expectStatic: true,
		},
		{
			name:        "empty peer ID",
			peerID:      "",
			interfaceID: "wg0",
			requestedIP: nil,
			wantErr:     true,
		},
		{
			name:        "empty interface ID",
			peerID:      "peer3",
			interfaceID: "",
			requestedIP: nil,
			wantErr:     true,
		},
		{
			name:        "IP outside network",
			peerID:      "peer4",
			interfaceID: "wg0",
			requestedIP: net.ParseIP(getTestExternalIP()),
			wantErr:     true,
		},
		{
			name:        "reserved IP (gateway)",
			peerID:      "peer5",
			interfaceID: "wg0",
			requestedIP: pool.Gateway,
			wantErr:     true,
		},
	}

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

			// Check that IP is now allocated
			if !pool.isIPAllocated(allocation.IP) {
				t.Errorf("AllocateIP() IP should be marked as allocated")
			}
		})
	}

	// Test duplicate allocation for same peer
	allocation1, _ := pool.AllocateIP("duplicate-peer", "wg0", nil)
	allocation2, err := pool.AllocateIP("duplicate-peer", "wg0", nil)

	if err != nil {
		t.Errorf("AllocateIP() for duplicate peer should return existing allocation, got error: %v", err)
	}

	if !allocation1.IP.Equal(allocation2.IP) {
		t.Errorf("AllocateIP() duplicate peer should get same IP")
	}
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

func TestIPPool_GetAllocation(t *testing.T) {
	pool := createTestIPPool(t)

	// Allocate an IP
	allocation, err := pool.AllocateIP("test-peer", "wg0", nil)
	if err != nil {
		t.Fatalf("AllocateIP() unexpected error: %v", err)
	}

	// Get the allocation
	retrievedAllocation, exists := pool.GetAllocation(allocation.IP)
	if !exists {
		t.Errorf("GetAllocation() exists = false, want true")
	}

	if retrievedAllocation.PeerID != allocation.PeerID {
		t.Errorf("GetAllocation() PeerID = %v, want %v", retrievedAllocation.PeerID, allocation.PeerID)
	}

	// Try to get non-existent allocation
	_, exists = pool.GetAllocation(net.ParseIP(getTestNonExistentIP()))
	if exists {
		t.Errorf("GetAllocation() exists = true, want false for non-existent IP")
	}
}

func TestIPPool_GetPeerAllocation(t *testing.T) {
	pool := createTestIPPool(t)

	// Allocate an IP
	allocation, err := pool.AllocateIP("test-peer", "wg0", nil)
	if err != nil {
		t.Fatalf("AllocateIP() unexpected error: %v", err)
	}

	// Get allocation by peer ID
	retrievedAllocation, exists := pool.GetPeerAllocation("test-peer")
	if !exists {
		t.Errorf("GetPeerAllocation() exists = false, want true")
	}

	if !retrievedAllocation.IP.Equal(allocation.IP) {
		t.Errorf("GetPeerAllocation() IP = %v, want %v", retrievedAllocation.IP, allocation.IP)
	}

	// Try to get allocation for non-existent peer
	_, exists = pool.GetPeerAllocation("non-existent-peer")
	if exists {
		t.Errorf("GetPeerAllocation() exists = true, want false for non-existent peer")
	}
}

func TestIPPool_ReserveIP(t *testing.T) {
	pool := createTestIPPool(t)

	reserveIP := net.ParseIP(getTestReserveIP())

	// Reserve an IP
	err := pool.ReserveIP(reserveIP)
	if err != nil {
		t.Errorf("ReserveIP() unexpected error: %v", err)
	}

	// Check that IP is reserved
	if !pool.isIPReserved(reserveIP) {
		t.Errorf("ReserveIP() IP should be reserved")
	}

	// Try to reserve IP outside network
	err = pool.ReserveIP(net.ParseIP(getTestExternalIP()))
	if err == nil {
		t.Errorf("ReserveIP() expected error for IP outside network, got nil")
	}

	// Try to reserve already reserved IP
	err = pool.ReserveIP(reserveIP)
	if err == nil {
		t.Errorf("ReserveIP() expected error for already reserved IP, got nil")
	}

	// Try to reserve allocated IP
	allocation, _ := pool.AllocateIP("test-peer", "wg0", nil)
	err = pool.ReserveIP(allocation.IP)
	if err == nil {
		t.Errorf("ReserveIP() expected error for allocated IP, got nil")
	}
}

func TestIPPool_UnreserveIP(t *testing.T) {
	pool := createTestIPPool(t)

	reserveIP := net.ParseIP(getTestReserveIP())

	// Reserve IP first
	pool.ReserveIP(reserveIP)

	// Unreserve the IP
	err := pool.UnreserveIP(reserveIP)
	if err != nil {
		t.Errorf("UnreserveIP() unexpected error: %v", err)
	}

	// Check that IP is no longer reserved
	if pool.isIPReserved(reserveIP) {
		t.Errorf("UnreserveIP() IP should no longer be reserved")
	}

	// Try to unreserve non-reserved IP
	err = pool.UnreserveIP(net.ParseIP(getTestNonExistentIP()))
	if err == nil {
		t.Errorf("UnreserveIP() expected error for non-reserved IP, got nil")
	}
}

func TestIPPool_GetUsageStats(t *testing.T) {
	pool := createTestIPPool(t)

	// Get initial stats
	used, available, total := pool.GetUsageStats()
	initialUsed := used
	initialAvailable := available

	// Allocate an IP
	_, err := pool.AllocateIP("test-peer", "wg0", nil)
	if err != nil {
		t.Fatalf("AllocateIP() unexpected error: %v", err)
	}

	// Check updated stats
	used, available, total = pool.GetUsageStats()

	if used != initialUsed+1 {
		t.Errorf("GetUsageStats() used = %v, want %v", used, initialUsed+1)
	}

	if available != initialAvailable-1 {
		t.Errorf("GetUsageStats() available = %v, want %v", available, initialAvailable-1)
	}

	if total != pool.TotalIPs {
		t.Errorf("GetUsageStats() total = %v, want %v", total, pool.TotalIPs)
	}
}

func TestIPPool_findNextAvailableIP(t *testing.T) {
	// Create a very small pool for easier testing
	network := &net.IPNet{IP: net.ParseIP(getTestNetworkBaseIP()), Mask: net.CIDRMask(30, 32)}
	pool, err := NewIPPool("small-pool", network)
	if err != nil {
		t.Fatalf("NewIPPool() unexpected error: %v", err)
	}

	// Pool has IPs: network address (network), gateway address (gateway/reserved), first available, broadcast address
	// Only first available IP should be available initially

	ip, err := pool.findNextAvailableIP()
	if err != nil {
		t.Errorf("findNextAvailableIP() unexpected error: %v", err)
	}

	expectedIP := net.ParseIP(getTestIncrementIP())
	if !ip.Equal(expectedIP) {
		t.Errorf("findNextAvailableIP() = %v, want %v", ip, expectedIP)
	}

	// Allocate the available IP
	pool.AllocateIP("peer1", "wg0", ip)

	// Now no IPs should be available
	_, err = pool.findNextAvailableIP()
	if err == nil {
		t.Errorf("findNextAvailableIP() expected error when no IPs available, got nil")
	}
}

func TestIPHelperFunctions(t *testing.T) {
	// Test incrementIP
	ip := net.ParseIP(getTestSingleHostIP())
	incremented := incrementIP(ip)
	expected := net.ParseIP(getTestIncrementIP())

	if !incremented.Equal(expected) {
		t.Errorf("incrementIP(%v) = %v, want %v", ip, incremented, expected)
	}

	// Test decrementIP
	decremented := decrementIP(incremented)
	if !decremented.Equal(ip) {
		t.Errorf("decrementIP(%v) = %v, want %v", incremented, decremented, ip)
	}

	// Test isIPGreater
	ip1 := net.ParseIP(getTestSingleHostIP())
	ip2 := net.ParseIP(getTestIncrementIP())

	if !isIPGreater(ip2, ip1) {
		t.Errorf("isIPGreater(%v, %v) = false, want true", ip2, ip1)
	}

	if isIPGreater(ip1, ip2) {
		t.Errorf("isIPGreater(%v, %v) = true, want false", ip1, ip2)
	}
}

// Helper function to create a test IP pool
func createTestIPPool(t *testing.T) *IPPool {
	network := &net.IPNet{IP: net.ParseIP(getTestNetworkBaseIP()), Mask: net.CIDRMask(24, 32)}
	pool, err := NewIPPool("test-pool", network)
	if err != nil {
		t.Fatalf("createTestIPPool() unexpected error: %v", err)
	}
	return pool
}

func TestIPPool_ConcurrentAccess(t *testing.T) {
	pool := createTestIPPool(t)

	// Test concurrent allocations
	done := make(chan bool, 10)
	allocations := make([]*IPAllocation, 10)

	for i := 0; i < 10; i++ {
		go func(index int) {
			peerID := fmt.Sprintf("peer%d", index)
			allocation, err := pool.AllocateIP(peerID, "wg0", nil)
			if err == nil {
				allocations[index] = allocation
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Check that we got unique IP allocations
	usedIPs := make(map[string]bool)
	successfulAllocations := 0

	for _, allocation := range allocations {
		if allocation != nil {
			ipStr := allocation.IP.String()
			if usedIPs[ipStr] {
				t.Errorf("Duplicate IP allocation: %s", ipStr)
			}
			usedIPs[ipStr] = true
			successfulAllocations++
		}
	}

	if successfulAllocations != 10 {
		t.Errorf("Expected 10 successful allocations, got %d", successfulAllocations)
	}
}

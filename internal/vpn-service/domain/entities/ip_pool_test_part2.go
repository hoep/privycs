package entities

import (
	"fmt"
	"net"
	"testing"
)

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
	_ = pool.ReserveIP(reserveIP)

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
	allocation, allocErr := pool.AllocateIP("peer1", "wg0", ip)
	if allocErr != nil {
		t.Errorf("AllocateIP() unexpected error: %v", allocErr)
	}
	t.Logf("Allocated IP: %v", allocation.IP)
	t.Logf("Pool state - TotalIPs: %d, UsedIPs: %d, AvailableIPs: %d", pool.TotalIPs, pool.UsedIPs, pool.AvailableIPs)
	t.Logf("Allocations: %v", pool.Allocations)
	t.Logf("Reserved IPs: %v", pool.ReservedIPs)

	// Now no IPs should be available
	nextIP, err := pool.findNextAvailableIP()
	if err == nil {
		t.Errorf("findNextAvailableIP() expected error when no IPs available, got nil. Returned IP: %v", nextIP)
		// Debug: check what IP was returned
		t.Logf("Unexpected available IP found: %v", nextIP)
		t.Logf("Is it allocated? %v", pool.isIPAllocated(nextIP))
		t.Logf("Is it reserved? %v", pool.isIPReserved(nextIP))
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

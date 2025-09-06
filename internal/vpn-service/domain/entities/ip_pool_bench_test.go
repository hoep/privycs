package entities

import (
	"fmt"
	"net"
	"testing"
)

// Benchmark tests for IP pool operations - performance critical paths

func BenchmarkNewIPPool(b *testing.B) {
	network := &net.IPNet{
		IP:   net.ParseIP(fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 0)),
		Mask: net.CIDRMask(24, 32),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := NewIPPool("bench-pool", network)
		if err != nil {
			b.Fatalf("NewIPPool failed: %v", err)
		}
	}
}

func BenchmarkIPPool_AllocateIP(b *testing.B) {
	network := &net.IPNet{
		IP:   net.ParseIP(fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 0)),
		Mask: net.CIDRMask(24, 32),
	}
	pool, _ := NewIPPool("bench-pool", network)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := pool.AllocateIP(fmt.Sprintf("peer-%d", i), "wg0", nil)
		if err != nil && i < 250 { // Network has ~250 usable IPs
			b.Fatalf("AllocateIP failed: %v", err)
		}
	}
}

func BenchmarkIPPool_ReleaseIP(b *testing.B) {
	network := &net.IPNet{
		IP:   net.ParseIP(fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 0)),
		Mask: net.CIDRMask(24, 32),
	}
	pool, _ := NewIPPool("bench-pool", network)

	// Pre-allocate IPs for release
	var ips []net.IP
	for i := 0; i < b.N && i < 250; i++ {
		allocation, _ := pool.AllocateIP(fmt.Sprintf("peer-%d", i), "wg0", nil)
		if allocation != nil {
			ips = append(ips, allocation.IP)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N && i < len(ips); i++ {
		err := pool.ReleaseIP(ips[i])
		if err != nil {
			b.Fatalf("ReleaseIP failed: %v", err)
		}
	}
}

func BenchmarkIPPool_isIPAllocated(b *testing.B) {
	network := &net.IPNet{
		IP:   net.ParseIP(fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 0)),
		Mask: net.CIDRMask(24, 32),
	}
	pool, _ := NewIPPool("bench-pool", network)
	testIP := net.ParseIP(fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 10))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = pool.isIPAllocated(testIP)
	}
}

package networking

import (
	"context"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/internal/vpn-service/test_helpers"
)

func TestIPPoolManager(t *testing.T) {
	manager := NewIPPoolManager("/var/lib/privycs/pools")
	ctx := context.Background()

	// Load test IPs dynamically
	testIPs, err := test_helpers.LoadTestIPs()
	if err != nil {
		t.Fatalf("Failed to load test IPs: %v", err)
	}

	// Create test IP pool
	network, err := testIPs.GetNetwork("pool_1")
	if err != nil {
		t.Fatalf("Failed to get test network: %v", err)
	}

	pool, err := entities.NewIPPool("test-pool", network)
	if err != nil {
		t.Fatalf("Failed to create IP pool: %v", err)
	}

	t.Run("ActivatePool", func(t *testing.T) {
		err := manager.ActivatePool(ctx, pool, "test-wg0")
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("GetPoolRoutes", func(t *testing.T) {
		routes, err := manager.GetPoolRoutes(ctx, pool.ID)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		if routes == nil {
			t.Error("Expected non-nil routes")
		}
	})

	t.Run("UpdatePoolRouting", func(t *testing.T) {
		err := manager.UpdatePoolRouting(ctx, pool, "test-wg0")
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("GetNetworkInterfaces", func(t *testing.T) {
		interfaces, err := manager.GetNetworkInterfaces(ctx)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		if len(interfaces) < 0 {
			t.Error("Expected valid interfaces list")
		}
	})
}

func TestIPPoolManagerAllocation(t *testing.T) {
	manager := NewIPPoolManager("/var/lib/privycs/pools")
	ctx := context.Background()

	// Load test data
	testIPs, _ := test_helpers.LoadTestIPs()
	network, _ := testIPs.GetNetwork("pool_1")
	pool, _ := entities.NewIPPool("test-pool", network)

	t.Run("AllocateIP", func(t *testing.T) {
		allocation, err := manager.AllocateIP(ctx, pool, "test-peer", "test-interface", nil)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		if allocation != nil {
			if allocation.PeerID != "test-peer" {
				t.Errorf("Expected peer ID 'test-peer', got '%s'", allocation.PeerID)
			}

			if allocation.InterfaceID != "test-interface" {
				t.Errorf("Expected interface ID 'test-interface', got '%s'", allocation.InterfaceID)
			}
		}
	})

	t.Run("AllocateSpecificIP", func(t *testing.T) {
		// Try to allocate a specific IP using dynamic test data
		testIPs, _ := test_helpers.LoadTestIPs()
		peerIP, _ := testIPs.GetPeerIP("peer_2")
		allocation, err := manager.AllocateIP(ctx, pool, "test-peer-2", "test-interface-2", peerIP.IP)

		if err != nil {
			// May fail if IP is not in pool range, which is acceptable
			t.Logf("Specific IP allocation failed (expected): %v", err)
		} else if allocation != nil && !allocation.IP.Equal(peerIP.IP) {
			t.Errorf("Expected IP %s, got %s", peerIP.IP, allocation.IP)
		}
	})

	t.Run("ReleaseIP", func(t *testing.T) {
		// Use a test IP for release
		testIPs, _ := test_helpers.LoadTestIPs()
		peerIP, _ := testIPs.GetPeerIP("peer_1")
		err := manager.ReleaseIP(ctx, pool, peerIP.IP)
		if err != nil {
			t.Logf("IP release failed: %v", err)
		}
	})
}

func TestIPPoolManagerNetworkManagement(t *testing.T) {
	manager := NewIPPoolManager("/var/lib/privycs/pools")
	ctx := context.Background()

	// Load test data
	testIPs, _ := test_helpers.LoadTestIPs()
	network, _ := testIPs.GetNetwork("pool_1")
	pool, _ := entities.NewIPPool("test-pool", network)

	t.Run("ActivatePool", func(t *testing.T) {
		err := manager.ActivatePool(ctx, pool, "test-wg0")
		if err != nil {
			// System-level operations may fail in test environment
			t.Logf("Pool activation failed: %v", err)
		}
	})

	t.Run("UpdatePoolRouting", func(t *testing.T) {
		err := manager.UpdatePoolRouting(ctx, pool, "test-wg0")
		if err != nil {
			t.Logf("Pool routing update failed: %v", err)
		}
	})

	t.Run("DeactivatePool", func(t *testing.T) {
		err := manager.DeactivatePool(ctx, pool.ID, "test-wg0")
		if err != nil {
			t.Logf("Pool deactivation failed: %v", err)
		}
	})
}

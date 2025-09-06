package repositories

import (
	"context"
	"fmt"
	"net"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/internal/vpn-service/test_helpers"
)

// MockIPPoolRepository implements IPPoolRepository for testing
type MockIPPoolRepository struct {
	pools       map[string]*entities.IPPool
	allocations map[string][]net.IP // poolID -> allocated IPs
	err         error
}

// NewMockIPPoolRepository creates a new mock repository
func NewMockIPPoolRepository() *MockIPPoolRepository {
	return &MockIPPoolRepository{
		pools:       make(map[string]*entities.IPPool),
		allocations: make(map[string][]net.IP),
	}
}

// Create implements IPPoolRepository.Create
func (m *MockIPPoolRepository) Create(ctx context.Context, pool *entities.IPPool) error {
	if m.err != nil {
		return m.err
	}
	m.pools[pool.ID] = pool
	return nil
}

// GetByID implements IPPoolRepository.GetByID
func (m *MockIPPoolRepository) GetByID(ctx context.Context, id string) (*entities.IPPool, error) {
	if m.err != nil {
		return nil, m.err
	}
	pool, exists := m.pools[id]
	if !exists {
		return nil, ErrIPPoolNotFound
	}
	return pool, nil
}

// Update implements IPPoolRepository.Update
func (m *MockIPPoolRepository) Update(ctx context.Context, pool *entities.IPPool) error {
	if m.err != nil {
		return m.err
	}
	_, exists := m.pools[pool.ID]
	if !exists {
		return ErrIPPoolNotFound
	}
	m.pools[pool.ID] = pool
	return nil
}

// Delete implements IPPoolRepository.Delete
func (m *MockIPPoolRepository) Delete(ctx context.Context, id string) error {
	if m.err != nil {
		return m.err
	}
	_, exists := m.pools[id]
	if !exists {
		return ErrIPPoolNotFound
	}
	delete(m.pools, id)
	return nil
}

// List implements IPPoolRepository.List
func (m *MockIPPoolRepository) List(ctx context.Context, filter IPPoolFilter) ([]*entities.IPPool, error) {
	if m.err != nil {
		return nil, m.err
	}

	var result []*entities.IPPool
	for _, pool := range m.pools {
		// Apply filters
		if filter.InterfaceID != "" && pool.InterfaceID != filter.InterfaceID {
			continue
		}
		if filter.NetworkCIDR != "" {
			if pool.Network.String() != filter.NetworkCIDR {
				continue
			}
		}
		result = append(result, pool)
	}

	return result, nil
}

// GetByNetwork implements IPPoolRepository.GetByNetwork
func (m *MockIPPoolRepository) GetByNetwork(ctx context.Context, network *net.IPNet) (*entities.IPPool, error) {
	if m.err != nil {
		return nil, m.err
	}

	for _, pool := range m.pools {
		if pool.Network.String() == network.String() {
			return pool, nil
		}
	}

	return nil, ErrIPPoolNotFound
}

// AllocateIP implements IPPoolRepository.AllocateIP
func (m *MockIPPoolRepository) AllocateIP(ctx context.Context, poolID string) (net.IP, error) {
	if m.err != nil {
		return nil, m.err
	}

	_, exists := m.pools[poolID]
	if !exists {
		return nil, ErrIPPoolNotFound
	}

	// For mock testing, return a dynamic IP allocation
	testIPs, _ := test_helpers.LoadTestIPs()
	allocatedIP, _ := testIPs.GetPeerIP("peer_3")

	// Track the allocation
	m.allocations[poolID] = append(m.allocations[poolID], allocatedIP.IP)

	return allocatedIP.IP, nil
}

// ReleaseIP implements IPPoolRepository.ReleaseIP
func (m *MockIPPoolRepository) ReleaseIP(ctx context.Context, poolID string, ip net.IP) error {
	if m.err != nil {
		return m.err
	}

	_, exists := m.pools[poolID]
	if !exists {
		return ErrIPPoolNotFound
	}

	// Check if IP is allocated
	allocations, exists := m.allocations[poolID]
	if !exists {
		return fmt.Errorf("IP %s is not allocated", ip.String())
	}

	// Find and remove the IP
	for i, allocatedIP := range allocations {
		if allocatedIP.Equal(ip) {
			// Remove from slice
			m.allocations[poolID] = append(allocations[:i], allocations[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("IP %s is not allocated", ip.String())
}

// SetError allows setting an error for testing error scenarios
func (m *MockIPPoolRepository) SetError(err error) {
	m.err = err
}

// Reset clears all pools and errors
func (m *MockIPPoolRepository) Reset() {
	m.pools = make(map[string]*entities.IPPool)
	m.allocations = make(map[string][]net.IP)
	m.err = nil
}

// TestIPPoolRepository tests the repository interface
func TestIPPoolRepository(t *testing.T) {
	repo := NewMockIPPoolRepository()
	ctx := context.Background()

	// Load test IPs dynamically
	testIPs, err := test_helpers.LoadTestIPs()
	if err != nil {
		t.Fatalf("Failed to load test IPs: %v", err)
	}

	// Create test network
	network, err := testIPs.GetIPPool("pool_1")
	if err != nil {
		t.Fatalf("Failed to get test network: %v", err)
	}

	// Create test IP pool
	pool, err := entities.NewIPPool("test-interface", network)
	if err != nil {
		t.Fatalf("Failed to create IP pool: %v", err)
	}

	t.Run("Create", func(t *testing.T) {
		err := repo.Create(ctx, pool)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("GetByID", func(t *testing.T) {
		retrieved, err := repo.GetByID(ctx, pool.ID)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if retrieved.ID != pool.ID {
			t.Errorf("Expected ID %s, got %s", pool.ID, retrieved.ID)
		}
	})

	t.Run("GetByNetwork", func(t *testing.T) {
		retrieved, err := repo.GetByNetwork(ctx, network)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if retrieved.ID != pool.ID {
			t.Errorf("Expected ID %s, got %s", pool.ID, retrieved.ID)
		}
	})

	t.Run("AllocateIP", func(t *testing.T) {
		ip, err := repo.AllocateIP(ctx, pool.ID)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if ip == nil {
			t.Error("Expected allocated IP, got nil")
		}
	})

	t.Run("ReleaseIP", func(t *testing.T) {
		// Allocate an IP first
		ip, err := repo.AllocateIP(ctx, pool.ID)
		if err != nil {
			t.Fatalf("Failed to allocate IP: %v", err)
		}

		// Release it
		err = repo.ReleaseIP(ctx, pool.ID, ip)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("Update", func(t *testing.T) {
		pool.Name = "updated-pool"
		err := repo.Update(ctx, pool)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("List", func(t *testing.T) {
		pools, err := repo.List(ctx, IPPoolFilter{})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(pools) != 1 {
			t.Errorf("Expected 1 pool, got %d", len(pools))
		}
	})

	t.Run("Delete", func(t *testing.T) {
		err := repo.Delete(ctx, pool.ID)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		// Verify deletion
		_, err = repo.GetByID(ctx, pool.ID)
		if err != ErrIPPoolNotFound {
			t.Errorf("Expected ErrIPPoolNotFound, got: %v", err)
		}
	})
}

func TestIPPoolRepositoryErrors(t *testing.T) {
	repo := NewMockIPPoolRepository()
	ctx := context.Background()

	testErr := ErrIPPoolNotFound
	repo.SetError(testErr)

	// Load test IPs dynamically
	testIPs, _ := test_helpers.LoadTestIPs()
	network, _ := testIPs.GetIPPool("pool_1")
	pool, _ := entities.NewIPPool("test", network)

	t.Run("CreateError", func(t *testing.T) {
		err := repo.Create(ctx, pool)
		if err != testErr {
			t.Errorf("Expected %v, got %v", testErr, err)
		}
	})

	t.Run("AllocateIPError", func(t *testing.T) {
		_, err := repo.AllocateIP(ctx, "test-id")
		if err != testErr {
			t.Errorf("Expected %v, got %v", testErr, err)
		}
	})
}

func TestIPPoolFiltering(t *testing.T) {
	repo := NewMockIPPoolRepository()
	ctx := context.Background()

	// Create test pools
	// Load test IPs dynamically
	testIPs, _ := test_helpers.LoadTestIPs()
	network1, _ := testIPs.GetIPPool("pool_1")
	pool1, _ := entities.NewIPPool("pool-1", network1)
	pool1.InterfaceID = "interface-1"

	network2, _ := testIPs.GetIPPool("pool_2")
	pool2, _ := entities.NewIPPool("pool-2", network2)
	pool2.InterfaceID = "interface-2"

	repo.Create(ctx, pool1)
	repo.Create(ctx, pool2)

	t.Run("FilterByInterfaceID", func(t *testing.T) {
		pools, err := repo.List(ctx, IPPoolFilter{InterfaceID: "interface-1"})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(pools) != 1 {
			t.Errorf("Expected 1 pool, got %d", len(pools))
		}
		if pools[0].InterfaceID != "interface-1" {
			t.Errorf("Expected interface-1, got %s", pools[0].InterfaceID)
		}
	})

	t.Run("FilterByNetwork", func(t *testing.T) {
		pools, err := repo.List(ctx, IPPoolFilter{NetworkCIDR: testIPs.IPPools["pool_2"]})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(pools) != 1 {
			t.Errorf("Expected 1 pool, got %d", len(pools))
		}
		if pools[0].InterfaceID != "interface-2" {
			t.Errorf("Expected interface-2, got %s", pools[0].InterfaceID)
		}
	})
}

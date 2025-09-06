package repositories

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/internal/vpn-service/test_helpers"
)

// MockPeerRepository implements PeerRepository for testing
type MockPeerRepository struct {
	peers map[string]*entities.Peer
	err   error
}

// NewMockPeerRepository creates a new mock repository
func NewMockPeerRepository() *MockPeerRepository {
	return &MockPeerRepository{
		peers: make(map[string]*entities.Peer),
	}
}

// Create implements PeerRepository.Create
func (m *MockPeerRepository) Create(ctx context.Context, peer *entities.Peer) error {
	if m.err != nil {
		return m.err
	}
	m.peers[peer.ID] = peer
	return nil
}

// GetByID implements PeerRepository.GetByID
func (m *MockPeerRepository) GetByID(ctx context.Context, id string) (*entities.Peer, error) {
	if m.err != nil {
		return nil, m.err
	}
	peer, exists := m.peers[id]
	if !exists {
		return nil, ErrPeerNotFound
	}
	return peer, nil
}

// GetByPublicKey implements PeerRepository.GetByPublicKey
func (m *MockPeerRepository) GetByPublicKey(ctx context.Context, publicKey string) (*entities.Peer, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, peer := range m.peers {
		if peer.PublicKey == publicKey {
			return peer, nil
		}
	}
	return nil, ErrPeerNotFound
}

// Update implements PeerRepository.Update
func (m *MockPeerRepository) Update(ctx context.Context, peer *entities.Peer) error {
	if m.err != nil {
		return m.err
	}
	_, exists := m.peers[peer.ID]
	if !exists {
		return ErrPeerNotFound
	}
	m.peers[peer.ID] = peer
	return nil
}

// Delete implements PeerRepository.Delete
func (m *MockPeerRepository) Delete(ctx context.Context, id string) error {
	if m.err != nil {
		return m.err
	}
	_, exists := m.peers[id]
	if !exists {
		return ErrPeerNotFound
	}
	delete(m.peers, id)
	return nil
}

// List implements PeerRepository.List
func (m *MockPeerRepository) List(ctx context.Context, filter PeerFilter) ([]*entities.Peer, error) {
	if m.err != nil {
		return nil, m.err
	}

	var result []*entities.Peer
	for _, peer := range m.peers {
		// Apply filters
		if filter.InterfaceID != "" && peer.InterfaceID != filter.InterfaceID {
			continue
		}
		if filter.Status != "" && peer.Status != filter.Status {
			continue
		}
		if !filter.LastHandshakeAfter.IsZero() && peer.LastHandshake.Before(filter.LastHandshakeAfter) {
			continue
		}
		result = append(result, peer)
	}

	return result, nil
}

// BulkCreate implements PeerRepository.BulkCreate
func (m *MockPeerRepository) BulkCreate(ctx context.Context, peers []*entities.Peer) error {
	if m.err != nil {
		return m.err
	}
	for _, peer := range peers {
		m.peers[peer.ID] = peer
	}
	return nil
}

// BulkUpdate implements PeerRepository.BulkUpdate
func (m *MockPeerRepository) BulkUpdate(ctx context.Context, peers []*entities.Peer) error {
	if m.err != nil {
		return m.err
	}
	for _, peer := range peers {
		if _, exists := m.peers[peer.ID]; !exists {
			return ErrPeerNotFound
		}
		m.peers[peer.ID] = peer
	}
	return nil
}

// BulkDelete implements PeerRepository.BulkDelete
func (m *MockPeerRepository) BulkDelete(ctx context.Context, ids []string) error {
	if m.err != nil {
		return m.err
	}
	for _, id := range ids {
		if _, exists := m.peers[id]; !exists {
			return ErrPeerNotFound
		}
		delete(m.peers, id)
	}
	return nil
}

// GetActiveConnections implements PeerRepository.GetActiveConnections
func (m *MockPeerRepository) GetActiveConnections(ctx context.Context, interfaceID string) ([]*entities.Peer, error) {
	if m.err != nil {
		return nil, m.err
	}

	var result []*entities.Peer
	for _, peer := range m.peers {
		if peer.InterfaceID == interfaceID && peer.Status == entities.PeerStatusActive {
			result = append(result, peer)
		}
	}

	return result, nil
}

// UpdateConnectionStats implements PeerRepository.UpdateConnectionStats
func (m *MockPeerRepository) UpdateConnectionStats(ctx context.Context, id string, stats *PeerConnectionStats) error {
	if m.err != nil {
		return m.err
	}

	peer, exists := m.peers[id]
	if !exists {
		return ErrPeerNotFound
	}

	peer.TransferRX = stats.TransferRX
	peer.TransferTX = stats.TransferTX
	peer.LastHandshake = stats.LastHandshake
	peer.LatestActivityTime = stats.LatestActivityTime

	return nil
}

// SetError allows setting an error for testing error scenarios
func (m *MockPeerRepository) SetError(err error) {
	m.err = err
}

// Reset clears all peers and errors
func (m *MockPeerRepository) Reset() {
	m.peers = make(map[string]*entities.Peer)
	m.err = nil
}

// TestPeerRepository tests the repository interface
func TestPeerRepository(t *testing.T) {
	repo := NewMockPeerRepository()
	ctx := context.Background()

	// Load test IPs dynamically
	testIPs, err := test_helpers.LoadTestIPs()
	if err != nil {
		t.Fatalf("Failed to load test IPs: %v", err)
	}

	// Create test allowed IPs
	ipnet, err := testIPs.GetPeerIP("peer_3")
	if err != nil {
		t.Fatalf("Failed to get peer IP: %v", err)
	}
	allowedIPs := []net.IPNet{*ipnet}

	// Create test peer with dynamic key
	testKey, _ := testIPs.GetKey("peer_key_1")
	peer, err := entities.NewPeer("test-interface", "Test Peer", testKey, allowedIPs)
	if err != nil {
		t.Fatalf("Failed to create peer: %v", err)
	}

	t.Run("Create", func(t *testing.T) {
		err := repo.Create(ctx, peer)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("GetByID", func(t *testing.T) {
		retrieved, err := repo.GetByID(ctx, peer.ID)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if retrieved.ID != peer.ID {
			t.Errorf("Expected ID %s, got %s", peer.ID, retrieved.ID)
		}
	})

	t.Run("GetByPublicKey", func(t *testing.T) {
		retrieved, err := repo.GetByPublicKey(ctx, peer.PublicKey)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if retrieved.ID != peer.ID {
			t.Errorf("Expected ID %s, got %s", peer.ID, retrieved.ID)
		}
	})

	t.Run("Update", func(t *testing.T) {
		peer.Name = "Updated Peer"
		peer.Status = entities.PeerStatusActive
		err := repo.Update(ctx, peer)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("UpdateConnectionStats", func(t *testing.T) {
		stats := &PeerConnectionStats{
			TransferRX:         1024,
			TransferTX:         2048,
			LastHandshake:      time.Now(),
			LatestActivityTime: time.Now(),
		}
		err := repo.UpdateConnectionStats(ctx, peer.ID, stats)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("GetActiveConnections", func(t *testing.T) {
		peers, err := repo.GetActiveConnections(ctx, "test-interface")
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(peers) != 1 {
			t.Errorf("Expected 1 active peer, got %d", len(peers))
		}
	})

	t.Run("List", func(t *testing.T) {
		peers, err := repo.List(ctx, PeerFilter{})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(peers) != 1 {
			t.Errorf("Expected 1 peer, got %d", len(peers))
		}
	})

	t.Run("Delete", func(t *testing.T) {
		err := repo.Delete(ctx, peer.ID)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		// Verify deletion
		_, err = repo.GetByID(ctx, peer.ID)
		if err != ErrPeerNotFound {
			t.Errorf("Expected ErrPeerNotFound, got: %v", err)
		}
	})
}

func TestPeerRepositoryBulkOperations(t *testing.T) {
	repo := NewMockPeerRepository()
	ctx := context.Background()

	// Create test peers
	// Load test IPs dynamically
	testIPs, _ := test_helpers.LoadTestIPs()
	ipnet1, _ := testIPs.GetPeerIP("peer_3")
	ipnet2, _ := testIPs.GetPeerIP("peer_4")

	key1, _ := testIPs.GetKey("peer_key_1")
	key2, _ := testIPs.GetKey("peer_key_2")

	peer1, _ := entities.NewPeer("test-interface", "Peer 1", key1, []net.IPNet{*ipnet1})
	peer2, _ := entities.NewPeer("test-interface", "Peer 2", key2, []net.IPNet{*ipnet2})

	peers := []*entities.Peer{peer1, peer2}

	t.Run("BulkCreate", func(t *testing.T) {
		err := repo.BulkCreate(ctx, peers)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		// Verify creation
		list, err := repo.List(ctx, PeerFilter{})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(list) != 2 {
			t.Errorf("Expected 2 peers, got %d", len(list))
		}
	})

	t.Run("BulkUpdate", func(t *testing.T) {
		peer1.Name = "Updated Peer 1"
		peer2.Name = "Updated Peer 2"

		err := repo.BulkUpdate(ctx, peers)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("BulkDelete", func(t *testing.T) {
		ids := []string{peer1.ID, peer2.ID}
		err := repo.BulkDelete(ctx, ids)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		// Verify deletion
		list, err := repo.List(ctx, PeerFilter{})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(list) != 0 {
			t.Errorf("Expected 0 peers, got %d", len(list))
		}
	})
}

func TestPeerRepositoryFiltering(t *testing.T) {
	repo := NewMockPeerRepository()
	ctx := context.Background()

	// Create test peers
	// Load test IPs dynamically
	testIPs, _ := test_helpers.LoadTestIPs()
	ipnet1, _ := testIPs.GetPeerIP("peer_3")
	ipnet2, _ := testIPs.GetPeerIP("peer_5")

	key1, _ := testIPs.GetKey("peer_key_1")
	key2, _ := testIPs.GetKey("peer_key_2")

	peer1, _ := entities.NewPeer("interface-1", "Peer 1", key1, []net.IPNet{*ipnet1})
	peer2, _ := entities.NewPeer("interface-2", "Peer 2", key2, []net.IPNet{*ipnet2})

	peer1.Status = entities.PeerStatusActive
	peer2.Status = entities.PeerStatusInactive
	peer1.LastHandshake = time.Now()
	peer2.LastHandshake = time.Now().Add(-time.Hour)

	repo.Create(ctx, peer1)
	repo.Create(ctx, peer2)

	t.Run("FilterByInterface", func(t *testing.T) {
		peers, err := repo.List(ctx, PeerFilter{InterfaceID: "interface-1"})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(peers) != 1 {
			t.Errorf("Expected 1 peer, got %d", len(peers))
		}
		if peers[0].InterfaceID != "interface-1" {
			t.Errorf("Expected interface-1, got %s", peers[0].InterfaceID)
		}
	})

	t.Run("FilterByStatus", func(t *testing.T) {
		peers, err := repo.List(ctx, PeerFilter{Status: entities.PeerStatusActive})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(peers) != 1 {
			t.Errorf("Expected 1 active peer, got %d", len(peers))
		}
		if peers[0].Status != entities.PeerStatusActive {
			t.Errorf("Expected active status, got %s", peers[0].Status)
		}
	})

	t.Run("FilterByLastHandshake", func(t *testing.T) {
		cutoff := time.Now().Add(-30 * time.Minute)
		peers, err := repo.List(ctx, PeerFilter{LastHandshakeAfter: cutoff})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(peers) != 1 {
			t.Errorf("Expected 1 recent peer, got %d", len(peers))
		}
	})
}

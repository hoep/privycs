package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/internal/vpn-service/test_helpers"
)

// MockVPNInterfaceRepository implements VPNInterfaceRepository for testing
type MockVPNInterfaceRepository struct {
	interfaces map[string]*entities.VPNInterface
	err        error
}

// NewMockVPNInterfaceRepository creates a new mock repository
func NewMockVPNInterfaceRepository() *MockVPNInterfaceRepository {
	return &MockVPNInterfaceRepository{
		interfaces: make(map[string]*entities.VPNInterface),
	}
}

// Create implements VPNInterfaceRepository.Create
func (m *MockVPNInterfaceRepository) Create(ctx context.Context, iface *entities.VPNInterface) error {
	if m.err != nil {
		return m.err
	}
	m.interfaces[iface.ID] = iface
	return nil
}

// GetByID implements VPNInterfaceRepository.GetByID
func (m *MockVPNInterfaceRepository) GetByID(ctx context.Context, id string) (*entities.VPNInterface, error) {
	if m.err != nil {
		return nil, m.err
	}
	iface, exists := m.interfaces[id]
	if !exists {
		return nil, ErrVPNInterfaceNotFound
	}
	return iface, nil
}

// GetByName implements VPNInterfaceRepository.GetByName
func (m *MockVPNInterfaceRepository) GetByName(ctx context.Context, name string) (*entities.VPNInterface, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, iface := range m.interfaces {
		if iface.Name == name {
			return iface, nil
		}
	}
	return nil, ErrVPNInterfaceNotFound
}

// Update implements VPNInterfaceRepository.Update
func (m *MockVPNInterfaceRepository) Update(ctx context.Context, iface *entities.VPNInterface) error {
	if m.err != nil {
		return m.err
	}
	_, exists := m.interfaces[iface.ID]
	if !exists {
		return ErrVPNInterfaceNotFound
	}
	m.interfaces[iface.ID] = iface
	return nil
}

// Delete implements VPNInterfaceRepository.Delete
func (m *MockVPNInterfaceRepository) Delete(ctx context.Context, id string) error {
	if m.err != nil {
		return m.err
	}
	_, exists := m.interfaces[id]
	if !exists {
		return ErrVPNInterfaceNotFound
	}
	delete(m.interfaces, id)
	return nil
}

// List implements VPNInterfaceRepository.List
func (m *MockVPNInterfaceRepository) List(ctx context.Context, filter VPNInterfaceFilter) ([]*entities.VPNInterface, error) {
	if m.err != nil {
		return nil, m.err
	}

	var result []*entities.VPNInterface
	for _, iface := range m.interfaces {
		// Apply filters
		if filter.Type != "" && iface.Type != filter.Type {
			continue
		}
		if filter.Status != "" && iface.Status != filter.Status {
			continue
		}
		if filter.ListenPort != 0 && iface.Config.ListenPort != filter.ListenPort {
			continue
		}
		result = append(result, iface)
	}

	return result, nil
}

// GetActiveInterfaces implements VPNInterfaceRepository.GetActiveInterfaces
func (m *MockVPNInterfaceRepository) GetActiveInterfaces(ctx context.Context) ([]*entities.VPNInterface, error) {
	if m.err != nil {
		return nil, m.err
	}

	var result []*entities.VPNInterface
	for _, iface := range m.interfaces {
		if iface.Status == entities.InterfaceStatusUp {
			result = append(result, iface)
		}
	}

	return result, nil
}

// UpdateStatus implements VPNInterfaceRepository.UpdateStatus
func (m *MockVPNInterfaceRepository) UpdateStatus(ctx context.Context, id string, status entities.InterfaceStatus) error {
	if m.err != nil {
		return m.err
	}

	iface, exists := m.interfaces[id]
	if !exists {
		return ErrVPNInterfaceNotFound
	}

	iface.Status = status
	iface.UpdatedAt = time.Now()
	if status == entities.InterfaceStatusUp {
		iface.LastStarted = time.Now()
	}

	return nil
}

// UpdateStatistics implements VPNInterfaceRepository.UpdateStatistics
func (m *MockVPNInterfaceRepository) UpdateStatistics(ctx context.Context, id string, stats *InterfaceStatistics) error {
	if m.err != nil {
		return m.err
	}

	iface, exists := m.interfaces[id]
	if !exists {
		return ErrVPNInterfaceNotFound
	}

	iface.Statistics.BytesReceived = stats.BytesReceived
	iface.Statistics.BytesTransmitted = stats.BytesSent
	iface.Statistics.PacketsReceived = stats.PacketsReceived
	iface.Statistics.PacketsTransmitted = stats.PacketsSent
	iface.Statistics.PeersConnected = stats.ActiveConnections

	return nil
}

// SetError allows setting an error for testing error scenarios
func (m *MockVPNInterfaceRepository) SetError(err error) {
	m.err = err
}

// Reset clears all interfaces and errors
func (m *MockVPNInterfaceRepository) Reset() {
	m.interfaces = make(map[string]*entities.VPNInterface)
	m.err = nil
}

// TestVPNInterfaceRepository tests the repository interface
func TestVPNInterfaceRepository(t *testing.T) {
	repo := NewMockVPNInterfaceRepository()
	ctx := context.Background()

	// Load test IPs dynamically
	testIPs, err := test_helpers.LoadTestIPs()
	if err != nil {
		t.Fatalf("Failed to load test IPs: %v", err)
	}

	// Create test network
	_, err = testIPs.GetNetwork("wg_interface_1")
	if err != nil {
		t.Fatalf("Failed to get network: %v", err)
	}

	// Create test VPN interface
	config := entities.InterfaceConfig{
		Address:    []string{"10.8.0.1/24"},
		ListenPort: 51820,
		MTU:        1420,
	}
	iface, err := entities.NewVPNInterface(
		"test-wg0",
		entities.VPNTypeWireGuard,
		entities.InterfaceRoleServer,
		entities.InterfaceModeServer,
		config,
		"", // externalInterface - empty for test
	)
	if err != nil {
		t.Fatalf("Failed to create VPN interface: %v", err)
	}

	t.Run("Create", func(t *testing.T) {
		err := repo.Create(ctx, iface)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("GetByID", func(t *testing.T) {
		retrieved, err := repo.GetByID(ctx, iface.ID)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if retrieved.ID != iface.ID {
			t.Errorf("Expected ID %s, got %s", iface.ID, retrieved.ID)
		}
	})

	t.Run("GetByName", func(t *testing.T) {
		retrieved, err := repo.GetByName(ctx, iface.Name)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if retrieved.ID != iface.ID {
			t.Errorf("Expected ID %s, got %s", iface.ID, retrieved.ID)
		}
	})

	t.Run("Update", func(t *testing.T) {
		iface.Config.MTU = 1420
		err := repo.Update(ctx, iface)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("UpdateStatus", func(t *testing.T) {
		err := repo.UpdateStatus(ctx, iface.ID, entities.InterfaceStatusUp)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		// Verify status update
		retrieved, err := repo.GetByID(ctx, iface.ID)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if retrieved.Status != entities.InterfaceStatusUp {
			t.Errorf("Expected status up, got %s", retrieved.Status)
		}
	})

	t.Run("UpdateStatistics", func(t *testing.T) {
		stats := &InterfaceStatistics{
			BytesReceived:     1024,
			BytesSent:         2048,
			PacketsReceived:   10,
			PacketsSent:       20,
			ActiveConnections: 5,
			LastUpdated:       time.Now(),
		}
		err := repo.UpdateStatistics(ctx, iface.ID, stats)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("GetActiveInterfaces", func(t *testing.T) {
		interfaces, err := repo.GetActiveInterfaces(ctx)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(interfaces) != 1 {
			t.Errorf("Expected 1 active interface, got %d", len(interfaces))
		}
	})

	t.Run("List", func(t *testing.T) {
		interfaces, err := repo.List(ctx, VPNInterfaceFilter{})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(interfaces) != 1 {
			t.Errorf("Expected 1 interface, got %d", len(interfaces))
		}
	})

	t.Run("Delete", func(t *testing.T) {
		err := repo.Delete(ctx, iface.ID)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		// Verify deletion
		_, err = repo.GetByID(ctx, iface.ID)
		if err != ErrVPNInterfaceNotFound {
			t.Errorf("Expected ErrVPNInterfaceNotFound, got: %v", err)
		}
	})
}

func TestVPNInterfaceRepositoryFiltering(t *testing.T) {
	repo := NewMockVPNInterfaceRepository()
	ctx := context.Background()

	// Load test IPs dynamically
	testIPs, _ := test_helpers.LoadTestIPs()

	// Create test networks
	_, _ = testIPs.GetNetwork("wg_interface_2")
	_, _ = testIPs.GetNetwork("ovpn_interface_1")

	// Create test interfaces
	wgConfig := entities.InterfaceConfig{
		Address:    []string{"10.8.1.1/24"},
		ListenPort: 51820,
		MTU:        1420,
	}
	wgInterface, _ := entities.NewVPNInterface(
		"wg0",
		entities.VPNTypeWireGuard,
		entities.InterfaceRoleServer,
		entities.InterfaceModeServer,
		wgConfig,
		"",
	)

	ovpnConfig := entities.InterfaceConfig{
		Address:    []string{"10.9.0.1/24"},
		ListenPort: 1194,
		MTU:        1500,
	}
	ovpnInterface, _ := entities.NewVPNInterface(
		"ovpn0",
		entities.VPNTypeOpenVPN,
		entities.InterfaceRoleServer,
		entities.InterfaceModeServer,
		ovpnConfig,
		"",
	)

	wgInterface.Status = entities.InterfaceStatusUp
	ovpnInterface.Status = entities.InterfaceStatusDown

	repo.Create(ctx, wgInterface)
	repo.Create(ctx, ovpnInterface)

	t.Run("FilterByType", func(t *testing.T) {
		interfaces, err := repo.List(ctx, VPNInterfaceFilter{Type: entities.VPNTypeWireGuard})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(interfaces) != 1 {
			t.Errorf("Expected 1 WireGuard interface, got %d", len(interfaces))
		}
		if interfaces[0].Type != entities.VPNTypeWireGuard {
			t.Errorf("Expected WireGuard type, got %s", interfaces[0].Type)
		}
	})

	t.Run("FilterByStatus", func(t *testing.T) {
		interfaces, err := repo.List(ctx, VPNInterfaceFilter{Status: entities.InterfaceStatusUp})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(interfaces) != 1 {
			t.Errorf("Expected 1 up interface, got %d", len(interfaces))
		}
		if interfaces[0].Status != entities.InterfaceStatusUp {
			t.Errorf("Expected up status, got %s", interfaces[0].Status)
		}
	})

	t.Run("FilterByPort", func(t *testing.T) {
		interfaces, err := repo.List(ctx, VPNInterfaceFilter{ListenPort: 51820})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(interfaces) != 1 {
			t.Errorf("Expected 1 interface on port 51820, got %d", len(interfaces))
		}
		if interfaces[0].Config.ListenPort != 51820 {
			t.Errorf("Expected port 51820, got %d", interfaces[0].Config.ListenPort)
		}
	})

	t.Run("FilterCombined", func(t *testing.T) {
		filter := VPNInterfaceFilter{
			Type:   entities.VPNTypeWireGuard,
			Status: entities.InterfaceStatusUp,
		}
		interfaces, err := repo.List(ctx, filter)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(interfaces) != 1 {
			t.Errorf("Expected 1 matching interface, got %d", len(interfaces))
		}
	})
}

func TestVPNInterfaceRepositoryErrors(t *testing.T) {
	repo := NewMockVPNInterfaceRepository()
	ctx := context.Background()

	testErr := ErrVPNInterfaceNotFound
	repo.SetError(testErr)

	// Load test IPs dynamically
	testIPs, _ := test_helpers.LoadTestIPs()
	_, _ = testIPs.GetNetwork("wg_interface_1")
	config := entities.InterfaceConfig{
		Address:    []string{"10.8.0.1/24"},
		ListenPort: 51820,
		MTU:        1420,
	}
	iface, _ := entities.NewVPNInterface(
		"test",
		entities.VPNTypeWireGuard,
		entities.InterfaceRoleServer,
		entities.InterfaceModeServer,
		config,
		"",
	)

	t.Run("CreateError", func(t *testing.T) {
		err := repo.Create(ctx, iface)
		if err != testErr {
			t.Errorf("Expected %v, got %v", testErr, err)
		}
	})

	t.Run("GetByIDError", func(t *testing.T) {
		_, err := repo.GetByID(ctx, "test-id")
		if err != testErr {
			t.Errorf("Expected %v, got %v", testErr, err)
		}
	})

	t.Run("UpdateStatusError", func(t *testing.T) {
		err := repo.UpdateStatus(ctx, "test-id", entities.InterfaceStatusUp)
		if err != testErr {
			t.Errorf("Expected %v, got %v", testErr, err)
		}
	})
}

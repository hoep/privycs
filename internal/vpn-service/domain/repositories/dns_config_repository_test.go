package repositories

import (
	"context"
	"net"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// MockDNSConfigRepository implements DNSConfigRepository for testing
type MockDNSConfigRepository struct {
	configs map[string]*entities.DNSConfig
	err     error
}

// NewMockDNSConfigRepository creates a new mock repository
func NewMockDNSConfigRepository() *MockDNSConfigRepository {
	return &MockDNSConfigRepository{
		configs: make(map[string]*entities.DNSConfig),
	}
}

// Create implements DNSConfigRepository.Create
func (m *MockDNSConfigRepository) Create(ctx context.Context, config *entities.DNSConfig) error {
	if m.err != nil {
		return m.err
	}
	m.configs[config.ID] = config
	return nil
}

// GetByID implements DNSConfigRepository.GetByID
func (m *MockDNSConfigRepository) GetByID(ctx context.Context, id string) (*entities.DNSConfig, error) {
	if m.err != nil {
		return nil, m.err
	}
	config, exists := m.configs[id]
	if !exists {
		return nil, ErrDNSConfigNotFound
	}
	return config, nil
}

// Update implements DNSConfigRepository.Update
func (m *MockDNSConfigRepository) Update(ctx context.Context, config *entities.DNSConfig) error {
	if m.err != nil {
		return m.err
	}
	_, exists := m.configs[config.ID]
	if !exists {
		return ErrDNSConfigNotFound
	}
	m.configs[config.ID] = config
	return nil
}

// Delete implements DNSConfigRepository.Delete
func (m *MockDNSConfigRepository) Delete(ctx context.Context, id string) error {
	if m.err != nil {
		return m.err
	}
	_, exists := m.configs[id]
	if !exists {
		return ErrDNSConfigNotFound
	}
	delete(m.configs, id)
	return nil
}

// List implements DNSConfigRepository.List
func (m *MockDNSConfigRepository) List(ctx context.Context, filter DNSConfigFilter) ([]*entities.DNSConfig, error) {
	if m.err != nil {
		return nil, m.err
	}

	var result []*entities.DNSConfig
	for _, config := range m.configs {
		// Apply filters
		if filter.Provider != "" && config.Provider != filter.Provider {
			continue
		}
		if filter.InterfaceID != "" && config.InterfaceID != filter.InterfaceID {
			continue
		}
		result = append(result, config)
	}

	return result, nil
}

// SetError allows setting an error for testing error scenarios
func (m *MockDNSConfigRepository) SetError(err error) {
	m.err = err
}

// Reset clears all configs and errors
func (m *MockDNSConfigRepository) Reset() {
	m.configs = make(map[string]*entities.DNSConfig)
	m.err = nil
}

// TestDNSConfigRepository tests the repository interface
func TestDNSConfigRepository(t *testing.T) {
	repo := NewMockDNSConfigRepository()
	ctx := context.Background()

	// Create test DNS config
	config, err := entities.NewDNSConfig("test-interface", entities.DNSProviderCloudflare)
	if err != nil {
		t.Fatalf("Failed to create DNS config: %v", err)
	}

	// Set DNS servers
	config.Servers = []net.IP{net.ParseIP("1.1.1.1"), net.ParseIP("1.0.0.1")}

	t.Run("Create", func(t *testing.T) {
		err := repo.Create(ctx, config)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("GetByID", func(t *testing.T) {
		retrieved, err := repo.GetByID(ctx, config.ID)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if retrieved.ID != config.ID {
			t.Errorf("Expected ID %s, got %s", config.ID, retrieved.ID)
		}
	})

	t.Run("Update", func(t *testing.T) {
		config.Servers = []net.IP{net.ParseIP("8.8.8.8"), net.ParseIP("8.8.4.4")}
		err := repo.Update(ctx, config)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
	})

	t.Run("List", func(t *testing.T) {
		configs, err := repo.List(ctx, DNSConfigFilter{})
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if len(configs) != 1 {
			t.Errorf("Expected 1 config, got %d", len(configs))
		}
	})

	t.Run("Delete", func(t *testing.T) {
		err := repo.Delete(ctx, config.ID)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		// Verify deletion
		_, err = repo.GetByID(ctx, config.ID)
		if err != ErrDNSConfigNotFound {
			t.Errorf("Expected ErrDNSConfigNotFound, got: %v", err)
		}
	})
}

func TestDNSConfigRepositoryErrors(t *testing.T) {
	repo := NewMockDNSConfigRepository()
	ctx := context.Background()

	testErr := ErrDNSConfigNotFound
	repo.SetError(testErr)

	config, _ := entities.NewDNSConfig("test", entities.DNSProviderCloudflare)
	config.Servers = []net.IP{net.ParseIP("1.1.1.1")}

	t.Run("CreateError", func(t *testing.T) {
		err := repo.Create(ctx, config)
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
}

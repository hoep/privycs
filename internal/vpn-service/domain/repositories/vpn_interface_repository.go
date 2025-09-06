package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// Repository error definitions
var (
	ErrVPNInterfaceNotFound = errors.New("VPN interface not found")
	ErrVPNInterfaceExists   = errors.New("VPN interface already exists")
)

// VPNInterfaceRepository defines the interface for VPN interface persistence
type VPNInterfaceRepository interface {
	// Create creates a new VPN interface
	Create(ctx context.Context, iface *entities.VPNInterface) error

	// Update updates an existing VPN interface
	Update(ctx context.Context, iface *entities.VPNInterface) error

	// Delete deletes a VPN interface
	Delete(ctx context.Context, id string) error

	// GetByID retrieves a VPN interface by its ID
	GetByID(ctx context.Context, id string) (*entities.VPNInterface, error)

	// GetByName retrieves a VPN interface by its name
	GetByName(ctx context.Context, name string) (*entities.VPNInterface, error)

	// GetAll retrieves all VPN interfaces
	GetAll(ctx context.Context) ([]*entities.VPNInterface, error)

	// GetByType retrieves all VPN interfaces of a specific type
	GetByType(ctx context.Context, vpnType entities.VPNInterfaceType) ([]*entities.VPNInterface, error)

	// GetByStatus retrieves all VPN interfaces with a specific status
	GetByStatus(ctx context.Context, status entities.InterfaceStatus) ([]*entities.VPNInterface, error)

	// UpdateStatistics updates the statistics for an interface
	UpdateStatistics(ctx context.Context, id string, stats entities.InterfaceStats) error

	// UpdateStatus updates the status of an interface
	UpdateStatus(ctx context.Context, id string, status entities.InterfaceStatus, errorMsg string) error

	// GetActiveInterfaces retrieves all active (up) interfaces
	GetActiveInterfaces(ctx context.Context) ([]*entities.VPNInterface, error)

	// GetInterfacesWithErrors retrieves all interfaces in error state
	GetInterfacesWithErrors(ctx context.Context) ([]*entities.VPNInterface, error)

	// CountByType counts interfaces by type
	CountByType(ctx context.Context) (map[entities.VPNInterfaceType]int, error)

	// GetRecentlyCreated retrieves interfaces created in the last duration
	GetRecentlyCreated(ctx context.Context, since time.Duration) ([]*entities.VPNInterface, error)

	// Exists checks if an interface with the given ID exists
	Exists(ctx context.Context, id string) (bool, error)

	// NameExists checks if an interface with the given name exists
	NameExists(ctx context.Context, name string) (bool, error)

	// GetByListenPort retrieves interface using a specific listen port
	GetByListenPort(ctx context.Context, port int) (*entities.VPNInterface, error)

	// Transaction support for atomic operations
	BeginTransaction(ctx context.Context) (Transaction, error)
}

// Transaction defines transaction operations
type Transaction interface {
	Commit() error
	Rollback() error
}

// VPNInterfaceFilter represents filter criteria for VPN interface queries
type VPNInterfaceFilter struct {
	Type              entities.VPNInterfaceType `json:"type,omitempty"`
	Status            entities.InterfaceStatus  `json:"status,omitempty"`
	NameContains      string                    `json:"name_contains,omitempty"`
	ListenPort        int                       `json:"listen_port,omitempty"`
	MinPort           *int                      `json:"min_port,omitempty"`
	MaxPort           *int                      `json:"max_port,omitempty"`
	HasPublicKey      *bool                     `json:"has_public_key,omitempty"`
	HasDNS            *bool                     `json:"has_dns,omitempty"`
	NetworkContains   string                    `json:"network_contains,omitempty"`
	CreatedAfter      *time.Time                `json:"created_after,omitempty"`
	CreatedBefore     *time.Time                `json:"created_before,omitempty"`
	UpdatedAfter      *time.Time                `json:"updated_after,omitempty"`
	UpdatedBefore     *time.Time                `json:"updated_before,omitempty"`
	LastStartedAfter  *time.Time                `json:"last_started_after,omitempty"`
	LastStartedBefore *time.Time                `json:"last_started_before,omitempty"`
	HasError          *bool                     `json:"has_error,omitempty"`
}

// InterfaceStatistics represents interface statistics for updates
type InterfaceStatistics struct {
	BytesReceived     uint64    `json:"bytes_received"`
	BytesSent         uint64    `json:"bytes_sent"`
	PacketsReceived   uint64    `json:"packets_received"`
	PacketsSent       uint64    `json:"packets_sent"`
	ActiveConnections int       `json:"active_connections"`
	LastUpdated       time.Time `json:"last_updated"`
}

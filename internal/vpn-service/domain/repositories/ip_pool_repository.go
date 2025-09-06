package repositories

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// Repository error definitions
var (
	ErrIPPoolNotFound = errors.New("IP pool not found")
	ErrIPPoolExists   = errors.New("IP pool already exists")
)

// IPPoolRepository defines the interface for IP pool persistence
type IPPoolRepository interface {
	// Create creates a new IP pool
	Create(ctx context.Context, pool *entities.IPPool) error

	// Update updates an existing IP pool
	Update(ctx context.Context, pool *entities.IPPool) error

	// Delete deletes an IP pool
	Delete(ctx context.Context, id string) error

	// GetByID retrieves an IP pool by its ID
	GetByID(ctx context.Context, id string) (*entities.IPPool, error)

	// GetByName retrieves an IP pool by its name
	GetByName(ctx context.Context, name string) (*entities.IPPool, error)

	// GetAll retrieves all IP pools
	GetAll(ctx context.Context) ([]*entities.IPPool, error)

	// GetByNetwork retrieves an IP pool by its network CIDR
	GetByNetwork(ctx context.Context, network *net.IPNet) (*entities.IPPool, error)

	// GetPoolsWithAvailableIPs retrieves pools that have available IP addresses
	GetPoolsWithAvailableIPs(ctx context.Context) ([]*entities.IPPool, error)

	// GetPoolsWithoutAvailableIPs retrieves pools that are full
	GetPoolsWithoutAvailableIPs(ctx context.Context) ([]*entities.IPPool, error)

	// GetPoolsByGateway retrieves pools with a specific gateway IP
	GetPoolsByGateway(ctx context.Context, gateway net.IP) ([]*entities.IPPool, error)

	// SaveAllocation persists an IP allocation
	SaveAllocation(ctx context.Context, poolID string, allocation *entities.IPAllocation) error

	// DeleteAllocation removes an IP allocation
	DeleteAllocation(ctx context.Context, poolID string, ip net.IP) error

	// GetAllocation retrieves a specific allocation
	GetAllocation(ctx context.Context, poolID string, ip net.IP) (*entities.IPAllocation, error)

	// GetAllAllocations retrieves all allocations for a pool
	GetAllAllocations(ctx context.Context, poolID string) ([]*entities.IPAllocation, error)

	// GetAllocationsByPeerID retrieves all allocations for a specific peer
	GetAllocationsByPeerID(ctx context.Context, peerID string) ([]*entities.IPAllocation, error)

	// GetAllocationsByInterfaceID retrieves all allocations for a specific interface
	GetAllocationsByInterfaceID(ctx context.Context, interfaceID string) ([]*entities.IPAllocation, error)

	// GetStaticAllocations retrieves all static IP allocations
	GetStaticAllocations(ctx context.Context, poolID string) ([]*entities.IPAllocation, error)

	// GetDynamicAllocations retrieves all dynamic IP allocations
	GetDynamicAllocations(ctx context.Context, poolID string) ([]*entities.IPAllocation, error)

	// GetExpiredAllocations retrieves allocations that have expired
	GetExpiredAllocations(ctx context.Context, poolID string) ([]*entities.IPAllocation, error)

	// UpdateUsageStats updates the usage statistics for a pool
	UpdateUsageStats(ctx context.Context, poolID string, used, available, total uint32) error

	// GetUsageStats retrieves usage statistics for a pool
	GetUsageStats(ctx context.Context, poolID string) (used, available, total uint32, err error)

	// GetAllUsageStats retrieves usage statistics for all pools
	GetAllUsageStats(ctx context.Context) (map[string]struct{ Used, Available, Total uint32 }, error)

	// SaveReservation adds a reserved IP to a pool
	SaveReservation(ctx context.Context, poolID string, ip net.IP) error

	// DeleteReservation removes a reserved IP from a pool
	DeleteReservation(ctx context.Context, poolID string, ip net.IP) error

	// GetReservations retrieves all reserved IPs for a pool
	GetReservations(ctx context.Context, poolID string) ([]net.IP, error)

	// IsIPReserved checks if an IP is reserved in a pool
	IsIPReserved(ctx context.Context, poolID string, ip net.IP) (bool, error)

	// IsIPAllocated checks if an IP is allocated in a pool
	IsIPAllocated(ctx context.Context, poolID string, ip net.IP) (bool, error)

	// CountPoolsByUsage counts pools by usage percentage ranges
	CountPoolsByUsage(ctx context.Context) (map[string]int, error) // e.g., "0-25%", "26-50%", etc.

	// GetRecentlyCreated retrieves pools created in the last duration
	GetRecentlyCreated(ctx context.Context, since time.Duration) ([]*entities.IPPool, error)

	// GetMostUtilizedPools retrieves pools sorted by utilization percentage (desc)
	GetMostUtilizedPools(ctx context.Context, limit int) ([]*entities.IPPool, error)

	// GetLeastUtilizedPools retrieves pools sorted by utilization percentage (asc)
	GetLeastUtilizedPools(ctx context.Context, limit int) ([]*entities.IPPool, error)

	// FindPoolForIP finds which pool contains a specific IP address
	FindPoolForIP(ctx context.Context, ip net.IP) (*entities.IPPool, error)

	// GetOverlappingPools finds pools that overlap with the given network
	GetOverlappingPools(ctx context.Context, network *net.IPNet) ([]*entities.IPPool, error)

	// Exists checks if a pool with the given ID exists
	Exists(ctx context.Context, id string) (bool, error)

	// NameExists checks if a pool with the given name exists
	NameExists(ctx context.Context, name string) (bool, error)

	// NetworkExists checks if a pool with the given network exists
	NetworkExists(ctx context.Context, network *net.IPNet) (bool, error)

	// BulkCreateAllocations creates multiple allocations in a single transaction
	BulkCreateAllocations(ctx context.Context, poolID string, allocations []*entities.IPAllocation) error

	// BulkDeleteAllocations deletes multiple allocations in a single transaction
	BulkDeleteAllocations(ctx context.Context, poolID string, ips []net.IP) error

	// CleanupExpiredAllocations removes all expired allocations from a pool
	CleanupExpiredAllocations(ctx context.Context, poolID string) (int, error)

	// GetPoolHistory retrieves historical usage data for a pool
	GetPoolHistory(ctx context.Context, poolID string, from, to time.Time) ([]PoolUsageSnapshot, error)

	// Transaction support for atomic operations
	BeginTransaction(ctx context.Context) (Transaction, error)
}

// PoolUsageSnapshot represents a point-in-time usage snapshot
type PoolUsageSnapshot struct {
	Timestamp time.Time `json:"timestamp"`
	Used      uint32    `json:"used"`
	Available uint32    `json:"available"`
	Total     uint32    `json:"total"`
}

// IPPoolFilter represents filter criteria for IP pool queries
type IPPoolFilter struct {
	InterfaceID           string     `json:"interface_id,omitempty"`
	NameContains          string     `json:"name_contains,omitempty"`
	NetworkContains       string     `json:"network_contains,omitempty"`
	NetworkCIDR           string     `json:"network_cidr,omitempty"`
	HasAvailableIPs       *bool      `json:"has_available_ips,omitempty"`
	MinUtilization        *float64   `json:"min_utilization,omitempty"`
	MaxUtilization        *float64   `json:"max_utilization,omitempty"`
	GatewayIP             net.IP     `json:"gateway_ip,omitempty"`
	CreatedAfter          *time.Time `json:"created_after,omitempty"`
	CreatedBefore         *time.Time `json:"created_before,omitempty"`
	UpdatedAfter          *time.Time `json:"updated_after,omitempty"`
	UpdatedBefore         *time.Time `json:"updated_before,omitempty"`
	MinTotalIPs           *uint32    `json:"min_total_ips,omitempty"`
	MaxTotalIPs           *uint32    `json:"max_total_ips,omitempty"`
	HasReservations       *bool      `json:"has_reservations,omitempty"`
	HasStaticAllocations  *bool      `json:"has_static_allocations,omitempty"`
	HasExpiredAllocations *bool      `json:"has_expired_allocations,omitempty"`
}

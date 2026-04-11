package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// ExitPoolRepository defines the interface for exit pool persistence
type ExitPoolRepository interface {
	// Pool CRUD operations
	Create(ctx context.Context, pool *entities.ExitPool) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.ExitPool, error)
	GetByName(ctx context.Context, name string) (*entities.ExitPool, error)
	Update(ctx context.Context, pool *entities.ExitPool) error
	Delete(ctx context.Context, id uuid.UUID) error

	// List operations
	ListAll(ctx context.Context) ([]*entities.ExitPool, error)
	ListEnabled(ctx context.Context) ([]*entities.ExitPool, error)
	ListByType(ctx context.Context, poolType value_objects.PoolType) ([]*entities.ExitPool, error)
	ListByRegion(ctx context.Context, countryCode string) ([]*entities.ExitPool, error)

	// Pool statistics
	UpdateHealthStats(ctx context.Context, id uuid.UUID, healthy, degraded, offline int, avgLatency *int) error
	UpdateMemberCount(ctx context.Context, id uuid.UUID, count int) error
	UpdateTrafficStats(ctx context.Context, id uuid.UUID, totalBytes int64) error

	// Pool member operations
	AddMember(ctx context.Context, member *entities.ExitPoolMember) error
	GetMember(ctx context.Context, id uuid.UUID) (*entities.ExitPoolMember, error)
	GetMemberByExit(ctx context.Context, poolID uuid.UUID, exitID int, exitVPNType string) (*entities.ExitPoolMember, error)
	UpdateMember(ctx context.Context, member *entities.ExitPoolMember) error
	RemoveMember(ctx context.Context, id uuid.UUID) error
	RemoveMemberByExit(ctx context.Context, poolID uuid.UUID, exitID int, exitVPNType string) error

	// List pool members
	ListMembers(ctx context.Context, poolID uuid.UUID) ([]*entities.ExitPoolMember, error)
	ListEnabledMembers(ctx context.Context, poolID uuid.UUID) ([]*entities.ExitPoolMember, error)
	ListHealthyMembers(ctx context.Context, poolID uuid.UUID) ([]*entities.ExitPoolMember, error)
	ListMembersByCountry(ctx context.Context, poolID uuid.UUID, countryCode string) ([]*entities.ExitPoolMember, error)
	ListMembersByProvider(ctx context.Context, providerInterfaceID int, providerVPNType string) ([]*entities.ExitPoolMember, error)

	// Member bulk operations
	EnableAllMembers(ctx context.Context, poolID uuid.UUID) error
	DisableAllMembers(ctx context.Context, poolID uuid.UUID) error
	UpdateMemberHealth(ctx context.Context, memberID uuid.UUID, status value_objects.HealthStatus, latencyMs *int) error
	BulkUpdateMemberHealth(ctx context.Context, poolID uuid.UUID, updates []MemberHealthUpdate) error

	// Interface assignment operations
	AssignInterface(ctx context.Context, assignment *entities.InterfacePoolAssignment) error
	GetAssignment(ctx context.Context, id uuid.UUID) (*entities.InterfacePoolAssignment, error)
	GetAssignmentByInterfaceAndPool(ctx context.Context, interfaceID int, interfaceVPNType string, poolID uuid.UUID) (*entities.InterfacePoolAssignment, error)
	UpdateAssignment(ctx context.Context, assignment *entities.InterfacePoolAssignment) error
	RemoveAssignment(ctx context.Context, id uuid.UUID) error

	// List interface assignments
	ListAssignmentsByInterface(ctx context.Context, interfaceID int, interfaceVPNType string) ([]*entities.InterfacePoolAssignment, error)
	ListAssignmentsByPool(ctx context.Context, poolID uuid.UUID) ([]*entities.InterfacePoolAssignment, error)
	ListEnabledAssignmentsByInterface(ctx context.Context, interfaceID int, interfaceVPNType string) ([]*entities.InterfacePoolAssignment, error)

	// Pool selection for routing
	GetPoolsForInterface(ctx context.Context, interfaceID int, interfaceVPNType string) ([]*entities.ExitPool, error)
	GetPrimaryPoolForInterface(ctx context.Context, interfaceID int, interfaceVPNType string) (*entities.ExitPool, error)

	// Auto-population for regional/global pools
	AutoPopulateRegionalPool(ctx context.Context, poolID uuid.UUID) error
	AutoPopulateGlobalPool(ctx context.Context, poolID uuid.UUID) error
	SyncPoolMembers(ctx context.Context, poolID uuid.UUID) error
}

// MemberHealthUpdate represents a health update for a pool member
type MemberHealthUpdate struct {
	MemberID     uuid.UUID
	HealthStatus value_objects.HealthStatus
	LatencyMs    *int
}

// ExitPoolMemberFilter defines filter options for listing pool members
type ExitPoolMemberFilter struct {
	PoolID              *uuid.UUID
	ExitVPNType         *string
	ProviderInterfaceID *int
	CountryCode         *string
	HealthStatus        *value_objects.HealthStatus
	Enabled             *bool
	MinLatency          *int
	MaxLatency          *int
}

// ExitPoolFilter defines filter options for listing pools
type ExitPoolFilter struct {
	PoolType        *value_objects.PoolType
	RoutingStrategy *value_objects.PoolRoutingStrategy
	RegionCode      *string
	Enabled         *bool
	HasMembers      *bool
}

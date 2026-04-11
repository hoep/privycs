package repositories

import (
	"context"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// UnifiedOverlayExit represents an exit point from either WireGuard or OpenVPN
type UnifiedOverlayExit struct {
	ExitType         string // "wireguard" or "openvpn"
	ExitID           int
	AgentID          string
	ExitName         string
	ServerHostname   string
	ProviderName     string
	CountryCode      *string
	City             *string
	LatencyMs        *int
	HealthStatus     value_objects.HealthStatus
	IsActive         bool
	NetworkNamespace *string
	LastConnectedAt  *string
	Weight           *int
	RegionCode       *string
	RegionName       *string
}

// UnifiedOverlayExitRepository defines the interface for cross-protocol exit queries
type UnifiedOverlayExitRepository interface {
	// GetAll retrieves all exits (WireGuard + OpenVPN) for an agent
	GetAll(ctx context.Context, agentID string) ([]*UnifiedOverlayExit, error)

	// GetActive retrieves all active exits for an agent
	GetActive(ctx context.Context, agentID string) ([]*UnifiedOverlayExit, error)

	// GetHealthy retrieves all healthy exits for an agent
	GetHealthy(ctx context.Context, agentID string) ([]*UnifiedOverlayExit, error)

	// GetByType retrieves exits filtered by type
	GetByType(ctx context.Context, agentID, exitType string) ([]*UnifiedOverlayExit, error)

	// GetByCountry retrieves exits filtered by country
	GetByCountry(ctx context.Context, agentID, countryCode string) ([]*UnifiedOverlayExit, error)

	// GetByRegion retrieves exits filtered by region
	GetByRegion(ctx context.Context, agentID, regionCode string) ([]*UnifiedOverlayExit, error)

	// GetBest retrieves the best exit based on policy
	GetBest(ctx context.Context, agentID string, policy value_objects.RoutingPolicy, preferredType string, countryCode, regionCode *string) (*UnifiedOverlayExit, error)

	// GetLowestLatency retrieves the exit with lowest latency
	GetLowestLatency(ctx context.Context, agentID string, preferredType string) (*UnifiedOverlayExit, error)

	// GetByID retrieves a specific exit by type and ID
	GetByID(ctx context.Context, exitType string, exitID int) (*UnifiedOverlayExit, error)

	// CountByAgent counts all exits for an agent
	CountByAgent(ctx context.Context, agentID string) (int, error)

	// CountActiveByAgent counts active exits for an agent
	CountActiveByAgent(ctx context.Context, agentID string) (int, error)

	// GetStats retrieves exit statistics for an agent
	GetStats(ctx context.Context, agentID string) (*UnifiedExitStats, error)
}

// UnifiedExitStats contains aggregated statistics for overlay exits
type UnifiedExitStats struct {
	TotalExits      int
	ActiveExits     int
	HealthyExits    int
	WireGuardExits  int
	OpenVPNExits    int
	CountryCoverage int // Number of unique countries
	RegionCoverage  int // Number of unique regions
	AvgLatencyMs    *float64
}

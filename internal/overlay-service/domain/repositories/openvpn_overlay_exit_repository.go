package repositories

import (
	"context"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OpenVPNOverlayExitRepository defines the interface for OpenVPN overlay exit persistence
type OpenVPNOverlayExitRepository interface {
	// Create creates a new OpenVPN overlay exit
	Create(ctx context.Context, exit *entities.OpenVPNOverlayExit) error

	// GetByID retrieves an exit by ID
	GetByID(ctx context.Context, id int) (*entities.OpenVPNOverlayExit, error)

	// GetByProviderID retrieves all exits for a provider
	GetByProviderID(ctx context.Context, providerID int) ([]*entities.OpenVPNOverlayExit, error)

	// GetByProviderAndName retrieves an exit by provider and name
	GetByProviderAndName(ctx context.Context, providerID int, exitName string) (*entities.OpenVPNOverlayExit, error)

	// GetActive retrieves all active exits for a provider
	GetActive(ctx context.Context, providerID int) ([]*entities.OpenVPNOverlayExit, error)

	// GetHealthy retrieves healthy exits for a provider
	GetHealthy(ctx context.Context, providerID int) ([]*entities.OpenVPNOverlayExit, error)

	// GetByCountry retrieves exits filtered by country code
	GetByCountry(ctx context.Context, providerID int, countryCode string) ([]*entities.OpenVPNOverlayExit, error)

	// GetByAgentID retrieves all exits for an agent (across all providers)
	GetByAgentID(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayExit, error)

	// GetAutostart retrieves exits with autostart enabled
	GetAutostart(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayExit, error)

	// GetByNamespace retrieves an exit by its namespace name
	GetByNamespace(ctx context.Context, namespace string) (*entities.OpenVPNOverlayExit, error)

	// Update updates an existing exit
	Update(ctx context.Context, exit *entities.OpenVPNOverlayExit) error

	// UpdateHealth updates only health status and latency
	UpdateHealth(ctx context.Context, id int, latencyMs int, status value_objects.HealthStatus) error

	// UpdateTrafficStats updates traffic counters
	UpdateTrafficStats(ctx context.Context, id int, bytesRx, bytesTx int64) error

	// SetActive marks an exit as active/inactive
	SetActive(ctx context.Context, id int, active bool) error

	// SetNamespace updates namespace configuration
	SetNamespace(ctx context.Context, id int, namespace, vethHost, vethNs, vethSubnet string) error

	// ClearNamespace clears namespace configuration
	ClearNamespace(ctx context.Context, id int) error

	// SetTunnelIP updates the assigned tunnel IP
	SetTunnelIP(ctx context.Context, id int, tunnelIP string) error

	// Delete deletes an exit
	Delete(ctx context.Context, id int) error

	// CountByProvider counts exits for a provider
	CountByProvider(ctx context.Context, providerID int) (int, error)

	// CountActiveByProvider counts active exits for a provider
	CountActiveByProvider(ctx context.Context, providerID int) (int, error)

	// GetLowestLatency retrieves the exit with lowest latency
	GetLowestLatency(ctx context.Context, providerID int) (*entities.OpenVPNOverlayExit, error)

	// GetByRegion retrieves exits by region code
	GetByRegion(ctx context.Context, providerID int, regionCode string) ([]*entities.OpenVPNOverlayExit, error)
}

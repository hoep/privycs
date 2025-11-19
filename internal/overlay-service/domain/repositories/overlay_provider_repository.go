package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OverlayProviderRepository defines the interface for overlay provider persistence
type OverlayProviderRepository interface {
	// Create creates a new overlay provider
	Create(ctx context.Context, provider *entities.OverlayProvider) error

	// GetByID retrieves an overlay provider by ID
	GetByID(ctx context.Context, id uuid.UUID) (*entities.OverlayProvider, error)

	// GetByInterface retrieves all providers for an interface
	GetByInterface(ctx context.Context, interfaceID int) ([]*entities.OverlayProvider, error)

	// GetHealthy retrieves all healthy providers for an interface
	GetHealthy(ctx context.Context, interfaceID int) ([]*entities.OverlayProvider, error)

	// GetByCountry retrieves providers filtered by country code
	GetByCountry(ctx context.Context, interfaceID int, countryCode string) ([]*entities.OverlayProvider, error)

	// GetActive retrieves the currently active provider for an interface
	GetActive(ctx context.Context, interfaceID int) (*entities.OverlayProvider, error)

	// Update updates an existing overlay provider
	Update(ctx context.Context, provider *entities.OverlayProvider) error

	// UpdateHealthMetrics updates only health status and latency
	UpdateHealthMetrics(ctx context.Context, id uuid.UUID, latency int, status value_objects.HealthStatus) error

	// SetActive marks one provider as active, deactivates all others for the interface
	SetActive(ctx context.Context, providerID uuid.UUID) error

	// Delete deletes an overlay provider
	Delete(ctx context.Context, id uuid.UUID) error

	// CountByInterface counts providers for an interface
	CountByInterface(ctx context.Context, interfaceID int) (int, error)

	// ListAll retrieves all routing interfaces (global pool)
	ListAll(ctx context.Context) ([]*entities.OverlayProvider, error)

	// LinkToInterface creates a link in server_routing_links table
	LinkToInterface(ctx context.Context, interfaceID int, providerID uuid.UUID, priority int, addedBy *string) error

	// UnlinkFromInterface removes link from server_routing_links
	UnlinkFromInterface(ctx context.Context, interfaceID int, providerID uuid.UUID) error

	// UpdateLinkPriority updates the priority of an existing link
	UpdateLinkPriority(ctx context.Context, interfaceID int, providerID uuid.UUID, priority int) error

	// UpdateRoutingStrategy updates routing strategy in overlay_routing_policies
	UpdateRoutingStrategy(ctx context.Context, interfaceID int, strategy string, currentProviderID *uuid.UUID) error

	// GetLinkedInterfaces retrieves all server interfaces linked to a provider
	GetLinkedInterfaces(ctx context.Context, providerID uuid.UUID) ([]int, error)
}

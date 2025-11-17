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
}

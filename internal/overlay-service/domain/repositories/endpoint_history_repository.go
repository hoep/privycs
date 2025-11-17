package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// EndpointHistoryRepository defines the interface for endpoint history persistence
type EndpointHistoryRepository interface {
	// Create creates a new endpoint history entry
	Create(ctx context.Context, history *entities.EndpointHistory) error

	// GetByInterface retrieves history entries for an interface with pagination
	GetByInterface(ctx context.Context, interfaceID int, limit, offset int) ([]*entities.EndpointHistory, error)

	// GetByProvider retrieves history entries for a specific provider
	GetByProvider(ctx context.Context, providerID uuid.UUID, limit, offset int) ([]*entities.EndpointHistory, error)

	// GetRecent retrieves recent history entries across all interfaces
	GetRecent(ctx context.Context, limit, offset int) ([]*entities.EndpointHistory, error)

	// CountByInterface counts history entries for an interface
	CountByInterface(ctx context.Context, interfaceID int) (int, error)

	// CountByProvider counts history entries for a provider
	CountByProvider(ctx context.Context, providerID uuid.UUID) (int, error)

	// GetCurrentActiveProvider retrieves the most recent activated provider for an interface
	GetCurrentActiveProvider(ctx context.Context, interfaceID int) (*entities.EndpointHistory, error)
}

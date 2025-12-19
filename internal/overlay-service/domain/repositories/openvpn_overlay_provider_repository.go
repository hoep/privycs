package repositories

import (
	"context"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// OpenVPNOverlayProviderRepository defines the interface for OpenVPN overlay provider persistence
type OpenVPNOverlayProviderRepository interface {
	// Create creates a new OpenVPN overlay provider
	Create(ctx context.Context, provider *entities.OpenVPNOverlayProvider) error

	// GetByID retrieves an overlay provider by ID
	GetByID(ctx context.Context, id int) (*entities.OpenVPNOverlayProvider, error)

	// GetByAgentID retrieves all providers for an agent
	GetByAgentID(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayProvider, error)

	// GetByAgentAndName retrieves a provider by agent and name
	GetByAgentAndName(ctx context.Context, agentID, name string) (*entities.OpenVPNOverlayProvider, error)

	// GetEnabled retrieves all enabled providers for an agent
	GetEnabled(ctx context.Context, agentID string) ([]*entities.OpenVPNOverlayProvider, error)

	// GetByType retrieves providers filtered by provider type
	GetByType(ctx context.Context, agentID string, providerType value_objects.OpenVPNProviderType) ([]*entities.OpenVPNOverlayProvider, error)

	// Update updates an existing overlay provider
	Update(ctx context.Context, provider *entities.OpenVPNOverlayProvider) error

	// Delete deletes an overlay provider and all its exits
	Delete(ctx context.Context, id int) error

	// CountByAgent counts providers for an agent
	CountByAgent(ctx context.Context, agentID string) (int, error)

	// ListAll retrieves all providers (for admin)
	ListAll(ctx context.Context) ([]*entities.OpenVPNOverlayProvider, error)

	// SetEnabled enables or disables a provider
	SetEnabled(ctx context.Context, id int, enabled bool) error
}

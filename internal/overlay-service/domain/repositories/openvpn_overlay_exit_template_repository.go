package repositories

import (
	"context"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// OpenVPNOverlayExitTemplateRepository defines the interface for managing OpenVPN exit templates
type OpenVPNOverlayExitTemplateRepository interface {
	// Create creates a new exit template
	Create(ctx context.Context, template *entities.OpenVPNOverlayExitTemplate) error

	// GetByID retrieves a template by ID
	GetByID(ctx context.Context, id int) (*entities.OpenVPNOverlayExitTemplate, error)

	// GetByProviderID retrieves all templates for a specific provider
	GetByProviderID(ctx context.Context, providerID int) ([]*entities.OpenVPNOverlayExitTemplate, error)

	// GetByName retrieves a template by name within a provider
	GetByName(ctx context.Context, providerID int, name string) (*entities.OpenVPNOverlayExitTemplate, error)

	// ListAll retrieves all exit templates
	ListAll(ctx context.Context) ([]*entities.OpenVPNOverlayExitTemplate, error)

	// Update updates an existing template
	Update(ctx context.Context, template *entities.OpenVPNOverlayExitTemplate) error

	// Delete removes a template by ID
	Delete(ctx context.Context, id int) error

	// DeleteByProviderID removes all templates for a provider
	DeleteByProviderID(ctx context.Context, providerID int) error

	// CountByProvider returns the number of templates for a provider
	CountByProvider(ctx context.Context, providerID int) (int, error)

	// Exists checks if a template exists by ID
	Exists(ctx context.Context, id int) (bool, error)

	// ExistsByName checks if a template with the given name exists for a provider
	ExistsByName(ctx context.Context, providerID int, name string) (bool, error)
}

package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// ConfigImportRepository defines the interface for config import tracking persistence
type ConfigImportRepository interface {
	// Create creates a new config import tracking entry
	Create(ctx context.Context, configImport *entities.ConfigImport) error

	// GetByID retrieves a config import by ID
	GetByID(ctx context.Context, id uuid.UUID) (*entities.ConfigImport, error)

	// GetByInterface retrieves config imports for an interface with pagination
	GetByInterface(ctx context.Context, interfaceID int, limit, offset int) ([]*entities.ConfigImport, error)

	// GetByStatus retrieves config imports filtered by status
	GetByStatus(ctx context.Context, status entities.ImportStatus, limit, offset int) ([]*entities.ConfigImport, error)

	// UpdateStatus updates the import status and error message
	UpdateStatus(ctx context.Context, id uuid.UUID, status entities.ImportStatus, errorMsg *string) error

	// Update updates the complete config import entity
	Update(ctx context.Context, configImport *entities.ConfigImport) error

	// CountByInterface counts config imports for an interface
	CountByInterface(ctx context.Context, interfaceID int) (int, error)

	// CountByStatus counts config imports by status
	CountByStatus(ctx context.Context, status entities.ImportStatus) (int, error)
}

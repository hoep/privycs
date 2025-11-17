package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

// RoutingPolicyRepository defines the interface for routing policy persistence
type RoutingPolicyRepository interface {
	// Create creates a new routing policy (one per interface)
	Create(ctx context.Context, policy *entities.RoutingPolicy) error

	// GetByInterface retrieves the routing policy for an interface
	GetByInterface(ctx context.Context, interfaceID int) (*entities.RoutingPolicy, error)

	// GetByID retrieves a routing policy by ID
	GetByID(ctx context.Context, id uuid.UUID) (*entities.RoutingPolicy, error)

	// Update updates an existing routing policy
	Update(ctx context.Context, policy *entities.RoutingPolicy) error

	// Delete deletes a routing policy
	Delete(ctx context.Context, id uuid.UUID) error

	// GetRotationDue retrieves all policies that are due for rotation
	GetRotationDue(ctx context.Context) ([]*entities.RoutingPolicy, error)
}

package repositories

import (
	"context"
)

// InterfaceRepository defines interface for WireGuard interface verification
// This is a minimal interface for overlay-service to verify interfaces exist
// without depending on the full vpn-service domain
type InterfaceRepository interface {
	// Exists checks if an interface exists by ID
	Exists(ctx context.Context, interfaceID int) (bool, error)

	// GetName retrieves interface name by ID
	GetName(ctx context.Context, interfaceID int) (string, error)

	// ListAll retrieves all interface IDs
	ListAll(ctx context.Context) ([]int, error)
}

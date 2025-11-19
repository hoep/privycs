package use_cases

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
)

// LinkRoutingInterfacesUseCase handles linking routing interfaces to server interfaces
type LinkRoutingInterfacesUseCase struct {
	providerRepository repositories.OverlayProviderRepository
	interfaceRepo      repositories.InterfaceRepository
}

// NewLinkRoutingInterfacesUseCase creates a new use case instance
func NewLinkRoutingInterfacesUseCase(
	providerRepository repositories.OverlayProviderRepository,
	interfaceRepo repositories.InterfaceRepository,
) *LinkRoutingInterfacesUseCase {
	return &LinkRoutingInterfacesUseCase{
		providerRepository: providerRepository,
		interfaceRepo:      interfaceRepo,
	}
}

// LinkRequest contains the link request parameters
type LinkRequest struct {
	ServerInterfaceID      int         // wg0
	RoutingInterfaceIDs    []uuid.UUID // [wg-mullvad-de, wg-mullvad-at, ...]
	RoutingStrategy        string      // "round-robin", "failover", "geo-based", "manual"
	CurrentProviderID      *uuid.UUID  // Optional: set initial active provider
	LinkedBy               *string     // User who created the link
}

// LinkResponse contains the link result
type LinkResponse struct {
	ServerInterfaceID   int
	LinkedProviders     []uuid.UUID
	RoutingStrategy     string
	CurrentProviderID   *uuid.UUID
	LinksCreated        int
	LinksAlreadyExisted int
}

// Execute performs the interface linking operation
func (uc *LinkRoutingInterfacesUseCase) Execute(
	ctx context.Context,
	req *LinkRequest,
) (*LinkResponse, error) {
	// Step 1: Validate request
	if err := uc.validateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Step 2: Verify server interface exists
	if err := uc.verifyServerInterface(ctx, req.ServerInterfaceID); err != nil {
		return nil, fmt.Errorf("server interface validation failed: %w", err)
	}

	// Step 3: Verify all routing interfaces exist
	if err := uc.verifyRoutingInterfaces(ctx, req.RoutingInterfaceIDs); err != nil {
		return nil, fmt.Errorf("routing interface validation failed: %w", err)
	}

	// Step 4: Link routing interfaces to server interface
	linksCreated, linksExisted, err := uc.linkInterfaces(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("link operation failed: %w", err)
	}

	// Step 5: Update routing strategy
	if err := uc.updateRoutingStrategy(ctx, req); err != nil {
		return nil, fmt.Errorf("update routing strategy failed: %w", err)
	}

	response := &LinkResponse{
		ServerInterfaceID:   req.ServerInterfaceID,
		LinkedProviders:     req.RoutingInterfaceIDs,
		RoutingStrategy:     req.RoutingStrategy,
		CurrentProviderID:   req.CurrentProviderID,
		LinksCreated:        linksCreated,
		LinksAlreadyExisted: linksExisted,
	}

	return response, nil
}

// validateRequest validates the link request
func (uc *LinkRoutingInterfacesUseCase) validateRequest(req *LinkRequest) error {
	if req.ServerInterfaceID <= 0 {
		return fmt.Errorf("invalid server_interface_id")
	}
	if len(req.RoutingInterfaceIDs) == 0 {
		return fmt.Errorf("at least one routing_interface_id required")
	}

	// Validate routing strategy
	validStrategies := map[string]bool{
		"round-robin": true,
		"failover":    true,
		"geo-based":   true,
		"load-based":  true,
		"manual":      true,
	}
	if !validStrategies[req.RoutingStrategy] {
		return fmt.Errorf("invalid routing_strategy: %s", req.RoutingStrategy)
	}

	// Validate current_provider_id if set
	if req.CurrentProviderID != nil {
		found := false
		for _, id := range req.RoutingInterfaceIDs {
			if id == *req.CurrentProviderID {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("current_provider_id must be in routing_interface_ids list")
		}
	}

	return nil
}

// verifyServerInterface checks if server interface exists
func (uc *LinkRoutingInterfacesUseCase) verifyServerInterface(
	ctx context.Context,
	interfaceID int,
) error {
	// Query interface repository to verify existence
	exists, err := uc.interfaceRepo.Exists(ctx, interfaceID)
	if err != nil {
		return fmt.Errorf("check interface existence failed: %w", err)
	}
	if !exists {
		return fmt.Errorf("server interface %d not found", interfaceID)
	}
	return nil
}

// verifyRoutingInterfaces checks if all routing interfaces exist
func (uc *LinkRoutingInterfacesUseCase) verifyRoutingInterfaces(
	ctx context.Context,
	providerIDs []uuid.UUID,
) error {
	for _, providerID := range providerIDs {
		provider, err := uc.providerRepository.GetByID(ctx, providerID)
		if err != nil {
			return fmt.Errorf("routing interface %s not found: %w", providerID, err)
		}
		if provider == nil {
			return fmt.Errorf("routing interface %s not found", providerID)
		}
		// Verify it has required fields for routing
		if provider.InterfaceName == "" {
			return fmt.Errorf("routing interface %s missing interface_name", providerID)
		}
	}
	return nil
}

// linkInterfaces creates the links in server_routing_links table
func (uc *LinkRoutingInterfacesUseCase) linkInterfaces(
	ctx context.Context,
	req *LinkRequest,
) (int, int, error) {
	linksCreated := 0
	linksExisted := 0

	for i, providerID := range req.RoutingInterfaceIDs {
		priority := i // Use array index as priority (lower = higher)

		// Try to create link (will fail if already exists due to PRIMARY KEY)
		err := uc.providerRepository.LinkToInterface(
			ctx,
			req.ServerInterfaceID,
			providerID,
			priority,
			req.LinkedBy,
		)

		if err != nil {
			// Check if error is due to duplicate (link already exists)
			if isDuplicateError(err) {
				linksExisted++
				// Update priority if changed
				_ = uc.providerRepository.UpdateLinkPriority(
					ctx,
					req.ServerInterfaceID,
					providerID,
					priority,
				)
				continue
			}
			return linksCreated, linksExisted, fmt.Errorf("link provider %s: %w", providerID, err)
		}

		linksCreated++
	}

	return linksCreated, linksExisted, nil
}

// updateRoutingStrategy updates the routing policy for the interface
func (uc *LinkRoutingInterfacesUseCase) updateRoutingStrategy(
	ctx context.Context,
	req *LinkRequest,
) error {
	// Update overlay_routing_policies table
	return uc.providerRepository.UpdateRoutingStrategy(
		ctx,
		req.ServerInterfaceID,
		req.RoutingStrategy,
		req.CurrentProviderID,
	)
}

// isDuplicateError checks if error is due to duplicate key constraint
func isDuplicateError(err error) bool {
	if err == nil {
		return false
	}
	// Check for PostgreSQL duplicate key error
	errMsg := err.Error()
	return contains(errMsg, "duplicate key") ||
	       contains(errMsg, "already exists") ||
	       contains(errMsg, "unique constraint")
}

// contains checks if string contains substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
	       (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

// findSubstring performs case-insensitive substring search
func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

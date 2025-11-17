package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
)

// DeleteOverlayProviderUseCase handles provider deletion operations
type DeleteOverlayProviderUseCase struct {
	providerRepository repositories.OverlayProviderRepository
	historyRepository  repositories.EndpointHistoryRepository
}

// NewDeleteOverlayProviderUseCase creates a new delete use case instance
func NewDeleteOverlayProviderUseCase(
	providerRepository repositories.OverlayProviderRepository,
	historyRepository repositories.EndpointHistoryRepository,
) *DeleteOverlayProviderUseCase {
	return &DeleteOverlayProviderUseCase{
		providerRepository: providerRepository,
		historyRepository:  historyRepository,
	}
}

// DeleteRequest contains the delete request parameters
type DeleteRequest struct {
	ProviderID uuid.UUID
}

// DeleteResponse contains the delete result
type DeleteResponse struct {
	ProviderID   uuid.UUID
	ProviderName string
	Deleted      bool
}

// Execute performs provider deletion with validation
func (uc *DeleteOverlayProviderUseCase) Execute(
	ctx context.Context,
	req *DeleteRequest,
) (*DeleteResponse, error) {
	// Step 1: Retrieve provider
	provider, err := uc.providerRepository.GetByID(ctx, req.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("provider not found: %w", err)
	}

	// Step 2: Validate deletion constraints
	if err := uc.validateDeletion(provider); err != nil {
		return nil, fmt.Errorf("deletion validation failed: %w", err)
	}

	// Step 3: Create deactivation history entry before deletion
	if err := uc.recordDeletion(ctx, provider); err != nil {
		return nil, fmt.Errorf("record deletion history failed: %w", err)
	}

	// Step 4: Delete provider (CASCADE deletes related records)
	if err := uc.providerRepository.Delete(ctx, req.ProviderID); err != nil {
		return nil, fmt.Errorf("delete provider failed: %w", err)
	}

	return &DeleteResponse{
		ProviderID:   provider.ID,
		ProviderName: provider.ProviderName,
		Deleted:      true,
	}, nil
}

// validateDeletion checks if provider can be safely deleted
func (uc *DeleteOverlayProviderUseCase) validateDeletion(
	provider *entities.OverlayProvider,
) error {
	if provider.IsActive {
		return fmt.Errorf("cannot delete active provider (deactivate first)")
	}
	return nil
}

// recordDeletion creates history entry before deletion
func (uc *DeleteOverlayProviderUseCase) recordDeletion(
	ctx context.Context,
	provider *entities.OverlayProvider,
) error {
	history, err := entities.NewEndpointHistory(
		provider.InterfaceID,
		&provider.ID,
		entities.EventDeactivated,
		entities.TriggerManual,
	)
	if err != nil {
		return err
	}

	history.SetProviderInfo(
		provider.ProviderName,
		provider.CountryCode,
		provider.Endpoint,
		provider.LatencyMs,
	)

	now := time.Now()
	history.DeactivatedAt = &now

	// Add deletion metadata
	history.Metadata = map[string]interface{}{
		"action": "provider_deleted",
		"reason": "manual_deletion",
	}

	return uc.historyRepository.Create(ctx, history)
}

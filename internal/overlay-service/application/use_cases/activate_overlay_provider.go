package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
)

// ActivateOverlayProviderUseCase handles provider activation operations
type ActivateOverlayProviderUseCase struct {
	providerRepository repositories.OverlayProviderRepository
	historyRepository  repositories.EndpointHistoryRepository
}

// NewActivateOverlayProviderUseCase creates a new activate use case instance
func NewActivateOverlayProviderUseCase(
	providerRepository repositories.OverlayProviderRepository,
	historyRepository repositories.EndpointHistoryRepository,
) *ActivateOverlayProviderUseCase {
	return &ActivateOverlayProviderUseCase{
		providerRepository: providerRepository,
		historyRepository:  historyRepository,
	}
}

// ActivateRequest contains the activation request parameters
type ActivateRequest struct {
	ProviderID  uuid.UUID
	TriggerType entities.TriggerType
	Metadata    map[string]interface{}
}

// ActivateResponse contains provider configuration for agent
type ActivateResponse struct {
	InterfaceID         int
	ProviderName        string
	Endpoint            string
	PublicKey           string
	PresharedKey        *string
	AllowedIPs          string
	PersistentKeepalive int
}

// Execute performs provider activation with history tracking
func (uc *ActivateOverlayProviderUseCase) Execute(
	ctx context.Context,
	req *ActivateRequest,
) (*ActivateResponse, error) {
	// Step 1: Retrieve and validate provider
	provider, err := uc.validateProvider(ctx, req.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("validate provider failed: %w", err)
	}

	// Step 2: Deactivate previous provider (if any)
	if err := uc.deactivatePrevious(ctx, provider.InterfaceID); err != nil {
		return nil, fmt.Errorf("deactivate previous failed: %w", err)
	}

	// Step 3: Activate new provider
	if err := uc.activateProvider(ctx, req.ProviderID); err != nil {
		return nil, fmt.Errorf("activate provider failed: %w", err)
	}

	// Step 4: Create history entry
	if err := uc.recordActivation(ctx, provider, req); err != nil {
		return nil, fmt.Errorf("record history failed: %w", err)
	}

	// Step 5: Return configuration for agent WebSocket command
	return uc.buildActivateResponse(provider), nil
}

// validateProvider retrieves and validates that provider can be activated
func (uc *ActivateOverlayProviderUseCase) validateProvider(
	ctx context.Context,
	providerID uuid.UUID,
) (*entities.OverlayProvider, error) {
	provider, err := uc.providerRepository.GetByID(ctx, providerID)
	if err != nil {
		return nil, fmt.Errorf("provider not found: %w", err)
	}

	if !provider.Enabled {
		return nil, fmt.Errorf("provider is disabled")
	}

	if !provider.IsOperational() {
		return nil, fmt.Errorf("provider is not operational (status: %s)", provider.HealthStatus)
	}

	return provider, nil
}

// deactivatePrevious deactivates the currently active provider
func (uc *ActivateOverlayProviderUseCase) deactivatePrevious(
	ctx context.Context,
	interfaceID int,
) error {
	previousProvider, err := uc.providerRepository.GetActive(ctx, interfaceID)
	if err != nil {
		// No active provider - this is OK for first activation
		return nil
	}

	// Record deactivation event
	deactivationHistory, err := entities.NewEndpointHistory(
		interfaceID,
		&previousProvider.ID,
		entities.EventDeactivated,
		entities.TriggerAutomatic,
	)
	if err != nil {
		return err
	}
	deactivationHistory.SetProviderInfo(
		previousProvider.ProviderName,
		previousProvider.CountryCode,
		previousProvider.Endpoint,
		previousProvider.LatencyMs,
	)

	now := time.Now()
	deactivationHistory.DeactivatedAt = &now

	return uc.historyRepository.Create(ctx, deactivationHistory)
}

// activateProvider marks the provider as active in database
func (uc *ActivateOverlayProviderUseCase) activateProvider(
	ctx context.Context,
	providerID uuid.UUID,
) error {
	// SetActive handles both deactivating others and activating target
	return uc.providerRepository.SetActive(ctx, providerID)
}

// recordActivation creates history entry for activation event
func (uc *ActivateOverlayProviderUseCase) recordActivation(
	ctx context.Context,
	provider *entities.OverlayProvider,
	req *ActivateRequest,
) error {
	history, err := entities.NewEndpointHistory(
		provider.InterfaceID,
		&provider.ID,
		entities.EventActivated,
		req.TriggerType,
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
	history.ActivatedAt = &now

	if req.Metadata != nil {
		history.Metadata = req.Metadata
	}

	return uc.historyRepository.Create(ctx, history)
}

// buildActivateResponse creates response with provider config for agent
func (uc *ActivateOverlayProviderUseCase) buildActivateResponse(
	provider *entities.OverlayProvider,
) *ActivateResponse {
	return &ActivateResponse{
		InterfaceID:         provider.InterfaceID,
		ProviderName:        provider.ProviderName,
		Endpoint:            provider.Endpoint,
		PublicKey:           provider.PublicKey,
		PresharedKey:        provider.PresharedKey,
		AllowedIPs:          provider.AllowedIPs,
		PersistentKeepalive: provider.PersistentKeepalive,
	}
}

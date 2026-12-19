package use_cases

import (
	"context"
	"fmt"
	"strings"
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
	InterfaceID int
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
	PresharedKey        *string `json:"-"` // secret: never in an HTTP response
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

	// Step 2: Update routing policy to set current provider
	if err := uc.updateRoutingPolicy(ctx, req.InterfaceID, req.ProviderID); err != nil {
		return nil, fmt.Errorf("update routing policy failed: %w", err)
	}

	// Step 3: Create history entry
	if err := uc.recordActivation(ctx, req.InterfaceID, provider, req); err != nil {
		return nil, fmt.Errorf("record history failed: %w", err)
	}

	// Step 4: Return configuration for agent WebSocket command
	return uc.buildActivateResponse(req.InterfaceID, provider), nil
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

	if !provider.IsHealthy() {
		return nil, fmt.Errorf("provider is not healthy (status: %s)", provider.HealthStatus)
	}

	return provider, nil
}

// updateRoutingPolicy updates the overlay_routing_policies to set current provider
func (uc *ActivateOverlayProviderUseCase) updateRoutingPolicy(
	ctx context.Context,
	interfaceID int,
	providerID uuid.UUID,
) error {
	// In new architecture, activation is managed via overlay_routing_policies.current_provider_id
	// This would require a routing policy repository method like:
	// return uc.routingPolicyRepository.SetCurrentProvider(ctx, interfaceID, providerID)

	// For now, we'll use the provider repository's SetActive method which should be updated
	// to work with routing policies instead of provider.is_active field
	return uc.providerRepository.SetActive(ctx, providerID)
}

// recordActivation creates history entry for activation event
func (uc *ActivateOverlayProviderUseCase) recordActivation(
	ctx context.Context,
	interfaceID int,
	provider *entities.OverlayProvider,
	req *ActivateRequest,
) error {
	history, err := entities.NewEndpointHistory(
		interfaceID,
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
		provider.PeerEndpoint,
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
	interfaceID int,
	provider *entities.OverlayProvider,
) *ActivateResponse {
	// Join allowed IPs array to comma-separated string
	allowedIPsStr := ""
	if len(provider.PeerAllowedIPs) > 0 {
		allowedIPsStr = strings.Join(provider.PeerAllowedIPs, ", ")
	}

	return &ActivateResponse{
		InterfaceID:         interfaceID,
		ProviderName:        provider.ProviderName,
		Endpoint:            provider.PeerEndpoint,
		PublicKey:           provider.PeerPublicKey,
		PresharedKey:        provider.PeerPresharedKey,
		AllowedIPs:          allowedIPsStr,
		PersistentKeepalive: provider.PeerPersistentKeepalive,
	}
}

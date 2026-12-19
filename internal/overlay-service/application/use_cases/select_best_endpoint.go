package use_cases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/application/services"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// SelectBestEndpointUseCase handles automatic provider selection
type SelectBestEndpointUseCase struct {
	overlaySelector    *services.OverlaySelector
	policyRepository   repositories.RoutingPolicyRepository
	providerRepository repositories.OverlayProviderRepository
	historyRepository  repositories.EndpointHistoryRepository
}

// NewSelectBestEndpointUseCase creates a new select best endpoint use case
func NewSelectBestEndpointUseCase(
	overlaySelector *services.OverlaySelector,
	policyRepository repositories.RoutingPolicyRepository,
	providerRepository repositories.OverlayProviderRepository,
	historyRepository repositories.EndpointHistoryRepository,
) *SelectBestEndpointUseCase {
	return &SelectBestEndpointUseCase{
		overlaySelector:    overlaySelector,
		policyRepository:   policyRepository,
		providerRepository: providerRepository,
		historyRepository:  historyRepository,
	}
}

// SelectEndpointRequest contains selection request parameters
type SelectEndpointRequest struct {
	InterfaceID    int
	ForceSelection bool
	TriggerType    entities.TriggerType
}

// SelectEndpointResponse contains selected provider details
type SelectEndpointResponse struct {
	ProviderID      uuid.UUID
	ProviderName    string
	CountryCode     *string
	Endpoint        string
	PublicKey       string
	PresharedKey    *string `json:"-"` // secret: never in an HTTP response
	AllowedIPs      string
	SelectionReason string
	StrategyUsed    value_objects.SelectionStrategy
	LatencyMs       *int
}

// Execute selects and activates best provider based on policy
func (uc *SelectBestEndpointUseCase) Execute(
	ctx context.Context,
	req *SelectEndpointRequest,
) (*SelectEndpointResponse, error) {
	// Step 1: Get routing policy
	policy, err := uc.getPolicy(ctx, req.InterfaceID)
	if err != nil {
		return nil, fmt.Errorf("get policy failed: %w", err)
	}

	// Step 2: Check if selection is needed
	if !req.ForceSelection && !uc.shouldSelectNewProvider(ctx, policy) {
		return nil, fmt.Errorf("provider selection not needed")
	}

	// Step 3: Select best provider using strategy
	provider, err := uc.selectProvider(ctx, req.InterfaceID, policy)
	if err != nil {
		return nil, fmt.Errorf("provider selection failed: %w", err)
	}

	// Step 4: Activate selected provider
	if err := uc.activateProvider(ctx, provider.ID, policy, req.TriggerType); err != nil {
		return nil, fmt.Errorf("activation failed: %w", err)
	}

	// Step 5: Update rotation timestamp if applicable
	if policy.EnableRotation && policy.SelectionStrategy.SupportsRotation() {
		_ = uc.updateRotationTimestamp(ctx, policy)
	}

	return &SelectEndpointResponse{
		ProviderID:      provider.ID,
		ProviderName:    provider.ProviderName,
		CountryCode:     provider.CountryCode,
		Endpoint:        provider.PeerEndpoint,
		PublicKey:       provider.PeerPublicKey,
		PresharedKey:    provider.PeerPresharedKey,
		AllowedIPs:      strings.Join(provider.PeerAllowedIPs, ", "),
		SelectionReason: uc.buildSelectionReason(policy),
		StrategyUsed:    policy.SelectionStrategy,
		LatencyMs:       provider.LatencyMs,
	}, nil
}

// getPolicy retrieves routing policy for interface
func (uc *SelectBestEndpointUseCase) getPolicy(
	ctx context.Context,
	interfaceID int,
) (*entities.RoutingPolicy, error) {
	policy, err := uc.policyRepository.GetByInterface(ctx, interfaceID)
	if err != nil {
		return nil, err
	}

	if policy == nil {
		return nil, fmt.Errorf("no routing policy configured")
	}

	return policy, nil
}

// shouldSelectNewProvider checks if provider selection is needed
func (uc *SelectBestEndpointUseCase) shouldSelectNewProvider(
	ctx context.Context,
	policy *entities.RoutingPolicy,
) bool {
	// Always select if rotation enabled and due
	if policy.ShouldRotate() {
		return true
	}

	return false
}

// selectProvider uses overlay selector to pick best provider
func (uc *SelectBestEndpointUseCase) selectProvider(
	ctx context.Context,
	interfaceID int,
	policy *entities.RoutingPolicy,
) (*entities.OverlayProvider, error) {
	return uc.overlaySelector.SelectProvider(ctx, interfaceID, policy)
}

// activateProvider activates selected provider and records history
func (uc *SelectBestEndpointUseCase) activateProvider(
	ctx context.Context,
	providerID uuid.UUID,
	policy *entities.RoutingPolicy,
	triggerType entities.TriggerType,
) error {
	// Get provider details
	provider, err := uc.providerRepository.GetByID(ctx, providerID)
	if err != nil {
		return err
	}

	// Deactivate previous provider
	interfaceID := policy.InterfaceID
	previousProvider, _ := uc.providerRepository.GetActive(ctx, interfaceID)
	if previousProvider != nil {
		_ = uc.recordDeactivation(ctx, interfaceID, previousProvider, triggerType)
	}

	// Activate new provider
	if err := uc.providerRepository.SetActive(ctx, providerID); err != nil {
		return err
	}

	// Record activation
	return uc.recordActivation(ctx, interfaceID, provider, policy, triggerType)
}

// recordDeactivation creates deactivation history entry
func (uc *SelectBestEndpointUseCase) recordDeactivation(
	ctx context.Context,
	interfaceID int,
	provider *entities.OverlayProvider,
	triggerType entities.TriggerType,
) error {
	history, err := entities.NewEndpointHistory(
		interfaceID,
		&provider.ID,
		entities.EventDeactivated,
		triggerType,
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
	history.DeactivatedAt = &now

	return uc.historyRepository.Create(ctx, history)
}

// recordActivation creates activation history entry
func (uc *SelectBestEndpointUseCase) recordActivation(
	ctx context.Context,
	interfaceID int,
	provider *entities.OverlayProvider,
	policy *entities.RoutingPolicy,
	triggerType entities.TriggerType,
) error {
	history, err := entities.NewEndpointHistory(
		interfaceID,
		&provider.ID,
		entities.EventActivated,
		triggerType,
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

	// Add selection metadata
	history.Metadata = map[string]interface{}{
		"selection_strategy": string(policy.SelectionStrategy),
		"selection_reason":   uc.buildSelectionReason(policy),
	}

	return uc.historyRepository.Create(ctx, history)
}

// updateRotationTimestamp updates last rotation time
func (uc *SelectBestEndpointUseCase) updateRotationTimestamp(
	ctx context.Context,
	policy *entities.RoutingPolicy,
) error {
	now := time.Now()
	policy.LastRotation = &now
	return uc.policyRepository.Update(ctx, policy)
}

// buildSelectionReason creates human-readable selection reason
func (uc *SelectBestEndpointUseCase) buildSelectionReason(
	policy *entities.RoutingPolicy,
) string {
	switch policy.SelectionStrategy {
	case value_objects.Manual:
		return "Manual provider selection"
	case value_objects.LowestLatency:
		return "Lowest latency provider selected"
	case value_objects.CountryPreference:
		return "Country preference policy applied"
	case value_objects.RoundRobin:
		return "Round-robin rotation"
	case value_objects.Random:
		return "Random provider selection"
	default:
		return "Automatic provider selection"
	}
}

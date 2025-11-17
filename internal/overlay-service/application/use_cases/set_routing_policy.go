package use_cases

import (
	"context"
	"fmt"
	"regexp"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// SetRoutingPolicyUseCase handles routing policy configuration
type SetRoutingPolicyUseCase struct {
	policyRepository repositories.RoutingPolicyRepository
}

// NewSetRoutingPolicyUseCase creates a new set routing policy use case
func NewSetRoutingPolicyUseCase(
	policyRepository repositories.RoutingPolicyRepository,
) *SetRoutingPolicyUseCase {
	return &SetRoutingPolicyUseCase{
		policyRepository: policyRepository,
	}
}

// SetPolicyRequest contains routing policy configuration
type SetPolicyRequest struct {
	InterfaceID                 int
	SelectionStrategy           value_objects.SelectionStrategy
	PreferredCountries          []string
	ExcludeCountries            []string
	EnableRotation              bool
	RotationIntervalMinutes     int
	FallbackProviderID          *uuid.UUID
	FallbackEnabled             bool
	MaxAcceptableLatencyMs      int
	LatencyCheckIntervalMinutes int
}

// SetPolicyResponse contains created/updated policy
type SetPolicyResponse struct {
	PolicyID        uuid.UUID
	InterfaceID     int
	StrategyApplied value_objects.SelectionStrategy
}

// Execute creates or updates routing policy
func (uc *SetRoutingPolicyUseCase) Execute(
	ctx context.Context,
	req *SetPolicyRequest,
) (*SetPolicyResponse, error) {
	// Validate request
	if err := uc.validateRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Check if policy exists
	existingPolicy, err := uc.policyRepository.GetByInterface(ctx, req.InterfaceID)
	if err == nil && existingPolicy != nil {
		// Update existing policy
		return uc.updatePolicy(ctx, existingPolicy, req)
	}

	// Create new policy
	return uc.createPolicy(ctx, req)
}

// validateRequest validates policy configuration
func (uc *SetRoutingPolicyUseCase) validateRequest(req *SetPolicyRequest) error {
	if req.InterfaceID <= 0 {
		return fmt.Errorf("invalid interface_id")
	}

	if err := req.SelectionStrategy.Validate(); err != nil {
		return fmt.Errorf("invalid selection_strategy: %w", err)
	}

	// Validate country codes
	if err := uc.validateCountryCodes(req.PreferredCountries); err != nil {
		return fmt.Errorf("invalid preferred_countries: %w", err)
	}

	if err := uc.validateCountryCodes(req.ExcludeCountries); err != nil {
		return fmt.Errorf("invalid exclude_countries: %w", err)
	}

	// Validate rotation settings
	if req.EnableRotation && req.RotationIntervalMinutes <= 0 {
		return fmt.Errorf("rotation_interval_minutes must be positive when rotation enabled")
	}

	return nil
}

// validateCountryCodes validates ISO 3166-1 alpha-2 codes
func (uc *SetRoutingPolicyUseCase) validateCountryCodes(codes []string) error {
	countryPattern := regexp.MustCompile(`^[A-Z]{2}$`)

	for _, code := range codes {
		if !countryPattern.MatchString(code) {
			return fmt.Errorf("invalid country code: %s (must be 2 uppercase letters)", code)
		}
	}

	return nil
}

// createPolicy creates new routing policy
func (uc *SetRoutingPolicyUseCase) createPolicy(
	ctx context.Context,
	req *SetPolicyRequest,
) (*SetPolicyResponse, error) {
	policy := &entities.RoutingPolicy{
		ID:                          uuid.New(),
		InterfaceID:                 req.InterfaceID,
		SelectionStrategy:           req.SelectionStrategy,
		PreferredCountries:          req.PreferredCountries,
		ExcludeCountries:            req.ExcludeCountries,
		EnableRotation:              req.EnableRotation,
		RotationIntervalMinutes:     req.RotationIntervalMinutes,
		FallbackProviderID:          req.FallbackProviderID,
		FallbackEnabled:             req.FallbackEnabled,
		MaxAcceptableLatencyMs:      req.MaxAcceptableLatencyMs,
		LatencyCheckIntervalMinutes: req.LatencyCheckIntervalMinutes,
	}

	if err := uc.policyRepository.Create(ctx, policy); err != nil {
		return nil, fmt.Errorf("create policy failed: %w", err)
	}

	return &SetPolicyResponse{
		PolicyID:        policy.ID,
		InterfaceID:     policy.InterfaceID,
		StrategyApplied: policy.SelectionStrategy,
	}, nil
}

// updatePolicy updates existing routing policy
func (uc *SetRoutingPolicyUseCase) updatePolicy(
	ctx context.Context,
	existingPolicy *entities.RoutingPolicy,
	req *SetPolicyRequest,
) (*SetPolicyResponse, error) {
	// Update fields
	existingPolicy.SelectionStrategy = req.SelectionStrategy
	existingPolicy.PreferredCountries = req.PreferredCountries
	existingPolicy.ExcludeCountries = req.ExcludeCountries
	existingPolicy.EnableRotation = req.EnableRotation
	existingPolicy.RotationIntervalMinutes = req.RotationIntervalMinutes
	existingPolicy.FallbackProviderID = req.FallbackProviderID
	existingPolicy.FallbackEnabled = req.FallbackEnabled
	existingPolicy.MaxAcceptableLatencyMs = req.MaxAcceptableLatencyMs
	existingPolicy.LatencyCheckIntervalMinutes = req.LatencyCheckIntervalMinutes

	if err := uc.policyRepository.Update(ctx, existingPolicy); err != nil {
		return nil, fmt.Errorf("update policy failed: %w", err)
	}

	return &SetPolicyResponse{
		PolicyID:        existingPolicy.ID,
		InterfaceID:     existingPolicy.InterfaceID,
		StrategyApplied: existingPolicy.SelectionStrategy,
	}, nil
}

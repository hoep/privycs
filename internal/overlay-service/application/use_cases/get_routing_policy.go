package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// GetRoutingPolicyUseCase handles routing policy retrieval
type GetRoutingPolicyUseCase struct {
	policyRepository repositories.RoutingPolicyRepository
}

// NewGetRoutingPolicyUseCase creates a new get routing policy use case
func NewGetRoutingPolicyUseCase(
	policyRepository repositories.RoutingPolicyRepository,
) *GetRoutingPolicyUseCase {
	return &GetRoutingPolicyUseCase{
		policyRepository: policyRepository,
	}
}

// GetPolicyRequest contains the get request parameters
type GetPolicyRequest struct {
	InterfaceID int
}

// GetPolicyResponse contains routing policy details
type GetPolicyResponse struct {
	PolicyID                    uuid.UUID
	InterfaceID                 int
	SelectionStrategy           value_objects.SelectionStrategy
	PreferredCountries          []string
	ExcludeCountries            []string
	EnableRotation              bool
	RotationIntervalMinutes     int
	LastRotation                *time.Time
	NextRotation                *time.Time
	FallbackProviderID          *uuid.UUID
	FallbackEnabled             bool
	MaxAcceptableLatencyMs      int
	LatencyCheckIntervalMinutes int
	CreatedAt                   time.Time
	UpdatedAt                   time.Time
}

// Execute retrieves routing policy for interface
func (uc *GetRoutingPolicyUseCase) Execute(
	ctx context.Context,
	req *GetPolicyRequest,
) (*GetPolicyResponse, error) {
	// Validate request
	if req.InterfaceID <= 0 {
		return nil, fmt.Errorf("invalid interface_id")
	}

	// Retrieve policy
	policy, err := uc.policyRepository.GetByInterface(ctx, req.InterfaceID)
	if err != nil {
		return nil, fmt.Errorf("get policy failed: %w", err)
	}

	if policy == nil {
		return nil, fmt.Errorf("no policy configured for interface")
	}

	// Calculate next rotation time
	nextRotation := uc.calculateNextRotation(policy)

	return &GetPolicyResponse{
		PolicyID:                    policy.ID,
		InterfaceID:                 policy.InterfaceID,
		SelectionStrategy:           policy.SelectionStrategy,
		PreferredCountries:          policy.PreferredCountries,
		ExcludeCountries:            policy.ExcludeCountries,
		EnableRotation:              policy.EnableRotation,
		RotationIntervalMinutes:     policy.RotationIntervalMinutes,
		LastRotation:                policy.LastRotation,
		NextRotation:                nextRotation,
		FallbackProviderID:          policy.FallbackProviderID,
		FallbackEnabled:             policy.FallbackEnabled,
		MaxAcceptableLatencyMs:      policy.MaxAcceptableLatencyMs,
		LatencyCheckIntervalMinutes: policy.LatencyCheckIntervalMinutes,
		CreatedAt:                   policy.CreatedAt,
		UpdatedAt:                   policy.UpdatedAt,
	}, nil
}

// calculateNextRotation calculates next rotation time based on policy
func (uc *GetRoutingPolicyUseCase) calculateNextRotation(
	policy *entities.RoutingPolicy,
) *time.Time {
	if !policy.EnableRotation {
		return nil
	}

	if policy.LastRotation == nil {
		return nil
	}

	nextRotation := policy.LastRotation.Add(
		time.Duration(policy.RotationIntervalMinutes) * time.Minute,
	)

	return &nextRotation
}

package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// PolicyUseCase handles policy-related business logic
type PolicyUseCase struct {
	policyRepo       repositories.PolicyRepository
	metricsCollector repositories.MetricsCollector
}

// NewPolicyUseCase creates a new PolicyUseCase instance
func NewPolicyUseCase(
	policyRepo repositories.PolicyRepository,
	metricsCollector repositories.MetricsCollector,
) *PolicyUseCase {
	return &PolicyUseCase{
		policyRepo:       policyRepo,
		metricsCollector: metricsCollector,
	}
}

// CreatePolicy creates a new policy
func (uc *PolicyUseCase) CreatePolicy(ctx context.Context, req *dto.CreatePolicyRequest) (*dto.PolicyResponse, error) {
	policy, err := req.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("failed to create policy entity: %w", err)
	}

	if err := policy.Validate(); err != nil {
		return nil, fmt.Errorf("policy validation failed: %w", err)
	}

	err = uc.policyRepo.Create(ctx, policy)
	if err != nil {
		return nil, fmt.Errorf("failed to create policy: %w", err)
	}

	return dto.FromPolicyEntity(policy), nil
}

// UpdatePolicy updates an existing policy
func (uc *PolicyUseCase) UpdatePolicy(ctx context.Context, req *dto.UpdatePolicyRequest) (*dto.PolicyResponse, error) {
	existing, err := uc.policyRepo.Get(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("policy not found: %w", err)
	}

	req.ApplyToEntity(existing)
	existing.UpdatedAt = time.Now()
	existing.Version++

	if err := existing.Validate(); err != nil {
		return nil, fmt.Errorf("policy validation failed: %w", err)
	}

	err = uc.policyRepo.Update(ctx, existing)
	if err != nil {
		return nil, fmt.Errorf("failed to update policy: %w", err)
	}

	return dto.FromPolicyEntity(existing), nil
}

// GetPolicy retrieves a policy by ID
func (uc *PolicyUseCase) GetPolicy(ctx context.Context, id entities.PolicyID) (*dto.PolicyResponse, error) {
	policy, err := uc.policyRepo.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("policy not found: %w", err)
	}

	return dto.FromPolicyEntity(policy), nil
}

// ListPolicies lists policies with filtering and pagination
func (uc *PolicyUseCase) ListPolicies(ctx context.Context, req *dto.PolicyListRequest) (*dto.PolicyListResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 50
	}

	filter := repositories.PolicyFilter{
		Enabled: req.Enabled,
	}

	policies, err := uc.policyRepo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list policies: %w", err)
	}

	// Simple pagination on results
	start := (req.Page - 1) * req.Limit
	end := start + req.Limit
	if end > len(policies) {
		end = len(policies)
	}
	if start > len(policies) {
		start = len(policies)
	}

	paginatedPolicies := policies[start:end]
	policyResponses := make([]dto.PolicyResponse, len(paginatedPolicies))
	for i, policy := range paginatedPolicies {
		policyResponses[i] = *dto.FromPolicyEntity(policy)
	}

	totalPages := (len(policies) + req.Limit - 1) / req.Limit

	return &dto.PolicyListResponse{
		Policies:   policyResponses,
		Total:      len(policies),
		Page:       req.Page,
		Limit:      req.Limit,
		TotalPages: totalPages,
	}, nil
}

// DeletePolicy deletes a policy
func (uc *PolicyUseCase) DeletePolicy(ctx context.Context, id entities.PolicyID) error {
	_, err := uc.policyRepo.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("policy not found: %w", err)
	}

	err = uc.policyRepo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete policy: %w", err)
	}

	return nil
}

// EvaluatePolicy evaluates a policy against context
func (uc *PolicyUseCase) EvaluatePolicy(ctx context.Context, req *dto.PolicyEvaluationRequest) (*dto.PolicyEvaluationResponse, error) {
	policy, err := uc.policyRepo.Get(ctx, req.PolicyID)
	if err != nil {
		return nil, fmt.Errorf("policy not found: %w", err)
	}

	result, err := policy.Evaluate(req.Context)
	if err != nil {
		return &dto.PolicyEvaluationResponse{
			Result:   false,
			PolicyID: req.PolicyID,
			Message:  err.Error(),
		}, nil
	}

	return &dto.PolicyEvaluationResponse{
		Result:   result,
		PolicyID: req.PolicyID,
		Message:  "Policy evaluation completed",
	}, nil
}

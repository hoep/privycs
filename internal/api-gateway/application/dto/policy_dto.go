package dto

import (
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// CreatePolicyRequest represents a request to create a new policy
type CreatePolicyRequest struct {
	Name        string                     `json:"name" validate:"required,min=1,max=255"`
	Description string                     `json:"description" validate:"max=1000"`
	Type        entities.PolicyType        `json:"type" validate:"required"`
	Effect      entities.PolicyEffect      `json:"effect" validate:"required"`
	Priority    int                        `json:"priority" validate:"min=1,max=1000"`
	Enabled     bool                       `json:"enabled"`
	Rules       []entities.PolicyRule      `json:"rules,omitempty"`
	Conditions  []entities.PolicyCondition `json:"conditions,omitempty"`
	Actions     []entities.PolicyAction    `json:"actions,omitempty"`
}

// UpdatePolicyRequest represents a request to update an existing policy
type UpdatePolicyRequest struct {
	ID          entities.PolicyID      `json:"id" validate:"required"`
	Name        *string                `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description *string                `json:"description,omitempty" validate:"omitempty,max=1000"`
	Type        *entities.PolicyType   `json:"type,omitempty" validate:"omitempty"`
	Effect      *entities.PolicyEffect `json:"effect,omitempty" validate:"omitempty"`
	Priority    *int                   `json:"priority,omitempty" validate:"omitempty,min=1,max=1000"`
	Enabled     *bool                  `json:"enabled,omitempty"`
	Expression  *string                `json:"expression,omitempty"`
	Version     int                    `json:"version" validate:"required,min=1"`
}

// ApplyToEntity applies update request to policy entity
func (r *UpdatePolicyRequest) ApplyToEntity(policy *entities.Policy) {
	if r.Name != nil {
		policy.Name = *r.Name
	}
	if r.Description != nil {
		policy.Description = *r.Description
	}
	if r.Type != nil {
		policy.Type = *r.Type
	}
	if r.Effect != nil {
		policy.Effect = *r.Effect
	}
	if r.Priority != nil {
		policy.Priority = *r.Priority
	}
	if r.Enabled != nil {
		policy.Enabled = *r.Enabled
	}
}

// PolicyResponse represents a policy in API responses
type PolicyResponse struct {
	ID          entities.PolicyID          `json:"id"`
	Name        string                     `json:"name"`
	Description string                     `json:"description"`
	Type        entities.PolicyType        `json:"type"`
	Effect      entities.PolicyEffect      `json:"effect"`
	Priority    int                        `json:"priority"`
	Enabled     bool                       `json:"enabled"`
	Rules       []entities.PolicyRule      `json:"rules"`
	Conditions  []entities.PolicyCondition `json:"conditions"`
	Actions     []entities.PolicyAction    `json:"actions"`
	CreatedAt   time.Time                  `json:"created_at"`
	UpdatedAt   time.Time                  `json:"updated_at"`
	Version     int                        `json:"version"`
}

// PolicyListRequest represents a request to list policies
type PolicyListRequest struct {
	Page      int    `json:"page" validate:"min=1"`
	Limit     int    `json:"limit" validate:"min=1,max=100"`
	Type      string `json:"type,omitempty"`
	Enabled   *bool  `json:"enabled,omitempty"`
	SortBy    string `json:"sort_by,omitempty"`
	SortOrder string `json:"sort_order,omitempty"`
}

// PolicyListResponse represents a policy list response
type PolicyListResponse struct {
	Policies   []PolicyResponse `json:"policies"`
	Total      int              `json:"total"`
	Page       int              `json:"page"`
	Limit      int              `json:"limit"`
	TotalPages int              `json:"total_pages"`
}

// PolicyEvaluationRequest represents a policy evaluation request
type PolicyEvaluationRequest struct {
	PolicyID entities.PolicyID      `json:"policy_id" validate:"required"`
	Context  entities.PolicyContext `json:"context" validate:"required"`
}

// PolicyEvaluationResponse represents a policy evaluation response
type PolicyEvaluationResponse struct {
	Result   bool                   `json:"result"`
	PolicyID entities.PolicyID      `json:"policy_id"`
	Message  string                 `json:"message,omitempty"`
	Details  map[string]interface{} `json:"details,omitempty"`
}

// PolicyContextRequest represents a request for policy context
type PolicyContextRequest struct {
	UserID      string `json:"user_id,omitempty"`
	RequestPath string `json:"request_path,omitempty"`
	RequestIP   string `json:"request_ip,omitempty"`
}

// PolicyPriorityUpdateRequest represents a request to update policy priorities
type PolicyPriorityUpdateRequest struct {
	Priorities map[entities.PolicyID]int `json:"priorities" validate:"required"`
}

// ToEntity converts CreatePolicyRequest to Policy entity
func (r *CreatePolicyRequest) ToEntity() (*entities.Policy, error) {
	policy, err := entities.NewPolicy(r.Name, r.Type, r.Effect)
	if err != nil {
		return nil, err
	}

	policy.Description = r.Description
	if r.Priority > 0 {
		policy.Priority = r.Priority
	}
	policy.Enabled = r.Enabled

	if r.Rules != nil {
		policy.Rules = r.Rules
	}

	if r.Conditions != nil {
		policy.Conditions = r.Conditions
	}

	if r.Actions != nil {
		policy.Actions = r.Actions
	}

	return policy, nil
}

// FromPolicyEntity converts Policy entity to PolicyResponse
func FromPolicyEntity(policy *entities.Policy) *PolicyResponse {
	return &PolicyResponse{
		ID:          policy.ID,
		Name:        policy.Name,
		Description: policy.Description,
		Type:        policy.Type,
		Effect:      policy.Effect,
		Priority:    policy.Priority,
		Enabled:     policy.Enabled,
		Rules:       policy.Rules,
		Conditions:  policy.Conditions,
		Actions:     policy.Actions,
		CreatedAt:   policy.CreatedAt,
		UpdatedAt:   policy.UpdatedAt,
		Version:     policy.Version,
	}
}

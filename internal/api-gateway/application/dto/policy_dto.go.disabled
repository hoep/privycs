package dto

import (
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// CreatePolicyRequest represents a request to create a new policy
type CreatePolicyRequest struct {
	Name        string                 `json:"name" validate:"required,min=1,max=255"`
	Description string                 `json:"description" validate:"max=1000"`
	Type        entities.PolicyType    `json:"type" validate:"required,oneof=authentication authorization rate_limiting ip_filtering geo_filtering time_window custom"`
	Effect      entities.PolicyEffect  `json:"effect" validate:"required,oneof=allow deny"`
	Priority    int                    `json:"priority" validate:"min=1,max=1000"`
	Enabled     bool                   `json:"enabled"`
	Expression  string                 `json:"expression" validate:"required,min=1,max=5000"`
	Conditions  map[string]interface{} `json:"conditions,omitempty"`
	Actions     map[string]interface{} `json:"actions,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
	ValidFrom   *time.Time             `json:"valid_from,omitempty"`
	ValidTo     *time.Time             `json:"valid_to,omitempty"`
}

// UpdatePolicyRequest represents a request to update an existing policy
type UpdatePolicyRequest struct {
	ID          entities.PolicyID      `json:"id" validate:"required"`
	Name        *string                `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description *string                `json:"description,omitempty" validate:"omitempty,max=1000"`
	Type        *entities.PolicyType   `json:"type,omitempty" validate:"omitempty,oneof=authentication authorization rate_limiting ip_filtering geo_filtering time_window custom"`
	Effect      *entities.PolicyEffect `json:"effect,omitempty" validate:"omitempty,oneof=allow deny"`
	Priority    *int                   `json:"priority,omitempty" validate:"omitempty,min=1,max=1000"`
	Enabled     *bool                  `json:"enabled,omitempty"`
	Expression  *string                `json:"expression,omitempty" validate:"omitempty,min=1,max=5000"`
	Conditions  map[string]interface{} `json:"conditions,omitempty"`
	Actions     map[string]interface{} `json:"actions,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
	ValidFrom   *time.Time             `json:"valid_from,omitempty"`
	ValidTo     *time.Time             `json:"valid_to,omitempty"`
	Version     int                    `json:"version" validate:"required,min=1"`
}

// PolicyResponse represents a policy in API responses
type PolicyResponse struct {
	ID              entities.PolicyID      `json:"id"`
	Name            string                 `json:"name"`
	Description     string                 `json:"description"`
	Type            entities.PolicyType    `json:"type"`
	Effect          entities.PolicyEffect  `json:"effect"`
	Priority        int                    `json:"priority"`
	Enabled         bool                   `json:"enabled"`
	Expression      string                 `json:"expression"`
	Conditions      map[string]interface{} `json:"conditions,omitempty"`
	Actions         map[string]interface{} `json:"actions,omitempty"`
	Tags            []string               `json:"tags,omitempty"`
	ValidFrom       *time.Time             `json:"valid_from,omitempty"`
	ValidTo         *time.Time             `json:"valid_to,omitempty"`
	EvaluationCount int64                  `json:"evaluation_count"`
	LastEvaluated   *time.Time             `json:"last_evaluated,omitempty"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
	Version         int                    `json:"version"`
}

// PolicyEvaluationRequest represents a request to evaluate a policy
type PolicyEvaluationRequest struct {
	PolicyID entities.PolicyID    `json:"policy_id,omitempty"`
	Context  PolicyContextRequest `json:"context" validate:"required"`
}

// PolicyContextRequest represents the context for policy evaluation
type PolicyContextRequest struct {
	UserID      string                 `json:"user_id,omitempty"`
	Email       string                 `json:"email,omitempty"`
	Roles       []string               `json:"roles,omitempty"`
	Permissions []string               `json:"permissions,omitempty"`
	IPAddress   string                 `json:"ip_address,omitempty"`
	UserAgent   string                 `json:"user_agent,omitempty"`
	Country     string                 `json:"country,omitempty"`
	City        string                 `json:"city,omitempty"`
	ISP         string                 `json:"isp,omitempty"`
	Latitude    float64                `json:"latitude,omitempty"`
	Longitude   float64                `json:"longitude,omitempty"`
	RequestPath string                 `json:"request_path,omitempty"`
	Method      string                 `json:"method,omitempty"`
	Headers     map[string]string      `json:"headers,omitempty"`
	QueryParams map[string]string      `json:"query_params,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
	SessionID   string                 `json:"session_id,omitempty"`
	DeviceID    string                 `json:"device_id,omitempty"`
	Custom      map[string]interface{} `json:"custom,omitempty"`
}

// PolicyEvaluationResponse represents the result of policy evaluation
type PolicyEvaluationResponse struct {
	PolicyID    entities.PolicyID      `json:"policy_id"`
	Allowed     bool                   `json:"allowed"`
	Effect      entities.PolicyEffect  `json:"effect"`
	Reason      string                 `json:"reason,omitempty"`
	Actions     map[string]interface{} `json:"actions,omitempty"`
	EvaluatedAt time.Time              `json:"evaluated_at"`
	Duration    time.Duration          `json:"duration"`
}

// PolicyListRequest represents a request to list policies with filtering
type PolicyListRequest struct {
	Type        entities.PolicyType   `json:"type,omitempty" validate:"omitempty,oneof=authentication authorization rate_limiting ip_filtering geo_filtering time_window custom"`
	Effect      entities.PolicyEffect `json:"effect,omitempty" validate:"omitempty,oneof=allow deny"`
	Enabled     *bool                 `json:"enabled,omitempty"`
	MinPriority int                   `json:"min_priority" validate:"min=1,max=1000"`
	MaxPriority int                   `json:"max_priority" validate:"min=1,max=1000"`
	Tags        []string              `json:"tags,omitempty"`
	Limit       int                   `json:"limit" validate:"min=1,max=1000"`
	Offset      int                   `json:"offset" validate:"min=0"`
	SortBy      string                `json:"sort_by" validate:"omitempty,oneof=name priority type created_at updated_at"`
	SortOrder   string                `json:"sort_order" validate:"omitempty,oneof=asc desc"`
}

// PolicyListResponse represents a paginated list of policies
type PolicyListResponse struct {
	Policies []PolicyResponse `json:"policies"`
	Total    int64            `json:"total"`
	Limit    int              `json:"limit"`
	Offset   int              `json:"offset"`
}

// PolicyStatsRequest represents a request for policy statistics
type PolicyStatsRequest struct {
	Type    entities.PolicyType `json:"type,omitempty"`
	Enabled *bool               `json:"enabled,omitempty"`
	From    *time.Time          `json:"from,omitempty"`
	To      *time.Time          `json:"to,omitempty"`
}

// PolicyStatsResponse represents policy evaluation statistics
type PolicyStatsResponse struct {
	TotalPolicies         int64                           `json:"total_policies"`
	EnabledPolicies       int64                           `json:"enabled_policies"`
	DisabledPolicies      int64                           `json:"disabled_policies"`
	ByType                map[entities.PolicyType]int64   `json:"by_type"`
	ByEffect              map[entities.PolicyEffect]int64 `json:"by_effect"`
	TotalEvaluations      int64                           `json:"total_evaluations"`
	AllowedEvaluations    int64                           `json:"allowed_evaluations"`
	DeniedEvaluations     int64                           `json:"denied_evaluations"`
	AverageEvaluationTime time.Duration                   `json:"average_evaluation_time"`
}

// PolicyTemplateRequest represents a request to create a policy from template
type PolicyTemplateRequest struct {
	TemplateID string                 `json:"template_id" validate:"required"`
	Name       string                 `json:"name" validate:"required,min=1,max=255"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
	Enabled    bool                   `json:"enabled"`
}

// PolicyTemplateResponse represents available policy templates
type PolicyTemplateResponse struct {
	ID          string                `json:"id"`
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Type        entities.PolicyType   `json:"type"`
	Parameters  []PolicyTemplateParam `json:"parameters"`
	Example     string                `json:"example"`
}

// PolicyTemplateParam represents a template parameter
type PolicyTemplateParam struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	Required    bool        `json:"required"`
	Default     interface{} `json:"default,omitempty"`
	Description string      `json:"description"`
	Options     []string    `json:"options,omitempty"`
}

// BulkPolicyRequest represents a request to perform bulk operations on policies
type BulkPolicyRequest struct {
	Operation string                `json:"operation" validate:"required,oneof=create update delete enable disable"`
	Policies  []CreatePolicyRequest `json:"policies,omitempty"`
	Updates   []UpdatePolicyRequest `json:"updates,omitempty"`
	IDs       []entities.PolicyID   `json:"ids,omitempty"`
}

// BulkPolicyResponse represents the result of bulk policy operations
type BulkPolicyResponse struct {
	Success    int                 `json:"success"`
	Failed     int                 `json:"failed"`
	Errors     []string            `json:"errors,omitempty"`
	CreatedIDs []entities.PolicyID `json:"created_ids,omitempty"`
}

// PolicyPriorityUpdateRequest represents a request to update policy priorities
type PolicyPriorityUpdateRequest struct {
	Priorities map[entities.PolicyID]int `json:"priorities" validate:"required"`
}

// ToEntity converts CreatePolicyRequest to Policy entity
func (r *CreatePolicyRequest) ToEntity() (*entities.Policy, error) {
	policy, err := entities.NewPolicy(r.Name, r.Type, r.Effect, r.Expression)
	if err != nil {
		return nil, err
	}

	policy.Description = r.Description
	policy.Priority = r.Priority
	policy.Enabled = r.Enabled
	policy.Tags = r.Tags
	policy.ValidFrom = r.ValidFrom
	policy.ValidTo = r.ValidTo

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
		ID:              policy.ID,
		Name:            policy.Name,
		Description:     policy.Description,
		Type:            policy.Type,
		Effect:          policy.Effect,
		Priority:        policy.Priority,
		Enabled:         policy.Enabled,
		Expression:      policy.Expression,
		Conditions:      policy.Conditions,
		Actions:         policy.Actions,
		Tags:            policy.Tags,
		ValidFrom:       policy.ValidFrom,
		ValidTo:         policy.ValidTo,
		EvaluationCount: policy.EvaluationCount,
		LastEvaluated:   policy.LastEvaluated,
		CreatedAt:       policy.CreatedAt,
		UpdatedAt:       policy.UpdatedAt,
		Version:         policy.Version,
	}
}

// ToEntity converts PolicyContextRequest to PolicyContext entity
func (r *PolicyContextRequest) ToEntity() entities.PolicyContext {
	return entities.PolicyContext{
		UserID:      r.UserID,
		Email:       r.Email,
		Roles:       r.Roles,
		Permissions: r.Permissions,
		IPAddress:   r.IPAddress,
		UserAgent:   r.UserAgent,
		Country:     r.Country,
		City:        r.City,
		ISP:         r.ISP,
		Latitude:    r.Latitude,
		Longitude:   r.Longitude,
		RequestPath: r.RequestPath,
		Method:      r.Method,
		Headers:     r.Headers,
		QueryParams: r.QueryParams,
		Timestamp:   r.Timestamp,
		SessionID:   r.SessionID,
		DeviceID:    r.DeviceID,
		Custom:      r.Custom,
	}
}

// ApplyToEntity applies UpdatePolicyRequest changes to Policy entity
func (r *UpdatePolicyRequest) ApplyToEntity(policy *entities.Policy) error {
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
	if r.Expression != nil {
		policy.Expression = *r.Expression
	}
	if r.Conditions != nil {
		policy.Conditions = r.Conditions
	}
	if r.Actions != nil {
		policy.Actions = r.Actions
	}
	if r.Tags != nil {
		policy.Tags = r.Tags
	}
	if r.ValidFrom != nil {
		policy.ValidFrom = r.ValidFrom
	}
	if r.ValidTo != nil {
		policy.ValidTo = r.ValidTo
	}

	policy.UpdatedAt = time.Now()
	policy.Version++

	return policy.Validate()
}

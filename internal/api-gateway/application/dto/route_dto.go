package dto

import (
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// CreateRouteRequest represents a request to create a new route
type CreateRouteRequest struct {
	Path        string                  `json:"path" validate:"required,min=1,max=255"`
	Method      entities.HTTPMethod     `json:"method" validate:"required,oneof=GET POST PUT PATCH DELETE HEAD OPTIONS"`
	Service     string                  `json:"service" validate:"required,min=1,max=100"`
	Description string                  `json:"description" validate:"max=500"`
	IsPublic    bool                    `json:"is_public"`
	Timeout     time.Duration           `json:"timeout" validate:"min=1s,max=300s"`
	Headers     map[string]string       `json:"headers,omitempty"`
	QueryParams map[string]string       `json:"query_params,omitempty"`
	Tags        []string                `json:"tags,omitempty"`
	RateLimit   *CreateRateLimitRequest `json:"rate_limit,omitempty"`
	Policies    []CreatePolicyRequest   `json:"policies,omitempty"`
}

// UpdateRouteRequest represents a request to update an existing route
type UpdateRouteRequest struct {
	ID          entities.RouteID        `json:"id" validate:"required"`
	Path        *string                 `json:"path,omitempty" validate:"omitempty,min=1,max=255"`
	Method      *entities.HTTPMethod    `json:"method,omitempty" validate:"omitempty,oneof=GET POST PUT PATCH DELETE HEAD OPTIONS"`
	Service     *string                 `json:"service,omitempty" validate:"omitempty,min=1,max=100"`
	Description *string                 `json:"description,omitempty" validate:"omitempty,max=500"`
	IsPublic    *bool                   `json:"is_public,omitempty"`
	Timeout     *time.Duration          `json:"timeout,omitempty" validate:"omitempty,min=1s,max=300s"`
	Headers     map[string]string       `json:"headers,omitempty"`
	QueryParams map[string]string       `json:"query_params,omitempty"`
	Tags        []string                `json:"tags,omitempty"`
	RateLimit   *UpdateRateLimitRequest `json:"rate_limit,omitempty"`
	Version     int                     `json:"version" validate:"required,min=1"`
}

// RouteResponse represents a route in API responses
type RouteResponse struct {
	ID          entities.RouteID    `json:"id"`
	Path        string              `json:"path"`
	Method      entities.HTTPMethod `json:"method"`
	Service     string              `json:"service"`
	Description string              `json:"description"`
	IsPublic    bool                `json:"is_public"`
	Timeout     time.Duration       `json:"timeout"`
	Headers     map[string]string   `json:"headers,omitempty"`
	QueryParams map[string]string   `json:"query_params,omitempty"`
	Tags        []string            `json:"tags,omitempty"`
	RateLimit   *RateLimitResponse  `json:"rate_limit,omitempty"`
	Policies    []PolicyResponse    `json:"policies,omitempty"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
	Version     int                 `json:"version"`
}

// RouteListRequest represents a request to list routes with filtering
type RouteListRequest struct {
	Service    string              `json:"service,omitempty"`
	IsPublic   *bool               `json:"is_public,omitempty"`
	Method     entities.HTTPMethod `json:"method,omitempty"`
	PathPrefix string              `json:"path_prefix,omitempty"`
	Tags       []string            `json:"tags,omitempty"`
	Limit      int                 `json:"limit" validate:"min=1,max=1000"`
	Offset     int                 `json:"offset" validate:"min=0"`
	SortBy     string              `json:"sort_by" validate:"omitempty,oneof=path method service created_at updated_at"`
	SortOrder  string              `json:"sort_order" validate:"omitempty,oneof=asc desc"`
}

// RouteListResponse represents a paginated list of routes
type RouteListResponse struct {
	Routes []RouteResponse `json:"routes"`
	Total  int64           `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}

// RouteMatchRequest represents a request to find matching routes
type RouteMatchRequest struct {
	Path   string `json:"path" validate:"required,min=1,max=255"`
	Method string `json:"method" validate:"required,oneof=GET POST PUT PATCH DELETE HEAD OPTIONS"`
}

// RouteMatchResponse represents the result of route matching
type RouteMatchResponse struct {
	Route   *RouteResponse `json:"route,omitempty"`
	Matched bool           `json:"matched"`
	Reason  string         `json:"reason,omitempty"`
}

// BulkRouteRequest represents a request to perform bulk operations on routes
type BulkRouteRequest struct {
	Operation string               `json:"operation" validate:"required,oneof=create update delete"`
	Routes    []CreateRouteRequest `json:"routes,omitempty"`
	Updates   []UpdateRouteRequest `json:"updates,omitempty"`
	IDs       []entities.RouteID   `json:"ids,omitempty"`
}

// BulkRouteResponse represents the result of bulk route operations
type BulkRouteResponse struct {
	Success    int                `json:"success"`
	Failed     int                `json:"failed"`
	Errors     []string           `json:"errors,omitempty"`
	CreatedIDs []entities.RouteID `json:"created_ids,omitempty"`
}

// ToEntity converts CreateRouteRequest to Route entity
func (r *CreateRouteRequest) ToEntity() (*entities.Route, error) {
	route, err := entities.NewRoute(r.Path, r.Method, r.Service)
	if err != nil {
		return nil, err
	}

	route.Description = r.Description
	route.IsPublic = r.IsPublic
	route.Tags = r.Tags

	if r.Timeout > 0 {
		route.Timeout = r.Timeout
	}

	if r.Headers != nil {
		route.Headers = r.Headers
	}

	if r.QueryParams != nil {
		route.QueryParams = r.QueryParams
	}

	// Convert rate limit if provided
	if r.RateLimit != nil {
		rateLimit, err := r.RateLimit.ToEntity()
		if err != nil {
			return nil, err
		}
		route.RateLimit = rateLimit
	}

	// Convert policies if provided
	for _, policyReq := range r.Policies {
		policy, err := policyReq.ToEntity()
		if err != nil {
			return nil, err
		}
		if err := route.AddPolicy(*policy); err != nil {
			return nil, err
		}
	}

	return route, nil
}

// FromEntity converts Route entity to RouteResponse
func FromRouteEntity(route *entities.Route) *RouteResponse {
	response := &RouteResponse{
		ID:          route.ID,
		Path:        route.Path,
		Method:      route.Method,
		Service:     route.Service,
		Description: route.Description,
		IsPublic:    route.IsPublic,
		Timeout:     route.Timeout,
		Headers:     route.Headers,
		QueryParams: route.QueryParams,
		Tags:        route.Tags,
		CreatedAt:   route.CreatedAt,
		UpdatedAt:   route.UpdatedAt,
		Version:     route.Version,
	}

	// Convert rate limit if present
	if route.RateLimit != nil {
		response.RateLimit = FromRateLimitEntity(route.RateLimit)
	}

	// Convert policies
	response.Policies = make([]PolicyResponse, len(route.Policies))
	for i, policy := range route.Policies {
		response.Policies[i] = *FromPolicyEntity(&policy)
	}

	return response
}

// ApplyToEntity applies UpdateRouteRequest changes to Route entity
func (r *UpdateRouteRequest) ApplyToEntity(route *entities.Route) error {
	if r.Path != nil {
		route.Path = *r.Path
	}
	if r.Method != nil {
		route.Method = *r.Method
	}
	if r.Service != nil {
		route.Service = *r.Service
	}
	if r.Description != nil {
		route.Description = *r.Description
	}
	if r.IsPublic != nil {
		route.IsPublic = *r.IsPublic
	}
	if r.Timeout != nil {
		route.Timeout = *r.Timeout
	}
	if r.Headers != nil {
		route.Headers = r.Headers
	}
	if r.QueryParams != nil {
		route.QueryParams = r.QueryParams
	}
	if r.Tags != nil {
		route.Tags = r.Tags
	}

	// Update rate limit if provided
	if r.RateLimit != nil {
		if r.RateLimit.Remove {
			route.RateLimit = nil
		} else {
			rateLimit, err := r.RateLimit.ToEntity()
			if err != nil {
				return err
			}
			route.RateLimit = rateLimit
		}
	}

	route.UpdatedAt = time.Now()
	route.Version++

	return route.Validate()
}

package dto

import (
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// CreateRateLimitRequest represents a request to create a rate limit
type CreateRateLimitRequest struct {
	Key        entities.RateLimitKey      `json:"key" validate:"required,min=1,max=255"`
	Limit      int64                      `json:"limit" validate:"required,min=1,max=1000000"`
	Window     time.Duration              `json:"window" validate:"required,min=1s,max=24h"`
	Strategy   entities.RateLimitStrategy `json:"strategy" validate:"required,oneof=fixed_window sliding_window token_bucket leaky_bucket"`
	BurstSize  *int64                     `json:"burst_size,omitempty" validate:"omitempty,min=1"`
	RefillRate *int64                     `json:"refill_rate,omitempty" validate:"omitempty,min=1"`
}

// UpdateRateLimitRequest represents a request to update a rate limit
type UpdateRateLimitRequest struct {
	Key        *entities.RateLimitKey      `json:"key,omitempty"`
	Limit      *int64                      `json:"limit,omitempty" validate:"omitempty,min=1,max=1000000"`
	Window     *time.Duration              `json:"window,omitempty" validate:"omitempty,min=1s,max=24h"`
	Strategy   *entities.RateLimitStrategy `json:"strategy,omitempty" validate:"omitempty,oneof=fixed_window sliding_window token_bucket leaky_bucket"`
	BurstSize  *int64                      `json:"burst_size,omitempty" validate:"omitempty,min=1"`
	RefillRate *int64                      `json:"refill_rate,omitempty" validate:"omitempty,min=1"`
	Remove     bool                        `json:"remove"`
}

// RateLimitResponse represents a rate limit in API responses
type RateLimitResponse struct {
	ID           string                     `json:"id"`
	Key          entities.RateLimitKey      `json:"key"`
	Limit        int64                      `json:"limit"`
	Window       time.Duration              `json:"window"`
	Current      int64                      `json:"current"`
	Strategy     entities.RateLimitStrategy `json:"strategy"`
	BurstSize    int64                      `json:"burst_size"`
	RefillRate   int64                      `json:"refill_rate"`
	LastRefill   time.Time                  `json:"last_refill"`
	Tokens       float64                    `json:"tokens"`
	WindowStart  time.Time                  `json:"window_start"`
	Blocked      bool                       `json:"blocked"`
	BlockedUntil time.Time                  `json:"blocked_until,omitempty"`
	CreatedAt    time.Time                  `json:"created_at"`
	UpdatedAt    time.Time                  `json:"updated_at"`
}

// RateLimitStatusResponse represents the current status of a rate limit
type RateLimitStatusResponse struct {
	Key          entities.RateLimitKey `json:"key"`
	Limit        int64                 `json:"limit"`
	Remaining    int64                 `json:"remaining"`
	ResetAt      time.Time             `json:"reset_at"`
	Blocked      bool                  `json:"blocked"`
	BlockedUntil time.Time             `json:"blocked_until,omitempty"`
}

// RateLimitCheckRequest represents a request to check rate limit
type RateLimitCheckRequest struct {
	Key   entities.RateLimitKey `json:"key" validate:"required"`
	Count int64                 `json:"count" validate:"min=1,max=1000"`
}

// RateLimitCheckResponse represents the result of rate limit check
type RateLimitCheckResponse struct {
	Allowed    bool                    `json:"allowed"`
	Status     RateLimitStatusResponse `json:"status"`
	Reason     string                  `json:"reason,omitempty"`
	RetryAfter time.Duration           `json:"retry_after,omitempty"`
}

// RateLimitResetRequest represents a request to reset rate limit
type RateLimitResetRequest struct {
	Key entities.RateLimitKey `json:"key" validate:"required"`
}

// RateLimitBlockRequest represents a request to block a rate limit key
type RateLimitBlockRequest struct {
	Key      entities.RateLimitKey `json:"key" validate:"required"`
	Duration time.Duration         `json:"duration" validate:"required,min=1s,max=24h"`
	Reason   string                `json:"reason" validate:"max=500"`
}

// RateLimitListRequest represents a request to list rate limits with filtering
type RateLimitListRequest struct {
	KeyPrefix string `json:"key_prefix,omitempty"`
	Strategy  string `json:"strategy,omitempty" validate:"omitempty,oneof=fixed_window sliding_window token_bucket leaky_bucket"`
	Blocked   *bool  `json:"blocked,omitempty"`
	Limit     int    `json:"limit" validate:"min=1,max=1000"`
	Offset    int    `json:"offset" validate:"min=0"`
	SortBy    string `json:"sort_by" validate:"omitempty,oneof=key limit current created_at updated_at"`
	SortOrder string `json:"sort_order" validate:"omitempty,oneof=asc desc"`
}

// RateLimitListResponse represents a paginated list of rate limits
type RateLimitListResponse struct {
	RateLimits []RateLimitResponse `json:"rate_limits"`
	Total      int64               `json:"total"`
	Limit      int                 `json:"limit"`
	Offset     int                 `json:"offset"`
}

// BulkRateLimitRequest represents a request to perform bulk operations on rate limits
type BulkRateLimitRequest struct {
	Operation   string                   `json:"operation" validate:"required,oneof=create update delete reset block"`
	RateLimits  []CreateRateLimitRequest `json:"rate_limits,omitempty"`
	Updates     []UpdateRateLimitRequest `json:"updates,omitempty"`
	Keys        []entities.RateLimitKey  `json:"keys,omitempty"`
	BlockConfig *RateLimitBlockRequest   `json:"block_config,omitempty"`
}

// BulkRateLimitResponse represents the result of bulk rate limit operations
type BulkRateLimitResponse struct {
	Success     int                     `json:"success"`
	Failed      int                     `json:"failed"`
	Errors      []string                `json:"errors,omitempty"`
	CreatedKeys []entities.RateLimitKey `json:"created_keys,omitempty"`
}

// ToEntity converts CreateRateLimitRequest to RateLimit entity
func (r *CreateRateLimitRequest) ToEntity() (*entities.RateLimit, error) {
	rateLimit, err := entities.NewRateLimit(r.Key, r.Limit, r.Window, r.Strategy)
	if err != nil {
		return nil, err
	}

	if r.BurstSize != nil {
		rateLimit.BurstSize = *r.BurstSize
	}

	if r.RefillRate != nil {
		rateLimit.RefillRate = *r.RefillRate
	}

	return rateLimit, nil
}

// ToEntity converts UpdateRateLimitRequest to RateLimit entity for updates
func (r *UpdateRateLimitRequest) ToEntity() (*entities.RateLimit, error) {
	if r.Key == nil || r.Limit == nil || r.Window == nil || r.Strategy == nil {
		return nil, nil // Partial update, handled differently
	}

	rateLimit, err := entities.NewRateLimit(*r.Key, *r.Limit, *r.Window, *r.Strategy)
	if err != nil {
		return nil, err
	}

	if r.BurstSize != nil {
		rateLimit.BurstSize = *r.BurstSize
	}

	if r.RefillRate != nil {
		rateLimit.RefillRate = *r.RefillRate
	}

	return rateLimit, nil
}

// FromRateLimitEntity converts RateLimit entity to RateLimitResponse
func FromRateLimitEntity(rateLimit *entities.RateLimit) *RateLimitResponse {
	return &RateLimitResponse{
		ID:           rateLimit.ID,
		Key:          rateLimit.Key,
		Limit:        rateLimit.Limit,
		Window:       rateLimit.Window,
		Current:      rateLimit.Current,
		Strategy:     rateLimit.Strategy,
		BurstSize:    rateLimit.BurstSize,
		RefillRate:   rateLimit.RefillRate,
		LastRefill:   rateLimit.LastRefill,
		Tokens:       rateLimit.Tokens,
		WindowStart:  rateLimit.WindowStart,
		Blocked:      rateLimit.Blocked,
		BlockedUntil: rateLimit.BlockedUntil,
		CreatedAt:    rateLimit.CreatedAt,
		UpdatedAt:    rateLimit.UpdatedAt,
	}
}

// FromRateLimitStatus converts RateLimitStatus to RateLimitStatusResponse
func FromRateLimitStatus(status entities.RateLimitStatus) RateLimitStatusResponse {
	return RateLimitStatusResponse{
		Key:          status.Key,
		Limit:        status.Limit,
		Remaining:    status.Remaining,
		ResetAt:      status.ResetAt,
		Blocked:      status.Blocked,
		BlockedUntil: status.BlockedUntil,
	}
}

// ApplyToEntity applies UpdateRateLimitRequest changes to RateLimit entity
func (r *UpdateRateLimitRequest) ApplyToEntity(rateLimit *entities.RateLimit) error {
	if r.Limit != nil {
		rateLimit.Limit = *r.Limit
	}
	if r.Window != nil {
		rateLimit.Window = *r.Window
	}
	if r.Strategy != nil {
		rateLimit.Strategy = *r.Strategy
	}
	if r.BurstSize != nil {
		rateLimit.BurstSize = *r.BurstSize
	}
	if r.RefillRate != nil {
		rateLimit.RefillRate = *r.RefillRate
	}

	rateLimit.UpdatedAt = time.Now()
	return rateLimit.Validate()
}

package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// RateLimitUseCase handles rate limiting business logic with ULTRATHINK performance
type RateLimitUseCase struct {
	rateLimitRepo    repositories.RateLimitRepository
	auditLogger      repositories.AuditLogger
	eventPublisher   repositories.EventPublisher
	cacheManager     repositories.CacheManager
	metricsCollector repositories.MetricsCollector
	store            *entities.RateLimitStore
}

// NewRateLimitUseCase creates a new rate limit use case
func NewRateLimitUseCase(
	rateLimitRepo repositories.RateLimitRepository,
	auditLogger repositories.AuditLogger,
	eventPublisher repositories.EventPublisher,
	cacheManager repositories.CacheManager,
	metricsCollector repositories.MetricsCollector,
) *RateLimitUseCase {
	return &RateLimitUseCase{
		rateLimitRepo:    rateLimitRepo,
		auditLogger:      auditLogger,
		eventPublisher:   eventPublisher,
		cacheManager:     cacheManager,
		metricsCollector: metricsCollector,
		store:            entities.NewRateLimitStore(),
	}
}

// CheckRateLimit checks if a request is allowed under rate limiting
func (uc *RateLimitUseCase) CheckRateLimit(ctx context.Context, req *dto.RateLimitCheckRequest) (*dto.RateLimitCheckResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("rate_limit.check", time.Since(start))
	}()

	// Set default count
	count := req.Count
	if count <= 0 {
		count = 1
	}

	// Get or create rate limit
	rateLimit, err := uc.getRateLimit(ctx, req.Key)
	if err != nil {
		uc.metricsCollector.RecordError("rate_limit.check", err)
		return nil, fmt.Errorf("failed to get rate limit: %w", err)
	}

	// Check if request is allowed
	allowed, err := rateLimit.Allow(count)
	if err != nil {
		uc.metricsCollector.RecordError("rate_limit.check", err)
		return &dto.RateLimitCheckResponse{
			Allowed: false,
			Status:  dto.FromRateLimitStatus(rateLimit.GetStatus()),
			Reason:  err.Error(),
		}, nil
	}

	// Update rate limit in repository
	if err := uc.rateLimitRepo.Update(ctx, rateLimit); err != nil {
		uc.metricsCollector.RecordError("rate_limit.check", err)
		return nil, fmt.Errorf("failed to update rate limit: %w", err)
	}

	response := &dto.RateLimitCheckResponse{
		Allowed: allowed,
		Status:  dto.FromRateLimitStatus(rateLimit.GetStatus()),
	}

	if !allowed {
		response.Reason = "Rate limit exceeded"
		// Calculate retry after based on strategy
		switch rateLimit.Strategy {
		case entities.StrategyFixedWindow:
			response.RetryAfter = rateLimit.WindowStart.Add(rateLimit.Window).Sub(time.Now())
		case entities.StrategySlidingWindow:
			response.RetryAfter = time.Minute // Default sliding window retry
		case entities.StrategyTokenBucket, entities.StrategyLeakyBucket:
			if rateLimit.RefillRate > 0 {
				tokensNeeded := float64(count) - rateLimit.Tokens
				response.RetryAfter = time.Duration(tokensNeeded/float64(rateLimit.RefillRate)) * time.Second
			}
		}

		// Publish rate limit exceeded event
		event := repositories.DomainEvent{
			ID:        generateEventID(),
			Type:      "rate_limit.exceeded",
			Entity:    "rate_limit",
			EntityID:  string(req.Key),
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"key":         req.Key,
				"limit":       rateLimit.Limit,
				"current":     rateLimit.Current,
				"retry_after": response.RetryAfter.Seconds(),
			},
		}
		uc.eventPublisher.Publish(ctx, event)
	}

	// Cache rate limit status
	cacheKey := fmt.Sprintf("rate_limit:status:%s", req.Key)
	uc.cacheManager.Set(ctx, cacheKey, response.Status, 30*time.Second)

	uc.metricsCollector.RecordSuccess("rate_limit.check")
	return response, nil
}

// CreateRateLimit creates a new rate limit configuration
func (uc *RateLimitUseCase) CreateRateLimit(ctx context.Context, req *dto.CreateRateLimitRequest) (*dto.RateLimitResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("rate_limit.create", time.Since(start))
	}()

	// Convert DTO to entity
	rateLimit, err := req.ToEntity()
	if err != nil {
		uc.metricsCollector.RecordError("rate_limit.create", err)
		return nil, fmt.Errorf("invalid rate limit data: %w", err)
	}

	// Check for existing rate limit
	existing, err := uc.rateLimitRepo.Get(ctx, req.Key)
	if err == nil && existing != nil {
		err := fmt.Errorf("rate limit already exists for key: %s", req.Key)
		uc.metricsCollector.RecordError("rate_limit.create", err)
		return nil, err
	}

	// Create rate limit
	if err := uc.rateLimitRepo.Create(ctx, rateLimit); err != nil {
		uc.metricsCollector.RecordError("rate_limit.create", err)
		return nil, fmt.Errorf("failed to create rate limit: %w", err)
	}

	// Clear cache
	uc.cacheManager.Delete(ctx, fmt.Sprintf("rate_limit:%s", req.Key))

	// Audit logging
	uc.auditLogger.LogCreate(ctx, "rate_limit", rateLimit.ID, req)

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "rate_limit.created",
		Entity:    "rate_limit",
		EntityID:  string(req.Key),
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"key":      req.Key,
			"limit":    req.Limit,
			"window":   req.Window,
			"strategy": req.Strategy,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("rate_limit.create")
	return dto.FromRateLimitEntity(rateLimit), nil
}

// GetRateLimit retrieves a rate limit by key
func (uc *RateLimitUseCase) GetRateLimit(ctx context.Context, key entities.RateLimitKey) (*dto.RateLimitResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("rate_limit.get", time.Since(start))
	}()

	rateLimit, err := uc.getRateLimit(ctx, key)
	if err != nil {
		uc.metricsCollector.RecordError("rate_limit.get", err)
		return nil, fmt.Errorf("failed to get rate limit: %w", err)
	}

	// Audit logging
	uc.auditLogger.LogRead(ctx, "rate_limit", string(key))

	uc.metricsCollector.RecordSuccess("rate_limit.get")
	return dto.FromRateLimitEntity(rateLimit), nil
}

// GetRateLimitStatus gets the current status of a rate limit
func (uc *RateLimitUseCase) GetRateLimitStatus(ctx context.Context, key entities.RateLimitKey) (*dto.RateLimitStatusResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("rate_limit.get_status", time.Since(start))
	}()

	// Check cache first
	cacheKey := fmt.Sprintf("rate_limit:status:%s", key)
	if cached, err := uc.cacheManager.Get(ctx, cacheKey); err == nil {
		if status, ok := cached.(dto.RateLimitStatusResponse); ok {
			uc.metricsCollector.RecordSuccess("rate_limit.get_status")
			return &status, nil
		}
	}

	// Get from repository
	status, err := uc.rateLimitRepo.GetStatus(ctx, key)
	if err != nil {
		uc.metricsCollector.RecordError("rate_limit.get_status", err)
		return nil, fmt.Errorf("failed to get rate limit status: %w", err)
	}

	response := dto.FromRateLimitStatus(*status)

	// Cache status
	uc.cacheManager.Set(ctx, cacheKey, response, 30*time.Second)

	uc.metricsCollector.RecordSuccess("rate_limit.get_status")
	return &response, nil
}

// ResetRateLimit resets the counters for a rate limit
func (uc *RateLimitUseCase) ResetRateLimit(ctx context.Context, req *dto.RateLimitResetRequest) error {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("rate_limit.reset", time.Since(start))
	}()

	// Reset counter in repository
	if err := uc.rateLimitRepo.ResetCounter(ctx, req.Key); err != nil {
		uc.metricsCollector.RecordError("rate_limit.reset", err)
		return fmt.Errorf("failed to reset rate limit: %w", err)
	}

	// Clear cache
	uc.cacheManager.Delete(ctx, fmt.Sprintf("rate_limit:%s", req.Key))
	uc.cacheManager.Delete(ctx, fmt.Sprintf("rate_limit:status:%s", req.Key))

	// Audit logging
	uc.auditLogger.LogUpdate(ctx, "rate_limit", string(req.Key), req)

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "rate_limit.reset",
		Entity:    "rate_limit",
		EntityID:  string(req.Key),
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"key": req.Key,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("rate_limit.reset")
	return nil
}

// BlockRateLimit temporarily blocks a rate limit key
func (uc *RateLimitUseCase) BlockRateLimit(ctx context.Context, req *dto.RateLimitBlockRequest) error {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("rate_limit.block", time.Since(start))
	}()

	// Get existing rate limit
	rateLimit, err := uc.getRateLimit(ctx, req.Key)
	if err != nil {
		uc.metricsCollector.RecordError("rate_limit.block", err)
		return fmt.Errorf("failed to get rate limit: %w", err)
	}

	// Block the rate limit
	rateLimit.Block(req.Duration)

	// Update in repository
	if err := uc.rateLimitRepo.Update(ctx, rateLimit); err != nil {
		uc.metricsCollector.RecordError("rate_limit.block", err)
		return fmt.Errorf("failed to block rate limit: %w", err)
	}

	// Clear cache
	uc.cacheManager.Delete(ctx, fmt.Sprintf("rate_limit:%s", req.Key))
	uc.cacheManager.Delete(ctx, fmt.Sprintf("rate_limit:status:%s", req.Key))

	// Audit logging
	uc.auditLogger.LogUpdate(ctx, "rate_limit", string(req.Key), req)

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "rate_limit.blocked",
		Entity:    "rate_limit",
		EntityID:  string(req.Key),
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"key":      req.Key,
			"duration": req.Duration.Seconds(),
			"reason":   req.Reason,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("rate_limit.block")
	return nil
}

// ListRateLimits retrieves rate limits with filtering and pagination
func (uc *RateLimitUseCase) ListRateLimits(ctx context.Context, req *dto.RateLimitListRequest) (*dto.RateLimitListResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("rate_limit.list", time.Since(start))
	}()

	// Set defaults
	if req.Limit <= 0 {
		req.Limit = 50
	}
	if req.SortBy == "" {
		req.SortBy = "created_at"
	}
	if req.SortOrder == "" {
		req.SortOrder = "desc"
	}

	// This is a simplified implementation - in a real scenario,
	// you would implement proper filtering in the repository
	rateLimits := make([]*entities.RateLimit, 0)
	total := int64(0)

	// Convert to DTOs
	rateLimitResponses := make([]dto.RateLimitResponse, len(rateLimits))
	for i, rateLimit := range rateLimits {
		rateLimitResponses[i] = *dto.FromRateLimitEntity(rateLimit)
	}

	response := &dto.RateLimitListResponse{
		RateLimits: rateLimitResponses,
		Total:      total,
		Limit:      req.Limit,
		Offset:     req.Offset,
	}

	// Audit logging
	uc.auditLogger.LogQuery(ctx, "rate_limit", req, len(rateLimits))

	uc.metricsCollector.RecordSuccess("rate_limit.list")
	return response, nil
}

// CleanupExpiredRateLimits removes expired rate limits
func (uc *RateLimitUseCase) CleanupExpiredRateLimits(ctx context.Context, before time.Time) (int64, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("rate_limit.cleanup", time.Since(start))
	}()

	deletedCount, err := uc.rateLimitRepo.CleanupExpired(ctx, before)
	if err != nil {
		uc.metricsCollector.RecordError("rate_limit.cleanup", err)
		return 0, fmt.Errorf("failed to cleanup expired rate limits: %w", err)
	}

	// Clear cache
	uc.cacheManager.Clear(ctx)

	// In-memory store cleanup
	cleanedCount := uc.store.CleanupExpired(time.Since(before))

	// Audit logging
	uc.auditLogger.LogDelete(ctx, "rate_limit", "expired", map[string]interface{}{
		"before":        before,
		"deleted_count": deletedCount,
		"cleaned_count": cleanedCount,
	})

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "rate_limits.cleaned_up",
		Entity:    "rate_limit",
		EntityID:  "cleanup",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"deleted_count": deletedCount,
			"cleaned_count": cleanedCount,
			"before":        before,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("rate_limit.cleanup")
	return deletedCount, nil
}

// BulkOperateRateLimits performs bulk operations on rate limits
func (uc *RateLimitUseCase) BulkOperateRateLimits(ctx context.Context, req *dto.BulkRateLimitRequest) (*dto.BulkRateLimitResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("rate_limit.bulk_operate", time.Since(start))
	}()

	response := &dto.BulkRateLimitResponse{
		CreatedKeys: make([]entities.RateLimitKey, 0),
		Errors:      make([]string, 0),
	}

	switch req.Operation {
	case "create":
		for _, rateLimitReq := range req.RateLimits {
			rateLimit, err := rateLimitReq.ToEntity()
			if err != nil {
				response.Failed++
				response.Errors = append(response.Errors, fmt.Sprintf("invalid rate limit %s: %v", rateLimitReq.Key, err))
				continue
			}

			if err := uc.rateLimitRepo.Create(ctx, rateLimit); err != nil {
				response.Failed++
				response.Errors = append(response.Errors, fmt.Sprintf("failed to create rate limit %s: %v", rateLimitReq.Key, err))
				continue
			}

			response.Success++
			response.CreatedKeys = append(response.CreatedKeys, rateLimitReq.Key)
		}

	case "reset":
		for _, key := range req.Keys {
			if err := uc.rateLimitRepo.ResetCounter(ctx, key); err != nil {
				response.Failed++
				response.Errors = append(response.Errors, fmt.Sprintf("failed to reset rate limit %s: %v", key, err))
				continue
			}
			response.Success++
		}

	case "block":
		if req.BlockConfig == nil {
			return nil, fmt.Errorf("block configuration required for block operation")
		}
		for _, key := range req.Keys {
			rateLimit, err := uc.getRateLimit(ctx, key)
			if err != nil {
				response.Failed++
				response.Errors = append(response.Errors, fmt.Sprintf("failed to get rate limit %s: %v", key, err))
				continue
			}

			rateLimit.Block(req.BlockConfig.Duration)
			if err := uc.rateLimitRepo.Update(ctx, rateLimit); err != nil {
				response.Failed++
				response.Errors = append(response.Errors, fmt.Sprintf("failed to block rate limit %s: %v", key, err))
				continue
			}
			response.Success++
		}

	case "delete":
		for _, key := range req.Keys {
			if err := uc.rateLimitRepo.Delete(ctx, key); err != nil {
				response.Failed++
				response.Errors = append(response.Errors, fmt.Sprintf("failed to delete rate limit %s: %v", key, err))
				continue
			}
			response.Success++
		}

	default:
		return nil, fmt.Errorf("invalid operation: %s", req.Operation)
	}

	// Clear cache
	uc.cacheManager.Clear(ctx)

	// Audit logging
	uc.auditLogger.LogUpdate(ctx, "rate_limit", "bulk_operate", req)

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      fmt.Sprintf("rate_limits.bulk_%s", req.Operation),
		Entity:    "rate_limit",
		EntityID:  "bulk",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"operation": req.Operation,
			"success":   response.Success,
			"failed":    response.Failed,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("rate_limit.bulk_operate")
	return response, nil
}

// Helper methods

func (uc *RateLimitUseCase) getRateLimit(ctx context.Context, key entities.RateLimitKey) (*entities.RateLimit, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("rate_limit:%s", key)
	if cached, err := uc.cacheManager.Get(ctx, cacheKey); err == nil {
		if rateLimit, ok := cached.(*entities.RateLimit); ok {
			return rateLimit, nil
		}
	}

	// Get from repository
	rateLimit, err := uc.rateLimitRepo.Get(ctx, key)
	if err != nil {
		// If not found, create default rate limit
		rateLimit, err = entities.NewRateLimit(key, 100, time.Minute, entities.StrategyTokenBucket)
		if err != nil {
			return nil, err
		}

		// Create in repository
		if err := uc.rateLimitRepo.Create(ctx, rateLimit); err != nil {
			return nil, err
		}
	}

	// Cache result
	uc.cacheManager.Set(ctx, cacheKey, rateLimit, 5*time.Minute)

	return rateLimit, nil
}

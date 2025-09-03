package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// PolicyUseCase handles policy-related business logic with Zero-Trust evaluation
type PolicyUseCase struct {
	policyRepo       repositories.PolicyRepository
	auditLogger      repositories.AuditLogger
	eventPublisher   repositories.EventPublisher
	cacheManager     repositories.CacheManager
	metricsCollector repositories.MetricsCollector
	evaluator        *PolicyEvaluator
}

// PolicyEvaluator handles policy evaluation logic
type PolicyEvaluator struct {
	geoLocationService GeoLocationService
	ipAnalyzer         IPAnalyzer
}

// GeoLocationService interface for geo-location lookups
type GeoLocationService interface {
	GetLocation(ip string) (*GeoLocation, error)
}

// IPAnalyzer interface for IP analysis
type IPAnalyzer interface {
	IsTorNode(ip string) bool
	IsVPN(ip string) bool
	IsProxy(ip string) bool
	GetRiskScore(ip string) float64
}

// GeoLocation represents geographical location data
type GeoLocation struct {
	Country   string  `json:"country"`
	City      string  `json:"city"`
	ISP       string  `json:"isp"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// NewPolicyUseCase creates a new policy use case
func NewPolicyUseCase(
	policyRepo repositories.PolicyRepository,
	auditLogger repositories.AuditLogger,
	eventPublisher repositories.EventPublisher,
	cacheManager repositories.CacheManager,
	metricsCollector repositories.MetricsCollector,
	geoService GeoLocationService,
	ipAnalyzer IPAnalyzer,
) *PolicyUseCase {
	return &PolicyUseCase{
		policyRepo:       policyRepo,
		auditLogger:      auditLogger,
		eventPublisher:   eventPublisher,
		cacheManager:     cacheManager,
		metricsCollector: metricsCollector,
		evaluator: &PolicyEvaluator{
			geoLocationService: geoService,
			ipAnalyzer:         ipAnalyzer,
		},
	}
}

// CreatePolicy creates a new policy with ULTRATHINK validation
func (uc *PolicyUseCase) CreatePolicy(ctx context.Context, req *dto.CreatePolicyRequest) (*dto.PolicyResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("policy.create", time.Since(start))
	}()

	// Convert DTO to entity
	policy, err := req.ToEntity()
	if err != nil {
		uc.metricsCollector.RecordError("policy.create", err)
		return nil, fmt.Errorf("invalid policy data: %w", err)
	}

	// Check for duplicate policy names
	existing, err := uc.policyRepo.GetByName(ctx, policy.Name)
	if err == nil && existing != nil {
		err := fmt.Errorf("policy with name '%s' already exists", policy.Name)
		uc.metricsCollector.RecordError("policy.create", err)
		return nil, err
	}

	// Validate policy expression syntax
	if err := uc.validatePolicyExpression(policy.Expression); err != nil {
		uc.metricsCollector.RecordError("policy.create", err)
		return nil, fmt.Errorf("invalid policy expression: %w", err)
	}

	// Create policy
	if err := uc.policyRepo.Create(ctx, policy); err != nil {
		uc.metricsCollector.RecordError("policy.create", err)
		return nil, fmt.Errorf("failed to create policy: %w", err)
	}

	// Clear cache
	uc.cacheManager.Delete(ctx, "policies:all")
	uc.cacheManager.Delete(ctx, fmt.Sprintf("policies:type:%s", policy.Type))

	// Audit logging
	uc.auditLogger.LogCreate(ctx, "policy", string(policy.ID), req)

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "policy.created",
		Entity:    "policy",
		EntityID:  string(policy.ID),
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"policy_id": policy.ID,
			"name":      policy.Name,
			"type":      policy.Type,
			"effect":    policy.Effect,
			"priority":  policy.Priority,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("policy.create")
	return dto.FromPolicyEntity(policy), nil
}

// GetPolicy retrieves a policy by ID with caching
func (uc *PolicyUseCase) GetPolicy(ctx context.Context, id entities.PolicyID) (*dto.PolicyResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("policy.get", time.Since(start))
	}()

	// Check cache first
	cacheKey := fmt.Sprintf("policy:%s", id)
	if cached, err := uc.cacheManager.Get(ctx, cacheKey); err == nil {
		if policy, ok := cached.(*entities.Policy); ok {
			uc.metricsCollector.RecordSuccess("policy.get")
			return dto.FromPolicyEntity(policy), nil
		}
	}

	// Get from repository
	policy, err := uc.policyRepo.Get(ctx, id)
	if err != nil {
		uc.metricsCollector.RecordError("policy.get", err)
		return nil, fmt.Errorf("failed to get policy: %w", err)
	}

	// Cache result
	uc.cacheManager.Set(ctx, cacheKey, policy, 15*time.Minute)

	// Audit logging
	uc.auditLogger.LogRead(ctx, "policy", string(id))

	uc.metricsCollector.RecordSuccess("policy.get")
	return dto.FromPolicyEntity(policy), nil
}

// UpdatePolicy updates an existing policy with optimistic locking
func (uc *PolicyUseCase) UpdatePolicy(ctx context.Context, req *dto.UpdatePolicyRequest) (*dto.PolicyResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("policy.update", time.Since(start))
	}()

	// Get existing policy
	existing, err := uc.policyRepo.Get(ctx, req.ID)
	if err != nil {
		uc.metricsCollector.RecordError("policy.update", err)
		return nil, fmt.Errorf("failed to get existing policy: %w", err)
	}

	// Check version for optimistic locking
	if existing.Version != req.Version {
		err := fmt.Errorf("version mismatch: expected %d, got %d", existing.Version, req.Version)
		uc.metricsCollector.RecordError("policy.update", err)
		return nil, err
	}

	// Apply updates
	if err := req.ApplyToEntity(existing); err != nil {
		uc.metricsCollector.RecordError("policy.update", err)
		return nil, fmt.Errorf("failed to apply updates: %w", err)
	}

	// Validate updated expression if changed
	if req.Expression != nil {
		if err := uc.validatePolicyExpression(*req.Expression); err != nil {
			uc.metricsCollector.RecordError("policy.update", err)
			return nil, fmt.Errorf("invalid policy expression: %w", err)
		}
	}

	// Update in repository
	if err := uc.policyRepo.Update(ctx, existing); err != nil {
		uc.metricsCollector.RecordError("policy.update", err)
		return nil, fmt.Errorf("failed to update policy: %w", err)
	}

	// Clear cache
	uc.cacheManager.Delete(ctx, fmt.Sprintf("policy:%s", req.ID))
	uc.cacheManager.Delete(ctx, "policies:all")
	uc.cacheManager.Delete(ctx, fmt.Sprintf("policies:type:%s", existing.Type))

	// Audit logging
	uc.auditLogger.LogUpdate(ctx, "policy", string(req.ID), req)

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "policy.updated",
		Entity:    "policy",
		EntityID:  string(req.ID),
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"policy_id": req.ID,
			"version":   existing.Version,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("policy.update")
	return dto.FromPolicyEntity(existing), nil
}

// DeletePolicy deletes a policy by ID
func (uc *PolicyUseCase) DeletePolicy(ctx context.Context, id entities.PolicyID) error {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("policy.delete", time.Since(start))
	}()

	// Get policy for audit
	policy, err := uc.policyRepo.Get(ctx, id)
	if err != nil {
		uc.metricsCollector.RecordError("policy.delete", err)
		return fmt.Errorf("failed to get policy for deletion: %w", err)
	}

	// Delete from repository
	if err := uc.policyRepo.Delete(ctx, id); err != nil {
		uc.metricsCollector.RecordError("policy.delete", err)
		return fmt.Errorf("failed to delete policy: %w", err)
	}

	// Clear cache
	uc.cacheManager.Delete(ctx, fmt.Sprintf("policy:%s", id))
	uc.cacheManager.Delete(ctx, "policies:all")
	uc.cacheManager.Delete(ctx, fmt.Sprintf("policies:type:%s", policy.Type))

	// Audit logging
	uc.auditLogger.LogDelete(ctx, "policy", string(id))

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "policy.deleted",
		Entity:    "policy",
		EntityID:  string(id),
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"policy_id": id,
			"name":      policy.Name,
			"type":      policy.Type,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("policy.delete")
	return nil
}

// ListPolicies retrieves policies with filtering and pagination
func (uc *PolicyUseCase) ListPolicies(ctx context.Context, req *dto.PolicyListRequest) (*dto.PolicyListResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("policy.list", time.Since(start))
	}()

	// Set defaults
	if req.Limit <= 0 {
		req.Limit = 50
	}
	if req.SortBy == "" {
		req.SortBy = "priority"
	}
	if req.SortOrder == "" {
		req.SortOrder = "asc"
	}

	// Build filter
	filter := repositories.PolicyFilter{
		Type:        req.Type,
		Effect:      req.Effect,
		Enabled:     req.Enabled,
		MinPriority: req.MinPriority,
		MaxPriority: req.MaxPriority,
		Tags:        req.Tags,
		Limit:       req.Limit,
		Offset:      req.Offset,
		SortBy:      req.SortBy,
		SortOrder:   req.SortOrder,
	}

	// Check cache for common queries
	cacheKey := fmt.Sprintf("policies:list:%s:%d:%d", req.Type, req.Limit, req.Offset)
	if req.Type != "" && req.Enabled == nil {
		if cached, err := uc.cacheManager.Get(ctx, cacheKey); err == nil {
			if response, ok := cached.(*dto.PolicyListResponse); ok {
				uc.metricsCollector.RecordSuccess("policy.list")
				return response, nil
			}
		}
	}

	// Get from repository
	policies, err := uc.policyRepo.List(ctx, filter)
	if err != nil {
		uc.metricsCollector.RecordError("policy.list", err)
		return nil, fmt.Errorf("failed to list policies: %w", err)
	}

	// Get total count
	total, err := uc.policyRepo.Count(ctx, filter)
	if err != nil {
		uc.metricsCollector.RecordError("policy.list", err)
		return nil, fmt.Errorf("failed to count policies: %w", err)
	}

	// Convert to DTOs
	policyResponses := make([]dto.PolicyResponse, len(policies))
	for i, policy := range policies {
		policyResponses[i] = *dto.FromPolicyEntity(policy)
	}

	response := &dto.PolicyListResponse{
		Policies: policyResponses,
		Total:    total,
		Limit:    req.Limit,
		Offset:   req.Offset,
	}

	// Cache common queries
	if req.Type != "" && req.Enabled == nil {
		uc.cacheManager.Set(ctx, cacheKey, response, 10*time.Minute)
	}

	// Audit logging
	uc.auditLogger.LogQuery(ctx, "policy", filter, len(policies))

	uc.metricsCollector.RecordSuccess("policy.list")
	return response, nil
}

// EvaluatePolicy evaluates a single policy against a context
func (uc *PolicyUseCase) EvaluatePolicy(ctx context.Context, req *dto.PolicyEvaluationRequest) (*dto.PolicyEvaluationResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("policy.evaluate", time.Since(start))
	}()

	// Get policy
	policy, err := uc.policyRepo.Get(ctx, req.PolicyID)
	if err != nil {
		uc.metricsCollector.RecordError("policy.evaluate", err)
		return nil, fmt.Errorf("failed to get policy: %w", err)
	}

	// Check if policy is enabled
	if !policy.Enabled {
		response := &dto.PolicyEvaluationResponse{
			PolicyID:    req.PolicyID,
			Allowed:     true,
			Effect:      entities.PolicyEffectAllow,
			Reason:      "Policy is disabled",
			EvaluatedAt: time.Now(),
			Duration:    time.Since(start),
		}
		uc.metricsCollector.RecordSuccess("policy.evaluate")
		return response, nil
	}

	// Convert context
	context := req.Context.ToEntity()

	// Enhance context with geo-location data
	if context.IPAddress != "" && uc.evaluator.geoLocationService != nil {
		if geo, err := uc.evaluator.geoLocationService.GetLocation(context.IPAddress); err == nil {
			context.Country = geo.Country
			context.City = geo.City
			context.ISP = geo.ISP
			context.Latitude = geo.Latitude
			context.Longitude = geo.Longitude
		}
	}

	// Evaluate policy
	allowed, err := policy.Evaluate(context)
	if err != nil {
		uc.metricsCollector.RecordError("policy.evaluate", err)
		return nil, fmt.Errorf("policy evaluation failed: %w", err)
	}

	// Update policy evaluation stats
	policy.EvaluationCount++
	now := time.Now()
	policy.LastEvaluated = &now
	policy.UpdatedAt = now

	// Update in repository (async to avoid blocking)
	go func() {
		updateCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		uc.policyRepo.Update(updateCtx, policy)
	}()

	response := &dto.PolicyEvaluationResponse{
		PolicyID:    req.PolicyID,
		Allowed:     allowed,
		Effect:      policy.Effect,
		EvaluatedAt: now,
		Duration:    time.Since(start),
	}

	if !allowed {
		response.Reason = fmt.Sprintf("Policy '%s' denied access", policy.Name)
	} else {
		response.Reason = fmt.Sprintf("Policy '%s' allowed access", policy.Name)
	}

	// Add actions if policy has them
	if policy.Actions != nil && len(policy.Actions) > 0 {
		response.Actions = policy.Actions
	}

	// Audit logging
	uc.auditLogger.LogRead(ctx, "policy", string(req.PolicyID))

	// Publish evaluation event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "policy.evaluated",
		Entity:    "policy",
		EntityID:  string(req.PolicyID),
		Timestamp: now,
		UserID:    context.UserID,
		Data: map[string]interface{}{
			"policy_id": req.PolicyID,
			"allowed":   allowed,
			"effect":    policy.Effect,
			"reason":    response.Reason,
			"duration":  response.Duration.Milliseconds(),
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("policy.evaluate")
	return response, nil
}

// EvaluatePolicies evaluates multiple policies against a context
func (uc *PolicyUseCase) EvaluatePolicies(ctx context.Context, policyIDs []entities.PolicyID, context dto.PolicyContextRequest) (bool, string, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("policy.evaluate_multiple", time.Since(start))
	}()

	if len(policyIDs) == 0 {
		// No policies means allow by default for public resources
		uc.metricsCollector.RecordSuccess("policy.evaluate_multiple")
		return true, "No policies to evaluate", nil
	}

	// Convert context
	evalContext := context.ToEntity()

	// Enhance context with geo-location data
	if evalContext.IPAddress != "" && uc.evaluator.geoLocationService != nil {
		if geo, err := uc.evaluator.geoLocationService.GetLocation(evalContext.IPAddress); err == nil {
			evalContext.Country = geo.Country
			evalContext.City = geo.City
			evalContext.ISP = geo.ISP
			evalContext.Latitude = geo.Latitude
			evalContext.Longitude = geo.Longitude
		}
	}

	// Get all policies
	policies := make([]*entities.Policy, 0, len(policyIDs))
	for _, id := range policyIDs {
		policy, err := uc.policyRepo.Get(ctx, id)
		if err != nil {
			uc.metricsCollector.RecordError("policy.evaluate_multiple", err)
			return false, fmt.Sprintf("Failed to get policy %s", id), err
		}
		if policy.Enabled {
			policies = append(policies, policy)
		}
	}

	// Sort policies by priority (ascending - lower number = higher priority)
	// This is a simplified sort - in production use sort.Slice
	for i := 0; i < len(policies)-1; i++ {
		for j := i + 1; j < len(policies); j++ {
			if policies[i].Priority > policies[j].Priority {
				policies[i], policies[j] = policies[j], policies[i]
			}
		}
	}

	// Evaluate policies in priority order
	for _, policy := range policies {
		allowed, err := policy.Evaluate(evalContext)
		if err != nil {
			uc.metricsCollector.RecordError("policy.evaluate_multiple", err)
			return false, fmt.Sprintf("Policy evaluation error: %v", err), err
		}

		// Update policy stats (async)
		go func(p *entities.Policy) {
			p.EvaluationCount++
			now := time.Now()
			p.LastEvaluated = &now
			updateCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			uc.policyRepo.Update(updateCtx, p)
		}(policy)

		// If policy denies, return immediately (fail-fast)
		if policy.Effect == entities.PolicyEffectDeny && !allowed {
			reason := fmt.Sprintf("Policy '%s' denied access", policy.Name)

			// Publish deny event
			event := repositories.DomainEvent{
				ID:        generateEventID(),
				Type:      "policy.access_denied",
				Entity:    "policy",
				EntityID:  string(policy.ID),
				Timestamp: time.Now(),
				UserID:    evalContext.UserID,
				Data: map[string]interface{}{
					"policy_id":   policy.ID,
					"policy_name": policy.Name,
					"reason":      reason,
					"ip_address":  evalContext.IPAddress,
					"user_agent":  evalContext.UserAgent,
				},
			}
			uc.eventPublisher.Publish(ctx, event)

			uc.metricsCollector.RecordSuccess("policy.evaluate_multiple")
			return false, reason, nil
		}

		// If policy allows and is allow effect, continue to next policy
		if policy.Effect == entities.PolicyEffectAllow && allowed {
			continue
		}
	}

	// If we get here, all policies passed
	uc.metricsCollector.RecordSuccess("policy.evaluate_multiple")
	return true, "All policies passed", nil
}

// UpdatePolicyPriorities updates the priorities of multiple policies
func (uc *PolicyUseCase) UpdatePolicyPriorities(ctx context.Context, req *dto.PolicyPriorityUpdateRequest) error {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("policy.update_priorities", time.Since(start))
	}()

	if err := uc.policyRepo.UpdatePriorities(ctx, req.Priorities); err != nil {
		uc.metricsCollector.RecordError("policy.update_priorities", err)
		return fmt.Errorf("failed to update policy priorities: %w", err)
	}

	// Clear cache
	uc.cacheManager.Clear(ctx)

	// Audit logging
	uc.auditLogger.LogUpdate(ctx, "policy", "priorities", req)

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "policies.priorities_updated",
		Entity:    "policy",
		EntityID:  "priorities",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"count": len(req.Priorities),
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("policy.update_priorities")
	return nil
}

// Helper methods

func (uc *PolicyUseCase) validatePolicyExpression(expression string) error {
	// Simplified expression validation - in production, use proper expression parser
	if len(expression) == 0 {
		return fmt.Errorf("expression cannot be empty")
	}

	if len(expression) > 5000 {
		return fmt.Errorf("expression too long: %d characters (max 5000)", len(expression))
	}

	// Basic syntax checks - in production, implement proper validation
	invalidChars := []string{"<script>", "</script>", "<?php", "eval(", "exec("}
	for _, invalid := range invalidChars {
		if len(expression) >= len(invalid) {
			for i := 0; i <= len(expression)-len(invalid); i++ {
				if expression[i:i+len(invalid)] == invalid {
					return fmt.Errorf("invalid character sequence detected: %s", invalid)
				}
			}
		}
	}

	return nil
}

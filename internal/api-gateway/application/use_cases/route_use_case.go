package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// RouteUseCase handles route-related business logic with ULTRATHINK security
type RouteUseCase struct {
	routeRepo        repositories.RouteRepository
	auditLogger      repositories.AuditLogger
	eventPublisher   repositories.EventPublisher
	cacheManager     repositories.CacheManager
	metricsCollector repositories.MetricsCollector
}

// NewRouteUseCase creates a new route use case
func NewRouteUseCase(
	routeRepo repositories.RouteRepository,
	auditLogger repositories.AuditLogger,
	eventPublisher repositories.EventPublisher,
	cacheManager repositories.CacheManager,
	metricsCollector repositories.MetricsCollector,
) *RouteUseCase {
	return &RouteUseCase{
		routeRepo:        routeRepo,
		auditLogger:      auditLogger,
		eventPublisher:   eventPublisher,
		cacheManager:     cacheManager,
		metricsCollector: metricsCollector,
	}
}

// CreateRoute creates a new route with ULTRATHINK validation
func (uc *RouteUseCase) CreateRoute(ctx context.Context, req *dto.CreateRouteRequest) (*dto.RouteResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("route.create", time.Since(start))
	}()

	// Convert DTO to entity
	route, err := req.ToEntity()
	if err != nil {
		uc.metricsCollector.RecordError("route.create", err)
		return nil, fmt.Errorf("invalid route data: %w", err)
	}

	// Check for duplicate routes
	existing, err := uc.routeRepo.GetByPathAndMethod(ctx, route.Path, route.Method)
	if err == nil && existing != nil {
		err := fmt.Errorf("route already exists: %s %s", route.Method, route.Path)
		uc.metricsCollector.RecordError("route.create", err)
		return nil, err
	}

	// Create route
	if err := uc.routeRepo.Create(ctx, route); err != nil {
		uc.metricsCollector.RecordError("route.create", err)
		return nil, fmt.Errorf("failed to create route: %w", err)
	}

	// Clear cache
	uc.cacheManager.Delete(ctx, "routes:all")
	uc.cacheManager.Delete(ctx, fmt.Sprintf("routes:service:%s", route.Service))

	// Audit logging
	uc.auditLogger.LogCreate(ctx, "route", string(route.ID), req)

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "route.created",
		Entity:    "route",
		EntityID:  string(route.ID),
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"route_id": route.ID,
			"path":     route.Path,
			"method":   route.Method,
			"service":  route.Service,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("route.create")
	return dto.FromRouteEntity(route), nil
}

// GetRoute retrieves a route by ID with caching
func (uc *RouteUseCase) GetRoute(ctx context.Context, id entities.RouteID) (*dto.RouteResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("route.get", time.Since(start))
	}()

	// Check cache first
	cacheKey := fmt.Sprintf("route:%s", id)
	if cached, err := uc.cacheManager.Get(ctx, cacheKey); err == nil {
		if route, ok := cached.(*entities.Route); ok {
			uc.metricsCollector.RecordSuccess("route.get")
			return dto.FromRouteEntity(route), nil
		}
	}

	// Get from repository
	route, err := uc.routeRepo.Get(ctx, id)
	if err != nil {
		uc.metricsCollector.RecordError("route.get", err)
		return nil, fmt.Errorf("failed to get route: %w", err)
	}

	// Cache result
	uc.cacheManager.Set(ctx, cacheKey, route, 10*time.Minute)

	// Audit logging
	uc.auditLogger.LogRead(ctx, "route", string(id))

	uc.metricsCollector.RecordSuccess("route.get")
	return dto.FromRouteEntity(route), nil
}

// UpdateRoute updates an existing route with optimistic locking
func (uc *RouteUseCase) UpdateRoute(ctx context.Context, req *dto.UpdateRouteRequest) (*dto.RouteResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("route.update", time.Since(start))
	}()

	// Get existing route
	existing, err := uc.routeRepo.Get(ctx, req.ID)
	if err != nil {
		uc.metricsCollector.RecordError("route.update", err)
		return nil, fmt.Errorf("failed to get existing route: %w", err)
	}

	// Check version for optimistic locking
	if existing.Version != req.Version {
		err := fmt.Errorf("version mismatch: expected %d, got %d", existing.Version, req.Version)
		uc.metricsCollector.RecordError("route.update", err)
		return nil, err
	}

	// Apply updates
	if err := req.ApplyToEntity(existing); err != nil {
		uc.metricsCollector.RecordError("route.update", err)
		return nil, fmt.Errorf("failed to apply updates: %w", err)
	}

	// Update in repository
	if err := uc.routeRepo.Update(ctx, existing); err != nil {
		uc.metricsCollector.RecordError("route.update", err)
		return nil, fmt.Errorf("failed to update route: %w", err)
	}

	// Clear cache
	uc.cacheManager.Delete(ctx, fmt.Sprintf("route:%s", req.ID))
	uc.cacheManager.Delete(ctx, "routes:all")
	uc.cacheManager.Delete(ctx, fmt.Sprintf("routes:service:%s", existing.Service))

	// Audit logging
	uc.auditLogger.LogUpdate(ctx, "route", string(req.ID), req)

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "route.updated",
		Entity:    "route",
		EntityID:  string(req.ID),
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"route_id": req.ID,
			"version":  existing.Version,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("route.update")
	return dto.FromRouteEntity(existing), nil
}

// DeleteRoute deletes a route by ID
func (uc *RouteUseCase) DeleteRoute(ctx context.Context, id entities.RouteID) error {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("route.delete", time.Since(start))
	}()

	// Get route for audit
	route, err := uc.routeRepo.Get(ctx, id)
	if err != nil {
		uc.metricsCollector.RecordError("route.delete", err)
		return fmt.Errorf("failed to get route for deletion: %w", err)
	}

	// Delete from repository
	if err := uc.routeRepo.Delete(ctx, id); err != nil {
		uc.metricsCollector.RecordError("route.delete", err)
		return fmt.Errorf("failed to delete route: %w", err)
	}

	// Clear cache
	uc.cacheManager.Delete(ctx, fmt.Sprintf("route:%s", id))
	uc.cacheManager.Delete(ctx, "routes:all")
	uc.cacheManager.Delete(ctx, fmt.Sprintf("routes:service:%s", route.Service))

	// Audit logging
	uc.auditLogger.LogDelete(ctx, "route", string(id))

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "route.deleted",
		Entity:    "route",
		EntityID:  string(id),
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"route_id": id,
			"path":     route.Path,
			"method":   route.Method,
			"service":  route.Service,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("route.delete")
	return nil
}

// ListRoutes retrieves routes with filtering and pagination
func (uc *RouteUseCase) ListRoutes(ctx context.Context, req *dto.RouteListRequest) (*dto.RouteListResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("route.list", time.Since(start))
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

	// Build filter
	filter := repositories.RouteFilter{
		Service:    req.Service,
		IsPublic:   req.IsPublic,
		Method:     req.Method,
		PathPrefix: req.PathPrefix,
		Tags:       req.Tags,
		Limit:      req.Limit,
		Offset:     req.Offset,
		SortBy:     req.SortBy,
		SortOrder:  req.SortOrder,
	}

	// Check cache for common queries
	cacheKey := fmt.Sprintf("routes:list:%s:%d:%d", req.Service, req.Limit, req.Offset)
	if req.Service != "" && req.IsPublic == nil && req.Method == "" {
		if cached, err := uc.cacheManager.Get(ctx, cacheKey); err == nil {
			if response, ok := cached.(*dto.RouteListResponse); ok {
				uc.metricsCollector.RecordSuccess("route.list")
				return response, nil
			}
		}
	}

	// Get from repository
	routes, err := uc.routeRepo.List(ctx, filter)
	if err != nil {
		uc.metricsCollector.RecordError("route.list", err)
		return nil, fmt.Errorf("failed to list routes: %w", err)
	}

	// Get total count
	total, err := uc.routeRepo.Count(ctx, filter)
	if err != nil {
		uc.metricsCollector.RecordError("route.list", err)
		return nil, fmt.Errorf("failed to count routes: %w", err)
	}

	// Convert to DTOs
	routeResponses := make([]dto.RouteResponse, len(routes))
	for i, route := range routes {
		routeResponses[i] = *dto.FromRouteEntity(route)
	}

	response := &dto.RouteListResponse{
		Routes: routeResponses,
		Total:  total,
		Limit:  req.Limit,
		Offset: req.Offset,
	}

	// Cache common queries
	if req.Service != "" && req.IsPublic == nil && req.Method == "" {
		uc.cacheManager.Set(ctx, cacheKey, response, 5*time.Minute)
	}

	// Audit logging
	uc.auditLogger.LogQuery(ctx, "route", filter, len(routes))

	uc.metricsCollector.RecordSuccess("route.list")
	return response, nil
}

// FindMatchingRoute finds the best matching route for a request
func (uc *RouteUseCase) FindMatchingRoute(ctx context.Context, req *dto.RouteMatchRequest) (*dto.RouteMatchResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("route.match", time.Since(start))
	}()

	// Check cache first
	cacheKey := fmt.Sprintf("route:match:%s:%s", req.Method, req.Path)
	if cached, err := uc.cacheManager.Get(ctx, cacheKey); err == nil {
		if response, ok := cached.(*dto.RouteMatchResponse); ok {
			uc.metricsCollector.RecordSuccess("route.match")
			return response, nil
		}
	}

	// Find matching routes
	matches, err := uc.routeRepo.FindMatching(ctx, req.Path, req.Method)
	if err != nil {
		uc.metricsCollector.RecordError("route.match", err)
		return nil, fmt.Errorf("failed to find matching routes: %w", err)
	}

	response := &dto.RouteMatchResponse{
		Matched: false,
		Reason:  "No matching route found",
	}

	if len(matches) > 0 {
		// Return the first match (highest priority)
		route := matches[0]
		response.Matched = true
		response.Route = dto.FromRouteEntity(route)
		response.Reason = "Route matched successfully"
	}

	// Cache result
	uc.cacheManager.Set(ctx, cacheKey, response, 2*time.Minute)

	// Audit logging
	uc.auditLogger.LogQuery(ctx, "route", req, len(matches))

	uc.metricsCollector.RecordSuccess("route.match")
	return response, nil
}

// BulkCreateRoutes creates multiple routes in a transaction
func (uc *RouteUseCase) BulkCreateRoutes(ctx context.Context, req *dto.BulkRouteRequest) (*dto.BulkRouteResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("route.bulk_create", time.Since(start))
	}()

	if req.Operation != "create" {
		err := fmt.Errorf("invalid operation: %s", req.Operation)
		uc.metricsCollector.RecordError("route.bulk_create", err)
		return nil, err
	}

	response := &dto.BulkRouteResponse{
		CreatedIDs: make([]entities.RouteID, 0),
		Errors:     make([]string, 0),
	}

	// Convert DTOs to entities
	routes := make([]*entities.Route, 0, len(req.Routes))
	for _, routeReq := range req.Routes {
		route, err := routeReq.ToEntity()
		if err != nil {
			response.Failed++
			response.Errors = append(response.Errors, fmt.Sprintf("invalid route %s %s: %v", routeReq.Method, routeReq.Path, err))
			continue
		}
		routes = append(routes, route)
	}

	// Bulk create
	if len(routes) > 0 {
		if err := uc.routeRepo.BulkCreate(ctx, routes); err != nil {
			uc.metricsCollector.RecordError("route.bulk_create", err)
			return nil, fmt.Errorf("failed to bulk create routes: %w", err)
		}

		// Update response
		response.Success = len(routes)
		for _, route := range routes {
			response.CreatedIDs = append(response.CreatedIDs, route.ID)
		}

		// Clear cache
		uc.cacheManager.Clear(ctx)

		// Audit logging
		uc.auditLogger.LogCreate(ctx, "route", "bulk", req)

		// Publish event
		event := repositories.DomainEvent{
			ID:        generateEventID(),
			Type:      "routes.bulk_created",
			Entity:    "route",
			EntityID:  "bulk",
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"count": len(routes),
			},
		}
		uc.eventPublisher.Publish(ctx, event)
	}

	uc.metricsCollector.RecordSuccess("route.bulk_create")
	return response, nil
}

// Helper function to generate event IDs
func generateEventID() string {
	return fmt.Sprintf("event_%d", time.Now().UnixNano())
}

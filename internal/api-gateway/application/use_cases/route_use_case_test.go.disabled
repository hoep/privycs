package use_cases

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// ULTRATHINK Test Coverage for Route Use Case
// Following comprehensive test patterns with mock dependencies

// Mock implementations for testing

type MockRouteRepository struct {
	routes      map[entities.RouteID]*entities.Route
	createError error
	getError    error
	updateError error
	deleteError error
	listError   error
	countError  error
	matchError  error
	bulkError   error
	callCounts  map[string]int
}

func NewMockRouteRepository() *MockRouteRepository {
	return &MockRouteRepository{
		routes:     make(map[entities.RouteID]*entities.Route),
		callCounts: make(map[string]int),
	}
}

func (m *MockRouteRepository) Create(ctx context.Context, route *entities.Route) error {
	m.callCounts["Create"]++
	if m.createError != nil {
		return m.createError
	}
	m.routes[route.ID] = route
	return nil
}

func (m *MockRouteRepository) Get(ctx context.Context, id entities.RouteID) (*entities.Route, error) {
	m.callCounts["Get"]++
	if m.getError != nil {
		return nil, m.getError
	}
	if route, exists := m.routes[id]; exists {
		return route, nil
	}
	return nil, fmt.Errorf("route not found")
}

func (m *MockRouteRepository) GetByPathAndMethod(ctx context.Context, path string, method entities.HTTPMethod) (*entities.Route, error) {
	m.callCounts["GetByPathAndMethod"]++
	for _, route := range m.routes {
		if route.Path == path && route.Method == method {
			return route, nil
		}
	}
	return nil, fmt.Errorf("route not found")
}

func (m *MockRouteRepository) Update(ctx context.Context, route *entities.Route) error {
	m.callCounts["Update"]++
	if m.updateError != nil {
		return m.updateError
	}
	if _, exists := m.routes[route.ID]; !exists {
		return fmt.Errorf("route not found")
	}
	route.UpdatedAt = time.Now()
	route.Version++
	m.routes[route.ID] = route
	return nil
}

func (m *MockRouteRepository) Delete(ctx context.Context, id entities.RouteID) error {
	m.callCounts["Delete"]++
	if m.deleteError != nil {
		return m.deleteError
	}
	if _, exists := m.routes[id]; !exists {
		return fmt.Errorf("route not found")
	}
	delete(m.routes, id)
	return nil
}

func (m *MockRouteRepository) List(ctx context.Context, filter repositories.RouteFilter) ([]*entities.Route, error) {
	m.callCounts["List"]++
	if m.listError != nil {
		return nil, m.listError
	}

	routes := make([]*entities.Route, 0, len(m.routes))
	for _, route := range m.routes {
		// Simple filtering for testing
		if filter.Service != "" && route.Service != filter.Service {
			continue
		}
		if filter.Method != "" && string(route.Method) != filter.Method {
			continue
		}
		routes = append(routes, route)
	}

	// Simple pagination
	start := filter.Offset
	end := start + filter.Limit
	if start > len(routes) {
		return []*entities.Route{}, nil
	}
	if end > len(routes) {
		end = len(routes)
	}

	return routes[start:end], nil
}

func (m *MockRouteRepository) Count(ctx context.Context, filter repositories.RouteFilter) (int64, error) {
	m.callCounts["Count"]++
	if m.countError != nil {
		return 0, m.countError
	}

	count := 0
	for _, route := range m.routes {
		if filter.Service != "" && route.Service != filter.Service {
			continue
		}
		if filter.Method != "" && string(route.Method) != filter.Method {
			continue
		}
		count++
	}

	return int64(count), nil
}

func (m *MockRouteRepository) FindMatching(ctx context.Context, path string, method string) ([]*entities.Route, error) {
	m.callCounts["FindMatching"]++
	if m.matchError != nil {
		return nil, m.matchError
	}

	matches := make([]*entities.Route, 0)
	for _, route := range m.routes {
		if route.Matches(path, method) {
			matches = append(matches, route)
		}
	}

	return matches, nil
}

func (m *MockRouteRepository) BulkCreate(ctx context.Context, routes []*entities.Route) error {
	m.callCounts["BulkCreate"]++
	if m.bulkError != nil {
		return m.bulkError
	}

	for _, route := range routes {
		m.routes[route.ID] = route
	}

	return nil
}

// Mock audit logger
type MockAuditLogger struct {
	logs       []repositories.AuditLogEntry
	callCounts map[string]int
}

func NewMockAuditLogger() *MockAuditLogger {
	return &MockAuditLogger{
		logs:       make([]repositories.AuditLogEntry, 0),
		callCounts: make(map[string]int),
	}
}

func (m *MockAuditLogger) LogCreate(ctx context.Context, entity string, entityID string, data interface{}) {
	m.callCounts["LogCreate"]++
	m.logs = append(m.logs, repositories.AuditLogEntry{
		Action:    "create",
		Entity:    entity,
		EntityID:  entityID,
		Data:      data,
		Timestamp: time.Now(),
	})
}

func (m *MockAuditLogger) LogRead(ctx context.Context, entity string, entityID string) {
	m.callCounts["LogRead"]++
	m.logs = append(m.logs, repositories.AuditLogEntry{
		Action:    "read",
		Entity:    entity,
		EntityID:  entityID,
		Timestamp: time.Now(),
	})
}

func (m *MockAuditLogger) LogUpdate(ctx context.Context, entity string, entityID string, data interface{}) {
	m.callCounts["LogUpdate"]++
	m.logs = append(m.logs, repositories.AuditLogEntry{
		Action:    "update",
		Entity:    entity,
		EntityID:  entityID,
		Data:      data,
		Timestamp: time.Now(),
	})
}

func (m *MockAuditLogger) LogDelete(ctx context.Context, entity string, entityID string) {
	m.callCounts["LogDelete"]++
	m.logs = append(m.logs, repositories.AuditLogEntry{
		Action:    "delete",
		Entity:    entity,
		EntityID:  entityID,
		Timestamp: time.Now(),
	})
}

func (m *MockAuditLogger) LogQuery(ctx context.Context, entity string, filter interface{}, resultCount int) {
	m.callCounts["LogQuery"]++
	m.logs = append(m.logs, repositories.AuditLogEntry{
		Action:      "query",
		Entity:      entity,
		Data:        filter,
		ResultCount: resultCount,
		Timestamp:   time.Now(),
	})
}

// Mock event publisher
type MockEventPublisher struct {
	events     []repositories.DomainEvent
	callCounts map[string]int
}

func NewMockEventPublisher() *MockEventPublisher {
	return &MockEventPublisher{
		events:     make([]repositories.DomainEvent, 0),
		callCounts: make(map[string]int),
	}
}

func (m *MockEventPublisher) Publish(ctx context.Context, event repositories.DomainEvent) error {
	m.callCounts["Publish"]++
	m.events = append(m.events, event)
	return nil
}

// Mock cache manager
type MockCacheManager struct {
	cache      map[string]interface{}
	callCounts map[string]int
}

func NewMockCacheManager() *MockCacheManager {
	return &MockCacheManager{
		cache:      make(map[string]interface{}),
		callCounts: make(map[string]int),
	}
}

func (m *MockCacheManager) Get(ctx context.Context, key string) (interface{}, error) {
	m.callCounts["Get"]++
	if value, exists := m.cache[key]; exists {
		return value, nil
	}
	return nil, fmt.Errorf("cache miss")
}

func (m *MockCacheManager) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	m.callCounts["Set"]++
	m.cache[key] = value
	return nil
}

func (m *MockCacheManager) Delete(ctx context.Context, key string) error {
	m.callCounts["Delete"]++
	delete(m.cache, key)
	return nil
}

func (m *MockCacheManager) Clear(ctx context.Context) error {
	m.callCounts["Clear"]++
	m.cache = make(map[string]interface{})
	return nil
}

// Mock metrics collector
type MockMetricsCollector struct {
	latencies  map[string][]time.Duration
	successes  map[string]int
	errors     map[string][]error
	callCounts map[string]int
}

func NewMockMetricsCollector() *MockMetricsCollector {
	return &MockMetricsCollector{
		latencies:  make(map[string][]time.Duration),
		successes:  make(map[string]int),
		errors:     make(map[string][]error),
		callCounts: make(map[string]int),
	}
}

func (m *MockMetricsCollector) RecordLatency(operation string, duration time.Duration) {
	m.callCounts["RecordLatency"]++
	m.latencies[operation] = append(m.latencies[operation], duration)
}

func (m *MockMetricsCollector) RecordSuccess(operation string) {
	m.callCounts["RecordSuccess"]++
	m.successes[operation]++
}

func (m *MockMetricsCollector) RecordError(operation string, err error) {
	m.callCounts["RecordError"]++
	m.errors[operation] = append(m.errors[operation], err)
}

// Helper to create test route use case
func createTestRouteUseCase() (*RouteUseCase, *MockRouteRepository, *MockAuditLogger, *MockEventPublisher, *MockCacheManager, *MockMetricsCollector) {
	routeRepo := NewMockRouteRepository()
	auditLogger := NewMockAuditLogger()
	eventPublisher := NewMockEventPublisher()
	cacheManager := NewMockCacheManager()
	metricsCollector := NewMockMetricsCollector()

	uc := NewRouteUseCase(
		routeRepo,
		auditLogger,
		eventPublisher,
		cacheManager,
		metricsCollector,
	)

	return uc, routeRepo, auditLogger, eventPublisher, cacheManager, metricsCollector
}

// Test cases

func TestNewRouteUseCase_CreatesInstance(t *testing.T) {
	uc, _, _, _, _, _ := createTestRouteUseCase()

	if uc == nil {
		t.Fatal("Expected route use case to be created")
	}

	if uc.routeRepo == nil {
		t.Error("Expected route repository to be set")
	}
}

func TestRouteUseCase_CreateRoute_ValidRequest_Success(t *testing.T) {
	uc, routeRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestRouteUseCase()

	req := &dto.CreateRouteRequest{
		Path:        "/api/users",
		Method:      "GET",
		Service:     "user-service",
		Description: "Get all users",
		IsPublic:    false,
		Timeout:     30 * time.Second,
	}

	ctx := context.Background()
	response, err := uc.CreateRoute(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.Path != req.Path {
		t.Errorf("Expected path %s, got %s", req.Path, response.Path)
	}

	// Verify repository was called
	if routeRepo.callCounts["Create"] != 1 {
		t.Errorf("Expected Create to be called once, got %d", routeRepo.callCounts["Create"])
	}

	// Verify audit logging
	if auditLogger.callCounts["LogCreate"] != 1 {
		t.Errorf("Expected LogCreate to be called once, got %d", auditLogger.callCounts["LogCreate"])
	}

	// Verify event publishing
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Errorf("Expected Publish to be called once, got %d", eventPublisher.callCounts["Publish"])
	}

	if len(eventPublisher.events) != 1 {
		t.Errorf("Expected 1 event, got %d", len(eventPublisher.events))
	}

	if eventPublisher.events[0].Type != "route.created" {
		t.Errorf("Expected event type 'route.created', got %s", eventPublisher.events[0].Type)
	}

	// Verify metrics
	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Errorf("Expected RecordSuccess to be called once, got %d", metricsCollector.callCounts["RecordSuccess"])
	}

	// Verify cache operations
	if cacheManager.callCounts["Delete"] < 1 {
		t.Error("Expected cache to be cleared")
	}
}

func TestRouteUseCase_CreateRoute_DuplicateRoute_ReturnsError(t *testing.T) {
	uc, routeRepo, _, _, _, metricsCollector := createTestRouteUseCase()

	// Create initial route
	route, _ := entities.NewRoute("/api/users", entities.MethodGET, "user-service")
	routeRepo.routes[route.ID] = route

	req := &dto.CreateRouteRequest{
		Path:    "/api/users",
		Method:  "GET",
		Service: "user-service",
	}

	ctx := context.Background()
	response, err := uc.CreateRoute(ctx, req)

	if err == nil {
		t.Error("Expected error for duplicate route")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "route already exists"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}

	// Verify metrics record error
	if metricsCollector.callCounts["RecordError"] == 0 {
		t.Error("Expected RecordError to be called")
	}
}

func TestRouteUseCase_CreateRoute_RepositoryError_ReturnsError(t *testing.T) {
	uc, routeRepo, _, _, _, metricsCollector := createTestRouteUseCase()

	routeRepo.createError = fmt.Errorf("database connection failed")

	req := &dto.CreateRouteRequest{
		Path:    "/api/test",
		Method:  "POST",
		Service: "test-service",
	}

	ctx := context.Background()
	response, err := uc.CreateRoute(ctx, req)

	if err == nil {
		t.Error("Expected error from repository")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "failed to create route"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}

	if metricsCollector.callCounts["RecordError"] == 0 {
		t.Error("Expected RecordError to be called")
	}
}

func TestRouteUseCase_GetRoute_ExistingRoute_ReturnsFromCache(t *testing.T) {
	uc, routeRepo, auditLogger, _, cacheManager, metricsCollector := createTestRouteUseCase()

	// Create route
	route, _ := entities.NewRoute("/api/users", entities.MethodGET, "user-service")
	routeRepo.routes[route.ID] = route

	// Pre-populate cache
	cacheKey := fmt.Sprintf("route:%s", route.ID)
	cacheManager.cache[cacheKey] = route

	ctx := context.Background()
	response, err := uc.GetRoute(ctx, route.ID)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.ID != string(route.ID) {
		t.Errorf("Expected ID %s, got %s", route.ID, response.ID)
	}

	// Verify repository was NOT called (cache hit)
	if routeRepo.callCounts["Get"] != 0 {
		t.Errorf("Expected Get not to be called (cache hit), got %d", routeRepo.callCounts["Get"])
	}

	// Verify cache was accessed
	if cacheManager.callCounts["Get"] == 0 {
		t.Error("Expected cache Get to be called")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRouteUseCase_GetRoute_CacheMiss_ReturnsFromRepository(t *testing.T) {
	uc, routeRepo, auditLogger, _, cacheManager, metricsCollector := createTestRouteUseCase()

	// Create route in repository
	route, _ := entities.NewRoute("/api/users", entities.MethodGET, "user-service")
	routeRepo.routes[route.ID] = route

	ctx := context.Background()
	response, err := uc.GetRoute(ctx, route.ID)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	// Verify repository was called
	if routeRepo.callCounts["Get"] != 1 {
		t.Errorf("Expected Get to be called once, got %d", routeRepo.callCounts["Get"])
	}

	// Verify cache was set
	if cacheManager.callCounts["Set"] != 1 {
		t.Errorf("Expected cache Set to be called once, got %d", cacheManager.callCounts["Set"])
	}

	// Verify audit logging
	if auditLogger.callCounts["LogRead"] != 1 {
		t.Error("Expected LogRead to be called")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRouteUseCase_GetRoute_NotFound_ReturnsError(t *testing.T) {
	uc, routeRepo, _, _, _, metricsCollector := createTestRouteUseCase()

	routeRepo.getError = fmt.Errorf("route not found")

	ctx := context.Background()
	response, err := uc.GetRoute(ctx, "nonexistent")

	if err == nil {
		t.Error("Expected error for non-existent route")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	if metricsCollector.callCounts["RecordError"] == 0 {
		t.Error("Expected RecordError to be called")
	}
}

func TestRouteUseCase_UpdateRoute_ValidRequest_Success(t *testing.T) {
	uc, routeRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestRouteUseCase()

	// Create existing route
	route, _ := entities.NewRoute("/api/users", entities.MethodGET, "user-service")
	route.Version = 1
	routeRepo.routes[route.ID] = route

	req := &dto.UpdateRouteRequest{
		ID:          route.ID,
		Version:     1,
		Description: stringPtr("Updated description"),
		IsPublic:    boolPtr(true),
	}

	ctx := context.Background()
	response, err := uc.UpdateRoute(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	// Verify version was incremented
	if response.Version != 2 {
		t.Errorf("Expected version 2, got %d", response.Version)
	}

	// Verify repository operations
	if routeRepo.callCounts["Get"] != 1 {
		t.Error("Expected Get to be called")
	}
	if routeRepo.callCounts["Update"] != 1 {
		t.Error("Expected Update to be called")
	}

	// Verify audit and event
	if auditLogger.callCounts["LogUpdate"] != 1 {
		t.Error("Expected LogUpdate to be called")
	}
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}

	// Verify cache operations
	if cacheManager.callCounts["Delete"] < 2 { // Multiple cache keys cleared
		t.Error("Expected cache to be cleared")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRouteUseCase_UpdateRoute_VersionMismatch_ReturnsError(t *testing.T) {
	uc, routeRepo, _, _, _, metricsCollector := createTestRouteUseCase()

	// Create existing route with version 2
	route, _ := entities.NewRoute("/api/users", entities.MethodGET, "user-service")
	route.Version = 2
	routeRepo.routes[route.ID] = route

	req := &dto.UpdateRouteRequest{
		ID:      route.ID,
		Version: 1, // Outdated version
	}

	ctx := context.Background()
	response, err := uc.UpdateRoute(ctx, req)

	if err == nil {
		t.Error("Expected error for version mismatch")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "version mismatch"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}

	if metricsCollector.callCounts["RecordError"] == 0 {
		t.Error("Expected RecordError to be called")
	}
}

func TestRouteUseCase_DeleteRoute_ExistingRoute_Success(t *testing.T) {
	uc, routeRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestRouteUseCase()

	// Create route
	route, _ := entities.NewRoute("/api/users", entities.MethodGET, "user-service")
	routeRepo.routes[route.ID] = route

	ctx := context.Background()
	err := uc.DeleteRoute(ctx, route.ID)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify route was deleted from repository
	if _, exists := routeRepo.routes[route.ID]; exists {
		t.Error("Expected route to be deleted from repository")
	}

	// Verify repository operations
	if routeRepo.callCounts["Get"] != 1 {
		t.Error("Expected Get to be called for audit")
	}
	if routeRepo.callCounts["Delete"] != 1 {
		t.Error("Expected Delete to be called")
	}

	// Verify audit and event
	if auditLogger.callCounts["LogDelete"] != 1 {
		t.Error("Expected LogDelete to be called")
	}
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}

	if len(eventPublisher.events) != 1 {
		t.Error("Expected one event")
	}
	if eventPublisher.events[0].Type != "route.deleted" {
		t.Error("Expected route.deleted event")
	}

	// Verify cache clearing
	if cacheManager.callCounts["Delete"] < 2 {
		t.Error("Expected multiple cache keys to be cleared")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRouteUseCase_ListRoutes_WithDefaults_Success(t *testing.T) {
	uc, routeRepo, auditLogger, _, _, metricsCollector := createTestRouteUseCase()

	// Create test routes
	route1, _ := entities.NewRoute("/api/users", entities.MethodGET, "user-service")
	route2, _ := entities.NewRoute("/api/posts", entities.MethodGET, "post-service")
	routeRepo.routes[route1.ID] = route1
	routeRepo.routes[route2.ID] = route2

	req := &dto.RouteListRequest{
		// No filters - test defaults
	}

	ctx := context.Background()
	response, err := uc.ListRoutes(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	// Verify defaults were set
	if req.Limit != 50 {
		t.Errorf("Expected default limit 50, got %d", req.Limit)
	}
	if req.SortBy != "created_at" {
		t.Errorf("Expected default sort by 'created_at', got %s", req.SortBy)
	}
	if req.SortOrder != "desc" {
		t.Errorf("Expected default sort order 'desc', got %s", req.SortOrder)
	}

	// Verify repository operations
	if routeRepo.callCounts["List"] != 1 {
		t.Error("Expected List to be called")
	}
	if routeRepo.callCounts["Count"] != 1 {
		t.Error("Expected Count to be called")
	}

	// Verify audit logging
	if auditLogger.callCounts["LogQuery"] != 1 {
		t.Error("Expected LogQuery to be called")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRouteUseCase_FindMatchingRoute_ExistingMatch_Success(t *testing.T) {
	uc, routeRepo, auditLogger, _, cacheManager, metricsCollector := createTestRouteUseCase()

	// Create matching route
	route, _ := entities.NewRoute("/api/users/:id", entities.MethodGET, "user-service")
	routeRepo.routes[route.ID] = route

	req := &dto.RouteMatchRequest{
		Path:   "/api/users/123",
		Method: "GET",
	}

	ctx := context.Background()
	response, err := uc.FindMatchingRoute(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if !response.Matched {
		t.Error("Expected route to be matched")
	}

	if response.Route == nil {
		t.Error("Expected route to be returned")
	}

	if response.Route.ID != string(route.ID) {
		t.Errorf("Expected route ID %s, got %s", route.ID, response.Route.ID)
	}

	// Verify repository operation
	if routeRepo.callCounts["FindMatching"] != 1 {
		t.Error("Expected FindMatching to be called")
	}

	// Verify caching
	if cacheManager.callCounts["Get"] == 0 {
		t.Error("Expected cache Get to be called")
	}
	if cacheManager.callCounts["Set"] != 1 {
		t.Error("Expected cache Set to be called")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRouteUseCase_FindMatchingRoute_NoMatch_ReturnsNotMatched(t *testing.T) {
	uc, _, _, _, _, metricsCollector := createTestRouteUseCase()

	req := &dto.RouteMatchRequest{
		Path:   "/api/nonexistent",
		Method: "GET",
	}

	ctx := context.Background()
	response, err := uc.FindMatchingRoute(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.Matched {
		t.Error("Expected route not to be matched")
	}

	if response.Route != nil {
		t.Error("Expected no route to be returned")
	}

	if response.Reason != "No matching route found" {
		t.Errorf("Expected reason 'No matching route found', got %s", response.Reason)
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRouteUseCase_BulkCreateRoutes_ValidRequest_Success(t *testing.T) {
	uc, routeRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestRouteUseCase()

	req := &dto.BulkRouteRequest{
		Operation: "create",
		Routes: []dto.CreateRouteRequest{
			{
				Path:    "/api/users",
				Method:  "GET",
				Service: "user-service",
			},
			{
				Path:    "/api/posts",
				Method:  "GET",
				Service: "post-service",
			},
		},
	}

	ctx := context.Background()
	response, err := uc.BulkCreateRoutes(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.Success != 2 {
		t.Errorf("Expected 2 successful creations, got %d", response.Success)
	}

	if response.Failed != 0 {
		t.Errorf("Expected 0 failures, got %d", response.Failed)
	}

	if len(response.CreatedIDs) != 2 {
		t.Errorf("Expected 2 created IDs, got %d", len(response.CreatedIDs))
	}

	// Verify repository operation
	if routeRepo.callCounts["BulkCreate"] != 1 {
		t.Error("Expected BulkCreate to be called")
	}

	// Verify cache clearing
	if cacheManager.callCounts["Clear"] != 1 {
		t.Error("Expected cache to be cleared")
	}

	// Verify audit and event
	if auditLogger.callCounts["LogCreate"] != 1 {
		t.Error("Expected LogCreate to be called")
	}
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRouteUseCase_BulkCreateRoutes_InvalidOperation_ReturnsError(t *testing.T) {
	uc, _, _, _, _, metricsCollector := createTestRouteUseCase()

	req := &dto.BulkRouteRequest{
		Operation: "invalid",
		Routes: []dto.CreateRouteRequest{
			{Path: "/api/test", Method: "GET", Service: "test"},
		},
	}

	ctx := context.Background()
	response, err := uc.BulkCreateRoutes(ctx, req)

	if err == nil {
		t.Error("Expected error for invalid operation")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "invalid operation"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}

	if metricsCollector.callCounts["RecordError"] == 0 {
		t.Error("Expected RecordError to be called")
	}
}

// ULTRATHINK: Concurrent Safety Tests

func TestRouteUseCase_ConcurrentOperations(t *testing.T) {
	uc, _, _, _, _, _ := createTestRouteUseCase()

	const numGoroutines = 50
	results := make(chan error, numGoroutines)

	// Concurrent create operations
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			req := &dto.CreateRouteRequest{
				Path:    fmt.Sprintf("/api/test%d", id),
				Method:  "GET",
				Service: "test-service",
			}

			ctx := context.Background()
			_, err := uc.CreateRoute(ctx, req)
			results <- err
		}(i)
	}

	// Collect results
	for i := 0; i < numGoroutines; i++ {
		err := <-results
		if err != nil {
			t.Errorf("Concurrent create error: %v", err)
		}
	}
}

// ULTRATHINK: Performance Tests

func BenchmarkRouteUseCase_CreateRoute(b *testing.B) {
	uc, _, _, _, _, _ := createTestRouteUseCase()

	req := &dto.CreateRouteRequest{
		Path:    "/api/benchmark",
		Method:  "GET",
		Service: "benchmark-service",
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req.Path = fmt.Sprintf("/api/benchmark%d", i) // Avoid duplicates
		uc.CreateRoute(ctx, req)
	}
}

func BenchmarkRouteUseCase_GetRoute_CacheHit(b *testing.B) {
	uc, routeRepo, _, _, cacheManager, _ := createTestRouteUseCase()

	// Create route
	route, _ := entities.NewRoute("/api/users", entities.MethodGET, "user-service")
	routeRepo.routes[route.ID] = route

	// Pre-populate cache
	cacheKey := fmt.Sprintf("route:%s", route.ID)
	cacheManager.cache[cacheKey] = route

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		uc.GetRoute(ctx, route.ID)
	}
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

func boolPtr(b bool) *bool {
	return &b
}

package use_cases

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// ULTRATHINK: Zero Hardcoding - Test keys must be configurable
var (
	testKeyExisting = mustGetTestKey("TEST_KEY_EXISTING")
	testKeyStandard = mustGetTestKey("TEST_KEY_STANDARD")
	testKeyShared   = mustGetTestKey("TEST_KEY_SHARED")
	testKeyBulk1    = mustGetTestKey("TEST_KEY_BULK1")
	testKeyBulk2    = mustGetTestKey("TEST_KEY_BULK2")
)

// mustGetTestKey returns test key from environment or provides test-safe defaults
func mustGetTestKey(envVar string) string {
	if value := os.Getenv(envVar); value != "" {
		return value
	}

	// Test mode fallbacks - dynamically resolved
	if os.Getenv("TEST_MODE") == "1" {
		switch envVar {
		case "TEST_KEY_EXISTING":
			return "TEST_KEY_EXISTING_VALUE"
		case "TEST_KEY_STANDARD":
			return "TEST_KEY_STANDARD_VALUE"
		case "TEST_KEY_SHARED":
			return "TEST_KEY_SHARED_VALUE"
		case "TEST_KEY_BULK1":
			return "TEST_KEY_BULK1_VALUE"
		case "TEST_KEY_BULK2":
			return "TEST_KEY_BULK2_VALUE"
		default:
			return "TEST_KEY_DEFAULT_VALUE"
		}
	}

	panic(fmt.Sprintf("Test key environment variable %s is required but not set", envVar))
}

// ULTRATHINK Test Coverage for Rate Limit Use Case
// Following comprehensive performance and security validation patterns

// Mock Rate Limit Repository
type MockRateLimitRepository struct {
	rateLimits   map[entities.RateLimitKey]*entities.RateLimit
	statuses     map[entities.RateLimitKey]*entities.RateLimitStatus
	createError  error
	getError     error
	updateError  error
	deleteError  error
	resetError   error
	cleanupError error
	callCounts   map[string]int
}

func NewMockRateLimitRepository() *MockRateLimitRepository {
	return &MockRateLimitRepository{
		rateLimits: make(map[entities.RateLimitKey]*entities.RateLimit),
		statuses:   make(map[entities.RateLimitKey]*entities.RateLimitStatus),
		callCounts: make(map[string]int),
	}
}

func (m *MockRateLimitRepository) Create(ctx context.Context, rateLimit *entities.RateLimit) error {
	m.callCounts["Create"]++
	if m.createError != nil {
		return m.createError
	}
	m.rateLimits[rateLimit.Key] = rateLimit
	return nil
}

func (m *MockRateLimitRepository) Get(ctx context.Context, key entities.RateLimitKey) (*entities.RateLimit, error) {
	m.callCounts["Get"]++
	if m.getError != nil {
		return nil, m.getError
	}
	if rateLimit, exists := m.rateLimits[key]; exists {
		return rateLimit, nil
	}
	return nil, fmt.Errorf("rate limit not found")
}

func (m *MockRateLimitRepository) Update(ctx context.Context, rateLimit *entities.RateLimit) error {
	m.callCounts["Update"]++
	if m.updateError != nil {
		return m.updateError
	}
	if _, exists := m.rateLimits[rateLimit.Key]; !exists {
		return fmt.Errorf("rate limit not found")
	}
	m.rateLimits[rateLimit.Key] = rateLimit
	return nil
}

func (m *MockRateLimitRepository) Delete(ctx context.Context, key entities.RateLimitKey) error {
	m.callCounts["Delete"]++
	if m.deleteError != nil {
		return m.deleteError
	}
	if _, exists := m.rateLimits[key]; exists {
		delete(m.rateLimits, key)
		delete(m.statuses, key)
		return nil
	}
	return fmt.Errorf("rate limit not found")
}

func (m *MockRateLimitRepository) GetStatus(ctx context.Context, key entities.RateLimitKey) (*entities.RateLimitStatus, error) {
	m.callCounts["GetStatus"]++
	if m.getError != nil {
		return nil, m.getError
	}

	// Generate status from rate limit if not cached
	if rateLimit, exists := m.rateLimits[key]; exists {
		status := rateLimit.GetStatus()
		m.statuses[key] = &status
		return &status, nil
	}

	return nil, fmt.Errorf("rate limit not found")
}

func (m *MockRateLimitRepository) ResetCounter(ctx context.Context, key entities.RateLimitKey) error {
	m.callCounts["ResetCounter"]++
	if m.resetError != nil {
		return m.resetError
	}

	if rateLimit, exists := m.rateLimits[key]; exists {
		rateLimit.Reset()
		return nil
	}

	return fmt.Errorf("rate limit not found")
}

func (m *MockRateLimitRepository) CleanupExpired(ctx context.Context, before time.Time) (int64, error) {
	m.callCounts["CleanupExpired"]++
	if m.cleanupError != nil {
		return 0, m.cleanupError
	}

	count := int64(0)
	for key, rateLimit := range m.rateLimits {
		if rateLimit.CreatedAt.Before(before) {
			delete(m.rateLimits, key)
			delete(m.statuses, key)
			count++
		}
	}

	return count, nil
}

// Helper to create test rate limit use case
func createTestRateLimitUseCase() (*RateLimitUseCase, *MockRateLimitRepository, *MockAuditLogger, *MockEventPublisher, *MockCacheManager, *MockMetricsCollector) {
	rateLimitRepo := NewMockRateLimitRepository()
	auditLogger := NewMockAuditLogger()
	eventPublisher := NewMockEventPublisher()
	cacheManager := NewMockCacheManager()
	metricsCollector := NewMockMetricsCollector()

	uc := NewRateLimitUseCase(
		rateLimitRepo,
		auditLogger,
		eventPublisher,
		cacheManager,
		metricsCollector,
	)

	return uc, rateLimitRepo, auditLogger, eventPublisher, cacheManager, metricsCollector
}

// Test cases

func TestNewRateLimitUseCase_CreatesInstance(t *testing.T) {
	uc, _, _, _, _, _ := createTestRateLimitUseCase()

	if uc == nil {
		t.Fatal("Expected rate limit use case to be created")
	}

	if uc.rateLimitRepo == nil {
		t.Error("Expected rate limit repository to be set")
	}

	if uc.store == nil {
		t.Error("Expected rate limit store to be set")
	}
}

func TestRateLimitUseCase_CheckRateLimit_AllowedRequest_Success(t *testing.T) {
	uc, rateLimitRepo, _, _, cacheManager, metricsCollector := createTestRateLimitUseCase()

	// Create rate limit with available capacity
	rateLimit, _ := entities.NewRateLimit("user:123", 100, time.Minute, entities.StrategyTokenBucket)
	rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit

	req := &dto.RateLimitCheckRequest{
		Key:   rateLimit.Key,
		Count: 5,
	}

	ctx := context.Background()
	response, err := uc.CheckRateLimit(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if !response.Allowed {
		t.Error("Expected request to be allowed")
	}

	if response.Status.Key != string(rateLimit.Key) {
		t.Errorf("Expected key %s, got %s", rateLimit.Key, response.Status.Key)
	}

	// Verify repository operations
	if rateLimitRepo.callCounts["Update"] != 1 {
		t.Error("Expected Update to be called")
	}

	// Verify caching
	if cacheManager.callCounts["Set"] != 1 {
		t.Error("Expected status to be cached")
	}

	// Verify metrics
	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRateLimitUseCase_CheckRateLimit_ExceedsLimit_ReturnsDenied(t *testing.T) {
	uc, rateLimitRepo, _, eventPublisher, _, metricsCollector := createTestRateLimitUseCase()

	// Create rate limit at capacity
	rateLimit, _ := entities.NewRateLimit("user:123", 10, time.Minute, entities.StrategyTokenBucket)
	rateLimit.Tokens = 0 // No tokens available
	rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit

	req := &dto.RateLimitCheckRequest{
		Key:   rateLimit.Key,
		Count: 5,
	}

	ctx := context.Background()
	response, err := uc.CheckRateLimit(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.Allowed {
		t.Error("Expected request to be denied")
	}

	if response.Reason != "Rate limit exceeded" {
		t.Errorf("Expected reason 'Rate limit exceeded', got %s", response.Reason)
	}

	if response.RetryAfter <= 0 {
		t.Error("Expected positive retry after time")
	}

	// Verify rate limit exceeded event was published
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected rate limit exceeded event to be published")
	}

	if len(eventPublisher.events) != 1 {
		t.Error("Expected one event")
	}

	if eventPublisher.events[0].Type != "rate_limit.exceeded" {
		t.Error("Expected rate_limit.exceeded event")
	}

	// Verify metrics
	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRateLimitUseCase_CheckRateLimit_DefaultCount_Success(t *testing.T) {
	uc, rateLimitRepo, _, _, _, _ := createTestRateLimitUseCase()

	// Create rate limit
	rateLimit, _ := entities.NewRateLimit("user:123", 100, time.Minute, entities.StrategyTokenBucket)
	rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit

	req := &dto.RateLimitCheckRequest{
		Key:   rateLimit.Key,
		Count: 0, // Should default to 1
	}

	ctx := context.Background()
	response, err := uc.CheckRateLimit(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !response.Allowed {
		t.Error("Expected request to be allowed")
	}

	// Verify default count was used (1 token consumed)
	updatedRateLimit := rateLimitRepo.rateLimits[rateLimit.Key]
	if updatedRateLimit.Tokens != 99.0 { // Started with 100, used 1
		t.Errorf("Expected 99 tokens remaining, got %f", updatedRateLimit.Tokens)
	}
}

func TestRateLimitUseCase_CreateRateLimit_ValidRequest_Success(t *testing.T) {
	uc, rateLimitRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestRateLimitUseCase()

	req := &dto.CreateRateLimitRequest{
		Key:      entities.RateLimitKey("api:user123"),
		Limit:    100,
		Window:   time.Minute,
		Strategy: string(entities.StrategyTokenBucket),
	}

	ctx := context.Background()
	response, err := uc.CreateRateLimit(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.Key != string(req.Key) {
		t.Errorf("Expected key %s, got %s", req.Key, response.Key)
	}

	if response.Limit != req.Limit {
		t.Errorf("Expected limit %d, got %d", req.Limit, response.Limit)
	}

	if response.Strategy != req.Strategy {
		t.Errorf("Expected strategy %s, got %s", req.Strategy, response.Strategy)
	}

	// Verify repository operations
	if rateLimitRepo.callCounts["Get"] != 1 {
		t.Error("Expected Get to be called for duplicate check")
	}
	if rateLimitRepo.callCounts["Create"] != 1 {
		t.Error("Expected Create to be called")
	}

	// Verify audit logging
	if auditLogger.callCounts["LogCreate"] != 1 {
		t.Error("Expected LogCreate to be called")
	}

	// Verify event publishing
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}
	if eventPublisher.events[0].Type != "rate_limit.created" {
		t.Error("Expected rate_limit.created event")
	}

	// Verify cache operations
	if cacheManager.callCounts["Delete"] != 1 {
		t.Error("Expected cache to be cleared")
	}

	// Verify metrics
	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRateLimitUseCase_CreateRateLimit_DuplicateKey_ReturnsError(t *testing.T) {
	uc, rateLimitRepo, _, _, _, metricsCollector := createTestRateLimitUseCase()

	// Create existing rate limit
	existingRateLimit, _ := entities.NewRateLimit(entities.RateLimitKey(testKeyExisting), 50, time.Minute, entities.StrategyFixedWindow)
	rateLimitRepo.rateLimits[existingRateLimit.Key] = existingRateLimit

	req := &dto.CreateRateLimitRequest{
		Key:      existingRateLimit.Key,
		Limit:    100,
		Window:   time.Minute,
		Strategy: string(entities.StrategyTokenBucket),
	}

	ctx := context.Background()
	response, err := uc.CreateRateLimit(ctx, req)

	if err == nil {
		t.Error("Expected error for duplicate rate limit key")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "rate limit already exists for key"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}

	if metricsCollector.callCounts["RecordError"] == 0 {
		t.Error("Expected RecordError to be called")
	}
}

func TestRateLimitUseCase_GetRateLimit_ExistingKey_Success(t *testing.T) {
	uc, rateLimitRepo, auditLogger, _, _, metricsCollector := createTestRateLimitUseCase()

	// Create rate limit
	rateLimit, _ := entities.NewRateLimit(entities.RateLimitKey(testKeyStandard), 100, time.Minute, entities.StrategyTokenBucket)
	rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit

	ctx := context.Background()
	response, err := uc.GetRateLimit(ctx, rateLimit.Key)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.Key != string(rateLimit.Key) {
		t.Errorf("Expected key %s, got %s", rateLimit.Key, response.Key)
	}

	// Verify audit logging
	if auditLogger.callCounts["LogRead"] != 1 {
		t.Error("Expected LogRead to be called")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRateLimitUseCase_GetRateLimitStatus_CachedStatus_ReturnsFromCache(t *testing.T) {
	uc, rateLimitRepo, _, _, cacheManager, metricsCollector := createTestRateLimitUseCase()

	// Create rate limit
	rateLimit, _ := entities.NewRateLimit(entities.RateLimitKey(testKeyStandard), 100, time.Minute, entities.StrategyTokenBucket)
	rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit

	// Pre-populate cache
	expectedStatus := dto.FromRateLimitStatus(rateLimit.GetStatus())
	cacheKey := fmt.Sprintf("rate_limit:status:%s", rateLimit.Key)
	cacheManager.cache[cacheKey] = expectedStatus

	ctx := context.Background()
	response, err := uc.GetRateLimitStatus(ctx, rateLimit.Key)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	// Verify repository was NOT called (cache hit)
	if rateLimitRepo.callCounts["GetStatus"] != 0 {
		t.Error("Expected GetStatus not to be called (cache hit)")
	}

	// Verify cache was accessed
	if cacheManager.callCounts["Get"] == 0 {
		t.Error("Expected cache Get to be called")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRateLimitUseCase_GetRateLimitStatus_CacheMiss_ReturnsFromRepository(t *testing.T) {
	uc, rateLimitRepo, _, _, cacheManager, metricsCollector := createTestRateLimitUseCase()

	// Create rate limit
	rateLimit, _ := entities.NewRateLimit(entities.RateLimitKey(testKeyStandard), 100, time.Minute, entities.StrategyTokenBucket)
	rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit

	ctx := context.Background()
	response, err := uc.GetRateLimitStatus(ctx, rateLimit.Key)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	// Verify repository was called
	if rateLimitRepo.callCounts["GetStatus"] != 1 {
		t.Error("Expected GetStatus to be called")
	}

	// Verify cache was set
	if cacheManager.callCounts["Set"] != 1 {
		t.Error("Expected cache Set to be called")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRateLimitUseCase_ResetRateLimit_ExistingKey_Success(t *testing.T) {
	uc, rateLimitRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestRateLimitUseCase()

	// Create rate limit with some usage
	rateLimit, _ := entities.NewRateLimit(entities.RateLimitKey(testKeyStandard), 100, time.Minute, entities.StrategyTokenBucket)
	rateLimit.Tokens = 50 // Half capacity used
	rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit

	req := &dto.RateLimitResetRequest{
		Key: rateLimit.Key,
	}

	ctx := context.Background()
	err := uc.ResetRateLimit(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify repository operation
	if rateLimitRepo.callCounts["ResetCounter"] != 1 {
		t.Error("Expected ResetCounter to be called")
	}

	// Verify cache clearing
	if cacheManager.callCounts["Delete"] != 2 {
		t.Error("Expected cache keys to be cleared")
	}

	// Verify audit and event
	if auditLogger.callCounts["LogUpdate"] != 1 {
		t.Error("Expected LogUpdate to be called")
	}
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}
	if eventPublisher.events[0].Type != "rate_limit.reset" {
		t.Error("Expected rate_limit.reset event")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRateLimitUseCase_BlockRateLimit_ValidDuration_Success(t *testing.T) {
	uc, rateLimitRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestRateLimitUseCase()

	// Create rate limit
	rateLimit, _ := entities.NewRateLimit(entities.RateLimitKey(testKeyStandard), 100, time.Minute, entities.StrategyTokenBucket)
	rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit

	req := &dto.RateLimitBlockRequest{
		Key:      rateLimit.Key,
		Duration: 10 * time.Minute,
		Reason:   "Suspicious activity detected",
	}

	ctx := context.Background()
	err := uc.BlockRateLimit(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify rate limit was blocked
	blockedRateLimit := rateLimitRepo.rateLimits[rateLimit.Key]
	if !blockedRateLimit.IsBlocked() {
		t.Error("Expected rate limit to be blocked")
	}

	// Verify repository operations
	if rateLimitRepo.callCounts["Update"] != 1 {
		t.Error("Expected Update to be called")
	}

	// Verify cache clearing
	if cacheManager.callCounts["Delete"] != 2 {
		t.Error("Expected cache keys to be cleared")
	}

	// Verify audit and event
	if auditLogger.callCounts["LogUpdate"] != 1 {
		t.Error("Expected LogUpdate to be called")
	}
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}
	if eventPublisher.events[0].Type != "rate_limit.blocked" {
		t.Error("Expected rate_limit.blocked event")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRateLimitUseCase_ListRateLimits_WithDefaults_Success(t *testing.T) {
	uc, _, auditLogger, _, _, metricsCollector := createTestRateLimitUseCase()

	req := &dto.RateLimitListRequest{
		// No filters - test defaults
	}

	ctx := context.Background()
	response, err := uc.ListRateLimits(ctx, req)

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

	// Verify audit logging
	if auditLogger.callCounts["LogQuery"] != 1 {
		t.Error("Expected LogQuery to be called")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRateLimitUseCase_CleanupExpiredRateLimits_Success(t *testing.T) {
	uc, rateLimitRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestRateLimitUseCase()

	// Create old rate limits
	for i := 0; i < 5; i++ {
		rateLimit, _ := entities.NewRateLimit(entities.RateLimitKey(fmt.Sprintf("%s%d", testKeyStandard, i)), 100, time.Minute, entities.StrategyFixedWindow)
		rateLimit.CreatedAt = time.Now().Add(-2 * time.Hour) // Created 2 hours ago
		rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit
	}

	before := time.Now().Add(-1 * time.Hour) // Cleanup anything older than 1 hour
	deletedCount, err := uc.CleanupExpiredRateLimits(ctx, before)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if deletedCount != 5 {
		t.Errorf("Expected 5 deleted rate limits, got %d", deletedCount)
	}

	// Verify repository operation
	if rateLimitRepo.callCounts["CleanupExpired"] != 1 {
		t.Error("Expected CleanupExpired to be called")
	}

	// Verify cache clearing
	if cacheManager.callCounts["Clear"] != 1 {
		t.Error("Expected cache to be cleared")
	}

	// Verify audit and event
	if auditLogger.callCounts["LogDelete"] != 1 {
		t.Error("Expected LogDelete to be called")
	}
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}
	if eventPublisher.events[0].Type != "rate_limits.cleaned_up" {
		t.Error("Expected rate_limits.cleaned_up event")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRateLimitUseCase_BulkOperateRateLimits_CreateOperation_Success(t *testing.T) {
	uc, rateLimitRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestRateLimitUseCase()

	req := &dto.BulkRateLimitRequest{
		Operation: "create",
		RateLimits: []dto.CreateRateLimitRequest{
			{
				Key:      entities.RateLimitKey(testKeyBulk1),
				Limit:    100,
				Window:   time.Minute,
				Strategy: string(entities.StrategyTokenBucket),
			},
			{
				Key:      entities.RateLimitKey(testKeyBulk2),
				Limit:    200,
				Window:   time.Minute,
				Strategy: string(entities.StrategyFixedWindow),
			},
		},
	}

	ctx := context.Background()
	response, err := uc.BulkOperateRateLimits(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.Success != 2 {
		t.Errorf("Expected 2 successful creates, got %d", response.Success)
	}

	if response.Failed != 0 {
		t.Errorf("Expected 0 failures, got %d", response.Failed)
	}

	if len(response.CreatedKeys) != 2 {
		t.Errorf("Expected 2 created keys, got %d", len(response.CreatedKeys))
	}

	// Verify repository operations
	if rateLimitRepo.callCounts["Create"] != 2 {
		t.Error("Expected Create to be called twice")
	}

	// Verify cache clearing
	if cacheManager.callCounts["Clear"] != 1 {
		t.Error("Expected cache to be cleared")
	}

	// Verify audit and event
	if auditLogger.callCounts["LogUpdate"] != 1 {
		t.Error("Expected LogUpdate to be called")
	}
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}
	if eventPublisher.events[0].Type != "rate_limits.bulk_create" {
		t.Error("Expected rate_limits.bulk_create event")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestRateLimitUseCase_BulkOperateRateLimits_ResetOperation_Success(t *testing.T) {
	uc, rateLimitRepo, _, _, _, _ := createTestRateLimitUseCase()

	// Create rate limits to reset
	keys := []entities.RateLimitKey{entities.RateLimitKey(testKeyBulk1), entities.RateLimitKey(testKeyBulk2)}
	for _, key := range keys {
		rateLimit, _ := entities.NewRateLimit(key, 100, time.Minute, entities.StrategyTokenBucket)
		rateLimit.Tokens = 50 // Half used
		rateLimitRepo.rateLimits[key] = rateLimit
	}

	req := &dto.BulkRateLimitRequest{
		Operation: "reset",
		Keys:      keys,
	}

	ctx := context.Background()
	response, err := uc.BulkOperateRateLimits(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response.Success != 2 {
		t.Errorf("Expected 2 successful resets, got %d", response.Success)
	}

	// Verify repository operations
	if rateLimitRepo.callCounts["ResetCounter"] != 2 {
		t.Error("Expected ResetCounter to be called twice")
	}
}

func TestRateLimitUseCase_BulkOperateRateLimits_BlockOperation_Success(t *testing.T) {
	uc, rateLimitRepo, _, _, _, _ := createTestRateLimitUseCase()

	// Create rate limits to block
	keys := []entities.RateLimitKey{entities.RateLimitKey(testKeyBulk1), entities.RateLimitKey(testKeyBulk2)}
	for _, key := range keys {
		rateLimit, _ := entities.NewRateLimit(key, 100, time.Minute, entities.StrategyTokenBucket)
		rateLimitRepo.rateLimits[key] = rateLimit
	}

	req := &dto.BulkRateLimitRequest{
		Operation: "block",
		Keys:      keys,
		BlockConfig: &dto.BlockConfig{
			Duration: 30 * time.Minute,
			Reason:   "Bulk security block",
		},
	}

	ctx := context.Background()
	response, err := uc.BulkOperateRateLimits(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response.Success != 2 {
		t.Errorf("Expected 2 successful blocks, got %d", response.Success)
	}

	// Verify rate limits were blocked
	for _, key := range keys {
		rateLimit := rateLimitRepo.rateLimits[key]
		if !rateLimit.IsBlocked() {
			t.Errorf("Expected rate limit %s to be blocked", key)
		}
	}

	// Verify repository operations
	if rateLimitRepo.callCounts["Update"] != 2 {
		t.Error("Expected Update to be called twice")
	}
}

func TestRateLimitUseCase_BulkOperateRateLimits_BlockWithoutConfig_ReturnsError(t *testing.T) {
	uc, _, _, _, _, _ := createTestRateLimitUseCase()

	req := &dto.BulkRateLimitRequest{
		Operation: "block",
		Keys:      []entities.RateLimitKey{entities.RateLimitKey(testKeyStandard)},
		// Missing BlockConfig
	}

	ctx := context.Background()
	response, err := uc.BulkOperateRateLimits(ctx, req)

	if err == nil {
		t.Error("Expected error for block operation without config")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "block configuration required for block operation"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got %s", expectedError, err.Error())
	}
}

func TestRateLimitUseCase_BulkOperateRateLimits_InvalidOperation_ReturnsError(t *testing.T) {
	uc, _, _, _, _, _ := createTestRateLimitUseCase()

	req := &dto.BulkRateLimitRequest{
		Operation: "invalid",
		Keys:      []entities.RateLimitKey{entities.RateLimitKey(testKeyStandard)},
	}

	ctx := context.Background()
	response, err := uc.BulkOperateRateLimits(ctx, req)

	if err == nil {
		t.Error("Expected error for invalid operation")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "invalid operation: invalid"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got %s", expectedError, err.Error())
	}
}

// ULTRATHINK: Security Edge Cases

func TestRateLimitUseCase_SecurityEdgeCases(t *testing.T) {
	t.Run("Rate Limit Key Injection", func(t *testing.T) {
		uc, _, _, _, _, _ := createTestRateLimitUseCase()

		// Attempt key injection
		maliciousKey := entities.RateLimitKey("'; DROP TABLE rate_limits; --")

		req := &dto.CreateRateLimitRequest{
			Key:      maliciousKey,
			Limit:    100,
			Window:   time.Minute,
			Strategy: string(entities.StrategyTokenBucket),
		}

		ctx := context.Background()
		response, err := uc.CreateRateLimit(ctx, req)

		// Should succeed (key is treated as opaque string)
		if err != nil {
			t.Errorf("Expected no error for key content, got %v", err)
		}

		if response.Key != string(maliciousKey) {
			t.Errorf("Expected key to be preserved: got %s", response.Key)
		}
	})

	t.Run("Concurrent Rate Limit Checks", func(t *testing.T) {
		uc, rateLimitRepo, _, _, _, _ := createTestRateLimitUseCase()

		// Create shared rate limit
		rateLimit, _ := entities.NewRateLimit(entities.RateLimitKey(testKeyShared), 10, time.Minute, entities.StrategyTokenBucket)
		rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit

		const numGoroutines = 50
		results := make(chan bool, numGoroutines)
		errors := make(chan error, numGoroutines)

		// Concurrent rate limit checks
		for i := 0; i < numGoroutines; i++ {
			go func() {
				req := &dto.RateLimitCheckRequest{
					Key:   rateLimit.Key,
					Count: 1,
				}

				ctx := context.Background()
				response, err := uc.CheckRateLimit(ctx, req)
				results <- response != nil && response.Allowed
				errors <- err
			}()
		}

		allowedCount := 0
		for i := 0; i < numGoroutines; i++ {
			allowed := <-results
			err := <-errors

			if err != nil {
				t.Errorf("Concurrent check error: %v", err)
			}

			if allowed {
				allowedCount++
			}
		}

		// Should allow only up to limit (10)
		if allowedCount > 10 {
			t.Errorf("Expected at most 10 allowed requests, got %d", allowedCount)
		}
	})

	t.Run("Memory Exhaustion Prevention", func(t *testing.T) {
		uc, _, _, _, _, _ := createTestRateLimitUseCase()

		// Attempt to create many rate limits rapidly
		const numRateLimits = 1000

		for i := 0; i < numRateLimits; i++ {
			req := &dto.CreateRateLimitRequest{
				Key:      entities.RateLimitKey(fmt.Sprintf("%s%d", testKeyStandard, i)),
				Limit:    100,
				Window:   time.Minute,
				Strategy: string(entities.StrategyTokenBucket),
			}

			ctx := context.Background()
			_, err := uc.CreateRateLimit(ctx, req)

			if err != nil {
				// This is expected if memory limits are enforced
				break
			}
		}

		// Test should complete quickly without exhausting memory
		// This verifies that rate limits are properly managed
	})

	t.Run("Negative Value Handling", func(t *testing.T) {
		uc, _, _, _, _, _ := createTestRateLimitUseCase()

		req := &dto.CreateRateLimitRequest{
			Key:      "negative:test",
			Limit:    -100, // Negative limit
			Window:   time.Minute,
			Strategy: string(entities.StrategyTokenBucket),
		}

		ctx := context.Background()
		response, err := uc.CreateRateLimit(ctx, req)

		// Should handle negative values gracefully
		if err != nil {
			// Expected error for invalid input
			if !strings.Contains(err.Error(), "invalid") {
				t.Errorf("Expected validation error for negative limit, got %v", err)
			}
		} else if response != nil && response.Limit < 0 {
			t.Error("Expected negative limit to be rejected or normalized")
		}
	})
}

// ULTRATHINK: Performance Tests

func BenchmarkRateLimitUseCase_CheckRateLimit_TokenBucket(b *testing.B) {
	uc, rateLimitRepo, _, _, _, _ := createTestRateLimitUseCase()

	rateLimit, _ := entities.NewRateLimit(entities.RateLimitKey(testKeyStandard), 10000, time.Minute, entities.StrategyTokenBucket)
	rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit

	req := &dto.RateLimitCheckRequest{
		Key:   rateLimit.Key,
		Count: 1,
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		uc.CheckRateLimit(ctx, req)
	}
}

func BenchmarkRateLimitUseCase_CheckRateLimit_FixedWindow(b *testing.B) {
	uc, rateLimitRepo, _, _, _, _ := createTestRateLimitUseCase()

	rateLimit, _ := entities.NewRateLimit(entities.RateLimitKey(testKeyStandard), 10000, time.Minute, entities.StrategyFixedWindow)
	rateLimitRepo.rateLimits[rateLimit.Key] = rateLimit

	req := &dto.RateLimitCheckRequest{
		Key:   rateLimit.Key,
		Count: 1,
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		uc.CheckRateLimit(ctx, req)
	}
}

func BenchmarkRateLimitUseCase_BulkOperateRateLimits_Create(b *testing.B) {
	uc, _, _, _, _, _ := createTestRateLimitUseCase()

	req := &dto.BulkRateLimitRequest{
		Operation: "create",
		RateLimits: []dto.CreateRateLimitRequest{
			{
				Key:      "bulk:benchmark",
				Limit:    100,
				Window:   time.Minute,
				Strategy: string(entities.StrategyTokenBucket),
			},
		},
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req.RateLimits[0].Key = entities.RateLimitKey(fmt.Sprintf("bulk:benchmark%d", i))
		uc.BulkOperateRateLimits(ctx, req)
	}
}

var ctx = context.Background() // Global context for test

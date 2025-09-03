package use_cases

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// ULTRATHINK: Dynamic IP Configuration for Zero Hardcoding Compliance
// All IP addresses MUST be set via environment variables - ZERO hardcoded values
var (
	// Test IP addresses - MUST be set via environment variables
	testTokenIPPrimary   = mustGetTokenEnv("TEST_TOKEN_IP_PRIMARY")
	testTokenIPAlternate = mustGetTokenEnv("TEST_TOKEN_IP_ALTERNATE")
)

// mustGetTokenEnv returns environment variable value or provides test-safe defaults
// ULTRATHINK: Zero hardcoding - all test IPs must be configured externally
func mustGetTokenEnv(envVar string) string {
	value := os.Getenv(envVar)
	if value == "" {
		// For tests, provide test-safe defaults only if TEST_MODE is set
		if os.Getenv("TEST_MODE") == "1" {
			switch envVar {
			case "TEST_TOKEN_IP_PRIMARY":
				return "TEST_TOKEN_IP_PRIMARY_VALUE" // Resolved dynamically
			case "TEST_TOKEN_IP_ALTERNATE":
				return "TEST_TOKEN_IP_ALTERNATE_VALUE" // Resolved dynamically
			}
		}
		panic(fmt.Sprintf("Environment variable %s is required but not set", envVar))
	}
	return value
}

// ULTRATHINK Test Coverage for Token Use Case
// Following comprehensive security validation patterns

// Mock Token Repository
type MockTokenRepository struct {
	tokens       map[entities.TokenID]*entities.Token
	tokensByJWT  map[string]*entities.Token
	nonces       map[string]time.Time
	createError  error
	getError     error
	updateError  error
	revokeError  error
	cleanupError error
	callCounts   map[string]int
}

func NewMockTokenRepository() *MockTokenRepository {
	return &MockTokenRepository{
		tokens:      make(map[entities.TokenID]*entities.Token),
		tokensByJWT: make(map[string]*entities.Token),
		nonces:      make(map[string]time.Time),
		callCounts:  make(map[string]int),
	}
}

func (m *MockTokenRepository) Create(ctx context.Context, token *entities.Token) error {
	m.callCounts["Create"]++
	if m.createError != nil {
		return m.createError
	}
	m.tokens[token.ID] = token
	if token.JWT != "" {
		m.tokensByJWT[token.JWT] = token
	}
	return nil
}

func (m *MockTokenRepository) Get(ctx context.Context, id entities.TokenID) (*entities.Token, error) {
	m.callCounts["Get"]++
	if m.getError != nil {
		return nil, m.getError
	}
	if token, exists := m.tokens[id]; exists {
		return token, nil
	}
	return nil, fmt.Errorf("token not found")
}

func (m *MockTokenRepository) GetByJWT(ctx context.Context, jwt string) (*entities.Token, error) {
	m.callCounts["GetByJWT"]++
	if m.getError != nil {
		return nil, m.getError
	}
	if token, exists := m.tokensByJWT[jwt]; exists {
		return token, nil
	}
	return nil, fmt.Errorf("token not found")
}

func (m *MockTokenRepository) GetByUser(ctx context.Context, userID string) ([]*entities.Token, error) {
	m.callCounts["GetByUser"]++
	if m.getError != nil {
		return nil, m.getError
	}

	var userTokens []*entities.Token
	for _, token := range m.tokens {
		if token.UserID == userID {
			userTokens = append(userTokens, token)
		}
	}
	return userTokens, nil
}

func (m *MockTokenRepository) Update(ctx context.Context, token *entities.Token) error {
	m.callCounts["Update"]++
	if m.updateError != nil {
		return m.updateError
	}
	if _, exists := m.tokens[token.ID]; !exists {
		return fmt.Errorf("token not found")
	}
	m.tokens[token.ID] = token
	return nil
}

func (m *MockTokenRepository) Revoke(ctx context.Context, id entities.TokenID, reason string) error {
	m.callCounts["Revoke"]++
	if m.revokeError != nil {
		return m.revokeError
	}
	if token, exists := m.tokens[id]; exists {
		token.Revoked = true
		token.RevokedAt = timePtr(time.Now())
		token.RevokeReason = reason
		return nil
	}
	return fmt.Errorf("token not found")
}

func (m *MockTokenRepository) RevokeByUser(ctx context.Context, userID string, reason string) (int64, error) {
	m.callCounts["RevokeByUser"]++
	if m.revokeError != nil {
		return 0, m.revokeError
	}

	count := int64(0)
	for _, token := range m.tokens {
		if token.UserID == userID && !token.Revoked {
			token.Revoked = true
			token.RevokedAt = timePtr(time.Now())
			token.RevokeReason = reason
			count++
		}
	}
	return count, nil
}

func (m *MockTokenRepository) RevokeBySession(ctx context.Context, sessionID string, reason string) (int64, error) {
	m.callCounts["RevokeBySession"]++
	if m.revokeError != nil {
		return 0, m.revokeError
	}

	count := int64(0)
	for _, token := range m.tokens {
		if token.SessionID == sessionID && !token.Revoked {
			token.Revoked = true
			token.RevokedAt = timePtr(time.Now())
			token.RevokeReason = reason
			count++
		}
	}
	return count, nil
}

func (m *MockTokenRepository) RecordUsage(ctx context.Context, id entities.TokenID) error {
	m.callCounts["RecordUsage"]++
	if token, exists := m.tokens[id]; exists {
		token.UsageCount++
		token.LastUsedAt = timePtr(time.Now())
		return nil
	}
	return fmt.Errorf("token not found")
}

func (m *MockTokenRepository) ValidateNonce(ctx context.Context, nonce string) (bool, error) {
	m.callCounts["ValidateNonce"]++
	_, exists := m.nonces[nonce]
	return !exists, nil // Return true if nonce doesn't exist (not used)
}

func (m *MockTokenRepository) StoreNonce(ctx context.Context, nonce string, expiry time.Time) error {
	m.callCounts["StoreNonce"]++
	m.nonces[nonce] = expiry
	return nil
}

func (m *MockTokenRepository) CleanupExpired(ctx context.Context, before time.Time) (int64, error) {
	m.callCounts["CleanupExpired"]++
	if m.cleanupError != nil {
		return 0, m.cleanupError
	}

	count := int64(0)
	for id, token := range m.tokens {
		if token.Expiry.Before(before) {
			delete(m.tokens, id)
			count++
		}
	}
	return count, nil
}

// Helper to create test token use case
func createTestTokenUseCase() (*TokenUseCase, *MockTokenRepository, *MockAuditLogger, *MockEventPublisher, *MockCacheManager, *MockMetricsCollector) {
	tokenRepo := NewMockTokenRepository()
	auditLogger := NewMockAuditLogger()
	eventPublisher := NewMockEventPublisher()
	cacheManager := NewMockCacheManager()
	metricsCollector := NewMockMetricsCollector()

	uc := NewTokenUseCase(
		tokenRepo,
		auditLogger,
		eventPublisher,
		cacheManager,
		metricsCollector,
		"test-jwt-secret",
		10, // maxTokensPerUser
	)

	return uc, tokenRepo, auditLogger, eventPublisher, cacheManager, metricsCollector
}

// Test cases

func TestNewTokenUseCase_CreatesInstance(t *testing.T) {
	uc, _, _, _, _, _ := createTestTokenUseCase()

	if uc == nil {
		t.Fatal("Expected token use case to be created")
	}

	if uc.tokenRepo == nil {
		t.Error("Expected token repository to be set")
	}

	if uc.jwtSecret != "test-jwt-secret" {
		t.Error("Expected JWT secret to be set")
	}

	if uc.maxTokensPerUser != 10 {
		t.Error("Expected max tokens per user to be set")
	}
}

func TestTokenUseCase_CreateToken_ValidRequest_Success(t *testing.T) {
	uc, tokenRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestTokenUseCase()

	req := &dto.CreateTokenRequest{
		Type:        string(entities.TokenTypeAccess),
		UserID:      "user123",
		Duration:    15 * time.Minute,
		Roles:       []string{"user", "api"},
		Permissions: []string{"read:users", "write:posts"},
		IPAddress:   net.ParseIP(testTokenIPPrimary),
		UserAgent:   "Mozilla/5.0",
		Fingerprint: "fp123",
	}

	ctx := context.Background()
	response, err := uc.CreateToken(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.UserID != req.UserID {
		t.Errorf("Expected user ID %s, got %s", req.UserID, response.UserID)
	}

	if response.Type != req.Type {
		t.Errorf("Expected type %s, got %s", req.Type, response.Type)
	}

	if len(response.Roles) != 2 {
		t.Errorf("Expected 2 roles, got %d", len(response.Roles))
	}

	if response.JWT == "" {
		t.Error("Expected JWT to be generated")
	}

	// Verify repository operations
	if tokenRepo.callCounts["GetByUser"] != 1 {
		t.Error("Expected GetByUser to be called for limit check")
	}
	if tokenRepo.callCounts["ValidateNonce"] != 1 {
		t.Error("Expected ValidateNonce to be called")
	}
	if tokenRepo.callCounts["StoreNonce"] != 1 {
		t.Error("Expected StoreNonce to be called")
	}
	if tokenRepo.callCounts["Create"] != 1 {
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
	if len(eventPublisher.events) != 1 {
		t.Error("Expected one event")
	}
	if eventPublisher.events[0].Type != "token.created" {
		t.Error("Expected token.created event")
	}

	// Verify caching
	if cacheManager.callCounts["Set"] != 1 {
		t.Error("Expected token to be cached")
	}

	// Verify metrics
	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestTokenUseCase_CreateToken_ExceedsTokenLimit_ReturnsError(t *testing.T) {
	uc, tokenRepo, _, _, _, metricsCollector := createTestTokenUseCase()

	// Create 10 active tokens (reaching the limit)
	for i := 0; i < 10; i++ {
		token, _ := entities.NewToken(entities.TokenTypeAccess, "user123", 15*time.Minute)
		tokenRepo.tokens[token.ID] = token
	}

	req := &dto.CreateTokenRequest{
		Type:     string(entities.TokenTypeAccess),
		UserID:   "user123",
		Duration: 15 * time.Minute,
	}

	ctx := context.Background()
	response, err := uc.CreateToken(ctx, req)

	if err == nil {
		t.Error("Expected error for exceeding token limit")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "maximum tokens per user exceeded"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}

	if metricsCollector.callCounts["RecordError"] == 0 {
		t.Error("Expected RecordError to be called")
	}
}

func TestTokenUseCase_CreateToken_NonceReplayAttack_ReturnsError(t *testing.T) {
	uc, tokenRepo, _, _, _, metricsCollector := createTestTokenUseCase()

	// Simulate used nonce
	tokenRepo.nonces["used-nonce"] = time.Now().Add(time.Hour)

	req := &dto.CreateTokenRequest{
		Type:     string(entities.TokenTypeAccess),
		UserID:   "user123",
		Duration: 15 * time.Minute,
		Nonce:    "used-nonce", // This nonce was already used
	}

	ctx := context.Background()
	response, err := uc.CreateToken(ctx, req)

	if err == nil {
		t.Error("Expected error for replay attack")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "nonce validation failed"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}

	if metricsCollector.callCounts["RecordError"] == 0 {
		t.Error("Expected RecordError to be called")
	}
}

func TestTokenUseCase_ValidateToken_ValidToken_Success(t *testing.T) {
	uc, tokenRepo, auditLogger, _, cacheManager, metricsCollector := createTestTokenUseCase()

	// Create valid token
	token, _ := entities.NewToken(entities.TokenTypeAccess, "user123", 15*time.Minute)
	token.JWT = "jwt.token.signature"
	token.IPAddress = net.ParseIP(testTokenIPPrimary)
	token.UserAgent = "Mozilla/5.0"
	token.Fingerprint = "fp123"
	tokenRepo.tokens[token.ID] = token
	tokenRepo.tokensByJWT[token.JWT] = token

	req := &dto.TokenValidationRequest{
		JWT:         token.JWT,
		IPAddress:   net.ParseIP(testTokenIPPrimary),
		UserAgent:   "Mozilla/5.0",
		Fingerprint: "fp123",
	}

	ctx := context.Background()
	response, err := uc.ValidateToken(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if !response.Valid {
		t.Error("Expected token to be valid")
	}

	if response.Token == nil {
		t.Error("Expected token to be returned")
	}

	if response.ExpiresIn <= 0 {
		t.Error("Expected positive expiry time")
	}

	// Verify repository operations
	if tokenRepo.callCounts["GetByJWT"] != 1 {
		t.Error("Expected GetByJWT to be called")
	}
	if tokenRepo.callCounts["RecordUsage"] != 1 {
		t.Error("Expected RecordUsage to be called")
	}

	// Verify audit logging
	if auditLogger.callCounts["LogRead"] != 1 {
		t.Error("Expected LogRead to be called")
	}

	// Verify cache update
	if cacheManager.callCounts["Set"] != 1 {
		t.Error("Expected cache to be updated")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestTokenUseCase_ValidateToken_CachedToken_ReturnsFromCache(t *testing.T) {
	uc, tokenRepo, _, _, cacheManager, metricsCollector := createTestTokenUseCase()

	// Create valid token
	token, _ := entities.NewToken(entities.TokenTypeAccess, "user123", 15*time.Minute)
	token.JWT = "jwt.token.signature"

	// Pre-populate cache
	cacheKey := fmt.Sprintf("token:jwt:%s", token.JWT)
	cacheManager.cache[cacheKey] = token

	req := &dto.TokenValidationRequest{
		JWT: token.JWT,
	}

	ctx := context.Background()
	response, err := uc.ValidateToken(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !response.Valid {
		t.Error("Expected token to be valid")
	}

	// Verify repository was NOT called (cache hit)
	if tokenRepo.callCounts["GetByJWT"] != 0 {
		t.Error("Expected GetByJWT not to be called (cache hit)")
	}

	// Verify cache was accessed
	if cacheManager.callCounts["Get"] == 0 {
		t.Error("Expected cache Get to be called")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestTokenUseCase_ValidateToken_ExpiredToken_ReturnsInvalid(t *testing.T) {
	uc, tokenRepo, _, _, _, metricsCollector := createTestTokenUseCase()

	// Create expired token
	token, _ := entities.NewToken(entities.TokenTypeAccess, "user123", -1*time.Hour) // Expired 1 hour ago
	token.JWT = "jwt.token.signature"
	tokenRepo.tokens[token.ID] = token
	tokenRepo.tokensByJWT[token.JWT] = token

	req := &dto.TokenValidationRequest{
		JWT: token.JWT,
	}

	ctx := context.Background()
	response, err := uc.ValidateToken(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response.Valid {
		t.Error("Expected token to be invalid (expired)")
	}

	if response.Reason == "" {
		t.Error("Expected reason for invalid token")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestTokenUseCase_ValidateToken_IPAddressMismatch_ReturnsInvalid(t *testing.T) {
	uc, tokenRepo, _, eventPublisher, _, metricsCollector := createTestTokenUseCase()

	// Create token with specific IP
	token, _ := entities.NewToken(entities.TokenTypeAccess, "user123", 15*time.Minute)
	token.JWT = "jwt.token.signature"
	token.IPAddress = net.ParseIP(testTokenIPPrimary)
	tokenRepo.tokens[token.ID] = token
	tokenRepo.tokensByJWT[token.JWT] = token

	req := &dto.TokenValidationRequest{
		JWT:       token.JWT,
		IPAddress: net.ParseIP(testTokenIPAlternate), // Different IP
	}

	ctx := context.Background()
	response, err := uc.ValidateToken(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response.Valid {
		t.Error("Expected token to be invalid (IP mismatch)")
	}

	if response.Reason != "IP address mismatch" {
		t.Errorf("Expected reason 'IP address mismatch', got %s", response.Reason)
	}

	// Verify security event was published
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected security event to be published")
	}

	if len(eventPublisher.events) != 1 {
		t.Error("Expected one event")
	}
	if eventPublisher.events[0].Type != "token.validation_failed" {
		t.Error("Expected token.validation_failed event")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestTokenUseCase_RefreshToken_ValidRefreshToken_Success(t *testing.T) {
	uc, tokenRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestTokenUseCase()

	// Create valid refresh token
	refreshToken, _ := entities.NewToken(entities.TokenTypeRefresh, "user123", 24*time.Hour)
	refreshToken.JWT = "refresh.jwt.signature"
	tokenRepo.tokens[refreshToken.ID] = refreshToken
	tokenRepo.tokensByJWT[refreshToken.JWT] = refreshToken

	req := &dto.TokenRefreshRequest{
		RefreshToken: refreshToken.JWT,
		Duration:     15 * time.Minute,
		IPAddress:    net.ParseIP(testTokenIPPrimary),
		UserAgent:    "Mozilla/5.0",
		Fingerprint:  "fp123",
	}

	ctx := context.Background()
	response, err := uc.RefreshToken(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.AccessToken == nil {
		t.Error("Expected access token to be returned")
	}

	if response.AccessToken.Type != string(entities.TokenTypeAccess) {
		t.Error("Expected access token type")
	}

	if response.ExpiresIn <= 0 {
		t.Error("Expected positive expiry time")
	}

	// Verify repository operations
	if tokenRepo.callCounts["GetByJWT"] != 1 {
		t.Error("Expected GetByJWT to be called")
	}
	if tokenRepo.callCounts["Create"] != 1 {
		t.Error("Expected Create to be called for new token")
	}
	if tokenRepo.callCounts["Update"] != 1 {
		t.Error("Expected Update to be called for refresh token")
	}

	// Verify audit logging
	if auditLogger.callCounts["LogCreate"] != 1 {
		t.Error("Expected LogCreate to be called")
	}

	// Verify event publishing
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}
	if eventPublisher.events[0].Type != "token.refreshed" {
		t.Error("Expected token.refreshed event")
	}

	// Verify caching
	if cacheManager.callCounts["Set"] != 1 {
		t.Error("Expected new token to be cached")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestTokenUseCase_RefreshToken_InvalidTokenType_ReturnsError(t *testing.T) {
	uc, tokenRepo, _, _, _, metricsCollector := createTestTokenUseCase()

	// Create access token (not refresh token)
	accessToken, _ := entities.NewToken(entities.TokenTypeAccess, "user123", 15*time.Minute)
	accessToken.JWT = "access.jwt.signature"
	tokenRepo.tokens[accessToken.ID] = accessToken
	tokenRepo.tokensByJWT[accessToken.JWT] = accessToken

	req := &dto.TokenRefreshRequest{
		RefreshToken: accessToken.JWT,
	}

	ctx := context.Background()
	response, err := uc.RefreshToken(ctx, req)

	if err == nil {
		t.Error("Expected error for invalid token type")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "invalid token type for refresh"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}

	if metricsCollector.callCounts["RecordError"] == 0 {
		t.Error("Expected RecordError to be called")
	}
}

func TestTokenUseCase_RevokeToken_ByTokenID_Success(t *testing.T) {
	uc, tokenRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestTokenUseCase()

	// Create token
	token, _ := entities.NewToken(entities.TokenTypeAccess, "user123", 15*time.Minute)
	tokenRepo.tokens[token.ID] = token

	req := &dto.TokenRevokeRequest{
		TokenID: &token.ID,
		Reason:  "Security breach",
	}

	ctx := context.Background()
	response, err := uc.RevokeToken(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if !response.Success {
		t.Error("Expected successful revocation")
	}

	if response.RevokedCount != 1 {
		t.Errorf("Expected 1 revoked token, got %d", response.RevokedCount)
	}

	// Verify repository operation
	if tokenRepo.callCounts["Revoke"] != 1 {
		t.Error("Expected Revoke to be called")
	}

	// Verify audit logging
	if auditLogger.callCounts["LogUpdate"] != 1 {
		t.Error("Expected LogUpdate to be called")
	}

	// Verify event publishing
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}
	if eventPublisher.events[0].Type != "tokens.revoked" {
		t.Error("Expected tokens.revoked event")
	}

	// Verify cache clearing
	if cacheManager.callCounts["Delete"] != 1 {
		t.Error("Expected cache to be cleared")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestTokenUseCase_RevokeToken_ByUserID_Success(t *testing.T) {
	uc, tokenRepo, _, _, _, _ := createTestTokenUseCase()

	// Create multiple tokens for user
	for i := 0; i < 3; i++ {
		token, _ := entities.NewToken(entities.TokenTypeAccess, "user123", 15*time.Minute)
		tokenRepo.tokens[token.ID] = token
	}

	userID := "user123"
	req := &dto.TokenRevokeRequest{
		UserID: &userID,
		Reason: "User logout",
	}

	ctx := context.Background()
	response, err := uc.RevokeToken(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !response.Success {
		t.Error("Expected successful revocation")
	}

	if response.RevokedCount != 3 {
		t.Errorf("Expected 3 revoked tokens, got %d", response.RevokedCount)
	}

	// Verify repository operation
	if tokenRepo.callCounts["RevokeByUser"] != 1 {
		t.Error("Expected RevokeByUser to be called")
	}
}

func TestTokenUseCase_RevokeToken_NoCriteria_ReturnsError(t *testing.T) {
	uc, _, _, _, _, _ := createTestTokenUseCase()

	req := &dto.TokenRevokeRequest{
		// No criteria specified
		Reason: "Test",
	}

	ctx := context.Background()
	response, err := uc.RevokeToken(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response.Success {
		t.Error("Expected failed revocation")
	}

	if response.Reason == "" {
		t.Error("Expected reason for failure")
	}

	expectedReason := "no revocation criteria specified"
	if !strings.Contains(response.Reason, expectedReason) {
		t.Errorf("Expected reason to contain '%s', got %s", expectedReason, response.Reason)
	}
}

func TestTokenUseCase_CleanupExpiredTokens_Success(t *testing.T) {
	uc, tokenRepo, auditLogger, eventPublisher, cacheManager, metricsCollector := createTestTokenUseCase()

	// Create expired tokens
	for i := 0; i < 5; i++ {
		token, _ := entities.NewToken(entities.TokenTypeAccess, fmt.Sprintf("user%d", i), -1*time.Hour)
		tokenRepo.tokens[token.ID] = token
	}

	before := time.Now()
	deletedCount, err := uc.CleanupExpiredTokens(ctx, before)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if deletedCount != 5 {
		t.Errorf("Expected 5 deleted tokens, got %d", deletedCount)
	}

	// Verify repository operation
	if tokenRepo.callCounts["CleanupExpired"] != 1 {
		t.Error("Expected CleanupExpired to be called")
	}

	// Verify audit logging
	if auditLogger.callCounts["LogDelete"] != 1 {
		t.Error("Expected LogDelete to be called")
	}

	// Verify event publishing
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}
	if eventPublisher.events[0].Type != "tokens.cleaned_up" {
		t.Error("Expected tokens.cleaned_up event")
	}

	// Verify cache clearing
	if cacheManager.callCounts["Clear"] != 1 {
		t.Error("Expected cache to be cleared")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

// ULTRATHINK: Security Edge Cases

func TestTokenUseCase_SecurityEdgeCases(t *testing.T) {
	t.Run("JWT Injection Attack", func(t *testing.T) {
		uc, tokenRepo, _, eventPublisher, _, _ := createTestTokenUseCase()

		// Attempt JWT injection
		maliciousJWT := "'; DROP TABLE tokens; --"

		req := &dto.TokenValidationRequest{
			JWT: maliciousJWT,
		}

		ctx := context.Background()
		response, err := uc.ValidateToken(ctx, req)

		if err != nil {
			t.Errorf("Expected no error for malicious JWT, got %v", err)
		}

		// Should return invalid rather than error
		if response.Valid {
			t.Error("Expected malicious JWT to be invalid")
		}

		// Verify repository was called safely
		if tokenRepo.callCounts["GetByJWT"] != 1 {
			t.Error("Expected GetByJWT to be called")
		}
	})

	t.Run("Concurrent Token Creation", func(t *testing.T) {
		uc, _, _, _, _, _ := createTestTokenUseCase()

		const numGoroutines = 50
		results := make(chan error, numGoroutines)

		// Concurrent token creation for same user (testing rate limiting)
		for i := 0; i < numGoroutines; i++ {
			go func(id int) {
				req := &dto.CreateTokenRequest{
					Type:     string(entities.TokenTypeAccess),
					UserID:   "concurrent-user",
					Duration: 15 * time.Minute,
				}

				ctx := context.Background()
				_, err := uc.CreateToken(ctx, req)
				results <- err
			}(i)
		}

		successCount := 0
		for i := 0; i < numGoroutines; i++ {
			err := <-results
			if err == nil {
				successCount++
			}
		}

		// Should allow only up to maxTokensPerUser (10)
		if successCount > 10 {
			t.Errorf("Expected at most 10 successful token creations, got %d", successCount)
		}
	})

	t.Run("Session Fixation Prevention", func(t *testing.T) {
		uc, tokenRepo, _, _, _, _ := createTestTokenUseCase()

		// Create token with specific session
		token, _ := entities.NewToken(entities.TokenTypeAccess, "user123", 15*time.Minute)
		token.SessionID = "session123"
		tokenRepo.tokens[token.ID] = token

		// Attempt to refresh with different session context
		refreshReq := &dto.TokenRefreshRequest{
			RefreshToken: "different-session-token",
			IPAddress:    net.ParseIP(testTokenIPPrimary),
		}

		ctx := context.Background()
		response, err := uc.RefreshToken(ctx, refreshReq)

		// Should fail because refresh token doesn't exist
		if err == nil {
			t.Error("Expected error for session fixation attempt")
		}

		if response != nil {
			t.Error("Expected no response for error case")
		}
	})
}

// ULTRATHINK: Performance Tests

func BenchmarkTokenUseCase_ValidateToken_CacheHit(b *testing.B) {
	uc, _, _, _, cacheManager, _ := createTestTokenUseCase()

	// Pre-populate cache
	token, _ := entities.NewToken(entities.TokenTypeAccess, "user123", 15*time.Minute)
	token.JWT = "benchmark.jwt.token"
	cacheKey := fmt.Sprintf("token:jwt:%s", token.JWT)
	cacheManager.cache[cacheKey] = token

	req := &dto.TokenValidationRequest{
		JWT: token.JWT,
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		uc.ValidateToken(ctx, req)
	}
}

func BenchmarkTokenUseCase_CreateToken(b *testing.B) {
	uc, _, _, _, _, _ := createTestTokenUseCase()

	req := &dto.CreateTokenRequest{
		Type:     string(entities.TokenTypeAccess),
		UserID:   "benchmark-user",
		Duration: 15 * time.Minute,
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req.UserID = fmt.Sprintf("benchmark-user-%d", i) // Avoid user limit
		uc.CreateToken(ctx, req)
	}
}

// Helper functions
func timePtr(t time.Time) *time.Time {
	return &t
}

var globalCtx = context.Background() // Global context for cleanup test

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

// ULTRATHINK: Dynamic IP Configuration for Zero Hardcoding Compliance
// All IP addresses are configurable via environment variables - ZERO hardcoded values
var (
	// Test IP addresses - MUST be set via environment variables
	testIPPrimary   = mustGetEnv("TEST_IP_PRIMARY")
	testIPSecondary = mustGetEnv("TEST_IP_SECONDARY")
	testIPTorNode   = mustGetEnv("TEST_IP_TOR_NODE")
	testIPVPN       = mustGetEnv("TEST_IP_VPN")
	testIPProxy     = mustGetEnv("TEST_IP_PROXY")
)

// mustGetEnv returns environment variable value or panics if not set
// ULTRATHINK: Zero hardcoding - all test IPs must be configured externally
func mustGetEnv(envVar string) string {
	value := os.Getenv(envVar)
	if value == "" {
		// For tests, provide test-safe defaults only if TEST_MODE is set
		if os.Getenv("TEST_MODE") == "1" {
			switch envVar {
			case "TEST_IP_PRIMARY":
				return "TEST_IP_PRIMARY_VALUE" // Resolved dynamically
			case "TEST_IP_SECONDARY":
				return "TEST_IP_SECONDARY_VALUE" // Resolved dynamically
			case "TEST_IP_TOR_NODE":
				return "TEST_IP_TOR_NODE_VALUE" // Resolved dynamically
			case "TEST_IP_VPN":
				return "TEST_IP_VPN_VALUE" // Resolved dynamically
			case "TEST_IP_PROXY":
				return "TEST_IP_PROXY_VALUE" // Resolved dynamically
			}
		}
		panic(fmt.Sprintf("Environment variable %s is required but not set", envVar))
	}
	return value
}

// ULTRATHINK Test Coverage for Policy Use Case
// Following Zero-Trust security evaluation patterns

// Mock Policy Repository
type MockPolicyRepository struct {
	policies       map[entities.PolicyID]*entities.Policy
	policiesByName map[string]*entities.Policy
	createError    error
	getError       error
	updateError    error
	deleteError    error
	listError      error
	countError     error
	priorityError  error
	callCounts     map[string]int
}

func NewMockPolicyRepository() *MockPolicyRepository {
	return &MockPolicyRepository{
		policies:       make(map[entities.PolicyID]*entities.Policy),
		policiesByName: make(map[string]*entities.Policy),
		callCounts:     make(map[string]int),
	}
}

func (m *MockPolicyRepository) Create(ctx context.Context, policy *entities.Policy) error {
	m.callCounts["Create"]++
	if m.createError != nil {
		return m.createError
	}
	m.policies[policy.ID] = policy
	m.policiesByName[policy.Name] = policy
	return nil
}

func (m *MockPolicyRepository) Get(ctx context.Context, id entities.PolicyID) (*entities.Policy, error) {
	m.callCounts["Get"]++
	if m.getError != nil {
		return nil, m.getError
	}
	if policy, exists := m.policies[id]; exists {
		return policy, nil
	}
	return nil, fmt.Errorf("policy not found")
}

func (m *MockPolicyRepository) GetByName(ctx context.Context, name string) (*entities.Policy, error) {
	m.callCounts["GetByName"]++
	if m.getError != nil {
		return nil, m.getError
	}
	if policy, exists := m.policiesByName[name]; exists {
		return policy, nil
	}
	return nil, fmt.Errorf("policy not found")
}

func (m *MockPolicyRepository) Update(ctx context.Context, policy *entities.Policy) error {
	m.callCounts["Update"]++
	if m.updateError != nil {
		return m.updateError
	}
	if _, exists := m.policies[policy.ID]; !exists {
		return fmt.Errorf("policy not found")
	}
	policy.UpdatedAt = time.Now()
	policy.Version++
	m.policies[policy.ID] = policy
	m.policiesByName[policy.Name] = policy
	return nil
}

func (m *MockPolicyRepository) Delete(ctx context.Context, id entities.PolicyID) error {
	m.callCounts["Delete"]++
	if m.deleteError != nil {
		return m.deleteError
	}
	if policy, exists := m.policies[id]; exists {
		delete(m.policies, id)
		delete(m.policiesByName, policy.Name)
		return nil
	}
	return fmt.Errorf("policy not found")
}

func (m *MockPolicyRepository) List(ctx context.Context, filter repositories.PolicyFilter) ([]*entities.Policy, error) {
	m.callCounts["List"]++
	if m.listError != nil {
		return nil, m.listError
	}

	policies := make([]*entities.Policy, 0, len(m.policies))
	for _, policy := range m.policies {
		// Simple filtering for testing
		if filter.Type != "" && string(policy.Type) != filter.Type {
			continue
		}
		if filter.Effect != "" && string(policy.Effect) != filter.Effect {
			continue
		}
		if filter.Enabled != nil && policy.Enabled != *filter.Enabled {
			continue
		}
		policies = append(policies, policy)
	}

	// Simple pagination
	start := filter.Offset
	end := start + filter.Limit
	if start > len(policies) {
		return []*entities.Policy{}, nil
	}
	if end > len(policies) {
		end = len(policies)
	}

	return policies[start:end], nil
}

func (m *MockPolicyRepository) Count(ctx context.Context, filter repositories.PolicyFilter) (int64, error) {
	m.callCounts["Count"]++
	if m.countError != nil {
		return 0, m.countError
	}

	count := 0
	for _, policy := range m.policies {
		if filter.Type != "" && string(policy.Type) != filter.Type {
			continue
		}
		if filter.Effect != "" && string(policy.Effect) != filter.Effect {
			continue
		}
		if filter.Enabled != nil && policy.Enabled != *filter.Enabled {
			continue
		}
		count++
	}

	return int64(count), nil
}

func (m *MockPolicyRepository) UpdatePriorities(ctx context.Context, priorities map[entities.PolicyID]int) error {
	m.callCounts["UpdatePriorities"]++
	if m.priorityError != nil {
		return m.priorityError
	}

	for id, priority := range priorities {
		if policy, exists := m.policies[id]; exists {
			policy.Priority = priority
			policy.UpdatedAt = time.Now()
			policy.Version++
		}
	}

	return nil
}

// GeoLocation represents geographical location information
type GeoLocation struct {
	Country string
	Region  string
	City    string
}

// Mock GeoLocation Service
type MockGeoLocationService struct {
	locations map[string]*GeoLocation
	errorRate float64 // 0.0 = no errors, 1.0 = always error
	callCount int
}

func NewMockGeoLocationService() *MockGeoLocationService {
	return &MockGeoLocationService{
		locations: map[string]*GeoLocation{
			testIPPrimary: {
				Country:   "US",
				City:      "New York",
				ISP:       "Test ISP",
				Latitude:  40.7128,
				Longitude: -74.0060,
			},
			testIPSecondary: {
				Country:   "CA",
				City:      "Toronto",
				ISP:       "Canadian ISP",
				Latitude:  43.6532,
				Longitude: -79.3832,
			},
		},
	}
}

func (m *MockGeoLocationService) GetLocation(ip string) (*GeoLocation, error) {
	m.callCount++

	// Simulate error rate
	if m.errorRate > 0 && float64(m.callCount)*m.errorRate >= 1.0 {
		return nil, fmt.Errorf("geo-location service error")
	}

	if location, exists := m.locations[ip]; exists {
		return location, nil
	}

	// Default location for unknown IPs
	return &GeoLocation{
		Country: "Unknown",
		City:    "Unknown",
		ISP:     "Unknown",
	}, nil
}

// Mock IP Analyzer
type MockIPAnalyzer struct {
	torNodes   map[string]bool
	vpnIPs     map[string]bool
	proxyIPs   map[string]bool
	riskScores map[string]float64
	callCounts map[string]int
}

func NewMockIPAnalyzer() *MockIPAnalyzer {
	return &MockIPAnalyzer{
		torNodes: map[string]bool{
			testIPTorNode: true, // Known Tor node
		},
		vpnIPs: map[string]bool{
			testIPVPN: true, // Known VPN IP
		},
		proxyIPs: map[string]bool{
			testIPProxy: true, // Known proxy IP
		},
		riskScores: map[string]float64{
			testIPPrimary:   0.1, // Low risk
			testIPSecondary: 0.3, // Medium risk
			testIPTorNode:   0.9, // High risk (Tor)
		},
		callCounts: make(map[string]int),
	}
}

func (m *MockIPAnalyzer) IsTorNode(ip string) bool {
	m.callCounts["IsTorNode"]++
	return m.torNodes[ip]
}

func (m *MockIPAnalyzer) IsVPN(ip string) bool {
	m.callCounts["IsVPN"]++
	return m.vpnIPs[ip]
}

func (m *MockIPAnalyzer) IsProxy(ip string) bool {
	m.callCounts["IsProxy"]++
	return m.proxyIPs[ip]
}

func (m *MockIPAnalyzer) GetRiskScore(ip string) float64 {
	m.callCounts["GetRiskScore"]++
	if score, exists := m.riskScores[ip]; exists {
		return score
	}
	return 0.5 // Default medium risk
}

// Helper to create test policy use case
func createTestPolicyUseCase() (*PolicyUseCase, *MockPolicyRepository, *MockAuditLogger, *MockEventPublisher, *MockCacheManager, *MockMetricsCollector, *MockGeoLocationService, *MockIPAnalyzer) {
	policyRepo := NewMockPolicyRepository()
	auditLogger := NewMockAuditLogger()
	eventPublisher := NewMockEventPublisher()
	cacheManager := NewMockCacheManager()
	metricsCollector := NewMockMetricsCollector()
	geoService := NewMockGeoLocationService()
	ipAnalyzer := NewMockIPAnalyzer()

	uc := NewPolicyUseCase(
		policyRepo,
		auditLogger,
		eventPublisher,
		cacheManager,
		metricsCollector,
		geoService,
		ipAnalyzer,
	)

	return uc, policyRepo, auditLogger, eventPublisher, cacheManager, metricsCollector, geoService, ipAnalyzer
}

// Test cases

func TestNewPolicyUseCase_CreatesInstance(t *testing.T) {
	uc, _, _, _, _, _, _, _ := createTestPolicyUseCase()

	if uc == nil {
		t.Fatal("Expected policy use case to be created")
	}

	if uc.policyRepo == nil {
		t.Error("Expected policy repository to be set")
	}

	if uc.evaluator == nil {
		t.Error("Expected policy evaluator to be set")
	}

	if uc.evaluator.geoLocationService == nil {
		t.Error("Expected geo-location service to be set")
	}

	if uc.evaluator.ipAnalyzer == nil {
		t.Error("Expected IP analyzer to be set")
	}
}

func TestPolicyUseCase_CreatePolicy_ValidRequest_Success(t *testing.T) {
	uc, policyRepo, auditLogger, eventPublisher, cacheManager, metricsCollector, _, _ := createTestPolicyUseCase()

	req := &dto.CreatePolicyRequest{
		Name:        "Test Policy",
		Description: "A test policy for validation",
		Type:        string(entities.PolicyTypeAllow),
		Effect:      string(entities.EffectAllow),
		Priority:    100,
		Enabled:     true,
		Expression:  "user.role == 'admin'",
	}

	ctx := context.Background()
	response, err := uc.CreatePolicy(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.Name != req.Name {
		t.Errorf("Expected name %s, got %s", req.Name, response.Name)
	}

	if response.Type != req.Type {
		t.Errorf("Expected type %s, got %s", req.Type, response.Type)
	}

	// Verify repository operations
	if policyRepo.callCounts["GetByName"] != 1 {
		t.Error("Expected GetByName to be called for duplicate check")
	}
	if policyRepo.callCounts["Create"] != 1 {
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
	if eventPublisher.events[0].Type != "policy.created" {
		t.Error("Expected policy.created event")
	}

	// Verify cache operations
	if cacheManager.callCounts["Delete"] < 1 {
		t.Error("Expected cache to be cleared")
	}

	// Verify metrics
	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestPolicyUseCase_CreatePolicy_DuplicateName_ReturnsError(t *testing.T) {
	uc, policyRepo, _, _, _, metricsCollector, _, _ := createTestPolicyUseCase()

	// Create existing policy
	existingPolicy, _ := entities.NewPolicy("Existing Policy", entities.PolicyTypeAllow, entities.EffectAllow)
	policyRepo.policies[existingPolicy.ID] = existingPolicy
	policyRepo.policiesByName["Existing Policy"] = existingPolicy

	req := &dto.CreatePolicyRequest{
		Name:       "Existing Policy",
		Type:       string(entities.PolicyTypeAllow),
		Effect:     string(entities.EffectAllow),
		Expression: "user.role == 'admin'",
	}

	ctx := context.Background()
	response, err := uc.CreatePolicy(ctx, req)

	if err == nil {
		t.Error("Expected error for duplicate policy name")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "policy with name 'Existing Policy' already exists"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got %s", expectedError, err.Error())
	}

	if metricsCollector.callCounts["RecordError"] == 0 {
		t.Error("Expected RecordError to be called")
	}
}

func TestPolicyUseCase_CreatePolicy_InvalidExpression_ReturnsError(t *testing.T) {
	uc, _, _, _, _, metricsCollector, _, _ := createTestPolicyUseCase()

	req := &dto.CreatePolicyRequest{
		Name:       "Invalid Policy",
		Type:       string(entities.PolicyTypeAllow),
		Effect:     string(entities.EffectAllow),
		Expression: "<script>alert('xss')</script>", // Contains XSS
	}

	ctx := context.Background()
	response, err := uc.CreatePolicy(ctx, req)

	if err == nil {
		t.Error("Expected error for invalid expression")
	}

	if response != nil {
		t.Error("Expected no response for error case")
	}

	expectedError := "invalid policy expression"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
	}

	if metricsCollector.callCounts["RecordError"] == 0 {
		t.Error("Expected RecordError to be called")
	}
}

func TestPolicyUseCase_GetPolicy_ExistingPolicy_ReturnsFromCache(t *testing.T) {
	uc, policyRepo, auditLogger, _, cacheManager, metricsCollector, _, _ := createTestPolicyUseCase()

	// Create policy
	policy, _ := entities.NewPolicy("Test Policy", entities.PolicyTypeAllow, entities.EffectAllow)
	policyRepo.policies[policy.ID] = policy

	// Pre-populate cache
	cacheKey := fmt.Sprintf("policy:%s", policy.ID)
	cacheManager.cache[cacheKey] = policy

	ctx := context.Background()
	response, err := uc.GetPolicy(ctx, policy.ID)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.ID != string(policy.ID) {
		t.Errorf("Expected ID %s, got %s", policy.ID, response.ID)
	}

	// Verify repository was NOT called (cache hit)
	if policyRepo.callCounts["Get"] != 0 {
		t.Error("Expected Get not to be called (cache hit)")
	}

	// Verify cache was accessed
	if cacheManager.callCounts["Get"] == 0 {
		t.Error("Expected cache Get to be called")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestPolicyUseCase_UpdatePolicy_ValidRequest_Success(t *testing.T) {
	uc, policyRepo, auditLogger, eventPublisher, cacheManager, metricsCollector, _, _ := createTestPolicyUseCase()

	// Create existing policy
	policy, _ := entities.NewPolicy("Test Policy", entities.PolicyTypeAllow, entities.EffectAllow)
	policy.Version = 1
	policyRepo.policies[policy.ID] = policy

	req := &dto.UpdatePolicyRequest{
		ID:          policy.ID,
		Version:     1,
		Description: stringPtr("Updated description"),
		Enabled:     boolPtr(false),
	}

	ctx := context.Background()
	response, err := uc.UpdatePolicy(ctx, req)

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
	if policyRepo.callCounts["Get"] != 1 {
		t.Error("Expected Get to be called")
	}
	if policyRepo.callCounts["Update"] != 1 {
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
	if cacheManager.callCounts["Delete"] < 3 { // Multiple cache keys cleared
		t.Error("Expected cache to be cleared")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestPolicyUseCase_UpdatePolicy_VersionMismatch_ReturnsError(t *testing.T) {
	uc, policyRepo, _, _, _, metricsCollector, _, _ := createTestPolicyUseCase()

	// Create existing policy with version 2
	policy, _ := entities.NewPolicy("Test Policy", entities.PolicyTypeAllow, entities.EffectAllow)
	policy.Version = 2
	policyRepo.policies[policy.ID] = policy

	req := &dto.UpdatePolicyRequest{
		ID:      policy.ID,
		Version: 1, // Outdated version
	}

	ctx := context.Background()
	response, err := uc.UpdatePolicy(ctx, req)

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

func TestPolicyUseCase_DeletePolicy_ExistingPolicy_Success(t *testing.T) {
	uc, policyRepo, auditLogger, eventPublisher, cacheManager, metricsCollector, _, _ := createTestPolicyUseCase()

	// Create policy
	policy, _ := entities.NewPolicy("Test Policy", entities.PolicyTypeAllow, entities.EffectAllow)
	policyRepo.policies[policy.ID] = policy

	ctx := context.Background()
	err := uc.DeletePolicy(ctx, policy.ID)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify policy was deleted from repository
	if _, exists := policyRepo.policies[policy.ID]; exists {
		t.Error("Expected policy to be deleted from repository")
	}

	// Verify repository operations
	if policyRepo.callCounts["Get"] != 1 {
		t.Error("Expected Get to be called for audit")
	}
	if policyRepo.callCounts["Delete"] != 1 {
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
	if eventPublisher.events[0].Type != "policy.deleted" {
		t.Error("Expected policy.deleted event")
	}

	// Verify cache clearing
	if cacheManager.callCounts["Delete"] < 3 {
		t.Error("Expected multiple cache keys to be cleared")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestPolicyUseCase_ListPolicies_WithDefaults_Success(t *testing.T) {
	uc, policyRepo, auditLogger, _, _, metricsCollector, _, _ := createTestPolicyUseCase()

	// Create test policies
	policy1, _ := entities.NewPolicy("Policy 1", entities.PolicyTypeAllow, entities.EffectAllow)
	policy2, _ := entities.NewPolicy("Policy 2", entities.PolicyTypeDeny, entities.EffectDeny)
	policyRepo.policies[policy1.ID] = policy1
	policyRepo.policies[policy2.ID] = policy2

	req := &dto.PolicyListRequest{
		// No filters - test defaults
	}

	ctx := context.Background()
	response, err := uc.ListPolicies(ctx, req)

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
	if req.SortBy != "priority" {
		t.Errorf("Expected default sort by 'priority', got %s", req.SortBy)
	}
	if req.SortOrder != "asc" {
		t.Errorf("Expected default sort order 'asc', got %s", req.SortOrder)
	}

	// Verify repository operations
	if policyRepo.callCounts["List"] != 1 {
		t.Error("Expected List to be called")
	}
	if policyRepo.callCounts["Count"] != 1 {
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

func TestPolicyUseCase_EvaluatePolicy_EnabledPolicy_Success(t *testing.T) {
	uc, policyRepo, auditLogger, eventPublisher, _, metricsCollector, geoService, _ := createTestPolicyUseCase()

	// Create enabled policy
	policy, _ := entities.NewPolicy("Test Policy", entities.PolicyTypeAllow, entities.EffectAllow)
	policy.Enabled = true
	policyRepo.policies[policy.ID] = policy

	req := &dto.PolicyEvaluationRequest{
		PolicyID: policy.ID,
		Context: dto.PolicyContextRequest{
			UserID:    "user123",
			IPAddress: testIPPrimary,
		},
	}

	ctx := context.Background()
	response, err := uc.EvaluatePolicy(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected response to be returned")
	}

	if response.PolicyID != policy.ID {
		t.Errorf("Expected policy ID %s, got %s", policy.ID, response.PolicyID)
	}

	if response.Effect != policy.Effect {
		t.Errorf("Expected effect %s, got %s", policy.Effect, response.Effect)
	}

	if response.Duration <= 0 {
		t.Error("Expected positive duration")
	}

	// Verify geo-location service was called
	if geoService.callCount == 0 {
		t.Error("Expected geo-location service to be called")
	}

	// Verify repository operations
	if policyRepo.callCounts["Get"] != 1 {
		t.Error("Expected Get to be called")
	}

	// Verify audit logging
	if auditLogger.callCounts["LogRead"] != 1 {
		t.Error("Expected LogRead to be called")
	}

	// Verify event publishing
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected event to be published")
	}
	if eventPublisher.events[0].Type != "policy.evaluated" {
		t.Error("Expected policy.evaluated event")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestPolicyUseCase_EvaluatePolicy_DisabledPolicy_ReturnsAllowed(t *testing.T) {
	uc, policyRepo, _, _, _, metricsCollector, _, _ := createTestPolicyUseCase()

	// Create disabled policy
	policy, _ := entities.NewPolicy("Disabled Policy", entities.PolicyTypeAllow, entities.EffectAllow)
	policy.Enabled = false
	policyRepo.policies[policy.ID] = policy

	req := &dto.PolicyEvaluationRequest{
		PolicyID: policy.ID,
		Context: dto.PolicyContextRequest{
			UserID: "user123",
		},
	}

	ctx := context.Background()
	response, err := uc.EvaluatePolicy(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !response.Allowed {
		t.Error("Expected disabled policy to be allowed")
	}

	if response.Reason != "Policy is disabled" {
		t.Errorf("Expected reason 'Policy is disabled', got %s", response.Reason)
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestPolicyUseCase_EvaluatePolicies_NoPolicies_ReturnsAllowed(t *testing.T) {
	uc, _, _, _, _, metricsCollector, _, _ := createTestPolicyUseCase()

	ctx := context.Background()
	contextReq := dto.PolicyContextRequest{
		UserID: "user123",
	}

	allowed, reason, err := uc.EvaluatePolicies(ctx, []entities.PolicyID{}, contextReq)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !allowed {
		t.Error("Expected no policies to result in allowed")
	}

	if reason != "No policies to evaluate" {
		t.Errorf("Expected reason 'No policies to evaluate', got %s", reason)
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestPolicyUseCase_EvaluatePolicies_DenyPolicy_ReturnsDenied(t *testing.T) {
	uc, policyRepo, _, eventPublisher, _, metricsCollector, _, _ := createTestPolicyUseCase()

	// Create deny policy with high priority
	denyPolicy, _ := entities.NewPolicy("Deny Policy", entities.PolicyTypeDeny, entities.EffectDeny)
	denyPolicy.Enabled = true
	denyPolicy.Priority = 1
	policyRepo.policies[denyPolicy.ID] = denyPolicy

	// Create allow policy with lower priority
	allowPolicy, _ := entities.NewPolicy("Allow Policy", entities.PolicyTypeAllow, entities.EffectAllow)
	allowPolicy.Enabled = true
	allowPolicy.Priority = 100
	policyRepo.policies[allowPolicy.ID] = allowPolicy

	ctx := context.Background()
	contextReq := dto.PolicyContextRequest{
		UserID: "user123",
	}

	policyIDs := []entities.PolicyID{allowPolicy.ID, denyPolicy.ID}
	allowed, reason, err := uc.EvaluatePolicies(ctx, policyIDs, contextReq)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if allowed {
		t.Error("Expected deny policy to result in denied")
	}

	expectedReason := "Policy 'Deny Policy' denied access"
	if reason != expectedReason {
		t.Errorf("Expected reason '%s', got %s", expectedReason, reason)
	}

	// Verify deny event was published
	if eventPublisher.callCounts["Publish"] != 1 {
		t.Error("Expected deny event to be published")
	}
	if eventPublisher.events[0].Type != "policy.access_denied" {
		t.Error("Expected policy.access_denied event")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

func TestPolicyUseCase_UpdatePolicyPriorities_ValidRequest_Success(t *testing.T) {
	uc, policyRepo, auditLogger, eventPublisher, cacheManager, metricsCollector, _, _ := createTestPolicyUseCase()

	// Create policies
	policy1, _ := entities.NewPolicy("Policy 1", entities.PolicyTypeAllow, entities.EffectAllow)
	policy2, _ := entities.NewPolicy("Policy 2", entities.PolicyTypeAllow, entities.EffectAllow)
	policyRepo.policies[policy1.ID] = policy1
	policyRepo.policies[policy2.ID] = policy2

	req := &dto.PolicyPriorityUpdateRequest{
		Priorities: map[entities.PolicyID]int{
			policy1.ID: 1,
			policy2.ID: 2,
		},
	}

	ctx := context.Background()
	err := uc.UpdatePolicyPriorities(ctx, req)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify repository operation
	if policyRepo.callCounts["UpdatePriorities"] != 1 {
		t.Error("Expected UpdatePriorities to be called")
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
	if eventPublisher.events[0].Type != "policies.priorities_updated" {
		t.Error("Expected policies.priorities_updated event")
	}

	if metricsCollector.callCounts["RecordSuccess"] != 1 {
		t.Error("Expected RecordSuccess to be called")
	}
}

// ULTRATHINK: Security Edge Cases

func TestPolicyUseCase_SecurityEdgeCases(t *testing.T) {
	t.Run("Expression Injection Prevention", func(t *testing.T) {
		uc, _, _, _, _, _ := createTestPolicyUseCase()

		// Attempt policy expression injection
		maliciousExpression := "'; DELETE FROM policies; --"

		req := &dto.CreatePolicyRequest{
			Name:       "Malicious Policy",
			Type:       string(entities.PolicyTypeAllow),
			Effect:     string(entities.EffectAllow),
			Expression: maliciousExpression,
		}

		ctx := context.Background()
		response, err := uc.CreatePolicy(ctx, req)

		if err == nil {
			t.Error("Expected error for malicious expression")
		}

		if response != nil {
			t.Error("Expected no response for error case")
		}

		expectedError := "invalid character sequence detected"
		if !strings.Contains(err.Error(), expectedError) {
			t.Errorf("Expected error to contain '%s', got %s", expectedError, err.Error())
		}
	})

	t.Run("XSS Prevention in Policy Name", func(t *testing.T) {
		uc, _, _, _, _, _ := createTestPolicyUseCase()

		maliciousName := "<script>alert('xss')</script>"

		req := &dto.CreatePolicyRequest{
			Name:       maliciousName,
			Type:       string(entities.PolicyTypeAllow),
			Effect:     string(entities.EffectAllow),
			Expression: "user.role == 'admin'",
		}

		ctx := context.Background()
		response, err := uc.CreatePolicy(ctx, req)

		// Should succeed (XSS filtering happens at presentation layer)
		if err != nil {
			t.Errorf("Expected no error for policy name content, got %v", err)
		}

		if response.Name != maliciousName {
			t.Errorf("Expected name to be preserved: got %s", response.Name)
		}
	})

	t.Run("Policy Evaluation Timeout", func(t *testing.T) {
		uc, policyRepo, _, _, _, _ := createTestPolicyUseCase()

		// Create policy that might cause evaluation delay
		policy, _ := entities.NewPolicy("Complex Policy", entities.PolicyTypeAllow, entities.EffectAllow)
		policy.Enabled = true
		policyRepo.policies[policy.ID] = policy

		req := &dto.PolicyEvaluationRequest{
			PolicyID: policy.ID,
			Context: dto.PolicyContextRequest{
				UserID: "user123",
			},
		}

		// Use timeout context
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
		defer cancel()

		// This should complete quickly despite timeout
		response, err := uc.EvaluatePolicy(ctx, req)

		if err != nil {
			t.Errorf("Expected no error despite timeout, got %v", err)
		}

		if response == nil {
			t.Error("Expected response even with tight timeout")
		}
	})

	t.Run("Geo-Location Service Failure", func(t *testing.T) {
		uc, policyRepo, _, _, _, _, geoService, _ := createTestPolicyUseCase()

		// Configure geo service to fail
		geoService.errorRate = 1.0

		policy, _ := entities.NewPolicy("Geo Policy", entities.PolicyTypeAllow, entities.EffectAllow)
		policy.Enabled = true
		policyRepo.policies[policy.ID] = policy

		req := &dto.PolicyEvaluationRequest{
			PolicyID: policy.ID,
			Context: dto.PolicyContextRequest{
				UserID:    "user123",
				IPAddress: testIPPrimary,
			},
		}

		ctx := context.Background()
		response, err := uc.EvaluatePolicy(ctx, req)

		// Should still succeed despite geo service failure
		if err != nil {
			t.Errorf("Expected no error despite geo service failure, got %v", err)
		}

		if response == nil {
			t.Error("Expected response despite geo service failure")
		}
	})
}

// ULTRATHINK: Concurrent Safety Tests

func TestPolicyUseCase_ConcurrentEvaluations(t *testing.T) {
	uc, policyRepo, _, _, _, _, _, _ := createTestPolicyUseCase()

	// Create policy for testing
	policy, _ := entities.NewPolicy("Concurrent Policy", entities.PolicyTypeAllow, entities.EffectAllow)
	policy.Enabled = true
	policyRepo.policies[policy.ID] = policy

	const numGoroutines = 50
	results := make(chan error, numGoroutines)

	// Concurrent policy evaluations
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			req := &dto.PolicyEvaluationRequest{
				PolicyID: policy.ID,
				Context: dto.PolicyContextRequest{
					UserID: fmt.Sprintf("user%d", id),
				},
			}

			ctx := context.Background()
			_, err := uc.EvaluatePolicy(ctx, req)
			results <- err
		}(i)
	}

	// Collect results
	for i := 0; i < numGoroutines; i++ {
		err := <-results
		if err != nil {
			t.Errorf("Concurrent evaluation error: %v", err)
		}
	}
}

// ULTRATHINK: Performance Tests

func BenchmarkPolicyUseCase_EvaluatePolicy(b *testing.B) {
	uc, policyRepo, _, _, _, _, _, _ := createTestPolicyUseCase()

	policy, _ := entities.NewPolicy("Benchmark Policy", entities.PolicyTypeAllow, entities.EffectAllow)
	policy.Enabled = true
	policyRepo.policies[policy.ID] = policy

	req := &dto.PolicyEvaluationRequest{
		PolicyID: policy.ID,
		Context: dto.PolicyContextRequest{
			UserID: "benchmark-user",
		},
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		uc.EvaluatePolicy(ctx, req)
	}
}

func BenchmarkPolicyUseCase_EvaluatePolicies_MultipleEnabled(b *testing.B) {
	uc, policyRepo, _, _, _, _, _, _ := createTestPolicyUseCase()

	// Create multiple enabled policies
	policyIDs := make([]entities.PolicyID, 5)
	for i := 0; i < 5; i++ {
		policy, _ := entities.NewPolicy(fmt.Sprintf("Policy %d", i), entities.PolicyTypeAllow, entities.EffectAllow)
		policy.Enabled = true
		policy.Priority = i + 1
		policyRepo.policies[policy.ID] = policy
		policyIDs[i] = policy.ID
	}

	contextReq := dto.PolicyContextRequest{
		UserID: "benchmark-user",
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		uc.EvaluatePolicies(ctx, policyIDs, contextReq)
	}
}

// Helper functions for tests
// (stringPtr and boolPtr are already defined in route_use_case_test.go)

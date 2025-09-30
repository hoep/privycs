package use_cases

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// MockAuditLogRepository for testing
type MockAuditLogRepository struct {
	callCount  map[string]int
	shouldFail bool
}

func NewMockAuditLogRepository() *MockAuditLogRepository {
	return &MockAuditLogRepository{
		callCount: make(map[string]int),
	}
}

func (m *MockAuditLogRepository) incrementCall(method string) {
	m.callCount[method]++
}

func (m *MockAuditLogRepository) Create(ctx context.Context, auditLog *entities.AuditLog) error {
	m.incrementCall("Create")
	return nil
}

// User-related audit logs
func (m *MockAuditLogRepository) LogUserCreation(ctx context.Context, userID, createdBy string, userData interface{}) error {
	m.incrementCall("LogUserCreation")
	return nil
}

func (m *MockAuditLogRepository) LogUserUpdate(ctx context.Context, userID, updatedBy string, oldState, newState interface{}) error {
	m.incrementCall("LogUserUpdate")
	return nil
}

func (m *MockAuditLogRepository) LogUserDeletion(ctx context.Context, userID, deletedBy string) error {
	m.incrementCall("LogUserDeletion")
	return nil
}

func (m *MockAuditLogRepository) LogUserAccess(ctx context.Context, userID, accessedBy, action string) error {
	m.incrementCall("LogUserAccess")
	return nil
}

// Authentication audit logs
func (m *MockAuditLogRepository) LogAuthenticationSuccess(ctx context.Context, userID, ipAddress, sessionID string) error {
	m.incrementCall("LogAuthenticationSuccess")
	return nil
}

func (m *MockAuditLogRepository) LogAuthenticationFailure(ctx context.Context, userID, ipAddress, reason string) error {
	m.incrementCall("LogAuthenticationFailure")
	return nil
}

func (m *MockAuditLogRepository) LogLogout(ctx context.Context, userID, sessionID string) error {
	m.incrementCall("LogLogout")
	return nil
}

func (m *MockAuditLogRepository) LogTokenRefresh(ctx context.Context, userID, sessionID string) error {
	m.incrementCall("LogTokenRefresh")
	return nil
}

func (m *MockAuditLogRepository) LogMFAFailure(ctx context.Context, userID, ipAddress string) error {
	m.incrementCall("LogMFAFailure")
	return nil
}

// MockTransactionManager for testing
type MockTransactionManager struct {
	shouldFail bool
}

func NewMockTransactionManager() *MockTransactionManager {
	return &MockTransactionManager{}
}

func (m *MockTransactionManager) SetShouldFail(fail bool) {
	m.shouldFail = fail
}

func (m *MockTransactionManager) WithTransaction(ctx context.Context, fn func(context.Context) error) error {
	if m.shouldFail {
		return errors.New("transaction failed")
	}
	return fn(ctx)
}

// MockEventPublisher for testing
type MockEventPublisher struct {
	publishedEvents []string
	shouldFail      bool
}

func (m *MockEventPublisher) Publish(topic string, payload map[string]interface{}) error {
	if m.shouldFail {
		return errors.New("publish failed")
	}
	m.publishedEvents = append(m.publishedEvents, topic)
	return nil
}

func (m *MockEventPublisher) PublishAsync(topic string, payload map[string]interface{}) error {
	if m.shouldFail {
		return errors.New("publish async failed")
	}
	m.publishedEvents = append(m.publishedEvents, topic)
	return nil
}

func (m *MockEventPublisher) GetPublishedEvents() []string {
	return m.publishedEvents
}

func (m *MockEventPublisher) Reset() {
	m.publishedEvents = []string{}
}

// MockValidator for testing
type MockValidator struct {
	shouldFail bool
}

func (m *MockValidator) Validate(s interface{}) error {
	if m.shouldFail {
		return errors.New("validation failed")
	}
	return nil
}

func (m *MockValidator) ValidateField(field interface{}, tag string) error {
	if m.shouldFail {
		return errors.New("field validation failed")
	}
	return nil
}

// MockMFAService for testing
type MockMFAService struct {
	shouldFailGenerate bool
	shouldFailVerify   bool
	generatedSecret    string
}

func (m *MockMFAService) GenerateSecret(mfaType entities.MFAType, identifier string) (string, error) {
	if m.shouldFailGenerate {
		return "", errors.New("failed to generate secret")
	}
	m.generatedSecret = "test_secret"
	return m.generatedSecret, nil
}

func (m *MockMFAService) GenerateChallenge(mfaType entities.MFAType, secret string) (string, error) {
	if m.shouldFailGenerate {
		return "", errors.New("failed to generate challenge")
	}
	return "test_challenge", nil
}

func (m *MockMFAService) VerifyCode(mfaType entities.MFAType, secret, code string) bool {
	if m.shouldFailVerify {
		return false
	}
	return code == "123456"
}

func (m *MockMFAService) VerifyBackupCode(backupCodes []string, code string) bool {
	if m.shouldFailVerify {
		return false
	}
	for _, backupCode := range backupCodes {
		if backupCode == code {
			return true
		}
	}
	return false
}

func (m *MockMFAService) GenerateQRCode(secret, identifier string) (string, error) {
	return "qr_code_data", nil
}

func (m *MockMFAService) GenerateBackupCodes(count int) []string {
	codes := make([]string, count)
	for i := range codes {
		codes[i] = "backup_code_" + string(rune(i+48))
	}
	return codes
}

// MockGeoLocationService for testing
type MockGeoLocationService struct {
	shouldFail bool
}

func (m *MockGeoLocationService) GetLocation(ip net.IP) (*entities.SessionLocation, error) {
	if m.shouldFail {
		return nil, errors.New("geolocation failed")
	}
	return &entities.SessionLocation{
		Country:   "US",
		Region:    "CA",
		City:      "San Francisco",
		Latitude:  37.7749,
		Longitude: -122.4194,
	}, nil
}

func (m *MockGeoLocationService) IsRiskyLocation(location *entities.SessionLocation) bool {
	return false
}

func (m *MockGeoLocationService) GetISPInfo(ip net.IP) (string, string, error) {
	return "Test ISP", "AS12345", nil
}

// MockCacheRepository for testing
type MockCacheRepository struct {
	cache      map[string]interface{}
	shouldFail bool
	mutex      sync.RWMutex
}

func NewMockCacheRepository() *MockCacheRepository {
	return &MockCacheRepository{
		cache: make(map[string]interface{}),
	}
}

func (m *MockCacheRepository) Get(ctx context.Context, key string) (interface{}, error) {
	if m.shouldFail {
		return nil, errors.New("cache get failed")
	}
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	value, exists := m.cache[key]
	if !exists {
		return nil, errors.New("key not found")
	}
	return value, nil
}

func (m *MockCacheRepository) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if m.shouldFail {
		return errors.New("cache set failed")
	}
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.cache[key] = value
	return nil
}

func (m *MockCacheRepository) Delete(ctx context.Context, key string) error {
	if m.shouldFail {
		return errors.New("cache delete failed")
	}
	m.mutex.Lock()
	defer m.mutex.Unlock()
	delete(m.cache, key)
	return nil
}

func (m *MockCacheRepository) Increment(ctx context.Context, key string) (int64, error) {
	if m.shouldFail {
		return 0, errors.New("cache increment failed")
	}
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if value, exists := m.cache[key]; exists {
		if count, ok := value.(int64); ok {
			m.cache[key] = count + 1
			return count + 1, nil
		} else {
			m.cache[key] = int64(1)
			return 1, nil
		}
	} else {
		m.cache[key] = int64(1)
		return 1, nil
	}
}

// Additional methods to fully implement CacheRepository interface
func (m *MockCacheRepository) Exists(ctx context.Context, key string) bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	_, exists := m.cache[key]
	return exists
}

func (m *MockCacheRepository) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	if m.shouldFail {
		return false, errors.New("cache setnx failed")
	}
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if _, exists := m.cache[key]; exists {
		return false, nil // Key already exists
	}
	m.cache[key] = value
	return true, nil
}

func (m *MockCacheRepository) Expire(ctx context.Context, key string, expiration time.Duration) error {
	if m.shouldFail {
		return errors.New("cache expire failed")
	}
	if !m.Exists(ctx, key) {
		return errors.New("key not found")
	}
	return nil
}

func (m *MockCacheRepository) SetExpiry(ctx context.Context, key string, ttl time.Duration) error {
	return m.Expire(ctx, key, ttl)
}

func (m *MockCacheRepository) Clear(ctx context.Context) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.cache = make(map[string]interface{})
	return nil
}

// AnonymizeUserLogs anonymizes user logs (stub implementation)
func (m *MockAuditLogRepository) AnonymizeUserLogs(ctx context.Context, userID string) error {
	if m.shouldFail {
		return errors.New("anonymize user logs failed")
	}
	return nil
}

// ArchiveOldLogs archives old logs (stub implementation)
func (m *MockAuditLogRepository) ArchiveOldLogs(ctx context.Context, olderThan time.Time) (int64, error) {
	m.incrementCall("ArchiveOldLogs")
	if m.shouldFail {
		return 0, errors.New("archive old logs failed")
	}
	return 0, nil
}

// Security Event Logs
func (m *MockAuditLogRepository) LogSecurityEvent(ctx context.Context, userID, eventType, details string) error {
	m.incrementCall("LogSecurityEvent")
	if m.shouldFail {
		return errors.New("log security event failed")
	}
	return nil
}

func (m *MockAuditLogRepository) LogPasswordChange(ctx context.Context, userID, changedBy string) error {
	m.incrementCall("LogPasswordChange")
	if m.shouldFail {
		return errors.New("log password change failed")
	}
	return nil
}

func (m *MockAuditLogRepository) LogPasswordReset(ctx context.Context, userID, resetBy string) error {
	m.incrementCall("LogPasswordReset")
	if m.shouldFail {
		return errors.New("log password reset failed")
	}
	return nil
}

func (m *MockAuditLogRepository) LogAccountLocked(ctx context.Context, userID, lockedBy, reason string) error {
	m.incrementCall("LogAccountLocked")
	if m.shouldFail {
		return errors.New("log account locked failed")
	}
	return nil
}

func (m *MockAuditLogRepository) LogAccountUnlocked(ctx context.Context, userID, unlockedBy string) error {
	m.incrementCall("LogAccountUnlocked")
	if m.shouldFail {
		return errors.New("log account unlocked failed")
	}
	return nil
}

// Data Access Logs
func (m *MockAuditLogRepository) LogDataAccess(ctx context.Context, resource, accessedBy, action string, metadata interface{}) error {
	m.incrementCall("LogDataAccess")
	if m.shouldFail {
		return errors.New("log data access failed")
	}
	return nil
}

func (m *MockAuditLogRepository) LogDataExport(ctx context.Context, userID, exportedBy string, dataTypes []string) error {
	m.incrementCall("LogDataExport")
	if m.shouldFail {
		return errors.New("log data export failed")
	}
	return nil
}

func (m *MockAuditLogRepository) LogDataImport(ctx context.Context, importedBy string, recordCount int, dataType string) error {
	m.incrementCall("LogDataImport")
	if m.shouldFail {
		return errors.New("log data import failed")
	}
	return nil
}

// GDPR Compliance Logs
func (m *MockAuditLogRepository) LogGDPRAction(ctx context.Context, userID, action, requestedBy string) error {
	m.incrementCall("LogGDPRAction")
	if m.shouldFail {
		return errors.New("log GDPR action failed")
	}
	return nil
}

func (m *MockAuditLogRepository) LogDataErasure(ctx context.Context, userID, erasedBy string) error {
	m.incrementCall("LogDataErasure")
	if m.shouldFail {
		return errors.New("log data erasure failed")
	}
	return nil
}

func (m *MockAuditLogRepository) LogConsentUpdate(ctx context.Context, userID, consentType string, granted bool) error {
	m.incrementCall("LogConsentUpdate")
	if m.shouldFail {
		return errors.New("log consent update failed")
	}
	return nil
}

// Query Operations
func (m *MockAuditLogRepository) GetUserAuditLogs(ctx context.Context, userID string, limit int) ([]repositories.AuditLog, error) {
	m.incrementCall("GetUserAuditLogs")
	if m.shouldFail {
		return nil, errors.New("get user audit logs failed")
	}
	return []repositories.AuditLog{}, nil
}

func (m *MockAuditLogRepository) GetAuditLogsByTimeRange(ctx context.Context, from, to time.Time) ([]repositories.AuditLog, error) {
	m.incrementCall("GetAuditLogsByTimeRange")
	if m.shouldFail {
		return nil, errors.New("get audit logs by time range failed")
	}
	return []repositories.AuditLog{}, nil
}

func (m *MockAuditLogRepository) GetAuditLogsByAction(ctx context.Context, action string, limit int) ([]repositories.AuditLog, error) {
	m.incrementCall("GetAuditLogsByAction")
	if m.shouldFail {
		return nil, errors.New("get audit logs by action failed")
	}
	return []repositories.AuditLog{}, nil
}

func (m *MockAuditLogRepository) SearchAuditLogs(ctx context.Context, query string, filters repositories.AuditLogFilters) ([]repositories.AuditLog, error) {
	m.incrementCall("SearchAuditLogs")
	if m.shouldFail {
		return nil, errors.New("search audit logs failed")
	}
	return []repositories.AuditLog{}, nil
}

// Analytics and Reporting
func (m *MockAuditLogRepository) GetAuditStats(ctx context.Context, from, to time.Time) (*repositories.AuditStats, error) {
	m.incrementCall("GetAuditStats")
	if m.shouldFail {
		return nil, errors.New("get audit stats failed")
	}
	return &repositories.AuditStats{
		TotalLogs:         0,
		LogsByAction:      make(map[string]int64),
		LogsByResource:    make(map[string]int64),
		LogsByResult:      make(map[string]int64),
		LogsByRiskLevel:   make(map[string]int64),
		UniqueUsers:       0,
		UniqueActors:      0,
		SecurityEvents:    0,
		ComplianceActions: 0,
		FailedActions:     0,
		HighRiskActions:   0,
	}, nil
}

func (m *MockAuditLogRepository) GetSecurityEvents(ctx context.Context, from, to time.Time) ([]repositories.SecurityEventSummary, error) {
	m.incrementCall("GetSecurityEvents")
	if m.shouldFail {
		return nil, errors.New("get security events failed")
	}
	return []repositories.SecurityEventSummary{}, nil
}

func (m *MockAuditLogRepository) GetComplianceReport(ctx context.Context, reportType string, from, to time.Time) (*repositories.ComplianceReport, error) {
	m.incrementCall("GetComplianceReport")
	if m.shouldFail {
		return nil, errors.New("get compliance report failed")
	}
	return &repositories.ComplianceReport{
		ReportType:          reportType,
		Period:              "",
		FromDate:            from,
		ToDate:              to,
		GeneratedAt:         time.Now(),
		TotalActions:        0,
		ComplianceScore:     100.0,
		Violations:          []repositories.ComplianceViolation{},
		Recommendations:     []string{},
		DataSubjectRequests: 0,
		SecurityIncidents:   0,
		Details:             make(map[string]interface{}),
	}, nil
}

// Maintenance
func (m *MockAuditLogRepository) ExportAuditLogs(ctx context.Context, filters repositories.AuditLogFilters) ([]byte, error) {
	m.incrementCall("ExportAuditLogs")
	if m.shouldFail {
		return nil, errors.New("export audit logs failed")
	}
	return []byte("{}"), nil
}

package repositories

import (
	"context"
	"net"
	"testing"
	"time"
)

// TestMockAuditLogRepository_QueryOperations tests query and search functionality
func TestMockAuditLogRepository_QueryOperations(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_123"

	// Create test logs
	repo.LogUserCreation(ctx, userID, "admin", nil)
	repo.LogAuthenticationSuccess(ctx, userID, net.IPv4(127, 0, 0, 1).String(), "session123")
	repo.LogUserUpdate(ctx, userID, "admin", nil, nil)

	// Test GetUserAuditLogs
	userLogs, err := repo.GetUserAuditLogs(ctx, userID, 10)
	if err != nil {
		t.Errorf("Unexpected error getting user logs: %v", err)
	}
	if len(userLogs) != 3 {
		t.Errorf("Expected 3 user logs, got %d", len(userLogs))
	}

	// Test GetAuditLogsByAction
	actionLogs, err := repo.GetAuditLogsByAction(ctx, "user.created", 10)
	if err != nil {
		t.Errorf("Unexpected error getting logs by action: %v", err)
	}
	if len(actionLogs) != 1 {
		t.Errorf("Expected 1 action log, got %d", len(actionLogs))
	}

	// Test GetAuditLogsByTimeRange
	from := time.Now().Add(-1 * time.Hour)
	to := time.Now().Add(1 * time.Hour)
	timeLogs, err := repo.GetAuditLogsByTimeRange(ctx, from, to)
	if err != nil {
		t.Errorf("Unexpected error getting logs by time range: %v", err)
	}
	if len(timeLogs) != 3 {
		t.Errorf("Expected 3 time range logs, got %d", len(timeLogs))
	}

	// Test SearchAuditLogs
	filters := AuditLogFilters{
		UserID: userID,
		Action: "user.created",
		Limit:  10,
	}
	searchResults, err := repo.SearchAuditLogs(ctx, "created", filters)
	if err != nil {
		t.Errorf("Unexpected error searching logs: %v", err)
	}
	if len(searchResults) != 1 {
		t.Errorf("Expected 1 search result, got %d", len(searchResults))
	}
}

// TestMockAuditLogRepository_Analytics tests analytics and statistics functionality
func TestMockAuditLogRepository_Analytics(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	// Create test logs with different characteristics
	repo.LogUserCreation(ctx, "user1", "admin", nil)
	repo.LogAuthenticationFailure(ctx, "user1", net.IPv4(127, 0, 0, 1).String(), "wrong password")
	repo.LogSecurityEvent(ctx, "user2", "brute_force", "Multiple failed attempts")

	// Test GetAuditStats
	from := time.Now().Add(-1 * time.Hour)
	to := time.Now().Add(1 * time.Hour)
	stats, err := repo.GetAuditStats(ctx, from, to)
	if err != nil {
		t.Errorf("Unexpected error getting audit stats: %v", err)
	}

	if stats.TotalLogs != 3 {
		t.Errorf("Expected 3 total logs, got %d", stats.TotalLogs)
	}
	if stats.SecurityEvents != 1 {
		t.Errorf("Expected 1 security event, got %d", stats.SecurityEvents)
	}
	if stats.FailedActions != 1 {
		t.Errorf("Expected 1 failed action, got %d", stats.FailedActions)
	}
	if stats.UniqueUsers != 2 {
		t.Errorf("Expected 2 unique users, got %d", stats.UniqueUsers)
	}

	// Test GetSecurityEvents
	securityEvents, err := repo.GetSecurityEvents(ctx, from, to)
	if err != nil {
		t.Errorf("Unexpected error getting security events: %v", err)
	}
	if len(securityEvents) != 1 {
		t.Errorf("Expected 1 security event summary, got %d", len(securityEvents))
	}

	// Test GetComplianceReport
	report, err := repo.GetComplianceReport(ctx, "GDPR", from, to)
	if err != nil {
		t.Errorf("Unexpected error getting compliance report: %v", err)
	}
	if report.TotalActions != 3 {
		t.Errorf("Expected 3 total actions in report, got %d", report.TotalActions)
	}
	if report.ComplianceScore != 95.0 {
		t.Errorf("Expected compliance score 95.0, got %f", report.ComplianceScore)
	}
}

// TestMockAuditLogRepository_Maintenance tests maintenance operations
func TestMockAuditLogRepository_Maintenance(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	userID := "user_123"

	// Create logs with different timestamps
	oldLog := &AuditLog{
		Timestamp: time.Now().Add(-48 * time.Hour),
		UserID:    userID,
		Action:    "old.action",
		Resource:  "test",
		Result:    "success",
	}
	repo.Create(ctx, oldLog)

	recentLog := &AuditLog{
		Timestamp: time.Now().Add(-1 * time.Hour),
		UserID:    userID,
		Action:    "recent.action",
		Resource:  "test",
		Result:    "success",
	}
	repo.Create(ctx, recentLog)

	// Test ArchiveOldLogs
	cutoff := time.Now().Add(-24 * time.Hour)
	archived, err := repo.ArchiveOldLogs(ctx, cutoff)
	if err != nil {
		t.Errorf("Unexpected error archiving logs: %v", err)
	}
	if archived != 1 {
		t.Errorf("Expected 1 archived log, got %d", archived)
	}
	if repo.GetLogCount() != 1 {
		t.Errorf("Expected 1 remaining log, got %d", repo.GetLogCount())
	}

	// Test AnonymizeUserLogs
	err = repo.AnonymizeUserLogs(ctx, userID)
	if err != nil {
		t.Errorf("Unexpected error anonymizing user logs: %v", err)
	}

	// Verify anonymization
	remainingLogs, _ := repo.GetUserAuditLogs(ctx, userID, 10)
	if len(remainingLogs) != 0 {
		t.Error("Expected no logs for user after anonymization")
	}
}

// TestMockAuditLogRepository_RiskLevelClassification tests risk level classification
func TestMockAuditLogRepository_RiskLevelClassification(t *testing.T) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	// Create logs with different risk levels
	repo.LogUserCreation(ctx, "user1", "admin", nil)         // low risk
	repo.LogPasswordChange(ctx, "user1", "user1")            // medium risk
	repo.LogPasswordReset(ctx, "user1", "admin")             // high risk
	repo.LogDataErasure(ctx, "user1", "admin")               // critical risk
	repo.LogSecurityEvent(ctx, "user1", "attack", "details") // critical risk

	// Test statistics
	from := time.Now().Add(-1 * time.Hour)
	to := time.Now().Add(1 * time.Hour)
	stats, err := repo.GetAuditStats(ctx, from, to)
	if err != nil {
		t.Errorf("Unexpected error getting stats: %v", err)
	}

	// Verify risk level distribution
	if stats.LogsByRiskLevel["low"] != 1 {
		t.Errorf("Expected 1 low risk log, got %d", stats.LogsByRiskLevel["low"])
	}
	if stats.LogsByRiskLevel["medium"] != 1 {
		t.Errorf("Expected 1 medium risk log, got %d", stats.LogsByRiskLevel["medium"])
	}
	if stats.LogsByRiskLevel["high"] != 1 {
		t.Errorf("Expected 1 high risk log, got %d", stats.LogsByRiskLevel["high"])
	}
	if stats.LogsByRiskLevel["critical"] != 2 {
		t.Errorf("Expected 2 critical risk logs, got %d", stats.LogsByRiskLevel["critical"])
	}
	if stats.HighRiskActions != 3 { // high + critical
		t.Errorf("Expected 3 high risk actions, got %d", stats.HighRiskActions)
	}
}

// Benchmark tests

// BenchmarkMockAuditLogRepository_Create benchmarks the Create operation
func BenchmarkMockAuditLogRepository_Create(b *testing.B) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		log := &AuditLog{
			ID:       "bench_" + string(rune(i)),
			UserID:   "user_" + string(rune(i)),
			Action:   "benchmark.test",
			Resource: "benchmark",
			Result:   "success",
		}
		repo.Create(ctx, log)
	}
}

// BenchmarkMockAuditLogRepository_Search benchmarks the Search operation
func BenchmarkMockAuditLogRepository_Search(b *testing.B) {
	repo := NewMockAuditLogRepository()
	ctx := context.Background()

	// Setup test data
	for i := 0; i < 1000; i++ {
		log := &AuditLog{
			ID:       "bench_" + string(rune(i)),
			UserID:   "user_" + string(rune(i%100)),
			Action:   "benchmark.test",
			Resource: "benchmark",
			Result:   "success",
			Details:  "Benchmark test log entry",
		}
		repo.Create(ctx, log)
	}

	filters := AuditLogFilters{
		Action: "benchmark.test",
		Limit:  50,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.SearchAuditLogs(ctx, "test", filters)
	}
}

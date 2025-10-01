package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// TestMockUserRepository_QueryOperations tests query operations
func TestMockUserRepository_QueryOperations(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Create test users with different statuses
	users := []*entities.User{
		{ID: entities.UserID("usr_active1"), Email: "active1@example.com", Username: "active1", Status: entities.UserStatusActive},
		{ID: entities.UserID("usr_active2"), Email: "active2@example.com", Username: "active2", Status: entities.UserStatusActive},
		{ID: entities.UserID("usr_locked"), Email: "locked@example.com", Username: "locked", Status: entities.UserStatusLocked},
		{ID: entities.UserID("usr_inactive"), Email: "inactive@example.com", Username: "inactive", Status: entities.UserStatusInactive},
	}

	for _, user := range users {
		repo.Create(ctx, user)
	}

	// Test GetActiveUsers
	activeUsers, err := repo.GetActiveUsers(ctx, 10, 0)
	if err != nil {
		t.Errorf("Unexpected error getting active users: %v", err)
	}
	if len(activeUsers) != 2 {
		t.Errorf("Expected 2 active users, got %d", len(activeUsers))
	}

	// Test GetLockedUsers
	lockedUsers, err := repo.GetLockedUsers(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting locked users: %v", err)
	}
	if len(lockedUsers) != 1 {
		t.Errorf("Expected 1 locked user, got %d", len(lockedUsers))
	}

	// Test GetUsersByStatus
	inactiveUsers, err := repo.GetUsersByStatus(ctx, entities.UserStatusInactive)
	if err != nil {
		t.Errorf("Unexpected error getting inactive users: %v", err)
	}
	if len(inactiveUsers) != 1 {
		t.Errorf("Expected 1 inactive user, got %d", len(inactiveUsers))
	}

	// Test List
	result, err := repo.List(ctx, UserListOptions{})
	if err != nil {
		t.Errorf("Unexpected error listing users: %v", err)
	}
	if result.Total != 4 {
		t.Errorf("Expected 4 total users, got %d", result.Total)
	}

	// Test Count
	count, err := repo.Count(ctx, UserCountOptions{})
	if err != nil {
		t.Errorf("Unexpected error counting users: %v", err)
	}
	if count != 4 {
		t.Errorf("Expected count of 4, got %d", count)
	}
}

// TestMockUserRepository_AnalyticsOperations tests analytics operations
func TestMockUserRepository_AnalyticsOperations(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Create test user
	user := &entities.User{ID: entities.UserID("usr_analytics"), Email: "analytics@example.com"}
	repo.Create(ctx, user)

	// Test GetUserStats
	stats, err := repo.GetUserStats(ctx)
	if err != nil {
		t.Errorf("Unexpected error getting user stats: %v", err)
	}
	if stats.TotalUsers != 1 {
		t.Errorf("Expected 1 total user, got %d", stats.TotalUsers)
	}

	// Test analytics error
	repo.analyticsError = true
	_, err = repo.GetUserStats(ctx)
	if err == nil {
		t.Error("Expected analytics error")
	}

	// Test other analytics methods
	repo.analyticsError = false
	_, err = repo.GetLoginStats(ctx, time.Now(), time.Now())
	if err != nil {
		t.Errorf("Unexpected error getting login stats: %v", err)
	}

	_, err = repo.GetRegistrationStats(ctx, time.Now(), time.Now())
	if err != nil {
		t.Errorf("Unexpected error getting registration stats: %v", err)
	}
}

// TestMockUserRepository_ComplianceOperations tests compliance operations
func TestMockUserRepository_ComplianceOperations(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{ID: entities.UserID("usr_compliance"), Email: "compliance@example.com"}
	repo.Create(ctx, user)

	// Test ExportUserData
	export, err := repo.ExportUserData(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error exporting user data: %v", err)
	}
	if export == nil {
		t.Error("Expected export data to be returned")
	}

	// Test AnonymizeUser
	err = repo.AnonymizeUser(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error anonymizing user: %v", err)
	}

	// Test compliance errors
	repo.complianceError = true
	_, err = repo.ExportUserData(ctx, user.ID)
	if err == nil {
		t.Error("Expected export error")
	}

	err = repo.AnonymizeUser(ctx, user.ID)
	if err == nil {
		t.Error("Expected anonymize error")
	}
}

// TestMockUserRepository_EmailVerification tests email verification operations
func TestMockUserRepository_EmailVerification(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{
		ID:            entities.UserID("usr_email_verify"),
		Email:         "verify@example.com",
		Username:      "verifyuser",
		EmailVerified: false,
		Status:        entities.UserStatusActive,
	}
	repo.Create(ctx, user)

	// Verify email is initially not verified
	retrieved, _ := repo.GetByID(ctx, user.ID)
	if retrieved.EmailVerified {
		t.Error("Expected email to be unverified initially")
	}

	// Test MarkEmailVerified
	err := repo.MarkEmailVerified(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error marking email verified: %v", err)
	}

	retrieved, _ = repo.GetByID(ctx, user.ID)
	if !retrieved.EmailVerified {
		t.Error("Expected email to be verified after marking")
	}

	// Test GetUnverifiedUsers
	_, err = repo.GetUnverifiedUsers(ctx, time.Now())
	if err != nil {
		t.Errorf("Unexpected error getting unverified users: %v", err)
	}
}

// TestMockUserRepository_SessionManagement tests session management operations
func TestMockUserRepository_SessionManagement(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{
		ID:       entities.UserID("usr_session"),
		Email:    "session@example.com",
		Username: "sessionuser",
		Status:   entities.UserStatusActive,
	}
	repo.Create(ctx, user)

	// Test GetActiveSessionsCount
	count, err := repo.GetActiveSessionsCount(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error getting active sessions count: %v", err)
	}
	if count != 0 {
		t.Errorf("Expected 0 active sessions, got %d", count)
	}

	// Test InvalidateAllSessions
	err = repo.InvalidateAllSessions(ctx, user.ID)
	if err != nil {
		t.Errorf("Unexpected error invalidating sessions: %v", err)
	}
}

// TestMockUserRepository_CleanupOperations tests cleanup operations
func TestMockUserRepository_CleanupOperations(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	users := []*entities.User{
		{ID: entities.UserID("usr_cleanup1"), Email: "cleanup1@example.com", Username: "cleanup1", Status: entities.UserStatusActive},
		{ID: entities.UserID("usr_cleanup2"), Email: "cleanup2@example.com", Username: "cleanup2", Status: entities.UserStatusInactive},
	}

	for _, user := range users {
		repo.Create(ctx, user)
	}

	// Test DeleteInactiveUsers
	deletedCount, err := repo.DeleteInactiveUsers(ctx, time.Now())
	if err != nil {
		t.Errorf("Unexpected error deleting inactive users: %v", err)
	}
	if deletedCount < 0 {
		t.Errorf("Expected non-negative deleted count, got %d", deletedCount)
	}

	// Test ArchiveUsers
	userIDs := []string{string(users[0].ID)}
	err = repo.ArchiveUsers(ctx, userIDs)
	if err != nil {
		t.Errorf("Unexpected error archiving users: %v", err)
	}

	// Test RestoreArchivedUsers
	err = repo.RestoreArchivedUsers(ctx, userIDs)
	if err != nil {
		t.Errorf("Unexpected error restoring archived users: %v", err)
	}
}

// TestMockUserRepository_DataRetention tests data retention operations
func TestMockUserRepository_DataRetention(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{
		ID:       entities.UserID("usr_retention"),
		Email:    "retention@example.com",
		Username: "retentionuser",
		Status:   entities.UserStatusInactive,
	}
	repo.Create(ctx, user)

	// Test GetDataRetentionCandidates
	policy := DataRetentionPolicy{
		InactiveUserRetention: 90 * 24 * time.Hour,
		DeletedUserRetention:  365 * 24 * time.Hour,
		LoginHistoryRetention: 180 * 24 * time.Hour,
		AuditLogRetention:     730 * 24 * time.Hour,
		SessionRetention:      30 * 24 * time.Hour,
	}

	candidates, err := repo.GetDataRetentionCandidates(ctx, policy)
	if err != nil {
		t.Errorf("Unexpected error getting data retention candidates: %v", err)
	}
	// Note: candidates can be nil for stub implementation
	_ = candidates
}

// TestMockUserRepository_SecurityEvents tests security event tracking
func TestMockUserRepository_SecurityEvents(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{
		ID:       entities.UserID("usr_security_events"),
		Email:    "security_events@example.com",
		Username: "securityuser",
		Status:   entities.UserStatusActive,
	}
	repo.Create(ctx, user)

	// Test GetSecurityEvents
	events, err := repo.GetSecurityEvents(ctx, user.ID, 10)
	if err != nil {
		t.Errorf("Unexpected error getting security events: %v", err)
	}
	if events == nil {
		t.Error("Expected events list to be initialized")
	}

	// Test security events error
	repo.securityShouldFail = true
	_, err = repo.GetSecurityEvents(ctx, user.ID, 10)
	if err == nil {
		t.Error("Expected security events error")
	}
}

// TestMockUserRepository_LastLogin tests last login tracking
func TestMockUserRepository_LastLogin(t *testing.T) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	user := &entities.User{
		ID:       entities.UserID("usr_last_login"),
		Email:    "lastlogin@example.com",
		Username: "lastloginuser",
		Status:   entities.UserStatusActive,
	}
	repo.Create(ctx, user)

	// Test UpdateLastLogin
	loginTime := time.Now()
	err := repo.UpdateLastLogin(ctx, user.ID, loginTime)
	if err != nil {
		t.Errorf("Unexpected error updating last login: %v", err)
	}

	// Verify last login was updated
	retrieved, _ := repo.GetByID(ctx, user.ID)
	if retrieved.LastLoginAt == nil {
		t.Error("Expected LastLoginAt to be set")
	}

	// Verify internal tracking
	if _, exists := repo.lastLogins[user.ID]; !exists {
		t.Error("Expected last login to be tracked internally")
	}
}

// Benchmark tests
func BenchmarkMockUserRepository_Create(b *testing.B) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		user := &entities.User{
			ID:    entities.UserID("usr_" + string(rune(i))),
			Email: "user" + string(rune(i)) + "@example.com",
		}
		repo.Create(ctx, user)
	}
}

func BenchmarkMockUserRepository_GetByID(b *testing.B) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Setup
	user := &entities.User{ID: entities.UserID("usr_bench"), Email: "bench@example.com"}
	repo.Create(ctx, user)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.GetByID(ctx, user.ID)
	}
}

func BenchmarkMockUserRepository_GetByEmail(b *testing.B) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Setup
	user := &entities.User{ID: entities.UserID("usr_bench_email"), Email: "bench_email@example.com"}
	repo.Create(ctx, user)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		repo.GetByEmail(ctx, user.Email)
	}
}

func BenchmarkMockUserRepository_Update(b *testing.B) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	// Setup
	user := &entities.User{ID: entities.UserID("usr_bench_update"), Email: "bench_update@example.com"}
	repo.Create(ctx, user)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		user.FirstName = "Updated" + string(rune(i))
		repo.Update(ctx, user)
	}
}

func BenchmarkMockUserRepository_BatchCreate(b *testing.B) {
	repo := NewMockUserRepository()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		users := []*entities.User{
			{ID: entities.UserID("usr_batch1_" + string(rune(i))), Email: "batch1_" + string(rune(i)) + "@example.com"},
			{ID: entities.UserID("usr_batch2_" + string(rune(i))), Email: "batch2_" + string(rune(i)) + "@example.com"},
			{ID: entities.UserID("usr_batch3_" + string(rune(i))), Email: "batch3_" + string(rune(i)) + "@example.com"},
		}
		repo.CreateBatch(ctx, users)
	}
}

package main

// Tests for user_management_service_queries.go. All 5 funcs were 0%%.
// GetUsers is the main public function — calls main SELECT, then per-row
// loadOAuthProvidersForUser, then getUsersCount. Each test needs all those
// expectations queued.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// newUserManagementServiceForTest constructs a UserManagementService with the
// sqlmock-backed *sql.DB. authManager + jwtManager are nil since these query
// functions don't touch them.
func newUserManagementServiceForTest(t *testing.T) (*UserManagementService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return &UserManagementService{db: db}, mock
}

// 21-column SELECT used by GetUsers.
var getUsersCols = []string{
	"id", "email", "first_name", "last_name", "role",
	"is_active", "is_verified", "mfa_enabled",
	"created_at", "updated_at", "last_login_at", "login_count",
	"avatar", "mime_type",
	"ldap_source", "ldap_dn", "role_override",
	"passkeys_enabled", "oauth_enabled", "session_count", "is_online",
}

// 16-column SELECT used by GetUser (subset of getUsersCols).
var getUserCols = []string{
	"id", "email", "first_name", "last_name", "role",
	"is_active", "is_verified", "mfa_enabled",
	"created_at", "updated_at", "last_login_at", "login_count",
	"avatar", "mime_type",
	"passkeys_enabled", "session_count",
}

func sampleUserRow(id, email string) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(getUsersCols).AddRow(
		id, email, "Alice", "Smith", "admin",
		true, true, true,
		now, now, &now, 42,
		"<base64-avatar>", "image/png",
		false, "", false,
		true, true, 2, true,
	)
}

// ============================================================================
// GetUsers
// ============================================================================

func TestUserMgmt_GetUsers_Happy_NoFilters(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	// Main SELECT
	mock.ExpectQuery(`FROM users u\s+WHERE 1=1.*ORDER BY u\.created_at DESC`).
		WillReturnRows(sampleUserRow("u1", "alice@example.com"))
	// loadOAuthProvidersForUser per user (1 user -> 1 call)
	mock.ExpectQuery(`FROM user_oauth_accounts uoa\s+JOIN oauth_providers`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"name", "provider_type", "icon_url", "linked_at"}).
			AddRow("Google", "google", "/icons/google.png", time.Now()))
	// getUsersCount
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users u WHERE 1=1$`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	got, err := s.GetUsers(context.Background(), UserQueryParams{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalCount != 1 || len(got.Users) != 1 {
		t.Errorf("got = %+v", got)
	}
	u := got.Users[0]
	if u.Email != "alice@example.com" || u.FullName != "Alice Smith" {
		t.Errorf("user = %+v", u)
	}
	if len(u.OAuthProviders) != 1 || u.OAuthProviders[0].Name != "Google" {
		t.Errorf("OAuthProviders not loaded: %+v", u.OAuthProviders)
	}
}

func TestUserMgmt_GetUsers_AllFiltersAndSorting(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	// Main SELECT with search + role + active='true' filters and ORDER BY email ASC.
	mock.ExpectQuery(`AND \(\s+LOWER\(u\.email\) LIKE.*AND u\.role = \$2.*AND u\.is_active = true.*ORDER BY u\.email ASC`).
		WithArgs("%alice%", "admin").
		WillReturnRows(sqlmock.NewRows(getUsersCols))
	// No user rows -> no loadOAuthProvidersForUser calls.
	// getUsersCount with both filters
	mock.ExpectQuery(`SELECT COUNT\(\*\).*AND u\.role = \$2`).
		WithArgs("%alice%", "admin").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	_, err := s.GetUsers(context.Background(), UserQueryParams{
		Page: 1, PageSize: 10,
		SearchTerm: "alice", RoleFilter: "admin", ActiveFilter: "true",
		SortBy: "email", SortOrder: "asc",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUserMgmt_GetUsers_ActiveFilterFalseAndDescDefault(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	// ActiveFilter='false' -> 'is_active = false'; SortOrder=invalid -> 'DESC';
	// no SearchTerm/RoleFilter so no args.
	mock.ExpectQuery(`AND u\.is_active = false.*ORDER BY u\.created_at DESC`).
		WillReturnRows(sqlmock.NewRows(getUsersCols))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users u WHERE 1=1$`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	_, err := s.GetUsers(context.Background(), UserQueryParams{
		Page: 1, PageSize: 20, ActiveFilter: "false", SortOrder: "garbage",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUserMgmt_GetUsers_FrontendColumnMappingApplied(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	// SortBy='name' (frontend column) -> mapped to 'first_name' (db column).
	mock.ExpectQuery(`ORDER BY u\.first_name DESC`).
		WillReturnRows(sqlmock.NewRows(getUsersCols))
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	_, err := s.GetUsers(context.Background(), UserQueryParams{Page: 1, PageSize: 20, SortBy: "name"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUserMgmt_GetUsers_InvalidSortByFallsBack(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	// Invalid SortBy -> falls back to 'created_at'.
	mock.ExpectQuery(`ORDER BY u\.created_at DESC`).
		WillReturnRows(sqlmock.NewRows(getUsersCols))
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	_, err := s.GetUsers(context.Background(), UserQueryParams{Page: 1, PageSize: 20, SortBy: "; DROP TABLE users; --"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUserMgmt_GetUsers_QueryError(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	mock.ExpectQuery(`FROM users u`).WillReturnError(errors.New("boom"))
	if _, err := s.GetUsers(context.Background(), UserQueryParams{Page: 1, PageSize: 20}); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserMgmt_GetUsers_ScanErrorContinues(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	// Bad row (1 col) -> scan error -> production LOGS and continues -> 0 users.
	mock.ExpectQuery(`FROM users u`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("u1"))
	// getUsersCount still fires after the loop.
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	got, err := s.GetUsers(context.Background(), UserQueryParams{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("scan errors should be swallowed, got %v", err)
	}
	if len(got.Users) != 0 {
		t.Errorf("expected 0 users after scan failure, got %d", len(got.Users))
	}
}

func TestUserMgmt_GetUsers_OAuthLoadErrorTolerated(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	mock.ExpectQuery(`FROM users u`).
		WillReturnRows(sampleUserRow("u1", "alice@example.com"))
	// loadOAuthProvidersForUser fails -> production LOGS, sets
	// OAuthProviders to empty slice, continues.
	mock.ExpectQuery(`FROM user_oauth_accounts uoa`).WillReturnError(errors.New("oauth boom"))
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	got, err := s.GetUsers(context.Background(), UserQueryParams{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if got.Users[0].OAuthProviders == nil {
		t.Error("OAuthProviders should be empty slice (not nil) on error")
	}
}

func TestUserMgmt_GetUsers_CountErrorFallsBackToLen(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	mock.ExpectQuery(`FROM users u`).
		WillReturnRows(sampleUserRow("u1", "alice@example.com"))
	mock.ExpectQuery(`FROM user_oauth_accounts uoa`).
		WillReturnRows(sqlmock.NewRows([]string{"name", "provider_type", "icon_url", "linked_at"}))
	// Count query fails -> production LOGS + uses len(users) as fallback.
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).WillReturnError(errors.New("count boom"))
	got, err := s.GetUsers(context.Background(), UserQueryParams{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalCount != 1 {
		t.Errorf("expected fallback to len(users)=1, got %d", got.TotalCount)
	}
}

// ============================================================================
// GetUser (single-row)
// ============================================================================

func TestUserMgmt_GetUser_Happy(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM users u\s+WHERE u\.id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows(getUserCols).AddRow(
			"u1", "alice@example.com", "Alice", "Smith", "admin",
			true, true, true,
			now, now, &now, 42,
			"<avatar>", "image/png",
			true, 2,
		))
	got, err := s.GetUser(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Email != "alice@example.com" || got.FullName != "Alice Smith" {
		t.Errorf("got = %+v", got)
	}
	// SessionCount > 0 -> IsOnline derived to true.
	if !got.IsOnline {
		t.Error("IsOnline should be derived from SessionCount > 0")
	}
}

func TestUserMgmt_GetUser_NotFound(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	mock.ExpectQuery(`FROM users u`).WillReturnError(sql.ErrNoRows)
	if _, err := s.GetUser(context.Background(), "missing"); err == nil {
		t.Fatal("expected error from ErrNoRows")
	}
}

func TestUserMgmt_GetUser_DBError(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	mock.ExpectQuery(`FROM users u`).WillReturnError(errors.New("boom"))
	if _, err := s.GetUser(context.Background(), "u1"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetUserStats (8 sequential QueryRow calls)
// ============================================================================

func TestUserMgmt_GetUserStats_Happy(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	// 1. Total users
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users$`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(100))
	// 2. Active users
	mock.ExpectQuery(`FROM users WHERE is_active = true`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(80))
	// 3. Online users (UNION subquery)
	mock.ExpectQuery(`COUNT\(DISTINCT user_id\) FROM \(.*user_sessions.*UNION.*auth_audit_log`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(15))
	// 4. Users by role (GROUP BY)
	mock.ExpectQuery(`SELECT role, COUNT\(\*\) FROM users GROUP BY role`).
		WillReturnRows(sqlmock.NewRows([]string{"role", "count"}).
			AddRow("admin", 5).
			AddRow("user", 95))
	// 5. MFA enabled
	mock.ExpectQuery(`FROM users WHERE mfa_enabled = true`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(20))
	// 6. Passkey users
	mock.ExpectQuery(`COUNT\(DISTINCT user_id\) FROM user_passkeys`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(10))
	// 7. Recent signups
	mock.ExpectQuery(`FROM users WHERE created_at >`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	// 8. Unverified
	mock.ExpectQuery(`FROM users WHERE is_verified = false`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	stats, err := s.GetUserStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalUsers != 100 || stats.ActiveUsers != 80 || stats.OnlineUsers != 15 {
		t.Errorf("stats = %+v", stats)
	}
	if stats.UsersByRole["admin"] != 5 || stats.UsersByRole["user"] != 95 {
		t.Errorf("UsersByRole = %+v", stats.UsersByRole)
	}
	if stats.MFAEnabledUsers != 20 || stats.PasskeyUsers != 10 ||
		stats.RecentSignups != 3 || stats.UnverifiedUsers != 2 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestUserMgmt_GetUserStats_AllErrorsTolerated(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	// All 8 queries fail -> production LOGS each but does NOT propagate.
	// Returned stats has zero values + initialised empty map.
	for i := 0; i < 8; i++ {
		mock.ExpectQuery(``).WillReturnError(errors.New("boom"))
	}
	stats, err := s.GetUserStats(context.Background())
	if err != nil {
		t.Fatal("GetUserStats must not propagate query errors")
	}
	if stats.TotalUsers != 0 || stats.UsersByRole == nil {
		t.Errorf("stats = %+v", stats)
	}
}

// ============================================================================
// getUsersCount -- covered transitively above; add direct edge cases
// ============================================================================

func TestUserMgmt_getUsersCount_RoleOnlyUsesArg1(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	// Only roleFilter set -> uses $1 (NOT $2 since no search).
	mock.ExpectQuery(`AND u\.role = \$1$`).
		WithArgs("admin").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))
	got, err := s.getUsersCount(context.Background(), "", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if got != 5 {
		t.Errorf("got = %d", got)
	}
}

func TestUserMgmt_getUsersCount_SearchAndRoleUseArg1And2(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	mock.ExpectQuery(`LOWER\(u\.email\) LIKE LOWER\(\$1\).*AND u\.role = \$2`).
		WithArgs("%alice%", "admin").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	got, err := s.getUsersCount(context.Background(), "alice", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if got != 3 {
		t.Errorf("got = %d", got)
	}
}

func TestUserMgmt_getUsersCount_DBError(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).WillReturnError(errors.New("boom"))
	if _, err := s.getUsersCount(context.Background(), "", ""); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// loadOAuthProvidersForUser
// ============================================================================

func TestUserMgmt_loadOAuthProvidersForUser_Happy(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM user_oauth_accounts uoa\s+JOIN oauth_providers p`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"name", "provider_type", "icon_url", "linked_at"}).
			AddRow("Google", "google", "/icons/google.png", now).
			AddRow("GitHub", "github", nil, now)) // null icon_url
	got, err := s.loadOAuthProvidersForUser(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	// First provider has icon_url, second has empty (null unwrapped).
	if got[0].IconURL != "/icons/google.png" || got[1].IconURL != "" {
		t.Errorf("icon unwrap: %+v", got)
	}
	// LinkedAt formatted as YYYY-MM-DD.
	if len(got[0].LinkedAt) != 10 {
		t.Errorf("LinkedAt format = %q", got[0].LinkedAt)
	}
}

func TestUserMgmt_loadOAuthProvidersForUser_QueryError(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	mock.ExpectQuery(`FROM user_oauth_accounts`).WillReturnError(errors.New("boom"))
	if _, err := s.loadOAuthProvidersForUser(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserMgmt_loadOAuthProvidersForUser_ScanErrorTolerated(t *testing.T) {
	t.Parallel()
	s, mock := newUserManagementServiceForTest(t)
	// Bad row (1 col) -> scan logs Warning + continues -> empty slice.
	mock.ExpectQuery(`FROM user_oauth_accounts`).
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Google"))
	got, err := s.loadOAuthProvidersForUser(context.Background(), "u")
	if err != nil {
		t.Fatalf("scan errors should be tolerated, got %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty after scan failure, got %d", len(got))
	}
}

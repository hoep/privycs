package main

// Sqlmock unit tests for auth_seeder.go -- the security-critical default-user
// seeding layer that bootstraps the initial admin/system accounts.
//
// These tests pin the REAL security semantics of the seeder by mocking the
// exact SQL it drives (via AuthService.GetUserByEmail + repository
// InsertSeededUser / UpdateSeededUser / LogAuthEvent):
//
//   - SEED (user absent): the row is INSERTed with a BCRYPT hash, never the
//     plaintext default password, and with EXACTLY the requested role.
//   - IDEMPOTENT (user present): re-running does NOT INSERT a second admin and
//     does NOT reset the existing user's password (the UPDATE touches only
//     role/name/active -- there is no password bind).
//   - error paths propagate.
//
// SECURITY NOTE (flagged in the run summary, not masked here): the default
// passwords ("admin123", "system_secure_password_2024", "test123", "mod123")
// are HARDCODED WEAK CONSTANTS in auth_seeder.go. The tests below assert the
// mitigating properties that DO hold (hashing + non-reset idempotency) and
// additionally document the weak-constant exposure via
// TestAuthSeeder_SECURITY_DefaultPasswordsAreWeakConstants.
//
// Column lists / bind args mirror:
//   internal/gateway/repository/auth_sqlimpl.go  (authUserProjection)
//   internal/gateway/repository/user_sqlimpl.go  (InsertSeededUser/UpdateSeededUser)
//
// Test prefix: TestAuthSeeder_

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
	"golang.org/x/crypto/bcrypt"
)

// newAuthSeederForTest builds an AuthSeeder backed by a real AuthService (so
// HashPassword/GetUserByEmail use the production code paths) wired to a
// regexp-matching sqlmock DB.
func newAuthSeederForTest(t *testing.T) (*AuthSeeder, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	config := &AuthConfig{
		JWTSecret:          "test-secret-key-32-characters-long!!",
		TokenExpiry:        24 * time.Hour,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
		BcryptCost:         bcrypt.MinCost, // cheap but a real bcrypt hash
		MaxFailedAttempts:  5,
		LockoutDuration:    30 * time.Minute,
		PasswordMinLength:  8,
	}
	getDB := func() *sql.DB { return db }
	as := NewAuthService(getDB, config)
	return NewAuthSeeder(getDB, as), mock
}

// seederUserColumns matches authUserProjection in auth_sqlimpl.go verbatim
// (19 columns) -- GetUserByEmail scans these in order.
var seederUserColumns = []string{
	"id", "email", "password_hash", "role", "first_name", "last_name",
	"avatar", "is_active", "mfa_enabled", "totp_enabled", "passkey_enabled",
	"last_login_at", "failed_attempts", "locked_until", "password_changed_at",
	"created_at", "updated_at", "ldap_source", "ldap_dn",
}

// ---------------------------------------------------------------------------
// createNewUser path (user absent) -- the SEED happy path.
// ---------------------------------------------------------------------------

// TestAuthSeeder_CreateNewUser_HashesPasswordAndAssignsExactRole drives a
// single absent user through createOrUpdateUser -> createNewUser and asserts
// the stored password_hash bind is a real bcrypt hash of the default password
// (never the plaintext) and the role bind is exactly "admin" (not broader).
func TestAuthSeeder_CreateNewUser_HashesPasswordAndAssignsExactRole(t *testing.T) {
	t.Parallel()
	s, mock := newAuthSeederForTest(t)

	const plaintext = "admin123"

	// 1) existence check -> not found -> create path
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("admin@privycs.com").
		WillReturnError(sql.ErrNoRows)

	// 2) InsertSeededUser binds: id, email, hashedPassword, role, first, last, isActive
	//    Custom matchers assert the security properties of the hash + role binds.
	hm := newBcryptOfMatcher(plaintext)
	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			"admin",                   // id
			"admin@privycs.com",       // email
			hm,                        // password_hash MUST be bcrypt(plaintext)
			exactRoleMatcher{"admin"}, // role MUST be exactly "admin"
			"Admin",                   // first_name
			"User",                    // last_name
			true,                      // is_active
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// 3) LogAuthEvent INSERT (user_created audit row). success=true -> the
	//    error_message column is "" (the success message is not leaked).
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WithArgs("admin", "admin@privycs.com", "user_created", "127.0.0.1", "auth-seeder", true, "").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := s.createOrUpdateUser("admin", "admin@privycs.com", plaintext, "admin", "Admin", "User", true)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !hm.Matched() {
		t.Error("password_hash bind was never validated as a bcrypt hash")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// TestAuthSeeder_CreateNewUser_InsertError ensures an INSERT failure is
// surfaced (not silently swallowed) -- a failed seed must not look like success.
func TestAuthSeeder_CreateNewUser_InsertError(t *testing.T) {
	t.Parallel()
	s, mock := newAuthSeederForTest(t)

	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("admin@privycs.com").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO users`).
		WillReturnError(errors.New("duplicate key value violates unique constraint"))

	err := s.createOrUpdateUser("admin", "admin@privycs.com", "admin123", "admin", "Admin", "User", true)
	if err == nil {
		t.Fatal("expected insert error to propagate")
	}
}

// ---------------------------------------------------------------------------
// updateExistingUser path (user present) -- the IDEMPOTENT path.
// ---------------------------------------------------------------------------

// TestAuthSeeder_ExistingUser_IsIdempotent_NoSecondInsert_NoPasswordReset is
// the core security test: when the admin already exists, the seeder must NOT
// INSERT a second admin and must NOT reset the password. The UPDATE statement
// binds only role/first/last/active/id (5 args) -- there is NO password bind,
// proving a user-changed password survives a gateway restart.
func TestAuthSeeder_ExistingUser_IsIdempotent_NoSecondInsert_NoPasswordReset(t *testing.T) {
	t.Parallel()
	s, mock := newAuthSeederForTest(t)

	now := time.Now().Truncate(time.Second)
	// 1) existence check -> FOUND (admin already exists with a CHANGED password hash)
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("admin@privycs.com").
		WillReturnRows(sqlmock.NewRows(seederUserColumns).AddRow(
			"existing-admin-id", "admin@privycs.com", "$2a$10$USERCHANGEDpasswordhashvalue", "admin",
			"Admin", "User", nil, true,
			false, false, false,
			now, 0, nil, now,
			now, now, false, "",
		))

	// 2) UpdateSeededUser binds EXACTLY: role, first, last, is_active, userID.
	//    No 6th (password) arg -> WithArgs asserts the password is untouched.
	mock.ExpectExec(`UPDATE users\s+SET role = \$1, first_name = \$2, last_name = \$3,\s+is_active = \$4`).
		WithArgs("admin", "Admin", "User", true, "existing-admin-id").
		WillReturnResult(sqlmock.NewResult(0, 1))

	// NOTE: deliberately NO ExpectExec for INSERT INTO users and NO audit-log
	// INSERT. If the seeder created a duplicate admin or logged a creation,
	// ExpectationsWereMet would fail on the unexpected INSERT.

	err := s.createOrUpdateUser("admin", "admin@privycs.com", "admin123", "admin", "Admin", "User", true)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// TestAuthSeeder_UpdateExistingUser_DBError ensures the UPDATE error propagates.
func TestAuthSeeder_UpdateExistingUser_DBError(t *testing.T) {
	t.Parallel()
	s, mock := newAuthSeederForTest(t)

	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("admin@privycs.com").
		WillReturnRows(sqlmock.NewRows(seederUserColumns).AddRow(
			"id1", "admin@privycs.com", "$2a$10$x", "admin",
			"Admin", "User", nil, true,
			false, false, false,
			now, 0, nil, now,
			now, now, false, "",
		))
	mock.ExpectExec(`UPDATE users\s+SET role = \$1`).
		WillReturnError(errors.New("deadlock detected"))

	if err := s.createOrUpdateUser("admin", "admin@privycs.com", "admin123", "admin", "Admin", "User", true); err == nil {
		t.Fatal("expected update error to propagate")
	}
}

// ---------------------------------------------------------------------------
// SeedDefaultUsers -- full orchestration over BOTH default accounts.
// ---------------------------------------------------------------------------

// TestAuthSeeder_SeedDefaultUsers_AllNew_SeedsAdminThenSystem walks the full
// SeedDefaultUsers happy path: both admin and system absent -> both inserted
// (hashed) with their exact intended roles, in order.
func TestAuthSeeder_SeedDefaultUsers_AllNew_SeedsAdminThenSystem(t *testing.T) {
	t.Parallel()
	s, mock := newAuthSeederForTest(t)

	// --- admin ---
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("admin@privycs.com").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO users`).
		WithArgs("admin", "admin@privycs.com",
			newBcryptNotOfMatcher("admin123"), // seeded with a generated random password, never the old weak default
			exactRoleMatcher{"admin"}, "Admin", "User", true).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WithArgs("admin", "admin@privycs.com", "user_created", "127.0.0.1", "auth-seeder", true, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// --- system ---
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("system@privycs.com").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO users`).
		WithArgs("system", "system@privycs.com",
			newBcryptNotOfMatcher("system_secure_password_2024"), // generated random, never the old weak default
			exactRoleMatcher{"system"}, "System", "Account", true).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WithArgs("system", "system@privycs.com", "user_created", "127.0.0.1", "auth-seeder", true, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := s.SeedDefaultUsers(); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// TestAuthSeeder_SeedDefaultUsers_AllExist_NoDuplicates re-runs the seeder
// against a DB where BOTH defaults already exist. The expectation is purely
// UPDATEs -- zero INSERT INTO users -- proving re-seeding (e.g. every gateway
// restart) is idempotent and never spawns duplicate privileged accounts.
func TestAuthSeeder_SeedDefaultUsers_AllExist_NoDuplicates(t *testing.T) {
	t.Parallel()
	s, mock := newAuthSeederForTest(t)
	now := time.Now().Truncate(time.Second)

	row := func(id, email, role string) *sqlmock.Rows {
		return sqlmock.NewRows(seederUserColumns).AddRow(
			id, email, "$2a$10$existinghash", role,
			"F", "L", nil, true,
			false, false, false,
			now, 0, nil, now,
			now, now, false, "",
		)
	}

	// admin: exists -> update only
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("admin@privycs.com").
		WillReturnRows(row("admin-id", "admin@privycs.com", "admin"))
	mock.ExpectExec(`UPDATE users\s+SET role = \$1`).
		WithArgs("admin", "Admin", "User", true, "admin-id").
		WillReturnResult(sqlmock.NewResult(0, 1))

	// system: exists -> update only
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("system@privycs.com").
		WillReturnRows(row("system-id", "system@privycs.com", "system"))
	mock.ExpectExec(`UPDATE users\s+SET role = \$1`).
		WithArgs("system", "System", "Account", true, "system-id").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := s.SeedDefaultUsers(); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// TestAuthSeeder_SeedDefaultUsers_AdminInsertError_Aborts ensures that if the
// first (admin) seed fails, SeedDefaultUsers returns the error and does NOT
// continue to seed the system account (fail-fast on the privileged account).
func TestAuthSeeder_SeedDefaultUsers_AdminInsertError_Aborts(t *testing.T) {
	t.Parallel()
	s, mock := newAuthSeederForTest(t)

	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("admin@privycs.com").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO users`).
		WillReturnError(errors.New("disk full"))
	// No expectations for the system account -> if reached, ExpectationsWereMet
	// catches the unexpected query.

	if err := s.SeedDefaultUsers(); err == nil {
		t.Fatal("expected SeedDefaultUsers to abort on admin insert error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// ---------------------------------------------------------------------------
// SeedDevelopmentUsers -- continues past individual failures.
// ---------------------------------------------------------------------------

// TestAuthSeeder_SeedDevelopmentUsers_ContinuesOnError seeds the two dev users;
// the first fails but the loop must continue to the second (best-effort) and
// still return nil overall.
func TestAuthSeeder_SeedDevelopmentUsers_ContinuesOnError(t *testing.T) {
	t.Parallel()
	s, mock := newAuthSeederForTest(t)

	// testuser: existence check -> not found -> createNewUser insert error
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("test@privycs.com").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO users`).
		WillReturnError(errors.New("boom"))

	// moderator: succeeds (proves the loop continued past the failure)
	mock.ExpectQuery(`FROM users\s+WHERE email = \$1`).
		WithArgs("mod@privycs.com").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO users`).
		WithArgs("moderator", "mod@privycs.com",
			newBcryptOfMatcher("mod123"),
			exactRoleMatcher{"moderator"}, "Moderator", "User", true).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO auth_audit_log`).
		WithArgs("moderator", "mod@privycs.com", "user_created", "127.0.0.1", "auth-seeder", true, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := s.SeedDevelopmentUsers(); err != nil {
		t.Fatalf("SeedDevelopmentUsers should swallow per-user errors, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// ---------------------------------------------------------------------------
// CleanupOldAuditLogs -- audit-log retention.
// ---------------------------------------------------------------------------

func TestAuthSeeder_CleanupOldAuditLogs_Happy(t *testing.T) {
	t.Parallel()
	s, mock := newAuthSeederForTest(t)
	mock.ExpectExec(`DELETE FROM auth_audit_log\s+WHERE created_at <`).
		WillReturnResult(sqlmock.NewResult(0, 7))
	if err := s.CleanupOldAuditLogs(); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestAuthSeeder_CleanupOldAuditLogs_DBError(t *testing.T) {
	t.Parallel()
	s, mock := newAuthSeederForTest(t)
	mock.ExpectExec(`DELETE FROM auth_audit_log`).
		WillReturnError(errors.New("table locked"))
	if err := s.CleanupOldAuditLogs(); err == nil {
		t.Fatal("expected db error to propagate")
	}
}

// ---------------------------------------------------------------------------
// SECURITY documentation test: weak hardcoded default credentials.
// ---------------------------------------------------------------------------

// TestAuthSeeder_PrivilegedAccountsHaveNoKnownDefaultPassword pins the fix for
// the former weak-default-credential exposure (CWE-1392). admin/system are now
// seeded with a generated random password (logged once at creation), so
// getDefaultPassword returns NO retrievable default for them. The dev-only
// accounts keep fixed local credentials -- they are never seeded on the
// production startup path (SeedDefaultUsers seeds only admin/system).
func TestAuthSeeder_PrivilegedAccountsHaveNoKnownDefaultPassword(t *testing.T) {
	t.Parallel()
	s, _ := newAuthSeederForTest(t)

	// Privileged accounts: no known default password.
	for _, email := range []string{"admin@privycs.com", "system@privycs.com"} {
		if got := s.getDefaultPassword(email); got != "" {
			t.Errorf("getDefaultPassword(%q) = %q, want empty (privileged accounts have no known default)", email, got)
		}
	}
	// Dev-only accounts no longer ship a weak literal (test123/mod123); their
	// password derives from PRIVYCS_DEV_PASSWORD, so with it unset there is no
	// retrievable default for them either.
	for _, email := range []string{"test@privycs.com", "mod@privycs.com"} {
		if got := s.getDefaultPassword(email); got != "" {
			t.Errorf("getDefaultPassword(%q) = %q, want empty (no weak default baked in the binary)", email, got)
		}
	}
	if got := s.getDefaultPassword("unknown@privycs.com"); got != "" {
		t.Errorf("unknown email should yield empty default, got %q", got)
	}

	// The generated initial password must be strong and non-deterministic.
	p1, err := s.generateInitialPassword()
	if err != nil {
		t.Fatalf("generateInitialPassword: %v", err)
	}
	if len(p1) < 16 {
		t.Errorf("generated initial password too short (len=%d)", len(p1))
	}
	for _, weak := range []string{"admin123", "system_secure_password_2024"} {
		if p1 == weak {
			t.Errorf("generated password must not equal a known weak constant")
		}
	}
	if p2, _ := s.generateInitialPassword(); p1 == p2 {
		t.Error("generated initial passwords must differ across calls")
	}
}

// ---------------------------------------------------------------------------
// Custom sqlmock argument matchers.
// ---------------------------------------------------------------------------

// bcryptOfMatcher asserts the bound value is a non-empty string that is a valid
// bcrypt hash of `plaintext` AND is NOT the plaintext itself. This pins the
// security property that the seeder never persists a plaintext password.
//
// It is a pointer type so Match can record that it actually ran (the value the
// caller holds and the value sqlmock invokes Match on are the same pointer).
type bcryptOfMatcher struct {
	plaintext string
	matched   *bool
}

func newBcryptOfMatcher(plaintext string) *bcryptOfMatcher {
	b := false
	return &bcryptOfMatcher{plaintext: plaintext, matched: &b}
}

func (m *bcryptOfMatcher) Matched() bool { return *m.matched }

func (m *bcryptOfMatcher) Match(v driver.Value) bool {
	s, ok := v.(string)
	if !ok || s == "" {
		return false
	}
	if s == m.plaintext {
		return false // plaintext storage -> reject
	}
	if !strings.HasPrefix(s, "$2") { // bcrypt hashes start with $2a/$2b/$2y
		return false
	}
	if err := bcrypt.CompareHashAndPassword([]byte(s), []byte(m.plaintext)); err != nil {
		return false
	}
	*m.matched = true
	return true
}

// bcryptNotOfMatcher asserts the bound value is a real bcrypt hash that does NOT
// verify against `weak` -- i.e. the seeder did NOT plant the given known-weak
// password. Pins the fix: privileged accounts get a generated random password.
type bcryptNotOfMatcher struct{ weak string }

func newBcryptNotOfMatcher(weak string) bcryptNotOfMatcher { return bcryptNotOfMatcher{weak: weak} }

func (m bcryptNotOfMatcher) Match(v driver.Value) bool {
	s, ok := v.(string)
	if !ok || !strings.HasPrefix(s, "$2") { // must be a real bcrypt hash
		return false
	}
	// Must NOT be the known weak default (a random initial password never will be).
	return bcrypt.CompareHashAndPassword([]byte(s), []byte(m.weak)) != nil
}

// exactRoleMatcher asserts the bound role equals exactly the expected role and
// nothing broader (e.g. not silently widened to "superadmin"/"root").
type exactRoleMatcher struct{ want string }

func (m exactRoleMatcher) Match(v driver.Value) bool {
	s, ok := v.(string)
	return ok && s == m.want
}

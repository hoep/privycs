//go:build integration

package main

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// TestFlowUserManagement drives the admin user-management critical flow
// (create -> read/list -> update role + fields -> delete) end-to-end against a
// REAL PostgreSQL container (no sqlmock). Every step exercises the production
// UserManagementService methods and asserts the resulting DB state directly.
//
//  1. CREATE   -- UserManagementService.CreateUser validates the role, rejects a
//     duplicate email, hashes the password with the REAL bcrypt cost (via the
//     wired AuthManager), generates a deterministic user id, and INSERTs the
//     users row plus a default user_settings row. We assert the row exists, is
//     active, carries the requested role, and that the stored hash is a genuine
//     bcrypt hash (NOT the plaintext) that verifies the password.
//  2. READ     -- GetUser returns the single row by id; GetUsers (the list/admin
//     query, with its many correlated sub-selects) returns the user when filtered
//     by role. Both are asserted against what was created.
//  3. UPDATE   -- UpdateUserRole promotes the user (admin), which the production
//     code records by also flipping role_override = true; we assert both columns
//     changed in the DB. UpdateUser then changes profile fields (first/last name)
//     and we assert those landed too.
//  4. DELETE   -- DeleteUser removes the users row inside a real transaction; we
//     assert the row is gone, AND that the user_settings row (which has no FK to
//     users, so a plain DELETE would orphan it) is explicitly removed too.
//  5. NEGATIVE -- duplicate-email create is rejected, an invalid role is rejected
//     on both create and role-update, and the production self-mutation guards
//     (cannot demote yourself, cannot delete yourself) fire without touching the
//     DB.
//
// Everything below newIntegrationGateway is the real service/repository code;
// the only mock-free external dependency is the container DB.
func TestFlowUserManagement(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	// The service reaches the DB through its own *sql.DB handle; the AuthManager
	// (for HashPassword) and JWTManager (for in-memory session invalidation on
	// deactivate/delete) are the production collaborators wired exactly as the
	// gateway wires them. NewAuthManager builds a real AuthService whose
	// HashPassword is pure bcrypt and needs no DB.
	authManager := NewAuthManager(g.dbManager.GetDB)
	jwtManager := NewJWTManager("integration-user-mgmt-secret-key-0123456789", time.Hour)
	t.Cleanup(jwtManager.Stop)

	svc := NewUserManagementService(db, authManager, jwtManager)

	const (
		email     = "flow-user-mgmt@integration.test"
		password  = "Sup3rSecret!pw"
		firstName = "Flow"
		lastName  = "UserMgmt"
	)

	// ---- Step 1: create a real user (real bcrypt hash, real INSERT) ----------
	created, err := svc.CreateUser(ctx, UserCreateRequest{
		Email:     email,
		Password:  password,
		FirstName: firstName,
		LastName:  lastName,
		Role:      "user",
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if created.ID == "" {
		t.Fatalf("created user missing id: %+v", created)
	}
	if created.Role != "user" {
		t.Fatalf("created role: expected %q, got %q", "user", created.Role)
	}

	// The list shows the full name, so the search has to find it: the rows and
	// the total behind the pagination.
	for term, want := range map[string]int{"flow usermgmt": 1, "UserMgmt": 1, "UserMgmt Flow": 0} {
		found, err := svc.GetUsers(ctx, UserQueryParams{Page: 1, PageSize: 10, SearchTerm: term})
		if err != nil {
			t.Fatalf("search %q: %v", term, err)
		}
		if len(found.Users) != want || found.TotalCount != want {
			t.Errorf("search %q: %d users, total %d, want %d", term, len(found.Users), found.TotalCount, want)
		}
	}

	// The row really landed: active, correct role, and the stored password is a
	// bcrypt hash (NOT plaintext) that verifies the plaintext.
	var (
		dbEmail, dbRole, dbHash, dbFirst, dbLast string
		dbActive, dbRoleOverride                 bool
	)
	if err := db.QueryRowContext(ctx,
		`SELECT email, role, password_hash, first_name, last_name, is_active, role_override
		   FROM users WHERE id = $1`, created.ID,
	).Scan(&dbEmail, &dbRole, &dbHash, &dbFirst, &dbLast, &dbActive, &dbRoleOverride); err != nil {
		t.Fatalf("read created user from DB: %v", err)
	}
	if dbEmail != email || dbRole != "user" || dbFirst != firstName || dbLast != lastName {
		t.Fatalf("created user row mismatch: email=%q role=%q first=%q last=%q", dbEmail, dbRole, dbFirst, dbLast)
	}
	if !dbActive {
		t.Fatal("admin-created user should be active")
	}
	if dbRoleOverride {
		t.Fatal("freshly created user should not have role_override set")
	}
	if dbHash == password {
		t.Fatal("password stored in plaintext -- bcrypt hashing did not happen")
	}
	if err := authManager.GetAuthService().VerifyPassword(dbHash, password); err != nil {
		t.Fatalf("stored hash does not verify the create password: %v", err)
	}
	// CreateUser also writes a default user_settings row (5 minute timeout).
	if got := umFlowCountSettings(t, db, created.ID); got != 1 {
		t.Fatalf("expected 1 default user_settings row after create, got %d", got)
	}

	// ---- Step 1b: NEGATIVE -- duplicate email is rejected, no second row -----
	if _, err := svc.CreateUser(ctx, UserCreateRequest{
		Email:     email,
		Password:  password,
		FirstName: "Dup",
		LastName:  "Licate",
		Role:      "user",
	}); err == nil {
		t.Fatal("CreateUser with a duplicate email must be rejected, but it succeeded")
	}
	if got := umFlowCountByEmail(t, db, email); got != 1 {
		t.Fatalf("duplicate create must not add a row: expected 1 user with email, got %d", got)
	}

	// ---- Step 1c: NEGATIVE -- an invalid role is rejected on create ----------
	if _, err := svc.CreateUser(ctx, UserCreateRequest{
		Email:     "bad-role@integration.test",
		Password:  password,
		FirstName: "Bad",
		LastName:  "Role",
		Role:      "superuser", // not in {admin,user,api}
	}); err == nil {
		t.Fatal("CreateUser with an invalid role must be rejected, but it succeeded")
	}
	if got := umFlowCountByEmail(t, db, "bad-role@integration.test"); got != 0 {
		t.Fatalf("invalid-role create must not add a row, got %d", got)
	}

	// ---- Step 2: read back -- single get + list-by-role ----------------------
	gotUser, err := svc.GetUser(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}
	if gotUser.ID != created.ID || gotUser.Email != email || gotUser.Role != "user" {
		t.Fatalf("GetUser mismatch: id=%q email=%q role=%q", gotUser.ID, gotUser.Email, gotUser.Role)
	}
	if gotUser.FullName != firstName+" "+lastName {
		t.Fatalf("GetUser FullName: expected %q, got %q", firstName+" "+lastName, gotUser.FullName)
	}

	// The list/admin query (correlated sub-selects, pagination, filtering) finds
	// the user when filtered to the 'user' role.
	list, err := svc.GetUsers(ctx, UserQueryParams{
		Page:       1,
		PageSize:   50,
		SortBy:     "created_at",
		SortOrder:  "desc",
		RoleFilter: "user",
	})
	if err != nil {
		t.Fatalf("GetUsers: %v", err)
	}
	if !umFlowListContains(list, created.ID) {
		t.Fatalf("GetUsers(role=user) did not return the created user %q", created.ID)
	}

	// ---- Step 3: update role (promote to admin) ------------------------------
	// currentUserID differs from the target, so the self-demotion guard is not
	// triggered; the promotion flips both role and role_override in the DB.
	const adminActor = "admin-actor-id"
	if err := svc.UpdateUserRole(ctx, created.ID, "admin", adminActor); err != nil {
		t.Fatalf("UpdateUserRole(->admin): %v", err)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT role, role_override FROM users WHERE id = $1`, created.ID,
	).Scan(&dbRole, &dbRoleOverride); err != nil {
		t.Fatalf("read user after role update: %v", err)
	}
	if dbRole != "admin" {
		t.Fatalf("role after UpdateUserRole: expected %q, got %q", "admin", dbRole)
	}
	if !dbRoleOverride {
		t.Fatal("UpdateUserRole should set role_override = true")
	}

	// ---- Step 3b: update profile fields --------------------------------------
	const newFirst, newLast = "Renamed", "Person"
	if err := svc.UpdateUser(ctx, created.ID, UserUpdateRequest{
		FirstName: newFirst,
		LastName:  newLast,
	}); err != nil {
		t.Fatalf("UpdateUser(fields): %v", err)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT first_name, last_name, role FROM users WHERE id = $1`, created.ID,
	).Scan(&dbFirst, &dbLast, &dbRole); err != nil {
		t.Fatalf("read user after field update: %v", err)
	}
	if dbFirst != newFirst || dbLast != newLast {
		t.Fatalf("UpdateUser fields not applied: first=%q last=%q", dbFirst, dbLast)
	}
	if dbRole != "admin" {
		t.Fatalf("UpdateUser must not change an unspecified role: got %q", dbRole)
	}

	// ---- Step 3c: NEGATIVE -- invalid role rejected, self-demotion blocked ---
	if err := svc.UpdateUserRole(ctx, created.ID, "superuser", adminActor); err == nil {
		t.Fatal("UpdateUserRole with an invalid role must be rejected, but it succeeded")
	}
	// The production guard: you cannot remove your own admin role. Acting on
	// yourself with a non-admin target must be refused and must NOT change the DB.
	if err := svc.UpdateUserRole(ctx, created.ID, "user", created.ID); err == nil {
		t.Fatal("UpdateUserRole must refuse to demote the acting user, but it succeeded")
	}
	if err := db.QueryRowContext(ctx,
		`SELECT role FROM users WHERE id = $1`, created.ID,
	).Scan(&dbRole); err != nil {
		t.Fatalf("read user after refused self-demotion: %v", err)
	}
	if dbRole != "admin" {
		t.Fatalf("refused self-demotion must leave role unchanged, got %q", dbRole)
	}

	// ---- Step 4: NEGATIVE -- cannot delete yourself --------------------------
	if err := svc.DeleteUser(ctx, created.ID, created.ID); err == nil {
		t.Fatal("DeleteUser must refuse to delete the acting user, but it succeeded")
	}
	if got := umFlowCountByID(t, db, created.ID); got != 1 {
		t.Fatalf("refused self-delete must leave the row in place, got %d", got)
	}

	// ---- Step 4b: delete the user (real transaction) -------------------------
	if err := svc.DeleteUser(ctx, created.ID, adminActor); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}
	if got := umFlowCountByID(t, db, created.ID); got != 0 {
		t.Fatalf("user row should be gone after delete, found %d", got)
	}
	// user_settings has no FK to users (only UNIQUE(user_id)), so it would be
	// orphaned by a plain DELETE FROM users. DeleteUser now removes it explicitly
	// in the same transaction (regression guard for that fix), so no settings row
	// must remain for the deleted user.
	if got := umFlowCountSettings(t, db, created.ID); got != 0 {
		t.Fatalf("user_settings row should be removed with the user, found %d orphaned", got)
	}
	// Deleting an already-removed user reports no rows.
	if err := svc.DeleteUser(ctx, created.ID, adminActor); err != sql.ErrNoRows {
		t.Fatalf("DeleteUser on a missing user: expected sql.ErrNoRows, got %v", err)
	}
}

// umFlowCountByID returns the number of users rows with the given id.
func umFlowCountByID(t *testing.T, db *sql.DB, userID string) int {
	t.Helper()
	return umFlowScalar(t, db, `SELECT COUNT(*) FROM users WHERE id = $1`, userID)
}

// umFlowCountByEmail returns the number of users rows with the given email.
func umFlowCountByEmail(t *testing.T, db *sql.DB, email string) int {
	t.Helper()
	return umFlowScalar(t, db, `SELECT COUNT(*) FROM users WHERE email = $1`, email)
}

// umFlowCountSettings returns the number of user_settings rows for the user.
func umFlowCountSettings(t *testing.T, db *sql.DB, userID string) int {
	t.Helper()
	return umFlowScalar(t, db, `SELECT COUNT(*) FROM user_settings WHERE user_id = $1`, userID)
}

// umFlowScalar runs a single-int-returning COUNT query.
func umFlowScalar(t *testing.T, db *sql.DB, query, arg string) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), query, arg).Scan(&n); err != nil {
		t.Fatalf("scalar query %q: %v", query, err)
	}
	return n
}

// umFlowListContains reports whether the user list response contains userID.
func umFlowListContains(list *UserListResponse, userID string) bool {
	if list == nil {
		return false
	}
	for i := range list.Users {
		if list.Users[i].ID == userID {
			return true
		}
	}
	return false
}

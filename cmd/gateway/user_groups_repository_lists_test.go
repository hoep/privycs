package main

// Addendum to user_groups_repository_test.go covering the 6 List* functions
// that the original test file skipped. These are all multi-row SELECT
// queries with JOINs / aggregates that need their own column-list fixtures.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// ListUserGroups (LEFT JOIN aggregate query with member_count / network_count)
// ============================================================================

func TestUserGroupsRepo_ListUserGroups_AllGroups(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	cols := []string{
		"id", "group_name", "description", "is_active",
		"created_at", "updated_at", "member_count", "network_count",
	}
	now := time.Now().Truncate(time.Second)
	// activeOnly=false -> no WHERE clause.
	mock.ExpectQuery(`FROM user_groups ug\s+LEFT JOIN user_group_members.*GROUP BY ug.id ORDER BY ug.group_name`).
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("g1", "Engineering", "Eng team", true, now, now, 12, 5).
			AddRow("g2", "Marketing", "", false, now, now, 3, 0))
	got, err := r.ListUserGroups(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].MemberCount != 12 || got[1].NetworkCount != 0 {
		t.Errorf("rows = %+v", got)
	}
}

func TestUserGroupsRepo_ListUserGroups_ActiveOnly(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`WHERE ug.is_active = TRUE\s+GROUP BY ug.id`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "group_name", "description", "is_active",
			"created_at", "updated_at", "member_count", "network_count",
		}))
	got, err := r.ListUserGroups(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("len = %d", len(got))
	}
}

func TestUserGroupsRepo_ListUserGroups_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`FROM user_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.ListUserGroups(context.Background(), false); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserGroupsRepo_ListUserGroups_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`FROM user_groups`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("x"))
	if _, err := r.ListUserGroups(context.Background(), false); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ListGroupMembers (JOIN to users for email + full_name aggregation)
// ============================================================================

func TestUserGroupsRepo_ListGroupMembers_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	cols := []string{
		"id", "user_group_id", "user_id", "is_active", "added_at", "added_by",
		"email", "first_name", "last_name", "full_name", "group_name",
	}
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM user_group_members ugm\s+JOIN users u.*WHERE ugm.user_group_id = \$1`).
		WithArgs("g1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("m1", "g1", "u1", true, now, nil,
				"alice@example.com", "Alice", "Smith", "Alice Smith", "Engineering").
			AddRow("m2", "g1", "u2", true, now, "admin",
				"bob@example.com", "Bob", "Jones", "Bob Jones", "Engineering"))
	got, err := r.ListGroupMembers(context.Background(), "g1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].UserEmail != "alice@example.com" || got[1].FullName != "Bob Jones" {
		t.Errorf("members = %+v", got)
	}
}

func TestUserGroupsRepo_ListGroupMembers_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`FROM user_group_members`).WillReturnError(errors.New("boom"))
	if _, err := r.ListGroupMembers(context.Background(), "g1"); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserGroupsRepo_ListGroupMembers_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`FROM user_group_members`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("x"))
	if _, err := r.ListGroupMembers(context.Background(), "g1"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ListUserGroupsForUser (inverse direction: groups for a given user)
// ============================================================================

func TestUserGroupsRepo_ListUserGroupsForUser_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	cols := []string{
		"id", "group_name", "description", "is_active", "created_at", "updated_at",
	}
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM user_groups ug\s+JOIN user_group_members ugm.*WHERE ugm.user_id = \$1`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("g1", "Engineering", "", true, now, now).
			AddRow("g2", "QA", "", true, now, now))
	got, err := r.ListUserGroupsForUser(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].GroupName != "Engineering" {
		t.Errorf("groups = %+v", got)
	}
}

func TestUserGroupsRepo_ListUserGroupsForUser_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`FROM user_groups ug\s+JOIN user_group_members`).WillReturnError(errors.New("boom"))
	if _, err := r.ListUserGroupsForUser(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserGroupsRepo_ListUserGroupsForUser_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`FROM user_groups ug\s+JOIN user_group_members`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("x"))
	if _, err := r.ListUserGroupsForUser(context.Background(), "u"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ListGroupNetworkAccess (JOIN to networks + temporal validity filter)
// ============================================================================

var gnaCols = []string{
	"id", "user_group_id", "network_id", "access_type",
	"allowed_protocols", "allowed_ports", "denied_ports",
	"is_active", "priority", "starts_at", "expires_at",
	"created_at", "updated_at",
	"group_name", "network_name", "network_cidr",
}

func TestUserGroupsRepo_ListGroupNetworkAccess_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM group_network_access gna\s+JOIN user_groups.*WHERE gna.user_group_id = \$1`).
		WithArgs("g1").
		WillReturnRows(sqlmock.NewRows(gnaCols).
			AddRow("acc1", "g1", "net1", "full",
				"{tcp,udp}", "{22,80,443}", "{}",
				true, 100, nil, nil,
				now, now,
				"Engineering", "prod-net", "10.0.0.0/24"))
	got, err := r.ListGroupNetworkAccess(context.Background(), "g1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].NetworkName != "prod-net" {
		t.Errorf("got = %+v", got[0])
	}
	if len(got[0].AllowedProtocols) != 2 || len(got[0].AllowedPorts) != 3 {
		t.Errorf("arrays not converted: protos=%v ports=%v", got[0].AllowedProtocols, got[0].AllowedPorts)
	}
}

func TestUserGroupsRepo_ListGroupNetworkAccess_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`FROM group_network_access`).WillReturnError(errors.New("boom"))
	if _, err := r.ListGroupNetworkAccess(context.Background(), "g"); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserGroupsRepo_ListGroupNetworkAccess_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`FROM group_network_access`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("x"))
	if _, err := r.ListGroupNetworkAccess(context.Background(), "g"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetUserCombinedNetworkAccess (calls stored function get_user_network_access_combined)
// ============================================================================

func TestUserGroupsRepo_GetUserCombinedNetworkAccess_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	src := "g1"
	cols := []string{
		"network_id", "network_name", "network_cidr",
		"access_type", "allowed_protocols", "allowed_ports", "denied_ports",
		"expires_at", "priority", "source_type", "source_id",
	}
	mock.ExpectQuery(`SELECT \* FROM get_user_network_access_combined\(\$1\)`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("net1", "prod", "10.0.0.0/24", "full",
				"{tcp}", "{443}", "{}",
				nil, 100, "group", &src))
	got, err := r.GetUserCombinedNetworkAccess(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].NetworkName != "prod" {
		t.Errorf("got = %+v", got)
	}
}

func TestUserGroupsRepo_GetUserCombinedNetworkAccess_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`get_user_network_access_combined`).WillReturnError(errors.New("boom"))
	if _, err := r.GetUserCombinedNetworkAccess(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserGroupsRepo_GetUserCombinedNetworkAccess_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`get_user_network_access_combined`).
		WillReturnRows(sqlmock.NewRows([]string{"network_id"}).AddRow("x"))
	if _, err := r.GetUserCombinedNetworkAccess(context.Background(), "u"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ListAllGroupNetworkAccess (all groups × all networks; 18 columns incl. created_by/updated_by)
// ============================================================================

var gnaColsFull = []string{
	"id", "user_group_id", "network_id", "access_type",
	"allowed_protocols", "allowed_ports", "denied_ports",
	"is_active", "priority", "starts_at", "expires_at",
	"created_at", "updated_at", "created_by", "updated_by",
	"group_name", "network_name", "network_cidr",
}

func TestUserGroupsRepo_ListAllGroupNetworkAccess_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM group_network_access gna\s+LEFT JOIN user_groups.*LEFT JOIN networks.*ORDER BY gna.created_at DESC`).
		WillReturnRows(sqlmock.NewRows(gnaColsFull).
			AddRow("acc1", "g1", "net1", "full",
				"{tcp,udp}", "{22}", "{}",
				true, 100, nil, nil,
				now, now, nil, nil,
				"Engineering", "prod", "10.0.0.0/24").
			AddRow("acc2", "g2", "net2", "ssh_only",
				"{tcp}", "{22}", "{}",
				true, 50, nil, nil,
				now, now, nil, nil,
				"QA", "staging", "10.1.0.0/24"))
	got, err := r.ListAllGroupNetworkAccess(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].GroupName != "Engineering" || got[1].AccessType != "ssh_only" {
		t.Errorf("got = %+v", got)
	}
}

func TestUserGroupsRepo_ListAllGroupNetworkAccess_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`FROM group_network_access gna\s+LEFT JOIN user_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.ListAllGroupNetworkAccess(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserGroupsRepo_ListAllGroupNetworkAccess_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewUserGroupsRepository(db)
	mock.ExpectQuery(`FROM group_network_access gna\s+LEFT JOIN user_groups`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("x"))
	if _, err := r.ListAllGroupNetworkAccess(context.Background()); err == nil {
		t.Fatal("expected scan error")
	}
}

package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
	"github.com/lib/pq"
)

func newUserGroupsRepoForTest(t *testing.T) (*UserGroupsRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewUserGroupsRepository(db), mock
}

// ===== CreateUserGroup =====

func TestUserGroupsRepo_CreateUserGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	by := "alice"
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO user_groups`).
		WithArgs("admins", "Admin group", &by).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "group_name", "description", "is_active",
			"created_at", "updated_at", "created_by", "updated_by",
		}).AddRow("gid-1", "admins", "Admin group", true, now, now, &by, &by))
	got, err := r.CreateUserGroup(context.Background(), "admins", "Admin group", &by)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "gid-1" || got.GroupName != "admins" {
		t.Errorf("got %+v", got)
	}
}

func TestUserGroupsRepo_CreateUserGroup_Duplicate(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO user_groups`).
		WillReturnError(&pq.Error{Code: "23505"})
	_, err := r.CreateUserGroup(context.Background(), "admins", "", nil)
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("err = %v", err)
	}
}

func TestUserGroupsRepo_CreateUserGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO user_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.CreateUserGroup(context.Background(), "x", "", nil); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateUserGroup =====

func TestUserGroupsRepo_UpdateUserGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	by := "alice"
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`UPDATE user_groups`).
		WithArgs("new", "new desc", &by, "gid-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "group_name", "description", "is_active",
			"created_at", "updated_at", "created_by", "updated_by",
		}).AddRow("gid-1", "new", "new desc", true, now, now, nil, &by))
	got, err := r.UpdateUserGroup(context.Background(), "gid-1", "new", "new desc", &by)
	if err != nil {
		t.Fatal(err)
	}
	if got.GroupName != "new" {
		t.Errorf("got %+v", got)
	}
}

func TestUserGroupsRepo_UpdateUserGroup_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectQuery(`UPDATE user_groups`).WillReturnError(sql.ErrNoRows)
	if _, err := r.UpdateUserGroup(context.Background(), "g", "n", "d", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserGroupsRepo_UpdateUserGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectQuery(`UPDATE user_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.UpdateUserGroup(context.Background(), "g", "n", "d", nil); err == nil {
		t.Fatal("expected error")
	}
}

// ===== DeleteUserGroup =====

func TestUserGroupsRepo_DeleteUserGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectExec(`DELETE FROM user_groups`).
		WithArgs("gid-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteUserGroup(context.Background(), "gid-1"); err != nil {
		t.Fatal(err)
	}
}

func TestUserGroupsRepo_DeleteUserGroup_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectExec(`DELETE FROM user_groups`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteUserGroup(context.Background(), "g"); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserGroupsRepo_DeleteUserGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectExec(`DELETE FROM user_groups`).WillReturnError(errors.New("boom"))
	if err := r.DeleteUserGroup(context.Background(), "g"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== AddGroupMember =====

func TestUserGroupsRepo_AddGroupMember_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	by := "alice"
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO user_group_members`).
		WithArgs("gid-1", "uid-1", &by).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_group_id", "user_id", "is_active", "added_at", "added_by",
		}).AddRow("mid-1", "gid-1", "uid-1", true, now, &by))
	got, err := r.AddGroupMember(context.Background(), "gid-1", "uid-1", &by)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "mid-1" {
		t.Errorf("got %+v", got)
	}
}

func TestUserGroupsRepo_AddGroupMember_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO user_group_members`).WillReturnError(errors.New("boom"))
	if _, err := r.AddGroupMember(context.Background(), "g", "u", nil); err == nil {
		t.Fatal("expected error")
	}
}

// ===== RemoveGroupMember =====

func TestUserGroupsRepo_RemoveGroupMember_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectExec(`UPDATE user_group_members`).
		WithArgs("gid-1", "uid-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.RemoveGroupMember(context.Background(), "gid-1", "uid-1"); err != nil {
		t.Fatal(err)
	}
}

func TestUserGroupsRepo_RemoveGroupMember_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectExec(`UPDATE user_group_members`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.RemoveGroupMember(context.Background(), "g", "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserGroupsRepo_RemoveGroupMember_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectExec(`UPDATE user_group_members`).WillReturnError(errors.New("boom"))
	if err := r.RemoveGroupMember(context.Background(), "g", "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GrantGroupNetworkAccess =====

func TestUserGroupsRepo_GrantGroupNetworkAccess_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	by := "alice"
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO group_network_access`).
		WithArgs("gid-1", "net-1", "full", &by).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_group_id", "network_id", "access_type",
			"allowed_protocols", "allowed_ports", "denied_ports",
			"is_active", "priority", "starts_at", "expires_at",
			"created_at", "updated_at", "created_by", "updated_by",
		}).AddRow("aid-1", "gid-1", "net-1", "full",
			pq.StringArray{}, pq.Int64Array{}, pq.StringArray{},
			true, 100, nil, nil, now, now, &by, &by))
	got, err := r.GrantGroupNetworkAccess(context.Background(), "gid-1", "net-1", "full", &by)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "aid-1" || got.AccessType != "full" {
		t.Errorf("got %+v", got)
	}
}

func TestUserGroupsRepo_GrantGroupNetworkAccess_InvalidType(t *testing.T) {
	t.Parallel()
	r, _ := newUserGroupsRepoForTest(t)
	if _, err := r.GrantGroupNetworkAccess(context.Background(), "g", "n", "bogus", nil); err == nil {
		t.Fatal("invalid access_type should be rejected")
	}
}

func TestUserGroupsRepo_GrantGroupNetworkAccess_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO group_network_access`).WillReturnError(errors.New("boom"))
	if _, err := r.GrantGroupNetworkAccess(context.Background(), "g", "n", "full", nil); err == nil {
		t.Fatal("expected error")
	}
}

// ===== RevokeGroupNetworkAccess =====

func TestUserGroupsRepo_RevokeGroupNetworkAccess_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectExec(`UPDATE group_network_access`).
		WithArgs("gid-1", "net-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.RevokeGroupNetworkAccess(context.Background(), "gid-1", "net-1"); err != nil {
		t.Fatal(err)
	}
}

func TestUserGroupsRepo_RevokeGroupNetworkAccess_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectExec(`UPDATE group_network_access`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.RevokeGroupNetworkAccess(context.Background(), "g", "n"); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserGroupsRepo_RevokeGroupNetworkAccess_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectExec(`UPDATE group_network_access`).WillReturnError(errors.New("boom"))
	if err := r.RevokeGroupNetworkAccess(context.Background(), "g", "n"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== IsUserInGroup =====

func TestUserGroupsRepo_IsUserInGroup_True(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectQuery(`SELECT EXISTS`).
		WithArgs("uid-1", "gid-1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	in, err := r.IsUserInGroup(context.Background(), "uid-1", "gid-1")
	if err != nil {
		t.Fatal(err)
	}
	if !in {
		t.Error("expected true")
	}
}

func TestUserGroupsRepo_IsUserInGroup_False(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectQuery(`SELECT EXISTS`).
		WithArgs("uid-1", "gid-1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	in, err := r.IsUserInGroup(context.Background(), "uid-1", "gid-1")
	if err != nil {
		t.Fatal(err)
	}
	if in {
		t.Error("expected false")
	}
}

func TestUserGroupsRepo_IsUserInGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectQuery(`SELECT EXISTS`).WillReturnError(errors.New("boom"))
	if _, err := r.IsUserInGroup(context.Background(), "u", "g"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetUserGroup =====

func TestUserGroupsRepo_GetUserGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM user_groups ug.*WHERE ug\.id = \$1`).
		WithArgs("gid-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "group_name", "description", "is_active",
			"created_at", "updated_at", "created_by", "updated_by",
			"member_count", "network_count",
		}).AddRow("gid-1", "admins", "", true, now, now, nil, nil, 5, 2))
	got, err := r.GetUserGroup(context.Background(), "gid-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.MemberCount != 5 || got.NetworkCount != 2 {
		t.Errorf("got %+v", got)
	}
}

func TestUserGroupsRepo_GetUserGroup_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectQuery(`FROM user_groups`).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetUserGroup(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestUserGroupsRepo_GetUserGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newUserGroupsRepoForTest(t)
	mock.ExpectQuery(`FROM user_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.GetUserGroup(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

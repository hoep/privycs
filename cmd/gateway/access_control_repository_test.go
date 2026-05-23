package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newAccessControlRepoForTest(t *testing.T) (*AccessControlRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewAccessControlRepository(db), mock
}

var networkGroupCols = []string{
	"id", "group_name", "description", "color", "icon",
	"is_active", "created_at", "updated_at", "created_by",
}

var networkGroupColsWithCount = []string{
	"id", "group_name", "description", "color", "icon",
	"is_active", "created_at", "updated_at", "created_by", "member_count",
}

var networkGroupColsWithUpdatedBy = []string{
	"id", "group_name", "description", "color", "icon",
	"is_active", "created_at", "updated_at", "created_by", "updated_by",
}

// ===== CreateNetworkGroup =====

func TestAccessControlRepo_CreateNetworkGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	by := "alice"
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO network_groups`).
		WithArgs("dev", "Dev networks", "#blue", "icon", &by).
		WillReturnRows(sqlmock.NewRows(networkGroupCols).
			AddRow("gid-1", "dev", "Dev networks", "#blue", "icon", true, now, now, &by))
	got, err := r.CreateNetworkGroup(context.Background(), "dev", "Dev networks", "#blue", "icon", &by)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "gid-1" || got.MemberCount != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestAccessControlRepo_CreateNetworkGroup_Duplicate(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO network_groups`).
		WillReturnError(errors.New("duplicate key value violates unique constraint"))
	_, err := r.CreateNetworkGroup(context.Background(), "dev", "", "", "", nil)
	if !errors.Is(err, ErrDuplicateNetworkGroup) {
		t.Errorf("err = %v, want ErrDuplicateNetworkGroup", err)
	}
}

func TestAccessControlRepo_CreateNetworkGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO network_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.CreateNetworkGroup(context.Background(), "x", "", "", "", nil); err == nil {
		t.Fatal("expected error")
	}
}

// ===== ListNetworkGroups =====

func TestAccessControlRepo_ListNetworkGroups_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM network_groups ng\s+LEFT JOIN network_group_members`).
		WillReturnRows(sqlmock.NewRows(networkGroupColsWithCount).
			AddRow("g1", "dev", "Dev", "blue", "icon1", true, now, now, nil, 3).
			AddRow("g2", "prod", "Prod", "red", "icon2", true, now, now, nil, 5))
	got, err := r.ListNetworkGroups(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d", len(got))
	}
	if got[0].MemberCount != 3 {
		t.Error("member count not unwrapped")
	}
}

func TestAccessControlRepo_ListNetworkGroups_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM network_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.ListNetworkGroups(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== AddNetworkToGroup =====

func TestAccessControlRepo_AddNetworkToGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	by := "alice"
	mock.ExpectExec(`INSERT INTO network_group_members`).
		WithArgs("gid-1", "nid-1", &by).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := r.AddNetworkToGroup(context.Background(), "gid-1", "nid-1", &by); err != nil {
		t.Fatal(err)
	}
}

func TestAccessControlRepo_AddNetworkToGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectExec(`INSERT INTO network_group_members`).WillReturnError(errors.New("boom"))
	if err := r.AddNetworkToGroup(context.Background(), "g", "n", nil); err == nil {
		t.Fatal("expected error")
	}
}

// ===== RemoveNetworkFromGroup =====

func TestAccessControlRepo_RemoveNetworkFromGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectExec(`DELETE FROM network_group_members`).
		WithArgs("gid-1", "nid-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.RemoveNetworkFromGroup(context.Background(), "gid-1", "nid-1"); err != nil {
		t.Fatal(err)
	}
}

func TestAccessControlRepo_RemoveNetworkFromGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectExec(`DELETE FROM network_group_members`).WillReturnError(errors.New("boom"))
	if err := r.RemoveNetworkFromGroup(context.Background(), "g", "n"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateNetworkGroup =====

func TestAccessControlRepo_UpdateNetworkGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	by := "alice"
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`UPDATE network_groups\s+SET group_name`).
		WithArgs("dev2", "desc2", "red", "newicon", &by, "gid-1").
		WillReturnRows(sqlmock.NewRows(networkGroupColsWithUpdatedBy).
			AddRow("gid-1", "dev2", "desc2", "red", "newicon", true, now, now, nil, &by))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM network_group_members`).
		WithArgs("gid-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))
	got, err := r.UpdateNetworkGroup(context.Background(), "gid-1", "dev2", "desc2", "red", "newicon", &by)
	if err != nil {
		t.Fatal(err)
	}
	if got.GroupName != "dev2" || got.MemberCount != 5 {
		t.Errorf("got %+v", got)
	}
}

func TestAccessControlRepo_UpdateNetworkGroup_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`UPDATE network_groups`).WillReturnError(sql.ErrNoRows)
	if _, err := r.UpdateNetworkGroup(context.Background(), "g", "", "", "", "", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestAccessControlRepo_UpdateNetworkGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`UPDATE network_groups`).WillReturnError(errors.New("boom"))
	if _, err := r.UpdateNetworkGroup(context.Background(), "g", "", "", "", "", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestAccessControlRepo_UpdateNetworkGroup_CountFallback(t *testing.T) {
	t.Parallel()
	// MemberCount fallback to 0 if count query fails (production code swallows the error).
	r, mock := newAccessControlRepoForTest(t)
	by := "alice"
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`UPDATE network_groups`).
		WillReturnRows(sqlmock.NewRows(networkGroupColsWithUpdatedBy).
			AddRow("gid-1", "n", "", "", "", true, now, now, nil, &by))
	mock.ExpectQuery(`SELECT COUNT`).WillReturnError(errors.New("count failed"))
	got, err := r.UpdateNetworkGroup(context.Background(), "gid-1", "n", "", "", "", &by)
	if err != nil {
		t.Fatalf("count error should be swallowed: %v", err)
	}
	if got.MemberCount != 0 {
		t.Error("MemberCount should fall back to 0")
	}
}

// ===== DeleteNetworkGroup =====

func TestAccessControlRepo_DeleteNetworkGroup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM access_control_matrix WHERE network_group_id`).
		WithArgs("gid-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`UPDATE network_groups SET is_active = false`).
		WithArgs("gid-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteNetworkGroup(context.Background(), "gid-1"); err != nil {
		t.Fatal(err)
	}
}

func TestAccessControlRepo_DeleteNetworkGroup_InUse(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	err := r.DeleteNetworkGroup(context.Background(), "gid-1")
	if err == nil {
		t.Fatal("expected in-use error")
	}
}

func TestAccessControlRepo_DeleteNetworkGroup_CheckUsageError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).WillReturnError(errors.New("boom"))
	if err := r.DeleteNetworkGroup(context.Background(), "g"); err == nil {
		t.Fatal("expected error")
	}
}

func TestAccessControlRepo_DeleteNetworkGroup_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`UPDATE network_groups`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteNetworkGroup(context.Background(), "g"); err == nil {
		t.Fatal("expected error")
	}
}

func TestAccessControlRepo_DeleteNetworkGroup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`UPDATE network_groups`).WillReturnError(errors.New("boom"))
	if err := r.DeleteNetworkGroup(context.Background(), "g"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetNetworkGroupMembers =====

func TestAccessControlRepo_GetNetworkGroupMembers_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM networks n\s+INNER JOIN network_group_members`).
		WithArgs("gid-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "network_name", "network_cidr", "network_type",
			"location", "description", "is_active",
		}).
			AddRow("nid-1", "office", "10.0.0.0/24", "vpn", "Berlin", "Office network", true).
			AddRow("nid-2", "dev", "10.1.0.0/24", "vpn", nil, nil, true))
	got, err := r.GetNetworkGroupMembers(context.Background(), "gid-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d", len(got))
	}
	if got[0]["location"] != "Berlin" {
		t.Error("location not unwrapped")
	}
	if _, hasLoc := got[1]["location"]; hasLoc {
		t.Error("NULL location should not appear in map")
	}
}

func TestAccessControlRepo_GetNetworkGroupMembers_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM networks`).WillReturnError(errors.New("boom"))
	if _, err := r.GetNetworkGroupMembers(context.Background(), "g"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GrantAccess validation =====

func TestAccessControlRepo_GrantAccess_NoSubject(t *testing.T) {
	t.Parallel()
	r, _ := newAccessControlRepoForTest(t)
	uid := "u"
	if _, err := r.GrantAccess(context.Background(), &GrantAccessRequest{
		NetworkID: &uid, AccessType: "full",
	}); err == nil {
		t.Fatal("no subject should fail")
	}
}

func TestAccessControlRepo_GrantAccess_MultipleSubjects(t *testing.T) {
	t.Parallel()
	r, _ := newAccessControlRepoForTest(t)
	uid := "u"
	gid := "g"
	nid := "n"
	if _, err := r.GrantAccess(context.Background(), &GrantAccessRequest{
		UserID: &uid, UserGroupID: &gid,
		NetworkID: &nid, AccessType: "full",
	}); err == nil {
		t.Fatal("multiple subjects should fail")
	}
}

func TestAccessControlRepo_GrantAccess_NoObject(t *testing.T) {
	t.Parallel()
	r, _ := newAccessControlRepoForTest(t)
	uid := "u"
	if _, err := r.GrantAccess(context.Background(), &GrantAccessRequest{
		UserID: &uid, AccessType: "full",
	}); err == nil {
		t.Fatal("no object should fail")
	}
}

func TestAccessControlRepo_GrantAccess_MultipleObjects(t *testing.T) {
	t.Parallel()
	r, _ := newAccessControlRepoForTest(t)
	uid := "u"
	nid := "n"
	ngid := "ng"
	if _, err := r.GrantAccess(context.Background(), &GrantAccessRequest{
		UserID:    &uid,
		NetworkID: &nid, NetworkGroupID: &ngid,
		AccessType: "full",
	}); err == nil {
		t.Fatal("multiple objects should fail")
	}
}

// ===== RevokeAccess =====

func TestAccessControlRepo_RevokeAccess_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectExec(`DELETE FROM access_control_matrix WHERE id`).
		WithArgs("grant-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.RevokeAccess(context.Background(), "grant-1"); err != nil {
		t.Fatal(err)
	}
}

func TestAccessControlRepo_RevokeAccess_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectExec(`DELETE FROM access_control_matrix`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.RevokeAccess(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestAccessControlRepo_RevokeAccess_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectExec(`DELETE FROM access_control_matrix`).WillReturnError(errors.New("boom"))
	if err := r.RevokeAccess(context.Background(), "g"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== CanUserAccessNetwork =====

func TestAccessControlRepo_CanUserAccessNetwork_True(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	// CanUserAccessNetwork delegates to a stored function returning a bool.
	mock.ExpectQuery(`SELECT can_user_access_network`).
		WithArgs("u", "n").
		WillReturnRows(sqlmock.NewRows([]string{"can_user_access_network"}).AddRow(true))
	can, err := r.CanUserAccessNetwork(context.Background(), "u", "n")
	if err != nil {
		t.Fatal(err)
	}
	if !can {
		t.Error("expected true")
	}
}

func TestAccessControlRepo_CanUserAccessNetwork_False(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`SELECT can_user_access_network`).
		WithArgs("u", "n").
		WillReturnRows(sqlmock.NewRows([]string{"can_user_access_network"}).AddRow(false))
	can, err := r.CanUserAccessNetwork(context.Background(), "u", "n")
	if err != nil {
		t.Fatal(err)
	}
	if can {
		t.Error("expected false")
	}
}

func TestAccessControlRepo_CanUserAccessNetwork_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`SELECT can_user_access_network`).
		WithArgs("u", "n").
		WillReturnError(errors.New("boom"))
	if _, err := r.CanUserAccessNetwork(context.Background(), "u", "n"); err == nil {
		t.Fatal("expected error")
	}
}

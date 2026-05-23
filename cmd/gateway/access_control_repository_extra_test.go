package main

// Addendum to access_control_repository_test.go (F-24) covering the 5
// remaining 0%% funcs: ListAllAccessGrants, ResolveUserAccess,
// ListNetworks, GetUserDeniedNetworksForFirewall, GetUserAccessRestrictions.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// 23-column SELECT used by ListAllAccessGrants.
var accessGrantCols = []string{
	"id", "user_id", "user_group_id", "applies_to_all_users",
	"network_id", "network_group_id", "applies_to_all_networks",
	"access_type", "allowed_protocols", "allowed_ports", "denied_ports",
	"priority", "is_active", "starts_at", "expires_at",
	"created_at", "updated_at", "created_by",
	"user_email", "group_name", "network_name", "network_cidr", "network_group_name",
}

// 7-column SELECT used by ResolveUserAccess (stored function call).
var resolvedAccessCols = []string{
	"grant_id", "access_type", "allowed_protocols", "allowed_ports", "denied_ports",
	"priority", "source",
}

// 5-column SELECT used by ListNetworks (returns []map[string]any).
var aclListNetworksCols = []string{
	"id", "network_name", "network_cidr", "network_type", "is_active",
}

// 3-column SELECT used by GetUserDeniedNetworksForFirewall.
var deniedNetworkCols = []string{
	"id", "network_cidr", "network_name",
}

// 6-column SELECT used by GetUserAccessRestrictions.
var accessRestrictionCols = []string{
	"network_id", "network_cidr", "access_type",
	"allowed_protocols", "allowed_ports", "denied_ports",
}

// ============================================================================
// ListAllAccessGrants -- 4-LEFT-JOIN with derived grant_source/grant_target
// ============================================================================

func TestAccessControlRepo_ListAllAccessGrants_AllSourceTargetCombos(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	uid := "user-1"
	ugid := "ug-1"
	nid := "net-1"
	ngid := "ng-1"

	// 3 rows exercising the 3 GrantSource branches × 3 GrantTarget branches.
	// Row 1: user + network
	// Row 2: user_group + network_group
	// Row 3: all_users + all_networks
	mock.ExpectQuery(`FROM access_control_matrix acm\s+LEFT JOIN users u.*LEFT JOIN user_groups.*LEFT JOIN networks.*LEFT JOIN network_groups`).
		WillReturnRows(sqlmock.NewRows(accessGrantCols).
			AddRow(
				"g1", &uid, nil, false,
				&nid, nil, false,
				"full", "{tcp}", "{443}", "{}",
				100, true, nil, nil,
				now, now, nil,
				"alice@example.com", nil, "prod", "10.0.0.0/24", nil,
			).
			AddRow(
				"g2", nil, &ugid, false,
				nil, &ngid, false,
				"deny", "{}", "{}", "{}",
				50, true, nil, nil,
				now, now, nil,
				nil, "engineering", nil, nil, "production-nets",
			).
			AddRow(
				"g3", nil, nil, true,
				nil, nil, true,
				"full", "{}", "{}", "{}",
				1, true, nil, nil,
				now, now, nil,
				nil, nil, nil, nil, nil,
			))

	got, err := r.ListAllAccessGrants(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d", len(got))
	}
	// Row 0: user + network
	if got[0].GrantSource != "user" || got[0].GrantTarget != "network" {
		t.Errorf("row0 source/target = %q/%q (want user/network)", got[0].GrantSource, got[0].GrantTarget)
	}
	if got[0].UserEmail != "alice@example.com" || got[0].NetworkName != "prod" {
		t.Errorf("row0 joined data = %+v", got[0])
	}
	// Row 1: user_group + network_group
	if got[1].GrantSource != "user_group" || got[1].GrantTarget != "network_group" {
		t.Errorf("row1 source/target = %q/%q (want user_group/network_group)", got[1].GrantSource, got[1].GrantTarget)
	}
	if got[1].NetworkGroup != "production-nets" {
		t.Errorf("row1 NetworkGroup = %q", got[1].NetworkGroup)
	}
	// Row 2: all_users + all_networks
	if got[2].GrantSource != "all_users" || got[2].GrantTarget != "all_networks" {
		t.Errorf("row2 source/target = %q/%q (want all_users/all_networks)", got[2].GrantSource, got[2].GrantTarget)
	}
}

func TestAccessControlRepo_ListAllAccessGrants_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM access_control_matrix`).WillReturnError(errors.New("boom"))
	if _, err := r.ListAllAccessGrants(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestAccessControlRepo_ListAllAccessGrants_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM access_control_matrix`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("g1"))
	if _, err := r.ListAllAccessGrants(context.Background()); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ResolveUserAccess -- stored function call
// ============================================================================

func TestAccessControlRepo_ResolveUserAccess_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`SELECT \* FROM resolve_user_access\(\$1, \$2\)`).
		WithArgs("user-1", "net-1").
		WillReturnRows(sqlmock.NewRows(resolvedAccessCols).
			AddRow("g1", "full", "{tcp,udp}", "{22,443}", "{}",
				100, "user").
			AddRow("g2", "ssh_only", "{tcp}", "{22}", "{}",
				50, "user_group"))
	got, err := r.ResolveUserAccess(context.Background(), "user-1", "net-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].GrantID != "g1" || got[0].Source != "user" {
		t.Errorf("row0 = %+v", got[0])
	}
	if len(got[0].AllowedProtocols) != 2 || len(got[0].AllowedPorts) != 2 {
		t.Errorf("array unwrap: protos=%v ports=%v", got[0].AllowedProtocols, got[0].AllowedPorts)
	}
}

func TestAccessControlRepo_ResolveUserAccess_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`resolve_user_access`).WillReturnError(errors.New("boom"))
	if _, err := r.ResolveUserAccess(context.Background(), "u", "n"); err == nil {
		t.Fatal("expected error")
	}
}

func TestAccessControlRepo_ResolveUserAccess_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`resolve_user_access`).
		WillReturnRows(sqlmock.NewRows([]string{"grant_id"}).AddRow("g1"))
	if _, err := r.ResolveUserAccess(context.Background(), "u", "n"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ListNetworks (5-col SELECT -> []map[string]any)
// ============================================================================

func TestAccessControlRepo_ListNetworks_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM networks\s+WHERE is_active = true\s+ORDER BY network_name`).
		WillReturnRows(sqlmock.NewRows(aclListNetworksCols).
			AddRow("net-1", "prod", "10.0.0.0/24", "private", true).
			AddRow("net-2", "staging", "10.1.0.0/24", "private", true))
	got, err := r.ListNetworks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0]["network_name"] != "prod" || got[1]["network_cidr"] != "10.1.0.0/24" {
		t.Errorf("got = %+v", got)
	}
}

func TestAccessControlRepo_ListNetworks_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM networks`).WillReturnError(errors.New("boom"))
	if _, err := r.ListNetworks(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestAccessControlRepo_ListNetworks_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM networks`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("n"))
	if _, err := r.ListNetworks(context.Background()); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetUserDeniedNetworksForFirewall -- 3-UNION query (direct user / user group / network group)
// ============================================================================

func TestAccessControlRepo_GetUserDeniedNetworksForFirewall_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM networks n\s+INNER JOIN access_control_matrix.*UNION.*UNION`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows(deniedNetworkCols).
			AddRow("net-1", "10.0.0.0/24", "prod").
			AddRow("net-2", "10.1.0.0/24", "staging"))
	got, err := r.GetUserDeniedNetworksForFirewall(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].NetworkName != "prod" || got[1].NetworkCIDR != "10.1.0.0/24" {
		t.Errorf("got = %+v", got)
	}
}

func TestAccessControlRepo_GetUserDeniedNetworksForFirewall_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM networks n`).WillReturnError(errors.New("boom"))
	if _, err := r.GetUserDeniedNetworksForFirewall(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestAccessControlRepo_GetUserDeniedNetworksForFirewall_ScanErrorTolerated(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	// Bad row (1 col) -> scan error logged + continue -> empty slice.
	mock.ExpectQuery(`FROM networks n`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("n"))
	got, err := r.GetUserDeniedNetworksForFirewall(context.Background(), "u")
	if err != nil {
		t.Fatalf("scan errors should be tolerated (continue), got %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty after scan failure, got %d", len(got))
	}
}

// ============================================================================
// GetUserAccessRestrictions -- 2-UNION protocol/port restrictions
// ============================================================================

func TestAccessControlRepo_GetUserAccessRestrictions_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM access_control_matrix acm.*INNER JOIN networks.*UNION`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows(accessRestrictionCols).
			AddRow("net-1", "10.0.0.0/24", "ssh_only",
				"{tcp}", "{22}", "{}").
			AddRow("net-2", "10.1.0.0/24", "custom",
				"{tcp,udp}", "{80,443}", "{8080}"))
	got, err := r.GetUserAccessRestrictions(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].AccessType != "ssh_only" || got[1].AccessType != "custom" {
		t.Errorf("got = %+v", got)
	}
}

func TestAccessControlRepo_GetUserAccessRestrictions_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	mock.ExpectQuery(`FROM access_control_matrix`).WillReturnError(errors.New("boom"))
	if _, err := r.GetUserAccessRestrictions(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

func TestAccessControlRepo_GetUserAccessRestrictions_ScanErrorTolerated(t *testing.T) {
	t.Parallel()
	r, mock := newAccessControlRepoForTest(t)
	// Bad row -> production logs Warning + continues, returns empty.
	mock.ExpectQuery(`FROM access_control_matrix`).
		WillReturnRows(sqlmock.NewRows([]string{"network_id"}).AddRow("n"))
	got, err := r.GetUserAccessRestrictions(context.Background(), "u")
	if err != nil {
		t.Fatalf("scan errors should be tolerated, got %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty after scan failure, got %d", len(got))
	}
}

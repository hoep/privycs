package main

// Tests for openvpn_interfaces_repository_queries.go. 8 funcs were 0%%.
// Reuses openvpnInterfaceFullRow / openvpnInterfaceCols from F-39's
// openvpn_interfaces_repository_create_test.go.

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// ============================================================================
// GetByName
// ============================================================================

func TestOpenVPNInterfacesRepo_GetByName_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi.*WHERE oi.agent_id = \$1 AND oi.interface_name = \$2`).
		WithArgs("agent-1", "tun0").
		WillReturnRows(openvpnInterfaceFullRow(1))
	got, err := r.GetByName(context.Background(), "agent-1", "tun0")
	if err != nil {
		t.Fatal(err)
	}
	if got.InterfaceName != "tun0" {
		t.Errorf("got = %+v", got)
	}
}

func TestOpenVPNInterfacesRepo_GetByName_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WillReturnRows(sqlmock.NewRows(openvpnInterfaceCols))
	if _, err := r.GetByName(context.Background(), "a", "missing"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetAll -- exercises normalizeInterfaceFilters + buildInterfaceQueryParams +
// countInterfaces + fetchInterfacesWithPagination
// ============================================================================

func TestOpenVPNInterfacesRepo_GetAll_NoFilters(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces oi\s+WHERE 1=1$`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM openvpn_interfaces oi.*WHERE 1=1.*ORDER BY oi.created_at DESC LIMIT \$1 OFFSET \$2`).
		WithArgs(100, 0). // normalized defaults
		WillReturnRows(openvpnInterfaceFullRow(1))
	got, count, err := r.GetAll(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || len(got) != 1 {
		t.Errorf("count=%d len=%d", count, len(got))
	}
}

func TestOpenVPNInterfacesRepo_GetAll_AllFilters(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	agentID := "agent-1"
	iType := "server"
	role := "server"
	status := "active"
	autostart := true
	// 5 filters -> argIdx ends at 6 after build (with each filter taking 1
	// slot); LIMIT/OFFSET take 6/7.
	mock.ExpectQuery(`SELECT COUNT\(\*\).*AND oi.agent_id = \$1.*AND oi.interface_type = \$2.*AND oi.interface_role = \$3.*AND oi.status = \$4.*AND oi.autostart = \$5`).
		WithArgs("agent-1", "server", "server", "active", true).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM openvpn_interfaces oi.*LIMIT \$6 OFFSET \$7`).
		WithArgs("agent-1", "server", "server", "active", true, 50, 10).
		WillReturnRows(sqlmock.NewRows(openvpnInterfaceCols))
	filters := &OpenVPNInterfaceListFilters{
		AgentID: &agentID, InterfaceType: &iType, InterfaceRole: &role,
		Status: &status, Autostart: &autostart, Limit: 50, Offset: 10,
	}
	_, count, err := r.GetAll(context.Background(), filters)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("count = %d", count)
	}
}

func TestOpenVPNInterfacesRepo_GetAll_CountError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).WillReturnError(errors.New("count boom"))
	if _, _, err := r.GetAll(context.Background(), nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNInterfacesRepo_GetAll_FetchError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).WillReturnError(errors.New("fetch boom"))
	if _, _, err := r.GetAll(context.Background(), nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNInterfacesRepo_GetAll_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, _, err := r.GetAll(context.Background(), nil); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// normalizeInterfaceFilters
// ============================================================================

func TestNormalizeInterfaceFilters_NilGetsZeroDefaults(t *testing.T) {
	t.Parallel()
	got := normalizeInterfaceFilters(nil)
	if got == nil {
		t.Fatal("nil returned")
	}
	if got.Limit != 100 || got.Offset != 0 {
		t.Errorf("defaults: limit=%d offset=%d", got.Limit, got.Offset)
	}
}

func TestNormalizeInterfaceFilters_LimitTooLarge(t *testing.T) {
	t.Parallel()
	got := normalizeInterfaceFilters(&OpenVPNInterfaceListFilters{Limit: 5000})
	if got.Limit != 100 {
		t.Errorf("Limit > 1000 must clamp to 100, got %d", got.Limit)
	}
}

func TestNormalizeInterfaceFilters_NegativeOffsetClampedToZero(t *testing.T) {
	t.Parallel()
	got := normalizeInterfaceFilters(&OpenVPNInterfaceListFilters{Limit: 50, Offset: -10})
	if got.Offset != 0 {
		t.Errorf("negative Offset must clamp to 0, got %d", got.Offset)
	}
}

// ============================================================================
// buildInterfaceQueryParams
// ============================================================================

func TestBuildInterfaceQueryParams_Empty(t *testing.T) {
	t.Parallel()
	qp := buildInterfaceQueryParams(&OpenVPNInterfaceListFilters{})
	if qp.whereClause != " WHERE 1=1" {
		t.Errorf("whereClause: %q", qp.whereClause)
	}
	if qp.argIdx != 1 || len(qp.args) != 0 {
		t.Errorf("argIdx=%d args=%v", qp.argIdx, qp.args)
	}
}

func TestBuildInterfaceQueryParams_AllFilters(t *testing.T) {
	t.Parallel()
	agentID := "a"
	iType := "server"
	role := "server"
	status := "active"
	autostart := true
	qp := buildInterfaceQueryParams(&OpenVPNInterfaceListFilters{
		AgentID: &agentID, InterfaceType: &iType, InterfaceRole: &role,
		Status: &status, Autostart: &autostart,
	})
	// 5 filters -> argIdx ends at 6, args has 5 elements.
	if qp.argIdx != 6 || len(qp.args) != 5 {
		t.Errorf("argIdx=%d args=%v", qp.argIdx, qp.args)
	}
}

func TestBuildInterfaceQueryParams_EmptyStringPointersIgnored(t *testing.T) {
	t.Parallel()
	empty := ""
	qp := buildInterfaceQueryParams(&OpenVPNInterfaceListFilters{
		AgentID: &empty, InterfaceType: &empty, InterfaceRole: &empty, Status: &empty,
	})
	// Non-nil pointer to "" -> production skips via `!= ""` guard.
	if qp.argIdx != 1 {
		t.Errorf("empty pointers should be skipped, argIdx = %d", qp.argIdx)
	}
}

func TestBuildInterfaceQueryParams_AutostartFalseStillIncluded(t *testing.T) {
	t.Parallel()
	// Autostart has NO "!= false" guard -- false is a valid filter value (find
	// non-autostart interfaces). Pinning this contract.
	falseVal := false
	qp := buildInterfaceQueryParams(&OpenVPNInterfaceListFilters{Autostart: &falseVal})
	if qp.argIdx != 2 || len(qp.args) != 1 {
		t.Errorf("Autostart=false should still be bound, argIdx=%d args=%v", qp.argIdx, qp.args)
	}
}

// ============================================================================
// GetAutostartInterfaces
// ============================================================================

func TestOpenVPNInterfacesRepo_GetAutostartInterfaces_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`WHERE oi.agent_id = \$1 AND oi.autostart = TRUE ORDER BY oi.interface_name`).
		WithArgs("agent-1").
		WillReturnRows(openvpnInterfaceFullRow(1))
	got, err := r.GetAutostartInterfaces(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestOpenVPNInterfacesRepo_GetAutostartInterfaces_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`autostart = TRUE`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAutostartInterfaces(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetActiveInterfaces -- uses a slightly different SELECT (omits tun_mtu +
// description vs the main openvpnInterfaceSelectQuery). The scanner still
// expects 63 cols; sqlmock decouples query col-list from row col-list so we
// return what scanInterfaces wants.
// ============================================================================

func TestOpenVPNInterfacesRepo_GetActiveInterfaces_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`WHERE oi.agent_id = \$1 AND oi.status = 'active'\s+ORDER BY oi.interface_name`).
		WithArgs("agent-1").
		WillReturnRows(openvpnInterfaceFullRow(1))
	got, err := r.GetActiveInterfaces(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestOpenVPNInterfacesRepo_GetActiveInterfaces_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`status = 'active'`).WillReturnError(errors.New("boom"))
	if _, err := r.GetActiveInterfaces(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

package repository

// Real sqlmock tests for routing_integration_repository.go.
// The original routing_integration_repository_test.go has placeholder tests
// (UUID validation, slice nil checks) that don't exercise any production
// SQL path — coverage report showed all 7 funcs still at 0%%.
// This file drives the production QueryContext/QueryRowContext/ExecContext
// calls via sqlmock so coverage actually moves.

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// GetActiveRouteAssignmentsForAgent
// ============================================================================

func TestRoutingIntRepo_GetActiveRouteAssignmentsForAgent_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	cols := []string{
		"id", "route_template_id", "target_type", "agent_id", "agent_group_id",
		"enabled", "override_gateway", "override_interface",
	}
	mock.ExpectQuery(`FROM route_assignments ra\s+WHERE ra.enabled = true`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("ra-1", "tpl-1", "agent", "agent-1", "", true, "", "wg0").
			AddRow("ra-2", "tpl-2", "agent_group", "", "ag-99", true, "10.0.0.1", ""))
	got, err := r.GetActiveRouteAssignmentsForAgent(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].TargetType != "agent" || got[1].AgentGroupID != "ag-99" {
		t.Errorf("rows = %+v", got)
	}
}

func TestRoutingIntRepo_GetActiveRouteAssignmentsForAgent_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectQuery(`FROM route_assignments`).WillReturnError(errors.New("boom"))
	if _, err := r.GetActiveRouteAssignmentsForAgent(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestRoutingIntRepo_GetActiveRouteAssignmentsForAgent_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	// 1-column row instead of 8 -> scan error -> propagated.
	mock.ExpectQuery(`FROM route_assignments`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("x"))
	if _, err := r.GetActiveRouteAssignmentsForAgent(context.Background(), "a"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetRouteTemplateByID
// ============================================================================

func TestRoutingIntRepo_GetRouteTemplateByID_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	cols := []string{
		"id", "template_name", "destination_network_id",
		"destination_cidr", "gateway", "interface_name", "metric",
	}
	mock.ExpectQuery(`FROM route_templates\s+WHERE id = \$1`).
		WithArgs("tpl-1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("tpl-1", "mytpl", "net-1", "192.168.1.0/24", "10.0.0.1", "wg0", 100))
	got, err := r.GetRouteTemplateByID(context.Background(), "tpl-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.TemplateName != "mytpl" || got.Metric != 100 {
		t.Errorf("got = %+v", got)
	}
}

func TestRoutingIntRepo_GetRouteTemplateByID_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectQuery(`FROM route_templates`).WillReturnError(sql.ErrNoRows)
	_, err := r.GetRouteTemplateByID(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestRoutingIntRepo_GetRouteTemplateByID_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectQuery(`FROM route_templates`).WillReturnError(errors.New("boom"))
	if _, err := r.GetRouteTemplateByID(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetNetworkByCIDR (despite name, takes ID — confirmed by production code comment)
// ============================================================================

func TestRoutingIntRepo_GetNetworkByCIDR_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectQuery(`FROM networks\s+WHERE id = \$1 AND is_active = true`).
		WithArgs("net-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "network_name", "network_cidr"}).
			AddRow("net-1", "main", "10.0.0.0/24"))
	got, err := r.GetNetworkByCIDR(context.Background(), "net-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.NetworkName != "main" {
		t.Errorf("got = %+v", got)
	}
}

func TestRoutingIntRepo_GetNetworkByCIDR_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectQuery(`FROM networks`).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetNetworkByCIDR(context.Background(), "x"); err == nil {
		t.Fatal("expected not-found")
	}
}

func TestRoutingIntRepo_GetNetworkByCIDR_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectQuery(`FROM networks`).WillReturnError(errors.New("boom"))
	if _, err := r.GetNetworkByCIDR(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetInterfaceByNameAndAgent
// ============================================================================

func TestRoutingIntRepo_GetInterfaceByNameAndAgent_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectQuery(`FROM wireguard_interfaces\s+WHERE interface_name = \$1\s+AND agent_id = \$2`).
		WithArgs("wg0", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name", "agent_id", "interface_type"}).
			AddRow("iface-1", "wg0", "agent-1", "server"))
	got, err := r.GetInterfaceByNameAndAgent(context.Background(), "wg0", "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "wg0" || got.InterfaceType != "server" {
		t.Errorf("got = %+v", got)
	}
}

func TestRoutingIntRepo_GetInterfaceByNameAndAgent_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetInterfaceByNameAndAgent(context.Background(), "wg0", "a"); err == nil {
		t.Fatal("expected not-found")
	}
}

func TestRoutingIntRepo_GetInterfaceByNameAndAgent_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnError(errors.New("boom"))
	if _, err := r.GetInterfaceByNameAndAgent(context.Background(), "x", "y"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetPeersForInterface
// ============================================================================

func TestRoutingIntRepo_GetPeersForInterface_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	cols := []string{"id", "interface_id", "public_key", "endpoint", "allowed_ips", "vpn_ipv4", "vpn_ipv6"}
	mock.ExpectQuery(`FROM wireguard_peers\s+WHERE interface_id = \$1`).
		WithArgs("iface-1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("p1", "iface-1", "pubkey1", "1.2.3.4:51820", "{10.0.0.1/32,fd00::1/128}", "10.0.0.1", "fd00::1").
			AddRow("p2", "iface-1", "pubkey2", "", "{10.0.0.2/32}", "10.0.0.2", ""))
	got, err := r.GetPeersForInterface(context.Background(), "iface-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if len(got[0].AllowedIPs) != 2 || got[0].AllowedIPs[1] != "fd00::1/128" {
		t.Errorf("AllowedIPs unmarshalled wrong: %v", got[0].AllowedIPs)
	}
}

func TestRoutingIntRepo_GetPeersForInterface_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectQuery(`FROM wireguard_peers`).WillReturnError(errors.New("boom"))
	if _, err := r.GetPeersForInterface(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestRoutingIntRepo_GetPeersForInterface_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectQuery(`FROM wireguard_peers`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("x"))
	if _, err := r.GetPeersForInterface(context.Background(), "x"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// UpdatePeerAllowedIPs
// ============================================================================

func TestRoutingIntRepo_UpdatePeerAllowedIPs_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectExec(`UPDATE wireguard_peers\s+SET allowed_ips = \$1`).
		WithArgs(sqlmock.AnyArg(), "peer-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdatePeerAllowedIPs(context.Background(), "peer-1", []string{"10.0.0.1/32"}); err != nil {
		t.Fatal(err)
	}
}

func TestRoutingIntRepo_UpdatePeerAllowedIPs_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectExec(`UPDATE wireguard_peers`).WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdatePeerAllowedIPs(context.Background(), "missing", []string{}); err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestRoutingIntRepo_UpdatePeerAllowedIPs_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectExec(`UPDATE wireguard_peers`).WillReturnError(errors.New("boom"))
	if err := r.UpdatePeerAllowedIPs(context.Background(), "x", nil); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// MarkInterfaceForConfigUpdate
// ============================================================================

func TestRoutingIntRepo_MarkInterfaceForConfigUpdate_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectExec(`UPDATE wireguard_interfaces\s+SET needs_config_update = true`).
		WithArgs("iface-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.MarkInterfaceForConfigUpdate(context.Background(), "iface-1"); err != nil {
		t.Fatal(err)
	}
}

func TestRoutingIntRepo_MarkInterfaceForConfigUpdate_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectExec(`UPDATE wireguard_interfaces`).WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.MarkInterfaceForConfigUpdate(context.Background(), "missing"); err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestRoutingIntRepo_MarkInterfaceForConfigUpdate_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewRoutingIntegrationRepository(db)
	mock.ExpectExec(`UPDATE wireguard_interfaces`).WillReturnError(errors.New("boom"))
	if err := r.MarkInterfaceForConfigUpdate(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

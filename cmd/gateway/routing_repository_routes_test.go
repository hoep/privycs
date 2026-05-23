package main

// Addendum to the earlier routing_repository tests (F-25 + assignments)
// covering the 6 remaining 0%% funcs: NewRoutingRepository, GetRoutesForAgent,
// GetRoutesForAgentCount, GetAssignedRoutesForAgent,
// GetExpandedRoutesForAssignment, and ListNetworks.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

// 7-column SELECT used by GetRoutesForAgent (discovered routes table).
var routingDiscoveredRouteCols = []string{
	"destination_cidr", "gateway", "interface_name", "metric",
	"routing_table_id", "is_manageable", "discovered_at",
}

// 20-column SELECT used by GetAssignedRoutesForAgent + GetExpandedRoutesForAssignment.
var agentRouteExpandedCols = []string{
	"agent_id", "route_template_id", "template_name",
	"destination_cidr", "destination_name", "gateway",
	"metric", "interface_name", "routing_table_id",
	"failover_enabled", "failover_gateway",
	"health_check_enabled", "health_check_interval", "health_check_timeout",
	"assignment_id", "target_type", "assignment_enabled",
	"assignment_created_at", "network_type", "location",
}

// 15-column SELECT used by ListNetworks (adds vlan_id + discovered_by_agent
// vs the 13-col single-network SELECT).
var networkListCols = []string{
	"id", "network_name", "network_cidr", "network_type", "location", "description",
	"tags", "vlan_id", "is_active",
	"created_at", "updated_at", "created_by", "updated_by",
	"metadata", "discovered_by_agent",
}

// ============================================================================
// NewRoutingRepository (constructor with Ping check)
// ============================================================================

func TestNewRoutingRepository_NilPool(t *testing.T) {
	t.Parallel()
	if _, err := NewRoutingRepository(nil); err == nil {
		t.Fatal("expected 'connection pool manager cannot be nil' error")
	}
}

func TestNewRoutingRepository_NilDB(t *testing.T) {
	t.Parallel()
	// Pool returning nil DB.
	pool := &ConnectionPoolManager{currentDB: nil}
	if _, err := NewRoutingRepository(pool); err == nil {
		t.Fatal("expected 'failed to get database connection' error")
	}
}

// NOTE: NewRoutingRepository's success path (Ping check) is NOT tested
// here because sqlmock's ExpectPing requires the mock to be created with
// MonitorPingsOption(true), which our shared testutil.NewSQLMock helper
// does NOT enable. Mocking the Ping call would require a custom test-
// local helper with that option; not worth the duplication for one test.
// The NilPool + NilDB error branches are still covered above.

// ============================================================================
// GetRoutesForAgent (discovered routes from routing_agent_routes)
// ============================================================================

func TestGetRoutesForAgent_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM routing_agent_routes\s+WHERE agent_id = \$1\s+ORDER BY metric ASC`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(routingDiscoveredRouteCols).
			AddRow("10.0.0.0/24", "10.0.0.1", "eth0", 100, 254, true, now).
			AddRow("192.168.1.0/24", "192.168.1.1", "wg0", 200, 100, false, now))
	got, err := r.GetRoutesForAgent(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	// Production sets these fields explicitly per row (not from DB).
	for i, route := range got {
		if route.AgentID != "agent-1" || route.TemplateName != "Discovered" ||
			!route.AssignmentEnabled || !route.IsActive || route.TargetType != "agent" {
			t.Errorf("row %d post-scan fields not set: %+v", i, route)
		}
	}
}

func TestGetRoutesForAgent_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetRoutesForAgent(context.Background(), "a"); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestGetRoutesForAgent_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM routing_agent_routes`).WillReturnError(errors.New("boom"))
	if _, err := r.GetRoutesForAgent(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetRoutesForAgent_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM routing_agent_routes`).
		WillReturnRows(sqlmock.NewRows([]string{"destination_cidr"}).AddRow("10.0.0.0/24"))
	if _, err := r.GetRoutesForAgent(context.Background(), "a"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetRoutesForAgentCount
// ============================================================================

func TestGetRoutesForAgentCount_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM agent_routes_expanded\s+WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(42))
	got, err := r.GetRoutesForAgentCount(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if got != 42 {
		t.Errorf("count = %d", got)
	}
}

func TestGetRoutesForAgentCount_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetRoutesForAgentCount(context.Background(), "a"); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestGetRoutesForAgentCount_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).WillReturnError(errors.New("boom"))
	if _, err := r.GetRoutesForAgentCount(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetAssignedRoutesForAgent
// ============================================================================

func TestGetAssignedRoutesForAgent_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	tmplID := uuid.New()
	assignID := uuid.New()
	now := time.Now().Truncate(time.Second)
	gw := "10.0.0.1"
	iface := "wg0"
	nettype := "private"
	loc := "berlin"
	mock.ExpectQuery(`FROM agent_routes_expanded\s+WHERE agent_id = \$1\s+AND assignment_enabled = TRUE`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(agentRouteExpandedCols).AddRow(
			"agent-1", tmplID, "tpl-1",
			"10.0.0.0/24", "private-net", &gw,
			100, &iface, 254,
			false, nil,
			false, 30, 5,
			assignID, "agent", true,
			now, &nettype, &loc,
		))
	got, err := r.GetAssignedRoutesForAgent(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].AssignmentID != assignID {
		t.Errorf("got = %+v", got)
	}
}

func TestGetAssignedRoutesForAgent_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetAssignedRoutesForAgent(context.Background(), "a"); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestGetAssignedRoutesForAgent_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_routes_expanded`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAssignedRoutesForAgent(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetAssignedRoutesForAgent_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_routes_expanded`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-1"))
	if _, err := r.GetAssignedRoutesForAgent(context.Background(), "a"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// GetExpandedRoutesForAssignment
// ============================================================================

func TestGetExpandedRoutesForAssignment_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	assignID := uuid.New()
	tmplID := uuid.New()
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM agent_routes_expanded\s+WHERE assignment_id = \$1`).
		WithArgs(assignID).
		WillReturnRows(sqlmock.NewRows(agentRouteExpandedCols).AddRow(
			"agent-1", tmplID, "tpl",
			"10.0.0.0/24", "net", nil,
			100, nil, 254,
			false, nil,
			false, 30, 5,
			assignID, "agent", true,
			now, nil, nil,
		))
	got, err := r.GetExpandedRoutesForAssignment(context.Background(), assignID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestGetExpandedRoutesForAssignment_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.GetExpandedRoutesForAssignment(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestGetExpandedRoutesForAssignment_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_routes_expanded`).WillReturnError(errors.New("boom"))
	if _, err := r.GetExpandedRoutesForAssignment(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetExpandedRoutesForAssignment_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM agent_routes_expanded`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-1"))
	if _, err := r.GetExpandedRoutesForAssignment(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// ListNetworks
// ============================================================================

func TestRoutingRepo_ListNetworks_NoFilters(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	id1 := uuid.New()
	loc := "berlin"
	vlan := 100
	mock.ExpectQuery(`FROM networks\s+WHERE \(\$1 = FALSE OR is_active = TRUE\)`).
		WithArgs(false, "", "", nil).
		WillReturnRows(sqlmock.NewRows(networkListCols).
			AddRow(id1, "main", "10.0.0.0/24", "private", &loc, nil,
				"{prod,internal}", &vlan, true,
				now, now, nil, nil,
				[]byte(`{"key":"value"}`), nil))
	got, err := r.ListNetworks(context.Background(), false, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
	n := got[0]
	if n.NetworkName != "main" || n.VlanID == nil || *n.VlanID != 100 {
		t.Errorf("scan failed: %+v", n)
	}
	if len(n.Tags) != 2 || n.Tags[1] != "internal" {
		t.Errorf("tags: %v", n.Tags)
	}
	if n.Metadata["key"] != "value" {
		t.Errorf("metadata: %v", n.Metadata)
	}
}

func TestRoutingRepo_ListNetworks_AllFilters(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	// All 4 parameters bound: activeOnly=true, type='private', location='berlin', tags=[prod]
	mock.ExpectQuery(`FROM networks\s+WHERE \(\$1 = FALSE OR is_active = TRUE\).*AND \(\$2 = ''.*AND \(\$3 = ''.*AND \(\$4::text\[\] IS NULL`).
		WithArgs(true, "private", "berlin", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(networkListCols))
	got, err := r.ListNetworks(context.Background(), true, "private", "berlin", []string{"prod"})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Error("expected non-nil empty slice")
	}
}

func TestRoutingRepo_ListNetworks_NilDB(t *testing.T) {
	t.Parallel()
	r := &RoutingRepository{connectionPool: &ConnectionPoolManager{currentDB: nil}}
	if _, err := r.ListNetworks(context.Background(), false, "", "", nil); err == nil {
		t.Fatal("expected nil-DB error")
	}
}

func TestRoutingRepo_ListNetworks_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM networks`).WillReturnError(errors.New("boom"))
	if _, err := r.ListNetworks(context.Background(), false, "", "", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestRoutingRepo_ListNetworks_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	mock.ExpectQuery(`FROM networks`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if _, err := r.ListNetworks(context.Background(), false, "", "", nil); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestRoutingRepo_ListNetworks_BadMetadataJSON(t *testing.T) {
	t.Parallel()
	r, mock := newRoutingRepoForTest(t)
	// Bad JSON in metadata column -> production LOGS but doesn't fail
	// (in contrast to GetNetworkByID which returns the unmarshal error).
	now := time.Now()
	mock.ExpectQuery(`FROM networks`).
		WillReturnRows(sqlmock.NewRows(networkListCols).
			AddRow(uuid.New(), "x", "10/8", "private", nil, nil,
				"{}", nil, true,
				now, now, nil, nil,
				[]byte("!!not-json!!"), nil))
	got, err := r.ListNetworks(context.Background(), false, "", "", nil)
	if err != nil {
		t.Fatal("ListNetworks should tolerate bad metadata JSON, got error: ", err)
	}
	if len(got) != 1 {
		t.Errorf("network should still be returned: %+v", got)
	}
}

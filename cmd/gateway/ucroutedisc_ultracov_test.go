package main

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// ucRouteDiscMockGateway returns a *Gateway whose connectionPool is backed by a
// sqlmock *sql.DB, plus the mock for registering expectations. With no
// expectations the repository calls surface their error branches instead of
// dereferencing a nil *sql.DB.
func ucRouteDiscMockGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{connectionPool: &ConnectionPoolManager{currentDB: db}}, mock
}

// ucRouteDiscAgent returns an AgentConnection with a nil Conn. SendMessage on
// such a connection returns ErrAgentNotFound (logged at Debug) without
// panicking, which is exactly what the ack/error senders need to exercise their
// send branch.
func ucRouteDiscAgent(id string) *AgentConnection {
	return &AgentConnection{ID: id}
}

// TestUcRouteDiscSendAcks exercises the three message senders. The agent has a
// nil Conn so SendMessage takes its "connection is nil" branch; the senders must
// not panic.
func TestUcRouteDiscSendAcks(t *testing.T) {
	g := &Gateway{}
	agent := ucRouteDiscAgent("agent-ack")

	g.sendRouteDiscoveryAck(agent, 3, 2, 1)
	g.sendRouteDiscoveryError(agent, "bad data")
	g.sendRawRouteDiscoveryAck(agent, 5, 0)
	g.sendRawRouteDiscoveryAck(agent, 4, 2)
}

// TestUcRouteDiscStoreDiscoveredNetworkNoDB covers the nil-database guard.
func TestUcRouteDiscStoreDiscoveredNetworkNoDB(t *testing.T) {
	g := &Gateway{}
	inserted, err := g.storeDiscoveredNetwork("agent-1", "10.0.0.0/24", "lan", "discovered", true)
	if err == nil {
		t.Fatal("expected error when database unavailable")
	}
	if inserted {
		t.Fatal("expected inserted=false on error")
	}
}

// TestUcRouteDiscStoreDiscoveredNetworkExisting covers the "already exists" path
// where FindIDByCIDR returns a row and the insert is skipped.
func TestUcRouteDiscStoreDiscoveredNetworkExisting(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)

	mock.ExpectQuery(`SELECT id FROM networks WHERE network_cidr = \$1 LIMIT 1`).
		WithArgs("10.0.0.0/24").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("net-existing"))

	inserted, err := g.storeDiscoveredNetwork("agent-1", "10.0.0.0/24", "lan", "discovered", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if inserted {
		t.Fatal("expected inserted=false for existing network")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcRouteDiscStoreDiscoveredNetworkInsert covers the ErrNoRows lookup then a
// successful insert returning a new id.
func TestUcRouteDiscStoreDiscoveredNetworkInsert(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)

	mock.ExpectQuery(`SELECT id FROM networks WHERE network_cidr = \$1 LIMIT 1`).
		WithArgs("10.1.0.0/24").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery(`INSERT INTO networks`).
		WithArgs("my-net", "10.1.0.0/24", "discovered", sqlmock.AnyArg(), false, "agent-2").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("net-new"))

	inserted, err := g.storeDiscoveredNetwork("agent-2", "10.1.0.0/24", "my-net", "discovered", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !inserted {
		t.Fatal("expected inserted=true for new network")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcRouteDiscStoreDiscoveredNetworkLookupError covers a non-ErrNoRows lookup
// error (wrapped and returned).
func TestUcRouteDiscStoreDiscoveredNetworkLookupError(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)

	mock.ExpectQuery(`SELECT id FROM networks WHERE network_cidr = \$1 LIMIT 1`).
		WithArgs("10.2.0.0/24").
		WillReturnError(assertUcRouteDiscErr)

	inserted, err := g.storeDiscoveredNetwork("agent-3", "10.2.0.0/24", "lan", "discovered", true)
	if err == nil {
		t.Fatal("expected error from lookup failure")
	}
	if inserted {
		t.Fatal("expected inserted=false on lookup error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcRouteDiscStoreDiscoveredNetworkInsertError covers the insert-failure
// branch after a not-found lookup.
func TestUcRouteDiscStoreDiscoveredNetworkInsertError(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)

	mock.ExpectQuery(`SELECT id FROM networks WHERE network_cidr = \$1 LIMIT 1`).
		WithArgs("10.3.0.0/24").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery(`INSERT INTO networks`).
		WillReturnError(assertUcRouteDiscErr)

	inserted, err := g.storeDiscoveredNetwork("agent-4", "10.3.0.0/24", "lan", "discovered", true)
	if err == nil {
		t.Fatal("expected error from insert failure")
	}
	if inserted {
		t.Fatal("expected inserted=false on insert error")
	}
}

// TestUcRouteDiscStoreAgentRouteNoDB covers the nil-database guard.
func TestUcRouteDiscStoreAgentRouteNoDB(t *testing.T) {
	g := &Gateway{}
	if err := g.storeAgentRoute("agent-1", "10.0.0.0/24", "10.0.0.1", "eth0", 100, 254, false); err == nil {
		t.Fatal("expected error when database unavailable")
	}
}

// TestUcRouteDiscStoreAgentRouteManageable covers a normal manageable route
// (isManageable=true is passed to the upsert).
func TestUcRouteDiscStoreAgentRouteManageable(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)

	mock.ExpectExec(`INSERT INTO routing_agent_routes`).
		WithArgs("agent-1", "10.0.0.0/24", "10.0.0.1", "eth0", 100, 254, true).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := g.storeAgentRoute("agent-1", "10.0.0.0/24", "10.0.0.1", "eth0", 100, 254, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcRouteDiscStoreAgentRouteDefaultRoute covers the isManageable=false branch
// for the default route (0.0.0.0/0 with a gateway is still not manageable).
func TestUcRouteDiscStoreAgentRouteDefaultRoute(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)

	mock.ExpectExec(`INSERT INTO routing_agent_routes`).
		WithArgs("agent-1", "0.0.0.0/0", "10.0.0.1", "eth0", 0, 254, false).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := g.storeAgentRoute("agent-1", "0.0.0.0/0", "10.0.0.1", "eth0", 0, 254, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcRouteDiscRemoveStaleAgentRoutesNoDB covers the nil-database guard.
func TestUcRouteDiscRemoveStaleAgentRoutesNoDB(t *testing.T) {
	g := &Gateway{}
	if n := g.removeStaleAgentRoutes("agent-1", map[string]bool{}); n != 0 {
		t.Fatalf("expected 0, got %d", n)
	}
}

// TestUcRouteDiscRemoveStaleAgentRoutesQueryError covers the list-query failure
// branch (returns 0).
func TestUcRouteDiscRemoveStaleAgentRoutesQueryError(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)

	mock.ExpectQuery(`SELECT destination_cidr FROM routing_agent_routes WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnError(assertUcRouteDiscErr)

	if n := g.removeStaleAgentRoutes("agent-1", map[string]bool{}); n != 0 {
		t.Fatalf("expected 0 on query error, got %d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcRouteDiscRemoveStaleAgentRoutesDeletes covers the reconciliation: one
// stale CIDR (deleted) and one still-current CIDR (kept).
func TestUcRouteDiscRemoveStaleAgentRoutesDeletes(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)

	mock.ExpectQuery(`SELECT destination_cidr FROM routing_agent_routes WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"destination_cidr"}).
			AddRow("10.0.0.0/24").
			AddRow("10.9.9.0/24"))
	mock.ExpectExec(`DELETE FROM routing_agent_routes WHERE agent_id = \$1 AND destination_cidr = \$2`).
		WithArgs("agent-1", "10.9.9.0/24").
		WillReturnResult(sqlmock.NewResult(0, 1))

	current := map[string]bool{"10.0.0.0/24": true}
	if n := g.removeStaleAgentRoutes("agent-1", current); n != 1 {
		t.Fatalf("expected 1 removed, got %d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcRouteDiscRemoveStaleAgentRoutesNoneStale covers the early-return when
// every DB route is still current.
func TestUcRouteDiscRemoveStaleAgentRoutesNoneStale(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)

	mock.ExpectQuery(`SELECT destination_cidr FROM routing_agent_routes WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"destination_cidr"}).AddRow("10.0.0.0/24"))

	current := map[string]bool{"10.0.0.0/24": true}
	if n := g.removeStaleAgentRoutes("agent-1", current); n != 0 {
		t.Fatalf("expected 0 removed, got %d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcRouteDiscStoreRouteDiscoveryEventNoDB covers the nil-database guard
// (returns silently).
func TestUcRouteDiscStoreRouteDiscoveryEventNoDB(t *testing.T) {
	g := &Gateway{}
	g.storeRouteDiscoveryEvent("agent-1", 5, 3, 2, 0)
}

// TestUcRouteDiscStoreRouteDiscoveryEventSuccess covers the audit-log insert with
// no errors (success=true, empty error message).
func TestUcRouteDiscStoreRouteDiscoveryEventSuccess(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)

	mock.ExpectExec(`INSERT INTO routing_sync_log`).
		WithArgs("agent-1", sqlmock.AnyArg(), true, 2, 0, "").
		WillReturnResult(sqlmock.NewResult(1, 1))

	g.storeRouteDiscoveryEvent("agent-1", 5, 3, 2, 0)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcRouteDiscStoreRouteDiscoveryEventWithErrors covers the branch where the
// error count is non-zero (success=false, populated error message).
func TestUcRouteDiscStoreRouteDiscoveryEventWithErrors(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)

	mock.ExpectExec(`INSERT INTO routing_sync_log`).
		WithArgs("agent-1", sqlmock.AnyArg(), false, 1, 0, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	g.storeRouteDiscoveryEvent("agent-1", 5, 3, 1, 2)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcRouteDiscHandleRouteDiscoveryMissingFields covers the top-level dispatcher
// rejecting a message that has neither routes nor networks.
func TestUcRouteDiscHandleRouteDiscoveryMissingFields(t *testing.T) {
	g := &Gateway{}
	agent := ucRouteDiscAgent("agent-1")
	msg := GatewayMessage{
		Type:      "route_discovery",
		AgentID:   "agent-1",
		Timestamp: time.Now(),
		Data:      map[string]interface{}{},
	}
	// Should send an error to the agent (nil Conn) and return without panic.
	g.handleRouteDiscovery(agent, msg)
}

// TestUcRouteDiscHandleRouteDiscoveryNetworks drives the legacy "networks" branch
// end-to-end: one valid network is looked up (not found), inserted, then the
// audit event is written. An invalid entry and a CIDR-less entry exercise the
// error-count branches.
func TestUcRouteDiscHandleRouteDiscoveryNetworks(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)
	agent := ucRouteDiscAgent("agent-1")

	mock.ExpectQuery(`SELECT id FROM networks WHERE network_cidr = \$1 LIMIT 1`).
		WithArgs("10.5.0.0/24").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery(`INSERT INTO networks`).
		WithArgs("10.5.0.0/24", "10.5.0.0/24", "discovered", sqlmock.AnyArg(), true, "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("net-new"))
	mock.ExpectExec(`INSERT INTO routing_sync_log`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	msg := GatewayMessage{
		Type:      "route_discovery",
		AgentID:   "agent-1",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"route_count":   float64(3),
			"network_count": float64(3),
			"networks": []interface{}{
				map[string]interface{}{"network_cidr": "10.5.0.0/24"},
				"not-a-map", // invalid format -> errorCount++
				map[string]interface{}{"name": "no-cidr"}, // missing CIDR -> errorCount++
			},
		},
	}
	g.handleRouteDiscovery(agent, msg)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcRouteDiscHandleRawRouteDiscovery drives the "routes" branch end-to-end:
// one valid route stored, an invalid entry and a CIDR-less entry counted as
// errors, then stale-route reconciliation and the audit event.
func TestUcRouteDiscHandleRawRouteDiscovery(t *testing.T) {
	g, mock := ucRouteDiscMockGateway(t)
	agent := ucRouteDiscAgent("agent-1")

	// Valid route upsert.
	mock.ExpectExec(`INSERT INTO routing_agent_routes`).
		WithArgs("agent-1", "10.7.0.0/24", "10.7.0.1", "eth0", 50, 254, true).
		WillReturnResult(sqlmock.NewResult(1, 1))
	// Stale reconciliation: DB has the current CIDR plus one stale CIDR.
	mock.ExpectQuery(`SELECT destination_cidr FROM routing_agent_routes WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"destination_cidr"}).
			AddRow("10.7.0.0/24").
			AddRow("10.8.0.0/24"))
	mock.ExpectExec(`DELETE FROM routing_agent_routes WHERE agent_id = \$1 AND destination_cidr = \$2`).
		WithArgs("agent-1", "10.8.0.0/24").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// Audit event.
	mock.ExpectExec(`INSERT INTO routing_sync_log`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	routes := []interface{}{
		map[string]interface{}{
			"destination_cidr": "10.7.0.0/24",
			"gateway":          "10.7.0.1",
			"interface_name":   "eth0",
			"metric":           float64(50),
			"routing_table_id": float64(254),
		},
		"not-a-map", // invalid format -> errorCount++
		map[string]interface{}{"gateway": "1.2.3.4"}, // missing destination_cidr -> errorCount++
	}
	g.handleRawRouteDiscovery(agent, routes)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// assertUcRouteDiscErr is a sentinel error used to drive DB error branches.
var assertUcRouteDiscErr = ucRouteDiscError("boom")

type ucRouteDiscError string

func (e ucRouteDiscError) Error() string { return string(e) }

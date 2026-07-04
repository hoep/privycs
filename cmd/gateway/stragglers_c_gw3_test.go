package main

// Hermetic coverage additions for the remaining 0%-coverage functions in:
//   - overlay_exit_assignment_api.go  (isExitAssignmentUniqueViolation)
//   - openvpn_interfaces_api.go       (rekeyExistingTLSCryptV2Clients)
//
// suricata_api_query_handlers.go's non-websocket handlers (HandleGetAlerts,
// HandleGetStatistics, HandleGetAlertStatistics) already have extensive
// coverage elsewhere (suricata_api_handlers_test.go,
// handler_coverage_backup_suricata_test.go, agentupd_ks_suri_gwcov_test.go);
// HandleInstallStream is a websocket-upgrade handler and is out of scope
// per task instructions.
//
// New identifiers are prefixed Gw3 to avoid collisions with the many
// existing *_test.go files covering these source files.

import (
	"context"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ===========================================================================
// overlay_exit_assignment_api.go -- isExitAssignmentUniqueViolation
// ===========================================================================

func TestGw3IsExitAssignmentUniqueViolation(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{
			"exact unique constraint message",
			errors.New(`pq: duplicate key value violates unique constraint "unique_interface_exit_assignment"`),
			true,
		},
		{
			// Latent off-by-one in the source: the fallback branch slices
			// err.Error()[:24] (24 chars) and compares it to the 23-char
			// literal "pq: duplicate key value", so it can never match. Only
			// the exact-constraint branch above fires. This asserts the real
			// (current) behavior, NOT the presumably-intended prefix match.
			"generic duplicate key prefix (dead fallback -> false)",
			errors.New("pq: duplicate key value violates unique constraint \"some_other_constraint\""),
			false,
		},
		{"unrelated error", errors.New("connection refused"), false},
		{"short error shorter than prefix", errors.New("pq: dup"), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isExitAssignmentUniqueViolation(tc.err); got != tc.want {
				t.Errorf("isExitAssignmentUniqueViolation(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// ===========================================================================
// openvpn_interfaces_api.go -- rekeyExistingTLSCryptV2Clients
// ===========================================================================

// gw3StragglersGateway builds a minimal *Gateway backed by a sqlmock *sql.DB
// wired into dbManager, following the pattern used across the package's
// handler tests (e.g. gwCovLdapOvpnGateway).
func gw3StragglersGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}, mock
}

// GetByInterfaceID errors immediately (no sqlmock expectation registered) so
// rekeyExistingTLSCryptV2Clients logs a warning and returns before touching
// the agent at all. Cheapest, most reliable branch (Strategy 1).
func TestGw3RekeyExistingTLSCryptV2Clients_ListClientsError_EarlyReturn(t *testing.T) {
	g, _ := gw3StragglersGateway(t)
	agent := &AgentConnection{ID: "agent-1", commandChannel: make(chan GatewayMessage, 1)}

	// Must not panic; the DB error is swallowed internally (logged, then
	// the function returns with nothing further to assert externally).
	g.rekeyExistingTLSCryptV2Clients(context.Background(), agent, 1, "ovpn-if0", "server-key-plain")
}

// An empty client list exercises the "list succeeded, nothing to re-key"
// path all the way to the trailing summary log (0/0 re-keyed), without
// needing to mock the agent round-trip at all.
func TestGw3RekeyExistingTLSCryptV2Clients_EmptyClientList_Happy(t *testing.T) {
	g, mock := gw3StragglersGateway(t)
	agent := &AgentConnection{ID: "agent-1", commandChannel: make(chan GatewayMessage, 1)}

	mock.ExpectQuery(`FROM openvpn_clients oc`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	g.rekeyExistingTLSCryptV2Clients(context.Background(), agent, 1, "ovpn-if0", "server-key-plain")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

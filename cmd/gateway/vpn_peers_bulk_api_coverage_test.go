package main

// Coverage tests for the previously-untested bulk peer operation HTTP handlers
// in vpn_peers_bulk_api.go.
//
// All tests drive the handlers via httptest + sqlmock; no real database,
// network, agent dispatch, or process execution is touched. Each handler is
// exercised on its reachable status branches (200 / 400 / 500 / 501).
//
// Notes on reachability:
//   - validateInterfaceAccess receives the *sql.DB as interface{}; *sql.DB does
//     NOT structurally satisfy the file's local `execer` interface (its
//     QueryRowContext returns *sql.Row, not the anonymous Scan-interface), so
//     the function returns nil without any query. The add/update happy path is
//     therefore reachable WITHOUT registering a DB expectation, and the per-peer
//     work below fails inside the use case BEFORE any DB call (missing
//     public_key), so no goroutine touches the mock -> no data race.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
)

// bulkCovGateway builds a Gateway whose dbManager/connectionPool resolve to the
// same mocked *sql.DB. Distinct name prefix `bulkCov` from existing helpers.
func bulkCovGateway(t *testing.T) *Gateway {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	return &Gateway{
		dbManager:      dbm,
		connectionPool: dbm.connectionPool,
		agents:         map[string]*AgentConnection{},
	}
}

// bulkCovRequest constructs a POST request carrying the given JSON body and the
// {id} mux var set to interfaceID.
func bulkCovRequest(t *testing.T, interfaceID string, body []byte) *http.Request {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/interfaces/"+interfaceID+"/peers/bulk", bytes.NewReader(body))
	r = mux.SetURLVars(r, map[string]string{"id": interfaceID})
	return r
}

func TestBulkCovHandleBulkPeerOperationInvalidInterfaceID(t *testing.T) {
	g := bulkCovGateway(t)
	r := bulkCovRequest(t, "not-a-number", []byte(`{}`))
	w := httptest.NewRecorder()

	g.HandleBulkPeerOperation(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestBulkCovHandleBulkPeerOperationNilDBManager(t *testing.T) {
	// Gateway with a nil dbManager exercises the "Database not available" branch.
	g := &Gateway{agents: map[string]*AgentConnection{}}
	r := bulkCovRequest(t, "5", []byte(`{}`))
	w := httptest.NewRecorder()

	g.HandleBulkPeerOperation(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestBulkCovHandleBulkPeerOperationInvalidBody(t *testing.T) {
	g := bulkCovGateway(t)
	r := bulkCovRequest(t, "7", []byte(`{not json`))
	w := httptest.NewRecorder()

	g.HandleBulkPeerOperation(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestBulkCovHandleBulkPeerOperationEmptyPeers(t *testing.T) {
	// An "add" with an empty peers list fails use-case validation -> 400.
	g := bulkCovGateway(t)
	body, _ := json.Marshal(usecases.BulkPeerOperation{
		Type:  usecases.BulkPeerOperationAdd,
		Peers: []usecases.PeerOperationItem{},
	})
	r := bulkCovRequest(t, "9", body)
	w := httptest.NewRecorder()

	g.HandleBulkPeerOperation(w, r)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestBulkCovHandleBulkPeerOperationAddPerPeerFailure(t *testing.T) {
	// A single add peer missing public_key fails inside the use case BEFORE any
	// DB call. Execute returns a non-error result with failure_count=1, so the
	// handler responds 200 with the result body.
	g := bulkCovGateway(t)
	body, _ := json.Marshal(usecases.BulkPeerOperation{
		Type: usecases.BulkPeerOperationAdd,
		Peers: []usecases.PeerOperationItem{
			{PeerName: "peer-without-key"},
		},
	})
	r := bulkCovRequest(t, "11", body)
	w := httptest.NewRecorder()

	g.HandleBulkPeerOperation(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}

	var result usecases.BulkOperationResult
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode result: %v (body=%s)", err, w.Body.String())
	}
	if result.TotalCount != 1 {
		t.Fatalf("expected total_count=1, got %d", result.TotalCount)
	}
	if result.FailureCount != 1 {
		t.Fatalf("expected failure_count=1, got %d", result.FailureCount)
	}
}

func TestBulkCovHandleGetBulkOperationProgress(t *testing.T) {
	g := bulkCovGateway(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/bulk-operations/op-123/progress", nil)
	r = mux.SetURLVars(r, map[string]string{"operation_id": "op-123"})
	w := httptest.NewRecorder()

	g.HandleGetBulkOperationProgress(w, r)

	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d (body=%s)", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, w.Body.String())
	}
	if resp["operation_id"] != "op-123" {
		t.Fatalf("expected operation_id=op-123, got %v", resp["operation_id"])
	}
	if resp["status"] != "not_implemented" {
		t.Fatalf("expected status=not_implemented, got %v", resp["status"])
	}
}

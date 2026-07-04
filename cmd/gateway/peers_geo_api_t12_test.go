package main

// Coverage tests for cmd/gateway/peers_geo_api.go.
// Unique prefix TestT12A.

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func t12AGeoGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}, mock
}

func t12AGeoReqWithClaims() *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/peers/geo-graph", nil)
	claims := &JWTClaims{UserID: "u-1", Email: "admin@test.local", Role: "admin"}
	return req.WithContext(context.WithValue(req.Context(), ctxKeyUserClaims, claims))
}

func TestT12AHandlePeersGeoGraph_Unauthenticated_401(t *testing.T) {
	g, _ := t12AGeoGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/peers/geo-graph", nil)
	w := httptest.NewRecorder()

	g.HandlePeersGeoGraph(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12AHandlePeersGeoGraph_QueryError_500(t *testing.T) {
	g, mock := t12AGeoGateway(t)
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnError(sql.ErrConnDone)

	w := httptest.NewRecorder()
	g.HandlePeersGeoGraph(w, t12AGeoReqWithClaims())

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

var t12AGeoGraphColumns = []string{
	"interface_id", "interface_name", "interface_type", "interface_role",
	"agent_id", "peer_id", "peer_name", "peer_type", "public_key", "endpoint",
	"last_handshake", "connected_ip", "latency_ms", "health_status",
}

func TestT12AHandlePeersGeoGraph_Success_200(t *testing.T) {
	g, mock := t12AGeoGateway(t)

	now := time.Now()
	rows := sqlmock.NewRows(t12AGeoGraphColumns).
		AddRow(1, "wg0", "server", "server", "agent-1", 10, "peer-a", "client", "pubkey1", "1.2.3.4:51820", now, "1.2.3.4", 12.5, "healthy").
		AddRow(2, "wg1", "overlay", "overlay", "agent-2", nil, nil, nil, nil, nil, nil, nil, 0.0, nil)
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnRows(rows)

	ipRows := sqlmock.NewRows([]string{"agent_id", "public_ipv4", "public_fqdn"}).
		AddRow("agent-1", "5.6.7.8", nil).
		AddRow("agent-2", nil, nil)
	mock.ExpectQuery(`FROM agent_configurations`).WillReturnRows(ipRows)

	w := httptest.NewRecorder()
	g.HandlePeersGeoGraph(w, t12AGeoReqWithClaims())

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12AHandlePeersGeoGraph_AgentIPLookupError_StillSucceeds(t *testing.T) {
	g, mock := t12AGeoGateway(t)

	rows := sqlmock.NewRows(t12AGeoGraphColumns)
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnRows(rows)
	mock.ExpectQuery(`FROM agent_configurations`).WillReturnError(sql.ErrConnDone)

	w := httptest.NewRecorder()
	g.HandlePeersGeoGraph(w, t12AGeoReqWithClaims())

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12AResolveHostToIP(t *testing.T) {
	if got := resolveHostToIP(""); got != "" {
		t.Fatalf("expected empty string for empty host, got %q", got)
	}
	if got := resolveHostToIP("10.20.30.40"); got != "10.20.30.40" {
		t.Fatalf("expected passthrough IP, got %q", got)
	}
}

func TestT12AGetInterfaceCategoryIndex(t *testing.T) {
	g := &Gateway{}
	tests := []struct {
		name          string
		interfaceType string
		interfaceRole string
		want          int
	}{
		{"role_server", "whatever", "server", 1},
		{"role_routing", "whatever", "routing", 2},
		{"role_overlay", "whatever", "overlay", 3},
		{"role_unknown_falls_to_type_server", "server", "unmatched", 1},
		{"no_role_type_server", "server", "", 1},
		{"no_role_no_type_default", "", "", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := g.getInterfaceCategoryIndex(tt.interfaceType, tt.interfaceRole)
			if got != tt.want {
				t.Fatalf("getInterfaceCategoryIndex(%q, %q) = %d, want %d", tt.interfaceType, tt.interfaceRole, got, tt.want)
			}
		})
	}
}

func TestT12AGetPeerCategoryIndex(t *testing.T) {
	g := &Gateway{}
	if got := g.getPeerCategoryIndex("router"); got != 5 {
		t.Fatalf("expected 5 for router, got %d", got)
	}
	if got := g.getPeerCategoryIndex("client"); got != 4 {
		t.Fatalf("expected 4 for client, got %d", got)
	}
	if got := g.getPeerCategoryIndex("anything-else"); got != 4 {
		t.Fatalf("expected 4 default, got %d", got)
	}
}

package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

func TestChoosePublicEndpoints(t *testing.T) {
	cases := []struct {
		name, r4, r6, client string
		console              []net.IP
		want4, want6         string
	}{
		{"agent reports both", "198.51.100.9", "2001:db8::9", "203.0.113.1", nil, "198.51.100.9", "2001:db8::9"},
		{"behind NAT: source address fills IPv4", "", "2001:db8::9", "203.0.113.1", nil, "203.0.113.1", "2001:db8::9"},
		{"same LAN: console host fills IPv4", "", "", "10.10.10.5", []net.IP{net.ParseIP("203.0.113.50")}, "203.0.113.50", ""},
		{"private everywhere: nothing", "", "", "127.0.0.1", []net.IP{net.ParseIP("10.10.10.93")}, "", ""},
		{"private report ignored", "192.168.1.5", "fd42::5", "", nil, "", ""},
		{"CGNAT source ignored", "", "", "100.70.1.1", nil, "", ""},
		{"IPv6 source fills IPv6", "", "", "2001:db8::77", nil, "", "2001:db8::77"},
	}
	for _, c := range cases {
		got4, got6 := choosePublicEndpoints(c.r4, c.r6, c.client, c.console)
		if got4 != c.want4 || got6 != c.want6 {
			t.Errorf("%s: got %q/%q, want %q/%q", c.name, got4, got6, c.want4, c.want6)
		}
	}
}

func TestResolveConsoleHostIPs_LiteralAndEmpty(t *testing.T) {
	if ips := resolveConsoleHostIPs(""); ips != nil {
		t.Fatalf("empty URL: %v", ips)
	}
	ips := resolveConsoleHostIPs("https://203.0.113.50")
	if len(ips) != 1 || ips[0].String() != "203.0.113.50" {
		t.Fatalf("literal host: %v", ips)
	}
}

func newEndpointsTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}, mock
}

func endpointsReport(v4, v6 string) GatewayMessage {
	return GatewayMessage{Type: "public_endpoints_report", Data: map[string]interface{}{"public_ipv4": v4, "public_ipv6": v6}}
}

// A connection that has not authenticated must not write anything.
func TestHandleAgentPublicEndpointsReport_IgnoresUnauthenticated(t *testing.T) {
	g, mock := newEndpointsTestGateway(t)
	t.Setenv("PRIVYCS_CONFIG", "/nonexistent/privycs.json")
	g.handleAgentPublicEndpointsReport(&AgentConnection{ID: "agent-x", ClientIP: "203.0.113.1"}, endpointsReport("198.51.100.9", ""))
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// Endpoints an admin set in the console are never overwritten.
func TestHandleAgentPublicEndpointsReport_RespectsAdminConfig(t *testing.T) {
	g, mock := newEndpointsTestGateway(t)
	t.Setenv("PRIVYCS_CONFIG", "/nonexistent/privycs.json")
	mock.ExpectQuery(`SELECT`).WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"desired_state"}).AddRow(`{"public_ipv4":"192.0.2.10","managed_by_gateway":true}`))
	g.handleAgentPublicEndpointsReport(&AgentConnection{ID: "agent-x", Authenticated: true}, endpointsReport("198.51.100.9", ""))
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// An auto-managed agent gets only its IP fields written, with the NAT source
// address as IPv4.
func TestHandleAgentPublicEndpointsReport_StoresIPs(t *testing.T) {
	g, mock := newEndpointsTestGateway(t)
	t.Setenv("PRIVYCS_CONFIG", "/nonexistent/privycs.json")
	mock.ExpectQuery(`SELECT`).WithArgs("agent-x").WillReturnRows(sqlmock.NewRows([]string{"desired_state"}))
	mock.ExpectExec(`INSERT INTO agent_configurations`).WithArgs("agent-x").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE agent_configurations\s+SET public_ipv4 = COALESCE`).
		WithArgs("203.0.113.1", "2001:db8::9", "agent-x").WillReturnResult(sqlmock.NewResult(0, 1))
	g.handleAgentPublicEndpointsReport(&AgentConnection{ID: "agent-x", Authenticated: true, ClientIP: "203.0.113.1"},
		endpointsReport("", "2001:db8::9"))
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// The HTTP routes agents used to call without credentials now need an admin.
func TestAgentEndpointRoutes_RequireAuth(t *testing.T) {
	g := &Gateway{}
	r := mux.NewRouter()
	g.registerAgentConfigRoutes(r, newTestAuthMiddleware())
	for _, req := range []*http.Request{
		httptest.NewRequest("POST", "/api/v1/agent/agent-x/endpoints", strings.NewReader(`{"public_ipv4":"198.51.100.66"}`)),
		httptest.NewRequest("GET", "/api/v1/agent/agent-x/config/endpoint", nil),
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized && w.Code != http.StatusForbidden {
			t.Errorf("%s %s without auth: got %d, want 401/403", req.Method, req.URL.Path, w.Code)
		}
	}
}

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// D1IpseMobiProf tests cover the DB-backed functions in
// ipsec_mobile_profiles_api.go via Strategy 1 (DB-error path): a
// sqlmock-backed Gateway with no expectations registered means every
// query fails, so we assert the documented error-handling behaviour.

func d1IpseMobiProfNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestD1IpseMobiProfLoadConnectionProfileData(t *testing.T) {
	g := d1IpseMobiProfNewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/1/profile", nil)

	data, err := g.loadConnectionProfileData(req, 1)
	if err == nil {
		t.Error("expected error when the connection lookup query fails (mock DB)")
	}
	if data != nil {
		t.Errorf("expected nil data on error, got %+v", data)
	}
}

func TestD1IpseMobiProfLoadAgentDNSServers(t *testing.T) {
	g := d1IpseMobiProfNewGateway(t)
	ctx := context.Background()

	servers := g.loadAgentDNSServers(ctx, "agent-1")
	if servers != nil {
		t.Errorf("expected nil DNS servers when the query fails, got %v", servers)
	}
}

func TestD1IpseMobiProfLoadDomainSuffixes(t *testing.T) {
	g := d1IpseMobiProfNewGateway(t)
	ctx := context.Background()

	suffixes := g.loadDomainSuffixes(ctx)
	if suffixes != nil {
		t.Errorf("expected nil domain suffixes when both queries fail, got %v", suffixes)
	}
}

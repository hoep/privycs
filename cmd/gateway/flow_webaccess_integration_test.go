//go:build integration

package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// TestFlowWebAccess drives the Web Access reverse-proxy resource create -> persist
// critical flow end-to-end against a REAL PostgreSQL container (no sqlmock):
//
//  1. CREATE RESOURCE -- via the real HTTP handler
//     WebAccessAPIHandler.HandleCreateResource (JSON decode into
//     repository.WebAccessResource -> encryptBasicAuthPassword no-op (no
//     plaintext supplied) -> services.WebAccessService.CreateResource, which
//     validates required fields, applies the path_mode/host_mode/forwarded_proto
//     defaults via applyProxyOptionDefaultsAndValidate, then runs the real
//     repository.WebAccessRepository.CreateResource 41-column INSERT ... RETURNING
//     and re-loads the row via GetResource's heavy web_access_domains join).
//  2. ASSERT (HTTP)   -- the 201 response body carries the persisted resource with
//     the explicit path_mode and the defaulted host_mode/forwarded_proto, and the
//     joined base_domain.
//  3. ASSERT (DB)     -- query web_access_resources directly and confirm the row
//     landed with the expected name, subdomain, domain_id (FK to the seeded
//     web_access_domains row), target_host/port/protocol, and path_mode.
//  4. VALIDATION      -- a second POST that omits target_host (a required field)
//     is rejected by the real service validation with HTTP 400, and no second
//     row is inserted.
//
// This exercises the real handler -> service -> repository -> SQL path. There is
// NO agent-side leg on this flow at all: web-access resources are gateway-local
// reverse-proxy config (nginx/proxy rendering + Cloudflare DNS happen on separate
// domain/cert endpoints, not on resource create), so no AgentConnection or
// WebSocket dispatch is involved. The handler's only Gateway dependencies on the
// create path are encryptBasicAuthPassword (skipped here -- no basic_auth_password
// plaintext, so agentKeyManager is never touched) and the repo, which we build
// directly from the container *sql.DB. The container DB wired by
// newIntegrationGateway is the only mock-free dependency.
func TestFlowWebAccess(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	const (
		baseDomain = "waflow.example.test"
		resName    = "waflow-grafana"
		subdomain  = "grafana"
		targetHost = "10.99.0.10"
		targetPort = 3000
		pathMode   = "redirect"
	)

	// Seed the FK parent: a web_access_domains row. CreateResource requires a
	// non-zero domain_id and the read-back GetResource INNER JOINs
	// web_access_domains, so the resource is only visible if the domain exists.
	domainID := waFlowSeedDomain(t, db, baseDomain)

	// Build the handler from the real repository over the container DB. The
	// NewWebAccessRepository constructor kicks off a background RefreshCache
	// against the real DB (harmless: the resources table is empty so far).
	repo := repository.NewWebAccessRepository(db)
	h := NewWebAccessAPIHandler(g, repo)

	// ---- Step 1: create a reverse-proxy resource via the real HTTP handler ----
	createBody, err := json.Marshal(repository.WebAccessResource{
		Name:           resName,
		Subdomain:      subdomain,
		DomainID:       domainID,
		TargetHost:     targetHost,
		TargetPort:     targetPort,
		TargetProtocol: "http",
		PathMode:       pathMode,
		IsActive:       true,
	})
	if err != nil {
		t.Fatalf("marshal create request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/web-access/resources", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.HandleCreateResource(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("create resource: expected status %d, got %d (body: %s)", http.StatusCreated, rr.Code, rr.Body.String())
	}

	// ---- Step 2: assert the HTTP response reflects the persisted/defaulted row -
	var created struct {
		Success  bool                         `json:"success"`
		Resource repository.WebAccessResource `json:"resource"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created resource: %v (body: %s)", err, rr.Body.String())
	}
	if !created.Success {
		t.Fatalf("create resource: success=false (body: %s)", rr.Body.String())
	}
	res := created.Resource
	if res.ID == 0 {
		t.Fatalf("created resource missing id: %+v", res)
	}
	if res.Name != resName || res.Subdomain != subdomain {
		t.Fatalf("response identity mismatch: name=%q subdomain=%q", res.Name, res.Subdomain)
	}
	if res.DomainID != domainID {
		t.Fatalf("response domain_id: expected %d, got %d", domainID, res.DomainID)
	}
	if res.TargetHost != targetHost || res.TargetPort != targetPort {
		t.Fatalf("response upstream mismatch: host=%q port=%d", res.TargetHost, res.TargetPort)
	}
	// Explicitly-supplied path_mode is preserved.
	if res.PathMode != pathMode {
		t.Fatalf("response path_mode: expected %q, got %q", pathMode, res.PathMode)
	}
	// host_mode / forwarded_proto were left empty and defaulted by the service.
	if res.HostMode != "incoming" {
		t.Fatalf("response host_mode: expected defaulted %q, got %q", "incoming", res.HostMode)
	}
	if res.ForwardedProto != "auto" {
		t.Fatalf("response forwarded_proto: expected defaulted %q, got %q", "auto", res.ForwardedProto)
	}
	// base_domain is populated by the read-back JOIN.
	if res.BaseDomain != baseDomain {
		t.Fatalf("response base_domain: expected joined %q, got %q", baseDomain, res.BaseDomain)
	}

	// ---- Step 3: assert the real DB row -------------------------------------
	var (
		dbName, dbSubdomain, dbTargetHost, dbTargetProto, dbPathMode, dbHostMode string
		dbDomainID, dbTargetPort                                                 int
		dbIsActive                                                               bool
	)
	if err := db.QueryRowContext(ctx,
		`SELECT name, subdomain, domain_id, target_host, target_port, target_protocol,
		        path_mode, host_mode, is_active
		   FROM web_access_resources WHERE id = $1`,
		res.ID,
	).Scan(&dbName, &dbSubdomain, &dbDomainID, &dbTargetHost, &dbTargetPort, &dbTargetProto,
		&dbPathMode, &dbHostMode, &dbIsActive); err != nil {
		t.Fatalf("read created web_access_resource from DB: %v", err)
	}
	if dbName != resName || dbSubdomain != subdomain {
		t.Fatalf("DB identity mismatch: name=%q subdomain=%q", dbName, dbSubdomain)
	}
	if dbDomainID != domainID {
		t.Fatalf("DB domain_id: expected %d, got %d", domainID, dbDomainID)
	}
	if dbTargetHost != targetHost || dbTargetPort != targetPort || dbTargetProto != "http" {
		t.Fatalf("DB upstream mismatch: host=%q port=%d proto=%q", dbTargetHost, dbTargetPort, dbTargetProto)
	}
	if dbPathMode != pathMode {
		t.Fatalf("DB path_mode: expected %q, got %q", pathMode, dbPathMode)
	}
	if dbHostMode != "incoming" {
		t.Fatalf("DB host_mode: expected defaulted %q, got %q", "incoming", dbHostMode)
	}
	if !dbIsActive {
		t.Fatalf("DB is_active: expected true, got false")
	}

	// ---- Step 4: a create missing a required field is rejected (HTTP 400) ----
	badBody, err := json.Marshal(repository.WebAccessResource{
		Name:      "waflow-missing-host",
		Subdomain: "missinghost",
		DomainID:  domainID,
		// TargetHost intentionally omitted -> service validation must reject.
		PathMode: pathMode,
	})
	if err != nil {
		t.Fatalf("marshal invalid create request: %v", err)
	}
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/web-access/resources", bytes.NewReader(badBody))
	badReq.Header.Set("Content-Type", "application/json")
	badRR := httptest.NewRecorder()

	h.HandleCreateResource(badRR, badReq)

	if badRR.Code != http.StatusBadRequest {
		t.Fatalf("invalid create: expected status %d, got %d (body: %s)", http.StatusBadRequest, badRR.Code, badRR.Body.String())
	}

	// Sanity: still exactly one resource row -- the rejected create did not insert.
	var rowCount int
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM web_access_resources WHERE domain_id = $1`,
		domainID,
	).Scan(&rowCount); err != nil {
		t.Fatalf("count web_access_resources by domain: %v", err)
	}
	if rowCount != 1 {
		t.Fatalf("expected exactly 1 web_access_resources row for domain %d, got %d", domainID, rowCount)
	}
}

// waFlowSeedDomain inserts a web_access_domains parent row and returns its id.
// CreateResource requires a non-zero domain_id and the read-back GetResource
// INNER JOINs web_access_domains, so the FK parent must exist first.
func waFlowSeedDomain(t *testing.T, db *sql.DB, baseDomain string) int {
	t.Helper()
	var id int
	if err := db.QueryRowContext(context.Background(),
		`INSERT INTO web_access_domains (base_domain, auto_renew, is_active)
		 VALUES ($1, true, true) RETURNING id`,
		baseDomain,
	).Scan(&id); err != nil {
		t.Fatalf("seed web_access_domains: %v", err)
	}
	return id
}

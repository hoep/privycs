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
)

// TestFlowEnrollment drives the agent-enrollment critical flow end-to-end
// against a REAL PostgreSQL container (no sqlmock):
//
//  1. CREATE TOKEN  -- via the real HTTP handler handleCreateEnrollmentToken
//     (JSON decode -> EnrollmentService.GenerateEnrollmentToken -> INSERT into
//     agent_enrollment_tokens RETURNING id, created_at).
//  2. ENROLL AGENT  -- via the real EnrollmentService.ValidateAndConsume, which
//     in a single transaction locks+validates the token (SELECT ... FOR UPDATE),
//     consumes it (UPDATE use_count/used_at/used_by_agent_id), upserts
//     agent_configurations, upserts agent_credentials, and issues a per-agent JWT.
//  3. ASSERT        -- query the real DB and confirm the agent_configurations row
//     exists, the agent_credentials row exists, and the token is marked consumed.
//
// This exercises the real handler -> service -> SQL path; the only mock-free
// external dependency is the container DB wired by newIntegrationGateway.
func TestFlowEnrollment(t *testing.T) {
	g, db := newIntegrationGateway(t)
	// The per-agent JWT secret is sealed with the master key.
	g.agentKeyManager = NewAgentKeyManager(nil, "integration-test-master-key")
	ctx := context.Background()

	// ---- Step 1: create an enrollment token via the real HTTP handler --------
	createBody, err := json.Marshal(CreateEnrollmentTokenRequest{
		Label:       "integration-flow",
		Location:    "test-dc",
		ExpiryHours: 24,
		MaxUses:     1,
		Tags:        []string{"flow", "integration"},
	})
	if err != nil {
		t.Fatalf("marshal create request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/enrollment-tokens", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	g.handleCreateEnrollmentToken(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("create token: expected status %d, got %d (body: %s)", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var created EnrollmentToken
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created token: %v (body: %s)", err, rr.Body.String())
	}
	if created.ID == 0 || created.Token == "" {
		t.Fatalf("created token missing id/token: %+v", created)
	}

	// Sanity: the token row really landed in the real DB, unconsumed.
	var dbUseCount int
	var dbUsedAt sql.NullTime
	if err := db.QueryRowContext(ctx,
		`SELECT use_count, used_at FROM agent_enrollment_tokens WHERE id = $1`,
		created.ID,
	).Scan(&dbUseCount, &dbUsedAt); err != nil {
		t.Fatalf("read freshly created token from DB: %v", err)
	}
	if dbUseCount != 0 || dbUsedAt.Valid {
		t.Fatalf("freshly created token should be unconsumed: use_count=%d used_at.valid=%v", dbUseCount, dbUsedAt.Valid)
	}

	// ---- Step 2: enroll an agent with that token via the real service --------
	const (
		hostname = "flow-host-01"
		remoteIP = "203.0.113.42"
		version  = "0.9.9.9-integration"
	)
	svc := g.enrollmentService()
	result, err := svc.ValidateAndConsume(
		ctx,
		created.Token, // tokenStr
		"",            // agentID empty -> derived from hostname
		hostname,
		remoteIP,
		"linux", // osInfo
		"amd64", // arch
		version, // version
		"",      // wgPubKey (unused by this flow)
	)
	if err != nil {
		t.Fatalf("ValidateAndConsume: %v", err)
	}
	if result.AgentID == "" || result.JWTToken == "" {
		t.Fatalf("enrollment result missing agent_id/jwt: %+v", result)
	}
	if result.Location != "test-dc" {
		t.Fatalf("enrollment result location: expected %q, got %q", "test-dc", result.Location)
	}

	// ---- Step 3: assert the real DB reflects a completed enrollment ----------

	// 3a. agent_configurations row was created with the enrollment details.
	var cfgHostname, cfgLocation, cfgVersion string
	if err := db.QueryRowContext(ctx,
		`SELECT agent_hostname, COALESCE(location, ''), COALESCE(agent_version, '')
		   FROM agent_configurations WHERE agent_id = $1`,
		result.AgentID,
	).Scan(&cfgHostname, &cfgLocation, &cfgVersion); err != nil {
		t.Fatalf("agent_configurations row not found for %q: %v", result.AgentID, err)
	}
	if cfgHostname != hostname {
		t.Fatalf("agent_configurations.agent_hostname: expected %q, got %q", hostname, cfgHostname)
	}
	if cfgLocation != "test-dc" {
		t.Fatalf("agent_configurations.location: expected %q, got %q", "test-dc", cfgLocation)
	}
	if cfgVersion != version {
		t.Fatalf("agent_configurations.agent_version: expected %q, got %q", version, cfgVersion)
	}

	// 3b. agent_credentials row was created (per-agent JWT secret) and is active.
	var credSecret string
	var credRevoked bool
	if err := db.QueryRowContext(ctx,
		`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = $1`,
		result.AgentID,
	).Scan(&credSecret, &credRevoked); err != nil {
		t.Fatalf("agent_credentials row not found for %q: %v", result.AgentID, err)
	}
	if credSecret == "" {
		t.Fatalf("agent_credentials.jwt_secret is empty for %q", result.AgentID)
	}
	if isHexText(credSecret) {
		t.Fatalf("SECURITY: agent_credentials.jwt_secret stored in plaintext for %q", result.AgentID)
	}
	if credRevoked {
		t.Fatalf("agent_credentials.is_revoked should be false for a fresh enrollment")
	}

	// 3c. The token is consumed: use_count incremented, used_at set, and bound
	// to the enrolling agent + IP.
	var afterUseCount int
	var afterUsedAt sql.NullTime
	var afterUsedBy, afterUsedFromIP sql.NullString
	if err := db.QueryRowContext(ctx,
		`SELECT use_count, used_at, used_by_agent_id, used_from_ip
		   FROM agent_enrollment_tokens WHERE id = $1`,
		created.ID,
	).Scan(&afterUseCount, &afterUsedAt, &afterUsedBy, &afterUsedFromIP); err != nil {
		t.Fatalf("read consumed token from DB: %v", err)
	}
	if afterUseCount != 1 {
		t.Fatalf("token use_count after enrollment: expected 1, got %d", afterUseCount)
	}
	if !afterUsedAt.Valid {
		t.Fatal("token used_at should be set after enrollment")
	}
	if !afterUsedBy.Valid || afterUsedBy.String != result.AgentID {
		t.Fatalf("token used_by_agent_id: expected %q, got %q (valid=%v)", result.AgentID, afterUsedBy.String, afterUsedBy.Valid)
	}
	if !afterUsedFromIP.Valid || afterUsedFromIP.String != remoteIP {
		t.Fatalf("token used_from_ip: expected %q, got %q (valid=%v)", remoteIP, afterUsedFromIP.String, afterUsedFromIP.Valid)
	}

	// ---- Step 4: the consumed single-use token is now rejected ---------------
	// Re-running enrollment with the same max_uses=1 token must fail at the
	// real FOR UPDATE validation (use_count >= max_uses).
	if _, err := svc.ValidateAndConsume(ctx, created.Token, "", "flow-host-02", remoteIP, "linux", "amd64", version, ""); err == nil {
		t.Fatal("expected second enrollment with a consumed single-use token to fail, got nil error")
	}
}

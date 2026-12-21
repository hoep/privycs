package main

// Tests for nat_traversal_db.go. All 18 funcs were 0%%. The shared
// Gateway fixture from system_activity_logger_test.go (newGatewayForActivityTest)
// works here too — minimal Gateway with sqlmock-backed dbManager.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// ============================================================================
// GetNATTraversalConfig -- 15-col SELECT singleton row
// ============================================================================

var natTraversalConfigCols = []string{
	"id", "stun_enabled", "stun_port",
	"turn_enabled", "turn_relay_port_min", "turn_relay_port_max",
	"turn_tls_enabled", "turn_tls_port",
	"turn_external_ip", "turn_realm",
	"turn_max_allocations",
	"turn_credential_ttl_seconds",
	"turn_shared_secret",
	"created_at", "updated_at",
}

func TestGateway_GetNATTraversalConfig_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM nat_traversal_config\s+WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows(natTraversalConfigCols).AddRow(
			1, true, 3478,
			true, 49152, 65535,
			false, 5349,
			"1.2.3.4", "vpn.example.com",
			1000,
			600,
			"<encrypted-secret>",
			now, now,
		))
	mock.ExpectQuery(`SELECT value FROM system_config WHERE key = \$1`).
		WithArgs(turnTLSHostnameKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("turn.example.com"))
	cfg, err := g.GetNATTraversalConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.STUNPort != 3478 || cfg.TURNExternalIP != "1.2.3.4" || cfg.TURNTLSHostname != "turn.example.com" {
		t.Errorf("got = %+v", cfg)
	}
}

func TestGateway_GetNATTraversalConfig_DefaultsOnNoRows(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	// Empty rows -> production returns default config (STUN enabled, port 3478,
	// TURN disabled). Pins the 'no config row = sensible defaults' contract.
	mock.ExpectQuery(`FROM nat_traversal_config`).
		WillReturnRows(sqlmock.NewRows(natTraversalConfigCols))
	cfg, err := g.GetNATTraversalConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.STUNEnabled || cfg.STUNPort != 3478 {
		t.Errorf("defaults not applied: %+v", cfg)
	}
}

func TestGateway_GetNATTraversalConfig_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectQuery(`FROM nat_traversal_config`).WillReturnError(errors.New("boom"))
	if _, err := g.GetNATTraversalConfig(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// UpdateNATTraversalConfig -- UPDATE + follow-up GetNATTraversalConfig
// ============================================================================

func TestGateway_UpdateNATTraversalConfig_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	now := time.Now()
	mock.ExpectExec(`INSERT INTO nat_traversal_config \(id\) VALUES \(1\) ON CONFLICT`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE nat_traversal_config SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO system_config`).
		WithArgs(turnTLSHostnameKey, "turn.example.com").
		WillReturnResult(sqlmock.NewResult(0, 1))
	// Follow-up GetNATTraversalConfig
	mock.ExpectQuery(`FROM nat_traversal_config`).
		WillReturnRows(sqlmock.NewRows(natTraversalConfigCols).AddRow(
			1, true, 3478, true, 49152, 65535, false, 5349,
			"", "vpn.example.com", 1000, 600, "", now, now,
		))
	mock.ExpectQuery(`SELECT value FROM system_config`).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("turn.example.com"))
	enabled := true
	port := 3478
	host := "turn.example.com"
	cfg, err := g.UpdateNATTraversalConfig(context.Background(), &NATTraversalConfigUpdateRequest{
		STUNEnabled: &enabled, STUNPort: &port, TURNTLSHostname: &host,
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg == nil {
		t.Fatal("nil config returned")
	}
}

func TestGateway_UpdateNATTraversalConfig_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`INSERT INTO nat_traversal_config \(id\) VALUES \(1\) ON CONFLICT`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE nat_traversal_config`).WillReturnError(errors.New("boom"))
	if _, err := g.UpdateNATTraversalConfig(context.Background(), &NATTraversalConfigUpdateRequest{}); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// SetTURNSharedSecret
// ============================================================================

func TestGateway_SetTURNSharedSecret_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`INSERT INTO nat_traversal_config \(id\) VALUES \(1\) ON CONFLICT`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE nat_traversal_config SET turn_shared_secret = \$1`).
		WithArgs("<encrypted>").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.SetTURNSharedSecret(context.Background(), "<encrypted>"); err != nil {
		t.Fatal(err)
	}
}

func TestGateway_SetTURNSharedSecret_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`INSERT INTO nat_traversal_config \(id\) VALUES \(1\) ON CONFLICT`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE nat_traversal_config`).WillReturnError(errors.New("boom"))
	if err := g.SetTURNSharedSecret(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// Per-agent TCP tunnel config
// ============================================================================

func TestGateway_GetNATTraversalAgentConfig_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	now := time.Now()
	mock.ExpectQuery(`FROM nat_traversal_agent_config\s+WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "tcp_tunnel_enabled", "tcp_tunnel_port", "created_at", "updated_at"}).
			AddRow(1, "agent-1", true, 8443, now, now))
	cfg, err := g.GetNATTraversalAgentConfig(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TCPTunnelPort != 8443 {
		t.Errorf("got = %+v", cfg)
	}
}

func TestGateway_GetNATTraversalAgentConfig_DefaultsOnNoRows(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectQuery(`FROM nat_traversal_agent_config`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "tcp_tunnel_enabled", "tcp_tunnel_port", "created_at", "updated_at"}))
	cfg, err := g.GetNATTraversalAgentConfig(context.Background(), "missing-agent")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AgentID != "missing-agent" || cfg.TCPTunnelEnabled || cfg.TCPTunnelPort != 8443 {
		t.Errorf("defaults: %+v", cfg)
	}
}

func TestGateway_GetNATTraversalAgentConfig_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectQuery(`FROM nat_traversal_agent_config`).WillReturnError(errors.New("boom"))
	if _, err := g.GetNATTraversalAgentConfig(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestGateway_UpsertNATTraversalAgentConfig_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	now := time.Now()
	mock.ExpectExec(`INSERT INTO nat_traversal_agent_config.*ON CONFLICT \(agent_id\) DO UPDATE`).
		WithArgs("agent-1", true, 9000).
		WillReturnResult(sqlmock.NewResult(1, 1))
	// Follow-up Get
	mock.ExpectQuery(`FROM nat_traversal_agent_config`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "tcp_tunnel_enabled", "tcp_tunnel_port", "created_at", "updated_at"}).
			AddRow(1, "agent-1", true, 9000, now, now))
	cfg, err := g.UpsertNATTraversalAgentConfig(context.Background(), "agent-1", true, 9000)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TCPTunnelPort != 9000 {
		t.Errorf("got = %+v", cfg)
	}
}

func TestGateway_UpsertNATTraversalAgentConfig_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`INSERT INTO nat_traversal_agent_config`).WillReturnError(errors.New("boom"))
	if _, err := g.UpsertNATTraversalAgentConfig(context.Background(), "a", true, 8443); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// Multi-interface TCP Tunnels
// ============================================================================

var tcpTunnelCols = []string{
	"id", "agent_id", "interface_id", "interface_name", "tcp_port", "wg_port", "enabled", "created_at", "updated_at",
}

func TestGateway_GetTCPTunnels_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	now := time.Now()
	mock.ExpectQuery(`FROM tcp_tunnels t\s+LEFT JOIN wireguard_interfaces wi ON wi.id = t.interface_id\s+WHERE t.agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(tcpTunnelCols).
			AddRow(1, "agent-1", 5, "wg0", 8443, 51820, true, now, now).
			AddRow(2, "agent-1", 6, "wg1", 8444, 51821, false, now, now))
	got, err := g.GetTCPTunnels(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestGateway_GetTCPTunnels_QueryError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectQuery(`FROM tcp_tunnels`).WillReturnError(errors.New("boom"))
	if _, err := g.GetTCPTunnels(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestGateway_GetTCPTunnels_ScanError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectQuery(`FROM tcp_tunnels`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := g.GetTCPTunnels(context.Background(), "a"); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestGateway_CreateTCPTunnel_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	now := time.Now()
	mock.ExpectQuery(`INSERT INTO tcp_tunnels.*ON CONFLICT.*RETURNING id`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(7, now, now))
	tunnel := &TCPTunnel{
		AgentID: "agent-1", InterfaceID: 5, InterfaceName: "wg0",
		TCPPort: 8443, WGPort: 51820, Enabled: true,
	}
	if err := g.CreateTCPTunnel(context.Background(), tunnel); err != nil {
		t.Fatal(err)
	}
	if tunnel.ID != 7 {
		t.Errorf("ID = %d", tunnel.ID)
	}
}

func TestGateway_CreateTCPTunnel_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectQuery(`INSERT INTO tcp_tunnels`).WillReturnError(errors.New("boom"))
	if err := g.CreateTCPTunnel(context.Background(), &TCPTunnel{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestGateway_UpdateTCPTunnel_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	enabled := true
	port := 9000
	mock.ExpectExec(`UPDATE tcp_tunnels SET\s+enabled`).
		WithArgs(&enabled, &port, 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.UpdateTCPTunnel(context.Background(), 7, &enabled, &port); err != nil {
		t.Fatal(err)
	}
}

func TestGateway_UpdateTCPTunnel_NilPointers(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	// Nil pointers -> COALESCE keeps existing values. Production still
	// fires the UPDATE; no validation that at least one is set.
	mock.ExpectExec(`UPDATE tcp_tunnels SET`).
		WithArgs((*bool)(nil), (*int)(nil), 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.UpdateTCPTunnel(context.Background(), 7, nil, nil); err != nil {
		t.Fatal(err)
	}
}

func TestGateway_DeleteTCPTunnel_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`DELETE FROM tcp_tunnels WHERE id = \$1`).
		WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.DeleteTCPTunnel(context.Background(), 7); err != nil {
		t.Fatal(err)
	}
}

func TestGateway_GetNextAvailableTCPPort_FirstEverPort(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	// No tunnels yet -> MAX returns NULL -> production maps to default 8443.
	mock.ExpectQuery(`SELECT MAX\(tcp_port\) FROM tcp_tunnels`).
		WillReturnRows(sqlmock.NewRows([]string{"max"}).AddRow(nil))
	port, err := g.GetNextAvailableTCPPort(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if port != 8443 {
		t.Errorf("first-ever port should be 8443, got %d", port)
	}
}

func TestGateway_GetNextAvailableTCPPort_NextIncrement(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	maxPort := 8500
	mock.ExpectQuery(`SELECT MAX\(tcp_port\) FROM tcp_tunnels`).
		WillReturnRows(sqlmock.NewRows([]string{"max"}).AddRow(maxPort))
	port, err := g.GetNextAvailableTCPPort(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if port != 8501 {
		t.Errorf("next port should be max+1=8501, got %d", port)
	}
}

func TestGateway_GetNextAvailableTCPPort_DBErrorReturns8443(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	// On DB error, production swallows + returns default 8443. Caller-friendly
	// for environments where the table doesn't exist yet.
	mock.ExpectQuery(`SELECT MAX`).WillReturnError(errors.New("boom"))
	port, err := g.GetNextAvailableTCPPort(context.Background(), "a")
	if err != nil {
		t.Fatal("DB errors should be swallowed for fallback semantics")
	}
	if port != 8443 {
		t.Errorf("DB error fallback port should be 8443, got %d", port)
	}
}

// ============================================================================
// Credentials
// ============================================================================

func TestGateway_CreateNATTraversalCredential_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	now := time.Now()
	expires := now.Add(time.Hour)
	mock.ExpectQuery(`INSERT INTO nat_traversal_credentials.*RETURNING id`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(7, now))
	cred := &NATTraversalCredential{
		Username: "user:1234", Credential: "base64hmac",
		UserID: "user-1", AgentID: "agent-1",
		Protocol: "wireguard", ExpiresAt: expires,
	}
	if err := g.CreateNATTraversalCredential(context.Background(), cred); err != nil {
		t.Fatal(err)
	}
	if cred.ID != 7 {
		t.Errorf("ID = %d", cred.ID)
	}
}

func TestGateway_CreateNATTraversalCredential_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectQuery(`INSERT INTO nat_traversal_credentials`).WillReturnError(errors.New("boom"))
	if err := g.CreateNATTraversalCredential(context.Background(), &NATTraversalCredential{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestGateway_CleanExpiredCredentials_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`DELETE FROM nat_traversal_credentials WHERE expires_at < NOW`).
		WillReturnResult(sqlmock.NewResult(0, 5))
	count, err := g.CleanExpiredCredentials(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if count != 5 {
		t.Errorf("got %d", count)
	}
}

func TestGateway_CleanExpiredCredentials_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`DELETE FROM nat_traversal_credentials`).WillReturnError(errors.New("boom"))
	if _, err := g.CleanExpiredCredentials(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// Sessions
// ============================================================================

func TestGateway_CreateNATTraversalSession_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	now := time.Now()
	mock.ExpectQuery(`INSERT INTO nat_traversal_sessions.*RETURNING id, started_at`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "started_at"}).AddRow(7, now))
	session := &NATTraversalSession{
		AgentID: "agent-1", ClientIP: "1.2.3.4", ClientPort: 12345,
		Protocol: "wireguard", ConnectionMethod: "relay",
	}
	if err := g.CreateNATTraversalSession(context.Background(), session); err != nil {
		t.Fatal(err)
	}
	if session.ID != 7 {
		t.Errorf("ID = %d", session.ID)
	}
}

func TestGateway_EndNATTraversalSession_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`UPDATE nat_traversal_sessions\s+SET ended_at = NOW\(\), bytes_relayed_rx`).
		WithArgs(7, int64(1024), int64(2048)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.EndNATTraversalSession(context.Background(), 7, 1024, 2048); err != nil {
		t.Fatal(err)
	}
}

var natSessionCols = []string{
	"id", "credential_id", "agent_id", "client_ip", "client_port",
	"relay_ip", "relay_port", "peer_ip", "peer_port",
	"protocol", "nat_type", "connection_method",
	"bytes_relayed_rx", "bytes_relayed_tx",
	"started_at", "ended_at",
}

func TestGateway_GetActiveNATTraversalSessions_NoFilter(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	now := time.Now()
	credID := 1
	// agentID="" -> no AND clause + no extra arg.
	mock.ExpectQuery(`FROM nat_traversal_sessions\s+WHERE ended_at IS NULL\s+ORDER BY started_at DESC`).
		WillReturnRows(sqlmock.NewRows(natSessionCols).AddRow(
			1, &credID, "agent-1", "1.2.3.4", 12345,
			"10.0.0.1", 49152, "5.6.7.8", 80,
			"wireguard", "symmetric", "relay",
			int64(1024), int64(2048),
			now, nil,
		))
	got, err := g.GetActiveNATTraversalSessions(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestGateway_GetActiveNATTraversalSessions_WithAgentFilter(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	// agentID="agent-1" -> appends 'AND agent_id = $1'.
	mock.ExpectQuery(`FROM nat_traversal_sessions.*AND agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(natSessionCols))
	if _, err := g.GetActiveNATTraversalSessions(context.Background(), "agent-1"); err != nil {
		t.Fatal(err)
	}
}

func TestGateway_GetActiveNATTraversalSessions_QueryError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectQuery(`FROM nat_traversal_sessions`).WillReturnError(errors.New("boom"))
	if _, err := g.GetActiveNATTraversalSessions(context.Background(), ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestGateway_GetActiveNATTraversalSessions_ScanError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectQuery(`FROM nat_traversal_sessions`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := g.GetActiveNATTraversalSessions(context.Background(), ""); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestGateway_ForceEndNATTraversalSession_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`UPDATE nat_traversal_sessions SET ended_at = NOW\(\) WHERE id = \$1 AND ended_at IS NULL`).
		WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := g.ForceEndNATTraversalSession(context.Background(), 7); err != nil {
		t.Fatal(err)
	}
}

func TestGateway_ForceEndNATTraversalSession_NotFound(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`UPDATE nat_traversal_sessions`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := g.ForceEndNATTraversalSession(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestGateway_ForceEndNATTraversalSession_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`UPDATE nat_traversal_sessions`).WillReturnError(errors.New("boom"))
	if err := g.ForceEndNATTraversalSession(context.Background(), 7); err == nil {
		t.Fatal("expected error")
	}
}

func TestGateway_GetNATTraversalSessionStats_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\).*FROM nat_traversal_sessions\s+WHERE ended_at IS NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"count", "bytes"}).AddRow(5, int64(1024000)))
	count, bytes, err := g.GetNATTraversalSessionStats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if count != 5 || bytes != 1024000 {
		t.Errorf("got count=%d bytes=%d", count, bytes)
	}
}

func TestGateway_CleanOldNATTraversalSessions_Happy(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`DELETE FROM nat_traversal_sessions WHERE ended_at IS NOT NULL AND ended_at < \$1`).
		WillReturnResult(sqlmock.NewResult(0, 10))
	count, err := g.CleanOldNATTraversalSessions(context.Background(), 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if count != 10 {
		t.Errorf("got %d", count)
	}
}

func TestGateway_CleanOldNATTraversalSessions_DBError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`DELETE FROM nat_traversal_sessions`).WillReturnError(errors.New("boom"))
	if _, err := g.CleanOldNATTraversalSessions(context.Background(), time.Hour); err == nil {
		t.Fatal("expected error")
	}
}

// The single configuration row is created before it is updated; a failing
// create is reported instead of silently saving nothing.
func TestGateway_UpdateNATTraversalConfig_EnsureRowError(t *testing.T) {
	t.Parallel()
	g, mock := newGatewayForActivityTest(t)
	mock.ExpectExec(`INSERT INTO nat_traversal_config \(id\) VALUES \(1\) ON CONFLICT`).WillReturnError(errors.New("boom"))
	if _, err := g.UpdateNATTraversalConfig(context.Background(), &NATTraversalConfigUpdateRequest{}); err == nil {
		t.Fatal("expected error")
	}
}

package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// --- passkey_sqlimpl.go ---

func TestWS5PasskeySQL_TouchPasskeyLastUsed(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE user_passkeys SET last_used = CURRENT_TIMESTAMP WHERE credential_id = \$1`).
		WithArgs("cred1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPasskeySQL(db).TouchPasskeyLastUsed(context.Background(), "cred1"); err != nil {
		t.Fatalf("TouchPasskeyLastUsed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5PasskeySQL_GetUserByPasskeyCredentialRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := []string{
		"user_id", "credential_id", "public_key", "aaguid", "sign_count", "name",
		"id", "email", "first_name", "last_name", "role", "created_at", "updated_at",
	}
	mock.ExpectQuery(`SELECT up\.user_id, up\.credential_id, up\.public_key, up\.aaguid, up\.sign_count, up\.name,.*FROM user_passkeys up\s+JOIN users u ON up\.user_id = u\.id\s+WHERE up\.credential_id = \$1 OR up\.credential_id = \$2`).
		WithArgs("c1", "c1pad").
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			"u1", "c1", "pk", "ag", 5, "key", "u1", "e@x", "F", "L", "admin", "t1", "t2"))

	var userID string
	if err := NewPasskeySQL(db).GetUserByPasskeyCredentialRow(context.Background(), "c1", "c1pad").Scan(
		&userID, new(string), new(string), new(string), new(int), new(string),
		new(string), new(string), new(string), new(string), new(string), new(string), new(string)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if userID != "u1" {
		t.Errorf("got %q, want u1", userID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5PasskeySQL_CountUserPasskeysRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM user_passkeys WHERE user_id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	var n int
	if err := NewPasskeySQL(db).CountUserPasskeysRow(context.Background(), "u1").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 3 {
		t.Errorf("got %d, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- oauth_state_sqlimpl.go ---

func TestWS5OAuthStateSQL_InsertOAuthState(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`INSERT INTO oauth_states \(\s*id, state_token, provider_id, code_verifier, code_challenge,\s+code_challenge_method, original_url, user_agent, ip_address,\s+created_at, expires_at\s*\) VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7, \$8, \$9, \$10, \$11\)`).
		WithArgs("id1", "tok", "google", "cv", "cc", "S256", "/u", "ua", "1.2.3.4", "t1", "t2").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOAuthStateSQL(db).InsertOAuthState(context.Background(),
		"id1", "tok", "google", "cv", "cc", "S256", "/u", "ua", "1.2.3.4", "t1", "t2"); err != nil {
		t.Fatalf("InsertOAuthState: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5OAuthStateSQL_InsertOAuthState_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`INSERT INTO oauth_states`).WillReturnError(errors.New("boom"))

	if err := NewOAuthStateSQL(db).InsertOAuthState(context.Background()); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- route_discovery_sqlimpl.go ---

func TestWS5RouteDiscoverySQL_InsertRoutingSyncLog(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`INSERT INTO routing_sync_log \(\s*agent_id,\s+sync_timestamp,\s+success,\s+routes_applied,\s+routes_removed,\s+error_message\s*\) VALUES \(\$1, \$2, \$3, \$4, \$5, \$6\)`).
		WithArgs("agent1", "t1", true, 5, 2, "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewRouteDiscoverySQL(db).InsertRoutingSyncLog(context.Background(),
		"agent1", "t1", true, 5, 2, ""); err != nil {
		t.Fatalf("InsertRoutingSyncLog: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- suricata_autoban_sqlimpl.go ---

func TestWS5SuricataAutoBanSQL_GetAlertTaxonomyRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := []string{
		"threat_domain", "threat_category_id", "threat_category_name",
		"threat_subcategory_id", "threat_subcategory_name",
		"threat_severity", "threat_priority", "mitre_tactic_id",
		"classification_confidence", "classified_at",
	}
	mock.ExpectQuery(`SELECT threat_domain, threat_category_id, threat_category_name,.*FROM suricata_alerts\s+WHERE alert_id = \$1`).
		WithArgs("alert1").
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			"malware", 1, "cat", 2, "subcat", "high", 1, "TA0001", 0.9, "t1"))

	var domain string
	if err := NewSuricataAutoBanSQL(db).GetAlertTaxonomyRow(context.Background(), "alert1").Scan(
		&domain, new(int), new(string), new(int), new(string),
		new(string), new(int), new(string), new(float64), new(string)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if domain != "malware" {
		t.Errorf("got %q, want malware", domain)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- notification_channel_sqlimpl.go ---

func TestWS5NotificationChannelSQL_UpsertTelegramConfigNoToken(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`INSERT INTO user_settings \(user_id, telegram_enabled, telegram_chat_id, telegram_notifications\)\s+VALUES \(\$1, \$2, \$3, \$4\)\s+ON CONFLICT \(user_id\) DO UPDATE SET`).
		WithArgs("u1", true, "chat1", "{}").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewNotificationChannelSQL(db).UpsertTelegramConfigNoToken(context.Background(),
		"u1", true, "chat1", "{}"); err != nil {
		t.Fatalf("UpsertTelegramConfigNoToken: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5NotificationChannelSQL_GetWebhookConfigRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := []string{"webhook_enabled", "webhook_url", "webhook_secret", "webhook_notifications"}
	mock.ExpectQuery(`SELECT COALESCE\(webhook_enabled, false\), webhook_url, webhook_secret, webhook_notifications\s+FROM user_settings WHERE user_id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows(cols).AddRow(true, "https://x", "sec", "{}"))

	var enabled bool
	if err := NewNotificationChannelSQL(db).GetWebhookConfigRow(context.Background(), "u1").Scan(
		&enabled, new(string), new(string), new(string)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled {
		t.Error("expected enabled=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- notification_dispatcher_sqlimpl.go ---

func TestWS5NotificationDispatcherSQL_GetUserNotificationPrefsRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := []string{"id", "email", "pushover_enabled", "pushover_notifications", "email_notifications"}
	mock.ExpectQuery(`SELECT u\.id, u\.email,.*FROM users u\s+LEFT JOIN user_settings us ON u\.id = us\.user_id\s+WHERE u\.id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows(cols).AddRow("u1", "e@x", true, "{}", "{}"))

	var id, email string
	if err := NewNotificationDispatcherSQL(db).GetUserNotificationPrefsRow(context.Background(), "u1").Scan(
		&id, &email, new(bool), new(string), new(string)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "u1" || email != "e@x" {
		t.Errorf("got id=%q email=%q", id, email)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- websocket_auth_sqlimpl.go ---

func TestWS5WebsocketAuthSQL_UpsertAgentDNSCapabilities(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`INSERT INTO agent_configurations \(agent_id, dns_routing_capable, coredns_installed\)\s+VALUES \(\$1, \$2, \$3\)\s+ON CONFLICT \(agent_id\) DO UPDATE SET`).
		WithArgs("agent1", true, false).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWebsocketAuthSQL(db).UpsertAgentDNSCapabilities(context.Background(), "agent1", true, false); err != nil {
		t.Fatalf("UpsertAgentDNSCapabilities: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5WebsocketAuthSQL_GetAgentSystemConfigRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := make([]string, 11)
	for i := range cols {
		cols[i] = "c" + string(rune('a'+i))
	}
	mock.ExpectQuery(`SELECT\s+COALESCE\(metrics_collection_interval, '5s'\),.*COALESCE\(dns_ipv6_primary, ''\)\s+FROM agent_configurations\s+WHERE agent_id = \$1`).
		WithArgs("agent1").
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			"2s", "2s", "5m", "30s", "30s", "1m", "10.200.0.0/16", 30, "off", "", ""))

	var metrics string
	if err := NewWebsocketAuthSQL(db).GetAgentSystemConfigRow(context.Background(), "agent1").Scan(
		&metrics, new(string), new(string), new(string), new(string), new(string),
		new(string), new(int), new(string), new(string), new(string)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if metrics != "2s" {
		t.Errorf("got %q, want 2s", metrics)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5WebsocketAuthSQL_ListAgentOpenVPNOverlayExitsRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := []string{"id", "exit_name", "provider_id", "autostart", "config_hash", "use_dco", "veth_subnet"}
	mock.ExpectQuery(`SELECT e\.id, e\.exit_name, e\.provider_id, e\.autostart, e\.config_hash,\s+p\.use_dco, e\.veth_subnet\s+FROM openvpn_overlay_exits e\s+INNER JOIN openvpn_overlay_providers p ON e\.provider_id = p\.id\s+WHERE p\.agent_id = \$1`).
		WithArgs("agent1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow(1, "exit-a", 2, true, "hash", false, "10.201.0.0/30"))

	rows, err := NewWebsocketAuthSQL(db).ListAgentOpenVPNOverlayExitsRows(context.Background(), "agent1")
	if err != nil {
		t.Fatalf("ListAgentOpenVPNOverlayExitsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	n := 0
	for rows.Next() {
		n++
	}
	if n != 1 {
		t.Errorf("got %d rows, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- wireguard_sqlimpl.go ---

func TestWS5WireGuardSQL_DeletePeerBypassNetwork(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`DELETE FROM peer_bypass_networks WHERE peer_id = \$1 AND network = \$2 AND COALESCE\(network_type, 'bypass'\) = \$3`).
		WithArgs(5, "10.0.0.0/8", "bypass").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if _, err := NewWireGuardSQL(db).DeletePeerBypassNetwork(context.Background(), 5, "10.0.0.0/8", "bypass"); err != nil {
		t.Fatalf("DeletePeerBypassNetwork: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5WireGuardSQL_GetPeerServerNetworks(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT server_networks FROM wireguard_peers WHERE id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"server_networks"}).AddRow("10.0.0.0/8"))

	v, err := NewWireGuardSQL(db).GetPeerServerNetworks(context.Background(), 5)
	if err != nil {
		t.Fatalf("GetPeerServerNetworks: %v", err)
	}
	if !v.Valid || v.String != "10.0.0.0/8" {
		t.Errorf("got %+v", v)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5WireGuardSQL_SetPeerServerNetworks(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	s := "10.0.0.0/8"
	mock.ExpectExec(`UPDATE wireguard_peers SET server_networks = \$1, updated_at = NOW\(\) WHERE id = \$2`).
		WithArgs(s, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).SetPeerServerNetworks(context.Background(), 5, &s); err != nil {
		t.Fatalf("SetPeerServerNetworks: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5WireGuardSQL_UpsertPeerRoutingRuleWGExit(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`INSERT INTO peer_routing_rules \(server_interface_id, peer_id, routing_provider_peer_id, routing_policy, client_protocol, exit_protocol, enabled\)\s+VALUES \(\$1, \$2, \$3, \$4, 'wireguard', 'wireguard', true\)`).
		WithArgs(1, 2, 3, "auto").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).UpsertPeerRoutingRuleWGExit(context.Background(), 1, 2, 3, "auto"); err != nil {
		t.Fatalf("UpsertPeerRoutingRuleWGExit: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

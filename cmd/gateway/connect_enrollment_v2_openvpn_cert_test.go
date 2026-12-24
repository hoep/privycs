package main

// Tests for the Connect-v2 OpenVPN enrollment certificate path in
// cmd/gateway/connect_enrollment_v2_api.go.
//
// THE BUG THESE PIN:
// provisionConnectOpenVPN used to dispatch "openvpn_client_sync" -- a command
// no agent implements (and none can: it carries neither the interface name nor
// any CA material, and the CA private key lives encrypted in the gateway DB).
// The dispatch error was logged as a Warning and swallowed, a .ovpn was then
// rendered from a client row that had NO certificate, and HandleConnectEnrollV2
// answered 201 "success". The user downloaded a config that could never
// connect, with nothing anywhere saying so.
//
// What is pinned here:
//   - the command actually sent is "openvpn_create_client", carrying the same
//     payload HandleCreateOpenVPNClient sends (interface_name + ca_cert +
//     ca_key decrypted gateway-side + days_valid + tls_mode), so the agent's
//     generateOpenVPNClientCertCommand can really issue the certificate
//   - when the certificate is NOT generated -- agent rejects, agent not
//     connected, agent returns empty PEMs -- provisioning FAILS: it returns an
//     error, it returns NO config, and it removes the certificate-less client
//     row again. Nothing may report success for work it did not do.
//
// Test prefix: TestConnectV2OVPNCert_

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/pkg/testutil"
)

const (
	cv2CertAgentID   = "agent-ovpn-1"
	cv2CertIfaceName = "tun-connect0"
	cv2CertClientID  = 42
)

// cv2CertGateway builds a Gateway with a regexp sqlmock DB, an agents map and a
// usable AgentKeyManager (the client private key is encrypted at rest).
func cv2CertGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	g := &Gateway{
		dbManager:       &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:          map[string]*AgentConnection{},
		agentKeyManager: NewAgentKeyManager(nil, "cv2-cert-test-master-key"),
	}
	return g, mock
}

// cv2CertIfaceRows mirrors the 66-column openvpnInterfaceSelectQuery scan order
// (openvpn_interfaces_repository.go scanInterface). ca_id is set: without a CA
// no certificate can be issued at all.
func cv2CertIfaceRows(tlsMode string) *sqlmock.Rows {
	cols := []string{
		"id", "agent_id", "interface_name", "interface_type", "interface_role", "interface_mode",
		"listen_address", "listen_port", "protocol", "device_type", "topology",
		"server_network", "server_network_ipv6", "push_routes", "push_dns", "push_options",
		"ca_id", "server_cert", "server_key_encrypted", "dh_params", "tls_auth_key", "tls_crypt_key",
		"tls_mode", "tls_crypt_v2_server_key", "crl_verify",
		"auth_type", "auth_user_pass_verify", "auth_user_pass_optional", "username_as_common_name",
		"cipher", "auth_digest", "tls_version_min", "tls_cipher",
		"keepalive_interval", "keepalive_timeout", "max_clients", "duplicate_cn", "client_to_client",
		"compress", "log_file", "log_verbosity", "status_file", "status_interval",
		"management_address", "management_port", "management_password_encrypted",
		"client_connect_script", "client_disconnect_script", "up_script", "down_script", "learn_address_script",
		"tun_mtu", "description",
		"config_file_path", "status", "process_id", "autostart", "systemd_enabled",
		"overlay_provider_interface_id", "overlay_provider_vpn_type", "overlay_routing_policy",
		"created_at", "updated_at", "ca_name", "client_count", "connected_count",
	}
	now := time.Now()
	return sqlmock.NewRows(cols).AddRow(
		5, cv2CertAgentID, cv2CertIfaceName, "server", "server", "server",
		"0.0.0.0", 1194, "udp", "tun", "subnet",
		nil, nil, "{}", "{}", "{}",
		1, nil, nil, nil, nil, nil,
		tlsMode, nil, false,
		"certificate", nil, false, false,
		"AES-256-GCM", "SHA256", "1.2", nil,
		10, 60, 100, false, false,
		nil, nil, 3, nil, 30,
		nil, nil, nil,
		nil, nil, nil, nil, nil,
		1420, "connect interface",
		nil, "active", nil, false, false,
		nil, nil, "lowest_latency",
		now, now, nil, 0, 0,
	)
}

// cv2CertCARows mirrors the openvpnCASelectQuery scan order (scanCA). The CA key
// is stored as a legacy plaintext secret, which decryptKeyMaterial passes through.
func cv2CertCARows() *sqlmock.Rows {
	cols := []string{
		"id", "name", "agent_id",
		"ca_cert", "ca_key_encrypted", "ca_serial",
		"key_size", "digest", "days_valid",
		"country", "state", "locality", "organization", "organizational_unit", "common_name", "email",
		"crl", "crl_updated_at", "crl_next_update",
		"created_at", "updated_at",
		"interface_count", "client_count", "certificates_issued", "certificates_revoked",
	}
	now := time.Now()
	return sqlmock.NewRows(cols).AddRow(
		1, "ca-1", cv2CertAgentID, "CA-CERT-PEM", "CA-KEY-PEM-PLAINTEXT", 1,
		4096, "sha256", 3650,
		"AT", "W", "V", "Privycs", "VPN", "ca.local", "ca@local",
		nil, nil, nil, now, now,
		1, 0, 0, 0,
	)
}

// cv2CertExpectProvisionUpTo queues the queries provisionConnectOpenVPN runs
// before the agent is asked for the certificate.
func cv2CertExpectProvisionUpTo(mock sqlmock.Sqlmock, tlsMode string, withCA bool) {
	mock.ExpectQuery(`SELECT id, COALESCE\(listen_port, 1194\), COALESCE\(protocol, 'udp'\)\s+FROM openvpn_interfaces`).
		WithArgs(cv2CertAgentID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "listen_port", "protocol"}).AddRow(5, 1194, "udp"))
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(5).
		WillReturnRows(cv2CertIfaceRows(tlsMode))
	mock.ExpectQuery(`INSERT INTO openvpn_clients`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(cv2CertClientID))
	// Create() re-reads the row it just inserted (openvpnClientFullRow /
	// openvpnClientCols are the shared helpers from
	// openvpn_clients_repository_create_test.go).
	mock.ExpectQuery(`FROM openvpn_clients oc`).
		WithArgs(cv2CertClientID).
		WillReturnRows(openvpnClientFullRow(cv2CertClientID))
	mock.ExpectExec(`UPDATE openvpn_clients SET connect_peer_id`).
		WithArgs(99, cv2CertClientID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// The CA is only loaded once the agent is known to be connected: a
	// disconnected agent short-circuits before the CA key is ever decrypted.
	if withCA {
		mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
			WithArgs(1).
			WillReturnRows(cv2CertCARows())
	}
}

// cv2CertConnectAgent attaches a WebSocket-backed agent that answers the ONE
// certificate command with the supplied reply, and hands the received command
// back on a channel so the test can assert on the real payload. Mirrors the
// gateway's own response routing: the reply is pushed into the response channel
// sendCommandWithTimeout registered for the RequestID.
func cv2CertConnectAgent(t *testing.T, gw *Gateway, reply map[string]interface{}) chan map[string]interface{} {
	t.Helper()
	received := make(chan map[string]interface{}, 1)
	upgrader := websocket.Upgrader{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serverConn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = serverConn.Close() }()

		var msg map[string]interface{}
		if err := serverConn.ReadJSON(&msg); err != nil {
			return
		}
		received <- msg

		requestID, _ := msg["request_id"].(string)
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			gw.pendingCommandsMutex.Lock()
			ch, ok := gw.pendingCommands[requestID]
			gw.pendingCommandsMutex.Unlock()
			if ok {
				ch <- &GatewayMessage{Type: "command_response", RequestID: requestID, Data: reply}
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Errorf("no pending command registered for request_id %q", requestID)
	}))
	t.Cleanup(srv.Close)

	clientConn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial fake agent: %v", err)
	}
	t.Cleanup(func() { _ = clientConn.Close() })

	gw.agents[cv2CertAgentID] = &AgentConnection{ID: cv2CertAgentID, Conn: clientConn}
	return received
}

// ---------------------------------------------------------------------------
// A. The command that is sent must be one the agent can actually execute.
// ---------------------------------------------------------------------------

// The gateway must ask for "openvpn_create_client" and hand over the interface
// NAME plus the CA cert/key (decrypted gateway-side). The old
// "openvpn_client_sync" payload ({interface_id, client_id, client_name, action})
// could never have produced a certificate on any agent.
func TestConnectV2OVPNCert_SendsOpenVPNCreateClientWithCAMaterial(t *testing.T) {
	g, mock := cv2CertGateway(t)
	cv2CertExpectProvisionUpTo(mock, "tls-crypt", true)
	// Cert generation fails, so the client row is removed again.
	mock.ExpectExec(`DELETE FROM openvpn_clients`).
		WithArgs(cv2CertClientID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	received := cv2CertConnectAgent(t, g, map[string]interface{}{
		"success": false,
		"error":   "openssl not available",
	})

	_, err := g.provisionConnectOpenVPN(context.Background(), testConnectDevice(cv2CertAgentID, "connect-laptop"))
	if err == nil {
		t.Fatal("provisioning must fail when the agent could not issue the certificate")
	}

	var msg map[string]interface{}
	select {
	case msg = <-received:
	case <-time.After(5 * time.Second):
		t.Fatal("agent never received a command")
	}

	if msg["type"] != "openvpn_create_client" {
		t.Fatalf("gateway must send openvpn_create_client (the command the agent implements), got %q", msg["type"])
	}
	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("command carried no data: %v", msg)
	}
	if data["interface_name"] != cv2CertIfaceName {
		t.Errorf("interface_name must be resolved from the interface id, got %v", data["interface_name"])
	}
	if data["ca_cert"] != "CA-CERT-PEM" {
		t.Errorf("ca_cert must be shipped to the agent, got %v", data["ca_cert"])
	}
	if data["ca_key"] != "CA-KEY-PEM-PLAINTEXT" {
		t.Errorf("ca_key must be decrypted gateway-side and shipped to the agent, got %v", data["ca_key"])
	}
	if data["client_name"] != "connect-laptop" {
		t.Errorf("client_name must be the enrolled peer name, got %v", data["client_name"])
	}
	if data["days_valid"] == nil || data["tls_mode"] != "tls-crypt" {
		t.Errorf("days_valid/tls_mode must be present, got days_valid=%v tls_mode=%v", data["days_valid"], data["tls_mode"])
	}
}

// ---------------------------------------------------------------------------
// B. No certificate -> no success. The three ways issuance can fail.
// ---------------------------------------------------------------------------

// The agent rejects the command: provisioning must fail, hand back NO config,
// and delete the certificate-less client row. Before the fix this logged a
// Warning and returned a config whose .ovpn had no certificate in it.
func TestConnectV2OVPNCert_AgentRejects_FailsAndRemovesClient(t *testing.T) {
	g, mock := cv2CertGateway(t)
	cv2CertExpectProvisionUpTo(mock, "tls-crypt", true)
	mock.ExpectExec(`DELETE FROM openvpn_clients`).
		WithArgs(cv2CertClientID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	cv2CertConnectAgent(t, g, map[string]interface{}{
		"success": false,
		"error":   "Unknown command: openvpn_client_sync",
	})

	cfg, err := g.provisionConnectOpenVPN(context.Background(), testConnectDevice(cv2CertAgentID, "connect-laptop"))
	if err == nil {
		t.Fatal("a rejected certificate request must fail the provisioning, not be swallowed")
	}
	if cfg != nil {
		t.Fatalf("no OpenVPN config may be handed out without a certificate, got %+v", cfg)
	}
	if !strings.Contains(err.Error(), "certificate generation failed") {
		t.Errorf("the error must name the real cause, got %q", err.Error())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the certificate-less client row must be removed again: %v", err)
	}
}

// The agent claims success but returns no PEMs: still no certificate, still a
// failure. A silently-empty cert is exactly how the old code shipped an
// unusable .ovpn.
func TestConnectV2OVPNCert_EmptyCertificate_FailsAndRemovesClient(t *testing.T) {
	g, mock := cv2CertGateway(t)
	cv2CertExpectProvisionUpTo(mock, "tls-crypt", true)
	mock.ExpectExec(`DELETE FROM openvpn_clients`).
		WithArgs(cv2CertClientID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	cv2CertConnectAgent(t, g, map[string]interface{}{
		"success": true,
		"result": map[string]interface{}{
			"certificate_pem": "",
			"private_key_pem": "",
		},
	})

	cfg, err := g.provisionConnectOpenVPN(context.Background(), testConnectDevice(cv2CertAgentID, "connect-laptop"))
	if err == nil || cfg != nil {
		t.Fatalf("an empty certificate must fail provisioning, got cfg=%+v err=%v", cfg, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the certificate-less client row must be removed again: %v", err)
	}
}

// The agent is not connected at all: there is no path to a certificate, so
// enrollment cannot claim to have provisioned an OpenVPN client.
func TestConnectV2OVPNCert_AgentNotConnected_FailsAndRemovesClient(t *testing.T) {
	g, mock := cv2CertGateway(t)
	cv2CertExpectProvisionUpTo(mock, "tls-crypt", false)
	mock.ExpectExec(`DELETE FROM openvpn_clients`).
		WithArgs(cv2CertClientID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// No agent registered on the gateway.

	cfg, err := g.provisionConnectOpenVPN(context.Background(), testConnectDevice(cv2CertAgentID, "connect-laptop"))
	if err == nil || cfg != nil {
		t.Fatalf("a disconnected agent must fail provisioning, got cfg=%+v err=%v", cfg, err)
	}
	if !strings.Contains(err.Error(), "not connected") {
		t.Errorf("the error must name the real cause, got %q", err.Error())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the certificate-less client row must be removed again: %v", err)
	}
}

// ---------------------------------------------------------------------------
// C. The enrollment ENDPOINT itself must fail. This is the whole point: the
//    old code logged "cert generation pending" and answered 201 with a .ovpn
//    that had no certificate in it.
// ---------------------------------------------------------------------------

// cv2CertMultiCommandAgent answers every command the enrollment handler sends.
// Replies are keyed by command name (data.command for SendCommandAndWait) or by
// message type (a direct GatewayMessage, e.g. openvpn_create_client); anything
// not in the map is acknowledged as a plain success.
func cv2CertMultiCommandAgent(t *testing.T, gw *Gateway, replies map[string]map[string]interface{}) {
	t.Helper()
	upgrader := websocket.Upgrader{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serverConn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = serverConn.Close() }()

		for {
			var msg map[string]interface{}
			if err := serverConn.ReadJSON(&msg); err != nil {
				return // gateway/test finished
			}

			key, _ := msg["type"].(string)
			if data, ok := msg["data"].(map[string]interface{}); ok {
				if cmd, ok := data["command"].(string); ok && cmd != "" {
					key = cmd
				}
			}
			reply, ok := replies[key]
			if !ok {
				reply = map[string]interface{}{"success": true, "result": map[string]interface{}{}}
			}

			requestID, _ := msg["request_id"].(string)
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				gw.pendingCommandsMutex.Lock()
				ch, ok := gw.pendingCommands[requestID]
				gw.pendingCommandsMutex.Unlock()
				if ok {
					ch <- &GatewayMessage{Type: "command_response", RequestID: requestID, Data: reply}
					break
				}
				time.Sleep(5 * time.Millisecond)
			}
		}
	}))
	t.Cleanup(srv.Close)

	clientConn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial fake agent: %v", err)
	}
	t.Cleanup(func() { _ = clientConn.Close() })

	gw.agents[cv2CertAgentID] = &AgentConnection{ID: cv2CertAgentID, Conn: clientConn}
}

// END-TO-END: a valid enrollment token, a healthy WireGuard provisioning, and
// an agent that CANNOT issue the OpenVPN certificate.
//
// Before the fix: 201 Created, "success": true, and a config_file that no
// OpenVPN client could ever use.
// After the fix: the enrollment fails, and it says why.
func TestConnectV2OVPNCert_EnrollmentFailsWhenCertGenerationFails(t *testing.T) {
	g, mock := cv2CertGateway(t)
	mock.MatchExpectationsInOrder(false)

	// --- token consume (valid, unexpired, not revoked, under max_uses)
	future := time.Now().Add(time.Hour)
	mock.ExpectBegin()
	mock.ExpectQuery(`FROM connect_enrollment_tokens t.*`+connectTokenMatchRe+`\s+FOR UPDATE OF t`).
		WithArgs(hashEnrollmentToken("good-token"), "good-token").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "label", "interface_id", "interface_name", "peer_type",
			"tunnel_type", "server_networks", "dns_override",
			"expires_at", "max_uses", "use_count", "is_revoked",
			"router_mode", "advertised_routes", "router_nat", "user_id",
		}).AddRow(
			11, "laptop", 7, "wg0", "device",
			"full", nil, nil,
			future, 5, 0, false,
			false, nil, false, "",
		))
	mock.ExpectExec(`UPDATE connect_enrollment_tokens SET use_count = use_count \+ 1`).
		WithArgs(11).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	// --- WireGuard interface + protocol detection (openvpn present, ipsec not)
	mock.ExpectQuery(`FROM wireguard_interfaces\s+WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "interface_name", "address", "listen_port", "public_key"}).
			AddRow(cv2CertAgentID, "wg0", "10.8.0.1/24", 51820, "SERVER-PUB"))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WithArgs(cv2CertAgentID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WithArgs(cv2CertAgentID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	for i := 0; i < 2; i++ { // the WireGuard endpoint, then the protocols that need one
		mock.ExpectQuery(`COALESCE\(public_fqdn, ''\)`).
			WillReturnRows(sqlmock.NewRows([]string{"fqdn", "ipv4"}).AddRow("vpn.example.org", ""))
	}

	// --- WireGuard peer provisioning succeeds end to end
	mock.ExpectQuery(`SELECT allowed_ips FROM wireguard_peers`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"allowed_ips"}))
	mock.ExpectQuery(`FROM agent_port_forwards`).
		WillReturnRows(sqlmock.NewRows([]string{"host"}))
	mock.ExpectQuery(`SELECT EXISTS`).
		WillReturnRows(sqlmock.NewRows([]string{"taken"}).AddRow(false))
	mock.ExpectQuery(`INSERT INTO wireguard_peers`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))
	mock.ExpectExec(`UPDATE wireguard_peers`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT COALESCE\(obfuscation_enabled, false\) FROM wireguard_interfaces`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"obfuscation_enabled"}).AddRow(false))
	mock.ExpectExec(`INSERT INTO connect_client_credentials`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT p.private_key_encrypted`).
		WithArgs(99).
		WillReturnRows(sqlmock.NewRows([]string{"key", "psk", "ips", "pub", "port", "networks", "address"}).
			AddRow("PRIV", "", "10.8.0.2/32", "SERVER-PUB", 51820, "", "10.8.0.1/24"))
	mock.ExpectQuery(`SELECT t.tunnel_type`).
		WithArgs(99).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`network_type = 'excluded'`).
		WillReturnRows(sqlmock.NewRows([]string{"network"}))

	// --- OpenVPN provisioning: everything is in place, only the certificate
	//     cannot be issued.
	cv2CertExpectProvisionUpTo(mock, "tls-crypt", true)
	mock.ExpectExec(`DELETE FROM openvpn_clients`).
		WithArgs(cv2CertClientID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	cv2CertMultiCommandAgent(t, g, map[string]map[string]interface{}{
		// The agent cannot issue the certificate (no CA on disk, openssl
		// missing, whatever -- the reason does not matter, only that it failed).
		"openvpn_create_client": {
			"success": false,
			"error":   "failed to generate client certificate",
		},
	})

	body := `{"token":"good-token","hostname":"laptop","os":"linux","arch":"amd64"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2", strings.NewReader(body))
	w := httptest.NewRecorder()

	g.HandleConnectEnrollV2(w, req)

	if w.Code == http.StatusCreated || w.Code == http.StatusOK {
		t.Fatalf("enrollment reported SUCCESS (%d) although no OpenVPN certificate was generated -- body=%s",
			w.Code, w.Body.String())
	}
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "config_file") {
		t.Errorf("a certificate-less .ovpn must never be handed out: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "certificate") {
		t.Errorf("the failure must tell the caller what went wrong, got: %s", w.Body.String())
	}
}

// A tls-crypt-v2 interface additionally needs the per-client control-channel
// key. Without it the .ovpn cannot complete the handshake, so a missing key is
// a failed enrollment, not a warning.
func TestConnectV2OVPNCert_TLSCryptV2WithoutClientKey_Fails(t *testing.T) {
	g, mock := cv2CertGateway(t)
	cv2CertExpectProvisionUpTo(mock, "tls-crypt-v2", true)
	mock.ExpectExec(`UPDATE openvpn_clients`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM openvpn_clients`).
		WithArgs(cv2CertClientID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	cv2CertConnectAgent(t, g, map[string]interface{}{
		"success": true,
		"result": map[string]interface{}{
			"certificate_pem": "-----BEGIN CERTIFICATE-----\nX\n-----END CERTIFICATE-----",
			"private_key_pem": "-----BEGIN PRIVATE KEY-----\nX\n-----END PRIVATE KEY-----",
			"serial_number":   "01",
			"fingerprint":     "ab",
			"issued_at":       float64(time.Now().Unix()),
			"expires_at":      float64(time.Now().Add(24 * time.Hour).Unix()),
			// tls_crypt_v2_client_key deliberately absent
		},
	})

	cfg, err := g.provisionConnectOpenVPN(context.Background(), testConnectDevice(cv2CertAgentID, "connect-laptop"))
	if err == nil || cfg != nil {
		t.Fatalf("a tls-crypt-v2 client without its per-client key must fail, got cfg=%+v err=%v", cfg, err)
	}
	if !strings.Contains(err.Error(), "tls-crypt-v2") {
		t.Errorf("the error must name the real cause, got %q", err.Error())
	}
}

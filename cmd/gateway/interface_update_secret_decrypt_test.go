package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// Interface secrets (private key, peer PSKs) are agent-key envelopes. The
// interface update handler used to open them with the master key only; when
// that failed it deployed the config WITHOUT the private key and WITHOUT any
// PresharedKey, which took a production shield interface down for every
// client. These tests pin: agent-key envelopes are opened, and a secret that
// no key opens stops the update instead of deploying a keyless config.

const agentKeyRowsQuery = "SELECT encryption_key_encrypted FROM agent_encryption_keys"

// GUARANTEE: an agent-key envelope is opened (master key fails, agent key works).
func TestDecryptSecretStrict_OpensAgentKeyEnvelope(t *testing.T) {
	km, mock := newMockKeyManager(t)
	agentKey := randomHexAgentKey(t)
	payload := gcmEncryptWithHexKey(t, agentKey, "psk-value")
	mock.ExpectQuery(regexp.QuoteMeta(agentKeyRowsQuery)).
		WithArgs("agent-a").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(encryptAgentKeyForRow(t, km, agentKey)))

	got, err := km.decryptSecretStrict("agent-a", payload)
	if err != nil || got != "psk-value" {
		t.Fatalf("want psk-value, got %q err=%v", got, err)
	}
}

// GUARANTEE: a secret no key opens is an error, never an empty string or the
// ciphertext passed through.
func TestDecryptSecretStrict_UnopenableIsError(t *testing.T) {
	km, mock := newMockKeyManager(t)
	payload := gcmEncryptWithHexKey(t, randomHexAgentKey(t), "psk-value")
	mock.ExpectQuery(regexp.QuoteMeta(agentKeyRowsQuery)).
		WithArgs("agent-a").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(encryptAgentKeyForRow(t, km, randomHexAgentKey(t))))

	if got, err := km.decryptSecretStrict("agent-a", payload); err == nil {
		t.Fatalf("want error, got %q", got)
	}
}

func peerRowsWithPSK(psk string) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"public_key", "allowed_ips", "endpoint", "preshared_key_encrypted", "persistent_keepalive"}).
		AddRow("cGVlci1wdWJsaWMta2V5LWZvci10ZXN0cy0wMDAwMDA9", "10.0.0.2/32", "", psk, 25)
}

// GUARANTEE: peer blocks carry the PSK from an agent-key envelope.
func TestBuildPeerConfigs_AgentKeyPSKIsWritten(t *testing.T) {
	km, kmMock := newMockKeyManager(t)
	agentKey := randomHexAgentKey(t)
	g, mock := gw2IfGateway(t)
	g.agentKeyManager = km

	mock.ExpectQuery(`FROM wireguard_peers p\s+WHERE interface_id`).
		WillReturnRows(peerRowsWithPSK(gcmEncryptWithHexKey(t, agentKey, "the-psk")))
	kmMock.ExpectQuery(regexp.QuoteMeta(agentKeyRowsQuery)).
		WithArgs("agent-a").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(encryptAgentKeyForRow(t, km, agentKey)))

	out, err := g.buildPeerConfigsForInterface(t.Context(), "7", "agent-a")
	if err != nil {
		t.Fatalf("buildPeerConfigsForInterface: %v", err)
	}
	if !strings.Contains(out, "PresharedKey = the-psk\n") {
		t.Errorf("PSK missing from peer block:\n%s", out)
	}
}

// GUARANTEE: a PSK no key opens fails the build instead of silently dropping it.
func TestBuildPeerConfigs_UnopenablePSKFails(t *testing.T) {
	km, kmMock := newMockKeyManager(t)
	g, mock := gw2IfGateway(t)
	g.agentKeyManager = km

	mock.ExpectQuery(`FROM wireguard_peers p\s+WHERE interface_id`).
		WillReturnRows(peerRowsWithPSK(gcmEncryptWithHexKey(t, randomHexAgentKey(t), "the-psk")))
	kmMock.ExpectQuery(regexp.QuoteMeta(agentKeyRowsQuery)).
		WithArgs("agent-a").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}))

	if _, err := g.buildPeerConfigsForInterface(t.Context(), "7", "agent-a"); err == nil {
		t.Fatal("want error for a PSK that no key opens")
	}
}

// GUARANTEE: an interface private key no key opens stops the update with 500
// before anything is sent to the agent.
func TestHandleUpdateInterface_UnopenablePrivateKeyNotDeployed(t *testing.T) {
	km, kmMock := newMockKeyManager(t)
	g, mock := gw2IfGateway(t)
	g.agentKeyManager = km

	mock.ExpectQuery(`interface_twins WHERE protocol`).
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	mock.ExpectQuery(`COALESCE\(listen_port`).WillReturnRows(sqlmock.NewRows([]string{
		"agent_id", "interface_name", "private_key_encrypted",
		"listen_port", "mtu", "fw_mark",
		"address", "dns", "description",
		"autostart",
		"pre_up", "post_up", "pre_down", "post_down",
		"interface_role", "interface_mode",
		"overlay_provider_interface_id", "overlay_routing_policy", "routing_table",
	}).AddRow(
		"agent-a", "wgShieldT", gcmEncryptWithHexKey(t, randomHexAgentKey(t), "priv"),
		51820, 1420, 0,
		"10.9.0.1/24", "", "",
		false,
		"", "", "", "",
		"overlay_clients", "server",
		nil, "", "auto",
	))
	kmMock.ExpectQuery(regexp.QuoteMeta(agentKeyRowsQuery)).
		WithArgs("agent-a").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/1", bytes.NewBufferString(`{"mtu":1280}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "not deployed") {
		t.Errorf("expected not-deployed message: %s", w.Body.String())
	}
}

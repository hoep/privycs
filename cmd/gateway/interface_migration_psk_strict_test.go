package main

import (
	"regexp"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// GUARANTEE: the clone/twin deploy path refuses to deploy when a peer PSK
// cannot be opened. It used to drop the PSK silently, which leaves that
// peer unable to complete a handshake after the redeploy.
func TestDeployWireguardToAgent_UnopenablePSKFails(t *testing.T) {
	km, kmMock := newMockKeyManager(t)
	g, mock := gw2IfGateway(t)
	g.agentKeyManager = km
	g.agents = map[string]*AgentConnection{"c1": {ID: "agent-a"}}

	agentKey := randomHexAgentKey(t)
	agentKeyRow := encryptAgentKeyForRow(t, km, agentKey)
	privEnc := gcmEncryptWithHexKey(t, agentKey, "cHJpdmF0ZS1rZXktZm9yLXRlc3RzLTAwMDAwMDAwMDA9")
	pskEnc := gcmEncryptWithHexKey(t, randomHexAgentKey(t), "psk")

	mock.ExpectQuery(`SELECT interface_name, COALESCE\(address`).WillReturnRows(sqlmock.NewRows([]string{
		"interface_name", "address", "private_key_encrypted", "public_key", "dns", "listen_port", "mtu",
		"autostart", "obfuscation_enabled", "post_up", "post_down", "pre_down",
	}).AddRow("wgT", "10.9.0.1/24", privEnc, "pub", "", 51820, 1280, false, false, nil, nil, nil))
	keyRows := regexp.QuoteMeta("SELECT encryption_key_encrypted FROM agent_encryption_keys")
	kmMock.ExpectQuery(keyRows).WithArgs("agent-a").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(agentKeyRow))
	mock.ExpectQuery(`COALESCE\(interface_role, 'server'\)`).
		WillReturnRows(sqlmock.NewRows([]string{"interface_role"}).AddRow("overlay_clients"))
	mock.ExpectQuery(`FROM wireguard_peers WHERE interface_id`).WillReturnRows(sqlmock.NewRows([]string{
		"public_key", "peer_name", "preshared_key_encrypted", "endpoint", "allowed_ips", "persistent_keepalive",
	}).AddRow("peerpub", "phone", pskEnc, "", "10.9.0.2/32", 25))
	kmMock.ExpectQuery(keyRows).WithArgs("agent-a").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(agentKeyRow))
	kmMock.ExpectQuery(keyRows).WithArgs("agent-a").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(agentKeyRow))

	ms := &MigrationService{gateway: g}
	err := ms.DeployWireguardToAgent(t.Context(), g.dbManager.GetDB(), "agent-a", "agent-a", 7)
	if err == nil || !strings.Contains(err.Error(), "preshared key") {
		t.Fatalf("want preshared key error, got %v", err)
	}
}

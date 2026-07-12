package main

// Tests for the early error branches of the OpenVPN and IPSec peer
// clone/move processors (peer_clone_move_openvpn.go /
// peer_clone_move_ipsec.go) plus their loadXxx row helpers.
//
// Only the branches that return BEFORE any agent WebSocket round-trip are
// covered (load failure, duplicate-name conflict, missing source cert),
// since the agent-deploy happy path needs a live AgentConnection. All DB
// access is via sqlmock.

import (
	"context"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openvpnCloneCols mirrors LoadOpenVPNClientForCloneRow's 16-column SELECT.
func ovClientRow(name, certPEM string) *sqlmock.Rows {
	cols := []string{
		"id", "client_name", "interface_id", "interface_name", "agent_id",
		"certificate_cn", "certificate_serial", "certificate_pem", "private_key_encrypted",
		"assigned_ip", "assigned_ip_ipv6", "push_routes", "iroute", "ccd_config",
		"user_id", "interface_role",
	}
	return sqlmock.NewRows(cols).AddRow(
		1, name, 10, "ovpn0", "agent-src",
		"cn", "serial", certPEM, "",
		"10.8.0.2", "", "", "", "",
		nil, "server",
	)
}

const ovLoadRe = `FROM openvpn_clients c\s+JOIN openvpn_interfaces i`
const ovCountRe = `SELECT COUNT\(\*\) FROM openvpn_clients WHERE interface_id = \$1 AND client_name = \$2`

// ---------------------------------------------------------------------------
// loadOpenVPNClient
// ---------------------------------------------------------------------------

func TestLoadOpenVPNClient_Success(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(ovLoadRe).WithArgs(1).WillReturnRows(ovClientRow("clientA", "PEM"))

	g := &Gateway{}
	src, err := g.loadOpenVPNClient(context.Background(), db, 1)
	require.NoError(t, err)
	assert.Equal(t, "clientA", src.ClientName)
	assert.Equal(t, "agent-src", src.AgentID)
}

// ---------------------------------------------------------------------------
// processOneOpenVPNClient -- pre-agent error branches
// ---------------------------------------------------------------------------

func TestProcessOneOpenVPNClient_LoadFails(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(ovLoadRe).WithArgs(99).WillReturnError(errors.New("no such row"))

	g := &Gateway{}
	res := g.processOneOpenVPNClient(context.Background(), db, 99,
		&targetInterfaceInfo{ID: 20, InterfaceName: "ovpn1", AgentID: "agent-dst"}, "clone")
	assert.Equal(t, "error", res.Status)
	assert.Contains(t, res.Error, "load client")
}

// CONTRACT PIN: a client name already present on the target interface is a
// hard conflict -- the clone is refused before any agent deploy.
func TestProcessOneOpenVPNClient_DuplicateName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(ovLoadRe).WithArgs(1).WillReturnRows(ovClientRow("dupClient", "PEM"))
	mock.ExpectQuery(ovCountRe).WithArgs(20, "dupClient").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	g := &Gateway{}
	res := g.processOneOpenVPNClient(context.Background(), db, 1,
		&targetInterfaceInfo{ID: 20, InterfaceName: "ovpn1", AgentID: "agent-dst"}, "clone")
	assert.Equal(t, "error", res.Status)
	assert.Contains(t, res.Error, "already exists")
}

// CONTRACT PIN: an OpenVPN client with no certificate cannot be mirrored
// (cert parity is the whole point), so the clone is refused.
func TestProcessOneOpenVPNClient_NoCertificate(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(ovLoadRe).WithArgs(1).WillReturnRows(ovClientRow("noCert", "")) // empty cert PEM
	mock.ExpectQuery(ovCountRe).WithArgs(20, "noCert").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	g := &Gateway{}
	res := g.processOneOpenVPNClient(context.Background(), db, 1,
		&targetInterfaceInfo{ID: 20, InterfaceName: "ovpn1", AgentID: "agent-dst"}, "clone")
	assert.Equal(t, "error", res.Status)
	assert.Contains(t, res.Error, "no certificate")
}

// ---------------------------------------------------------------------------
// IPSec: loadIPSecConnection + duplicate-name branch
// ---------------------------------------------------------------------------

func ipsecConnRow(name string) *sqlmock.Rows {
	cols := []string{
		"id", "connection_name", "interface_id", "interface_name", "agent_id",
		"remote_id", "remote_id_type", "remote_address", "remote_port",
		"local_ts", "remote_ts", "connection_type",
		"start_action", "close_action", "dpd_action",
		"auth_method", "remote_cert_id", "psk_encrypted", "eap_identity", "eap_password_encrypted",
		"virtual_ip", "virtual_ip_ipv6", "request_virtual_ip",
		"user_id", "peer_networks", "server_networks", "device_type", "interface_role",
	}
	return sqlmock.NewRows(cols).AddRow(
		1, name, 10, "ipsec0", "agent-src",
		"remote@id", "keyid", "1.2.3.4", 500,
		"", "", "tunnel",
		"none", "none", "clear",
		"psk", 0, "", "", "",
		"10.10.0.2", "", false,
		nil, "", "", "mobile", "server",
	)
}

const ipsecLoadRe = `FROM ipsec_connections c\s+JOIN ipsec_interfaces i`
const ipsecCountRe = `SELECT COUNT\(\*\) FROM ipsec_connections WHERE interface_id = \$1 AND connection_name = \$2`

func TestLoadIPSecConnection_Success(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(ipsecLoadRe).WithArgs(1).WillReturnRows(ipsecConnRow("connA"))

	g := &Gateway{}
	src, err := g.loadIPSecConnection(context.Background(), db, 1)
	require.NoError(t, err)
	assert.Equal(t, "connA", src.ConnectionName)
	assert.Equal(t, 500, src.RemotePort)
}

func TestProcessOneIPSecConnection_LoadFails(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(ipsecLoadRe).WithArgs(77).WillReturnError(errors.New("missing"))

	g := &Gateway{}
	res := g.processOneIPSecConnection(context.Background(), db, 77,
		&targetInterfaceInfo{ID: 30, InterfaceName: "ipsec1", AgentID: "agent-dst"}, "clone")
	assert.Equal(t, "error", res.Status)
	assert.Contains(t, res.Error, "load connection")
}

// CONTRACT PIN: duplicate connection name on the target interface aborts
// before the agent ipsec_add_connection round-trip.
func TestProcessOneIPSecConnection_DuplicateName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(ipsecLoadRe).WithArgs(1).WillReturnRows(ipsecConnRow("dupConn"))
	mock.ExpectQuery(ipsecCountRe).WithArgs(30, "dupConn").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	g := &Gateway{}
	res := g.processOneIPSecConnection(context.Background(), db, 1,
		&targetInterfaceInfo{ID: 30, InterfaceName: "ipsec1", AgentID: "agent-dst"}, "clone")
	assert.Equal(t, "error", res.Status)
	assert.Contains(t, res.Error, "already exists")
}

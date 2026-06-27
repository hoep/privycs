package workers

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// affectedClientColumns matches the SELECT order in findClientsOnSpecificExit /
// findClientsOnUnhealthyExits so sqlmock rows scan correctly.
var affectedClientColumns = []string{
	"client_peer_id",
	"client_peer_name",
	"server_interface_id",
	"current_exit_id",
	"current_exit_name",
	"routing_policy",
	"provider_interface_id",
	"exit_protocol",
}

// healthyExitColumns matches the SELECT order in findHealthyWireGuardExit /
// findHealthyOpenVPNExit.
var healthyExitColumns = []string{
	"id",
	"peer_name",
	"latency_ms",
	"exit_country",
	"endpoint",
	"protocol",
}

func newRerouterMock(t *testing.T) (*OverlayExitHealthRerouter, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	r := &OverlayExitHealthRerouter{db: db}
	cleanup := func() {
		_ = db.Close()
	}
	return r, mock, cleanup
}

// TestNewOverlayExitHealthRerouter verifies construction wires every field.
func TestNewOverlayExitHealthRerouter(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	called := false
	cb := func(clientPeerID, newExitPeerID, serverInterfaceID int) { called = true }

	r := NewOverlayExitHealthRerouter(db, cb)

	require.NotNil(t, r)
	assert.Equal(t, db, r.db)
	assert.NotNil(t, r.triggerReroute)
	assert.NotNil(t, r.stopChan)
	assert.NotNil(t, r.doneChan)
	assert.NotNil(t, r.immediateChan)
	assert.Equal(t, 10*time.Second, r.checkInterval)
	assert.Equal(t, 100, cap(r.immediateChan))

	// Callback should be invokable.
	r.triggerReroute(1, 2, 3)
	assert.True(t, called)
}

// TestTriggerImmediateReroute_Enqueues verifies a name lands on the channel.
func TestTriggerImmediateReroute_Enqueues(t *testing.T) {
	r := &OverlayExitHealthRerouter{
		immediateChan: make(chan string, 100),
	}

	r.TriggerImmediateReroute("exit-de-1")

	select {
	case got := <-r.immediateChan:
		assert.Equal(t, "exit-de-1", got)
	default:
		t.Fatal("expected exit name on immediateChan")
	}
}

// TestTriggerImmediateReroute_FullChannel verifies the default branch (drop)
// is taken without blocking when the buffer is full.
func TestTriggerImmediateReroute_FullChannel(t *testing.T) {
	r := &OverlayExitHealthRerouter{
		immediateChan: make(chan string, 1),
	}
	r.immediateChan <- "already-queued"

	// Must not block / panic; second push hits the default branch.
	r.TriggerImmediateReroute("dropped")

	got := <-r.immediateChan
	assert.Equal(t, "already-queued", got)
	assert.Len(t, r.immediateChan, 0)
}

// TestFindClientsOnSpecificExit_Success covers the happy path scan.
func TestFindClientsOnSpecificExit_Success(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	rows := sqlmock.NewRows(affectedClientColumns).
		AddRow(10, "client-a", 5, 20, "exit-a", "geo", 7, "wireguard").
		AddRow(11, "client-b", 5, 21, "exit-a", "manual", 8, "openvpn")

	mock.ExpectQuery("FROM peer_routing_rules").
		WithArgs("exit-a").
		WillReturnRows(rows)

	clients, err := r.findClientsOnSpecificExit(context.Background(), "exit-a")
	require.NoError(t, err)
	require.Len(t, clients, 2)
	assert.Equal(t, 10, clients[0].ClientPeerID)
	assert.Equal(t, "client-a", clients[0].ClientPeerName)
	assert.Equal(t, "wireguard", clients[0].ExitProtocol)
	assert.Equal(t, "openvpn", clients[1].ExitProtocol)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindClientsOnSpecificExit_QueryError covers the query-error branch.
func TestFindClientsOnSpecificExit_QueryError(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	mock.ExpectQuery("FROM peer_routing_rules").
		WithArgs("exit-x").
		WillReturnError(sql.ErrConnDone)

	clients, err := r.findClientsOnSpecificExit(context.Background(), "exit-x")
	assert.Error(t, err)
	assert.Nil(t, clients)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindClientsOnSpecificExit_ScanError covers the per-row scan-error skip.
func TestFindClientsOnSpecificExit_ScanError(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	// "not-an-int" for client_peer_id forces a scan error -> row skipped.
	rows := sqlmock.NewRows(affectedClientColumns).
		AddRow("not-an-int", "client-a", 5, 20, "exit-a", "geo", 7, "wireguard")

	mock.ExpectQuery("FROM peer_routing_rules").
		WithArgs("exit-a").
		WillReturnRows(rows)

	clients, err := r.findClientsOnSpecificExit(context.Background(), "exit-a")
	require.NoError(t, err)
	assert.Len(t, clients, 0)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindClientsOnUnhealthyExits_Success covers the multi-row happy path.
func TestFindClientsOnUnhealthyExits_Success(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	rows := sqlmock.NewRows(affectedClientColumns).
		AddRow(1, "c1", 2, 3, "bad-exit", "manual", 4, "wireguard")

	mock.ExpectQuery("FROM peer_routing_rules").
		WillReturnRows(rows)

	clients, err := r.findClientsOnUnhealthyExits(context.Background())
	require.NoError(t, err)
	require.Len(t, clients, 1)
	assert.Equal(t, "bad-exit", clients[0].CurrentExitName)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindClientsOnUnhealthyExits_Error covers the query-error branch.
func TestFindClientsOnUnhealthyExits_Error(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	mock.ExpectQuery("FROM peer_routing_rules").
		WillReturnError(sql.ErrConnDone)

	clients, err := r.findClientsOnUnhealthyExits(context.Background())
	assert.Error(t, err)
	assert.Nil(t, clients)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindClientsOnUnhealthyExits_ScanError covers the row-skip path.
func TestFindClientsOnUnhealthyExits_ScanError(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	rows := sqlmock.NewRows(affectedClientColumns).
		AddRow("bad", "c1", 2, 3, "exit", "manual", 4, "wireguard")

	mock.ExpectQuery("FROM peer_routing_rules").
		WillReturnRows(rows)

	clients, err := r.findClientsOnUnhealthyExits(context.Background())
	require.NoError(t, err)
	assert.Len(t, clients, 0)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindHealthyExit_DispatchesOpenVPN verifies findHealthyExit routes to the
// OpenVPN search when the client exit protocol is openvpn.
func TestFindHealthyExit_DispatchesOpenVPN(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	client := AffectedClient{
		ClientPeerID:        10,
		ProviderInterfaceID: 5,
		CurrentExitID:       20,
		RoutingPolicy:       "manual",
		ExitProtocol:        "openvpn",
	}

	// Client country lookup.
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(10).
		WillReturnRows(sqlmock.NewRows([]string{"client_country_code"}).AddRow("DE"))

	// Fallback OpenVPN exit query (manual policy -> skips geo branch).
	mock.ExpectQuery("FROM openvpn_overlay_exits").
		WithArgs(5, 20).
		WillReturnRows(sqlmock.NewRows(healthyExitColumns).
			AddRow(99, "ovpn-exit", 12.5, "DE", "host:1194", "openvpn"))

	exit, err := r.findHealthyExit(context.Background(), client)
	require.NoError(t, err)
	require.NotNil(t, exit)
	assert.Equal(t, 99, exit.PeerID)
	assert.Equal(t, "openvpn", exit.Protocol)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindHealthyExit_DispatchesWireGuard verifies findHealthyExit routes to the
// WireGuard search by default.
func TestFindHealthyExit_DispatchesWireGuard(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	client := AffectedClient{
		ClientPeerID:        10,
		ProviderInterfaceID: 5,
		CurrentExitID:       20,
		RoutingPolicy:       "manual",
		ExitProtocol:        "wireguard",
	}

	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(10).
		WillReturnRows(sqlmock.NewRows([]string{"client_country_code"}).AddRow(""))

	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(5, 20).
		WillReturnRows(sqlmock.NewRows(healthyExitColumns).
			AddRow(77, "wg-exit", 8.0, "AT", "1.2.3.4:51820", "wireguard"))

	exit, err := r.findHealthyExit(context.Background(), client)
	require.NoError(t, err)
	require.NotNil(t, exit)
	assert.Equal(t, 77, exit.PeerID)
	assert.Equal(t, "wireguard", exit.Protocol)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindHealthyWireGuardExit_GeoMatch covers the geo_nearest branch returning
// an exit in the client's country.
func TestFindHealthyWireGuardExit_GeoMatch(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	client := AffectedClient{ProviderInterfaceID: 5, CurrentExitID: 20, RoutingPolicy: "geo_nearest"}

	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(5, 20, "DE").
		WillReturnRows(sqlmock.NewRows(healthyExitColumns).
			AddRow(50, "wg-de", 9.0, "DE", "ep:51820", "wireguard"))

	exit, err := r.findHealthyWireGuardExit(context.Background(), client, "DE")
	require.NoError(t, err)
	require.NotNil(t, exit)
	assert.Equal(t, 50, exit.PeerID)
	assert.Equal(t, "DE", exit.CountryCode)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindHealthyWireGuardExit_GeoFallback covers the geo branch returning a
// non-matching country (logs the fallback message), still succeeds.
func TestFindHealthyWireGuardExit_GeoFallback(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	client := AffectedClient{ProviderInterfaceID: 5, CurrentExitID: 20, RoutingPolicy: "geo_nearest"}

	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(5, 20, "DE").
		WillReturnRows(sqlmock.NewRows(healthyExitColumns).
			AddRow(51, "wg-at", 10.0, "AT", "ep:51820", "wireguard"))

	exit, err := r.findHealthyWireGuardExit(context.Background(), client, "DE")
	require.NoError(t, err)
	require.NotNil(t, exit)
	assert.Equal(t, "AT", exit.CountryCode)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindHealthyWireGuardExit_GeoMissThenFallbackQuery covers the geo query
// returning no row, falling through to the latency-ordered fallback query.
func TestFindHealthyWireGuardExit_GeoMissThenFallbackQuery(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	client := AffectedClient{ProviderInterfaceID: 5, CurrentExitID: 20, RoutingPolicy: "geo_nearest"}

	// Geo query returns no rows -> err != nil inside, falls to default query.
	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(5, 20, "DE").
		WillReturnError(sql.ErrNoRows)

	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(5, 20).
		WillReturnRows(sqlmock.NewRows(healthyExitColumns).
			AddRow(60, "wg-fallback", 15.0, "FR", "ep:51820", "wireguard"))

	exit, err := r.findHealthyWireGuardExit(context.Background(), client, "DE")
	require.NoError(t, err)
	require.NotNil(t, exit)
	assert.Equal(t, 60, exit.PeerID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindHealthyWireGuardExit_NoExit covers the fallback returning an error.
func TestFindHealthyWireGuardExit_NoExit(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	client := AffectedClient{ProviderInterfaceID: 5, CurrentExitID: 20, RoutingPolicy: "manual"}

	mock.ExpectQuery("FROM wireguard_peers").
		WithArgs(5, 20).
		WillReturnError(sql.ErrNoRows)

	exit, err := r.findHealthyWireGuardExit(context.Background(), client, "")
	assert.Error(t, err)
	assert.Nil(t, exit)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindHealthyOpenVPNExit_GeoMatch covers the OpenVPN geo branch.
func TestFindHealthyOpenVPNExit_GeoMatch(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	client := AffectedClient{ProviderInterfaceID: 5, CurrentExitID: 20, RoutingPolicy: "geo_nearest"}

	mock.ExpectQuery("FROM openvpn_overlay_exits").
		WithArgs(5, 20, "DE").
		WillReturnRows(sqlmock.NewRows(healthyExitColumns).
			AddRow(80, "ovpn-de", 11.0, "DE", "host:1194", "openvpn"))

	exit, err := r.findHealthyOpenVPNExit(context.Background(), client, "DE")
	require.NoError(t, err)
	require.NotNil(t, exit)
	assert.Equal(t, 80, exit.PeerID)
	assert.Equal(t, "openvpn", exit.Protocol)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindHealthyOpenVPNExit_Fallback covers the OpenVPN latency-ordered
// fallback when the policy is not geo_nearest.
func TestFindHealthyOpenVPNExit_Fallback(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	client := AffectedClient{ProviderInterfaceID: 5, CurrentExitID: 20, RoutingPolicy: "manual"}

	mock.ExpectQuery("FROM openvpn_overlay_exits").
		WithArgs(5, 20).
		WillReturnRows(sqlmock.NewRows(healthyExitColumns).
			AddRow(81, "ovpn-fb", 13.0, "NL", "host:1194", "openvpn"))

	exit, err := r.findHealthyOpenVPNExit(context.Background(), client, "")
	require.NoError(t, err)
	require.NotNil(t, exit)
	assert.Equal(t, 81, exit.PeerID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestFindHealthyOpenVPNExit_NoExit covers the fallback error path.
func TestFindHealthyOpenVPNExit_NoExit(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	client := AffectedClient{ProviderInterfaceID: 5, CurrentExitID: 20, RoutingPolicy: "manual"}

	mock.ExpectQuery("FROM openvpn_overlay_exits").
		WithArgs(5, 20).
		WillReturnError(sql.ErrNoRows)

	exit, err := r.findHealthyOpenVPNExit(context.Background(), client, "")
	assert.Error(t, err)
	assert.Nil(t, exit)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestUpdateRoutingAssignment_WireGuard covers the WireGuard UPDATE branch.
func TestUpdateRoutingAssignment_WireGuard(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	mock.ExpectExec("UPDATE peer_routing_rules").
		WithArgs(99, 10, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := r.updateRoutingAssignment(context.Background(), 10, 99, 5, "wireguard")
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestUpdateRoutingAssignment_OpenVPN covers the OpenVPN UPDATE branch.
func TestUpdateRoutingAssignment_OpenVPN(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	mock.ExpectExec("UPDATE peer_routing_rules").
		WithArgs(88, 11, 6).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := r.updateRoutingAssignment(context.Background(), 11, 88, 6, "openvpn")
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestUpdateRoutingAssignment_Error covers the exec-error return.
func TestUpdateRoutingAssignment_Error(t *testing.T) {
	r, mock, cleanup := newRerouterMock(t)
	defer cleanup()

	mock.ExpectExec("UPDATE peer_routing_rules").
		WithArgs(99, 10, 5).
		WillReturnError(sql.ErrConnDone)

	err := r.updateRoutingAssignment(context.Background(), 10, 99, 5, "wireguard")
	assert.Error(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestAffectedClient_Structure exercises the struct mapper fields.
func TestAffectedClient_Structure(t *testing.T) {
	c := AffectedClient{
		ClientPeerID:        1,
		ClientPeerName:      "n",
		ServerInterfaceID:   2,
		CurrentExitID:       3,
		CurrentExitName:     "e",
		RoutingPolicy:       "geo",
		ProviderInterfaceID: 4,
		ExitProtocol:        "wireguard",
	}
	assert.Equal(t, 1, c.ClientPeerID)
	assert.Equal(t, "n", c.ClientPeerName)
	assert.Equal(t, "wireguard", c.ExitProtocol)
}

// TestHealthyExit_Structure exercises the HealthyExit struct fields.
func TestHealthyExit_Structure(t *testing.T) {
	e := HealthyExit{
		PeerID:      9,
		PeerName:    "exit",
		LatencyMs:   12.5,
		Endpoint:    "h:1",
		CountryCode: "DE",
		Protocol:    "openvpn",
	}
	assert.Equal(t, 9, e.PeerID)
	assert.Equal(t, 12.5, e.LatencyMs)
	assert.Equal(t, "openvpn", e.Protocol)
}

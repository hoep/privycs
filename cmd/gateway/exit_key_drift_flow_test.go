package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// Flow tests for the exit key drift check and the config re-apply it triggers.
// Not parallel: exitKeyDrift and startExitKeyDriftRepair are package-level.

const kdMasterKey = "exit-key-drift-unit-test-master-key"

// kdGateway returns a gateway whose database is db and whose key manager uses a
// SEPARATE empty sqlmock, so the agent-key lookup fails and decryption falls
// back to the master key (the path imported provider keys take).
func kdGateway(t *testing.T, db *sql.DB) *Gateway {
	t.Helper()
	kmDB, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = kmDB.Close() })
	g := p4OverNameManaGateway()
	g.dbManager = &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return kmDB }, kdMasterKey)
	return g
}

func kdEncrypt(t *testing.T, g *Gateway, plain string) string {
	t.Helper()
	enc, err := g.agentKeyManager.EncryptKey(plain)
	if err != nil {
		t.Fatal(err)
	}
	return enc
}

type kdRepairCall struct {
	agentID, peerName   string
	peerID, interfaceID int
}

// kdIsolate gives the test its own checker and records repair launches.
func kdIsolate(t *testing.T) *[]kdRepairCall {
	t.Helper()
	origChecker, origStart := exitKeyDrift, startExitKeyDriftRepair
	t.Cleanup(func() { exitKeyDrift, startExitKeyDriftRepair = origChecker, origStart })
	exitKeyDrift = newExitKeyDriftChecker(time.Hour)
	calls := &[]kdRepairCall{}
	startExitKeyDriftRepair = func(_ *Gateway, agentID, peerName string, peerID, interfaceID int, id string) {
		*calls = append(*calls, kdRepairCall{agentID, peerName, peerID, interfaceID})
		exitKeyDrift.finishRepair(id)
	}
	return calls
}

func kdExpectKeyRow(mock sqlmock.Sqlmock, enc string) {
	mock.ExpectQuery(`FROM wireguard_peers p\s+JOIN wireguard_interfaces i`).
		WithArgs("EX", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_id", "k"}).AddRow(11, 22, enc))
}

func TestCheckExitKeyDrift_NoDriftNoRepair(t *testing.T) {
	calls := kdIsolate(t)
	db, mock, _ := sqlmock.New()
	defer db.Close()
	g := kdGateway(t, db)
	kdExpectKeyRow(mock, kdEncrypt(t, g, kdTestPriv))

	g.checkExitKeyDrift(context.Background(), "agent-1", "EX", kdTestPub, kdTestPub)
	if len(*calls) != 0 {
		t.Errorf("repair started without drift: %+v", *calls)
	}
}

func TestCheckExitKeyDrift_DriftStartsOneRepair(t *testing.T) {
	calls := kdIsolate(t)
	db, mock, _ := sqlmock.New()
	defer db.Close()
	g := kdGateway(t, db)
	enc := kdEncrypt(t, g, kdTestPriv)

	kdExpectKeyRow(mock, enc)
	mock.ExpectExec(`INSERT INTO system_activity_events`).WillReturnResult(sqlmock.NewResult(1, 1))
	g.checkExitKeyDrift(context.Background(), "agent-1", "EX", kdTestPub, kdOtherPub)

	// Second report within the cooldown: detected again, but no second repair.
	kdExpectKeyRow(mock, enc)
	g.checkExitKeyDrift(context.Background(), "agent-1", "EX", kdOtherPub, kdOtherPub)

	if len(*calls) != 1 {
		t.Fatalf("repairs started = %d, want 1", len(*calls))
	}
	if c := (*calls)[0]; c.peerID != 11 || c.interfaceID != 22 || c.peerName != "EX" || c.agentID != "agent-1" {
		t.Errorf("repair call = %+v", c)
	}
}

func TestCheckExitKeyDrift_NoStoredKeyNoRepair(t *testing.T) {
	calls := kdIsolate(t)
	db, mock, _ := sqlmock.New()
	defer db.Close()
	g := kdGateway(t, db)
	kdExpectKeyRow(mock, "")

	g.checkExitKeyDrift(context.Background(), "agent-1", "EX", kdOtherPub, kdOtherPub)
	if len(*calls) != 0 {
		t.Errorf("repair started although the database holds no key: %+v", *calls)
	}
}

func TestCheckExitKeyDrift_UndecryptableKeyNoRepair(t *testing.T) {
	calls := kdIsolate(t)
	db, mock, _ := sqlmock.New()
	defer db.Close()
	g := kdGateway(t, db)
	kdExpectKeyRow(mock, "bm90LWVuY3J5cHRlZA==")

	g.checkExitKeyDrift(context.Background(), "agent-1", "EX", kdOtherPub, kdOtherPub)
	if len(*calls) != 0 {
		t.Errorf("repair started on an undecryptable key: %+v", *calls)
	}
}

func TestCheckExitKeyDrift_LookupErrorNoRepair(t *testing.T) {
	calls := kdIsolate(t)
	db, mock, _ := sqlmock.New()
	defer db.Close()
	g := kdGateway(t, db)
	mock.ExpectQuery(`FROM wireguard_peers p`).WillReturnError(errors.New("boom"))

	g.checkExitKeyDrift(context.Background(), "agent-1", "EX", kdOtherPub, kdOtherPub)
	if len(*calls) != 0 {
		t.Errorf("repair started after a lookup error: %+v", *calls)
	}
}

// ---------------------------------------------------------------------------
// ReapplyWireGuardConfig / renderProviderPeerConfig
// ---------------------------------------------------------------------------

var kdActivationCols = []string{"peer_name", "endpoint", "cc", "priv", "ip", "allowed", "dns", "mtu",
	"pub", "ep2", "psk", "keepalive"}

func TestReapplyWireGuardConfig_QueryError(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	g := kdGateway(t, db)
	mock.ExpectQuery(`FROM wireguard_peers p\s+JOIN wireguard_interfaces i ON p\.interface_id = i\.id`).
		WillReturnError(errors.New("boom"))
	m := NewOverlayNamespaceManager(g.dbManager.GetDB, g)
	if err := m.ReapplyWireGuardConfig(context.Background(), 11, 22); err == nil {
		t.Fatal("expected error")
	}
}

func TestReapplyWireGuardConfig_NoKeyRefused(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	g := kdGateway(t, db)
	mock.ExpectQuery(`FROM wireguard_peers p`).
		WillReturnRows(sqlmock.NewRows(kdActivationCols).
			AddRow("EX", "1.2.3.4:51820", "AT", "", "10.0.0.2/32", nil, nil, nil, kdOtherPub, "1.2.3.4:51820", nil, 25))
	m := NewOverlayNamespaceManager(g.dbManager.GetDB, g)
	err := m.ReapplyWireGuardConfig(context.Background(), 11, 22)
	if err == nil || !strings.Contains(err.Error(), "no stored private key") {
		t.Fatalf("err = %v, want refusal for a missing key", err)
	}
}

func TestReapplyWireGuardConfig_SendsFreshConfig(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	g := kdGateway(t, db)
	enc := kdEncrypt(t, g, kdTestPriv)
	mock.ExpectQuery(`FROM wireguard_peers p`).
		WillReturnRows(sqlmock.NewRows(kdActivationCols).
			AddRow("EX", "1.2.3.4:51820", "AT", enc, "10.0.0.2/32", nil, nil, nil, kdOtherPub, "1.2.3.4:51820", nil, 25))
	mock.ExpectQuery(`SELECT agent_id FROM wireguard_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-1"))
	m := NewOverlayNamespaceManager(g.dbManager.GetDB, g)

	// The agent is not connected, so the final send fails -- proving the key
	// was decrypted and the config rendered up to the start command.
	err := m.ReapplyWireGuardConfig(context.Background(), 11, 22)
	if err == nil || !strings.Contains(err.Error(), "overlay_namespace_start_wireguard") {
		t.Fatalf("err = %v, want failure at the start command", err)
	}
}

func TestRenderProviderPeerConfig(t *testing.T) {
	g := kdGateway(t, nil)
	m := NewOverlayNamespaceManager(func() *sql.DB { return nil }, g)
	ns := func(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }

	conf, err := m.renderProviderPeerConfig("agent-1", "EX", ns(kdEncrypt(t, g, kdTestPriv)), ns("10.0.0.2/32"),
		ns(""), ns(""), sql.NullInt64{}, ns(kdOtherPub), ns("1.2.3.4:51820"), ns("garbage"), sql.NullInt64{Int64: 25, Valid: true})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(conf, "PrivateKey = "+kdTestPriv) {
		t.Error("decrypted private key missing from the config")
	}
	if strings.Contains(conf, "PresharedKey") {
		t.Error("an undecryptable preshared key must be left out")
	}

	if _, err := m.renderProviderPeerConfig("agent-1", "EX", ns("bm90LWVuY3J5cHRlZA=="), ns(""),
		ns(""), ns(""), sql.NullInt64{}, ns(""), ns(""), ns(""), sql.NullInt64{}); err == nil {
		t.Error("undecryptable private key: expected error")
	}
}

func TestRepairExitKeyDrift_FailureReleasesSlotAndLogs(t *testing.T) {
	kdIsolate(t)
	db, mock, _ := sqlmock.New()
	defer db.Close()
	g := kdGateway(t, db)
	mock.ExpectQuery(`FROM wireguard_peers p`).WillReturnError(errors.New("boom"))
	mock.ExpectExec(`INSERT INTO system_activity_events`).WillReturnResult(sqlmock.NewResult(1, 1))

	id := exitKeyDriftID("agent-1", "EX")
	if !exitKeyDrift.tryStartRepair(id) {
		t.Fatal("could not reserve the repair slot")
	}
	g.repairExitKeyDrift("agent-1", "EX", 11, 22, id)

	if exitKeyDrift.inFlight[id] {
		t.Error("in-flight reservation not released after the repair")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("failure event not recorded: %v", err)
	}
}

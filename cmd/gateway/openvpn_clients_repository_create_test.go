package main

// Addendum to openvpn_clients_repository_test.go covering Create + Update
// + the 2 scanners. Same pattern as the openvpn_interfaces create-test
// addendum: build one full-fixture row helper and reuse across the happy
// paths that need the post-Create/Update GetByID scan to succeed.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
)

// 40-column SELECT for openvpnClientSelectQuery -> scanClient.
var openvpnClientCols = []string{
	"id", "interface_id", "client_name", "client_type", "user_id",
	"certificate_cn", "certificate_serial", "certificate_fingerprint",
	"certificate_issued_at", "certificate_expires_at", "certificate_revoked",
	"certificate_revoked_at", "certificate_revoked_reason",
	"certificate_pem", "private_key_encrypted",
	"assigned_ip", "assigned_ip_ipv6",
	"push_routes", "iroute", "push_reset", "ifconfig_push_netmask", "ccd_config",
	"persistent_tunnel",
	"connected_since", "real_address", "virtual_address", "virtual_address_ipv6",
	"bytes_received", "bytes_sent", "is_connected", "last_ref",
	"openvpn_client_id", "openvpn_peer_id",
	"created_at", "updated_at",
	"interface_name", "agent_id", "user_email",
	"pending_deletion", "expires_at",
}

// openvpnClientFullRow returns a single fully-populated row for scanClient.
// Every nullable pointer is non-nil so all unwrap branches fire.
func openvpnClientFullRow(id int) *sqlmock.Rows {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	return sqlmock.NewRows(openvpnClientCols).AddRow(
		id, 1, "alice", "client", "user-1",
		"alice@vpn", "ABC123", "DE:AD:BE:EF",
		now, now.Add(365*24*time.Hour), false,
		nil, nil, // not revoked
		"<cert pem>", "<key encrypted>",
		"10.8.0.5", "fd00::5",
		"{10.0.0.0/24}", "{10.10.0.0/16}", false, "255.255.255.0", "ifconfig-push 10.8.0.5 255.255.255.0",
		true,
		now, "1.2.3.4:51820", "10.8.0.5", "fd00::5",
		int64(1024), int64(2048), true, now,
		1234, 5678,
		now, now,
		"tun0", "agent-1", "alice@example.com",
		false, nil,
	)
}

// ============================================================================
// Create -- happy + pq.Error matrix + GetByIDFails follow-up
// ============================================================================

func TestOpenVPNClientsRepo_Create_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO openvpn_clients.*RETURNING id`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	mock.ExpectQuery(`FROM openvpn_clients oc\s+INNER JOIN openvpn_interfaces.*WHERE oc.id = \$1`).
		WithArgs(42).
		WillReturnRows(openvpnClientFullRow(42))
	req := &CreateOpenVPNClientRequest{
		InterfaceID: 1, ClientName: "alice",
		PersistentTunnel: true,
	}
	got, err := r.Create(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 42 || got.ClientName != "alice" {
		t.Errorf("got = %+v", got)
	}
	// Default ClientType applied when empty.
	if req.ClientType != "client" {
		t.Errorf("default ClientType not applied: %q", req.ClientType)
	}
	// scanClient should have unwrapped pq arrays.
	if len(got.PushRoutes) != 1 || got.PushRoutes[0] != "10.0.0.0/24" {
		t.Errorf("PushRoutes unwrap: %v", got.PushRoutes)
	}
	if len(got.IRoute) != 1 {
		t.Errorf("IRoute unwrap: %v", got.IRoute)
	}
}

func TestOpenVPNClientsRepo_Create_PreservesExplicitClientType(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO openvpn_clients`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectQuery(`FROM openvpn_clients oc`).
		WillReturnRows(openvpnClientFullRow(1))
	req := &CreateOpenVPNClientRequest{ClientName: "x", ClientType: "site"}
	if _, err := r.Create(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if req.ClientType != "site" {
		t.Errorf("explicit ClientType overwritten: %q", req.ClientType)
	}
}

func TestOpenVPNClientsRepo_Create_DuplicateName(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO openvpn_clients`).
		WillReturnError(&pq.Error{Code: "23505"})
	_, err := r.Create(context.Background(), &CreateOpenVPNClientRequest{ClientName: "alice"})
	if err == nil {
		t.Fatal("expected duplicate-name error")
	}
}

func TestOpenVPNClientsRepo_Create_FKViolation(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO openvpn_clients`).
		WillReturnError(&pq.Error{Code: "23503"})
	_, err := r.Create(context.Background(), &CreateOpenVPNClientRequest{ClientName: "x"})
	if err == nil {
		t.Fatal("expected FK error")
	}
}

func TestOpenVPNClientsRepo_Create_CheckConstraint(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO openvpn_clients`).
		WillReturnError(&pq.Error{Code: "23514", Constraint: "client_type_check"})
	_, err := r.Create(context.Background(), &CreateOpenVPNClientRequest{ClientName: "x"})
	if err == nil {
		t.Fatal("expected check-constraint error")
	}
}

func TestOpenVPNClientsRepo_Create_GenericDBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO openvpn_clients`).
		WillReturnError(errors.New("connection lost"))
	_, err := r.Create(context.Background(), &CreateOpenVPNClientRequest{ClientName: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_Create_GetByIDFails(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO openvpn_clients`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))
	mock.ExpectQuery(`FROM openvpn_clients oc`).
		WillReturnError(errors.New("phantom delete"))
	_, err := r.Create(context.Background(), &CreateOpenVPNClientRequest{ClientName: "x"})
	if err == nil {
		t.Fatal("expected GetByID error")
	}
}

// ============================================================================
// Update -- happy + error paths
// ============================================================================

func TestOpenVPNClientsRepo_Update_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients SET\s+client_name`).
		WithArgs("alice2", "client", sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), false, sqlmock.AnyArg(), sqlmock.AnyArg(),
			true, 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`FROM openvpn_clients oc`).
		WithArgs(7).
		WillReturnRows(openvpnClientFullRow(7))
	req := &CreateOpenVPNClientRequest{
		ClientName: "alice2", ClientType: "client", PersistentTunnel: true,
	}
	got, err := r.Update(context.Background(), 7, req)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 7 {
		t.Errorf("ID = %d", got.ID)
	}
}

func TestOpenVPNClientsRepo_Update_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	_, err := r.Update(context.Background(), 99, &CreateOpenVPNClientRequest{ClientName: "x"})
	if err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestOpenVPNClientsRepo_Update_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_clients`).WillReturnError(errors.New("boom"))
	_, err := r.Update(context.Background(), 1, &CreateOpenVPNClientRequest{ClientName: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// scanClient -- error branches via GetByID
// ============================================================================

func TestOpenVPNClientsRepo_GetByID_NotFoundReturnsRawErrNoRows(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	// Empty rows -> scanClient must return RAW sql.ErrNoRows (not wrapped)
	// per the Issue-#6 fix comment in scanClient: callers do err ==
	// sql.ErrNoRows for HTTP 404 mapping.
	mock.ExpectQuery(`FROM openvpn_clients oc.*WHERE oc.id = \$1`).
		WithArgs(99).
		WillReturnRows(sqlmock.NewRows(openvpnClientCols))
	_, err := r.GetByID(context.Background(), 99)
	if err == nil {
		t.Fatal("expected ErrNoRows")
	}
	// Verify it's the unwrapped sentinel -- this is what HandleGetOpenVPNClient
	// pattern-matches to return 404 instead of 500.
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected raw sql.ErrNoRows for HTTP 404 mapping, got: %v", err)
	}
}

func TestOpenVPNClientsRepo_GetByID_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_clients oc`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.GetByID(context.Background(), 1); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// scanClients -- via GetByInterfaceID
// ============================================================================

func TestOpenVPNClientsRepo_GetByInterfaceID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	rows := openvpnClientFullRow(1)
	// Row 2 with many nulls -- exercises scanClients' null-tolerant branches.
	rows.AddRow(
		2, 1, "bob", "client", nil,
		nil, nil, nil,
		nil, nil, false,
		nil, nil,
		nil, nil,
		nil, nil,
		"{}", "{}", false, nil, nil,
		false,
		nil, nil, nil, nil,
		int64(0), int64(0), false, nil,
		nil, nil,
		now, now,
		"tun0", "agent-1", nil,
		false, nil,
	)
	mock.ExpectQuery(`FROM openvpn_clients oc.*WHERE oc.interface_id = \$1 ORDER BY oc.client_name`).
		WithArgs(1).
		WillReturnRows(rows)
	got, err := r.GetByInterfaceID(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].ClientName != "alice" || got[1].ClientName != "bob" {
		t.Errorf("rows = %+v", got)
	}
}

func TestOpenVPNClientsRepo_GetByInterfaceID_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_clients oc`).WillReturnError(errors.New("boom"))
	if _, err := r.GetByInterfaceID(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNClientsRepo_GetByInterfaceID_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNClientsRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_clients oc`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.GetByInterfaceID(context.Background(), 1); err == nil {
		t.Fatal("expected scan error")
	}
}

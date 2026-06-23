package main

// Addendum to openvpn_interfaces_repository_test.go covering Create + Update
// + the 2 unexported scanners (scanInterface / scanInterfaces).
//
// Create and Update both call GetByID(ctx, id) on success, which fires the
// 63-column openvpnInterfaceSelectQuery through scanInterface. To cover
// those scan paths properly we provide a full-fixture row via
// openvpnInterfaceFullRow(); error-path tests don't need the row because
// the INSERT/UPDATE fails first.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
)

// 63-column SELECT used by GetByID -> scanInterface. Must match the order
// in openvpnInterfaceSelectQuery (queries.go) and the Scan in scanInterface
// (repository.go:317-332).
var openvpnInterfaceCols = []string{
	"id", "agent_id", "interface_name", "interface_type", "interface_role", "interface_mode",
	"listen_address", "listen_port", "protocol", "device_type", "topology",
	"server_network", "server_network_ipv6", "push_routes", "push_dns", "push_options",
	"ca_id", "server_cert", "server_key_encrypted", "dh_params",
	"tls_auth_key", "tls_crypt_key", "tls_mode", "tls_crypt_v2_server_key", "crl_verify",
	"auth_type", "auth_user_pass_verify", "auth_user_pass_optional", "username_as_common_name",
	"cipher", "auth_digest", "tls_version_min", "tls_cipher",
	"keepalive_interval", "keepalive_timeout", "max_clients", "duplicate_cn", "client_to_client",
	"compress", "log_file", "log_verbosity", "status_file", "status_interval",
	"management_address", "management_port", "management_password_encrypted",
	"client_connect_script", "client_disconnect_script", "up_script", "down_script", "learn_address_script",
	"tun_mtu", "description",
	"config_file_path", "status", "process_id", "autostart", "systemd_enabled",
	"overlay_provider_interface_id", "overlay_provider_vpn_type", "overlay_routing_policy",
	"created_at", "updated_at",
	"ca_name", "client_count", "connected_clients",
}

// openvpnInterfaceFullRow returns a single-row sqlmock.Rows pre-populated
// with sensible values for every nullable + non-nullable column. Tweaks:
//   - All nullable pointers are non-nil so all unwrap branches fire.
//   - pq.StringArray columns use Postgres array literal "{a,b}" format.
//   - timestamps are deterministic for diffing assertions.
func openvpnInterfaceFullRow(id int) *sqlmock.Rows {
	now := time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)
	return sqlmock.NewRows(openvpnInterfaceCols).AddRow(
		id, "agent-1", "tun0", "server", "server", "server",
		"0.0.0.0", 1194, "udp", "tun", "subnet",
		"10.8.0.0/24", "fd00::/64", "{10.0.0.0/24}", "{1.1.1.1}", "{persist-tun}",
		1, "<cert pem>", "<key encrypted>", "<dh pem>",
		"<tls-auth>", "<tls-crypt>", "tls-crypt-v2", "<tls-crypt-v2-server>", true,
		"certificate", "/etc/openvpn/auth.sh", false, false,
		"AES-256-GCM", "SHA256", "1.2", "TLS_AES_256_GCM_SHA384",
		10, 120, 100, false, true,
		"lz4", "/var/log/openvpn.log", 3, "/var/log/openvpn-status.log", 30,
		"127.0.0.1", 7505, "<mgmt pw>",
		"/etc/openvpn/connect.sh", "/etc/openvpn/disconnect.sh", "/etc/openvpn/up.sh", "/etc/openvpn/down.sh", "/etc/openvpn/learn.sh",
		1420, "test interface",
		"/etc/openvpn/tun0.conf", "active", 12345, true, true,
		7, "wireguard", "lowest_latency",
		now, now,
		"my-ca", 5, 3,
	)
}

// ============================================================================
// Create — happy path (INSERT RETURNING id + follow-up GetByID -> scanInterface)
// ============================================================================

func TestOpenVPNInterfacesRepo_Create_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	// Step 1: INSERT INTO openvpn_interfaces ... RETURNING id
	mock.ExpectQuery(`INSERT INTO openvpn_interfaces.*RETURNING id`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	// Step 2: GetByID follow-up -> scanInterface 63-col scan
	mock.ExpectQuery(`FROM openvpn_interfaces oi\s+LEFT JOIN openvpn_certificate_authorities.*WHERE oi.id = \$1`).
		WithArgs(42).
		WillReturnRows(openvpnInterfaceFullRow(42))

	req := &CreateOpenVPNInterfaceRequest{
		AgentID:       "agent-1",
		InterfaceName: "tun0",
		InterfaceRole: "server",
	}
	got, err := r.Create(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 42 || got.InterfaceName != "tun0" {
		t.Errorf("got = %+v", got)
	}
	// Verify scanInterface unwrapped pq arrays.
	if len(got.PushRoutes) != 1 || got.PushRoutes[0] != "10.0.0.0/24" {
		t.Errorf("PushRoutes unwrap: %v", got.PushRoutes)
	}
	// Verify defaults were applied to the request before INSERT.
	if req.InterfaceType != "server" || req.Cipher != "AES-256-GCM" {
		t.Errorf("applyInterfaceDefaults didn't run: %+v", req)
	}
}

func TestOpenVPNInterfacesRepo_Create_DuplicateName(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	// pq.Error code 23505 -> unique violation -> 'already exists' branch in handleInterfaceError.
	mock.ExpectQuery(`INSERT INTO openvpn_interfaces`).
		WillReturnError(&pq.Error{Code: "23505"})
	req := &CreateOpenVPNInterfaceRequest{AgentID: "agent-1", InterfaceName: "tun0"}
	_, err := r.Create(context.Background(), req)
	if err == nil {
		t.Fatal("expected duplicate-name error")
	}
}

func TestOpenVPNInterfacesRepo_Create_FKViolation(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	// pq.Error code 23503 -> FK violation -> 'referenced CA does not exist' branch.
	mock.ExpectQuery(`INSERT INTO openvpn_interfaces`).
		WillReturnError(&pq.Error{Code: "23503"})
	_, err := r.Create(context.Background(), &CreateOpenVPNInterfaceRequest{InterfaceName: "tun0"})
	if err == nil {
		t.Fatal("expected FK error")
	}
}

func TestOpenVPNInterfacesRepo_Create_CheckConstraint(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	// pq.Error code 23514 -> CHECK constraint -> 'invalid value for constrained field' branch.
	mock.ExpectQuery(`INSERT INTO openvpn_interfaces`).
		WillReturnError(&pq.Error{Code: "23514", Constraint: "openvpn_interfaces_protocol_check"})
	_, err := r.Create(context.Background(), &CreateOpenVPNInterfaceRequest{InterfaceName: "tun0"})
	if err == nil {
		t.Fatal("expected check-constraint error")
	}
}

func TestOpenVPNInterfacesRepo_Create_GenericDBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	// Non-pq error -> falls through to generic 'failed to create' branch.
	mock.ExpectQuery(`INSERT INTO openvpn_interfaces`).
		WillReturnError(errors.New("connection lost"))
	_, err := r.Create(context.Background(), &CreateOpenVPNInterfaceRequest{InterfaceName: "tun0"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNInterfacesRepo_Create_GetByIDFails(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	// INSERT succeeds but GetByID fails (e.g. row deleted between INSERT and SELECT).
	// Production returns the error from GetByID -- caller sees 'not found'.
	mock.ExpectQuery(`INSERT INTO openvpn_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WillReturnError(errors.New("phantom delete"))
	_, err := r.Create(context.Background(), &CreateOpenVPNInterfaceRequest{InterfaceName: "tun0"})
	if err == nil {
		t.Fatal("expected GetByID error")
	}
}

// ============================================================================
// Update — happy + error paths
// ============================================================================

func TestOpenVPNInterfacesRepo_Update_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces SET\s+interface_type`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// Follow-up GetByID
	mock.ExpectQuery(`FROM openvpn_interfaces oi.*WHERE oi.id = \$1`).
		WithArgs(7).
		WillReturnRows(openvpnInterfaceFullRow(7))
	req := &CreateOpenVPNInterfaceRequest{InterfaceName: "tun0"}
	got, err := r.Update(context.Background(), 7, req)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 7 {
		t.Errorf("ID = %d", got.ID)
	}
}

func TestOpenVPNInterfacesRepo_Update_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	_, err := r.Update(context.Background(), 99, &CreateOpenVPNInterfaceRequest{InterfaceName: "x"})
	if err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestOpenVPNInterfacesRepo_Update_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectExec(`UPDATE openvpn_interfaces`).WillReturnError(errors.New("boom"))
	_, err := r.Update(context.Background(), 1, &CreateOpenVPNInterfaceRequest{InterfaceName: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// scanInterface (via GetByID NotFound branch -- ErrNoRows handling)
// ============================================================================

func TestOpenVPNInterfacesRepo_GetByID_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	// Empty rows -> sql.ErrNoRows on QueryRowContext.Scan -> 'not found' branch.
	mock.ExpectQuery(`FROM openvpn_interfaces oi.*WHERE oi.id = \$1`).
		WithArgs(99).
		WillReturnRows(sqlmock.NewRows(openvpnInterfaceCols))
	_, err := r.GetByID(context.Background(), 99)
	if err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestOpenVPNInterfacesRepo_GetByID_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	// 1-col row -> scan failure -> generic 'failed to scan interface' branch.
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.GetByID(context.Background(), 1); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// scanInterfaces (via GetByAgentID -- covers multi-row loop + close branch)
// ============================================================================

func TestOpenVPNInterfacesRepo_GetByAgentID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	// Two rows -> exercises loop body twice.
	rows := openvpnInterfaceFullRow(1)
	rows.AddRow(
		2, "agent-1", "tun1", "client", "client", "client",
		"0.0.0.0", 1195, "tcp", "tun", "subnet",
		nil, nil, "{}", "{}", "{}",
		nil, nil, nil, nil,
		nil, nil, "tls-crypt", nil, false,
		"certificate", nil, false, false,
		"AES-256-CBC", "SHA1", "1.0", nil,
		10, 120, 100, false, false,
		nil, nil, 1, nil, 30,
		nil, nil, nil,
		nil, nil, nil, nil, nil,
		1500, "secondary",
		nil, "inactive", nil, false, false,
		nil, nil, "manual",
		time.Now(), time.Now(),
		nil, 0, 0,
	)
	mock.ExpectQuery(`FROM openvpn_interfaces oi.*WHERE oi.agent_id = \$1 ORDER BY oi.interface_name`).
		WithArgs("agent-1").
		WillReturnRows(rows)
	got, err := r.GetByAgentID(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	// Row 0 has full data; row 1 has many nulls -- both should scan cleanly.
	if got[0].InterfaceName != "tun0" || got[1].InterfaceName != "tun1" {
		t.Errorf("rows = %+v", got)
	}
}

func TestOpenVPNInterfacesRepo_GetByAgentID_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).WillReturnError(errors.New("boom"))
	if _, err := r.GetByAgentID(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNInterfacesRepo_GetByAgentID_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newOpenVPNInterfacesRepoForTest(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	if _, err := r.GetByAgentID(context.Background(), "a"); err == nil {
		t.Fatal("expected scan error")
	}
}

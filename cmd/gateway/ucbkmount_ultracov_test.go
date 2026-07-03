package main

// Coverage tests for cmd/gateway/backup_mount_api.go (HTTP handler layer).
//
// SCOPE: exercises the JSON handlers that can be driven purely through
// httptest + go-sqlmock. The following branches are covered:
//   - HandleUpdateBackupMount: invalid-JSON 400, invalid-type 400, multi-field
//     happy path, empty mount_point default, password-encrypt path.
//   - HandleGetBackupMount: reads config + reports "unmounted" status.
//   - HandleGetMountStatus: reads config + live (unmounted) status.
//   - HandleTestBackupMount: incomplete-config short-circuit + decrypt failure.
//   - HandleMountBackup: incomplete-config 400.
//   - HandleMigrateBackups: not-mounted short-circuit.
//   - HandleListRemoteBackups: not-mounted -> empty file set.
//
// SKIPPED (require a live WebSocket agent, real sudo mount/umount, or a real
// mountpoint that cannot be faked): HandleUnmountBackup (sudo umount),
// downloadAgentBackupSync (WebSocket round-trip), and the "already mounted" /
// successful-mount branches. checkMountStatus/getMountUsage shell out to
// mountpoint/df which return "not a mountpoint" for the fake paths used here.
//
// All top-level identifiers are prefixed UcBkMount for collision-free merge.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// ucBkMountCtx is a fresh context for handler invocation.
func ucBkMountCtx() context.Context { return context.Background() }

// ucBkMountGateway builds a Gateway backed by sqlmock with a real
// AgentKeyManager (deterministic master key) so encrypt/decrypt branches run.
func ucBkMountGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{connectionPool: &ConnectionPoolManager{currentDB: db}}
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return db }, "uc-bkmount-master-key")
	return g, mock
}

// ucBkMountConfigCols are the 11 columns GetBackupMountConfigRow returns.
var ucBkMountConfigCols = []string{
	"enabled", "type", "server", "share", "username",
	"pw_enc", "ssh_enc", "options", "mount_point", "status", "last_error",
}

// ucBkMountConfigQuery matches GetBackupMountConfigRow's SELECT.
const ucBkMountConfigQuery = `(?s)backup_mount_enabled.+FROM server_settings WHERE id = 1`

// ucBkMountDecodeBody decodes the JSON response body into a map.
func ucBkMountDecodeBody(t *testing.T, rr *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var out map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatalf("decode response body: %v (raw=%q)", err, rr.Body.String())
	}
	return out
}

// --- HandleUpdateBackupMount: malformed JSON body -> 400 -------------------

func TestUcBkMountUpdateInvalidJSON(t *testing.T) {
	g, _ := ucBkMountGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount", strings.NewReader("{not json"))
	rr := httptest.NewRecorder()

	g.HandleUpdateBackupMount(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != false {
		t.Fatalf("success = %v, want false", body["success"])
	}
}

// --- HandleUpdateBackupMount: invalid mount type -> 400 --------------------

func TestUcBkMountUpdateInvalidType(t *testing.T) {
	g, _ := ucBkMountGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount",
		strings.NewReader(`{"type":"bogus"}`))
	rr := httptest.NewRecorder()

	g.HandleUpdateBackupMount(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != false {
		t.Fatalf("success = %v, want false", body["success"])
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "Invalid mount type") {
		t.Fatalf("message = %q, want it to mention Invalid mount type", msg)
	}
}

// --- HandleUpdateBackupMount: multi-field happy path ----------------------

func TestUcBkMountUpdateHappyMultiField(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.MatchExpectationsInOrder(false)

	cols := []string{
		"backup_mount_enabled", "backup_mount_type", "backup_mount_server",
		"backup_mount_share", "backup_mount_username", "backup_mount_options",
		"backup_mount_point",
	}
	for _, c := range cols {
		mock.ExpectExec(`UPDATE server_settings SET ` + c + ` = \$1 WHERE id = 1`).
			WillReturnResult(sqlmock.NewResult(0, 1))
	}

	payload := `{"enabled":true,"type":"smb","server":"srv","share":"/s",` +
		`"username":"u","options":"vers=3.0","mount_point":"/mnt/x"}`
	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount", strings.NewReader(payload))
	rr := httptest.NewRecorder()

	g.HandleUpdateBackupMount(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != true {
		t.Fatalf("success = %v, want true", body["success"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// --- HandleUpdateBackupMount: empty mount_point defaults ------------------

func TestUcBkMountUpdateEmptyMountPointDefaults(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectExec(`UPDATE server_settings SET backup_mount_point = \$1 WHERE id = 1`).
		WithArgs("/mnt/privycs-backup").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount",
		strings.NewReader(`{"mount_point":""}`))
	rr := httptest.NewRecorder()

	g.HandleUpdateBackupMount(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// --- HandleUpdateBackupMount: password gets encrypted then stored ---------

func TestUcBkMountUpdatePasswordEncrypts(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectExec(`UPDATE server_settings SET backup_mount_password_encrypted = \$1 WHERE id = 1`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount",
		strings.NewReader(`{"password":"s3cr3t"}`))
	rr := httptest.NewRecorder()

	g.HandleUpdateBackupMount(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%q)", rr.Code, rr.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// --- HandleGetBackupMount: reads config, reports unmounted ----------------

func TestUcBkMountGetReportsUnmounted(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	// DB says "mounted" but the fake path is not a real mountpoint, so the
	// handler downgrades the status to "unmounted".
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "smb", "srv", "/share", "user",
			"", "", "vers=3.0", "/mnt/privycs-nonexistent-uc", "mounted", "",
		))

	req := httptest.NewRequest(http.MethodGet, "/api/backup/mount", nil)
	rr := httptest.NewRecorder()

	g.HandleGetBackupMount(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != true {
		t.Fatalf("success = %v, want true", body["success"])
	}
	cfg, ok := body["config"].(map[string]interface{})
	if !ok {
		t.Fatalf("config missing/not object: %v", body["config"])
	}
	if cfg["status"] != "unmounted" {
		t.Fatalf("status = %v, want unmounted", cfg["status"])
	}
	if cfg["mounted"] != false {
		t.Fatalf("mounted = %v, want false", cfg["mounted"])
	}
	if cfg["type"] != "smb" {
		t.Fatalf("type = %v, want smb", cfg["type"])
	}
}

// --- HandleGetMountStatus: live status of a fake (unmounted) path ---------

func TestUcBkMountGetMountStatusUnmounted(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	// Status already "unmounted" so the handler does not issue an update Exec.
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			false, "nfs", "srv", "/share", "",
			"", "", "", "/mnt/privycs-nonexistent-uc", "unmounted", "",
		))

	req := httptest.NewRequest(http.MethodGet, "/api/backup/mount/status", nil)
	rr := httptest.NewRecorder()

	g.HandleGetMountStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["mounted"] != false {
		t.Fatalf("mounted = %v, want false", body["mounted"])
	}
	if body["status"] != "unmounted" {
		t.Fatalf("status = %v, want unmounted", body["status"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// --- HandleTestBackupMount: incomplete config short-circuits --------------

func TestUcBkMountTestIncompleteConfig(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			false, "", "", "", "",
			"", "", "", "/mnt/privycs-backup", "", "",
		))

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/test", nil)
	rr := httptest.NewRecorder()

	g.HandleTestBackupMount(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != false {
		t.Fatalf("success = %v, want false", body["success"])
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "Incomplete configuration") {
		t.Fatalf("message = %q, want Incomplete configuration", msg)
	}
}

// --- HandleTestBackupMount: undecryptable password -> failure -------------

func TestUcBkMountTestPasswordDecryptFailure(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	// Config complete so it proceeds to decrypt; the password ciphertext is
	// not valid base64, so decryptKey fails before any mount is attempted.
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			true, "smb", "srv", "/share", "user",
			"!!!not-base64!!!", "", "", "/mnt/privycs-backup", "", "",
		))

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/test", nil)
	rr := httptest.NewRecorder()

	g.HandleTestBackupMount(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != false {
		t.Fatalf("success = %v, want false", body["success"])
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "decrypt password") {
		t.Fatalf("message = %q, want decrypt password failure", msg)
	}
}

// --- HandleMountBackup: incomplete config -> 400 --------------------------

func TestUcBkMountMountIncompleteConfig(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			false, "", "", "", "",
			"", "", "", "/mnt/privycs-nonexistent-uc", "", "",
		))

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/mount", nil)
	rr := httptest.NewRecorder()

	g.HandleMountBackup(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body=%q)", rr.Code, rr.Body.String())
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != false {
		t.Fatalf("success = %v, want false", body["success"])
	}
}

// --- HandleMigrateBackups: not mounted -> failure -------------------------

func TestUcBkMountMigrateNotMounted(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			false, "smb", "srv", "/share", "user",
			"", "", "", "/mnt/privycs-nonexistent-uc", "", "",
		))

	req := httptest.NewRequest(http.MethodPost, "/api/backup/mount/migrate",
		strings.NewReader(`{"mode":"copy"}`))
	rr := httptest.NewRecorder()

	g.HandleMigrateBackups(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != false {
		t.Fatalf("success = %v, want false", body["success"])
	}
	if msg, _ := body["message"].(string); !strings.Contains(msg, "not mounted") {
		t.Fatalf("message = %q, want not mounted", msg)
	}
}

// --- HandleListRemoteBackups: not mounted -> empty file set ---------------

func TestUcBkMountListRemoteNotMounted(t *testing.T) {
	g, mock := ucBkMountGateway(t)
	mock.ExpectQuery(ucBkMountConfigQuery).
		WillReturnRows(sqlmock.NewRows(ucBkMountConfigCols).AddRow(
			false, "smb", "srv", "/share", "user",
			"", "", "", "/mnt/privycs-nonexistent-uc", "", "",
		))

	req := httptest.NewRequest(http.MethodGet, "/api/backup/mount/remote", nil)
	rr := httptest.NewRecorder()

	g.HandleListRemoteBackups(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	body := ucBkMountDecodeBody(t, rr)
	if body["success"] != true {
		t.Fatalf("success = %v, want true", body["success"])
	}
	if body["mounted"] != false {
		t.Fatalf("mounted = %v, want false", body["mounted"])
	}
	files, ok := body["files"].(map[string]interface{})
	if !ok {
		t.Fatalf("files not an object: %v", body["files"])
	}
	if len(files) != 0 {
		t.Fatalf("files = %v, want empty", files)
	}
}

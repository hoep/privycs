package main

// Coverage tests for backup_mount_service.go (WS5 monolith grind).
//
// SCOPE: pure logic + sqlmock DB reads/writes only. The mount/unmount/fstab/
// systemd helpers (mountRemoteStorage, unmountRemoteStorage, writeCIFSCredentials,
// writeSFTPKey, writeFstabEntry, writeSFTPSystemdMount, removeFstabEntry,
// checkMountStatus, getMountUsage, ensureMountOnBoot) all shell out to
// sudo/mount/umount/mountpoint/df/tee/systemctl or read /etc/fstab, so they are
// intentionally NOT exercised here. Helpers/types are prefixed bmsCov.

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// bmsCovGateway builds a Gateway backed by sqlmock.
func bmsCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{connectionPool: &ConnectionPoolManager{currentDB: db}}, mock
}

// --- readMountConfig: happy path populates all fields ---

func TestBmsCov_ReadMountConfig_Happy(t *testing.T) {
	g, mock := bmsCovGateway(t)
	cols := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
	mock.ExpectQuery(`(?s)backup_mount_enabled.+FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			true, "smb", "fileserver", "/backups", "user1",
			"encpw", "encssh", "vers=3.0", "/mnt/custom", "mounted", "",
		))

	cfg := g.readMountConfig(testCtx())

	if !cfg.Enabled {
		t.Fatal("Enabled should be true")
	}
	if cfg.Type != "smb" || cfg.Server != "fileserver" || cfg.Share != "/backups" {
		t.Fatalf("type/server/share mismatch: %+v", cfg)
	}
	if cfg.Username != "user1" || cfg.PasswordEncrypted != "encpw" || cfg.SSHKeyEncrypted != "encssh" {
		t.Fatalf("creds mismatch: %+v", cfg)
	}
	if cfg.Options != "vers=3.0" || cfg.MountPoint != "/mnt/custom" || cfg.Status != "mounted" {
		t.Fatalf("opts/mountpoint/status mismatch: %+v", cfg)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// --- readMountConfig: default MountPoint preset before scan ---

func TestBmsCov_ReadMountConfig_DefaultMountPoint(t *testing.T) {
	g, mock := bmsCovGateway(t)
	cols := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
	mock.ExpectQuery(`(?s)backup_mount_enabled.+FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			false, "", "", "", "", "", "", "", "/mnt/privycs-backup", "", "",
		))

	cfg := g.readMountConfig(testCtx())
	if cfg.MountPoint != "/mnt/privycs-backup" {
		t.Fatalf("MountPoint = %q, want /mnt/privycs-backup", cfg.MountPoint)
	}
	if cfg.Enabled {
		t.Fatal("Enabled should be false")
	}
}

// --- readMountConfig: sql.ErrNoRows is swallowed, returns defaults ---

func TestBmsCov_ReadMountConfig_NoRows(t *testing.T) {
	g, mock := bmsCovGateway(t)
	mock.ExpectQuery(`(?s)backup_mount_enabled.+FROM server_settings WHERE id = 1`).
		WillReturnError(sql.ErrNoRows)

	cfg := g.readMountConfig(testCtx())
	// Scan failed -> struct keeps the preset MountPoint default, everything else zero.
	if cfg.MountPoint != "/mnt/privycs-backup" {
		t.Fatalf("MountPoint default lost: %q", cfg.MountPoint)
	}
	if cfg.Enabled || cfg.Type != "" {
		t.Fatalf("expected zero-value config on ErrNoRows: %+v", cfg)
	}
}

// --- readMountConfig: generic DB error is logged but swallowed ---

func TestBmsCov_ReadMountConfig_GenericError(t *testing.T) {
	g, mock := bmsCovGateway(t)
	mock.ExpectQuery(`(?s)backup_mount_enabled.+FROM server_settings WHERE id = 1`).
		WillReturnError(errors.New("connection reset"))

	cfg := g.readMountConfig(testCtx()) // must not panic
	if cfg.MountPoint != "/mnt/privycs-backup" {
		t.Fatalf("MountPoint default lost: %q", cfg.MountPoint)
	}
}

// --- updateMountStatus: sqlmock Exec happy path ---

func TestBmsCov_UpdateMountStatus_Executes(t *testing.T) {
	g, mock := bmsCovGateway(t)
	mock.ExpectExec(`UPDATE server_settings SET backup_mount_status = \$1, backup_mount_last_error = \$2 WHERE id = 1`).
		WithArgs("mounted", "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	g.updateMountStatus(testCtx(), "mounted", "")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

func TestBmsCov_UpdateMountStatus_SwallowsError(t *testing.T) {
	g, mock := bmsCovGateway(t)
	mock.ExpectExec(`UPDATE server_settings SET backup_mount_status`).
		WithArgs("error", "mount failed").
		WillReturnError(errors.New("db down"))

	g.updateMountStatus(testCtx(), "error", "mount failed") // must not panic
}

// --- systemdMountUnitName: pure string transform ---

func TestBmsCov_SystemdMountUnitName(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"/mnt/privycs-backup", "mnt-privycs-backup.mount"},
		{"/var/backups/privycs", "var-backups-privycs.mount"},
		{"mnt", "mnt.mount"},
		{"/a/b/c", "a-b-c.mount"},
	}
	for _, c := range cases {
		if got := systemdMountUnitName(c.in); got != c.want {
			t.Fatalf("systemdMountUnitName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// --- validMountOptionsRe: pin the validation regex used by mountRemoteStorage ---

func TestBmsCov_ValidMountOptionsRegex(t *testing.T) {
	valid := []string{"vers=3.0", "rw,uid=1000,gid=1000", "_netdev,nofail", "sec=ntlmssp"}
	for _, v := range valid {
		if !validMountOptionsRe.MatchString(v) {
			t.Fatalf("expected %q to be valid", v)
		}
	}
	invalid := []string{"vers=3.0;rm -rf /", "opt`whoami`", "opt$(id)", "a b", "opt|cat"}
	for _, v := range invalid {
		if validMountOptionsRe.MatchString(v) {
			t.Fatalf("expected %q to be rejected", v)
		}
	}
}

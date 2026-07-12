package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// --- user_settings_sqlimpl.go ---

func TestWS5UserSettingsSQL_GetUserSettingsRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := []string{
		"id", "user_id", "theme", "language", "date_format", "time_format",
		"timezone", "week_start", "session_timeout", "session_timeout_is_custom",
		"two_factor_enabled", "login_notifications", "email_notifications",
		"desktop_notifications", "sound_enabled", "sidebar_collapsed",
		"dashboard_layout", "table_density", "items_per_page",
		"default_vpn_protocol", "auto_connect", "kill_switch",
		"telemetry_enabled", "analytics_enabled", "color_theme",
		"user_color_themes", "ui_theme_dark", "ui_theme_light", "ui_mode",
		"ui_custom_colors", "user_ui_themes", "created_at", "updated_at",
	}
	mock.ExpectQuery(`SELECT\s+us\.id,\s+us\.user_id,.*FROM user_settings us\s+WHERE us\.user_id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			"s1", "u1", "dark", "en", "YYYY-MM-DD", "24h", "UTC", 1, 30, false,
			false, true, "{}", true, true, false, "grid", "compact", 25,
			"wireguard", false, false, true, true, "privycs", "{}",
			"dark-default", "light-default", "dark", "{}", "{}", "t1", "t2",
		))

	var id string
	if err := NewUserSettingsSQL(db).GetUserSettingsRow(context.Background(), "u1").Scan(
		&id, new(string), new(string), new(string), new(string), new(string),
		new(string), new(int), new(int), new(bool), new(bool), new(bool),
		new(string), new(bool), new(bool), new(bool), new(string), new(string),
		new(int), new(string), new(bool), new(bool), new(bool), new(bool),
		new(string), new(string), new(string), new(string), new(string),
		new(string), new(string), new(string), new(string),
	); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "s1" {
		t.Errorf("got id %q, want s1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5UserSettingsSQL_UpdateUserSettings(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE user_settings SET\s+theme = \$2,.*updated_at = NOW\(\)\s+WHERE user_id = \$1`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	args := []interface{}{
		"u1", "dark", "en", "YYYY-MM-DD", "24h", "UTC", 1, false, false,
		"{}", true, true, false, "grid", "compact", 25, "wireguard", false,
		false, true, true,
	}
	if err := NewUserSettingsSQL(db).UpdateUserSettings(context.Background(), args...); err != nil {
		t.Fatalf("UpdateUserSettings: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5UserSettingsSQL_UpdateUserSettings_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`UPDATE user_settings SET`).
		WillReturnError(errors.New("boom"))

	if err := NewUserSettingsSQL(db).UpdateUserSettings(context.Background(), "u1"); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- web_pki_sqlimpl.go ---

func TestWS5WebPKISQL_InsertWebCARow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`INSERT INTO web_pki_ca \(common_name, ca_cert_pem, ca_key_pem, key_type, serial_counter, expires_at, fingerprint_sha256\)\s+VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7\)\s+RETURNING id`).
		WithArgs("Privycs CA", "certpem", "keypem", "ecdsa", 1, "2030", "fp").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))

	var id int
	if err := NewWebPKISQL(db).InsertWebCARow(context.Background(),
		"Privycs CA", "certpem", "keypem", "ecdsa", 1, "2030", "fp").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 {
		t.Errorf("got id %d, want 7", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5WebPKISQL_GetWebCertBySuffixRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := []string{"id", "ca_id", "domain_suffix", "cert_pem", "key_pem", "is_wildcard", "created_at", "expires_at"}
	mock.ExpectQuery(`SELECT id, ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, created_at, expires_at\s+FROM web_pki_certificates WHERE domain_suffix = \$1`).
		WithArgs(".vpn.local").
		WillReturnRows(sqlmock.NewRows(cols).AddRow(3, 1, ".vpn.local", "c", "k", true, "t1", "t2"))

	var id, caID int
	var suffix string
	if err := NewWebPKISQL(db).GetWebCertBySuffixRow(context.Background(), ".vpn.local").Scan(
		&id, &caID, &suffix, new(string), new(string), new(bool), new(string), new(string)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 3 || suffix != ".vpn.local" {
		t.Errorf("got id=%d suffix=%q", id, suffix)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5WebPKISQL_ListWebCertsRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := []string{"id", "ca_id", "domain_suffix", "cert_pem", "key_pem", "is_wildcard", "created_at", "expires_at"}
	mock.ExpectQuery(`SELECT id, ca_id, domain_suffix, cert_pem, key_pem, is_wildcard, created_at, expires_at\s+FROM web_pki_certificates ORDER BY domain_suffix`).
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow(1, 1, ".a", "c", "k", false, "t1", "t2").
			AddRow(2, 1, ".b", "c", "k", true, "t1", "t2"))

	rows, err := NewWebPKISQL(db).ListWebCertsRows(context.Background())
	if err != nil {
		t.Fatalf("ListWebCertsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	n := 0
	for rows.Next() {
		n++
	}
	if n != 2 {
		t.Errorf("got %d rows, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5WebPKISQL_ListWebCertsRows_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT id, ca_id, domain_suffix`).
		WillReturnError(errors.New("boom"))

	if _, err := NewWebPKISQL(db).ListWebCertsRows(context.Background()); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- server_settings_sqlimpl.go ---

func TestWS5ServerSettingsSQL_GetCleanupConfigFullRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := []string{"a", "b", "c", "d", "e", "f", "pg", "ov", "jn", "g", "h", "last_run", "last_result"}
	mock.ExpectQuery(`SELECT\s+COALESCE\(cleanup_suricata_days, 3\),.*cleanup_last_run::text,\s+cleanup_last_result\s+FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(3, 7, 7, 3, 500, 80, 200, 100, 200, true, 4, "2026", "ok"))

	var suricata int
	if err := NewServerSettingsSQL(db).GetCleanupConfigFullRow(context.Background()).Scan(
		&suricata, new(int), new(int), new(int), new(int), new(int), new(int), new(int), new(int), new(bool), new(int), new(string), new(string)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if suricata != 3 {
		t.Errorf("got %d, want 3", suricata)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5ServerSettingsSQL_GetCleanupConfigRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := []string{"a", "b", "c", "d", "e", "f", "pg", "ov", "jn"}
	mock.ExpectQuery(`SELECT\s+COALESCE\(cleanup_suricata_days, 3\),.*COALESCE\(cleanup_journal_max_mb, 200\)\s+FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(3, 7, 7, 3, 500, 80, 200, 100, 200))

	var suricata int
	if err := NewServerSettingsSQL(db).GetCleanupConfigRow(context.Background()).Scan(
		&suricata, new(int), new(int), new(int), new(int), new(int), new(int), new(int), new(int)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if suricata != 3 {
		t.Errorf("got %d, want 3", suricata)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWS5ServerSettingsSQL_GetBackupScheduleRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	cols := make([]string, 14)
	for i := range cols {
		cols[i] = "c" + string(rune('a'+i))
	}
	mock.ExpectQuery(`SELECT COALESCE\(backup_automatic_backups, true\),.*backup_last_error,\s+COALESCE\(backup_db_scope.*FROM server_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(
			true, "30", "30", "30", "/var/backups/privycs", 3, 0, true, true, true, "2026", "ok", "", "full",
		))

	var auto bool
	if err := NewServerSettingsSQL(db).GetBackupScheduleRow(context.Background()).Scan(
		&auto, new(string), new(string), new(string), new(string), new(int),
		new(int), new(bool), new(bool), new(bool), new(string), new(string), new(string), new(string)); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !auto {
		t.Error("expected auto=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

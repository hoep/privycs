package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// newPushoverMock builds a regexp-matching sqlmock pair for PushoverSQL tests.
func newPushoverMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

var errPushoverBoom = errors.New("pushover boom")

func TestPushoverSQL_GetPushoverConfigRow(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM user_settings\s+WHERE user_id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "uk", "tok", "dev", "prio", "sound", "verified", "notif"}).
			AddRow(true, "ENC_UK", "ENC_TOK", "iphone", 1, "siren", nil, []byte("{}")))
	var enabled bool
	var uk, tok, dev, sound string
	var prio int
	var verified sql.NullTime
	var notif []byte
	if err := NewPushoverSQL(db).GetPushoverConfigRow(context.Background(), "u1").
		Scan(&enabled, &uk, &tok, &dev, &prio, &sound, &verified, &notif); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled || uk != "ENC_UK" || prio != 1 {
		t.Errorf("unexpected scan: %v %s %d", enabled, uk, prio)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_UpsertPushoverConfig(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT INTO user_settings .*ON CONFLICT \(user_id\) DO UPDATE`).
		WithArgs("u1", true, "iphone", 1, "siren", []byte("{}")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewPushoverSQL(db).UpsertPushoverConfig(context.Background(), "u1", true, "iphone", 1, "siren", []byte("{}")); err != nil {
		t.Fatalf("UpsertPushoverConfig: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_UpsertPushoverConfig_Error(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT INTO user_settings`).
		WithArgs("u1", true, "iphone", 1, "siren", []byte("{}")).
		WillReturnError(errPushoverBoom)
	if err := NewPushoverSQL(db).UpsertPushoverConfig(context.Background(), "u1", true, "iphone", 1, "siren", []byte("{}")); !errors.Is(err, errPushoverBoom) {
		t.Fatalf("expected errPushoverBoom, got %v", err)
	}
}

func TestPushoverSQL_UpdatePushoverUserKey(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE user_settings SET pushover_user_key_encrypted = \$1 WHERE user_id = \$2`).
		WithArgs("ENC", "u1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewPushoverSQL(db).UpdatePushoverUserKey(context.Background(), "ENC", "u1"); err != nil {
		t.Fatalf("UpdatePushoverUserKey: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_UpdatePushoverAPIToken(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE user_settings SET pushover_api_token_encrypted = \$1 WHERE user_id = \$2`).
		WithArgs("ENC", "u1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewPushoverSQL(db).UpdatePushoverAPIToken(context.Background(), "ENC", "u1"); err != nil {
		t.Fatalf("UpdatePushoverAPIToken: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_TouchPushoverVerifiedAt(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE user_settings SET pushover_verified_at = NOW\(\) WHERE user_id = \$1`).
		WithArgs("u1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewPushoverSQL(db).TouchPushoverVerifiedAt(context.Background(), "u1"); err != nil {
		t.Fatalf("TouchPushoverVerifiedAt: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_GetPushoverSendConfigRow(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM user_settings\s+WHERE user_id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "uk", "tok", "dev", "prio", "sound"}).
			AddRow(true, "UK", "TOK", "dev", 2, "pushover"))
	var enabled bool
	var uk, tok, dev, sound string
	var prio int
	if err := NewPushoverSQL(db).GetPushoverSendConfigRow(context.Background(), "u1").
		Scan(&enabled, &uk, &tok, &dev, &prio, &sound); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled || prio != 2 {
		t.Errorf("unexpected scan: %v %d", enabled, prio)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_InsertNotificationLogRow(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO notification_logs`).
		WithArgs("u1", "Title", "Body", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("log-1"))
	var id string
	if err := NewPushoverSQL(db).InsertNotificationLogRow(context.Background(), "u1", "Title", "Body", 1).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "log-1" {
		t.Errorf("got %q, want log-1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_UpdateNotificationLog(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE notification_logs\s+SET status = \$1, external_id = \$2, error_message = \$3, sent_at = NOW\(\)`).
		WithArgs("sent", "ext-1", nil, "log-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewPushoverSQL(db).UpdateNotificationLog(context.Background(), "sent", "ext-1", nil, "log-1"); err != nil {
		t.Fatalf("UpdateNotificationLog: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_GetPushoverUserKeyEnc(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT pushover_user_key_encrypted FROM user_settings WHERE user_id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"k"}).AddRow("ENC_UK"))
	got, err := NewPushoverSQL(db).GetPushoverUserKeyEnc(context.Background(), "u1")
	if err != nil {
		t.Fatalf("GetPushoverUserKeyEnc: %v", err)
	}
	if !got.Valid || got.String != "ENC_UK" {
		t.Errorf("unexpected: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_GetPushoverAPITokenEnc(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT pushover_api_token_encrypted FROM user_settings WHERE user_id = \$1`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"t"}).AddRow("ENC_TOK"))
	got, err := NewPushoverSQL(db).GetPushoverAPITokenEnc(context.Background(), "u1")
	if err != nil {
		t.Fatalf("GetPushoverAPITokenEnc: %v", err)
	}
	if !got.Valid || got.String != "ENC_TOK" {
		t.Errorf("unexpected: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_GetPushoverEncryptedKeysRow(t *testing.T) {
	db, mock := newPushoverMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT pushover_user_key_encrypted, pushover_api_token_encrypted\s+FROM user_settings`).
		WithArgs("u1").
		WillReturnRows(sqlmock.NewRows([]string{"uk", "tok"}).AddRow("UK", "TOK"))
	var uk, tok string
	if err := NewPushoverSQL(db).GetPushoverEncryptedKeysRow(context.Background(), "u1").Scan(&uk, &tok); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if uk != "UK" || tok != "TOK" {
		t.Errorf("unexpected scan: %s %s", uk, tok)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

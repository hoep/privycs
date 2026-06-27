package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ===== GetPushoverConfigRow =====

func TestPushoverSQL_GetPushoverConfigRow_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM user_settings\s+WHERE user_id = \$1`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"pushover_enabled", "pushover_user_key_encrypted", "pushover_api_token_encrypted",
			"pushover_device", "pushover_priority", "pushover_sound",
			"pushover_verified_at", "pushover_notifications",
		}).AddRow(true, "ukey", "atoken", "phone", 1, "siren", nil, []byte("{}")))

	var enabled bool
	var userKey, apiToken, device, sound string
	var priority int
	var verifiedAt, notifications interface{}
	err := NewPushoverSQL(db).GetPushoverConfigRow(context.Background(), "user-1").
		Scan(&enabled, &userKey, &apiToken, &device, &priority, &sound, &verifiedAt, &notifications)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !enabled || userKey != "ukey" || priority != 1 {
		t.Errorf("unexpected scan: enabled=%v key=%q priority=%d", enabled, userKey, priority)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_GetPushoverConfigRow_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM user_settings`).WillReturnError(errors.New("boom"))
	var enabled bool
	if err := NewPushoverSQL(db).GetPushoverConfigRow(context.Background(), "u").Scan(&enabled); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpsertPushoverConfig =====

func TestPushoverSQL_UpsertPushoverConfig_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`INSERT INTO user_settings .*ON CONFLICT \(user_id\) DO UPDATE`).
		WithArgs("user-1", true, "phone", 2, "siren", []byte("{}")).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPushoverSQL(db).UpsertPushoverConfig(context.Background(), "user-1", true, "phone", 2, "siren", []byte("{}")); err != nil {
		t.Fatalf("UpsertPushoverConfig: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_UpsertPushoverConfig_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`INSERT INTO user_settings`).WillReturnError(errors.New("boom"))
	if err := NewPushoverSQL(db).UpsertPushoverConfig(context.Background(), "u", false, nil, 0, "x", []byte("{}")); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdatePushoverUserKey =====

func TestPushoverSQL_UpdatePushoverUserKey_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE user_settings SET pushover_user_key_encrypted = \$1 WHERE user_id = \$2`).
		WithArgs("enc-key", "user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPushoverSQL(db).UpdatePushoverUserKey(context.Background(), "enc-key", "user-1"); err != nil {
		t.Fatalf("UpdatePushoverUserKey: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_UpdatePushoverUserKey_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE user_settings SET pushover_user_key_encrypted`).WillReturnError(errors.New("boom"))
	if err := NewPushoverSQL(db).UpdatePushoverUserKey(context.Background(), "k", "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdatePushoverAPIToken =====

func TestPushoverSQL_UpdatePushoverAPIToken_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE user_settings SET pushover_api_token_encrypted = \$1 WHERE user_id = \$2`).
		WithArgs("enc-token", "user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPushoverSQL(db).UpdatePushoverAPIToken(context.Background(), "enc-token", "user-1"); err != nil {
		t.Fatalf("UpdatePushoverAPIToken: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_UpdatePushoverAPIToken_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE user_settings SET pushover_api_token_encrypted`).WillReturnError(errors.New("boom"))
	if err := NewPushoverSQL(db).UpdatePushoverAPIToken(context.Background(), "t", "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== TouchPushoverVerifiedAt =====

func TestPushoverSQL_TouchPushoverVerifiedAt_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE user_settings SET pushover_verified_at = NOW\(\) WHERE user_id = \$1`).
		WithArgs("user-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPushoverSQL(db).TouchPushoverVerifiedAt(context.Background(), "user-1"); err != nil {
		t.Fatalf("TouchPushoverVerifiedAt: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_TouchPushoverVerifiedAt_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE user_settings SET pushover_verified_at`).WillReturnError(errors.New("boom"))
	if err := NewPushoverSQL(db).TouchPushoverVerifiedAt(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== InsertNotificationLogRow =====

func TestPushoverSQL_InsertNotificationLogRow_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`INSERT INTO notification_logs .*RETURNING id`).
		WithArgs("user-1", "title", "msg", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("log-42"))

	var id string
	if err := NewPushoverSQL(db).InsertNotificationLogRow(context.Background(), "user-1", "title", "msg", 1).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "log-42" {
		t.Errorf("id = %q, want log-42", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_InsertNotificationLogRow_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`INSERT INTO notification_logs`).WillReturnError(errors.New("boom"))
	var id string
	if err := NewPushoverSQL(db).InsertNotificationLogRow(context.Background(), "u", "t", "m", 0).Scan(&id); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateNotificationLog =====

func TestPushoverSQL_UpdateNotificationLog_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE notification_logs\s+SET status = \$1`).
		WithArgs("sent", "ext-1", nil, "log-42").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPushoverSQL(db).UpdateNotificationLog(context.Background(), "sent", "ext-1", nil, "log-42"); err != nil {
		t.Fatalf("UpdateNotificationLog: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_UpdateNotificationLog_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE notification_logs`).WillReturnError(errors.New("boom"))
	if err := NewPushoverSQL(db).UpdateNotificationLog(context.Background(), "failed", nil, "err", "log-1"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetPushoverUserKeyEnc =====

func TestPushoverSQL_GetPushoverUserKeyEnc_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT pushover_user_key_encrypted FROM user_settings WHERE user_id = \$1`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"pushover_user_key_encrypted"}).AddRow("enc-key"))

	got, err := NewPushoverSQL(db).GetPushoverUserKeyEnc(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("GetPushoverUserKeyEnc: %v", err)
	}
	if !got.Valid || got.String != "enc-key" {
		t.Errorf("got %+v, want enc-key", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_GetPushoverUserKeyEnc_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT pushover_user_key_encrypted FROM user_settings`).WillReturnError(errors.New("boom"))
	if _, err := NewPushoverSQL(db).GetPushoverUserKeyEnc(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetPushoverAPITokenEnc =====

func TestPushoverSQL_GetPushoverAPITokenEnc_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT pushover_api_token_encrypted FROM user_settings WHERE user_id = \$1`).
		WithArgs("user-1").
		WillReturnRows(sqlmock.NewRows([]string{"pushover_api_token_encrypted"}).AddRow("enc-token"))

	got, err := NewPushoverSQL(db).GetPushoverAPITokenEnc(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("GetPushoverAPITokenEnc: %v", err)
	}
	if !got.Valid || got.String != "enc-token" {
		t.Errorf("got %+v, want enc-token", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPushoverSQL_GetPushoverAPITokenEnc_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT pushover_api_token_encrypted FROM user_settings`).WillReturnError(errors.New("boom"))
	if _, err := NewPushoverSQL(db).GetPushoverAPITokenEnc(context.Background(), "u"); err == nil {
		t.Fatal("expected error")
	}
}

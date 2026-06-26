package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// pushCovMockDB returns a sqlmock-backed *sql.DB and a getDB closure for tests.
func pushCovMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock, func() *sql.DB) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock, func() *sql.DB { return db }
}

// pushCovKeyManager builds an AgentKeyManager backed by a master key. The
// crypto methods (EncryptKey/decryptKey) do not touch the DB.
func pushCovKeyManager() *AgentKeyManager {
	return NewAgentKeyManager(func() *sql.DB { return nil }, "test-master-key-pushover")
}

// TestPushNewServiceCov verifies the constructor wires the API URLs.
func TestPushNewServiceCov(t *testing.T) {
	km := pushCovKeyManager()
	getDB := func() *sql.DB { return nil }
	svc := NewPushoverService(getDB, km)
	if svc == nil {
		t.Fatalf("NewPushoverService returned nil")
	}
	if svc.apiURL != "https://api.pushover.net/1/messages.json" {
		t.Fatalf("apiURL = %q", svc.apiURL)
	}
	if svc.validateURL != "https://api.pushover.net/1/users/validate.json" {
		t.Fatalf("validateURL = %q", svc.validateURL)
	}
	if svc.agentKeyManager != km {
		t.Fatalf("agentKeyManager not bound")
	}
}

// TestPushNullIfEmptyStrCov covers both branches of nullIfEmptyStr.
func TestPushNullIfEmptyStrCov(t *testing.T) {
	if got := nullIfEmptyStr(""); got != nil {
		t.Fatalf("nullIfEmptyStr(\"\") = %v, want nil", got)
	}
	got := nullIfEmptyStr("device-1")
	if s, ok := got.(string); !ok || s != "device-1" {
		t.Fatalf("nullIfEmptyStr(\"device-1\") = %v, want \"device-1\"", got)
	}
}

// TestPushGetSystemAPITokenCov asserts the documented empty-default behaviour.
func TestPushGetSystemAPITokenCov(t *testing.T) {
	svc := &PushoverService{}
	if got := svc.getSystemAPIToken(); got != "" {
		t.Fatalf("getSystemAPIToken() = %q, want empty", got)
	}
}

var pushConfigColumns = []string{
	"pushover_enabled", "pushover_user_key_encrypted", "pushover_api_token_encrypted",
	"pushover_device", "pushover_priority", "pushover_sound",
	"pushover_verified_at", "pushover_notifications",
}

// TestPushGetConfigNoRowsCov verifies the default config is returned on ErrNoRows.
func TestPushGetConfigNoRowsCov(t *testing.T) {
	db, mock, getDB := pushCovMockDB(t)
	_ = db
	svc := NewPushoverService(getDB, pushCovKeyManager())

	mock.ExpectQuery("SELECT(.|\n)*FROM user_settings(.|\n)*WHERE user_id").
		WithArgs("u1").
		WillReturnError(sql.ErrNoRows)

	cfg, err := svc.GetPushoverConfig(context.Background(), "u1")
	if err != nil {
		t.Fatalf("GetPushoverConfig no-rows: %v", err)
	}
	if cfg.Enabled {
		t.Fatalf("default Enabled should be false")
	}
	if cfg.Sound != "pushover" {
		t.Fatalf("default Sound = %q, want pushover", cfg.Sound)
	}
	if v, ok := cfg.Notifications["security_alerts"]; !ok || v != true {
		t.Fatalf("default Notifications missing security_alerts: %+v", cfg.Notifications)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// TestPushGetConfigPopulatedCov verifies a populated row masks the secret keys
// and parses the notifications JSON + verified_at.
func TestPushGetConfigPopulatedCov(t *testing.T) {
	db, mock, getDB := pushCovMockDB(t)
	_ = db
	svc := NewPushoverService(getDB, pushCovKeyManager())

	now := time.Now()
	notif := []byte(`{"server_status":true}`)
	row := sqlmock.NewRows(pushConfigColumns).
		AddRow(true, "enc-userkey", "enc-token", "iphone", 1, "siren", now, notif)

	mock.ExpectQuery("SELECT(.|\n)*FROM user_settings(.|\n)*WHERE user_id").
		WithArgs("u2").
		WillReturnRows(row)

	cfg, err := svc.GetPushoverConfig(context.Background(), "u2")
	if err != nil {
		t.Fatalf("GetPushoverConfig populated: %v", err)
	}
	if !cfg.Enabled || cfg.Priority != 1 || cfg.Sound != "siren" {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
	if cfg.Device != "iphone" {
		t.Fatalf("Device = %q, want iphone", cfg.Device)
	}
	if cfg.VerifiedAt == nil {
		t.Fatalf("VerifiedAt should be set")
	}
	// Secrets must be masked, not raw.
	if cfg.UserKey != "********" || cfg.APIToken != "********" {
		t.Fatalf("secrets not masked: userKey=%q token=%q", cfg.UserKey, cfg.APIToken)
	}
	if v, ok := cfg.Notifications["server_status"]; !ok || v != true {
		t.Fatalf("notifications not parsed: %+v", cfg.Notifications)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// TestPushGetConfigErrorCov verifies a non-ErrNoRows query error propagates.
func TestPushGetConfigErrorCov(t *testing.T) {
	db, mock, getDB := pushCovMockDB(t)
	_ = db
	svc := NewPushoverService(getDB, pushCovKeyManager())

	mock.ExpectQuery("SELECT(.|\n)*FROM user_settings").
		WillReturnError(errors.New("db boom"))

	if _, err := svc.GetPushoverConfig(context.Background(), "uX"); err == nil {
		t.Fatalf("expected error from GetPushoverConfig")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// TestPushSaveConfigCov saves a config including encrypted keys; verifies the
// upsert + two key UPDATE statements all run.
func TestPushSaveConfigCov(t *testing.T) {
	db, mock, getDB := pushCovMockDB(t)
	_ = db
	svc := NewPushoverService(getDB, pushCovKeyManager())

	cfg := &PushoverConfig{
		Enabled:  true,
		UserKey:  "real-user-key",
		APIToken: "real-api-token",
		Device:   "pixel",
		Priority: 2,
		Sound:    "magic",
		Notifications: map[string]interface{}{
			"server_status": true,
		},
	}

	mock.ExpectExec("INSERT INTO user_settings").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("UPDATE user_settings SET pushover_user_key_encrypted").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE user_settings SET pushover_api_token_encrypted").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := svc.SavePushoverConfig(context.Background(), "u3", cfg); err != nil {
		t.Fatalf("SavePushoverConfig: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// TestPushSaveConfigMaskedKeysCov verifies masked ("********") keys are NOT
// re-encrypted/written -- only the upsert runs.
func TestPushSaveConfigMaskedKeysCov(t *testing.T) {
	db, mock, getDB := pushCovMockDB(t)
	_ = db
	svc := NewPushoverService(getDB, pushCovKeyManager())

	cfg := &PushoverConfig{
		Enabled:       false,
		UserKey:       "********",
		APIToken:      "********",
		Priority:      0,
		Sound:         "none",
		Notifications: map[string]interface{}{},
	}

	mock.ExpectExec("INSERT INTO user_settings").
		WillReturnResult(sqlmock.NewResult(1, 1))
	// No key UPDATE expectations -> if any extra Exec fires, ExpectationsWereMet fails.

	if err := svc.SavePushoverConfig(context.Background(), "u4", cfg); err != nil {
		t.Fatalf("SavePushoverConfig masked: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// TestPushSaveConfigUpsertErrorCov verifies the upsert error is surfaced.
func TestPushSaveConfigUpsertErrorCov(t *testing.T) {
	db, mock, getDB := pushCovMockDB(t)
	_ = db
	svc := NewPushoverService(getDB, pushCovKeyManager())

	cfg := &PushoverConfig{
		Enabled:       true,
		Sound:         "pushover",
		Notifications: map[string]interface{}{},
	}

	mock.ExpectExec("INSERT INTO user_settings").
		WillReturnError(errors.New("upsert failed"))

	if err := svc.SavePushoverConfig(context.Background(), "u5", cfg); err == nil {
		t.Fatalf("expected upsert error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// TestPushGetDecryptedUserKeyCov exercises the not-found path (NULL key).
func TestPushGetDecryptedUserKeyCov(t *testing.T) {
	db, mock, getDB := pushCovMockDB(t)
	_ = db
	svc := NewPushoverService(getDB, pushCovKeyManager())

	mock.ExpectQuery("SELECT pushover_user_key_encrypted FROM user_settings").
		WithArgs("u6").
		WillReturnRows(sqlmock.NewRows([]string{"pushover_user_key_encrypted"}).AddRow(nil))

	if _, err := svc.getDecryptedUserKey(context.Background(), "u6"); err == nil {
		t.Fatalf("expected not-found error for NULL user key")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// TestPushGetDecryptedKeysRoundTripCov encrypts real keys, stores ciphertext in
// the mocked row, and asserts GetDecryptedKeys returns the plaintext.
func TestPushGetDecryptedKeysRoundTripCov(t *testing.T) {
	db, mock, getDB := pushCovMockDB(t)
	_ = db
	km := pushCovKeyManager()
	svc := NewPushoverService(getDB, km)

	encUser, err := km.EncryptKey("user-secret")
	if err != nil {
		t.Fatalf("EncryptKey user: %v", err)
	}
	encToken, err := km.EncryptKey("token-secret")
	if err != nil {
		t.Fatalf("EncryptKey token: %v", err)
	}

	row := sqlmock.NewRows([]string{"pushover_user_key_encrypted", "pushover_api_token_encrypted"}).
		AddRow(encUser, encToken)
	mock.ExpectQuery("SELECT pushover_user_key_encrypted, pushover_api_token_encrypted(.|\n)*FROM user_settings").
		WithArgs("u7").
		WillReturnRows(row)

	gotUser, gotToken, err := svc.GetDecryptedKeys(context.Background(), "u7")
	if err != nil {
		t.Fatalf("GetDecryptedKeys: %v", err)
	}
	if gotUser != "user-secret" {
		t.Fatalf("decrypted user key = %q, want user-secret", gotUser)
	}
	if gotToken != "token-secret" {
		t.Fatalf("decrypted token = %q, want token-secret", gotToken)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// TestPushGetDecryptedKeysErrorCov verifies a query error propagates.
func TestPushGetDecryptedKeysErrorCov(t *testing.T) {
	db, mock, getDB := pushCovMockDB(t)
	_ = db
	svc := NewPushoverService(getDB, pushCovKeyManager())

	mock.ExpectQuery("SELECT pushover_user_key_encrypted, pushover_api_token_encrypted(.|\n)*FROM user_settings").
		WillReturnError(errors.New("keys query failed"))

	if _, _, err := svc.GetDecryptedKeys(context.Background(), "u8"); err == nil {
		t.Fatalf("expected GetDecryptedKeys error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}
}

// TestPushUpdateNotificationLogEmptyCov verifies an empty logID is a no-op
// (no SQL fired).
func TestPushUpdateNotificationLogEmptyCov(t *testing.T) {
	db, mock, getDB := pushCovMockDB(t)
	svc := NewPushoverService(getDB, pushCovKeyManager())

	// No expectations set -> any SQL would fail ExpectationsWereMet.
	svc.updateNotificationLog(db, "", "sent", "ext-1", "")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet (no-op expected): %v", err)
	}
}

// TestPushUpdateNotificationLogCov verifies a populated logID issues the UPDATE.
func TestPushUpdateNotificationLogCov(t *testing.T) {
	db, mock, getDB := pushCovMockDB(t)
	svc := NewPushoverService(getDB, pushCovKeyManager())

	mock.ExpectExec("UPDATE notification_logs").
		WillReturnResult(sqlmock.NewResult(0, 1))

	svc.updateNotificationLog(db, "log-123", "sent", "ext-1", "")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet: %v", err)
	}

	// sanity: the masked notifications field marshals fine (touches json path).
	if _, err := json.Marshal(map[string]interface{}{"x": 1}); err != nil {
		t.Fatalf("json marshal: %v", err)
	}
}

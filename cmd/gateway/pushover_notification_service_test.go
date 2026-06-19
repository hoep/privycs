package main

// Phase F coverage tests for pushover_notification_service.go.
//
// SCOPE NOTE: The live-send paths (SendNotification, sendPushoverMessage,
// ValidateCredentials) each construct a fresh `&http.Client{}` inline with the
// hardcoded api.pushover.net URL and have no injectable transport/client, so
// they cannot run without real network access. They are intentionally NOT
// exercised here. This file covers the pure helpers (nullIfEmptyStr,
// getSystemAPIToken), the constructor (NewPushoverService), the PushoverSounds
// catalog, and GetPushoverConfig's read/mapping logic via go-sqlmock (both the
// ErrNoRows default path and the populated/masked-keys path).

import (
	"context"
	"database/sql"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// ---------------------------------------------------------------------------
// nullIfEmptyStr -- pure helper
// ---------------------------------------------------------------------------

func TestPushoverNullIfEmptyStr(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   string
		want interface{}
	}{
		{"empty returns nil", "", nil},
		{"non-empty returns same string", "abc", "abc"},
		{"whitespace is non-empty", " ", " "},
		{"masked sentinel is non-empty", "********", "********"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := nullIfEmptyStr(tc.in)
			if got != tc.want {
				t.Errorf("nullIfEmptyStr(%q) = %v (%T), want %v (%T)",
					tc.in, got, got, tc.want, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// NewPushoverService -- constructor wiring
// ---------------------------------------------------------------------------

func TestPushoverNewService_DefaultURLs(t *testing.T) {
	t.Parallel()
	getDB := func() *sql.DB { return nil }
	s := NewPushoverService(getDB, nil)
	if s == nil {
		t.Fatal("NewPushoverService returned nil")
	}
	if s.apiURL != "https://api.pushover.net/1/messages.json" {
		t.Errorf("apiURL = %q, want messages.json endpoint", s.apiURL)
	}
	if s.validateURL != "https://api.pushover.net/1/users/validate.json" {
		t.Errorf("validateURL = %q, want users/validate.json endpoint", s.validateURL)
	}
	if s.getDB == nil {
		t.Error("getDB was not stored")
	}
}

// ---------------------------------------------------------------------------
// getSystemAPIToken -- currently always empty
// ---------------------------------------------------------------------------

func TestPushoverGetSystemAPIToken_Empty(t *testing.T) {
	t.Parallel()
	s := NewPushoverService(func() *sql.DB { return nil }, nil)
	if got := s.getSystemAPIToken(); got != "" {
		t.Errorf("getSystemAPIToken() = %q, want empty string", got)
	}
}

// ---------------------------------------------------------------------------
// PushoverSounds -- the published sound catalog
// ---------------------------------------------------------------------------

func TestPushoverSoundsCatalog(t *testing.T) {
	t.Parallel()
	if len(PushoverSounds) != 23 {
		t.Errorf("PushoverSounds has %d entries, want 23", len(PushoverSounds))
	}
	// The default sound must be present and listed first.
	if PushoverSounds[0] != "pushover" {
		t.Errorf("PushoverSounds[0] = %q, want \"pushover\"", PushoverSounds[0])
	}
	want := map[string]bool{"none": false, "siren": false, "vibrate": false}
	for _, snd := range PushoverSounds {
		if _, ok := want[snd]; ok {
			want[snd] = true
		}
		if snd == "" {
			t.Error("PushoverSounds contains an empty entry")
		}
	}
	for snd, found := range want {
		if !found {
			t.Errorf("expected sound %q missing from PushoverSounds", snd)
		}
	}
}

// ---------------------------------------------------------------------------
// GetPushoverConfig -- ErrNoRows default path
// ---------------------------------------------------------------------------

// pushoverConfigColumns mirrors the 8 columns selected by
// repository.GetPushoverConfigRow, in order.
var pushoverConfigColumns = []string{
	"enabled", "user_key_enc", "api_token_enc", "device",
	"priority", "sound", "verified_at", "notifications",
}

func TestGetPushoverConfig_NoRows_ReturnsDefault(t *testing.T) {
	t.Parallel()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("FROM user_settings").
		WithArgs("user-1").
		WillReturnError(sql.ErrNoRows)

	s := NewPushoverService(func() *sql.DB { return db }, nil)
	cfg, err := s.GetPushoverConfig(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("GetPushoverConfig returned error: %v", err)
	}
	if cfg.Enabled {
		t.Error("default config should be disabled")
	}
	if cfg.Priority != 0 {
		t.Errorf("default priority = %d, want 0", cfg.Priority)
	}
	if cfg.Sound != "pushover" {
		t.Errorf("default sound = %q, want \"pushover\"", cfg.Sound)
	}
	// Default notification toggles per the production switch defaults.
	wantToggles := map[string]bool{
		"security_alerts":    true,
		"server_status":      true,
		"vpn_changes":        false,
		"maintenance":        true,
		"health_alerts":      true,
		"certificate_expiry": true,
	}
	for k, want := range wantToggles {
		got, ok := cfg.Notifications[k]
		if !ok {
			t.Errorf("default notifications missing key %q", k)
			continue
		}
		if got != want {
			t.Errorf("default notifications[%q] = %v, want %v", k, got, want)
		}
	}
	if cfg.UserKey != "" || cfg.APIToken != "" {
		t.Error("default config must not expose any key/token sentinel")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// GetPushoverConfig -- populated row, key masking + field mapping
// ---------------------------------------------------------------------------

func TestGetPushoverConfig_PopulatedRow_MasksKeys(t *testing.T) {
	t.Parallel()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	verified := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows(pushoverConfigColumns).AddRow(
		true,                               // enabled
		"ENC_USERKEY",                      // user_key_enc (non-empty)
		"ENC_TOKEN",                        // api_token_enc (non-empty)
		"iphone",                           // device
		2,                                  // priority
		"siren",                            // sound
		verified,                           // verified_at
		[]byte(`{"security_alerts":true}`), // notifications JSON
	)
	mock.ExpectQuery("FROM user_settings").
		WithArgs("user-2").
		WillReturnRows(rows)

	s := NewPushoverService(func() *sql.DB { return db }, nil)
	cfg, err := s.GetPushoverConfig(context.Background(), "user-2")
	if err != nil {
		t.Fatalf("GetPushoverConfig returned error: %v", err)
	}
	if !cfg.Enabled {
		t.Error("Enabled should be true")
	}
	if cfg.Device != "iphone" {
		t.Errorf("Device = %q, want \"iphone\"", cfg.Device)
	}
	if cfg.Priority != 2 {
		t.Errorf("Priority = %d, want 2", cfg.Priority)
	}
	if cfg.Sound != "siren" {
		t.Errorf("Sound = %q, want \"siren\"", cfg.Sound)
	}
	if cfg.VerifiedAt == nil || !cfg.VerifiedAt.Equal(verified) {
		t.Errorf("VerifiedAt = %v, want %v", cfg.VerifiedAt, verified)
	}
	// Critical security behavior: encrypted keys must be replaced with the
	// masking sentinel, never returned as plaintext or ciphertext.
	if cfg.UserKey != "********" {
		t.Errorf("UserKey = %q, want masked sentinel", cfg.UserKey)
	}
	if cfg.APIToken != "********" {
		t.Errorf("APIToken = %q, want masked sentinel", cfg.APIToken)
	}
	if got, ok := cfg.Notifications["security_alerts"]; !ok || got != true {
		t.Errorf("notifications[security_alerts] = %v (ok=%v), want true", got, ok)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

// TestGetPushoverConfig_NullKeys verifies that when the encrypted key columns
// are SQL NULL, the masking sentinel is NOT applied (keys remain empty).
func TestGetPushoverConfig_NullKeys_NoMask(t *testing.T) {
	t.Parallel()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	rows := sqlmock.NewRows(pushoverConfigColumns).AddRow(
		false,        // enabled
		nil,          // user_key_enc NULL
		nil,          // api_token_enc NULL
		nil,          // device NULL
		0,            // priority
		"pushover",   // sound
		nil,          // verified_at NULL
		[]byte(`{}`), // notifications
	)
	mock.ExpectQuery("FROM user_settings").
		WithArgs("user-3").
		WillReturnRows(rows)

	s := NewPushoverService(func() *sql.DB { return db }, nil)
	cfg, err := s.GetPushoverConfig(context.Background(), "user-3")
	if err != nil {
		t.Fatalf("GetPushoverConfig returned error: %v", err)
	}
	if cfg.UserKey != "" {
		t.Errorf("UserKey = %q, want empty (NULL key)", cfg.UserKey)
	}
	if cfg.APIToken != "" {
		t.Errorf("APIToken = %q, want empty (NULL token)", cfg.APIToken)
	}
	if cfg.Device != "" {
		t.Errorf("Device = %q, want empty (NULL device)", cfg.Device)
	}
	if cfg.VerifiedAt != nil {
		t.Errorf("VerifiedAt = %v, want nil (NULL)", cfg.VerifiedAt)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

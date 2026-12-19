package main

import (
	"database/sql"
	"encoding/json"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// API responses must never carry the provider keys.
func TestThreatIntelRedactedSettings(t *testing.T) {
	s := &ThreatIntelService{settings: &ThreatIntelSettings{
		AbuseIPDBApiKey: strings.Repeat("a", 76) + "wxyz", AbuseIPDBEnabled: true,
		OTXApiKey: "", CacheTTLHours: 24,
	}}
	v := s.RedactedSettings()
	raw, _ := json.Marshal(v)
	if strings.Contains(string(raw), strings.Repeat("a", 20)) {
		t.Fatalf("key leaked: %s", raw)
	}
	if !v.AbuseIPDBKeySet || v.AbuseIPDBKeyHint != "...wxyz" || v.OTXKeySet {
		t.Fatalf("view %+v", v)
	}
}

// An empty key keeps the stored one; a new key is written.
func TestThreatIntelUpdateSettings_EmptyKeyKeepsStored(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	empty, on := "", true
	mock.ExpectExec(`UPDATE threat_intel_settings SET abuseipdb_enabled = \$1 WHERE id = 1`).
		WithArgs(true).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`FROM threat_intel_settings`).WillReturnError(errColumnMissing)
	svc := &ThreatIntelService{getDB: func() *sql.DB { return db }}
	if err := svc.UpdateSettings(t.Context(), &ThreatIntelSettingsRequest{AbuseIPDBApiKey: &empty, AbuseIPDBEnabled: &on}); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

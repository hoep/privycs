package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// d1NotiHealMoniMockDB returns a fresh *sql.DB backed by sqlmock with no
// expectations registered, so any query issued against it errors.
func d1NotiHealMoniMockDB(t *testing.T) *sql.DB {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestD1NotiHealMoni_getEffectiveConfig_noThresholdServiceReturnsConfig(t *testing.T) {
	db := d1NotiHealMoniMockDB(t)
	cfg := HealthMonitorConfig{CertWarningDays: 42}
	h := NewHealthMonitor(func() *sql.DB { return db }, nil, cfg)

	got := h.getEffectiveConfig(context.Background())
	if got.CertWarningDays != 42 {
		t.Fatalf("expected fallback config with CertWarningDays=42, got %+v", got)
	}
}

func TestD1NotiHealMoni_getEffectiveConfig_dbErrorFallsBackToConfig(t *testing.T) {
	db := d1NotiHealMoniMockDB(t)
	cfg := HealthMonitorConfig{CertWarningDays: 7}
	h := NewHealthMonitor(func() *sql.DB { return db }, nil, cfg)
	h.thresholdService = NewNotificationThresholdService(func() *sql.DB { return db })

	got := h.getEffectiveConfig(context.Background())
	if got.CertWarningDays != 7 {
		t.Fatalf("expected fallback config with CertWarningDays=7 on GetOldestAdminID DB error, got %+v", got)
	}
}

func TestD1NotiHealMoni_checkCertificates_dbErrorNoPanic(t *testing.T) {
	db := d1NotiHealMoniMockDB(t)
	h := NewHealthMonitor(func() *sql.DB { return db }, nil, DefaultHealthMonitorConfig())

	// ListActiveCertsRows errors against the unmatched mock; checkCertificates
	// must log and return without panicking.
	h.checkCertificates()
}

func TestD1NotiHealMoni_shouldSuppressFlapping_nilDetectorReturnsFalse(t *testing.T) {
	db := d1NotiHealMoniMockDB(t)
	h := NewHealthMonitor(func() *sql.DB { return db }, nil, DefaultHealthMonitorConfig())

	if h.shouldSuppressFlapping("src-1", "agent", "disconnect") {
		t.Fatalf("expected false when flappingDetector is nil")
	}
}

func TestD1NotiHealMoni_shouldSuppressFlapping_dbErrorReturnsFalse(t *testing.T) {
	db := d1NotiHealMoniMockDB(t)
	h := NewHealthMonitor(func() *sql.DB { return db }, nil, DefaultHealthMonitorConfig())
	thresholdService := NewNotificationThresholdService(func() *sql.DB { return db })
	h.flappingDetector = NewFlappingDetector(func() *sql.DB { return db }, thresholdService)

	if h.shouldSuppressFlapping("src-1", "agent", "disconnect") {
		t.Fatalf("expected false when GetOldestAdminID errors against the unmatched mock")
	}
}

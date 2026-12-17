package main

// Tests for notification_threshold_service.go. All 13 funcs were 0%%.
// Mix of pure-data preset getters + DB CRUD + FlappingDetector stateful
// logic.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newThresholdServiceForTest(t *testing.T) (*NotificationThresholdService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewNotificationThresholdService(func() *sql.DB { return db }), mock
}

// 31-col SELECT used by GetThresholds.
var thresholdCols = []string{
	"id", "user_id", "preset_name",
	"agent_disconnect_threshold_seconds", "agent_reconnect_cooldown_seconds",
	"agent_flap_protection_enabled", "agent_flap_window_seconds", "agent_flap_threshold_count",
	"vpn_metrics_stale_threshold_seconds", "vpn_metrics_failure_count",
	"vpn_high_latency_threshold_ms", "vpn_packet_loss_threshold_percent",
	"cert_warning_days", "cert_critical_days", "cert_check_interval_hours",
	"cpu_warning_threshold_percent", "cpu_critical_threshold_percent",
	"memory_warning_threshold_percent", "memory_critical_threshold_percent",
	"disk_warning_threshold_percent", "disk_critical_threshold_percent",
	"brute_force_attempt_threshold", "brute_force_window_minutes",
	"notification_cooldown_minutes", "min_severity",
	"escalation_enabled", "escalation_tier2_count", "escalation_tier3_count", "escalation_window_minutes",
	"event_type_overrides", "created_at", "updated_at",
}

func thresholdRow(userID string) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(thresholdCols).AddRow(
		1, userID, "balanced",
		180, 300,
		true, 300, 3,
		180, 3,
		200, 10,
		30, 7, 24,
		90, 95,
		90, 95,
		85, 95,
		5, 15,
		15, "warning",
		true, 3, 5, 15,
		[]byte(`{"agent_disconnected":{"cooldown":60}}`),
		now, now,
	)
}

// ============================================================================
// Constructor
// ============================================================================

func TestNewNotificationThresholdService(t *testing.T) {
	t.Parallel()
	s, _ := newThresholdServiceForTest(t)
	if s == nil || s.cache == nil || s.lastCacheTime == nil {
		t.Fatal("constructor did not initialise")
	}
	if s.cacheExpiry != 5*time.Minute {
		t.Errorf("cacheExpiry = %v", s.cacheExpiry)
	}
}

// ============================================================================
// GetThresholds -- DB hit + cache + auto-create-default
// ============================================================================

func TestThresholdService_GetThresholds_HappyDBHit(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	mock.ExpectQuery(`FROM notification_thresholds\s+WHERE user_id IS NOT DISTINCT FROM NULLIF\(\$1, ''\)`).
		WithArgs("user-1").
		WillReturnRows(thresholdRow("user-1"))
	got, err := s.GetThresholds(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.UserID != "user-1" || got.PresetName != "balanced" {
		t.Errorf("got = %+v", got)
	}
	if got.EventTypeOverrides == nil {
		t.Error("EventTypeOverrides should be unmarshalled")
	}
}

func TestThresholdService_GetThresholds_CacheHit(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	// First call hits DB.
	mock.ExpectQuery(`FROM notification_thresholds`).
		WillReturnRows(thresholdRow("user-1"))
	first, err := s.GetThresholds(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	// Second call within cacheExpiry must skip the DB (no further mock
	// expectation queued).
	second, err := s.GetThresholds(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Error("cache should return the same pointer")
	}
}

func TestThresholdService_GetThresholds_AutoCreateOnErrNoRows(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	// First SELECT misses -> CreateDefaultThresholds fires INSERT.
	mock.ExpectQuery(`FROM notification_thresholds`).WillReturnError(sql.ErrNoRows)
	now := time.Now()
	mock.ExpectQuery(`INSERT INTO notification_thresholds.*RETURNING id, created_at, updated_at`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, now, now))
	got, err := s.GetThresholds(context.Background(), "new-user")
	if err != nil {
		t.Fatal(err)
	}
	if got.UserID != "new-user" || got.PresetName != "balanced" {
		t.Errorf("got = %+v", got)
	}
}

func TestThresholdService_GetThresholds_DBError(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	mock.ExpectQuery(`FROM notification_thresholds`).WillReturnError(errors.New("boom"))
	if _, err := s.GetThresholds(context.Background(), "user-1"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// CreateDefaultThresholds (also exercised transitively by AutoCreate above)
// ============================================================================

func TestThresholdService_CreateDefaultThresholds_DBError(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	mock.ExpectQuery(`INSERT INTO notification_thresholds`).WillReturnError(errors.New("boom"))
	if _, err := s.CreateDefaultThresholds(context.Background(), "user-1"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// UpdateThresholds -- 29-arg UPDATE + cache invalidation
// ============================================================================

func TestThresholdService_UpdateThresholds_Happy(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	primeThresholdCache(s, "user-1")
	mock.ExpectExec(`UPDATE notification_thresholds SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	tlds := s.getBalancedDefaults()
	tlds.UserID = "user-1"
	if err := s.UpdateThresholds(context.Background(), "user-1", tlds); err != nil {
		t.Fatal(err)
	}
}

func TestThresholdService_UpdateThresholds_InvalidatesCache(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	// Pre-populate cache.
	s.cacheMutex.Lock()
	s.cache["user-1"] = &NotificationThresholds{UserID: "user-1"}
	s.lastCacheTime["user-1"] = time.Now()
	s.cacheMutex.Unlock()
	mock.ExpectExec(`UPDATE notification_thresholds`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := s.UpdateThresholds(context.Background(), "user-1", s.getBalancedDefaults()); err != nil {
		t.Fatal(err)
	}
	// Cache for user-1 should be evicted.
	s.cacheMutex.RLock()
	defer s.cacheMutex.RUnlock()
	if _, exists := s.cache["user-1"]; exists {
		t.Error("cache should be invalidated after UpdateThresholds")
	}
}

func TestThresholdService_UpdateThresholds_DBError(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	mock.ExpectExec(`UPDATE notification_thresholds`).WillReturnError(errors.New("boom"))
	if err := s.UpdateThresholds(context.Background(), "u", s.getBalancedDefaults()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// ApplyPreset -- 3 preset branches + UpdateThresholds + follow-up GetThresholds
// ============================================================================

func TestThresholdService_ApplyPreset_Relaxed(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	primeThresholdCache(s, "user-1")
	mock.ExpectExec(`UPDATE notification_thresholds`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`FROM notification_thresholds`).
		WillReturnRows(thresholdRow("user-1"))
	got, err := s.ApplyPreset(context.Background(), "user-1", PresetRelaxed)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("nil thresholds returned")
	}
}

func TestThresholdService_ApplyPreset_Aggressive(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	primeThresholdCache(s, "user-1")
	mock.ExpectExec(`UPDATE notification_thresholds`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`FROM notification_thresholds`).
		WillReturnRows(thresholdRow("user-1"))
	if _, err := s.ApplyPreset(context.Background(), "user-1", PresetAggressive); err != nil {
		t.Fatal(err)
	}
}

func TestThresholdService_ApplyPreset_DefaultBranchIsBalanced(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	primeThresholdCache(s, "user-1")
	mock.ExpectExec(`UPDATE notification_thresholds`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`FROM notification_thresholds`).
		WillReturnRows(thresholdRow("user-1"))
	// Unknown preset -> falls through to balanced default branch.
	if _, err := s.ApplyPreset(context.Background(), "user-1", "unknown"); err != nil {
		t.Fatal(err)
	}
}

func TestThresholdService_ApplyPreset_UpdateError(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	primeThresholdCache(s, "user-1")
	mock.ExpectExec(`UPDATE notification_thresholds`).WillReturnError(errors.New("boom"))
	if _, err := s.ApplyPreset(context.Background(), "u", PresetBalanced); err == nil {
		t.Fatal("expected error from UpdateThresholds")
	}
}

// ============================================================================
// GetPresets (pure function)
// ============================================================================

func TestThresholdService_GetPresets(t *testing.T) {
	t.Parallel()
	s, _ := newThresholdServiceForTest(t)
	got := s.GetPresets()
	if len(got) != 3 {
		t.Fatalf("len = %d want 3", len(got))
	}
	wantNames := map[string]bool{"relaxed": false, "balanced": false, "aggressive": false}
	for _, p := range got {
		name := p["name"].(string)
		if _, ok := wantNames[name]; ok {
			wantNames[name] = true
		}
	}
	for name, found := range wantNames {
		if !found {
			t.Errorf("preset %q missing", name)
		}
	}
}

// ============================================================================
// Pure preset getters -- verify documented thresholds (regression guards)
// ============================================================================

func TestThresholdService_getBalancedDefaults(t *testing.T) {
	t.Parallel()
	s, _ := newThresholdServiceForTest(t)
	d := s.getBalancedDefaults()
	if d.PresetName != "balanced" {
		t.Errorf("PresetName = %q", d.PresetName)
	}
	if d.AgentDisconnectThresholdSeconds != 180 || d.CertWarningDays != 30 {
		t.Errorf("balanced numbers wrong: %+v", d)
	}
	if d.EventTypeOverrides == nil {
		t.Error("EventTypeOverrides must be initialised to non-nil map")
	}
}

func TestThresholdService_getRelaxedDefaults(t *testing.T) {
	t.Parallel()
	s, _ := newThresholdServiceForTest(t)
	d := s.getRelaxedDefaults()
	if d.PresetName != "relaxed" {
		t.Errorf("PresetName = %q", d.PresetName)
	}
	// Relaxed has LONGER thresholds than balanced.
	if d.AgentDisconnectThresholdSeconds < s.getBalancedDefaults().AgentDisconnectThresholdSeconds {
		t.Error("relaxed should have >= balanced thresholds")
	}
}

func TestThresholdService_getAggressiveDefaults(t *testing.T) {
	t.Parallel()
	s, _ := newThresholdServiceForTest(t)
	d := s.getAggressiveDefaults()
	if d.PresetName != "aggressive" {
		t.Errorf("PresetName = %q", d.PresetName)
	}
	// Aggressive has SHORTER thresholds than balanced.
	if d.AgentDisconnectThresholdSeconds > s.getBalancedDefaults().AgentDisconnectThresholdSeconds {
		t.Error("aggressive should have <= balanced thresholds")
	}
}

// ============================================================================
// FlappingDetector
// ============================================================================

func TestNewFlappingDetector(t *testing.T) {
	t.Parallel()
	s, _ := newThresholdServiceForTest(t)
	fd := NewFlappingDetector(s.getDB, s)
	if fd == nil || fd.getDB == nil || fd.thresholdService == nil {
		t.Fatal("constructor not wired correctly")
	}
}

// 8-col SELECT used by RecordStateChange.
var flapTrackerCols = []string{
	"source_id", "source_type", "event_type", "state_changes",
	"first_change_at", "last_change_at", "is_flapping", "flap_suppressed_until",
}

func TestFlappingDetector_RecordStateChange_GetThresholdsError(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	fd := NewFlappingDetector(s.getDB, s)
	// GetThresholds fails.
	mock.ExpectQuery(`FROM notification_thresholds`).WillReturnError(errors.New("boom"))
	if _, _, err := fd.RecordStateChange(context.Background(), "u", "a-1", "agent", "disconnect"); err == nil {
		t.Fatal("expected error")
	}
}

func TestFlappingDetector_RecordStateChange_DisabledReturnsNoSuppress(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	fd := NewFlappingDetector(s.getDB, s)
	// Return thresholds with AgentFlapProtectionEnabled=false.
	now := time.Now()
	rows := sqlmock.NewRows(thresholdCols).AddRow(
		1, "u", "balanced",
		180, 300,
		false /* DISABLED */, 300, 3, // <-- flap protection off
		180, 3, 200, 10,
		30, 7, 24, 90, 95, 90, 95, 85, 95,
		5, 15, 15, "warning",
		true, 3, 5, 15,
		[]byte(`{}`), now, now,
	)
	mock.ExpectQuery(`FROM notification_thresholds`).WillReturnRows(rows)
	suppressed, reason, err := fd.RecordStateChange(context.Background(), "u", "a-1", "agent", "disconnect")
	if err != nil {
		t.Fatal(err)
	}
	if suppressed {
		t.Errorf("must NOT suppress when flap protection disabled, got suppressed=true reason=%q", reason)
	}
}

func TestFlappingDetector_RecordStateChange_FirstStateChange(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	fd := NewFlappingDetector(s.getDB, s)
	// GetThresholds (flap protection enabled by default)
	mock.ExpectQuery(`FROM notification_thresholds`).WillReturnRows(thresholdRow("u"))
	// flap_tracker lookup -> not found
	mock.ExpectQuery(`FROM notification_flap_tracker`).
		WillReturnError(sql.ErrNoRows)
	// INSERT new tracker row
	mock.ExpectExec(`INSERT INTO notification_flap_tracker`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	suppressed, _, err := fd.RecordStateChange(context.Background(), "u", "a-1", "agent", "disconnect")
	if err != nil {
		t.Fatal(err)
	}
	if suppressed {
		t.Error("first state change should not suppress")
	}
}

func TestFlappingDetector_RecordStateChange_InsertError(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	fd := NewFlappingDetector(s.getDB, s)
	mock.ExpectQuery(`FROM notification_thresholds`).WillReturnRows(thresholdRow("u"))
	mock.ExpectQuery(`FROM notification_flap_tracker`).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO notification_flap_tracker`).
		WillReturnError(errors.New("boom"))
	if _, _, err := fd.RecordStateChange(context.Background(), "u", "a-1", "agent", "disconnect"); err == nil {
		t.Fatal("expected error")
	}
}

func TestFlappingDetector_RecordStateChange_CurrentlySuppressed(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	fd := NewFlappingDetector(s.getDB, s)
	mock.ExpectQuery(`FROM notification_thresholds`).WillReturnRows(thresholdRow("u"))
	// Existing tracker with flap_suppressed_until in the future.
	future := time.Now().Add(5 * time.Minute)
	mock.ExpectQuery(`FROM notification_flap_tracker`).
		WillReturnRows(sqlmock.NewRows(flapTrackerCols).
			AddRow("a-1", "agent", "disconnect", 5, time.Now().Add(-1*time.Minute),
				time.Now(), true, future))
	suppressed, reason, err := fd.RecordStateChange(context.Background(), "u", "a-1", "agent", "disconnect")
	if err != nil {
		t.Fatal(err)
	}
	if !suppressed || reason != "flapping" {
		t.Errorf("currently-suppressed should return flapping, got suppressed=%v reason=%q",
			suppressed, reason)
	}
}

func TestFlappingDetector_RecordStateChange_ResetOutsideWindow(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	fd := NewFlappingDetector(s.getDB, s)
	mock.ExpectQuery(`FROM notification_thresholds`).WillReturnRows(thresholdRow("u"))
	// Existing tracker with first_change_at well outside the 300s window.
	oldFirstChange := time.Now().Add(-1 * time.Hour)
	mock.ExpectQuery(`FROM notification_flap_tracker`).
		WillReturnRows(sqlmock.NewRows(flapTrackerCols).
			AddRow("a-1", "agent", "disconnect", 10, oldFirstChange,
				time.Now(), false, nil))
	// Reset triggers UPDATE.
	mock.ExpectExec(`UPDATE notification_flap_tracker\s+SET state_changes = 1`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	suppressed, _, err := fd.RecordStateChange(context.Background(), "u", "a-1", "agent", "disconnect")
	if err != nil {
		t.Fatal(err)
	}
	if suppressed {
		t.Error("reset should not suppress")
	}
}

func TestFlappingDetector_RecordStateChange_IncrementsAndDetectsFlap(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	fd := NewFlappingDetector(s.getDB, s)
	mock.ExpectQuery(`FROM notification_thresholds`).WillReturnRows(thresholdRow("u"))
	// Existing tracker within window with state_changes=2 (threshold=3 from
	// thresholdRow). New count = 3 -> isFlapping = true.
	mock.ExpectQuery(`FROM notification_flap_tracker`).
		WillReturnRows(sqlmock.NewRows(flapTrackerCols).
			AddRow("a-1", "agent", "disconnect", 2, time.Now().Add(-2*time.Minute),
				time.Now(), false, nil))
	mock.ExpectExec(`UPDATE notification_flap_tracker\s+SET state_changes = \$3`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	suppressed, reason, err := fd.RecordStateChange(context.Background(), "u", "a-1", "agent", "disconnect")
	if err != nil {
		t.Fatal(err)
	}
	if !suppressed || reason != "flapping" {
		t.Errorf("3rd state change in window should trigger flap, got suppressed=%v reason=%q",
			suppressed, reason)
	}
}

// ============================================================================
// ClearFlappingState
// ============================================================================

func TestFlappingDetector_ClearFlappingState_Happy(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	fd := NewFlappingDetector(s.getDB, s)
	mock.ExpectExec(`DELETE FROM notification_flap_tracker`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := fd.ClearFlappingState(context.Background(), "u", "a-1", "agent"); err != nil {
		t.Fatal(err)
	}
}

func TestFlappingDetector_ClearFlappingState_DBError(t *testing.T) {
	t.Parallel()
	s, mock := newThresholdServiceForTest(t)
	fd := NewFlappingDetector(s.getDB, s)
	mock.ExpectExec(`DELETE FROM notification_flap_tracker`).
		WillReturnError(errors.New("boom"))
	if err := fd.ClearFlappingState(context.Background(), "u", "a-1", "agent"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// ToHealthMonitorConfig (pure mapping)
// ============================================================================

func TestNotificationThresholds_ToHealthMonitorConfig(t *testing.T) {
	t.Parallel()
	tlds := &NotificationThresholds{
		VPNMetricsStaleThresholdSeconds: 120,
		AgentDisconnectThresholdSeconds: 60,
		CertCheckIntervalHours:          12,
		CertWarningDays:                 30,
		CPUWarningThresholdPercent:      85,
		MemoryWarningThresholdPercent:   90,
		DiskWarningThresholdPercent:     80,
	}
	cfg := tlds.ToHealthMonitorConfig()
	// Check interval fields use fixed durations.
	if cfg.VPNMetricsCheckInterval != 30*time.Second {
		t.Errorf("VPNMetricsCheckInterval = %v", cfg.VPNMetricsCheckInterval)
	}
	if cfg.AgentStaleThreshold != 60*time.Second {
		t.Errorf("AgentStaleThreshold = %v", cfg.AgentStaleThreshold)
	}
	if cfg.CertCheckInterval != 12*time.Hour {
		t.Errorf("CertCheckInterval = %v", cfg.CertCheckInterval)
	}
	if cfg.CPUWarningThreshold != 85.0 {
		t.Errorf("CPUWarningThreshold = %v", cfg.CPUWarningThreshold)
	}
}

// primeThresholdCache marks the user's row as existing, so UpdateThresholds
// does not load it first.
func primeThresholdCache(s *NotificationThresholdService, userID string) {
	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()
	s.cache[userID] = &NotificationThresholds{UserID: userID}
	s.lastCacheTime[userID] = time.Now()
}

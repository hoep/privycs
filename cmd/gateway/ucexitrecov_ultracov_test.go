package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// UcExitRecovNewWorker verifies constructor defaults.
func UcExitRecovNewWorker(t *testing.T) *ExitRecoveryWorker {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewExitRecoveryWorker(db)
}

func TestUcExitRecovNewExitRecoveryWorkerDefaults(t *testing.T) {
	erw := UcExitRecovNewWorker(t)
	if erw == nil {
		t.Fatal("nil worker")
	}
	if erw.maxRetries != 3 {
		t.Errorf("maxRetries = %d, want 3", erw.maxRetries)
	}
	if erw.retryInterval != 2*time.Minute {
		t.Errorf("retryInterval = %v, want 2m", erw.retryInterval)
	}
	if erw.cooldownPeriod != 15*time.Minute {
		t.Errorf("cooldownPeriod = %v, want 15m", erw.cooldownPeriod)
	}
	if erw.recoveryAttempts == nil {
		t.Error("recoveryAttempts map not initialized")
	}
	if erw.stopChan == nil {
		t.Error("stopChan not initialized")
	}
	if len(erw.recoveryAttempts) != 0 {
		t.Errorf("expected empty attempts, got %d", len(erw.recoveryAttempts))
	}
}

// TestUcExitRecovGetRecoveryStats populates the attempts map with the three
// distinct states (idle, in-recovery, in-cooldown) and asserts the aggregation.
func TestUcExitRecovGetRecoveryStats(t *testing.T) {
	erw := UcExitRecovNewWorker(t)
	erw.recoveryAttempts["wireguard:idle"] = &RecoveryAttempt{ExitType: "wireguard", PeerName: "idle", Attempts: 0}
	erw.recoveryAttempts["wireguard:active"] = &RecoveryAttempt{ExitType: "wireguard", PeerName: "active", Attempts: 2}
	erw.recoveryAttempts["openvpn:cool"] = &RecoveryAttempt{ExitType: "openvpn", PeerName: "cool", Attempts: 3, InCooldown: true}

	stats := erw.GetRecoveryStats()
	if got := stats["tracked_exits"].(int); got != 3 {
		t.Errorf("tracked_exits = %d, want 3", got)
	}
	if got := stats["in_recovery"].(int); got != 1 {
		t.Errorf("in_recovery = %d, want 1", got)
	}
	if got := stats["in_cooldown"].(int); got != 1 {
		t.Errorf("in_cooldown = %d, want 1", got)
	}
	if got := stats["max_retries"].(int); got != 3 {
		t.Errorf("max_retries = %d, want 3", got)
	}
}

func TestUcExitRecovGetRecoveryStatsEmpty(t *testing.T) {
	erw := UcExitRecovNewWorker(t)
	stats := erw.GetRecoveryStats()
	if stats["tracked_exits"].(int) != 0 || stats["in_recovery"].(int) != 0 || stats["in_cooldown"].(int) != 0 {
		t.Errorf("expected all-zero stats, got %+v", stats)
	}
}

// TestUcExitRecovGetOfflineWireGuardExitsSuccess drives the WG offline query via
// sqlmock and asserts the rows are mapped into ExitHealth records with the
// wireguard exit type.
func TestUcExitRecovGetOfflineWireGuardExitsSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM wireguard_peers wp.+interface_role = 'overlay_providers'.+health_status IN \('offline', 'unhealthy'\)`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "network_namespace", "health_status", "is_connected"}).
			AddRow(7, "peerA", "ns-a", "offline", false).
			AddRow(8, "peerB", "ns-b", "unhealthy", false))

	erw := &ExitRecoveryWorker{db: db}
	exits, err := erw.getOfflineWireGuardExits(context.Background())
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(exits) != 2 {
		t.Fatalf("expected 2 exits, got %d", len(exits))
	}
	if exits[0].ExitType != "wireguard" || exits[0].PeerName != "peerA" || exits[0].Namespace != "ns-a" {
		t.Errorf("unexpected first exit: %+v", exits[0])
	}
	if exits[1].ID != 8 || exits[1].CurrentStatus != "unhealthy" {
		t.Errorf("unexpected second exit: %+v", exits[1])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestUcExitRecovGetOfflineWireGuardExitsError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM wireguard_peers wp`).WillReturnError(errors.New("wg query boom"))

	erw := &ExitRecoveryWorker{db: db}
	exits, err := erw.getOfflineWireGuardExits(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if exits != nil {
		t.Errorf("expected nil exits on error, got %+v", exits)
	}
}

// TestUcExitRecovGetOfflineOpenVPNExitsSuccess drives the OpenVPN offline query.
func TestUcExitRecovGetOfflineOpenVPNExitsSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_overlay_exits\s+WHERE network_namespace IS NOT NULL.+health_status IN \('offline', 'unhealthy'\)`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "exit_name", "network_namespace", "health_status", "is_active"}).
			AddRow(3, "ovpnExit", "ns-o", "offline", true))

	erw := &ExitRecoveryWorker{db: db}
	exits, err := erw.getOfflineOpenVPNExits(context.Background())
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(exits) != 1 {
		t.Fatalf("expected 1 exit, got %d", len(exits))
	}
	if exits[0].ExitType != "openvpn" || exits[0].PeerName != "ovpnExit" || exits[0].Namespace != "ns-o" {
		t.Errorf("unexpected exit: %+v", exits[0])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestUcExitRecovGetOfflineOpenVPNExitsError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_overlay_exits`).WillReturnError(errors.New("ovpn query boom"))

	erw := &ExitRecoveryWorker{db: db}
	exits, err := erw.getOfflineOpenVPNExits(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if exits != nil {
		t.Errorf("expected nil exits on error, got %+v", exits)
	}
}

// TestUcExitRecovTriggerRecoveryCooldownActive verifies an attempt still inside
// its cooldown window is left untouched (early return, no state mutation).
func TestUcExitRecovTriggerRecoveryCooldownActive(t *testing.T) {
	erw := UcExitRecovNewWorker(t)
	key := "wireguard:coolpeer"
	erw.recoveryAttempts[key] = &RecoveryAttempt{
		ExitType:    "wireguard",
		PeerName:    "coolpeer",
		Attempts:    3,
		InCooldown:  true,
		LastAttempt: time.Now(),
	}

	erw.TriggerRecovery("wireguard", "coolpeer", "ns")

	got := erw.recoveryAttempts[key]
	if !got.InCooldown {
		t.Error("expected attempt to stay in cooldown")
	}
	if got.Attempts != 3 {
		t.Errorf("attempts mutated: got %d, want 3", got.Attempts)
	}
}

// TestUcExitRecovTriggerRecoveryMaxRetries verifies reaching max retries flips
// the attempt into cooldown without spawning a recovery goroutine.
func TestUcExitRecovTriggerRecoveryMaxRetries(t *testing.T) {
	erw := UcExitRecovNewWorker(t)
	key := "wireguard:maxpeer"
	// Old LastAttempt so cooldown/retry-interval gates would otherwise pass;
	// Attempts == maxRetries and InCooldown false routes into the max-retries
	// branch which sets cooldown and returns before launching recovery.
	erw.recoveryAttempts[key] = &RecoveryAttempt{
		ExitType:    "wireguard",
		PeerName:    "maxpeer",
		Attempts:    3,
		InCooldown:  false,
		LastAttempt: time.Now().Add(-time.Hour),
	}

	erw.TriggerRecovery("wireguard", "maxpeer", "ns")

	got := erw.recoveryAttempts[key]
	if !got.InCooldown {
		t.Error("expected attempt to enter cooldown at max retries")
	}
}

// TestUcExitRecovTriggerRecoveryRetryTooQuick verifies a recent attempt below
// max retries returns early on the retry-interval gate.
func TestUcExitRecovTriggerRecoveryRetryTooQuick(t *testing.T) {
	erw := UcExitRecovNewWorker(t)
	key := "wireguard:quickpeer"
	erw.recoveryAttempts[key] = &RecoveryAttempt{
		ExitType:    "wireguard",
		PeerName:    "quickpeer",
		Attempts:    1,
		InCooldown:  false,
		LastAttempt: time.Now(),
	}

	erw.TriggerRecovery("wireguard", "quickpeer", "ns")

	got := erw.recoveryAttempts[key]
	if got.Attempts != 1 {
		t.Errorf("attempts should be unchanged on quick retry: got %d", got.Attempts)
	}
	if got.InCooldown {
		t.Error("should not be in cooldown on quick retry")
	}
}

// TestUcExitRecovTriggerRecoveryCooldownExpired verifies an expired cooldown is
// reset (InCooldown false, Attempts 0). A very large retryInterval keeps the
// retry-interval gate from launching a real recovery after the reset.
func TestUcExitRecovTriggerRecoveryCooldownExpired(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	erw := &ExitRecoveryWorker{
		db:               db,
		stopChan:         make(chan struct{}),
		recoveryAttempts: make(map[string]*RecoveryAttempt),
		maxRetries:       3,
		retryInterval:    1000 * time.Hour, // keeps the retry gate from firing recovery
		cooldownPeriod:   1 * time.Minute,
	}
	key := "wireguard:expiredpeer"
	erw.recoveryAttempts[key] = &RecoveryAttempt{
		ExitType:    "wireguard",
		PeerName:    "expiredpeer",
		Attempts:    3,
		InCooldown:  true,
		LastAttempt: time.Now().Add(-time.Hour), // well past the 1m cooldown
	}

	erw.TriggerRecovery("wireguard", "expiredpeer", "ns")

	got := erw.recoveryAttempts[key]
	if got.InCooldown {
		t.Error("expected cooldown to be cleared after expiry")
	}
	if got.Attempts != 0 {
		t.Errorf("expected attempts reset to 0, got %d", got.Attempts)
	}
}

// TestUcExitRecovTriggerRecoveryNewAttempt verifies a first-seen exit is
// registered in the tracking map. maxRetries=0 forces the max-retries branch so
// no recovery goroutine is launched during the test.
func TestUcExitRecovTriggerRecoveryNewAttempt(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	erw := &ExitRecoveryWorker{
		db:               db,
		stopChan:         make(chan struct{}),
		recoveryAttempts: make(map[string]*RecoveryAttempt),
		maxRetries:       0,
		retryInterval:    2 * time.Minute,
		cooldownPeriod:   15 * time.Minute,
	}

	erw.TriggerRecovery("openvpn", "freshpeer", "ns-fresh")

	got, ok := erw.recoveryAttempts["openvpn:freshpeer"]
	if !ok {
		t.Fatal("expected new attempt to be tracked")
	}
	if got.ExitType != "openvpn" || got.PeerName != "freshpeer" || got.Namespace != "ns-fresh" {
		t.Errorf("unexpected attempt fields: %+v", got)
	}
	if !got.InCooldown {
		t.Error("expected immediate cooldown with maxRetries=0")
	}
}

// TestUcExitRecovCheckAndRecoverExits drives the full periodic check with mocked
// offline rows for both protocols. maxRetries=0 makes every TriggerRecovery land
// in the cooldown branch, so the loop is exercised without launching recovery.
func TestUcExitRecovCheckAndRecoverExits(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM wireguard_peers wp`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name", "network_namespace", "health_status", "is_connected"}).
			AddRow(1, "wgExit", "ns-wg", "offline", false))
	mock.ExpectQuery(`(?s)FROM openvpn_overlay_exits`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "exit_name", "network_namespace", "health_status", "is_active"}).
			AddRow(2, "ovpnExit", "ns-ov", "unhealthy", true))

	erw := &ExitRecoveryWorker{
		db:               db,
		stopChan:         make(chan struct{}),
		recoveryAttempts: make(map[string]*RecoveryAttempt),
		maxRetries:       0,
		retryInterval:    2 * time.Minute,
		cooldownPeriod:   15 * time.Minute,
	}

	erw.checkAndRecoverExits()

	stats := erw.GetRecoveryStats()
	if got := stats["tracked_exits"].(int); got != 2 {
		t.Errorf("tracked_exits = %d, want 2", got)
	}
	if got := stats["in_cooldown"].(int); got != 2 {
		t.Errorf("in_cooldown = %d, want 2", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcExitRecovRecoverExitsEmptyNamespace covers the guard clauses in the
// per-protocol recovery helpers: an empty namespace short-circuits to false
// without executing any privileged commands.
func TestUcExitRecovRecoverExitsEmptyNamespace(t *testing.T) {
	erw := UcExitRecovNewWorker(t)
	if erw.recoverWireGuardExit("peer", "") {
		t.Error("recoverWireGuardExit with empty namespace should return false")
	}
	if erw.recoverOpenVPNExit("exit", "") {
		t.Error("recoverOpenVPNExit with empty namespace should return false")
	}
}

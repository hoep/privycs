//go:build integration

package main

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// TestFlowNotification drives the notification-dispatch DECISION path
// (event -> effective threshold -> recipients -> history) end-to-end against a
// REAL PostgreSQL container (no sqlmock).
//
// It exercises three real DB-backed decision sub-paths the production
// dispatcher relies on, and asserts the chosen outcome from the live DB:
//
//  1. EFFECTIVE THRESHOLD -- seed a notification_thresholds row whose value
//     differs from the code defaults, then drive
//     HealthMonitor.getEffectiveConfig (-> GetOldestAdminID ->
//     NotificationThresholdService.GetThresholds -> notification_thresholds
//     SELECT) and assert the DB value OVERRIDES the code default (the
//     getEffectiveConfig overriding behaviour noted in MEMORY.md).
//
//  2. RECIPIENT SELECTION -- seed two admins (one with the event category
//     toggled ON for email, one OFF) plus a non-admin, then drive the real
//     NotificationDispatcher.getUsersToNotify for a NotifyAll system event and
//     assert: only the two admins are selected (non-admin excluded), and the
//     per-category email toggle was parsed from the user_settings JSONB exactly
//     as stored.
//
//  3. HISTORY ROW -- drive the real NotificationDispatcher.logNotificationEvent
//     and assert the system_alerts_history row was written with the event's
//     type/severity/category/title.
//
// The actual outbound SEND (email/telegram/pushover/webhook) is EXTERNAL and is
// deliberately NOT exercised: the dispatcher is constructed with nil channel
// services, and the test calls the decision helpers (getUsersToNotify,
// logNotificationEvent, getEffectiveConfig) directly rather than handleEvent, so
// no network egress occurs. Only the container DB is touched.
func TestFlowNotification(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	// ---- Seed users -------------------------------------------------------
	// Two admins (oldest first so GetOldestAdminID is deterministic) and one
	// regular user that must be EXCLUDED from system-wide recipient selection.
	notifFlowSeedUser(t, db, "admin-old", "admin-old@example.com", "admin", time.Now().Add(-2*time.Hour))
	notifFlowSeedUser(t, db, "admin-new", "admin-new@example.com", "admin", time.Now().Add(-1*time.Hour))
	notifFlowSeedUser(t, db, "regular", "regular@example.com", "user", time.Now())

	// admin-old: email category server_status ON  -> should receive
	// admin-new: email category server_status OFF -> parsed as disabled
	// regular:   no settings row (and not admin anyway)
	notifFlowSeedUserSettings(t, db, "admin-old",
		`{"frequency": "immediate", "server_status": true,  "security_alerts": true}`)
	notifFlowSeedUserSettings(t, db, "admin-new",
		`{"frequency": "immediate", "server_status": false, "security_alerts": true}`)

	// ---- Sub-path 1: effective threshold overrides code default -----------
	// The checks read the system-wide thresholds (user_id NULL). 999s is
	// intentionally unlike any preset default (balanced=180, relaxed=300,
	// aggressive=90) and unlike the code DefaultHealthMonitorConfig (180s), so
	// a match proves the DB value won. The oldest admin's own row (which the
	// checks used before thresholds became system-wide) must no longer count.
	const customDisconnectSeconds = 999
	notifFlowSeedThresholds(t, db, "admin-old", 777)
	notifFlowSeedThresholds(t, db, SystemThresholdsKey, customDisconnectSeconds)

	thresholdSvc := NewNotificationThresholdService(g.dbManager.GetDB)
	hm := NewHealthMonitor(g.dbManager.GetDB, nil, DefaultHealthMonitorConfig())
	hm.SetThresholdService(thresholdSvc, nil)

	effective := hm.getEffectiveConfig(ctx)
	wantStale := time.Duration(customDisconnectSeconds) * time.Second
	if effective.AgentStaleThreshold != wantStale {
		t.Fatalf("effective AgentStaleThreshold: expected DB value %v to override code default %v, got %v",
			wantStale, DefaultHealthMonitorConfig().AgentStaleThreshold, effective.AgentStaleThreshold)
	}
	// Sanity: the override really differs from the code default we passed in.
	if effective.AgentStaleThreshold == DefaultHealthMonitorConfig().AgentStaleThreshold {
		t.Fatal("effective threshold equals code default; DB override did not take effect")
	}

	// Confirm the service itself read the seeded system row from the real DB.
	loaded, err := thresholdSvc.SystemThresholds(ctx)
	if err != nil {
		t.Fatalf("SystemThresholds: %v", err)
	}
	if loaded.AgentDisconnectThresholdSeconds != customDisconnectSeconds {
		t.Fatalf("loaded threshold: expected %d, got %d", customDisconnectSeconds, loaded.AgentDisconnectThresholdSeconds)
	}

	// ---- Sub-path 2: recipient selection from real DB --------------------
	dispatcher := NewNotificationDispatcher(g.dbManager.GetDB, nil, nil, nil, nil, nil)

	// A system-wide ServerStatus event (NotifyAll => fan out to all admins).
	event := NotificationEvent{
		Type:      EventAgentDisconnected,
		Severity:  SeverityCritical,
		Category:  CategoryServerStatus,
		Title:     "Agent Disconnected: flow-host",
		Message:   "integration flow test event",
		Source:    "flow-host",
		SourceID:  "agent-flow-01",
		Metadata:  map[string]interface{}{"agent_id": "agent-flow-01"},
		Timestamp: time.Now(),
		NotifyAll: true,
	}

	users, err := dispatcher.getUsersToNotify(event)
	if err != nil {
		t.Fatalf("getUsersToNotify: %v", err)
	}

	got := make(map[string]UserNotificationPrefs, len(users))
	for _, u := range users {
		got[u.UserID] = u
	}

	// Exactly the two admins are selected; the regular user is excluded.
	if len(users) != 2 {
		t.Fatalf("recipient selection: expected 2 admins, got %d (%v)", len(users), notifFlowUserIDs(users))
	}
	if _, ok := got["admin-old"]; !ok {
		t.Fatalf("recipient selection: admin-old missing (got %v)", notifFlowUserIDs(users))
	}
	if _, ok := got["admin-new"]; !ok {
		t.Fatalf("recipient selection: admin-new missing (got %v)", notifFlowUserIDs(users))
	}
	if _, ok := got["regular"]; ok {
		t.Fatal("recipient selection: non-admin 'regular' must NOT be selected for a system-wide event")
	}

	// Per-category email toggle parsed from the JSONB exactly as seeded.
	const emailServerStatusKey = "email_" + string(CategoryServerStatus)
	if enabled, ok := got["admin-old"].Categories[emailServerStatusKey]; !ok || !enabled {
		t.Fatalf("admin-old should have %s=true, got ok=%v enabled=%v", emailServerStatusKey, ok, enabled)
	}
	if enabled, ok := got["admin-new"].Categories[emailServerStatusKey]; !ok || enabled {
		t.Fatalf("admin-new should have %s=false, got ok=%v enabled=%v", emailServerStatusKey, ok, enabled)
	}
	// Both admins have a non-"never" email frequency => EmailEnabled derived true.
	if !got["admin-old"].EmailEnabled {
		t.Fatal("admin-old EmailEnabled should be true (frequency=immediate)")
	}

	// ---- Sub-path 3: history row written to real DB ----------------------
	dispatcher.logNotificationEvent(event)

	var histType, histSeverity, histCategory, histTitle string
	if err := db.QueryRowContext(ctx,
		`SELECT alert_type, severity, category, title
		   FROM system_alerts_history
		  WHERE alert_type = $1
		  ORDER BY created_at DESC
		  LIMIT 1`,
		string(event.Type),
	).Scan(&histType, &histSeverity, &histCategory, &histTitle); err != nil {
		t.Fatalf("system_alerts_history row not found for %q: %v", event.Type, err)
	}
	if histType != string(event.Type) {
		t.Fatalf("history alert_type: expected %q, got %q", event.Type, histType)
	}
	if histSeverity != string(event.Severity) {
		t.Fatalf("history severity: expected %q, got %q", event.Severity, histSeverity)
	}
	if histCategory != string(event.Category) {
		t.Fatalf("history category: expected %q, got %q", event.Category, histCategory)
	}
	if histTitle != event.Title {
		t.Fatalf("history title: expected %q, got %q", event.Title, histTitle)
	}
}

// notifFlowUserIDs extracts the user IDs from a recipient slice for diagnostics.
func notifFlowUserIDs(users []UserNotificationPrefs) []string {
	ids := make([]string, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.UserID)
	}
	return ids
}

// notifFlowSeedUser inserts a users row with an explicit created_at so
// GetOldestAdminID (ORDER BY created_at ASC) is deterministic across admins.
func notifFlowSeedUser(t *testing.T, db *sql.DB, id, email, role string, createdAt time.Time) {
	t.Helper()
	if _, err := db.Exec(
		`INSERT INTO users (id, email, role, is_active, created_at, updated_at)
		 VALUES ($1, $2, $3, true, $4, $4)`,
		id, email, role, createdAt,
	); err != nil {
		t.Fatalf("seed user %q: %v", id, err)
	}
}

// notifFlowSeedUserSettings inserts a user_settings row whose email_notifications
// JSONB carries the per-category toggles the dispatcher parses. pushover/
// telegram/webhook are left at their column defaults (disabled).
func notifFlowSeedUserSettings(t *testing.T, db *sql.DB, userID, emailNotifsJSON string) {
	t.Helper()
	if _, err := db.Exec(
		`INSERT INTO user_settings (user_id, email_notifications)
		 VALUES ($1, $2::jsonb)`,
		userID, emailNotifsJSON,
	); err != nil {
		t.Fatalf("seed user_settings %q: %v", userID, err)
	}
}

// notifFlowSeedThresholds inserts a notification_thresholds row for userID with a
// custom agent_disconnect_threshold_seconds; all other NOT NULL columns fall
// back to their schema defaults. This is the DB value getEffectiveConfig must
// surface over the code default.
// notifFlowSeedThresholds stores thresholds for userID; SystemThresholdsKey
// ("") stores the system-wide row.
func notifFlowSeedThresholds(t *testing.T, db *sql.DB, userID string, disconnectSeconds int) {
	t.Helper()
	if _, err := db.Exec(
		`INSERT INTO notification_thresholds (user_id, agent_disconnect_threshold_seconds)
		 VALUES (NULLIF($1, ''), $2)`,
		userID, disconnectSeconds,
	); err != nil {
		t.Fatalf("seed notification_thresholds %q: %v", userID, err)
	}
}

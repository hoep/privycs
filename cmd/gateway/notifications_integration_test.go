//go:build integration

package main

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNotificationQueries(t *testing.T) {
	g, db := newIntegrationGateway(t)
	getDB := func() *sql.DB { return db }
	ctx := context.Background()
	exec := func(query string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`DELETE FROM users WHERE role IN ('admin','superadmin')`)
	exec(`INSERT INTO users (id, email, role, is_active) VALUES
		('boss','boss@example.com','admin',true), ('gone','gone@example.com','admin',false)`)

	d := NewNotificationDispatcher(getDB, nil, nil, nil, nil, nil)
	users, err := d.getUsersToNotify(NotificationEvent{})
	if err != nil || len(users) != 1 || !users[0].EmailEnabled || !users[0].Categories["email_security_alerts"] {
		t.Fatalf("admins to notify: %+v %v", users, err)
	}
	exec(`INSERT INTO user_settings (user_id, telegram_enabled, email_notifications)
		VALUES ('boss', true, '{"frequency":"hourly","health_alerts":true}')`)

	// An unknown value is the caller's mistake and changes nothing.
	settings := NewUserSettingsAPI(getDB, g)
	save := func(handler http.HandlerFunc, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPatch, "/api/v1/user/settings", strings.NewReader(body))
		rec := httptest.NewRecorder()
		handler(rec, req.WithContext(context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "boss"})))
		return rec
	}
	for setting, value := range map[string]string{"language": "xx", "date_format": "D.M.", "timezone": "Europe/Atlantis"} {
		rec := save(settings.PatchUserSettings, `{"`+setting+`":"`+value+`"}`)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "'"+setting+"'") {
			t.Errorf("%s: %d %s", setting, rec.Code, rec.Body)
		}
	}
	if rec := save(settings.PatchUserSettings, `{"language":"de","timezone":"Europe/Berlin","time_format":"24h"}`); rec.Code != http.StatusOK {
		t.Errorf("settings: %d %s", rec.Code, rec.Body)
	}
	want := notificationReader{language: "de", timezone: "Europe/Berlin", dateFormat: "auto", timeFormat: "24h"}
	for _, who := range []string{"boss", "Boss@example.com"} {
		if got := loadNotificationReader(ctx, db, who); got == nil || *got != want {
			t.Errorf("%s reads %+v", who, got)
		}
	}
	if got := loadNotificationReader(ctx, db, "nobody"); got != nil {
		t.Errorf("nobody reads %+v", got)
	}

	boss, err := d.getUserPrefs(ctx, db, "boss")
	if err != nil || !boss.TelegramEnabled || boss.EmailFrequency != "hourly" || boss.Reader != want {
		t.Fatalf("settings: %+v %v", boss, err)
	}

	// The digest holds the user's categories, no critical alert, and nothing
	// about somebody's account.
	now := time.Now()
	for _, e := range []NotificationEvent{
		{Type: EventHighCPUUsage, Severity: SeverityWarning, Category: CategoryHealthAlerts, Title: "CPU high", NotifyAll: true},
		{Type: EventHighCPUUsage, Severity: SeverityCritical, Category: CategoryHealthAlerts, Title: "CPU critical", NotifyAll: true},
		{Type: EventVPNInterfaceDown, Severity: SeverityWarning, Category: CategoryVPNChanges, Title: "Interface down", NotifyAll: true},
		{Type: EventSecurityMFAChanged, Severity: SeverityInfo, Category: CategoryHealthAlerts, Title: "Own account", UserID: "gone"},
	} {
		e.Timestamp = now
		d.logNotificationEvent(e)
	}
	entries, more, err := digestEntries(ctx, db, *boss, now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil || more != 0 || len(entries) != 1 || entries[0].Value != "CPU high - " {
		t.Errorf("digest: %+v %d %v", entries, more, err)
	}
	if err := d.sendDueEmailDigests(now); err != nil {
		t.Error(err)
	}
	if err := d.sendDueEmailDigests(now.Add(time.Hour)); err != nil {
		t.Error(err)
	}

	// Earlier logins
	exec(`INSERT INTO auth_audit_log (user_id, action, ip_address, user_agent, success) VALUES
		('boss','login','192.0.2.1','Firefox/1.2',true), ('boss','login','192.0.2.1','Firefox/1.2',true), ('boss','failed_login','192.0.2.9','curl',false)`)
	h, err := g.loadLoginHistory(ctx, "boss")
	if err != nil || h.logins != 2 || !h.wanted || !h.devices["Firefox/"] || len(h.ips) != 1 {
		t.Errorf("login history: %+v %v", h, err)
	}

	// Only sites seen shortly before the start are watched.
	exec(`INSERT INTO agent_configurations (agent_id, agent_hostname, status, last_seen) VALUES
		('n-up','up','active',NOW()), ('n-old','old','active',NOW() - INTERVAL '2 days'), ('n-gone','gone','decommissioned',NOW())`)
	m := NewHealthMonitor(getDB, d, DefaultHealthMonitorConfig())
	m.loadKnownSites()
	if _, ok := m.agentLastSeen["n-up"]; !ok || !m.agentLastSeen["n-old"].IsZero() || !m.agentLastSeen["n-gone"].IsZero() {
		t.Errorf("known sites: %v", m.agentLastSeen)
	}
	m.ForgetAgent("n-up")
	if _, ok := m.agentLastSeen["n-up"]; ok {
		t.Error("the removed site is still watched")
	}

	// Stored alerts: one cooldown per site, closed when the site is back.
	repo := NewAlertsRepository(getDB)
	store := func(id, site string) bool {
		t.Helper()
		stored, err := storeSystemAlert(ctx, repo, "gw", &SystemAlert{AlertID: id, AlertType: "agent_disconnected",
			Severity: SeverityCritical, Category: "connectivity", Title: "x", Message: "x", ServerID: &site})
		if err != nil {
			t.Fatal(err)
		}
		return stored
	}
	if !store("s1", "a") || !store("s2", "b") || store("s3", "a") {
		t.Error("the cooldown must hold per site")
	}
	if err := repo.ResolveServerAlerts(ctx, "a", "agent_disconnected"); err != nil {
		t.Fatal(err)
	}
	if open, err := repo.GetActiveAlerts(ctx); err != nil || len(open) != 1 || *open[0].ServerID != "b" {
		t.Errorf("open alerts: %d %v", len(open), err)
	}
}

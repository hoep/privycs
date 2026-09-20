package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestSecretFieldsNeverReachTheAuditRow is the important one. audit_events rows
// are long-lived compliance records with a 90-day retention; a credential
// written into state_before or state_after would sit there in clear text.
func TestSecretFieldsNeverReachTheAuditRow(t *testing.T) {
	t.Parallel()

	state := map[string]interface{}{
		"hostname":      "gw-01",
		"adminPassword": "hunter2",
		"api_key":       "abcdef",
		"apiToken":      "xyz",
		"dbCredential":  "pw",
		"wireguardPSK":  "base64psk",
		"private_key":   "privkey",
		"nested": map[string]interface{}{
			"smtpPassword": "inner",
			"port":         587,
		},
	}

	got := redactAuditSecrets(state)

	for _, key := range []string{
		"adminPassword", "api_key", "apiToken", "dbCredential",
		"wireguardPSK", "private_key",
	} {
		if got[key] != auditRedactedValue {
			t.Errorf("%s = %v, want %q -- a secret reached the audit record",
				key, got[key], auditRedactedValue)
		}
	}

	nested, ok := got["nested"].(map[string]interface{})
	if !ok {
		t.Fatalf("nested map lost its shape: %T", got["nested"])
	}
	if nested["smtpPassword"] != auditRedactedValue {
		t.Errorf("a nested secret survived: %v", nested["smtpPassword"])
	}
	if nested["port"] != 587 {
		t.Errorf("nested non-secret was altered: %v", nested["port"])
	}

	// The whole point is that the audit record stays useful.
	if got["hostname"] != "gw-01" {
		t.Errorf("hostname = %v, want gw-01; over-redaction makes the record useless",
			got["hostname"])
	}
	// The original must not be mutated -- it is the value being stored.
	if state["adminPassword"] != "hunter2" {
		t.Error("redaction mutated the caller's map; the stored setting must be untouched")
	}
}

// TestSSHKeyAuthenticationIsNotRedacted pins the deliberate absence of a bare
// "key" token. sshKeyAuthentication is a boolean an auditor needs to see.
func TestSSHKeyAuthenticationIsNotRedacted(t *testing.T) {
	t.Parallel()

	got := redactAuditSecrets(map[string]interface{}{
		"sshKeyAuthentication": true,
		"firewallEnabled":      false,
	})
	if got["sshKeyAuthentication"] != true {
		t.Errorf("sshKeyAuthentication was redacted (%v); it is a setting, not a secret",
			got["sshKeyAuthentication"])
	}
	if got["firewallEnabled"] != false {
		t.Errorf("firewallEnabled = %v, want false", got["firewallEnabled"])
	}
}

// TestSettingsStateMapDistinguishesAbsentFromEmpty covers the nil handling that
// makes state_before honest: a section that could not be read is SQL NULL, not
// an empty object.
func TestSettingsStateMapDistinguishesAbsentFromEmpty(t *testing.T) {
	t.Parallel()

	if got := settingsStateMap(nil); got != nil {
		t.Errorf("untyped nil = %v, want nil so the column stores SQL NULL", got)
	}
	if got := settingsStateMap((*SystemSettings)(nil)); got != nil {
		t.Errorf("typed nil pointer = %v, want nil; a typed nil marshals to \"null\" "+
			"and must not become an empty object", got)
	}

	got := settingsStateMap(&SystemSettings{Hostname: "gw-01", Timezone: "UTC", LogLevel: "info"})
	if got == nil {
		t.Fatal("a populated section must produce a map")
	}
	if got["hostname"] != "gw-01" || got["timezone"] != "UTC" || got["logLevel"] != "info" {
		t.Errorf("section rendered wrong: %v", got)
	}
}

// TestPriorSectionPicksTheRightSection guards the section switch, whose cases
// share a shape and are easy to transpose.
func TestPriorSectionPicksTheRightSection(t *testing.T) {
	t.Parallel()

	settings := &ServerSettings{
		System:   &SystemSettings{Hostname: "h"},
		Network:  &NetworkSettings{PrimaryDNS: "1.1.1.1"},
		Security: &SecuritySettings{FirewallEnabled: true},
		Backup:   &BackupSettings{BackupLocation: "/mnt/x"},
	}

	if got := priorSection(settings, auditSectionSystem); got != settings.System {
		t.Errorf("system section = %v", got)
	}
	if got := priorSection(settings, auditSectionNetwork); got != settings.Network {
		t.Errorf("network section = %v", got)
	}
	if got := priorSection(settings, auditSectionSecurity); got != settings.Security {
		t.Errorf("security section = %v", got)
	}
	if got := priorSection(settings, auditSectionBackup); got != settings.Backup {
		t.Errorf("backup section = %v", got)
	}
	if got := priorSection(settings, auditSectionAll); got != settings {
		t.Errorf("all = %v, want the whole row", got)
	}
	if got := priorSection(nil, auditSectionSystem); got != nil {
		t.Errorf("a settings row that could not be read must yield nil, got %v", got)
	}
	if got := priorSection(settings, "does-not-exist"); got != nil {
		t.Errorf("unknown section = %v, want nil", got)
	}
}

// TestAuditActorFallsBackRatherThanFailingValidation covers the NOT NULL
// constraint on audit_events.username and Validate()'s required user_id: an
// event that cannot be persisted is worse than one naming an unknown actor.
func TestAuditActorFallsBackRatherThanFailingValidation(t *testing.T) {
	t.Parallel()

	r := httptest.NewRequest(http.MethodPost, "/api/v1/server/settings/system", nil)
	userID, username := auditActorFromRequest(r)
	if userID == "" || username == "" {
		t.Errorf("no claims must still yield an actor, got %q/%q", userID, username)
	}

	withClaims := r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims,
		&JWTClaims{UserID: "u-1", Email: "admin@example.test"}))
	userID, username = auditActorFromRequest(withClaims)
	if userID != "u-1" || username != "admin@example.test" {
		t.Errorf("claims not used: %q/%q", userID, username)
	}

	noEmail := r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims,
		&JWTClaims{UserID: "u-2"}))
	userID, username = auditActorFromRequest(noEmail)
	if userID != "u-2" || username != "u-2" {
		t.Errorf("a claim without an email must fall back to the id, got %q/%q",
			userID, username)
	}
}

// TestConfigChangeEventShape asserts the event this endpoint writes: the right
// category (LogConfigurationChange rejects any other), and the before/after pair
// that is the reason audit_events exists.
func TestConfigChangeEventShape(t *testing.T) {
	t.Parallel()

	before := &SystemSettings{Hostname: "old", Timezone: "UTC", LogLevel: "debug"}
	after := &SystemSettings{Hostname: "new", Timezone: "UTC", LogLevel: "info"}

	event := NewAuditEvent(
		"settings_"+auditSectionSystem+"_updated",
		EventCategoryConfigChange,
		EventSeverityInfo,
		"u-1", "admin@example.test", true,
	).
		WithResource("server_settings", "1", auditSectionSystem).
		WithStateBefore(settingsStateMap(before)).
		WithStateAfter(settingsStateMap(after))

	if err := event.Validate(); err != nil {
		t.Fatalf("the event this endpoint builds does not validate: %v", err)
	}
	if event.EventCategory != EventCategoryConfigChange {
		t.Errorf("category = %s; LogConfigurationChange rejects anything else",
			event.EventCategory)
	}
	if !strings.HasPrefix(event.EventType, "settings_") {
		t.Errorf("event_type = %s, want a settings_ prefix", event.EventType)
	}
	if event.StateBefore["logLevel"] != "debug" || event.StateAfter["logLevel"] != "info" {
		t.Errorf("the before/after pair is the point of this table: %v -> %v",
			event.StateBefore, event.StateAfter)
	}
	if event.RetentionUntil.IsZero() {
		t.Error("retention_until must be set; the cleanup worker ages rows out by it")
	}
}

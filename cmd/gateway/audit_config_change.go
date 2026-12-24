package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Configuration-change auditing for the server settings endpoints.
//
// audit_events was built as the platform's single compliance record: six event
// categories, a state_before/state_after pair so a reader can see WHAT a change
// did rather than only that it happened, plus retention_until and
// cleanup_expired_audit_events() to age rows out on schedule. Only two of those
// six categories were ever wired -- the dead-letter-queue replay and the
// credential-rotation endpoint -- and both are rare, so on 2026-09-20 the table
// held 0 rows while auth_audit_log held 357 and system_activity_events 1,894,595.
// The before/after pair, the one thing neither of those tables records, was
// therefore never written at all.
//
// LogConfigurationChange was the category with no call sites whatsoever. The
// functions below are its first: every accepted write to the server settings
// endpoints now records who changed what, from which address, and the value of
// the section before and after the change.
//
// Scope is deliberately the server_settings endpoints. Wiring every
// configuration mutation in the gateway at once would be a large change landing
// in one step; this establishes the pattern at the table that defines the
// platform's own configuration, and the helpers here are written to be reused.

// configAuditTimeout bounds the audit write. A detached context is used so a
// client disconnecting after its settings were saved cannot cancel the record of
// the change.
const configAuditTimeout = 5 * time.Second

// auditRedactedValue replaces any secret-looking value in an audit state map.
const auditRedactedValue = "[redacted]"

// auditSecretFieldTokens name the field substrings whose VALUES must never be
// copied into audit_events.
//
// No settings section carries a secret today -- the four structs hold thirteen
// plain fields -- but audit rows are long-lived compliance records with a 90-day
// retention, and a field added to a section later must not silently start
// writing a credential into them. Bare "key" is deliberately absent: it would
// redact sshKeyAuthentication, a boolean that is not a secret and is exactly the
// kind of setting an auditor needs to see.
var auditSecretFieldTokens = []string{
	"password", "passwd", "secret", "token", "credential",
	"private_key", "privatekey", "api_key", "apikey", "psk",
}

// redactAuditSecrets returns a copy of state with every secret-looking field
// replaced by auditRedactedValue. The stored setting itself is never touched --
// only the copy that goes into the audit row.
func redactAuditSecrets(state map[string]interface{}) map[string]interface{} {
	if state == nil {
		return nil
	}

	out := make(map[string]interface{}, len(state))
	for key, value := range state {
		normalised := strings.ToLower(strings.ReplaceAll(key, "-", "_"))
		if auditFieldIsSecret(normalised) {
			out[key] = auditRedactedValue
			continue
		}
		out[key] = redactAuditValue(value)
	}
	return out
}

// redactAuditValue redacts inside nested objects and lists, so a secret in
// a list of rules or peers is caught as well as one at the top level.
func redactAuditValue(value interface{}) interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		return redactAuditSecrets(v)
	case []interface{}:
		out := make([]interface{}, len(v))
		for i, item := range v {
			out[i] = redactAuditValue(item)
		}
		return out
	default:
		return value
	}
}

// auditFieldIsSecret reports whether a normalised field name names a secret.
func auditFieldIsSecret(normalised string) bool {
	for _, token := range auditSecretFieldTokens {
		if strings.Contains(normalised, token) {
			return true
		}
	}
	return false
}

// settingsStateMap renders a settings section as the map that audit_events
// stores in its state_before / state_after JSONB columns.
//
// A nil section -- including a typed nil pointer, which marshals to "null" --
// yields a nil map, which the column stores as SQL NULL. That is the honest
// representation of "there was no prior state", and it is distinguishable from
// an empty section.
func settingsStateMap(section interface{}) map[string]interface{} {
	if section == nil {
		return nil
	}

	raw, err := json.Marshal(section)
	if err != nil {
		logger.Warning("audit: cannot render settings section for the audit record: %v", err)
		return nil
	}

	var out map[string]interface{}
	if err := json.Unmarshal(raw, &out); err != nil {
		logger.Warning("audit: cannot read back settings section for the audit record: %v", err)
		return nil
	}
	return redactAuditSecrets(out)
}

// auditActorFromRequest returns the acting user for an audit row.
//
// audit_events.username is NOT NULL and AuditEvent.Validate() rejects an empty
// user_id or username, so both fall back rather than producing an event that
// cannot be persisted. Every settings route is behind RequireAdmin, so claims
// are present in practice; the fallbacks exist so a future unauthenticated
// caller is recorded as unknown instead of silently unrecorded.
func auditActorFromRequest(r *http.Request) (userID, username string) {
	if claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims); ok && claims != nil {
		userID = claims.UserID
		username = claims.Email
	}
	if userID == "" {
		userID = "unknown"
	}
	if username == "" {
		username = userID
	}
	return userID, username
}

// recordConfigChange persists one configuration-change audit event.
//
// An audit failure never fails the request: by the time this runs the setting is
// already stored, and returning an error would tell the operator to retry a save
// that in fact succeeded. The failure is logged instead.
//
// extractClientIP is used deliberately over getClientIP: audit_events.user_ip is
// varchar(45), and getClientIP returns the raw X-Forwarded-For chain and a
// RemoteAddr complete with port, which overflows that column and fails the
// INSERT outright.
func (h *ServerSettingsAPIHandler) recordConfigChange(
	r *http.Request,
	section string,
	before, after interface{},
) {
	if h.auditLogger == nil {
		logger.Error("audit: no audit logger configured, settings change to %s not recorded",
			section)
		return
	}

	markAudited(r.Context())
	userID, username := auditActorFromRequest(r)
	event := NewAuditEvent(
		"settings_"+section+"_updated",
		EventCategoryConfigChange,
		EventSeverityInfo,
		userID,
		username,
		true,
	).
		WithUserContext(extractClientIP(r), r.UserAgent()).
		WithResource("server_settings", "1", section).
		WithStateBefore(settingsStateMap(before)).
		WithStateAfter(settingsStateMap(after)).
		WithTag("configuration")

	ctx, cancel := context.WithTimeout(context.Background(), configAuditTimeout)
	defer cancel()

	if err := h.auditLogger.LogConfigurationChange(ctx, event); err != nil {
		logger.Error("audit: failed to record settings change to %s: %v", section, err)
	}
}

// Section names for configuration-change audit rows. They become both the
// resource_name and part of the event_type, so they live here as constants
// rather than as literals at five call sites that could drift apart.
const (
	auditSectionSystem   = "system"
	auditSectionNetwork  = "network"
	auditSectionSecurity = "security"
	auditSectionBackup   = "backup"
	auditSectionAll      = "all"
)

// priorSection picks one section out of a settings row read before the write.
//
// A nil row means the prior state could not be read. That yields a nil section
// and therefore SQL NULL in state_before -- "not known" -- which is the honest
// answer and is distinguishable from a section that was genuinely empty. It is
// never worth failing a settings save over.
func priorSection(settings *ServerSettings, section string) interface{} {
	if settings == nil {
		return nil
	}
	switch section {
	case auditSectionSystem:
		return settings.System
	case auditSectionNetwork:
		return settings.Network
	case auditSectionSecurity:
		return settings.Security
	case auditSectionBackup:
		return settings.Backup
	case auditSectionAll:
		return settings
	default:
		return nil
	}
}

// priorSettingsForAudit reads the current settings so a change can record what
// it replaced. The error is deliberately swallowed: see priorSection.
func (h *ServerSettingsAPIHandler) priorSettingsForAudit(ctx context.Context) *ServerSettings {
	settings, err := h.loadSettings(ctx)
	if err != nil {
		logger.Warning("audit: cannot read the settings being replaced, "+
			"recording the change without a prior state: %v", err)
		return nil
	}
	return settings
}

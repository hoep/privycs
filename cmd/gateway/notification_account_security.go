package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/hoep/privycs/pkg/logger"
)

// Account security notifications. They follow from the authentication events
// every sign-in path already logs (AuthService.LogAuthEvent): repeated failed
// logins go to the admins; a login from a new device or country, a changed
// password and a changed second factor go to the owner of the account.

// loginHistoryDays is how far back a device or country counts as known.
const loginHistoryDays = 180

// authEvent is one logged authentication event.
type authEvent struct {
	userID, email, action, ip, userAgent string
	success                              bool
}

// failedLogins counts failed logins per address.
type failedLogins struct {
	mu sync.Mutex
	at map[string][]time.Time
}

// reached records a failed login and reports whether it is the one that makes
// the threshold within the window. The count then starts over.
func (f *failedLogins) reached(ip string, threshold int, window time.Duration, now time.Time) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.at == nil {
		f.at = make(map[string][]time.Time)
	}
	for address, times := range f.at {
		if now.Sub(times[len(times)-1]) >= window {
			delete(f.at, address)
		}
	}
	recent := []time.Time{now}
	for _, t := range f.at[ip] {
		if now.Sub(t) < window {
			recent = append([]time.Time{t}, recent...)
		}
	}
	if threshold > 0 && len(recent) >= threshold {
		delete(f.at, ip)
		return true
	}
	f.at[ip] = recent
	return false
}

// noteAuthEvent sends the notification an authentication event calls for. It
// runs before the event is stored, so the history holds earlier logins only.
func (g *Gateway) noteAuthEvent(ctx context.Context, e authEvent) {
	if g.healthMonitor == nil {
		return
	}
	switch e.action {
	case "failed_login":
		t := bruteForceThresholds(ctx, g.thresholdService)
		window := time.Duration(t.BruteForceWindowMinutes) * time.Minute
		if e.ip != "" && g.failedLogins.reached(e.ip, t.BruteForceAttemptThreshold, window, time.Now()) {
			g.healthMonitor.RecordBruteForceAttempt(e.ip, t.BruteForceAttemptThreshold, t.BruteForceWindowMinutes, e.email)
		}
	case "login", "mfa_login", "passkey_login":
		if e.success {
			g.noteLogin(ctx, e)
		}
	case "password_change", "password_reset_completed", "password_set_by_admin":
		if e.success {
			g.healthMonitor.RecordPasswordChange(e.userID, e.email, e.ip, e.action == "password_set_by_admin")
		}
	case "mfa_enabled", "mfa_disabled":
		g.healthMonitor.RecordMFAChange(e.userID, e.email, e.ip, e.action == "mfa_enabled")
	case "passkey_registered":
		g.healthMonitor.RecordPasskeyAdded(e.userID, e.email, e.ip)
	}
}

// bruteForceThresholds returns the system-wide thresholds, or the defaults
// while they cannot be read.
func bruteForceThresholds(ctx context.Context, service *NotificationThresholdService) *NotificationThresholds {
	if service != nil {
		if t, err := service.SystemThresholds(ctx); err == nil {
			return t
		}
	}
	return &NotificationThresholds{BruteForceAttemptThreshold: 5, BruteForceWindowMinutes: 15}
}

// loginHistory is what is known about a user's earlier logins.
type loginHistory struct {
	logins  int
	devices map[string]bool // deviceKey
	ips     map[string]bool
	wanted  bool // the user wants login notifications
}

// deviceKey is the user agent without version numbers: a browser update does
// not make a new device.
func deviceKey(userAgent string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) || r == '.' || r == '_' {
			return -1
		}
		return r
	}, userAgent)
}

func (g *Gateway) loadLoginHistory(ctx context.Context, userID string) (loginHistory, error) {
	h := loginHistory{devices: map[string]bool{}, ips: map[string]bool{}, wanted: true}
	db := g.dbManager.GetDB()
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(user_agent, ''), COALESCE(HOST(ip_address), ''), COUNT(*),
		       COALESCE((SELECT login_notifications FROM user_settings WHERE user_id = $1), true)
		FROM auth_audit_log
		WHERE user_id = $1 AND success AND action IN ('login', 'mfa_login', 'passkey_login')
		  AND created_at > NOW() - $2 * INTERVAL '1 day'
		GROUP BY 1, 2`, userID, loginHistoryDays)
	err = readRows(rows, err, func() error {
		var userAgent, ip string
		var count int
		if err := rows.Scan(&userAgent, &ip, &count, &h.wanted); err != nil {
			return err
		}
		h.logins += count
		if userAgent != "" {
			h.devices[deviceKey(userAgent)] = true
		}
		if ip != "" {
			h.ips[ip] = true
		}
		return nil
	})
	return h, err
}

// unusual says what is new about a login compared to the history: "device",
// "country", or nothing. The first login has nothing to compare with.
func (h loginHistory) unusual(e authEvent, country func(ip string) string) string {
	if !h.wanted || h.logins == 0 {
		return ""
	}
	if e.userAgent != "" && len(h.devices) > 0 && !h.devices[deviceKey(e.userAgent)] {
		return "device"
	}
	if e.ip == "" || h.ips[e.ip] || len(h.ips) == 0 {
		return ""
	}
	here := country(e.ip)
	if here == "" {
		return ""
	}
	known := false
	for ip := range h.ips {
		switch country(ip) {
		case here:
			return ""
		case "":
		default:
			known = true
		}
	}
	if !known {
		return ""
	}
	return "country"
}

func (g *Gateway) noteLogin(ctx context.Context, e authEvent) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	history, err := g.loadLoginHistory(ctx, e.userID)
	if err != nil {
		logger.Warning("Failed to compare the login of user %s with earlier ones: %v", e.userID, err)
		return
	}
	location := func(ip string) GeolocationLookup {
		found, err := g.lookupIP(ip)
		if err != nil {
			return GeolocationLookup{}
		}
		return found
	}
	switch history.unusual(e, func(ip string) string { return location(ip).CountryCode }) {
	case "device":
		country := location(e.ip).Country
		if country == "" {
			country = "unknown"
		}
		g.healthMonitor.RecordNewDeviceLogin(e.userID, e.email, e.userAgent, e.ip, country)
	case "country":
		g.healthMonitor.RecordSuspiciousIPAccess(e.ip, "First login to account '"+e.email+"' from "+location(e.ip).Country, e.userID)
	}
}

// recordAccountNotice sends a notice to the owner of the account only.
func (h *HealthMonitor) recordAccountNotice(eventType NotificationEventType, severity NotificationSeverity, title, message, userID, email, sourceIP string) {
	h.dispatcher.Dispatch(NotificationEvent{
		Type: eventType, Severity: severity, Category: CategorySecurityAlerts,
		Title: title, Message: message,
		Source: sourceIP, SourceID: userID, UserID: userID,
		Metadata: map[string]interface{}{"email": email, "source_ip": sourceIP},
	})
}

// from names the origin of an action, which is not known for all of them.
func from(sourceIP string) string {
	if sourceIP == "" {
		return ""
	}
	return " from IP " + sourceIP
}

// RecordBruteForceAttempt reports repeated failed logins to the admins. It is a
// warning: a critical alert would ignore a switched-off security category.
func (h *HealthMonitor) RecordBruteForceAttempt(sourceIP string, attempts, windowMinutes int, username string) {
	event := CreateSecurityEvent(EventSecurityBruteForce, "Repeated Failed Logins",
		fmt.Sprintf("%d failed logins from IP %s within %d minutes, the last one for '%s'.", attempts, sourceIP, windowMinutes, username), sourceIP, "")
	event.Severity = SeverityWarning
	h.dispatcher.Dispatch(event)
}

// RecordNewDeviceLogin records a login from a new device
func (h *HealthMonitor) RecordNewDeviceLogin(userID, email, deviceInfo, sourceIP, location string) {
	h.recordAccountNotice(EventSecurityNewDevice, SeverityWarning, "Login From a New Device",
		fmt.Sprintf("Someone signed in to '%s' with a device not used before. Device: %s, IP: %s, country: %s. If this wasn't you, change your password now.", email, deviceInfo, sourceIP, location),
		userID, email, sourceIP)
}

// RecordSuspiciousIPAccess records access from an unusual address
func (h *HealthMonitor) RecordSuspiciousIPAccess(sourceIP, reason, userID string) {
	h.recordAccountNotice(EventSecuritySuspiciousIP, SeverityWarning, "Login From an Unusual Location",
		fmt.Sprintf("%s (IP %s). If this wasn't you, change your password now.", reason, sourceIP), userID, "", sourceIP)
}

// RecordPasswordChange records a password change
func (h *HealthMonitor) RecordPasswordChange(userID, email, sourceIP string, byAdmin bool) {
	message := fmt.Sprintf("The password of account '%s' was changed%s. If this wasn't you, contact your administrator.", email, from(sourceIP))
	if byAdmin {
		message = fmt.Sprintf("An administrator set a new password for account '%s'.", email)
	}
	h.recordAccountNotice(EventSecurityPasswordChanged, SeverityInfo, "Password Changed", message, userID, email, sourceIP)
}

// RecordMFAChange records an MFA configuration change
func (h *HealthMonitor) RecordMFAChange(userID, email, sourceIP string, enabled bool) {
	action := "disabled"
	if enabled {
		action = "enabled"
	}
	h.recordAccountNotice(EventSecurityMFAChanged, SeverityInfo, "Two-Factor Authentication "+action,
		fmt.Sprintf("Two-factor authentication was %s for account '%s'%s. If this wasn't you, change your password now.", action, email, from(sourceIP)),
		userID, email, sourceIP)
}

// RecordPasskeyAdded records a new passkey
func (h *HealthMonitor) RecordPasskeyAdded(userID, email, sourceIP string) {
	h.recordAccountNotice(EventSecurityMFAChanged, SeverityInfo, "Passkey Added",
		fmt.Sprintf("A passkey was added to account '%s'%s. If this wasn't you, remove it and change your password.", email, from(sourceIP)),
		userID, email, sourceIP)
}

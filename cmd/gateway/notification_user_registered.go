package main

import (
	"fmt"

	"github.com/hoep/privycs/pkg/logger"
)

// notifyUserSelfRegistered tells the admins that someone created an account
// without being invited.
//
// Both self-registration paths -- the public form (HandleRegister) and OAuth
// (processOAuthAuthentication) -- create the account INACTIVE and then refuse
// the login with "pending approval", so nobody gets in this way. What was
// missing is that the admin never learned it happened: the row simply appeared
// in /users and sat there until someone noticed. Three such accounts were found
// and deleted by hand on 2026-08-29.
//
// NotifyAll routes it to every admin over whichever channels they have enabled
// (email, Telegram, Pushover, webhook), so no separate wiring is needed here.
//
// The dispatcher is optional on purpose: a Gateway assembled without it -- in
// tests, or early in start-up -- must not panic, and a missing notification
// must never turn a successful registration into a failed one.
func (g *Gateway) notifyUserSelfRegistered(method, email, userID, ipAddress string) {
	if g == nil || g.notificationDispatcher == nil {
		logger.Info("Self-registration by %s via %s (no notification dispatcher configured)", email, method)
		return
	}

	g.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     EventSecurityUserRegistered,
		Severity: SeverityWarning,
		Category: CategorySecurityAlerts,
		Title:    "New account awaiting approval",
		Message: fmt.Sprintf(
			"%s registered via %s and is waiting for approval. The account is inactive and cannot log in until an admin enables it. If you do not recognise this person, delete the account under Users.",
			email, method),
		Source:   "self_registration",
		SourceID: userID,
		Metadata: map[string]interface{}{
			"email":      email,
			"user_id":    userID,
			"method":     method,
			"ip_address": ipAddress,
			"is_active":  false,
		},
		NotifyAll: true,
	})
}

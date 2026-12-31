package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// auth_password_reset.go -- self-service password reset (forgot password).
//
// Flow: POST /api/v1/auth/forgot-password {email} issues a random reset token
// (stored in users.password_reset_token + password_reset_expires, 1h TTL) and
// emails a reset link. POST /api/v1/auth/reset-password {token, new_password}
// validates the token and sets the new password. The request endpoint ALWAYS
// returns a generic 200 so it never reveals whether an account exists.

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

type resetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

// generateResetToken returns a 256-bit cryptographically random hex token.
func generateResetToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HandleForgotPassword issues a reset token and emails a reset link. Always
// responds with the same generic message regardless of whether the email exists.
func (ae *AuthEndpoints) HandleForgotPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ae.sendMethodNotAllowed(w)
		return
	}

	var req forgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ae.sendBadRequest(w, "Invalid JSON format")
		return
	}
	email := strings.TrimSpace(strings.ToLower(req.Email))

	generic := func() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		ae.respondJSON(w, map[string]interface{}{
			"success": true,
			"message": "If an account exists for that email, a password reset link has been sent.",
		})
	}

	if email == "" {
		generic()
		return
	}

	db := ae.gateway.dbManager.GetDB()
	userRepo := repository.NewUserSQL(db)

	token, err := generateResetToken()
	if err != nil {
		logger.Warning("[forgot-password] token generation failed: %v", err)
		generic()
		return
	}

	affected, err := userRepo.SetPasswordResetToken(r.Context(), token, email)
	if err != nil {
		logger.Warning("[forgot-password] failed to store reset token: %v", err)
		generic()
		return
	}
	if affected == 0 {
		// No active account with that email -- stay silent (no enumeration).
		generic()
		return
	}

	base := strings.TrimRight(ae.gateway.getFrontendURLFromConfig(), "/")
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", base, token)
	if err := ae.sendPasswordResetEmail(r, email, resetURL); err != nil {
		logger.Warning("[forgot-password] failed to send reset email to %s: %v", email, err)
		// Still return generic success: the token is stored; the operator can
		// inspect SMTP config. Do not leak the failure to the unauthenticated caller.
	}

	if svc := ae.authService(); svc != nil {
		svc.LogAuthEvent(r.Context(), "", email, "password_reset_requested", ae.getClientIP(r), r.UserAgent(), true, "reset link issued")
	}
	generic()
}

// HandleResetPassword validates a reset token and sets the new password.
func (ae *AuthEndpoints) HandleResetPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		ae.sendMethodNotAllowed(w)
		return
	}

	var req resetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ae.sendBadRequest(w, "Invalid JSON format")
		return
	}
	req.Token = strings.TrimSpace(req.Token)
	if req.Token == "" || req.NewPassword == "" {
		ae.sendBadRequest(w, "Token and new password are required")
		return
	}

	// Enforce password policy.
	if res := NewPasswordValidator().ValidatePassword(req.NewPassword); !res.Valid {
		ae.sendBadRequest(w, "Password does not meet requirements: "+strings.Join(res.Errors, "; "))
		return
	}

	db := ae.gateway.dbManager.GetDB()
	userRepo := repository.NewUserSQL(db)

	userID, email, err := userRepo.GetUserByValidResetToken(r.Context(), req.Token)
	if err != nil || userID == "" {
		ae.sendBadRequest(w, "Invalid or expired reset token")
		return
	}

	svc := ae.authService()
	if svc == nil {
		ae.sendErrorResponse(w, http.StatusServiceUnavailable, "service_unavailable", "Authentication service unavailable")
		return
	}
	hash, err := svc.HashPassword(req.NewPassword)
	if err != nil {
		ae.sendInternalError(w, "Failed to process new password")
		return
	}
	if err := userRepo.ResetPasswordWithToken(r.Context(), hash, userID); err != nil {
		logger.Warning("[reset-password] failed to update password for %s: %v", email, err)
		ae.sendInternalError(w, "Failed to reset password")
		return
	}

	// As after a password change: whoever is signed in with the old one is out.
	if err := svc.RevokeAllUserSessions(r.Context(), userID); err != nil {
		logger.Error("[reset-password] sessions of user %s not revoked: %v", userID, err)
	}

	svc.LogAuthEvent(r.Context(), userID, email, "password_reset_completed", ae.getClientIP(r), r.UserAgent(), true, "password reset via token")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	ae.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Password has been reset. You can now sign in with your new password.",
	})
}

// authService is a small accessor for the underlying AuthService (nil-safe).
func (ae *AuthEndpoints) authService() *AuthService {
	if ae.gateway == nil || ae.gateway.authManager == nil {
		return nil
	}
	return ae.gateway.authManager.GetAuthService()
}

// sendPasswordResetEmail sends the reset link via the configured default SMTP.
func (ae *AuthEndpoints) sendPasswordResetEmail(r *http.Request, toEmail, resetURL string) error {
	if ae.gateway.emailService == nil {
		return fmt.Errorf("email service not configured")
	}
	reader := loadNotificationReader(r.Context(), ae.gateway.dbManager.GetDB(), toEmail)
	requested := reader.t("A password reset was requested for your Privycs account.")
	reset := reader.t("Reset your password")
	expires := reader.t("This link expires in 1 hour. If you did not request this, you can ignore this email.")
	ebl := NewEmailBusinessLogic(ae.gateway.emailService)
	now := time.Now()
	item := &EmailQueueItem{
		ToEmail:     toEmail,
		Subject:     reader.t("Privycs password reset"),
		TextContent: fmt.Sprintf("%s\n\n%s:\n%s\n\n%s", requested, reset, resetURL, expires),
		HTMLContent: fmt.Sprintf("<p>%s</p><p><a href=\"%s\">%s</a></p><p>%s</p>", html.EscapeString(requested), html.EscapeString(resetURL), html.EscapeString(reset), html.EscapeString(expires)),
		Priority:    1,
		SendAfter:   now,
		Status:      "sending",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	return ebl.SendEmailImmediately(r.Context(), item)
}

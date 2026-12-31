package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// sessionTokenFromRequest returns the token a request signed in with.
func sessionTokenFromRequest(r *http.Request) string {
	if token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "); token != "" {
		return token
	}
	if c, err := r.Cookie("auth-token"); err == nil {
		return c.Value
	}
	return ""
}

// afterPasswordChange signs the user out everywhere else and records the change:
// whoever held a stolen session kept it after the password was changed.
func (g *Gateway) afterPasswordChange(r *http.Request, claims *JWTClaims) {
	if g.authManager == nil || g.authManager.GetAuthService() == nil {
		return
	}
	as := g.authManager.GetAuthService()
	ctx := context.WithoutCancel(r.Context())
	if err := repository.NewAuthSQL(as.getDB()).RevokeOtherUserSessions(ctx, claims.UserID, sessionTokenFromRequest(r)); err != nil {
		logger.Error("Password of user %s changed, but the other sessions were not ended: %v", claims.UserID, err)
	}
	as.LogAuthEvent(ctx, claims.UserID, claims.Email, "password_change", getClientIP(r), r.UserAgent(), true, "Password changed")
}

// profileInputError is a profile change the user has to correct.
type profileInputError struct{ message string }

func (e *profileInputError) Error() string { return e.message }

// ownerChecks counts wrong passwords and codes of signed-in users, so that an
// open browser cannot be used to guess them.
var ownerChecks secondFactorLimiter

// checkOwnPassword asks a signed-in user for the password again before a change
// that decides who can sign in: whoever finds an open browser could otherwise
// take over the account for good.
func checkOwnPassword(userID, hash, password string) error {
	if ownerChecks.blocked(userID, time.Now()) {
		return &profileInputError{message: "Too many wrong codes. Try again in 15 minutes."}
	}
	if password == "" {
		return &profileInputError{message: "Please enter your current password"}
	}
	if hash == "" || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		ownerChecks.failed(userID, time.Now())
		return &profileInputError{message: "Current password is incorrect"}
	}
	ownerChecks.clear(userID)
	return nil
}

// checkOwnEmail returns the address to store. It is what the user signs in with:
// an address of a directory or single sign-on account belongs to that system,
// a mistyped one locks the user out, and whoever changes it can have the
// password reset, so a change needs the current password.
func checkOwnEmail(ctx context.Context, db *sql.DB, userID, email, password string) (string, error) {
	email = strings.TrimSpace(email)
	var current, hash string
	var external bool
	if err := db.QueryRowContext(ctx, `
		SELECT u.email, COALESCE(u.ldap_source, false)
		       OR EXISTS (SELECT 1 FROM user_oauth_accounts o WHERE o.user_id = u.id),
		       COALESCE(u.password_hash, '')
		FROM users u WHERE u.id = $1`, userID).Scan(&current, &external, &hash); err != nil {
		return "", err
	}
	if email == "" || email == current {
		return email, nil
	}
	if external {
		return "", &profileInputError{message: "Your email address is managed by your identity provider (LDAP/SSO) and cannot be changed here"}
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return "", &profileInputError{message: "This is not a valid email address"}
	}
	if err := checkOwnPassword(userID, hash, password); err != nil {
		return "", err
	}
	return email, nil
}

// respondProfileError answers a profile change that was not saved.
func respondProfileError(w http.ResponseWriter, userID string, err error) {
	var input *profileInputError
	if errors.As(err, &input) {
		respondWithError(w, http.StatusBadRequest, input.message, nil)
		return
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		respondWithError(w, http.StatusConflict, "This email address is already in use", nil)
		return
	}
	logger.Error("Failed to update profile of user %s: %v", userID, err)
	respondWithError(w, http.StatusInternalServerError, "Failed to update profile", nil)
}

// confirmOwner reads the proof of the account's owner from the request and
// checks it. It answers the request and returns false when the proof is missing
// or wrong.
func confirmOwner(w http.ResponseWriter, r *http.Request, totp *TOTPService, userID string, codeRequired bool) bool {
	var req struct {
		CurrentPassword string `json:"current_password"`
		Code            string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return false
	}
	err := checkOwner(r.Context(), totp, userID, req.CurrentPassword, req.Code, codeRequired)
	var input *profileInputError
	switch {
	case err == nil:
		return true
	case errors.As(err, &input):
		respondWithError(w, http.StatusBadRequest, input.message, nil)
	default:
		logger.Error("Failed to check the owner of account %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, "Your identity could not be checked", nil)
	}
	return false
}

// checkOwner wants the password, or a current code where a directory or single
// sign-on service holds the password. Such an account has nothing to prove
// itself with until an authenticator app is set up; codeRequired false lets it
// pass then.
func checkOwner(ctx context.Context, totp *TOTPService, userID, password, code string, codeRequired bool) error {
	var external, hasCodes bool
	var hash string
	if err := totp.getDB().QueryRowContext(ctx, `
		SELECT COALESCE(u.ldap_source, false)
		       OR EXISTS (SELECT 1 FROM user_oauth_accounts o WHERE o.user_id = u.id),
		       COALESCE(u.totp_enabled, false),
		       COALESCE(u.password_hash, '')
		FROM users u WHERE u.id = $1`, userID).Scan(&external, &hasCodes, &hash); err != nil {
		return err
	}
	if !external {
		return checkOwnPassword(userID, hash, password)
	}
	if !hasCodes && !codeRequired {
		return nil
	}
	if ownerChecks.blocked(userID, time.Now()) {
		return &profileInputError{message: "Too many wrong codes. Try again in 15 minutes."}
	}
	if code == "" {
		return &profileInputError{message: "Please enter a code from your authenticator app"}
	}
	valid, err := totp.ValidateTOTPCode(ctx, userID, code)
	if err != nil {
		return err
	}
	if !valid {
		ownerChecks.failed(userID, time.Now())
		return &profileInputError{message: "Invalid TOTP code"}
	}
	ownerChecks.clear(userID)
	return nil
}

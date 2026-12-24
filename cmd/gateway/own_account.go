package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/mail"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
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

// checkOwnEmail returns the address to store. It is what the user signs in with:
// an address of a directory or single sign-on account belongs to that system,
// and a mistyped one locks the user out.
func checkOwnEmail(ctx context.Context, db *sql.DB, userID, email string) (string, error) {
	email = strings.TrimSpace(email)
	var current string
	var external bool
	if err := db.QueryRowContext(ctx, `
		SELECT u.email, COALESCE(u.ldap_source, false)
		       OR EXISTS (SELECT 1 FROM user_oauth_accounts o WHERE o.user_id = u.id)
		FROM users u WHERE u.id = $1`, userID).Scan(&current, &external); err != nil {
		return "", err
	}
	if email == "" || email == current {
		return email, nil
	}
	if external {
		return "", &profileInputError{"Your email address is managed by your identity provider (LDAP/SSO) and cannot be changed here"}
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return "", &profileInputError{"This is not a valid email address"}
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

package main

import (
	"net/http"
)

// Email Auth Middleware for admin authentication

// EmailAuthResult contains authentication result
type EmailAuthResult struct {
	Claims *JWTClaims
	Error  error
}

// validateEmailAdminAuth validates JWT and admin role for email endpoints
func (g *Gateway) validateEmailAdminAuth(r *http.Request) EmailAuthResult {
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		return EmailAuthResult{Error: err}
	}

	if claims.Role != "admin" {
		return EmailAuthResult{Error: &AuthError{Message: "Forbidden: admin access required", StatusCode: http.StatusForbidden}}
	}

	return EmailAuthResult{Claims: claims}
}

// AuthError represents authentication/authorization error
type AuthError struct {
	Message    string
	StatusCode int
}

func (e *AuthError) Error() string {
	return e.Message
}

// writeAuthError writes authentication error response
func writeAuthError(w http.ResponseWriter, err error) {
	if authErr, ok := err.(*AuthError); ok {
		respondWithError(w, authErr.StatusCode, authErr.Message, nil)
	} else {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
	}
}

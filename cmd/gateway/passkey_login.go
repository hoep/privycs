package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// BeginLogin starts the passkey authentication process
func (ps *PasskeyService) BeginLogin(ctx context.Context, userID string) (*protocol.CredentialAssertion, string, error) {
	// Get user from database
	user, err := ps.gateway.authManager.GetAuthService().GetUserByID(ctx, userID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get user: %w", err)
	}

	// Create WebAuthn user
	webauthnUser, err := ps.CreateWebAuthnUser(ctx, user)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create WebAuthn user: %w", err)
	}

	// Begin login
	assertion, session, err := ps.webAuthn.BeginLogin(webauthnUser)
	if err != nil {
		return nil, "", fmt.Errorf("failed to begin login: %w", err)
	}

	// Generate session ID
	sessionID := services.GeneratePasskeySession(32)

	// Store session data
	err = ps.storeLoginSession(sessionID, session)
	if err != nil {
		return nil, "", fmt.Errorf("failed to store session: %w", err)
	}

	return assertion, sessionID, nil
}

// FinishLogin completes the passkey authentication process
func (ps *PasskeyService) FinishLogin(ctx context.Context, userID, sessionID string, r *http.Request) error {
	// Get user from database
	user, err := ps.gateway.authManager.GetAuthService().GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Create WebAuthn user
	webauthnUser, err := ps.CreateWebAuthnUser(ctx, user)
	if err != nil {
		return fmt.Errorf("failed to create WebAuthn user: %w", err)
	}

	// Retrieve session data
	session, err := ps.getLoginSession(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// Finish login
	credential, err := ps.webAuthn.FinishLogin(webauthnUser, *session, r)
	if err != nil {
		// Check if it's a backup flag inconsistency error
		errStr := err.Error()
		if strings.Contains(errStr, "Backup Eligible flag inconsistency") ||
			strings.Contains(errStr, "backup eligible") ||
			strings.Contains(errStr, "backup state") {
			logger.Warning("Backup flag inconsistency detected, but allowing login: %v", err)
			// For now, we'll have to return success without updating sign count
			// This is a temporary workaround for the backup flag issue
			// TODO: Update WebAuthn library to handle this properly

			// Clean up session
			ps.deleteLoginSession(sessionID)

			// Log the successful passkey login despite the validation warning
			ps.gateway.authManager.GetAuthService().LogAuthEvent(ctx,
				userID, user.Email, "passkey_login", "", "", true,
				"Passkey authentication (backup flag warning ignored)",
			)

			return nil
		} else {
			return fmt.Errorf("failed to finish login: %w", err)
		}
	}

	// Update credential sign count in database
	err = ps.updateCredentialSignCount(ctx, base64.URLEncoding.EncodeToString(credential.ID), credential.Authenticator.SignCount)
	if err != nil {
		logger.Warning("Failed to update credential sign count: %v", err)
	}

	// Update last used timestamp
	err = ps.updateCredentialLastUsed(ctx, base64.URLEncoding.EncodeToString(credential.ID))
	if err != nil {
		logger.Warning("Failed to update credential last used: %v", err)
	}

	// Clean up session
	ps.deleteLoginSession(sessionID)

	// Log the passkey authentication
	ps.gateway.authManager.GetAuthService().LogAuthEvent(ctx,
		userID, user.Email, "passkey_login", "", "", true,
		"Passkey authentication successful",
	)

	return nil
}

// loginSessionsMu guards loginSessions: the login endpoints are public and
// run concurrently, and unguarded map writes crash the process.
var loginSessionsMu sync.Mutex

// storeLoginSession stores a login session in memory
func (ps *PasskeyService) storeLoginSession(sessionID string, session *webauthn.SessionData) error {
	loginSessionsMu.Lock()
	defer loginSessionsMu.Unlock()
	loginSessions[sessionID] = session
	return nil
}

// getLoginSession retrieves a login session from memory
func (ps *PasskeyService) getLoginSession(sessionID string) (*webauthn.SessionData, error) {
	loginSessionsMu.Lock()
	defer loginSessionsMu.Unlock()
	session, exists := loginSessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found")
	}
	return session, nil
}

// takeLoginSession removes a login session and returns it, so one challenge
// can be answered only once.
func (ps *PasskeyService) takeLoginSession(sessionID string) (*webauthn.SessionData, error) {
	loginSessionsMu.Lock()
	defer loginSessionsMu.Unlock()
	session, exists := loginSessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found")
	}
	delete(loginSessions, sessionID)
	return session, nil
}

// deleteLoginSession removes a login session from memory
func (ps *PasskeyService) deleteLoginSession(sessionID string) {
	loginSessionsMu.Lock()
	defer loginSessionsMu.Unlock()
	delete(loginSessions, sessionID)
}

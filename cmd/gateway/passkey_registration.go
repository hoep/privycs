package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// BeginRegistration starts the passkey registration process
func (ps *PasskeyService) BeginRegistration(ctx context.Context, userID string) (*protocol.CredentialCreation, string, error) {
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

	// Begin registration - no authenticatorAttachment constraint so both
	// platform (Windows Hello, Touch ID) and cross-platform authenticators
	// (Bitwarden, YubiKey, 1Password) are offered as options
	creation, session, err := ps.webAuthn.BeginRegistration(webauthnUser,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationPreferred,
		}),
	)
	if err != nil {
		return nil, "", fmt.Errorf("failed to begin registration: %w", err)
	}

	// Generate session ID for storing session data
	sessionID := services.GeneratePasskeySession(32)

	// Store session data in memory (in production, use Redis or database)
	err = ps.storeRegistrationSession(sessionID, session)
	if err != nil {
		return nil, "", fmt.Errorf("failed to store session: %w", err)
	}

	return creation, sessionID, nil
}

// FinishRegistration completes the passkey registration process
func (ps *PasskeyService) FinishRegistration(ctx context.Context, userID, sessionID, name string, r *http.Request) error {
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
	session, err := ps.getRegistrationSession(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// Finish registration
	credential, err := ps.webAuthn.FinishRegistration(webauthnUser, *session, r)
	if err != nil {
		return fmt.Errorf("failed to finish registration: %w", err)
	}

	// Store credential in database
	err = ps.storeCredential(ctx, userID, credential, name)
	if err != nil {
		return fmt.Errorf("failed to store credential: %w", err)
	}

	// Update user passkey_enabled flag
	err = ps.updateUserPasskeyEnabled(ctx, userID, true)
	if err != nil {
		logger.Warning("Failed to update user passkey_enabled flag: %v", err)
	}

	// Clean up session
	ps.deleteRegistrationSession(sessionID)

	// Log the passkey registration
	ps.gateway.authManager.GetAuthService().LogAuthEvent(ctx,
		userID, user.Email, "passkey_registered", "", "", true,
		fmt.Sprintf("Passkey registered: %s", name),
	)

	return nil
}

// storeRegistrationSession stores a registration session in memory
func (ps *PasskeyService) storeRegistrationSession(sessionID string, session *webauthn.SessionData) error {
	registrationSessions[sessionID] = session
	return nil
}

// getRegistrationSession retrieves a registration session from memory
func (ps *PasskeyService) getRegistrationSession(sessionID string) (*webauthn.SessionData, error) {
	session, exists := registrationSessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found")
	}
	return session, nil
}

// deleteRegistrationSession removes a registration session from memory
func (ps *PasskeyService) deleteRegistrationSession(sessionID string) {
	delete(registrationSessions, sessionID)
}

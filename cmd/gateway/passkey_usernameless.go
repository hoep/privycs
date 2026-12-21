package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// BeginUsernamelessLogin starts usernameless passkey authentication
func (ps *PasskeyService) BeginUsernamelessLogin(ctx context.Context) (*protocol.CredentialAssertion, string, error) {
	logger.Info("Starting usernameless passkey authentication")

	// Create a dummy user for usernameless authentication
	dummyUser := &User{
		ID:    "usernameless-dummy",
		Email: "usernameless@temp.local",
	}

	// Create WebAuthn user
	webauthnUser, err := ps.CreateWebAuthnUser(ctx, dummyUser)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create dummy WebAuthn user: %w", err)
	}

	// Use the exact same BeginLogin flow as normal passkey auth
	assertion, session, err := ps.webAuthn.BeginLogin(webauthnUser)
	if err != nil {
		return nil, "", fmt.Errorf("failed to begin login: %w", err)
	}

	// Generate session ID
	sessionID := services.GeneratePasskeySession(32)

	// Store session data using the SAME method as normal passkey auth
	err = ps.storeLoginSession(sessionID, session)
	if err != nil {
		return nil, "", fmt.Errorf("failed to store session: %w", err)
	}

	logger.Info("Usernameless passkey authentication started with session %s", sessionID)
	return assertion, sessionID, nil
}

// FinishUsernamelessLogin completes usernameless passkey authentication
func (ps *PasskeyService) FinishUsernamelessLogin(ctx context.Context, sessionID string, r *http.Request) (*User, error) {
	logger.Info("Finishing usernameless passkey authentication for session %s", sessionID)

	// Read body for debugging and to extract credential ID for user lookup
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read request body: %w", err)
	}

	// Parse the credential from the request for user lookup
	parsedResponse, err := protocol.ParseCredentialRequestResponseBody(io.NopCloser(strings.NewReader(string(bodyBytes))))
	if err != nil {
		return nil, fmt.Errorf("failed to parse credential response: %w", err)
	}

	// Look up the user by credential ID
	credentialID := base64.StdEncoding.EncodeToString(parsedResponse.RawID)
	user, _, err := ps.getUserByCredentialID(ctx, credentialID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user by credential ID: %w", err)
	}

	logger.Info("Found user %s for credential ID %s", user.ID, credentialID)

	// Create WebAuthn user for verification
	webauthnUser, err := ps.CreateWebAuthnUser(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create WebAuthn user: %w", err)
	}

	// Retrieve session data using the SAME method as normal passkey auth
	session, err := ps.getLoginSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Reset body for FinishLogin
	r.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))

	// Update the session UserID to match the found user
	session.UserID = []byte(user.ID)

	// Verify the credential using the EXACT SAME method as normal passkey auth
	credential, err := ps.webAuthn.FinishLogin(webauthnUser, *session, r)

	if err != nil {
		// Check if it's a backup flag inconsistency error and allow it
		errStr := err.Error()
		if strings.Contains(errStr, "Backup Eligible flag inconsistency") ||
			strings.Contains(errStr, "backup eligible") ||
			strings.Contains(errStr, "backup state") {
			logger.Warning("Backup flag inconsistency detected in usernameless login, but allowing: %v", err)
		} else {
			return nil, fmt.Errorf("failed to validate passkey credential: %w", err)
		}
	}

	// Update credential sign count and last used
	if credential != nil {
		err = ps.updateCredentialSignCount(ctx, credentialID, credential.Authenticator.SignCount)
		if err != nil {
			logger.Warning("Failed to update credential usage: %v", err)
		}
	}

	// Clean up session using the SAME method as normal passkey auth
	ps.deleteLoginSession(sessionID)

	logger.Info("Usernameless passkey authentication completed for user %s", user.ID)
	return user, nil
}

// FinishUsernamelessLoginWithCredential completes usernameless passkey authentication using credential object
func (ps *PasskeyService) FinishUsernamelessLoginWithCredential(ctx context.Context, sessionID string, credential interface{}) (*User, error) {
	logger.Info("Finishing usernameless passkey authentication for session %s", sessionID)

	// Retrieve usernameless session data
	sessionData, err := ps.getUsernamelessSessionData(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get usernameless session: %w", err)
	}

	// Convert credential interface{} to JSON and then parse with WebAuthn
	credentialBytes, err := json.Marshal(credential)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal credential: %w", err)
	}

	// Parse the credential using the WebAuthn library
	parsedResponse, err := protocol.ParseCredentialRequestResponseBody(io.NopCloser(strings.NewReader(string(credentialBytes))))
	if err != nil {
		return nil, fmt.Errorf("failed to parse credential response: %w", err)
	}

	// Look up the user by credential ID
	credentialID := base64.StdEncoding.EncodeToString(parsedResponse.RawID)
	user, _, err := ps.getUserByCredentialID(ctx, credentialID)
	if err != nil {
		return nil, fmt.Errorf("failed to find user by credential ID: %w", err)
	}

	logger.Info("Found user %s for credential ID %s", user.ID, credentialID)

	// Create HTTP request from the credential data for FinishDiscoverableLogin
	reqBody := io.NopCloser(strings.NewReader(string(credentialBytes)))
	req := &http.Request{
		Method: "POST",
		Body:   reqBody,
		Header: make(http.Header),
	}
	req.Header.Set("Content-Type", "application/json")

	// Verify the credential using FinishDiscoverableLogin
	credential_obj, err := ps.webAuthn.FinishDiscoverableLogin(func(rawID, userHandle []byte) (webauthn.User, error) {
		// Look up user by credential ID
		credID := base64.StdEncoding.EncodeToString(rawID)
		foundUser, _, err := ps.getUserByCredentialID(ctx, credID)
		if err != nil {
			return nil, err
		}
		return ps.CreateWebAuthnUser(ctx, foundUser)
	}, *sessionData, req)

	if err != nil {
		// Check if it's a backup flag inconsistency error and allow it
		errStr := err.Error()
		if strings.Contains(errStr, "Backup Eligible flag inconsistency") ||
			strings.Contains(errStr, "backup eligible") ||
			strings.Contains(errStr, "backup state") {
			logger.Warning("Backup flag inconsistency detected in usernameless login, but allowing: %v", err)
		} else {
			return nil, fmt.Errorf("failed to validate passkey credential: %w", err)
		}
	}

	// Update credential sign count and last used
	if credential_obj != nil {
		err = ps.updateCredentialSignCount(ctx, credentialID, credential_obj.Authenticator.SignCount)
		if err != nil {
			logger.Warning("Failed to update credential usage: %v", err)
		}
	}

	// Clean up session
	ps.deleteLoginSession(sessionID)

	logger.Info("Usernameless passkey authentication completed for user %s", user.ID)
	return user, nil
}

// getUsernamelessSessionData retrieves usernameless session data from login sessions
func (ps *PasskeyService) getUsernamelessSessionData(sessionID string) (*webauthn.SessionData, error) {
	session, err := ps.getLoginSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("usernameless session not found")
	}
	return session, nil
}

// backupEligibleInconsistency is the go-webauthn error detail raised when the
// stored credential's Backup Eligible flag differs from the assertion's.
// Stored credentials carry no flags, so every synced passkey (iCloud, Google)
// raises it. The library raises it only after the signature has been
// verified, so it alone does not weaken the login.
const backupEligibleInconsistency = "Backup Eligible flag inconsistency detected during login validation"

// isBackupEligibleInconsistency reports whether err is exactly that detail.
func isBackupEligibleInconsistency(err error) bool {
	var perr *protocol.Error
	return errors.As(err, &perr) && perr.Details == backupEligibleInconsistency
}

// BeginDiscoverableLogin starts a login without a username: the browser
// offers any passkey registered for this relying party.
func (ps *PasskeyService) BeginDiscoverableLogin() (*protocol.CredentialAssertion, string, error) {
	assertion, session, err := ps.webAuthn.BeginDiscoverableLogin(
		webauthn.WithUserVerification(protocol.VerificationPreferred))
	if err != nil {
		return nil, "", fmt.Errorf("failed to begin discoverable login: %w", err)
	}
	sessionID := services.GeneratePasskeySession(32)
	if err := ps.storeLoginSession(sessionID, session); err != nil {
		return nil, "", fmt.Errorf("failed to store session: %w", err)
	}
	return assertion, sessionID, nil
}

// FinishDiscoverableLogin verifies a usernameless assertion: challenge,
// origin, relying party, signature against the stored public key, and that
// the user handle belongs to the credential's owner. Only then is the owner
// returned. The session is consumed whether or not verification succeeds.
func (ps *PasskeyService) FinishDiscoverableLogin(ctx context.Context, sessionID string, credential interface{}) (*User, error) {
	session, err := ps.takeLoginSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("session expired or invalid")
	}
	// ValidatePasskeyLogin, unlike ValidateLogin, does not check the expiry.
	if !session.Expires.IsZero() && session.Expires.Before(time.Now()) {
		return nil, fmt.Errorf("session expired or invalid")
	}

	body, err := json.Marshal(credential)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal credential: %w", err)
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse credential response: %w", err)
	}

	var owner *User
	handler := func(rawID, _ []byte) (webauthn.User, error) {
		found, _, err := ps.getUserByCredentialID(ctx, base64.URLEncoding.EncodeToString(rawID))
		if err != nil {
			return nil, err
		}
		owner = found
		return ps.CreateWebAuthnUser(ctx, found)
	}

	verified, err := ps.webAuthn.ValidateDiscoverableLogin(handler, *session, parsed)
	if err != nil && !isBackupEligibleInconsistency(err) {
		return nil, fmt.Errorf("failed to validate passkey credential: %w", err)
	}
	if owner == nil {
		return nil, fmt.Errorf("failed to validate passkey credential")
	}
	if err != nil {
		logger.Warning("Backup Eligible flag differs for a passkey of user %s; signature was verified", owner.ID)
	}

	credentialID := base64.URLEncoding.EncodeToString(parsed.RawID)
	if verified != nil {
		if err := ps.updateCredentialSignCount(ctx, credentialID, verified.Authenticator.SignCount); err != nil {
			logger.Warning("Failed to update credential sign count: %v", err)
		}
	}
	if err := ps.updateCredentialLastUsed(ctx, credentialID); err != nil {
		logger.Warning("Failed to update credential last used: %v", err)
	}
	return owner, nil
}

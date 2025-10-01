package main

import (
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// PasskeyService handles WebAuthn operations
type PasskeyService struct {
	webAuthn *webauthn.WebAuthn
	gateway  *Gateway
}

// PasskeyCredential represents a stored passkey credential
type PasskeyCredential struct {
	ID           string     `json:"id"`
	UserID       string     `json:"user_id"`
	CredentialID string     `json:"credential_id"`
	PublicKey    []byte     `json:"public_key"`
	Name         string     `json:"name"`
	AAGUID       string     `json:"aaguid"`
	SignCount    int64      `json:"sign_count"`
	CreatedAt    time.Time  `json:"created_at"`
	LastUsed     *time.Time `json:"last_used"`
}

// WebAuthnUser implements the webauthn.User interface for our User type
type WebAuthnUser struct {
	ID          string
	Name        string
	DisplayName string
	Credentials []webauthn.Credential
}

// WebAuthnID returns the user ID
func (u WebAuthnUser) WebAuthnID() []byte {
	return []byte(u.ID)
}

// WebAuthnName returns the username
func (u WebAuthnUser) WebAuthnName() string {
	return u.Name
}

// WebAuthnDisplayName returns the display name
func (u WebAuthnUser) WebAuthnDisplayName() string {
	return u.DisplayName
}

// WebAuthnIcon returns the user icon URL
func (u WebAuthnUser) WebAuthnIcon() string {
	return ""
}

// WebAuthnCredentials returns the user's credentials
func (u WebAuthnUser) WebAuthnCredentials() []webauthn.Credential {
	return u.Credentials
}

// In-memory session storage (production should use Redis/database)
var registrationSessions = make(map[string]*webauthn.SessionData)
var loginSessions = make(map[string]*webauthn.SessionData)
var usernamelessSessions = make(map[string]*protocol.PublicKeyCredentialRequestOptions)

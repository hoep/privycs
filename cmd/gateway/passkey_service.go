package main

import (
	"fmt"

	"github.com/go-webauthn/webauthn/webauthn"
)

// NewPasskeyService creates a new passkey service
func NewPasskeyService(gateway *Gateway, rpID, rpOrigin string) (*PasskeyService, error) {
	// Include all valid origins for this RP ID
	origins := []string{rpOrigin}
	if rpID != "localhost" {
		// Add common subdomains that share the same RP ID
		origins = append(origins,
			fmt.Sprintf("https://%s", rpID),
			fmt.Sprintf("https://app.%s", rpID),
			fmt.Sprintf("https://www.%s", rpID),
		)
	}
	// Deduplicate
	seen := make(map[string]bool)
	uniqueOrigins := make([]string, 0, len(origins))
	for _, o := range origins {
		if !seen[o] {
			seen[o] = true
			uniqueOrigins = append(uniqueOrigins, o)
		}
	}

	wconfig := &webauthn.Config{
		RPDisplayName: "Privycs VPN Management",
		RPID:          rpID,
		RPOrigins:     uniqueOrigins,
	}

	webAuthn, err := webauthn.New(wconfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create WebAuthn instance: %w", err)
	}

	return &PasskeyService{
		webAuthn: webAuthn,
		gateway:  gateway,
	}, nil
}

package main

import (
	"fmt"

	"github.com/go-webauthn/webauthn/webauthn"
)

// NewPasskeyService creates a new passkey service
func NewPasskeyService(gateway *Gateway, rpID, rpOrigin string) (*PasskeyService, error) {
	wconfig := &webauthn.Config{
		RPDisplayName: "Privycs VPN Management",
		RPID:          rpID,
		RPOrigins:     []string{rpOrigin},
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

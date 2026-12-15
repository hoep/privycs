package main

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/go-webauthn/webauthn/webauthn"
)

// NewPasskeyService creates a new passkey service. extraOrigins are the origins
// the console is actually served from (gateway.cors_origins and
// frontend.api_base_url); only https origins within the RP ID domain are kept.
func NewPasskeyService(gateway *Gateway, rpID, rpOrigin string, extraOrigins ...string) (*PasskeyService, error) {
	// Include all valid origins for this RP ID
	origins := []string{rpOrigin}
	if rpID != "localhost" {
		// Add common subdomains that share the same RP ID
		origins = append(origins,
			fmt.Sprintf("https://%s", rpID),
			fmt.Sprintf("https://app.%s", rpID),
			fmt.Sprintf("https://www.%s", rpID),
		)
		// A console under another name (e.g. vpn.example.com) was not in the
		// list, so registering a passkey there failed with "Error validating
		// origin".
		for _, o := range extraOrigins {
			if passkeyOriginInScope(o, rpID) {
				origins = append(origins, strings.TrimSuffix(o, "/"))
			}
		}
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

// passkeyOriginInScope reports whether origin is an https origin whose host is
// the RP ID or a subdomain of it: the only origins a WebAuthn credential for
// that RP ID may be used from.
func passkeyOriginInScope(origin, rpID string) bool {
	u, err := url.Parse(strings.TrimSuffix(origin, "/"))
	if err != nil || u.Scheme != "https" || u.Path != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	rp := strings.ToLower(rpID)
	return host == rp || strings.HasSuffix(host, "."+rp)
}

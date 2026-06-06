package services

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// strongSwan Android app (.sswan) profile generation, extracted from cmd/gateway's
// ipsec_mobile_profiles.go. Marshals connection params + embedded PKCS#12 to JSON.
// The per-download UUID is random (uuid.New), so output is intentionally NOT
// deterministic. The strongSwan deploy stays in cmd/gateway.

// SSWANProfile represents the strongSwan Android app profile format.
type SSWANProfile struct {
	UUID   string      `json:"uuid"`
	Name   string      `json:"name"`
	Type   string      `json:"type"`
	Remote SSWANRemote `json:"remote"`
	Local  SSWANLocal  `json:"local"`
	// MTU advertised to the client. Mirrors the Android SswanConfig.mtu
	// field and the desktop sswanProfile.MTU field. Emitted only when
	// the source interface is an overlay (double-encapsulation needs
	// reduced MTU); otherwise omitempty leaves it unset and clients
	// fall back to their own auto-detection.
	MTU            int      `json:"mtu,omitempty"`
	SplitTunneling []string `json:"split-tunneling,omitempty"`
	DNSServers     []string `json:"dns-servers,omitempty"`
	// MacOSSignedProfileBase64 is a base64-encoded, S/MIME-signed
	// Apple .mobileconfig generated server-side from the same
	// services.MobileProfileParams as the iOS profile endpoint emits.
	// Privycs-Pro-macOS clients prefer this field over client-side
	// generation: the Apple install dialog reads "Verified" instead
	// of "Unsigned", and the macOS signing problem is solved without
	// shipping a signing cert in the desktop binary. Older macOS
	// clients ignore the field; non-macOS clients ignore it. Empty
	// when signing is unavailable (no signing cert, openssl smime
	// failed, etc.) — clients fall back to local generation in that
	// case.
	MacOSSignedProfileBase64 string `json:"macos_signed_profile,omitempty"`
}

// SSWANRemote contains the remote (server) configuration.
type SSWANRemote struct {
	Addr string `json:"addr"`
	ID   string `json:"id,omitempty"`
}

// SSWANLocal contains the local (client) configuration.
type SSWANLocal struct {
	ID       string `json:"id,omitempty"`
	P12      string `json:"p12,omitempty"`
	Password string `json:"p12-password,omitempty"`
	// RFC 8784 PPK identifier and 256-bit secret (hex-encoded). Both
	// are emitted only when the source interface is pq_safe and the
	// agent-key decryption succeeded server-side. Consumed by the
	// Privycs Android client (which carries them into libcharon via
	// a vendored strongSwan patch). Older clients silently ignore
	// these fields thanks to JSON unknown-field tolerance.
	PPKID  string `json:"ppk_id,omitempty"`
	PPKPSK string `json:"ppk_psk,omitempty"`
}

// generateAndroidSSWANProfile generates a strongSwan Android app profile (.sswan).
// The profile is a JSON file containing connection parameters and an embedded
// PKCS#12 bundle as base64.
func GenerateAndroidSSWANProfile(params MobileProfileParams) ([]byte, error) {
	profile := SSWANProfile{
		UUID: uuid.New().String(),
		Name: params.ProfileDisplayName,
		Type: "ikev2-cert",
		Remote: SSWANRemote{
			Addr: params.RemoteAddress,
			ID:   params.RemoteID,
		},
		Local: SSWANLocal{
			ID:       params.LocalID,
			P12:      params.PKCS12Base64,
			Password: params.PKCS12Password,
			PPKID:    params.PPKID,
			PPKPSK:   params.PPKSecret,
		},
		MTU:                      params.MTU,
		SplitTunneling:           params.BypassNetworks,
		DNSServers:               params.DNSServers,
		MacOSSignedProfileBase64: params.MacOSSignedProfileBase64,
	}

	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal sswan profile: %w", err)
	}

	return data, nil
}

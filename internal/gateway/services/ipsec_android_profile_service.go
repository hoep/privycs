package services

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// strongSwan Android app (.sswan) profile generation, extracted from cmd/gateway's
// ipsec_mobile_profiles.go. Marshals connection params + embedded PKCS#12 to JSON.
// The strongSwan deploy stays in cmd/gateway.
//
// The profile UUID is DETERMINISTIC (UUID v5 from a fixed namespace + the stable
// connection identity), mirroring the iOS .mobileconfig. The Privycs Android
// client keys the installed-PKCS#12-KeyChain-alias by this UUID
// (IpSecTunnel.kt: KEY_ALIAS_PREFIX + uuid). A random per-download UUID forced
// the user to re-install the client cert into the Android KeyChain on EVERY
// re-download (connect() throws IllegalStateException without an installed
// alias, before any IKE is sent). A stable UUID lets the install survive a
// re-download.

// privycsSswanNamespace is the fixed UUID namespace for deriving deterministic
// .sswan profile UUIDs. Stable forever — changing it would orphan every
// previously-installed KeyChain alias.
var privycsSswanNamespace = uuid.MustParse("b6c1f2a4-7d3e-5c89-9f10-2a4b6c8d0e12")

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
	// Cert is the base64-DER server trust anchor (the standard strongSwan
	// .sswan "remote.cert" field). For self-signed interfaces this is the
	// Privycs CA; for public-cert (Let's Encrypt) interfaces it is the
	// self-signed ISRG Root X1. Without it the strongSwan Android client has
	// no trust anchor for the LE server cert (the embedded P12 only carries
	// the Privycs CLIENT CA), so the public-cert handshake fails. Emitted
	// only when a CA is available.
	Cert string `json:"cert,omitempty"`
	// CertChain, for public-cert (LE) interfaces, is the full PEM chain
	// (intermediate(s) + ISRG Root X1). The Privycs Android client imports each
	// cert into strongSwan's own trusted-certificate store (NOT the Android
	// KeyChain, which strips unrelated CAs from the P12) so it can build
	// leaf -> intermediate(s) -> root: strongSwan 6.0.x does not transmit the
	// intermediate chain in IKE_AUTH and the client has no AIA fetch. Empty for
	// self-signed interfaces (the P12 already carries the matching CA).
	CertChain string `json:"cert_chain,omitempty"`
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
	// Deterministic UUID from the stable connection identity (remote host +
	// client identity), so re-downloads keep the same UUID and the Android
	// KeyChain cert install survives. See privycsSswanNamespace.
	profile := SSWANProfile{
		UUID: uuid.NewSHA1(privycsSswanNamespace, []byte(params.RemoteAddress+"|"+params.LocalID)).String(),
		Name: params.ProfileDisplayName,
		Type: "ikev2-cert",
		Remote: SSWANRemote{
			Addr:      params.RemoteAddress,
			ID:        params.RemoteID,
			Cert:      params.CACertBase64,
			CertChain: params.CertChainPEM,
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

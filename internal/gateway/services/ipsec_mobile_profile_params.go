package services

// MobileProfileParams struct { is the data needed to render every IPSec mobile/desktop
// VPN profile. Relocated from cmd/gateway so the profile generators can move to
// the service layer. All fields are primitives/[]string (flat, no cmd/gateway types).
type MobileProfileParams struct {
	// Connection identification
	ConnectionName string
	RemoteAddress  string
	RemoteID       string
	LocalID        string

	// Crypto proposals
	IKEProposals string
	ESPProposals string

	// PKCS12 bundle (DER bytes, base64-encoded for embedding)
	PKCS12Base64   string
	PKCS12Password string

	// CA certificate (DER bytes, base64-encoded for trust root)
	CACertBase64 string

	// CertChainPEM, for public-cert (Let's Encrypt) interfaces, carries the full
	// PUBLIC intermediate chain + root as a PEM bundle (intermediate(s) + ISRG
	// Root X1). The Android .sswan emits it as remote.cert_chain so the Privycs
	// Android client can import the intermediates into strongSwan's own trust
	// store — Android's KeyChain strips unrelated CAs from the P12, and
	// strongSwan 6.0.x does not transmit the intermediate chain in IKE_AUTH, so
	// the client otherwise cannot build leaf -> intermediates -> root. Empty for
	// self-signed interfaces.
	CertChainPEM string

	// Certificate key type for Apple profile (RSA, ECDSA256, ECDSA384, ECDSA521)
	CertKeyType string

	// Split tunneling (bypass networks)
	BypassNetworks []string

	// Server networks (push_routes from interface-level, split-include)
	ServerNetworks []string

	// Peer networks (connection-level, networks behind peer)
	PeerNetworks []string

	// DNS servers (from agent_configurations)
	DNSServers []string

	// Internal domain suffixes for SupplementalMatchDomains (e.g., "privycs.internal")
	DomainSuffixes []string

	// DoT server hostname for TLS ServerName (SNI validation)
	// Derived from the VPN server FQDN, must match the TLS certificate
	DoTServerName string

	// Interface role (overlay_clients, server, etc.)
	InterfaceRole string

	// Profile metadata
	ProfileDisplayName string
	ProfileDescription string
	OrganizationName   string

	// RFC 8784 PPK material. Empty when the source interface is not
	// pq_safe or decryption of ppk_secret_encrypted with the agent key
	// failed. PPKSecret is the raw 64-char hex string of the 256-bit
	// secret. Currently consumed only by generateAndroidSSWANProfile.
	PPKID     string
	PPKSecret string

	// MTU advertised to the client. Currently emitted by
	// generateAndroidSSWANProfile only — Android + desktop-macOS clients
	// pick it up. Default 0 means "let the client auto-detect" which is
	// the right behaviour for site-to-site / non-overlay servers.
	MTU int

	// MacOSSignedProfileBase64 is a pre-built signed iOS-style
	// .mobileconfig (PKCS#7 S/MIME via signMobileConfig) that the
	// Android-profile handler embeds inline in the .sswan so the
	// desktop-macOS-Pro client can install a Verified profile via
	// the System Settings dialog instead of generating an unsigned
	// one client-side. The HandleDownloadIPSecAndroidProfile handler
	// fills this in after generateIOSMobileConfig produces the bytes.
	MacOSSignedProfileBase64 string

	// MacOSPayloadScope, when non-empty, drives the iOS template's
	// optional PayloadScope key. Set to "System" by
	// buildSignedMacOSMobileConfig so the embedded macOS profile
	// installs system-wide and surfaces in `scutil --nc list`. Left
	// empty for genuine iOS profiles — iOS doesn't honour the System
	// scope on consumer devices.
	MacOSPayloadScope string

	// SuppressOSOnDemand omits the OnDemandEnabled / OnDemandRules
	// payload from the generated .mobileconfig. Set true for the
	// Privycs-Mac-Pro embedded variant: the Privycs app itself owns
	// Connect-on-Demand (NetworkMonitor + Settings.ConnectOnDemand),
	// and an OS-level OnDemand handler running alongside causes
	// flapping connects. iOS profiles keep OS-level OnDemand because
	// the iOS Privycs app does not yet implement its own variant.
	SuppressOSOnDemand bool
}

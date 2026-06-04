package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net"
	"strings"
	"text/template"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/gateway/services"
)

// ============================================================================
// IPSec Mobile Profile Generation
// ============================================================================
//
// Generates mobile device VPN profiles for IPSec/IKEv2 connections:
//   - iOS .mobileconfig (Apple Configuration Profile XML plist)
//   - Android .sswan (strongSwan app JSON profile)
//
// Both formats embed a PKCS#12 bundle containing the client certificate,
// private key, and CA certificate chain.
// ============================================================================

// ============================================================================
// COMMON TYPES
// ============================================================================

// MobileProfileParams contains all data needed to generate a mobile profile.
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

// ============================================================================
// iOS .mobileconfig GENERATION
// ============================================================================

// Apple Configuration Profile XML template for IKEv2 VPN
const iosMobileConfigTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>PayloadContent</key>
	<array>
		<!-- CA Certificate Trust Root Payload -->
		<dict>
			<key>PayloadType</key>
			<string>com.apple.security.root</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
			<key>PayloadIdentifier</key>
			<string>com.privycs.vpn.ca.{{.CAUUID}}</string>
			<key>PayloadUUID</key>
			<string>{{.CAUUID}}</string>
			<key>PayloadDisplayName</key>
			<string>{{.CACommonName}}</string>
			<key>PayloadContent</key>
			<data>{{.CACertBase64}}</data>
		</dict>
		<!-- PKCS12 Certificate Payload -->
		<dict>
			<key>PayloadType</key>
			<string>com.apple.security.pkcs12</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
			<key>PayloadIdentifier</key>
			<string>com.privycs.vpn.cert.{{.CertUUID}}</string>
			<key>PayloadUUID</key>
			<string>{{.CertUUID}}</string>
			<key>PayloadDisplayName</key>
			<string>{{.ProfileDisplayName}} Certificate</string>
			<key>PayloadContent</key>
			<data>{{.PKCS12Base64}}</data>
			<key>Password</key>
			<string>{{.PKCS12Password}}</string>
		</dict>
		<!-- IKEv2 VPN Payload -->
		<dict>
			<key>PayloadType</key>
			<string>com.apple.vpn.managed</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
			<key>PayloadIdentifier</key>
			<string>com.privycs.vpn.ikev2.{{.VPNUUID}}</string>
			<key>PayloadUUID</key>
			<string>{{.VPNUUID}}</string>
			<key>PayloadDisplayName</key>
			<string>{{.ProfileDisplayName}}</string>
			<key>UserDefinedName</key>
			<string>{{.ProfileDisplayName}}</string>
			<key>VPNType</key>
			<string>IKEv2</string>
			<key>IKEv2</key>
			<dict>
				<key>RemoteAddress</key>
				<string>{{.RemoteAddress}}</string>
				<key>RemoteIdentifier</key>
				<string>{{.RemoteID}}</string>
				<key>LocalIdentifier</key>
				<string>{{.LocalID}}</string>
				<key>AuthenticationMethod</key>
				<string>Certificate</string>
				<key>PayloadCertificateUUID</key>
				<string>{{.CertUUID}}</string>
				<key>CertificateType</key>
				<string>{{.CertKeyType}}</string>
				<key>ServerCertificateIssuerCommonName</key>
				<string>{{.CACommonName}}</string>
				<key>EnablePFS</key>
				<true/>
				<key>IKESecurityAssociationParameters</key>
				<dict>
					<key>EncryptionAlgorithm</key>
					<string>{{.IKEEncryption}}</string>
					<key>IntegrityAlgorithm</key>
					<string>{{.IKEIntegrity}}</string>
					<key>DiffieHellmanGroup</key>
					<integer>{{.IKEDHGroup}}</integer>
				</dict>
				<key>ChildSecurityAssociationParameters</key>
				<dict>
					<key>EncryptionAlgorithm</key>
					<string>{{.ESPEncryption}}</string>
					<key>IntegrityAlgorithm</key>
					<string>{{.ESPIntegrity}}</string>
					<key>DiffieHellmanGroup</key>
					<integer>{{.ESPDHGroup}}</integer>
				</dict>{{if .HasOnDemandRules}}
				<key>OnDemandEnabled</key>
				<integer>1</integer>
				<key>OnDemandRules</key>
				<array>
					<dict>
						<key>Action</key>
						<string>Connect</string>
					</dict>
				</array>{{end}}
			</dict>{{if .HasDNSServers}}
			<key>DNS</key>
			<dict>
				<key>ServerAddresses</key>
				<array>{{range .DNSServers}}
					<string>{{.}}</string>{{end}}
				</array>
				<!-- Catch-all: route ALL DNS through VPN DNS. dnsmasq forwards unknown
				     domains to upstream automatically. -->
				<key>SupplementalMatchDomains</key>
				<array>
					<string></string>
				</array>{{if .DomainSuffixes}}
				<key>DomainName</key>
				<string>{{index .DomainSuffixes 0}}</string>
				<key>SearchDomains</key>
				<array>{{range .DomainSuffixes}}
					<string>{{.}}</string>{{end}}
				</array>{{end}}
			</dict>{{end}}
			<key>IncludeAllNetworks</key>
			{{if .HasBypassNetworks}}<false/>{{else}}<true/>{{end}}
			<key>ExcludeLocalNetworks</key>
			<true/>
			<key>EnforceRoutes</key>
			<true/>{{if .HasBypassNetworks}}
			<!-- Split-tunnel: VPN is primary route; excluded networks are
			     carved out so the client reaches them via its own path
			     (e.g. site2site). DNS servers are re-included as host
			     routes so name resolution stays on the VPN. -->
			<key>IPv4</key>
			<dict>
				<key>OverridePrimary</key>
				<integer>1</integer>{{if .DNSIncludeV4}}
				<key>IncludedRoutes</key>
				<array>{{range .DNSIncludeV4}}
					<dict>
						<key>DestinationAddress</key>
						<string>{{.Address}}</string>
						<key>DestinationSubnetMask</key>
						<string>{{.Mask}}</string>
					</dict>{{end}}
				</array>{{end}}{{if .ExcludedV4}}
				<key>ExcludedRoutes</key>
				<array>{{range .ExcludedV4}}
					<dict>
						<key>DestinationAddress</key>
						<string>{{.Address}}</string>
						<key>DestinationSubnetMask</key>
						<string>{{.Mask}}</string>
					</dict>{{end}}
				</array>{{end}}
			</dict>
			<key>IPv6</key>
			<dict>
				<key>OverridePrimary</key>
				<integer>1</integer>{{if .DNSIncludeV6}}
				<key>IncludedRoutes</key>
				<array>{{range .DNSIncludeV6}}
					<dict>
						<key>DestinationAddress</key>
						<string>{{.Address}}</string>
						<key>DestinationPrefixLength</key>
						<integer>{{.Prefix}}</integer>
					</dict>{{end}}
				</array>{{end}}{{if .ExcludedV6}}
				<key>ExcludedRoutes</key>
				<array>{{range .ExcludedV6}}
					<dict>
						<key>DestinationAddress</key>
						<string>{{.Address}}</string>
						<key>DestinationPrefixLength</key>
						<integer>{{.Prefix}}</integer>
					</dict>{{end}}
				</array>{{end}}
			</dict>{{end}}{{if eq .InterfaceRole "overlay_clients"}}
			<!-- Reduced MTU for overlay routing (double encapsulation: IPSec + WireGuard exit) -->
			<key>TunnelMTU</key>
			<integer>1320</integer>{{end}}
		</dict>{{if .DoTServerName}}{{if .DomainSuffixes}}
		<!-- DNS Settings Payload: DoT for internal domains only -->
		<!-- Scoped to internal domain suffixes instead of catch-all to avoid -->
		<!-- breaking Apple services (FaceTime, iMessage, APNs) that rely on -->
		<!-- direct DNS resolution. The VPN DNS payload already has catch-all -->
		<!-- SupplementalMatchDomains for tunnel-level DNS routing, and the -->
		<!-- dnsmasq _dns.resolver.arpa block prevents iOS ODoH auto-upgrade. -->
		<dict>
			<key>PayloadType</key>
			<string>com.apple.dnsSettings.managed</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
			<key>PayloadIdentifier</key>
			<string>com.privycs.vpn.dns.{{.DNSUUID}}</string>
			<key>PayloadUUID</key>
			<string>{{.DNSUUID}}</string>
			<key>PayloadDisplayName</key>
			<string>Privycs DNS Settings</string>
			<key>DNSSettings</key>
			<dict>
				<key>DNSProtocol</key>
				<string>TLS</string>
				<key>ServerName</key>
				<string>{{.DoTServerName}}</string>
				<key>ServerAddresses</key>
				<array>{{range .DNSServers}}
					<string>{{.}}</string>{{end}}
				</array>
				<!-- Only route internal domains through DoT. Apple service DNS -->
				<!-- (FaceTime, iMessage, APNs) resolves normally. -->
				<key>SupplementalMatchDomains</key>
				<array>{{range .DomainSuffixes}}
					<string>{{.}}</string>{{end}}
				</array>
			</dict>
			<key>OnDemandRules</key>
			<array>
				<dict>
					<key>Action</key>
					<string>Connect</string>
					<key>InterfaceTypeMatch</key>
					<string>WiFi</string>
				</dict>
				<dict>
					<key>Action</key>
					<string>Connect</string>
					<key>InterfaceTypeMatch</key>
					<string>Cellular</string>
				</dict>
			</array>
		</dict>{{end}}{{end}}
		<!-- Restrictions Payload: Disable iCloud Private Relay -->
		<!-- Safari sends HTTP requests through Apple/Cloudflare Private Relay, -->
		<!-- which does its OWN DNS resolution on the egress relay (Cloudflare). -->
		<!-- Internal domains get NXDOMAIN from Cloudflare even though VPN DNS -->
		<!-- resolves them correctly. Disabling Private Relay forces Safari to -->
		<!-- use direct connections with VPN DNS resolution results. -->
		<dict>
			<key>PayloadType</key>
			<string>com.apple.applicationaccess</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
			<key>PayloadIdentifier</key>
			<string>com.privycs.vpn.restrictions.{{.RestrictionsUUID}}</string>
			<key>PayloadUUID</key>
			<string>{{.RestrictionsUUID}}</string>
			<key>PayloadDisplayName</key>
			<string>Privycs VPN Restrictions</string>
			<key>allowCloudPrivateRelay</key>
			<false/>
		</dict>
	</array>
	<key>PayloadDisplayName</key>
	<string>{{.ProfileDisplayName}}</string>
	<key>PayloadDescription</key>
	<string>{{.ProfileDescription}}</string>
	<key>PayloadIdentifier</key>
	<string>com.privycs.vpn.profile.{{.ProfileUUID}}</string>
	<key>PayloadUUID</key>
	<string>{{.ProfileUUID}}</string>
	<key>PayloadType</key>
	<string>Configuration</string>
	<key>PayloadVersion</key>
	<integer>1</integer>{{if .PayloadScope}}
	<key>PayloadScope</key>
	<string>{{.PayloadScope}}</string>{{end}}{{if .OrganizationName}}
	<key>PayloadOrganization</key>
	<string>{{.OrganizationName}}</string>{{end}}
	<key>PayloadRemovalDisallowed</key>
	<false/>
</dict>
</plist>`

// appleRouteV4 / appleRouteV6 are split-tunnel route entries for the Apple
// IKEv2 VPN payload IPv4 / IPv6 dictionaries.
type appleRouteV4 struct {
	Address string // network address, e.g. 10.10.10.0
	Mask    string // dotted netmask, e.g. 255.255.255.0
}

type appleRouteV6 struct {
	Address string // network address, e.g. 2001:db8:b:14ee::
	Prefix  int    // prefix length, e.g. 64
}

// iosTemplateData holds the expanded parameters for the iOS template.
type iosTemplateData struct {
	MobileProfileParams
	ProfileUUID       string
	CertUUID          string
	CAUUID            string
	VPNUUID           string
	DNSUUID           string
	RestrictionsUUID  string
	DoTServerName     string
	CACommonName      string
	IKEEncryption     string
	IKEIntegrity      string
	IKEDHGroup        int
	ESPEncryption     string
	ESPIntegrity      string
	ESPDHGroup        int
	HasOnDemandRules  bool
	HasBypassNetworks bool
	HasDNSServers     bool
	// PayloadScope hints to the OS at which level the profile lives.
	// Empty (= absent) on iOS — single-user device, scope is implied.
	// "System" on macOS so the embedded VPN payload registers with
	// scutil --nc (which only enumerates system-scope services since
	// Sonoma; user-scope profile-installed VPNs are invisible to
	// scutil and to the desktop client's pre-flight check).
	PayloadScope string
	// Apple split-tunnel routes -- populated only when excluded networks
	// exist. The template gates IncludeAllNetworks off in that case and
	// emits IPv4/IPv6 dicts with OverridePrimary + ExcludedRoutes.
	ExcludedV4   []appleRouteV4
	ExcludedV6   []appleRouteV6
	DNSIncludeV4 []appleRouteV4 // DNS servers forced through VPN (/32) even if inside an excluded net
	DNSIncludeV6 []appleRouteV6 // DNS servers forced through VPN (/128)
}

// privycsUUIDNamespace is a fixed namespace UUID for generating deterministic
// (v5) UUIDs for iOS profile payloads. Using a stable namespace ensures that
// re-downloading a profile for the same connection produces identical
// PayloadIdentifier/PayloadUUID values, so iOS replaces the old profile
// instead of installing a duplicate alongside it.
var privycsUUIDNamespace = uuid.MustParse("a1b2c3d4-e5f6-7890-abcd-ef1234567890")

// generateIOSMobileConfig generates an Apple Configuration Profile (.mobileconfig)
// for IKEv2 VPN with certificate-based authentication.
func generateIOSMobileConfig(params MobileProfileParams, caCommonName string) ([]byte, error) {
	// When DB proposals are empty, use the same defaults as the agent's
	// strongSwan config generator to ensure client and server proposals match.
	ikeProposals := params.IKEProposals
	if ikeProposals == "" {
		ikeProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}
	espProposals := params.ESPProposals
	if espProposals == "" {
		// Include DH group for PFS in Child SA, matching the IKE default
		espProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}

	// Parse IKE proposals into Apple-compatible values
	ikeEnc, ikeInt, ikeDH := parseProposalForApple(ikeProposals)
	espEnc, espInt, espDH := parseProposalForApple(espProposals)

	// Generate deterministic UUIDs from the connection name so that
	// re-downloading a profile for the same connection always produces
	// identical PayloadIdentifier/PayloadUUID values. This makes iOS
	// REPLACE the old profile instead of installing a duplicate.
	// Apple split-tunnel: Apple ignores ExcludedRoutes when
	// IncludeAllNetworks is true, so the template gates IncludeAllNetworks
	// off when excluded networks exist and instead emits IPv4/IPv6 dicts
	// with OverridePrimary + ExcludedRoutes. DNS servers are re-included as
	// host routes (/32 or /128) so name resolution stays on the VPN even
	// when the DNS server sits inside an excluded network.
	var excludedV4 []appleRouteV4
	var excludedV6 []appleRouteV6
	for _, n := range params.BypassNetworks {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		_, ipnet, errCIDR := net.ParseCIDR(n)
		if errCIDR != nil {
			continue
		}
		if ipnet.IP.To4() != nil {
			excludedV4 = append(excludedV4, appleRouteV4{
				Address: ipnet.IP.String(),
				Mask:    net.IP(ipnet.Mask).String(),
			})
		} else {
			ones, _ := ipnet.Mask.Size()
			excludedV6 = append(excludedV6, appleRouteV6{
				Address: ipnet.IP.String(),
				Prefix:  ones,
			})
		}
	}
	var dnsIncludeV4 []appleRouteV4
	var dnsIncludeV6 []appleRouteV6
	for _, d := range params.DNSServers {
		ip := net.ParseIP(strings.TrimSpace(d))
		if ip == nil {
			continue
		}
		if ip.To4() != nil {
			dnsIncludeV4 = append(dnsIncludeV4, appleRouteV4{Address: ip.String(), Mask: "255.255.255.255"})
		} else {
			dnsIncludeV6 = append(dnsIncludeV6, appleRouteV6{Address: ip.String(), Prefix: 128})
		}
	}

	connSeed := params.ConnectionName
	data := iosTemplateData{
		MobileProfileParams: params,
		ProfileUUID:         uuid.NewSHA1(privycsUUIDNamespace, []byte("profile:"+connSeed)).String(),
		CertUUID:            uuid.NewSHA1(privycsUUIDNamespace, []byte("cert:"+connSeed)).String(),
		CAUUID:              uuid.NewSHA1(privycsUUIDNamespace, []byte("ca:"+connSeed)).String(),
		VPNUUID:             uuid.NewSHA1(privycsUUIDNamespace, []byte("vpn:"+connSeed)).String(),
		DNSUUID:             uuid.NewSHA1(privycsUUIDNamespace, []byte("dns:"+connSeed)).String(),
		RestrictionsUUID:    uuid.NewSHA1(privycsUUIDNamespace, []byte("restrictions:"+connSeed)).String(),
		// DoT DNS Settings payload with catch-all SupplementalMatchDomains.
		// iOS ignores VPN DNS (port 53) and uses encrypted DNS (ODoH/QUIC) for ALL
		// queries. Catch-all ("") forces ALL DNS through DoT, overriding Private Relay.
		// CoreDNS DoT forwards internal domains to local zone files, external domains
		// directly to upstream DNS servers (bypassing dnsmasq for performance).
		DoTServerName: params.DoTServerName,
		CACommonName:  caCommonName,
		IKEEncryption: ikeEnc,
		IKEIntegrity:  ikeInt,
		IKEDHGroup:    ikeDH,
		ESPEncryption: espEnc,
		ESPIntegrity:  espInt,
		ESPDHGroup:    espDH,
		// OnDemand: ON by default for iOS / Windows-installed
		// profiles where the OS owns the lifecycle, OFF for the
		// Privycs-Mac-Pro embedded profile because the Privycs app
		// itself drives Connect-on-Demand via NetworkMonitor +
		// Settings.ConnectOnDemand. Two OnDemand handlers fighting
		// over the same VPN service produces flapping reconnects.
		HasOnDemandRules:  !params.SuppressOSOnDemand,
		HasBypassNetworks: len(params.BypassNetworks) > 0,
		HasDNSServers:     len(params.DNSServers) > 0,
		PayloadScope:      params.MacOSPayloadScope,
		ExcludedV4:        excludedV4,
		ExcludedV6:        excludedV6,
		DNSIncludeV4:      dnsIncludeV4,
		DNSIncludeV6:      dnsIncludeV6,
	}

	tmpl, err := template.New("mobileconfig").Parse(iosMobileConfigTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.Bytes(), nil
}

// parseProposalForApple converts strongSwan proposal strings to Apple VPN profile values.
// Input: "aes256-sha256-modp2048" or "aes256gcm16-sha384-ecp384"
// Returns: encryption algorithm, integrity algorithm, DH group number
func parseProposalForApple(proposal string) (encryption, integrity string, dhGroup int) {
	// Default values
	encryption = "AES-256"
	integrity = "SHA2-256"
	dhGroup = 14 // modp2048

	if proposal == "" {
		return
	}

	// Take the first proposal if comma-separated
	parts := strings.Split(proposal, ",")
	firstProposal := strings.TrimSpace(parts[0])

	// Split into components (encryption-integrity-dhgroup)
	components := strings.Split(firstProposal, "-")

	for _, comp := range components {
		comp = strings.ToLower(comp)
		switch {
		// Encryption algorithms
		case comp == "aes256gcm16" || comp == "aes256gcm128":
			encryption = "AES-256-GCM"
		case comp == "aes256" || comp == "aes256cbc":
			encryption = "AES-256"
		case comp == "aes128gcm16" || comp == "aes128gcm128":
			encryption = "AES-128-GCM"
		case comp == "aes128":
			encryption = "AES-128"
		case comp == "chacha20poly1305":
			encryption = "ChaCha20Poly1305"

		// Integrity algorithms
		case comp == "sha256" || comp == "sha2_256" || comp == "prfsha256":
			integrity = "SHA2-256"
		case comp == "sha384" || comp == "sha2_384" || comp == "prfsha384":
			integrity = "SHA2-384"
		case comp == "sha512" || comp == "sha2_512" || comp == "prfsha512":
			integrity = "SHA2-512"
		case comp == "sha1":
			integrity = "SHA1-96"

		// DH Groups
		case comp == "modp2048":
			dhGroup = 14
		case comp == "modp3072":
			dhGroup = 15
		case comp == "modp4096":
			dhGroup = 16
		case comp == "ecp256":
			dhGroup = 19
		case comp == "ecp384":
			dhGroup = 20
		case comp == "ecp521":
			dhGroup = 21
		case comp == "curve25519":
			dhGroup = 31
		}
	}

	return
}

// ============================================================================
// ANDROID .sswan GENERATION
// ============================================================================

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
	// MobileProfileParams as the iOS profile endpoint emits.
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
func generateAndroidSSWANProfile(params MobileProfileParams) ([]byte, error) {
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

// ============================================================================
// WINDOWS POWERSHELL PROFILE GENERATION
// ============================================================================

// Windows polyglot .cmd template for IKEv2 VPN setup with certificate auth.
// The file works as both a .cmd batch script AND a PowerShell script:
//   - When double-clicked: the batch section auto-elevates as Administrator
//     and re-launches itself as PowerShell with -ExecutionPolicy Bypass
//   - The PowerShell section handles cert import + VPN creation
//
// No manual steps required -- just double-click.
const windowsPowerShellTemplate = `<# :
@echo off
title Privycs VPN Setup - {{.ConnectionName}}
:: =========================================================================
:: Privycs VPN Setup - {{.ConnectionName}}
:: =========================================================================
:: Double-click this file to install. Administrator privileges will be
:: requested automatically.
:: =========================================================================

:: Check for administrator privileges
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo Requesting administrator privileges...
    powershell -Command "Start-Process cmd.exe -ArgumentList '/c \"%~f0\"' -Verb RunAs"
    exit /b
)

:: Copy as .ps1 and run (PowerShell requires .ps1 extension)
copy "%~f0" "%TEMP%\privycs-vpn-setup.ps1" >nul
powershell -ExecutionPolicy Bypass -NoProfile -File "%TEMP%\privycs-vpn-setup.ps1"
del "%TEMP%\privycs-vpn-setup.ps1" >nul 2>&1
echo.
pause
exit /b
#>

# =============================================================================
# Privycs VPN Setup - {{.ConnectionName}}
# =============================================================================

$ErrorActionPreference = "Stop"
$VPNName = "{{.ConnectionName}}"

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " Privycs VPN Setup: $VPNName" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# ---------------------------------------------------------------------------
# Step 1: Import CA Certificate into Trusted Root Store
# ---------------------------------------------------------------------------
Write-Host "[1/4] Importing CA certificate..." -ForegroundColor Yellow

$caCertBase64 = @"
{{.CACertBase64Wrapped}}
"@

$caCertBytes = [Convert]::FromBase64String(($caCertBase64 -replace '\s',''))
$caCert = [System.Security.Cryptography.X509Certificates.X509Certificate2]::new($caCertBytes)
$caStore = New-Object System.Security.Cryptography.X509Certificates.X509Store("Root", "LocalMachine")
$caStore.Open("ReadWrite")
$caStore.Add($caCert)
$caStore.Close()
Write-Host "  CA certificate imported: $($caCert.Subject)" -ForegroundColor Green

# ---------------------------------------------------------------------------
# Step 2: Import Client PKCS#12 Certificate
# ---------------------------------------------------------------------------
Write-Host "[2/4] Importing client certificate..." -ForegroundColor Yellow

# Remove any existing client certs from the same CA to avoid certificate selection conflicts.
# Windows IKEv2 can pick the wrong cert when multiple certs from the same CA exist.
$caThumbprint = $caCert.Thumbprint
Get-ChildItem Cert:\LocalMachine\My | Where-Object {
    $chain = New-Object System.Security.Cryptography.X509Certificates.X509Chain
    $chain.Build($_) | Out-Null
    $chain.ChainElements | Where-Object { $_.Certificate.Thumbprint -eq $caThumbprint }
} | Remove-Item -Force -ErrorAction SilentlyContinue
Write-Host "  Cleaned up old certificates from same CA" -ForegroundColor DarkYellow

$p12Base64 = @"
{{.PKCS12Base64Wrapped}}
"@

$p12Bytes = [Convert]::FromBase64String(($p12Base64 -replace '\s',''))
$p12TempFile = [System.IO.Path]::Combine([System.IO.Path]::GetTempPath(), "privycs-cert-$([guid]::NewGuid().ToString('N').Substring(0,8)).p12")
[System.IO.File]::WriteAllBytes($p12TempFile, $p12Bytes)

# Use certutil for PKCS12 import - the most reliable method for machine certificates.
# Unlike Import-PfxCertificate and .NET X509Certificate2, certutil always stores the
# private key in the machine key container when run elevated, which is required for
# the IKEEXT service (runs as Network Service) to access the key.
$certutilOutput = certutil -f -p "{{.PKCS12Password}}" -importPFX My $p12TempFile 2>&1
$certutilExitCode = $LASTEXITCODE
Remove-Item $p12TempFile -Force -ErrorAction SilentlyContinue

if ($certutilExitCode -ne 0) {
    Write-Host "  ERROR: certutil import failed (exit code $certutilExitCode)" -ForegroundColor Red
    Write-Host "  $certutilOutput" -ForegroundColor Red
    Write-Host "" -ForegroundColor Red
    Write-Host "  Trying fallback import via .NET..." -ForegroundColor Yellow
    $p12TempFile2 = [System.IO.Path]::Combine([System.IO.Path]::GetTempPath(), "privycs-cert-fb.p12")
    [System.IO.File]::WriteAllBytes($p12TempFile2, $p12Bytes)
    $keyFlags = [System.Security.Cryptography.X509Certificates.X509KeyStorageFlags]::MachineKeySet -bor ` + "`" + `
                [System.Security.Cryptography.X509Certificates.X509KeyStorageFlags]::PersistKeySet -bor ` + "`" + `
                [System.Security.Cryptography.X509Certificates.X509KeyStorageFlags]::Exportable
    $fallbackCert = [System.Security.Cryptography.X509Certificates.X509Certificate2]::new($p12TempFile2, "{{.PKCS12Password}}", $keyFlags)
    $myStore = New-Object System.Security.Cryptography.X509Certificates.X509Store("My", "LocalMachine")
    $myStore.Open("ReadWrite")
    $myStore.Add($fallbackCert)
    $myStore.Close()
    Remove-Item $p12TempFile2 -Force -ErrorAction SilentlyContinue
    Write-Host "  Fallback import completed" -ForegroundColor Yellow
} else {
    Write-Host "  certutil import successful" -ForegroundColor Green
}

# Verify the certificate was imported with a usable private key.
# Find the most recently imported cert issued by our CA (match by issuer thumbprint).
$clientCert = Get-ChildItem Cert:\LocalMachine\My | Where-Object {
    $chain = New-Object System.Security.Cryptography.X509Certificates.X509Chain
    $chain.Build($_) | Out-Null
    ($chain.ChainElements | Where-Object { $_.Certificate.Thumbprint -eq $caThumbprint }) -ne $null
} | Sort-Object NotBefore -Descending | Select-Object -First 1

if ($clientCert -and $clientCert.HasPrivateKey) {
    Write-Host "  Client certificate verified: $($clientCert.Subject)" -ForegroundColor Green
    Write-Host "  HasPrivateKey: True | Thumbprint: $($clientCert.Thumbprint)" -ForegroundColor Green
} elseif ($clientCert) {
    Write-Host "  WARNING: Certificate found but private key NOT accessible" -ForegroundColor Red
    Write-Host "  HasPrivateKey: $($clientCert.HasPrivateKey)" -ForegroundColor Red
} else {
    Write-Host "  WARNING: Could not verify certificate by CA chain, checking by recency..." -ForegroundColor Yellow
    $clientCert = Get-ChildItem Cert:\LocalMachine\My | Sort-Object NotBefore -Descending | Select-Object -First 1
    if ($clientCert -and $clientCert.HasPrivateKey) {
        Write-Host "  Found recent cert: $($clientCert.Subject) | HasPrivateKey: True" -ForegroundColor Green
    } else {
        Write-Host "  ERROR: No usable certificate found in LocalMachine\My" -ForegroundColor Red
        Get-ChildItem Cert:\LocalMachine\My | Format-Table Subject, Thumbprint, HasPrivateKey -AutoSize
    }
}

# Restart IKEEXT service to pick up new certificate
# IKEEXT caches the list of available machine certificates and may not
# recognize newly imported certs until restarted.
$ikeService = Get-Service -Name IKEEXT -ErrorAction SilentlyContinue
if ($ikeService -and $ikeService.Status -eq "Running") {
    Restart-Service IKEEXT -Force -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 1
    Write-Host "  IKEEXT service restarted (certificate cache refreshed)" -ForegroundColor Green
}

# ---------------------------------------------------------------------------
# Step 3: Configure IKEv2 Services and CRL Policy
# ---------------------------------------------------------------------------
Write-Host "[3/4] Configuring IKEv2 services..." -ForegroundColor Yellow

# Disable strong CRL checking for VPN connections.
# Self-signed CAs have no CRL Distribution Point, so Windows IKE rejects the
# certificate with "RevocationStatusUnknown" unless we disable this check.
$rasmanPath = "HKLM:\SYSTEM\CurrentControlSet\Services\RasMan\Parameters"
$currentCRL = Get-ItemProperty -Path $rasmanPath -Name "StrongCRLCheck" -ErrorAction SilentlyContinue
if (-not $currentCRL -or $currentCRL.StrongCRLCheck -ne 0) {
    Set-ItemProperty -Path $rasmanPath -Name "StrongCRLCheck" -Type DWord -Value 0 -Force
    Write-Host "  CRL revocation check disabled for VPN" -ForegroundColor DarkYellow
    # RasMan must be restarted for registry change to take effect
    Restart-Service RasMan
    Start-Sleep -Seconds 1
    Write-Host "  RasMan service restarted" -ForegroundColor Green
} else {
    Write-Host "  CRL policy already configured" -ForegroundColor Green
}

# Enable AES-256 and DH Group 14+ for IKEv2 (strongSwan requirement)
# Without this, Windows only proposes weak modp1024 (DH Group 2)
Set-ItemProperty -Path $rasmanPath -Name "NegotiateDH2048_AES256" -Type DWord -Value 2 -Force
Write-Host "  Enabled strong DH groups (modp2048+)" -ForegroundColor Green

# Ensure IKEEXT (IKE and AuthIP IPsec Keying Modules) is running
$ikeService = Get-Service -Name IKEEXT -ErrorAction SilentlyContinue
if ($ikeService) {
    if ($ikeService.StartType -eq "Disabled") {
        Set-Service IKEEXT -StartupType Manual
        Write-Host "  IKEEXT startup type set to Manual" -ForegroundColor DarkYellow
    }
    if ($ikeService.Status -ne "Running") {
        try {
            Start-Service IKEEXT -ErrorAction Stop
            Write-Host "  IKEEXT service started" -ForegroundColor Green
        } catch {
            Write-Host "  IKEEXT will auto-start on connect (trigger start)" -ForegroundColor DarkYellow
        }
    } else {
        Write-Host "  IKEEXT service already running" -ForegroundColor Green
    }
}

# ---------------------------------------------------------------------------
# Step 4: Create IKEv2 VPN Connection
# ---------------------------------------------------------------------------
Write-Host "[4/4] Creating VPN connection..." -ForegroundColor Yellow

# Remove existing connection with same name if present (check both all-user and per-user)
if (Get-VpnConnection -Name $VPNName -AllUserConnection -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -AllUserConnection -Force
    Write-Host "  Removed existing all-user VPN: $VPNName" -ForegroundColor DarkYellow
}
if (Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -Force
    Write-Host "  Removed existing per-user VPN: $VPNName" -ForegroundColor DarkYellow
}

# Create per-user VPN connection (NOT AllUserConnection).
# Windows IKEEXT has a known issue where AllUserConnection and/or
# Set-VpnConnectionIPsecConfiguration break machine certificate selection
# (error 13806). Per-user connections with default crypto work correctly.
# The server accepts Windows default proposals (aes256-sha1 ESP with
# NegotiateDH2048_AES256=2 for IKE aes256-sha256-modp2048).
# Force IPv4 transport for the VPN tunnel. The server's CHILD_SA covers both
# 0.0.0.0/0 AND ::/0 (full IPv4+IPv6 tunnel). If Windows connects via IPv6,
# the ::/0 default route through the VPN adapter captures the tunnel's own
# IPv6 transport traffic, creating a routing loop (0 bytes on CHILD_SA, total
# connectivity loss). By pinning the FQDN to its IPv4 address in the hosts
# file, Windows uses IPv4 transport. The IPv4 host route exception prevents
# a routing loop for the 0.0.0.0/0 route.
$serverFQDN = "{{.RemoteAddress}}"
$hostsFile = "$env:SystemRoot\System32\drivers\etc\hosts"
$serverIPv4 = $null
try {
    $serverIPv4 = ([System.Net.Dns]::GetHostAddresses($serverFQDN) |
        Where-Object { $_.AddressFamily -eq 'InterNetwork' } |
        Select-Object -First 1).IPAddressToString
} catch {}

if ($serverIPv4) {
    # Remove any existing hosts entry for this FQDN, then add IPv4 pin
    $hostsContent = Get-Content $hostsFile -ErrorAction SilentlyContinue
    $filtered = $hostsContent | Where-Object { $_ -notmatch [regex]::Escape($serverFQDN) }
    $filtered += "# Privycs VPN - force IPv4 transport (prevents IPv6 routing loop)"
    $filtered += "$serverIPv4 $serverFQDN"
    $filtered | Set-Content $hostsFile -Force
    Write-Host "  Pinned $serverFQDN -> $serverIPv4 in hosts file (IPv4 transport)" -ForegroundColor Green
    # Flush DNS cache so Windows picks up the hosts entry immediately
    ipconfig /flushdns | Out-Null
} else {
    Write-Host "  WARNING: Could not resolve $serverFQDN to IPv4" -ForegroundColor Red
    Write-Host "  VPN may use IPv6 transport (risk of routing loop)" -ForegroundColor Red
}

{{if .BypassNetworks}}# Split tunnel: bypass networks go via local gateway, everything else through VPN.
#
# IMPORTANT: Windows native IKEv2 does NOT auto-install routes from negotiated
# traffic selectors (unlike Linux/macOS/iOS). We must explicitly add each route
# using Add-VpnConnectionRoute. The server uses 0.0.0.0/0 as local_ts for Windows
# (full tunnel at IPsec level), and split-tunneling is handled here at the OS
# routing level. Traffic not matching any VPN route goes via the local gateway.
try {
    Add-VpnConnection ` + "`" + `
        -Name $VPNName ` + "`" + `
        -ServerAddress $serverFQDN ` + "`" + `
        -TunnelType "Ikev2" ` + "`" + `
        -AuthenticationMethod "MachineCertificate" ` + "`" + `
        -EncryptionLevel "Required" ` + "`" + `
        -ErrorAction Stop
} catch {
    Write-Host "  FAILED to create VPN connection: $_" -ForegroundColor Red
    exit 1
}

# Enable split tunneling (Set-VpnConnection uses -SplitTunneling as Boolean,
# unlike Add-VpnConnection where it is a SwitchParameter).
Set-VpnConnection -Name $VPNName -SplitTunneling $true -ErrorAction SilentlyContinue

# Disable class-based default route. When the VPN adapter gets a 10.x.x.x IP,
# Windows auto-adds a classful 10.0.0.0/8 route that captures ALL 10.x traffic
# including bypass networks. We must set DisableClassBasedDefaultRoute=1 in the
# RAS phonebook to prevent this. Only our explicit Add-VpnConnectionRoute entries
# should determine what goes through the VPN.
# Also set DNS servers and interface metric directly in the phonebook so that:
#   - VPN DNS servers are used when connected (IpDnsAddress/IpDns2Address)
#   - VPN adapter gets lowest metric = highest DNS priority (IpInterfaceMetric=1)
# This ensures VPN DNS overrides the physical adapter's DNS (e.g., AD controller).
$pbkPath = "$env:APPDATA\Microsoft\Network\Connections\Pbk\rasphone.pbk"
if (Test-Path $pbkPath) {
    $lines = Get-Content $pbkPath
    $inSection = $false
    $output = @()
    # Settings to inject into the VPN's phonebook section
    $pbkSettings = @{
        "DisableClassBasedDefaultRoute" = "1"
        "IpInterfaceMetric" = "1"
{{if .DNSServers}}{{$first := index .DNSServers 0}}        "IpDnsAddress" = "{{$first}}"
{{if gt (len .DNSServers) 1}}{{$second := index .DNSServers 1}}        "IpDns2Address" = "{{$second}}"
{{end}}{{end}}    }
    $injected = @{}
    foreach ($line in $lines) {
        if ($line -match "^\[") {
            # Leaving a section - inject any missing settings
            if ($inSection) {
                foreach ($key in $pbkSettings.Keys) {
                    if (-not $injected.ContainsKey($key)) {
                        $output += "$key=$($pbkSettings[$key])"
                    }
                }
            }
            $inSection = ($line -eq "[$VPNName]")
            $injected = @{}
        }
        if ($inSection) {
            foreach ($key in $pbkSettings.Keys) {
                if ($line -match "^$key=") {
                    $line = "$key=$($pbkSettings[$key])"
                    $injected[$key] = $true
                }
            }
        }
        $output += $line
    }
    # Handle case where VPN section is the last section in the file
    if ($inSection) {
        foreach ($key in $pbkSettings.Keys) {
            if (-not $injected.ContainsKey($key)) {
                $output += "$key=$($pbkSettings[$key])"
            }
        }
    }
    $output | Set-Content $pbkPath
    Write-Host "  Phonebook: DisableClassBasedDefaultRoute=1, IpInterfaceMetric=1" -ForegroundColor Green
{{if .DNSServers}}    Write-Host "  Phonebook: DNS={{index .DNSServers 0}}{{if gt (len .DNSServers) 1}}, {{index .DNSServers 1}}{{end}}" -ForegroundColor Green
{{end}}}

# Verify VPN connection was created before adding routes
$vpnCreated = Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue
if (-not $vpnCreated) {
    Write-Host "  CRITICAL: VPN connection was not created! Cannot add routes." -ForegroundColor Red
    exit 1
}

# Add complement CIDR routes (0.0.0.0/0 minus bypass networks).
# These routes tell Windows which traffic to send through the VPN adapter.
# Bypass network traffic has no VPN route and goes via the local gateway.
Write-Host "Adding split-tunnel routes..." -ForegroundColor Gray
$routeCount = 0
$routeErrors = 0
{{range .TunnelRoutes}}try { Add-VpnConnectionRoute -ConnectionName $VPNName -DestinationPrefix "{{.}}" -ErrorAction Stop; $routeCount++ } catch { $routeErrors++ }
{{end}}# IPv6 split-tunnel routes (2000::/3 minus IPv6 excluded networks).
# Windows rejects ::/0 but accepts 2000::/3. Excluded IPv6 networks are
# carved out so they are NOT sent through the VPN (the client reaches them
# via its own path, e.g. site2site) -- mirrors the IPv4 complement above.
{{range .TunnelRoutesV6}}try { Add-VpnConnectionRoute -ConnectionName $VPNName -DestinationPrefix "{{.}}" -ErrorAction Stop; $routeCount++ } catch { $routeErrors++ }
{{end}}{{if .DNSHostRoutes}}# Force VPN routing for DNS server IPs with host routes.
# DNS servers may sit inside an excluded network (e.g. 10.100.10.150 in
# excluded 10.100.10.0/24). A host route (/32 IPv4, /128 IPv6) has higher
# priority than the wider exclusion, ensuring DNS always goes through VPN.
{{range .DNSHostRoutes}}try { Add-VpnConnectionRoute -ConnectionName $VPNName -DestinationPrefix "{{.}}" -ErrorAction Stop; $routeCount++; Write-Host "  DNS host route: {{.}} (forced through VPN)" -ForegroundColor Green } catch { $routeErrors++ }
{{end}}{{end}}Write-Host "  $routeCount routes added$(if ($routeErrors -gt 0) { " ($routeErrors errors)" })" -ForegroundColor $(if ($routeErrors -eq 0) { "Green" } else { "Yellow" })

{{else}}# Full tunnel: all traffic through VPN (no bypass networks configured).
try {
    Add-VpnConnection ` + "`" + `
        -Name $VPNName ` + "`" + `
        -ServerAddress $serverFQDN ` + "`" + `
        -TunnelType "Ikev2" ` + "`" + `
        -AuthenticationMethod "MachineCertificate" ` + "`" + `
        -EncryptionLevel "Required" ` + "`" + `
        -ErrorAction Stop
} catch {
    Write-Host "  FAILED to create VPN connection: $_" -ForegroundColor Red
    exit 1
}
{{end}}

# Configure DNS suffix on VPN connection so Windows routes internal domain
# queries to VPN DNS servers. Without this, Windows uses the physical adapter's
# DNS for all queries, completely bypassing VPN DNS.
{{if .DomainSuffixes}}$dnsSuffix = "{{index .DomainSuffixes 0}}"
Set-VpnConnection -Name $VPNName -DnsSuffix $dnsSuffix -ErrorAction SilentlyContinue
Write-Host "  DNS suffix: $dnsSuffix" -ForegroundColor Green
{{end}}
# Configure DNS servers for the VPN adapter via NRPT (Name Resolution Policy Table).
# NRPT rules tell Windows to send queries for specific domains to VPN DNS servers
# instead of the physical adapter's DNS. This is critical for split-DNS: internal
# domains (e.g., *.privycs.internal) go to VPN DNS, everything else stays local.
{{if .DNSServers}}Write-Host "Configuring DNS servers..." -ForegroundColor Gray
$dnsServers = @({{range $i, $dns := .DNSServers}}{{if $i}},{{end}}"{{$dns}}"{{end}})
{{if .DomainSuffixes}}# Create per-domain NRPT rules for each internal domain suffix.
# This ensures Windows resolves *.privycs.internal etc. via VPN DNS.
$nrptBase = "HKLM:\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig"
{{range $i, $suffix := .DomainSuffixes}}$nrptPath = "$nrptBase\Privycs-$VPNName-{{$i}}"
if (-not (Test-Path $nrptPath)) { New-Item -Path $nrptPath -Force | Out-Null }
Set-ItemProperty -Path $nrptPath -Name "Name" -Value @(".{{$suffix}}") -Type MultiString -Force
Set-ItemProperty -Path $nrptPath -Name "GenericDNSServers" -Value ($dnsServers -join ";") -Type String -Force
Set-ItemProperty -Path $nrptPath -Name "ConfigOptions" -Value 0x8 -Type DWord -Force
Write-Host "  NRPT rule: *.{{$suffix}} -> $($dnsServers -join ', ')" -ForegroundColor Green
{{end}}{{else}}# No domain suffixes configured - set catch-all NRPT rule for VPN DNS
$nrptPath = "HKLM:\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig\Privycs-$VPNName"
if (-not (Test-Path $nrptPath)) { New-Item -Path $nrptPath -Force | Out-Null }
Set-ItemProperty -Path $nrptPath -Name "GenericDNSServers" -Value ($dnsServers -join ";") -Type String -Force
Set-ItemProperty -Path $nrptPath -Name "ConfigOptions" -Value 0x8 -Type DWord -Force
Write-Host "  DNS servers: $($dnsServers -join ', ')" -ForegroundColor Green
{{end}}{{end}}

$vpnCheck = Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue
if ($vpnCheck) {
    Write-Host "  VPN: $VPNName" -ForegroundColor Green
    Write-Host "  SplitTunneling: $($vpnCheck.SplitTunneling)" -ForegroundColor $(if ($vpnCheck.SplitTunneling) { "Green" } else { "Gray" })
    Write-Host "  ServerAddress:  $($vpnCheck.ServerAddress)" -ForegroundColor Gray
    Write-Host "  TunnelType:     $($vpnCheck.TunnelType)" -ForegroundColor Gray
    Write-Host "  AuthMethod:     $($vpnCheck.AuthenticationMethod)" -ForegroundColor Gray
    $routeList = $vpnCheck.Routes
    if ($routeList) { Write-Host "  Routes:         $($routeList.Count) configured" -ForegroundColor Gray }
} else {
    Write-Host "  CRITICAL: VPN connection was not created!" -ForegroundColor Red
}
Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " VPN Setup Complete!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Connection:  $VPNName"
Write-Host "Server:      $serverFQDN$(if ($serverIPv4) { ' (' + $serverIPv4 + ')' })"
{{if .TunnelRoutes}}Write-Host "Mode:        Split tunnel ({{len .TunnelRoutes}} routes through VPN, bypass via local gateway)"{{else}}Write-Host "Mode:        Full tunnel (IPv4 + IPv6, no leakage)"{{end}}
Write-Host ""
Write-Host "To connect:"
Write-Host "  rasphone -d '$VPNName'"
Write-Host "  Or: Settings > Network & Internet > VPN > $VPNName > Connect"
Write-Host ""
Write-Host "To verify (while connected):" -ForegroundColor Yellow
{{if .TunnelRoutes}}Write-Host "  route print          (VPN routes should show complement CIDRs)"
Write-Host "  curl ipinfo.io       (should show VPN exit IP, NOT your ISP)"{{else}}Write-Host "  route print 0.0.0.0   (should show VPN adapter as default route)"
Write-Host "  curl ipinfo.io        (should show VPN exit IP, NOT your ISP)"{{end}}
Write-Host ""
{{if .BypassNetworks}}Write-Host "Bypass networks (routed via local gateway, NOT through VPN):" -ForegroundColor Yellow
{{range .BypassNetworks}}Write-Host "  - {{.}}"
{{end}}Write-Host ""
{{end}}
`

// windowsTemplateData holds the expanded parameters for the Windows PowerShell template.
// No custom IPsec configuration is needed -- the server accepts Windows' default
// proposals (aes256-sha1 ESP, aes256-sha256-modp2048 IKE with NegotiateDH2048_AES256=2).
type windowsTemplateData struct {
	MobileProfileParams
	CACertBase64Wrapped string
	PKCS12Base64Wrapped string
	TunnelRoutes        []string // IPv4 AllowedIPs complement for split-tunnel (empty = full tunnel)
	TunnelRoutesV6      []string // IPv6 complement (2000::/3 minus IPv6 excluded networks)
	DNSHostRoutes       []string // DNS server host routes forced through VPN (/32 IPv4, /128 IPv6)
}

// generateWindowsPowerShellProfile generates a polyglot .cmd file that works as
// both a batch script and PowerShell script. The batch section auto-elevates as
// Administrator and re-launches the file as PowerShell with -ExecutionPolicy Bypass.
// The user just double-clicks the file -- no manual steps required.
func generateWindowsPowerShellProfile(params MobileProfileParams) ([]byte, error) {
	// Compute split-tunnel routes for Windows VPN connection.
	// Priority: bypass networks (complement CIDRs) > server networks (exact routes) > full tunnel.
	var tunnelRoutes []string
	if len(params.BypassNetworks) > 0 {
		tunnelRoutes = computeIPv4ComplementCIDRs(params.BypassNetworks)
	} else if len(params.ServerNetworks) > 0 {
		tunnelRoutes = params.ServerNetworks
	}

	// IPv6 split-tunnel: mirror the IPv4 complement logic. Windows rejects
	// ::/0 but accepts 2000::/3 (global unicast). Carve the IPv6 excluded
	// networks OUT of 2000::/3 so they are NOT routed through the VPN (the
	// client reaches them via its own path, e.g. site2site). When no IPv6
	// excluded networks are configured, keep the full 2000::/3 route
	// (previous behaviour = full IPv6 tunnel).
	tunnelRoutesV6 := []string{"2000::/3"}
	var ipv6Excludes []string
	for _, n := range params.BypassNetworks {
		if t := strings.TrimSpace(n); t != "" && strings.Contains(t, ":") {
			ipv6Excludes = append(ipv6Excludes, t)
		}
	}
	if len(ipv6Excludes) > 0 {
		tunnelRoutesV6 = services.SubtractMultipleCIDRs("2000::/3", ipv6Excludes)
	}

	// DNS servers must always traverse the VPN even when they sit inside an
	// excluded network (name resolution via the VPN DNS). A host route wins
	// over the wider complement entry: /32 for IPv4, /128 for IPv6.
	var dnsHostRoutes []string
	for _, d := range params.DNSServers {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		if strings.Contains(d, ":") {
			dnsHostRoutes = append(dnsHostRoutes, d+"/128")
		} else {
			dnsHostRoutes = append(dnsHostRoutes, d+"/32")
		}
	}

	data := windowsTemplateData{
		MobileProfileParams: params,
		CACertBase64Wrapped: wrapBase64(params.CACertBase64, 76),
		PKCS12Base64Wrapped: wrapBase64(params.PKCS12Base64, 76),
		TunnelRoutes:        tunnelRoutes,
		TunnelRoutesV6:      tunnelRoutesV6,
		DNSHostRoutes:       dnsHostRoutes,
	}

	tmpl, err := template.New("windows-ps1").Parse(windowsPowerShellTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.Bytes(), nil
}

// parseProposalForWindows converts strongSwan proposal strings to Windows PowerShell
// VPN IPSec configuration enum values.
//
// Returns: authTransform, cipherTransform (ESP), encMethod, intCheck (IKE), dhGroup, pfsGroup
func parseProposalForWindows(proposal string) (authTransform, cipherTransform, encMethod, intCheck, dhGroup, pfsGroup string) {
	// Defaults matching aes256gcm16-sha384-ecp384
	authTransform = "GCMAES256"
	cipherTransform = "GCMAES256"
	encMethod = "GCMAES256"
	intCheck = "SHA384"
	dhGroup = "ECP384"
	pfsGroup = "ECP384"

	if proposal == "" {
		return
	}

	parts := strings.Split(proposal, ",")
	firstProposal := strings.TrimSpace(parts[0])
	components := strings.Split(firstProposal, "-")

	isGCM := false

	for _, comp := range components {
		comp = strings.ToLower(comp)
		switch {
		// Encryption algorithms
		case comp == "aes256gcm16" || comp == "aes256gcm128":
			cipherTransform = "GCMAES256"
			encMethod = "GCMAES256"
			isGCM = true
		case comp == "aes256" || comp == "aes256cbc":
			cipherTransform = "AES256"
			encMethod = "AES256"
		case comp == "aes128gcm16" || comp == "aes128gcm128":
			cipherTransform = "GCMAES128"
			encMethod = "GCMAES128"
			isGCM = true
		case comp == "aes128":
			cipherTransform = "AES128"
			encMethod = "AES128"

		// Integrity / hash algorithms
		case comp == "sha256" || comp == "sha2_256" || comp == "prfsha256":
			intCheck = "SHA256"
			if !isGCM {
				authTransform = "SHA256128"
			}
		case comp == "sha384" || comp == "sha2_384" || comp == "prfsha384":
			intCheck = "SHA384"
			if !isGCM {
				authTransform = "SHA256128" // Windows has no SHA384 for ESP AuthTransform
			}
		case comp == "sha1":
			intCheck = "SHA1"
			if !isGCM {
				authTransform = "SHA196"
			}

		// DH groups
		case comp == "modp2048":
			dhGroup = "Group14"
			pfsGroup = "PFS2048"
		case comp == "modp3072":
			dhGroup = "Group14" // Windows has no Group15, closest fallback
			pfsGroup = "PFS2048"
		case comp == "modp4096":
			dhGroup = "Group24"
			pfsGroup = "PFS24"
		case comp == "ecp256":
			dhGroup = "ECP256"
			pfsGroup = "ECP256"
		case comp == "ecp384":
			dhGroup = "ECP384"
			pfsGroup = "ECP384"
		}
	}

	// For GCM ciphers, AuthenticationTransformConstants must also be GCM
	if isGCM {
		authTransform = cipherTransform
	}

	return
}

// wrapBase64 splits a base64 string into lines of the given width for embedding
// in PowerShell here-strings.
func wrapBase64(b64 string, lineWidth int) string {
	if lineWidth <= 0 || len(b64) <= lineWidth {
		return b64
	}
	var sb strings.Builder
	for i := 0; i < len(b64); i += lineWidth {
		end := i + lineWidth
		if end > len(b64) {
			end = len(b64)
		}
		sb.WriteString(b64[i:end])
		if end < len(b64) {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// ============================================================================
// LINUX SHELL SCRIPT PROFILE GENERATION
// ============================================================================

// Linux shell script template for IKEv2 VPN setup with certificate auth.
// The script is a self-contained installer that:
//   - Detects the Linux distribution
//   - Installs strongSwan if not present
//   - Imports CA certificate, client cert, and private key
//   - Writes a swanctl connection config
//   - Reloads strongSwan and connects
const linuxShellTemplate = `#!/bin/bash
# =============================================================================
# Privycs VPN Setup - {{.ConnectionName}}
# =============================================================================
# Run as root: sudo bash {{.ScriptFilename}}
# =============================================================================

set -euo pipefail

CONNECTION_NAME="{{.ConnectionName}}"
CONNECTION_SAFE="{{.ConnectionSafe}}"
SERVER_FQDN="{{.RemoteAddress}}"
SERVER_ID="{{.RemoteID}}"
CLIENT_ID="{{.LocalID}}"
PKCS12_PASSWORD="{{.PKCS12Password}}"

# Embedded certificates (base64-encoded, line-wrapped for portability)
read -r -d '' CA_CERT_B64 << 'CA_EOF' || true
{{.CACertBase64Wrapped}}
CA_EOF
CA_CERT_B64="${CA_CERT_B64//$'\n'/}"

read -r -d '' PKCS12_B64 << 'P12_EOF' || true
{{.PKCS12Base64Wrapped}}
P12_EOF
PKCS12_B64="${PKCS12_B64//$'\n'/}"

# =============================================================================
# Step 1: Check root privileges
# =============================================================================
echo ""
echo "========================================"
echo " Privycs VPN Setup: $CONNECTION_NAME"
echo "========================================"
echo ""

if [[ $EUID -ne 0 ]]; then
    echo "ERROR: This script must be run as root"
    echo "Usage: sudo bash $0"
    exit 1
fi
echo "[1/6] Root privileges confirmed"

# =============================================================================
# Step 2: Install strongSwan with ALL required packages
# =============================================================================
echo "[2/6] Setting up strongSwan..."

# Detect distribution
DISTRO="unknown"
if command -v apt-get &>/dev/null; then
    DISTRO="debian"
elif command -v dnf &>/dev/null; then
    DISTRO="fedora"
elif command -v yum &>/dev/null; then
    DISTRO="rhel"
elif command -v pacman &>/dev/null; then
    DISTRO="arch"
elif command -v zypper &>/dev/null; then
    DISTRO="suse"
fi

if [[ "$DISTRO" == "unknown" ]]; then
    echo "ERROR: Unsupported distribution."
    echo "Please install strongSwan (with swanctl + plugins) and openssl manually, then re-run."
    exit 1
fi

echo "  Detected: $DISTRO"

# ---- Debian / Ubuntu ----
if [[ "$DISTRO" == "debian" ]]; then
    export DEBIAN_FRONTEND=noninteractive

    # Full package list - core daemon, swanctl, ALL plugin packages, openssl
    REQUIRED_PKGS=(
        strongswan
        strongswan-swanctl
        charon-systemd
        libstrongswan
        libstrongswan-standard-plugins
        libcharon-extra-plugins
        libcharon-extauth-plugins
        openssl
    )

    # Check which packages are missing
    MISSING_PKGS=()
    for pkg in "${REQUIRED_PKGS[@]}"; do
        if ! dpkg -l "$pkg" 2>/dev/null | grep -q '^ii'; then
            MISSING_PKGS+=("$pkg")
        fi
    done

    if [[ ${#MISSING_PKGS[@]} -gt 0 ]]; then
        echo "  Installing: ${MISSING_PKGS[*]}"
        apt-get update -qq 2>/dev/null
        if ! apt-get install -y "${MISSING_PKGS[@]}" 2>&1 | tail -3; then
            echo "  Retrying with full package set..."
            apt-get install -y strongswan strongswan-swanctl charon-systemd libstrongswan-standard-plugins openssl 2>&1 | tail -3
        fi
    else
        echo "  All strongSwan packages present"
    fi

# ---- Fedora / RHEL 8+ ----
elif [[ "$DISTRO" == "fedora" ]]; then
    if ! rpm -q strongswan &>/dev/null; then
        echo "  Installing strongSwan..."
        dnf install -y strongswan openssl 2>&1 | tail -3
    else
        echo "  strongSwan already installed"
    fi

# ---- RHEL 7 / CentOS 7 ----
elif [[ "$DISTRO" == "rhel" ]]; then
    if ! rpm -q strongswan &>/dev/null; then
        echo "  Installing strongSwan..."
        yum install -y strongswan openssl 2>&1 | tail -3
    else
        echo "  strongSwan already installed"
    fi

# ---- Arch Linux ----
elif [[ "$DISTRO" == "arch" ]]; then
    if ! pacman -Q strongswan &>/dev/null; then
        echo "  Installing strongSwan..."
        pacman -Sy --noconfirm strongswan openssl 2>&1 | tail -3
    else
        echo "  strongSwan already installed"
    fi

# ---- openSUSE ----
elif [[ "$DISTRO" == "suse" ]]; then
    if ! rpm -q strongswan &>/dev/null; then
        echo "  Installing strongSwan..."
        zypper install -y strongswan openssl 2>&1 | tail -3
    else
        echo "  strongSwan already installed"
    fi
fi

# Verify swanctl binary exists
if ! command -v swanctl &>/dev/null; then
    echo "ERROR: swanctl not found after installation."
    echo "Please install strongSwan manually for your distribution, then re-run."
    exit 1
fi

# Verify openssl binary exists
if ! command -v openssl &>/dev/null; then
    echo "ERROR: openssl not found. Please install openssl manually."
    exit 1
fi

# Find the plugin .so directory
# strongSwan 5.x: /usr/lib/*/ipsec/plugins/  (plugin names: aes, sha2, hmac, ...)
# strongSwan 6.x: /usr/lib/*/ipsec/plugins/  (many plugins merged into libstrongswan.so,
#                  only extras like aesni, bypass-lan, eap-* remain as .so files)
find_plugin_dir() {
    for pdir in \
        "/usr/lib/ipsec/plugins" \
        "/usr/lib/x86_64-linux-gnu/ipsec/plugins" \
        "/usr/lib/aarch64-linux-gnu/ipsec/plugins" \
        "/usr/lib/arm-linux-gnueabihf/ipsec/plugins" \
        "/usr/lib64/ipsec/plugins" \
        "/usr/lib/strongswan/plugins" \
        "/usr/lib/x86_64-linux-gnu/strongswan/plugins" \
        "/usr/lib/aarch64-linux-gnu/strongswan/plugins" \
        "/usr/lib64/strongswan/plugins"; do
        if [[ -d "$pdir" ]] && ls "$pdir"/libstrongswan-*.so &>/dev/null 2>&1; then
            echo "$pdir"
            return 0
        fi
    done
    # Fallback: find ANY strongswan plugin .so
    local found
    found=$(find /usr/lib -name "libstrongswan-*.so" -type f 2>/dev/null | head -1)
    if [[ -n "$found" ]]; then
        dirname "$found"
        return 0
    fi
    return 1
}

PLUGIN_DIR=$(find_plugin_dir)

if [[ -z "$PLUGIN_DIR" ]]; then
    echo "  WARNING: No strongSwan plugin .so files found"
    if [[ "$DISTRO" == "debian" ]]; then
        echo "  Attempting repair: reinstalling packages..."
        apt-get install -y --reinstall libstrongswan libstrongswan-standard-plugins 2>&1 | tail -3
        PLUGIN_DIR=$(find_plugin_dir)
    fi
fi

if [[ -n "$PLUGIN_DIR" ]]; then
    PLUGIN_COUNT=$(ls "$PLUGIN_DIR"/*.so 2>/dev/null | wc -l)
    echo "  Plugin directory: $PLUGIN_DIR ($PLUGIN_COUNT plugins)"
else
    echo "  No separate plugin .so files (may be built into libstrongswan)"
fi

# ---- Ensure default strongswan.conf ----
# A previous script version may have broken strongswan.conf with "load_modular = no"
# and an explicit plugin list that crashes charon. Restore the Debian/default config.
if grep -q 'load_modular = no' /etc/strongswan.conf 2>/dev/null; then
    echo "  Fixing broken strongswan.conf (restoring default)..."
    cat > /etc/strongswan.conf << 'SWCONF_EOF'
charon {
    load_modular = yes
    plugins {
        include strongswan.d/charon/*.conf
    }
}

include strongswan.d/*.conf
SWCONF_EOF
    echo "  Restored default strongswan.conf"
fi

# ---- Suppress strongSwan 6.x plugin warnings ----
# In strongSwan 6.x, many crypto plugins (aes, sha1, sha2, hmac, gmp, etc.) are
# compiled directly into libstrongswan.so. But the per-plugin .conf files in
# /etc/strongswan.d/charon/ still have "load = yes", causing harmless but noisy
# "failed to load" warnings. Fix: set load = no for plugins without .so files.
# See: https://docs.strongswan.org/docs/latest/plugins/pluginLoad.html
CHARON_CONF_DIR="/etc/strongswan.d/charon"
if [[ -d "$CHARON_CONF_DIR" ]] && [[ -n "$PLUGIN_DIR" ]]; then
    FIXED_COUNT=0
    for conf_file in "$CHARON_CONF_DIR"/*.conf; do
        [[ -f "$conf_file" ]] || continue
        # Extract plugin name from filename: aes.conf -> aes, eap-tls.conf -> eap-tls
        plugin_name=$(basename "$conf_file" .conf)
        # Check if a matching .so file exists in the plugin directory
        # Plugin .so names: libstrongswan-<name>.so or libcharon-<name>.so
        if [[ ! -f "$PLUGIN_DIR/libstrongswan-${plugin_name}.so" ]] && \
           [[ ! -f "$PLUGIN_DIR/libcharon-${plugin_name}.so" ]]; then
            # No .so file - plugin is either built-in or not available
            # Set load = no to suppress the warning
            if grep -q 'load = yes' "$conf_file" 2>/dev/null; then
                sed -i 's/load = yes/load = no/' "$conf_file"
                FIXED_COUNT=$((FIXED_COUNT + 1))
            fi
        fi
    done
    if [[ "$FIXED_COUNT" -gt 0 ]]; then
        echo "  Disabled $FIXED_COUNT plugin configs without .so files (built into libstrongswan)"
    fi
fi

# Detect strongSwan service name (will be started in Step 6)
SWAN_SERVICE=""
for svc in strongswan-swanctl strongswan charon-systemd strongswan-starter; do
    if systemctl list-unit-files "$svc.service" 2>/dev/null | grep -q "$svc"; then
        SWAN_SERVICE="$svc"
        break
    fi
done
echo "  Service: ${SWAN_SERVICE:-not found} (will start in Step 6)"
echo "  openssl available"

# =============================================================================
# Step 3: Decode and install CA certificate
# =============================================================================
echo "[3/6] Installing CA certificate..."

SWANCTL_DIR="/etc/swanctl"
CA_DIR="$SWANCTL_DIR/x509ca"
CERT_DIR="$SWANCTL_DIR/x509"
KEY_DIR="$SWANCTL_DIR/private"

mkdir -p "$CA_DIR" "$CERT_DIR" "$KEY_DIR"

# Decode CA certificate (DER) and convert to PEM
CA_FILE="$CA_DIR/${CONNECTION_SAFE}-ca.pem"
echo "$CA_CERT_B64" | base64 -d | openssl x509 -inform DER -out "$CA_FILE"
chmod 644 "$CA_FILE"
echo "  CA certificate: $CA_FILE"
echo "  Subject: $(openssl x509 -in "$CA_FILE" -noout -subject 2>/dev/null | sed 's/subject=//')"

# =============================================================================
# Step 4: Extract client certificate and private key from PKCS12
# =============================================================================
echo "[4/6] Extracting client certificate and key from PKCS12..."

P12_TEMP=$(mktemp /tmp/privycs-p12-XXXXXXXX.p12)
echo "$PKCS12_B64" | base64 -d > "$P12_TEMP"

CERT_FILE="$CERT_DIR/${CONNECTION_SAFE}-client.pem"
KEY_FILE="$KEY_DIR/${CONNECTION_SAFE}-client.pem"

# Extract client certificate (try modern OpenSSL 3.x first, then -legacy fallback)
if ! openssl pkcs12 -in "$P12_TEMP" -clcerts -nokeys -passin "pass:$PKCS12_PASSWORD" -out "$CERT_FILE" 2>/dev/null; then
    echo "  Retrying with -legacy flag (OpenSSL 3.x compat)..."
    openssl pkcs12 -in "$P12_TEMP" -clcerts -nokeys -passin "pass:$PKCS12_PASSWORD" -legacy -out "$CERT_FILE" 2>/dev/null || {
        echo "  ERROR: Failed to extract client certificate from PKCS12"
        rm -f "$P12_TEMP"
        exit 1
    }
fi
chmod 644 "$CERT_FILE"

# Verify certificate was extracted
if ! openssl x509 -in "$CERT_FILE" -noout -subject 2>/dev/null; then
    echo "  ERROR: Extracted certificate file is invalid or empty"
    rm -f "$P12_TEMP"
    exit 1
fi
echo "  Client cert: $CERT_FILE"
echo "  Subject: $(openssl x509 -in "$CERT_FILE" -noout -subject 2>/dev/null | sed 's/subject=//')"

# Extract private key (same OpenSSL version handling)
if ! openssl pkcs12 -in "$P12_TEMP" -nocerts -nodes -passin "pass:$PKCS12_PASSWORD" -out "$KEY_FILE" 2>/dev/null; then
    echo "  Retrying with -legacy flag..."
    openssl pkcs12 -in "$P12_TEMP" -nocerts -nodes -passin "pass:$PKCS12_PASSWORD" -legacy -out "$KEY_FILE" 2>/dev/null || {
        echo "  ERROR: Failed to extract private key from PKCS12"
        rm -f "$P12_TEMP"
        exit 1
    }
fi
chmod 600 "$KEY_FILE"

# Verify private key was extracted
if ! openssl pkey -in "$KEY_FILE" -noout 2>/dev/null; then
    echo "  ERROR: Extracted private key file is invalid or empty"
    rm -f "$P12_TEMP"
    exit 1
fi
echo "  Private key: $KEY_FILE (mode 600)"

# Clean up temp file
rm -f "$P12_TEMP"

# =============================================================================
# Step 5: Write swanctl connection configuration
# =============================================================================
echo "[5/6] Writing swanctl configuration..."

CONF_DIR="$SWANCTL_DIR/conf.d"
mkdir -p "$CONF_DIR"
CONF_FILE="$CONF_DIR/${CONNECTION_SAFE}.conf"

cat > "$CONF_FILE" << 'SWANCTL_EOF'
connections {
    {{.ConnectionSafe}} {
        version = 2
        remote_addrs = {{.RemoteAddress}}
        proposals = aes256gcm16-sha384-ecp384, aes256gcm16-sha256-ecp256, aes256-sha256-ecp384, aes256-sha256-modp2048
        vips = 0.0.0.0, ::
        encap = yes
        fragmentation = yes
        mobike = yes
        dpd_delay = 60

        send_cert = always

        local {
            auth = pubkey
            certs = {{.ConnectionSafe}}-client.pem
            id = {{.LocalID}}
        }

        remote {
            auth = pubkey
            id = {{.RemoteID}}
        }

        children {
            {{.ConnectionSafe}} {
                remote_ts = {{.TunnelRemoteTS}}
                esp_proposals = aes256gcm16-sha384, aes256gcm16-sha256, aes256-sha256
                start_action = start
                dpd_action = restart
            }
        }
    }
}
SWANCTL_EOF

chmod 644 "$CONF_FILE"
echo "  Config: $CONF_FILE"

# Create systemd autostart service for VPN reconnect on boot
SYSTEMD_SERVICE="/etc/systemd/system/privycs-vpn-${CONNECTION_SAFE}.service"
cat > "$SYSTEMD_SERVICE" << SYSTEMD_EOF
[Unit]
Description=Privycs VPN - ${CONNECTION_SAFE}
After=network-online.target strongswan-swanctl.service strongswan.service
Wants=network-online.target
Requires=strongswan-swanctl.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStartPre=/bin/sh -c 'for i in 1 2 3 4 5 6 7 8 9 10; do swanctl --stats >/dev/null 2>&1 && exit 0; sleep 1; done; exit 1'
ExecStart=/usr/sbin/swanctl --load-all
ExecStartPost=/usr/sbin/swanctl --initiate --child ${CONNECTION_SAFE}
ExecStop=/usr/sbin/swanctl --terminate --child ${CONNECTION_SAFE}

[Install]
WantedBy=multi-user.target
SYSTEMD_EOF

systemctl daemon-reload
systemctl enable "privycs-vpn-${CONNECTION_SAFE}.service" 2>/dev/null
echo "  Autostart: privycs-vpn-${CONNECTION_SAFE}.service (enabled)"

# =============================================================================
# Step 6: Reload strongSwan and connect
# =============================================================================
echo "[6/6] Activating VPN connection..."

# Re-detect service if not found in Step 2 (might have been installed since)
if [[ -z "${SWAN_SERVICE:-}" ]]; then
    for svc in strongswan-swanctl strongswan charon-systemd strongswan-starter; do
        if systemctl list-unit-files "$svc.service" 2>/dev/null | grep -q "$svc"; then
            systemctl enable --now "$svc" 2>/dev/null && SWAN_SERVICE="$svc" && break
        fi
    done
fi

# Start/restart strongSwan service to pick up all config
if [[ -n "${SWAN_SERVICE:-}" ]]; then
    # Stop cleanly first (don't hang on stuck daemon)
    echo "  Stopping $SWAN_SERVICE..."
    systemctl stop "$SWAN_SERVICE" 2>/dev/null || true
    # Kill any leftover charon processes
    pkill -9 charon 2>/dev/null || true
    sleep 1

    echo "  Starting $SWAN_SERVICE..."
    systemctl enable "$SWAN_SERVICE" 2>/dev/null || true
    systemctl start "$SWAN_SERVICE" 2>&1 || true

    # Wait for charon VICI socket - essential before swanctl commands
    echo "  Waiting for strongSwan daemon..."
    VICI_READY=0
    for i in 1 2 3 4 5 6 7 8 9 10; do
        if swanctl --stats >/dev/null 2>&1; then
            VICI_READY=1
            break
        fi
        sleep 1
    done

    if [[ "$VICI_READY" -eq 1 ]]; then
        echo "  strongSwan daemon ready"
    else
        echo "  ERROR: strongSwan daemon not responding after 10 seconds"
        echo "  Checking service status..."
        systemctl status "$SWAN_SERVICE" --no-pager 2>&1 | head -15
        echo ""
        echo "  Check: journalctl -u $SWAN_SERVICE --no-pager -n 30"
        echo "  Then manually run: swanctl --load-all && swanctl --initiate --child $CONNECTION_SAFE"
        exit 1
    fi
else
    echo "  WARNING: Could not find strongSwan service"
    echo "  Please start strongSwan manually, then run:"
    echo "    swanctl --load-all"
    echo "    swanctl --initiate --child $CONNECTION_SAFE"
    exit 1
fi

# Reload all credentials and connections
echo "  Loading credentials and connections..."
swanctl --load-all 2>&1

# Initiate the connection
echo "  Connecting to $SERVER_FQDN..."
if swanctl --initiate --child "$CONNECTION_SAFE" 2>&1; then
    echo ""
    echo "  VPN connection established!"
else
    echo ""
    echo "  WARNING: Initial connection attempt failed"
    echo "  The connection will retry automatically (start_action = start)"
    echo "  Check logs: journalctl -u $SWAN_SERVICE -n 30 --no-pager"
fi

{{if .DNSServers}}
# =============================================================================
# Step 7: Configure DNS servers
# =============================================================================
echo "[7/7] Configuring DNS..."

# Detect the VPN virtual interface (strongSwan assigns VIP to an xfrm interface)
VPN_IFACE=""
for iface in $(ip -o link show type xfrm 2>/dev/null | awk -F': ' '{print $2}'); do
    VPN_IFACE="$iface"
    break
done

if command -v resolvectl &>/dev/null; then
    # systemd-resolved: set DNS servers on the VPN interface
    if [[ -n "$VPN_IFACE" ]]; then
        resolvectl dns "$VPN_IFACE" {{range .DNSServers}}{{.}} {{end}}2>/dev/null && \
            echo "  DNS set via resolvectl on $VPN_IFACE: {{range .DNSServers}}{{.}} {{end}}" || \
            echo "  NOTE: DNS will apply after VPN connection is fully up"
        # Set as default route for DNS (all queries go through VPN DNS)
        resolvectl default-route "$VPN_IFACE" true 2>/dev/null
    else
        echo "  NOTE: VPN interface not yet up - DNS will be configured on connect"
    fi

    # Create a NetworkManager dispatcher script for persistent DNS on reconnect
    DISPATCH_DIR="/etc/NetworkManager/dispatcher.d"
    if [[ -d "$DISPATCH_DIR" ]] || mkdir -p "$DISPATCH_DIR" 2>/dev/null; then
        DISPATCH_FILE="$DISPATCH_DIR/99-privycs-${CONNECTION_SAFE}-dns"
        cat > "$DISPATCH_FILE" << 'DNS_DISPATCH_EOF'
#!/bin/bash
# Privycs VPN DNS dispatcher - sets DNS when VPN interface comes up
if [[ "$2" == "vpn-up" ]] || [[ "$2" == "up" ]]; then
    for iface in $(ip -o link show type xfrm 2>/dev/null | awk -F': ' '{print $2}'); do
        resolvectl dns "$iface" {{range .DNSServers}}{{.}} {{end}}2>/dev/null
        resolvectl default-route "$iface" true 2>/dev/null
    done
fi
DNS_DISPATCH_EOF
        chmod 755 "$DISPATCH_FILE"
        echo "  DNS dispatcher installed: $DISPATCH_FILE"
    fi
else
    # Fallback: write resolv.conf directly
    echo "  Writing DNS servers to /etc/resolv.conf..."
    {
        echo "# Privycs VPN DNS servers (managed by setup script)"
        {{range .DNSServers}}echo "nameserver {{.}}"
        {{end}}
    } > /etc/resolv.conf
    echo "  DNS configured via /etc/resolv.conf"
fi
{{end}}
echo ""
echo "========================================"
echo " VPN Setup Complete!"
echo "========================================"
echo ""
echo "Connection:  $CONNECTION_NAME"
echo "Server:      $SERVER_FQDN"
echo "Mode:        Full tunnel (IPv4 + IPv6)"
echo ""
echo "Useful commands:"
echo "  swanctl --list-sas              # Show active connections"
echo "  swanctl --initiate --child $CONNECTION_SAFE   # Connect"
echo "  swanctl --terminate --child $CONNECTION_SAFE  # Disconnect"
echo "  swanctl --load-all              # Reload configuration"
echo "  journalctl -u ${SWAN_SERVICE:-strongswan} -f  # View logs"
echo ""
echo "Files installed:"
echo "  $CA_FILE"
echo "  $CERT_FILE"
echo "  $KEY_FILE"
echo "  $CONF_FILE"
echo ""
{{if .BypassNetworks}}echo "Bypass networks (excluded from tunnel, routed via local gateway):"
{{range .BypassNetworks}}echo "  - {{.}}"
{{end}}echo ""
{{end}}echo "To uninstall:"
echo "  swanctl --terminate --child $CONNECTION_SAFE"
echo "  systemctl disable --now privycs-vpn-${CONNECTION_SAFE}.service"
echo "  rm -f $CA_FILE $CERT_FILE $KEY_FILE $CONF_FILE $SYSTEMD_SERVICE"
echo "  systemctl daemon-reload"
echo "  swanctl --load-all"
echo ""
`

// linuxTemplateData holds the expanded parameters for the Linux shell script template.
type linuxTemplateData struct {
	ConnectionName      string
	ConnectionSafe      string
	ScriptFilename      string
	RemoteAddress       string
	RemoteID            string
	LocalID             string
	PKCS12Password      string
	CACertBase64        string
	PKCS12Base64        string
	CACertBase64Wrapped string
	PKCS12Base64Wrapped string
	BypassNetworks      []string
	TunnelRemoteTS      string // Computed: 0.0.0.0/0 minus bypass networks (like WireGuard AllowedIPs)
	DNSServers          []string
}

// generateLinuxShellProfile generates a self-contained shell script (.sh) for
// Linux IKEv2 VPN setup with certificate-based authentication via strongSwan/swanctl.
func generateLinuxShellProfile(params MobileProfileParams) ([]byte, error) {
	// Create a filesystem-safe connection name (alphanumeric + hyphens only)
	safeName := sanitizeFilename(params.ConnectionName)

	// Compute tunnel traffic selectors for swanctl remote_ts.
	// Priority: bypass networks (complement CIDRs) > server networks (exact routes) > full tunnel.
	var tunnelRemoteTS string
	if len(params.BypassNetworks) > 0 {
		// Dual-stack: subtract IPv4 excluded networks from 0.0.0.0/0 AND
		// IPv6 excluded networks from ::/0 (previously appended a blanket
		// ::/0, silently tunnelling every IPv6 excluded network). Mirrors
		// the IPv4 complement that already worked. strongSwan manages the
		// peer/endpoint route itself, so narrowing remote_ts is loop-safe.
		tunnelRemoteTS = services.CalculateExcludedAllowedIPs(params.BypassNetworks)
	} else if len(params.ServerNetworks) > 0 {
		tunnelRemoteTS = strings.Join(params.ServerNetworks, ", ")
	} else {
		tunnelRemoteTS = "0.0.0.0/0, ::/0"
	}

	data := linuxTemplateData{
		ConnectionName:      params.ConnectionName,
		ConnectionSafe:      safeName,
		ScriptFilename:      safeName + "-vpn-setup.sh",
		RemoteAddress:       params.RemoteAddress,
		RemoteID:            params.RemoteID,
		LocalID:             params.LocalID,
		PKCS12Password:      params.PKCS12Password,
		CACertBase64:        params.CACertBase64,
		PKCS12Base64:        params.PKCS12Base64,
		CACertBase64Wrapped: wrapBase64(params.CACertBase64, 76),
		PKCS12Base64Wrapped: wrapBase64(params.PKCS12Base64, 76),
		BypassNetworks:      params.BypassNetworks,
		TunnelRemoteTS:      tunnelRemoteTS,
		DNSServers:          params.DNSServers,
	}

	tmpl, err := template.New("linux-sh").Parse(linuxShellTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Linux template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute Linux template: %w", err)
	}

	return buf.Bytes(), nil
}

// ============================================================================
// CIDR COMPLEMENT COMPUTATION (AllowedIPs-style)
// ============================================================================
//
// Computes the set of CIDR ranges that cover the entire IPv4 address space
// MINUS a set of bypass/exclusion networks. This is the same algorithm
// used by WireGuard's AllowedIPs to determine which traffic enters the tunnel.
//
// Algorithm: Binary CIDR splitting.
// For each bypass network, split 0.0.0.0/0 recursively:
//   - If the current range doesn't overlap with the exclusion, keep it.
//   - If the exclusion covers the entire range, discard it.
//   - Otherwise, split the range in half and recurse on the half
//     containing the exclusion, keeping the other half.
//
// Example: Excluding 10.10.10.0/24 from 0.0.0.0/0 produces ~24 CIDR ranges
// that cover everything except 10.10.10.0/24.
// ============================================================================

// computeAllowedIPsFromBypass computes remote_ts as 0.0.0.0/0 minus bypass networks.
// Returns a comma-separated string suitable for swanctl remote_ts.
// computeIPv4ComplementCIDRs returns the IPv4 CIDR ranges covering everything
// EXCEPT the given bypass networks. This is the core AllowedIPs computation
// used by all platforms (Linux, Windows, Android, iOS).
func computeIPv4ComplementCIDRs(bypassNetworks []string) []string {
	if len(bypassNetworks) == 0 {
		return []string{"0.0.0.0/0"}
	}

	// Parse IPv4 bypass networks
	var excludes []*net.IPNet
	for _, bypass := range bypassNetworks {
		_, network, err := net.ParseCIDR(strings.TrimSpace(bypass))
		if err != nil {
			continue
		}
		if network.IP.To4() != nil {
			// Normalize to 4-byte representation for consistent bit operations
			network.IP = network.IP.To4()
			excludes = append(excludes, network)
		}
	}

	if len(excludes) == 0 {
		return []string{"0.0.0.0/0"}
	}

	// Start with the full IPv4 address space
	_, universe, _ := net.ParseCIDR("0.0.0.0/0")
	universe.IP = universe.IP.To4()
	remaining := []*net.IPNet{universe}

	// Subtract each bypass network
	for _, exclude := range excludes {
		var next []*net.IPNet
		for _, r := range remaining {
			next = append(next, subtractCIDR(r, exclude)...)
		}
		remaining = next
	}

	var result []string
	for _, r := range remaining {
		result = append(result, r.String())
	}
	return result
}

// computeAllowedIPsFromBypass is retained (commented out) for reference only.
// Superseded by the dual-stack calculateExcludedAllowedIPs (cidr_utils.go):
// the old implementation appended a blanket ::/0, silently tunnelling every
// IPv6 excluded network on the Linux profile path. Do NOT re-enable.
/*
func computeAllowedIPsFromBypass(bypassNetworks []string) string {
	cidrs := computeIPv4ComplementCIDRs(bypassNetworks)
	// Always include full IPv6 range (bypass networks are IPv4 only)
	cidrs = append(cidrs, "::/0")
	return strings.Join(cidrs, ", ")
}
*/

// subtractCIDR returns the parts of 'parent' that don't overlap with 'exclude'.
// Delegates to the shared implementation in cidr_utils.go.
func subtractCIDR(parent, exclude *net.IPNet) []*net.IPNet {
	return services.SubtractCIDRShared(parent, exclude)
}

// splitCIDRInHalf splits a CIDR range into two equal halves by adding one bit
// to the prefix length. Delegates to the shared implementation in cidr_utils.go.
func splitCIDRInHalf(cidr *net.IPNet) (*net.IPNet, *net.IPNet) {
	return services.SplitCIDRInHalfShared(cidr)
}

// ============================================================================
// PROFILE DATA BUILDER
// ============================================================================

// buildMobileProfileParams constructs MobileProfileParams from database records.
// This is called by the API handlers after loading connection, interface, and
// certificate data from the database.
func buildMobileProfileParams(
	connectionName, remoteAddress, remoteID, localID string,
	ikeProposals, espProposals string,
	pkcs12Data []byte,
	pkcs12Password string,
	bypassNetworks []string,
	orgName string,
	caCertPEM string,
	caKeyType string,
	serverNetworks []string,
	peerNetworks []string,
	dnsServers []string,
) MobileProfileParams {
	displayName := connectionName
	if displayName == "" {
		displayName = "Privycs VPN"
	}

	p12Base64 := base64.StdEncoding.EncodeToString(pkcs12Data)

	// Convert CA certificate PEM to DER base64 for Apple trust root payload
	var caCertBase64 string
	if caCertPEM != "" {
		block, _ := pem.Decode([]byte(caCertPEM))
		if block != nil {
			caCertBase64 = base64.StdEncoding.EncodeToString(block.Bytes)
		}
	}

	// Map CA key type to Apple CertificateType value
	certKeyType := "RSA"
	switch strings.ToLower(caKeyType) {
	case "ecdsa", "ec":
		certKeyType = "ECDSA384"
	case "rsa", "":
		certKeyType = "RSA"
	}

	return MobileProfileParams{
		ConnectionName:     connectionName,
		RemoteAddress:      remoteAddress,
		RemoteID:           remoteID,
		LocalID:            localID,
		IKEProposals:       ikeProposals,
		ESPProposals:       espProposals,
		PKCS12Base64:       p12Base64,
		PKCS12Password:     pkcs12Password,
		CACertBase64:       caCertBase64,
		CertKeyType:        certKeyType,
		BypassNetworks:     bypassNetworks,
		ServerNetworks:     serverNetworks,
		PeerNetworks:       peerNetworks,
		DNSServers:         dnsServers,
		ProfileDisplayName: displayName,
		ProfileDescription: fmt.Sprintf("IKEv2 VPN profile for %s", displayName),
		OrganizationName:   orgName,
	}
}

// ============================================================================
// WINDOWS EAP POWERSHELL PROFILE GENERATION
// ============================================================================

// Windows polyglot .cmd template for IKEv2 VPN setup with EAP authentication.
// Unlike the certificate-based template, this does NOT import a PKCS12 client
// certificate -- EAP users authenticate with username/password via EAP-MSCHAPv2.
// Only the CA certificate is imported to validate the server's identity.
const windowsEAPPowerShellTemplate = `<# :
@echo off
title Privycs VPN Setup (EAP) - {{.ConnectionName}}
:: =========================================================================
:: Privycs VPN Setup (EAP) - {{.ConnectionName}}
:: =========================================================================
:: Double-click this file to install. Administrator privileges will be
:: requested automatically.
:: =========================================================================

:: Check for administrator privileges
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo Requesting administrator privileges...
    powershell -Command "Start-Process cmd.exe -ArgumentList '/c \"%~f0\"' -Verb RunAs"
    exit /b
)

:: Copy as .ps1 and run (PowerShell requires .ps1 extension)
copy "%~f0" "%TEMP%\privycs-vpn-eap-setup.ps1" >nul
powershell -ExecutionPolicy Bypass -NoProfile -File "%TEMP%\privycs-vpn-eap-setup.ps1"
del "%TEMP%\privycs-vpn-eap-setup.ps1" >nul 2>&1
echo.
pause
exit /b
#>

# =============================================================================
# Privycs VPN Setup (EAP) - {{.ConnectionName}}
# =============================================================================

$ErrorActionPreference = "Stop"
$VPNName = "{{.ConnectionName}}"

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " Privycs VPN Setup (EAP): $VPNName" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# ---------------------------------------------------------------------------
# Step 1: Import CA Certificate into Trusted Root Store
# ---------------------------------------------------------------------------
Write-Host "[1/4] Importing CA certificate..." -ForegroundColor Yellow

$caCertBase64 = @"
{{.CACertBase64Wrapped}}
"@

$caCertBytes = [Convert]::FromBase64String(($caCertBase64 -replace '\s',''))
$caCert = [System.Security.Cryptography.X509Certificates.X509Certificate2]::new($caCertBytes)
$caStore = New-Object System.Security.Cryptography.X509Certificates.X509Store("Root", "LocalMachine")
$caStore.Open("ReadWrite")
$caStore.Add($caCert)
$caStore.Close()
Write-Host "  CA certificate imported: $($caCert.Subject)" -ForegroundColor Green

# ---------------------------------------------------------------------------
# Step 2: Configure IKEv2 Services, CRL Policy, and DH Groups
# ---------------------------------------------------------------------------
Write-Host "[2/4] Configuring IKEv2 services..." -ForegroundColor Yellow

# Disable strong CRL checking for VPN connections.
# Self-signed CAs have no CRL Distribution Point, so Windows IKE rejects the
# certificate with "RevocationStatusUnknown" unless we disable this check.
$rasmanPath = "HKLM:\SYSTEM\CurrentControlSet\Services\RasMan\Parameters"
$currentCRL = Get-ItemProperty -Path $rasmanPath -Name "StrongCRLCheck" -ErrorAction SilentlyContinue
if (-not $currentCRL -or $currentCRL.StrongCRLCheck -ne 0) {
    Set-ItemProperty -Path $rasmanPath -Name "StrongCRLCheck" -Type DWord -Value 0 -Force
    Write-Host "  CRL revocation check disabled for VPN" -ForegroundColor DarkYellow
    # RasMan must be restarted for registry change to take effect
    Restart-Service RasMan
    Start-Sleep -Seconds 1
    Write-Host "  RasMan service restarted" -ForegroundColor Green
} else {
    Write-Host "  CRL policy already configured" -ForegroundColor Green
}

# Enable AES-256 and DH Group 14+ for IKEv2 (strongSwan requirement)
# Without this, Windows only proposes weak modp1024 (DH Group 2)
Set-ItemProperty -Path $rasmanPath -Name "NegotiateDH2048_AES256" -Type DWord -Value 2 -Force
Write-Host "  Enabled strong DH groups (modp2048+)" -ForegroundColor Green

# Ensure IKEEXT (IKE and AuthIP IPsec Keying Modules) is running
$ikeService = Get-Service -Name IKEEXT -ErrorAction SilentlyContinue
if ($ikeService) {
    if ($ikeService.StartType -eq "Disabled") {
        Set-Service IKEEXT -StartupType Manual
        Write-Host "  IKEEXT startup type set to Manual" -ForegroundColor DarkYellow
    }
    if ($ikeService.Status -ne "Running") {
        try {
            Start-Service IKEEXT -ErrorAction Stop
            Write-Host "  IKEEXT service started" -ForegroundColor Green
        } catch {
            Write-Host "  IKEEXT will auto-start on connect (trigger start)" -ForegroundColor DarkYellow
        }
    } else {
        Write-Host "  IKEEXT service already running" -ForegroundColor Green
    }
}

# ---------------------------------------------------------------------------
# Step 3: Create IKEv2 VPN Connection with EAP Authentication
# ---------------------------------------------------------------------------
Write-Host "[3/5] Creating VPN connection (EAP)..." -ForegroundColor Yellow

# Remove existing connection with same name if present
if (Get-VpnConnection -Name $VPNName -AllUserConnection -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -AllUserConnection -Force
    Write-Host "  Removed existing all-user VPN: $VPNName" -ForegroundColor DarkYellow
}
if (Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue) {
    Remove-VpnConnection -Name $VPNName -Force
    Write-Host "  Removed existing per-user VPN: $VPNName" -ForegroundColor DarkYellow
}

# Force IPv4 transport for the VPN tunnel. The server's CHILD_SA covers both
# 0.0.0.0/0 AND ::/0 (full IPv4+IPv6 tunnel). If Windows connects via IPv6,
# the ::/0 default route through the VPN adapter captures the tunnel's own
# IPv6 transport traffic, creating a routing loop (0 bytes on CHILD_SA, total
# connectivity loss). By pinning the FQDN to its IPv4 address in the hosts
# file, Windows uses IPv4 transport.
$serverFQDN = "{{.RemoteAddress}}"
$hostsFile = "$env:SystemRoot\System32\drivers\etc\hosts"
$serverIPv4 = $null
try {
    $serverIPv4 = ([System.Net.Dns]::GetHostAddresses($serverFQDN) |
        Where-Object { $_.AddressFamily -eq 'InterNetwork' } |
        Select-Object -First 1).IPAddressToString
} catch {}

if ($serverIPv4) {
    # Remove any existing hosts entry for this FQDN, then add IPv4 pin
    $hostsContent = Get-Content $hostsFile -ErrorAction SilentlyContinue
    $filtered = $hostsContent | Where-Object { $_ -notmatch [regex]::Escape($serverFQDN) }
    $filtered += "# Privycs VPN - force IPv4 transport (prevents IPv6 routing loop)"
    $filtered += "$serverIPv4 $serverFQDN"
    $filtered | Set-Content $hostsFile -Force
    Write-Host "  Pinned $serverFQDN -> $serverIPv4 in hosts file (IPv4 transport)" -ForegroundColor Green
    # Flush DNS cache so Windows picks up the hosts entry immediately
    ipconfig /flushdns | Out-Null
} else {
    Write-Host "  WARNING: Could not resolve $serverFQDN to IPv4" -ForegroundColor Red
    Write-Host "  VPN may use IPv6 transport (risk of routing loop)" -ForegroundColor Red
}

Add-VpnConnection ` + "`" + `
    -Name $VPNName ` + "`" + `
    -ServerAddress $serverFQDN ` + "`" + `
    -TunnelType "Ikev2" ` + "`" + `
    -AuthenticationMethod "EAP" ` + "`" + `
    -EncryptionLevel "Required" ` + "`" + `
    -SplitTunneling $false

# Belt-and-suspenders: explicitly set SplitTunneling off after creation.
# Some Windows versions/builds may not honor the Add-VpnConnection flag reliably.
Set-VpnConnection -Name $VPNName -SplitTunneling $false -ErrorAction SilentlyContinue

# Verify the VPN connection was created correctly
$vpnCheck = Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue
if ($vpnCheck) {
    Write-Host "  VPN connection created (EAP auth): $VPNName" -ForegroundColor Green
    if ($vpnCheck.SplitTunneling) {
        Write-Host "  WARNING: SplitTunneling is ON - forcing OFF..." -ForegroundColor Red
        Set-VpnConnection -Name $VPNName -SplitTunneling $false
        $vpnCheck = Get-VpnConnection -Name $VPNName
        if ($vpnCheck.SplitTunneling) {
            Write-Host "  CRITICAL: SplitTunneling could not be disabled!" -ForegroundColor Red
            Write-Host "  Run manually: Set-VpnConnection -Name $VPNName -SplitTunneling 0" -ForegroundColor Red
        } else {
            Write-Host "  SplitTunneling forced OFF successfully" -ForegroundColor Green
        }
    } else {
        Write-Host "  SplitTunneling: OFF (full tunnel - all traffic through VPN)" -ForegroundColor Green
    }
} else {
    Write-Host "  CRITICAL: VPN connection was not created!" -ForegroundColor Red
}

# ---------------------------------------------------------------------------
# Step 4: Configure IPSec Security Parameters
# ---------------------------------------------------------------------------
Write-Host "[4/5] Configuring IPSec security parameters..." -ForegroundColor Yellow

Set-VpnConnectionIPsecConfiguration ` + "`" + `
    -ConnectionName $VPNName ` + "`" + `
    -AuthenticationTransformConstants {{.WinAuthTransform}} ` + "`" + `
    -CipherTransformConstants {{.WinCipherTransform}} ` + "`" + `
    -EncryptionMethod {{.WinEncryptionMethod}} ` + "`" + `
    -IntegrityCheckMethod {{.WinIntegrityCheck}} ` + "`" + `
    -DHGroup {{.WinDHGroup}} ` + "`" + `
    -PfsGroup {{.WinPfsGroup}} ` + "`" + `
    -Force

Write-Host "  IPSec parameters configured" -ForegroundColor Green

# ---------------------------------------------------------------------------
# Step 5: Configure DNS servers
# ---------------------------------------------------------------------------
{{if .DomainSuffixes}}$dnsSuffix = "{{index .DomainSuffixes 0}}"
Set-VpnConnection -Name $VPNName -DnsSuffix $dnsSuffix -ErrorAction SilentlyContinue
Write-Host "  DNS suffix: $dnsSuffix" -ForegroundColor Green
{{end}}{{if .DNSServers}}Write-Host "[5/6] Configuring DNS servers..." -ForegroundColor Yellow
$dnsServers = @({{range $i, $dns := .DNSServers}}{{if $i}},{{end}}"{{$dns}}"{{end}})
{{if .DomainSuffixes}}$nrptBase = "HKLM:\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig"
{{range $i, $suffix := .DomainSuffixes}}$nrptPath = "$nrptBase\Privycs-$VPNName-{{$i}}"
if (-not (Test-Path $nrptPath)) { New-Item -Path $nrptPath -Force | Out-Null }
Set-ItemProperty -Path $nrptPath -Name "Name" -Value @(".{{$suffix}}") -Type MultiString -Force
Set-ItemProperty -Path $nrptPath -Name "GenericDNSServers" -Value ($dnsServers -join ";") -Type String -Force
Set-ItemProperty -Path $nrptPath -Name "ConfigOptions" -Value 0x8 -Type DWord -Force
Write-Host "  NRPT rule: *.{{$suffix}} -> $($dnsServers -join ', ')" -ForegroundColor Green
{{end}}{{else}}$nrptPath = "HKLM:\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig\Privycs-$VPNName"
if (-not (Test-Path $nrptPath)) { New-Item -Path $nrptPath -Force | Out-Null }
Set-ItemProperty -Path $nrptPath -Name "GenericDNSServers" -Value ($dnsServers -join ";") -Type String -Force
Set-ItemProperty -Path $nrptPath -Name "ConfigOptions" -Value 0x8 -Type DWord -Force
Write-Host "  DNS servers: $($dnsServers -join ', ')" -ForegroundColor Green
{{end}}{{else}}Write-Host "[5/6] DNS: using system defaults" -ForegroundColor Gray
{{end}}
# ---------------------------------------------------------------------------
# Step 6: Final Verification
# ---------------------------------------------------------------------------
Write-Host "[6/6] Verifying setup..." -ForegroundColor Yellow

$vpnFinal = Get-VpnConnection -Name $VPNName -ErrorAction SilentlyContinue
if ($vpnFinal) {
    Write-Host "  ServerAddress:  $($vpnFinal.ServerAddress)" -ForegroundColor Gray
    Write-Host "  TunnelType:     $($vpnFinal.TunnelType)" -ForegroundColor Gray
    Write-Host "  AuthMethod:     $($vpnFinal.AuthenticationMethod)" -ForegroundColor Gray
    Write-Host "  SplitTunneling: $($vpnFinal.SplitTunneling)" -ForegroundColor Gray
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " VPN Setup Complete!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Connection:  $VPNName"
Write-Host "Server:      $serverFQDN$(if ($serverIPv4) { ' (' + $serverIPv4 + ')' })"
Write-Host "Auth:        EAP (username/password)"
Write-Host "Mode:        Full tunnel (IPv4 + IPv6, no leakage)"
Write-Host ""
Write-Host "To connect:"
Write-Host "  Settings > Network & Internet > VPN > $VPNName > Connect"
Write-Host "  Or run: rasphone -d '$VPNName'"
Write-Host ""
Write-Host "You will be prompted for your username and password" -ForegroundColor Yellow
Write-Host "when connecting for the first time."
Write-Host ""
Write-Host "To verify (while connected):" -ForegroundColor Yellow
Write-Host "  route print 0.0.0.0   (should show VPN adapter as default route)"
Write-Host "  curl ipinfo.io        (should show VPN exit IP, NOT your ISP)"
Write-Host ""
`

// windowsEAPTemplateData holds the expanded parameters for the Windows EAP template.
// Simpler than the cert-based version -- no PKCS12 fields needed.
type windowsEAPTemplateData struct {
	ConnectionName      string
	RemoteAddress       string
	CACertBase64Wrapped string
	WinAuthTransform    string
	WinCipherTransform  string
	WinEncryptionMethod string
	WinIntegrityCheck   string
	WinDHGroup          string
	WinPfsGroup         string
	DNSServers          []string
	DomainSuffixes      []string
}

// generateWindowsEAPProfile generates a polyglot .cmd file for Windows IKEv2
// VPN setup with EAP-MSCHAPv2 authentication. Unlike the cert-based profile,
// this only imports the CA certificate (to verify the server) and sets the
// authentication method to "EAP" instead of "MachineCertificate".
func generateWindowsEAPProfile(connectionName, remoteAddress, caCertBase64, ikeProposals, espProposals string, dnsServers, domainSuffixes []string) ([]byte, error) {
	if ikeProposals == "" {
		ikeProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}
	if espProposals == "" {
		espProposals = "aes256gcm16-sha384-ecp384,aes256gcm16-sha256-ecp256,aes256-sha256-ecp384"
	}

	// Parse IKE proposals for Windows (IKE phase uses EncryptionMethod + IntegrityCheckMethod + DHGroup)
	_, _, winEnc, winInt, winDH, _ := parseProposalForWindows(ikeProposals)
	// Parse ESP proposals for Windows (ESP phase uses AuthTransform + CipherTransform + PfsGroup)
	winAuth, winCipher, _, _, _, winPfs := parseProposalForWindows(espProposals)

	data := windowsEAPTemplateData{
		ConnectionName:      connectionName,
		RemoteAddress:       remoteAddress,
		CACertBase64Wrapped: wrapBase64(caCertBase64, 76),
		WinAuthTransform:    winAuth,
		WinCipherTransform:  winCipher,
		WinEncryptionMethod: winEnc,
		WinIntegrityCheck:   winInt,
		WinDHGroup:          winDH,
		WinPfsGroup:         winPfs,
		DNSServers:          dnsServers,
		DomainSuffixes:      domainSuffixes,
	}

	tmpl, err := template.New("windows-eap").Parse(windowsEAPPowerShellTemplate)
	if err != nil {
		return nil, fmt.Errorf("failed to parse EAP template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute EAP template: %w", err)
	}

	return buf.Bytes(), nil
}

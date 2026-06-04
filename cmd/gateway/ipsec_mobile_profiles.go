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

// services.MobileProfileParams contains all data needed to generate a mobile profile.
// MobileProfileParams moved to internal/gateway/services (ipsec_mobile_profile_params.go)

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
	services.MobileProfileParams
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
func generateIOSMobileConfig(params services.MobileProfileParams, caCommonName string) ([]byte, error) {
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
	ikeEnc, ikeInt, ikeDH := services.ParseProposalForApple(ikeProposals)
	espEnc, espInt, espDH := services.ParseProposalForApple(espProposals)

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
func generateAndroidSSWANProfile(params services.MobileProfileParams) ([]byte, error) {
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
// windowsPowerShellTemplate moved to internal/gateway/services (ipsec_windows_ps_service.go)

// windowsTemplateData + generateWindowsPowerShellProfile moved to internal/gateway/services (ipsec_windows_ps_service.go)

// wrapBase64 splits a base64 string into lines of the given width for embedding
// in PowerShell here-strings.
// wrapBase64 moved to internal/gateway/services.WrapBase64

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
//
// generateLinuxShellProfile builds the Linux strongSwan setup script. The
// template + pure rendering live in services.GenerateLinuxShellProfile; this
// adapter maps services.MobileProfileParams (computing the filesystem-safe name).
func generateLinuxShellProfile(params services.MobileProfileParams) ([]byte, error) {
	return services.GenerateLinuxShellProfile(services.LinuxProfileParams{
		ConnectionName: params.ConnectionName,
		ConnectionSafe: sanitizeFilename(params.ConnectionName),
		RemoteAddress:  params.RemoteAddress,
		RemoteID:       params.RemoteID,
		LocalID:        params.LocalID,
		PKCS12Password: params.PKCS12Password,
		CACertBase64:   params.CACertBase64,
		PKCS12Base64:   params.PKCS12Base64,
		BypassNetworks: params.BypassNetworks,
		ServerNetworks: params.ServerNetworks,
		DNSServers:     params.DNSServers,
	})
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
// computeIPv4ComplementCIDRs moved to internal/gateway/services.ComputeIPv4ComplementCIDRs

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

// buildMobileProfileParams constructs services.MobileProfileParams from database records.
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
) services.MobileProfileParams {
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

	return services.MobileProfileParams{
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
// windowsEAPPowerShellTemplate, windowsEAPTemplateData and
// generateWindowsEAPProfile moved to internal/gateway/services
// (ipsec_windows_eap_service.go).

// parseProposalForApple / parseProposalForWindows moved to
// internal/gateway/services (ipsec_proposal_service.go).

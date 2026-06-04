package services

import (
	"bytes"
	"fmt"
	"net"
	"strings"
	"text/template"

	"github.com/google/uuid"
)

// iOS/macOS Apple Configuration Profile (.mobileconfig) generation for IKEv2,
// extracted from cmd/gateway's ipsec_mobile_profiles.go. Pure template rendering
// (deterministic: PayloadUUIDs are v5 from PrivycsUUIDNamespace + the connection
// name, so re-downloads replace rather than duplicate). The strongSwan deploy +
// the S/MIME profile signing stay in cmd/gateway.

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

// PrivycsUUIDNamespace is a fixed namespace UUID for generating deterministic
// (v5) UUIDs for iOS profile payloads. Using a stable namespace ensures that
// re-downloading a profile for the same connection produces identical
// PayloadIdentifier/PayloadUUID values, so iOS replaces the old profile
// instead of installing a duplicate alongside it.
var PrivycsUUIDNamespace = uuid.MustParse("a1b2c3d4-e5f6-7890-abcd-ef1234567890")

// generateIOSMobileConfig generates an Apple Configuration Profile (.mobileconfig)
// for IKEv2 VPN with certificate-based authentication.
func GenerateIOSMobileConfig(params MobileProfileParams, caCommonName string) ([]byte, error) {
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
	ikeEnc, ikeInt, ikeDH := ParseProposalForApple(ikeProposals)
	espEnc, espInt, espDH := ParseProposalForApple(espProposals)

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
		ProfileUUID:         uuid.NewSHA1(PrivycsUUIDNamespace, []byte("profile:"+connSeed)).String(),
		CertUUID:            uuid.NewSHA1(PrivycsUUIDNamespace, []byte("cert:"+connSeed)).String(),
		CAUUID:              uuid.NewSHA1(PrivycsUUIDNamespace, []byte("ca:"+connSeed)).String(),
		VPNUUID:             uuid.NewSHA1(PrivycsUUIDNamespace, []byte("vpn:"+connSeed)).String(),
		DNSUUID:             uuid.NewSHA1(PrivycsUUIDNamespace, []byte("dns:"+connSeed)).String(),
		RestrictionsUUID:    uuid.NewSHA1(PrivycsUUIDNamespace, []byte("restrictions:"+connSeed)).String(),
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

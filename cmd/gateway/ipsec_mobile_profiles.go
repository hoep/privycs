package main

import (
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net"
	"strings"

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

// iOS .mobileconfig template/structs/generator moved to internal/gateway/services (ipsec_ios_profile_service.go)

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

package main

import (
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// API HANDLERS
// ============================================================================

// refuseProfileWithoutPPK answers a download for a platform whose own VPN client
// has no post-quantum pre-shared keys, when the interface requires them: the
// profile would install and never connect.
func refuseProfileWithoutPPK(w http.ResponseWriter, data *connectionProfileData, platform string) bool {
	if !data.PPKRequired {
		return false
	}
	respondWithError(w, http.StatusConflict, fmt.Sprintf(
		"The interface %s requires a post-quantum key (PPK), which the built-in VPN client of %s does not support. Use the Privycs app, or set the interface's post-quantum mode to optional.",
		data.InterfaceName, platform), nil)
	return true
}

// HandleDownloadIPSecIOSProfile generates and downloads an iOS .mobileconfig file.
// GET /api/v1/ipsec/connections/{id}/profile/ios
func (g *Gateway) HandleDownloadIPSecIOSProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	data, err := g.loadConnectionProfileData(r, connectionID)
	if err != nil {
		logger.Error("Failed to load profile data for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}
	if refuseProfileWithoutPPK(w, data, "iOS and macOS") {
		return
	}

	// Resolve RemoteAddress hostname to IP address for iOS profiles.
	// DoT only works AFTER VPN connects (DoT server is VPN-internal). If
	// RemoteAddress is a hostname, iOS needs DNS to resolve it BEFORE VPN
	// connects - creating a deadlock. Using IP avoids this: VPN connects by IP
	// (no DNS needed), then DoT handles internal domain DNS through the tunnel.
	// RemoteIdentifier (RemoteID) stays as FQDN for IKE identity matching.
	remoteAddressForProfile := data.RemoteAddress
	if resolved := resolveToIP(data.RemoteAddress); resolved != "" {
		remoteAddressForProfile = resolved
	}

	// Generate PKCS12 bundle (LegacyDES for iOS - SecPKCS12Import requires 3DES)
	p12Data, p12Password, err := g.generatePKCS12ForConnection(data, PKCS12LegacyDES)
	if err != nil {
		logger.Error("Failed to generate PKCS12 for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Load EXCLUDED networks (network_type='excluded') — these are pushed to
	// the mobile profile as the client-side split-tunneling exclude list.
	// Bypass-type networks are server-side only and must NOT appear here:
	// the phone would interpret them as "do not tunnel" and route them
	// locally, breaking LAN-via-VPN access. See ipsec_overlay_client_
	// routing_api.go:getIPSecBypassNetworkStrings for the full failure mode
	// observed 2026-05-06.
	bypassNetworks, err := g.getIPSecExcludedNetworkStrings(r.Context(), connectionID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot read the excluded networks", err)
		return
	}

	// Build profile parameters
	params := buildMobileProfileParams(
		data.ConnectionName,
		remoteAddressForProfile,
		data.RemoteID,
		data.LocalID,
		data.IKEProposals,
		data.ESPProposals,
		p12Data,
		p12Password,
		bypassNetworks,
		data.OrgName,
		data.serverTrustCAPEM(true), // iOS/macOS: no pinned CA, system trust store
		data.CAKeyType,
		data.effectiveServerNetworks(),
		data.PeerNetworks,
		data.DNSServers,
	)

	// Pass interface role for MTU optimization (overlay_clients need lower MTU)
	params.InterfaceRole = data.InterfaceRole

	// Add internal domain suffixes for iOS SupplementalMatchDomains
	params.DomainSuffixes = data.DomainSuffixes

	// DoT ServerName = original VPN server hostname (before IP resolution)
	// Used for TLS certificate validation (SNI). Must match the TLS cert.
	params.DoTServerName = data.RemoteAddress

	// Generate iOS profile
	profileData, err := services.GenerateIOSMobileConfig(params, data.CACName)
	if err != nil {
		logger.Error("Failed to generate iOS profile for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate profile", nil)
		return
	}

	// Sign the profile with Let's Encrypt certificate (S/MIME PKCS#7)
	// Makes iOS show "Verified" instead of "Not Verified" during installation.
	profileData = signMobileConfig(profileData)

	// Send as downloadable file
	filename := fmt.Sprintf("%s.mobileconfig", services.SanitizeFilename(data.ConnectionName))
	w.Header().Set("Content-Type", "application/x-apple-aspen-config")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(profileData)))
	_, _ = w.Write(profileData)
}

// HandleDownloadIPSecAndroidProfile generates and downloads an Android .sswan file.
// GET /api/v1/ipsec/connections/{id}/profile/android
func (g *Gateway) HandleDownloadIPSecAndroidProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	data, err := g.loadConnectionProfileData(r, connectionID)
	if err != nil {
		logger.Error("Failed to load profile data for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Generate PKCS12 bundle (LegacyDES for Android - universal compatibility)
	p12Data, p12Password, err := g.generatePKCS12ForConnection(data, PKCS12LegacyDES)
	if err != nil {
		logger.Error("Failed to generate PKCS12 for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Load EXCLUDED networks (network_type='excluded') — these are pushed to
	// the mobile profile as the client-side split-tunneling exclude list.
	// Bypass-type networks are server-side only and must NOT appear here:
	// the phone would interpret them as "do not tunnel" and route them
	// locally, breaking LAN-via-VPN access. See ipsec_overlay_client_
	// routing_api.go:getIPSecBypassNetworkStrings for the full failure mode
	// observed 2026-05-06.
	bypassNetworks, err := g.getIPSecExcludedNetworkStrings(r.Context(), connectionID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot read the excluded networks", err)
		return
	}

	// Build profile parameters
	params := buildMobileProfileParams(
		data.ConnectionName,
		data.RemoteAddress,
		data.RemoteID,
		data.LocalID,
		data.IKEProposals,
		data.ESPProposals,
		p12Data,
		p12Password,
		bypassNetworks,
		data.OrgName,
		data.serverTrustCAPEM(false),
		data.CAKeyType,
		data.effectiveServerNetworks(),
		data.PeerNetworks,
		data.DNSServers,
	)
	params.InterfaceRole = data.InterfaceRole
	// Public intermediate chain for the Android client to import into
	// strongSwan's trust store (remote.cert_chain). Empty for self-signed.
	params.CertChainPEM = data.PublicCertFullChainPEM
	// RFC 8784 PPK material — emitted into the .sswan only when both
	// id and secret made it through DB load + decryption. The Android
	// client carries the PPK into libcharon via a strongSwan vendor
	// patch (KEY_PPK_ID / KEY_PPK_PSK). iOS / Windows are not yet
	// covered: their native IKE stacks would need separate plumbing.
	params.PPKID = data.PPKID
	params.PPKSecret = data.PPKSecret

	// MTU advertisement. Overlay-clients sit on a double-encapsulated
	// transport (IPSec frame + WireGuard exit), so 1500 from the LAN
	// side fragments at the WireGuard hop. 1320 leaves headroom for
	// both encapsulations on a 1500-MTU underlay. Non-overlay servers
	// stay at 0 (= client auto-detect).
	if data.InterfaceRole == "overlay_clients" {
		params.MTU = 1320
	}

	// macOS signed-profile embedding: build the iOS-flavored
	// .mobileconfig (which works fine on macOS — the Apple IKE stack
	// honours both platforms identically), sign with the gateway's
	// Let's-Encrypt cert, base64-encode and stash on params so
	// generateAndroidSSWANProfile can carry it through to the
	// SSWANProfile.macos_signed_profile field. Privycs Mac Pro
	// clients pick that field up and install the signed profile
	// directly instead of generating an unsigned one locally.
	//
	// iOS-template fields the macOS profile also wants:
	params.DomainSuffixes = data.DomainSuffixes
	params.DoTServerName = data.RemoteAddress
	// Generate a separate PKCS#12 for the macOS embed WITHOUT the CA
	// chain. The .mobileconfig already installs the CA via a
	// `com.apple.security.root` payload; embedding it again as a
	// chain cert in the P12 makes mdmclient on Sequoia trip
	// CSSMERR_CSP_INVALID_KEYATTR_MASK during keychain ingestion,
	// silently dropping the private-key import — at which point the
	// VPN payload validates fine but no service materialises in
	// `scutil --nc list`. Diagnosed from a real
	// 'mdmclient: (Security) [com.apple.securityd:security_exception]
	// CSSM Exception: -2147415780' install log on Sequoia 15.x and
	// confirmed via the strongSwan-Apple-IKEv2 documentation
	// + Apple Developer Forums thread 741059.
	macP12Data, macP12Password, macP12Err := g.generatePKCS12ForConnectionWithOptions(data, PKCS12LegacyDES, false)
	if macP12Err != nil {
		logger.Warning("HandleDownloadIPSecAndroidProfile: macOS PKCS#12 (no CA) generation failed for connection %d: %v — falling back to client-side generation",
			connectionID, macP12Err)
	} else {
		// Build a temporary params copy so we don't perturb the
		// Android-profile flow's own PKCS#12 (which keeps the CA
		// chain — Android needs it for KeyChain trust evaluation).
		macParams := params
		macParams.PKCS12Base64 = base64.StdEncoding.EncodeToString(macP12Data)
		macParams.PKCS12Password = macP12Password
		if signed, signErr := buildSignedMacOSMobileConfig(macParams, data.CACName); signErr != nil {
			// Non-fatal: signing failures fall through to the existing
			// client-side generation path. Logged loudly so the operator
			// can debug certificate / openssl issues without breaking
			// the Android download.
			logger.Warning("HandleDownloadIPSecAndroidProfile: macOS signed-profile embed failed for connection %d: %v — emitting unsigned-only .sswan", connectionID, signErr)
		} else {
			params.MacOSSignedProfileBase64 = base64.StdEncoding.EncodeToString(signed)
			logger.Info("HandleDownloadIPSecAndroidProfile: embedded %d-byte signed macOS profile in .sswan (P12 without CA chain)", len(signed))
		}
	}

	// Generate Android profile
	profileData, err := services.GenerateAndroidSSWANProfile(params)
	if err != nil {
		logger.Error("Failed to generate Android profile for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate profile", nil)
		return
	}

	// Send as downloadable file
	filename := fmt.Sprintf("%s.sswan", services.SanitizeFilename(data.ConnectionName))
	w.Header().Set("Content-Type", "application/vnd.strongswan.profile")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(profileData)))
	_, _ = w.Write(profileData)
}

// HandleDownloadIPSecLinuxProfile generates and downloads a Linux shell script (.sh)
// that configures a strongSwan/swanctl IKEv2 VPN connection with certificate auth.
// GET /api/v1/ipsec/connections/{id}/profile/linux
func (g *Gateway) HandleDownloadIPSecLinuxProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	data, err := g.loadConnectionProfileData(r, connectionID)
	if err != nil {
		logger.Error("Failed to load profile data for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Generate PKCS12 bundle (LegacyDES for Linux - openssl compatibility without -legacy flag)
	p12Data, p12Password, err := g.generatePKCS12ForConnection(data, PKCS12LegacyDES)
	if err != nil {
		logger.Error("Failed to generate PKCS12 for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Load EXCLUDED networks (network_type='excluded') — these are pushed to
	// the mobile profile as the client-side split-tunneling exclude list.
	// Bypass-type networks are server-side only and must NOT appear here:
	// the phone would interpret them as "do not tunnel" and route them
	// locally, breaking LAN-via-VPN access. See ipsec_overlay_client_
	// routing_api.go:getIPSecBypassNetworkStrings for the full failure mode
	// observed 2026-05-06.
	bypassNetworks, err := g.getIPSecExcludedNetworkStrings(r.Context(), connectionID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot read the excluded networks", err)
		return
	}

	// Build profile parameters
	params := buildMobileProfileParams(
		data.ConnectionName,
		data.RemoteAddress,
		data.RemoteID,
		data.LocalID,
		data.IKEProposals,
		data.ESPProposals,
		p12Data,
		p12Password,
		bypassNetworks,
		data.OrgName,
		data.serverTrustCAPEM(false),
		data.CAKeyType,
		data.effectiveServerNetworks(),
		data.PeerNetworks,
		data.DNSServers,
	)
	params.InterfaceRole = data.InterfaceRole
	params.PPKID = data.PPKID
	params.PPKSecret = data.PPKSecret

	// Generate Linux shell script
	scriptData, err := generateLinuxShellProfile(params)
	if err != nil {
		logger.Error("Failed to generate Linux profile for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate profile", nil)
		return
	}

	// Send as downloadable .sh file
	filename := fmt.Sprintf("%s-vpn-setup.sh", services.SanitizeFilename(data.ConnectionName))
	w.Header().Set("Content-Type", "application/x-shellscript")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(scriptData)))
	_, _ = w.Write(scriptData)
}

// HandleDownloadIPSecPKCS12 generates and downloads a PKCS#12 (.p12) bundle.
// GET /api/v1/ipsec/connections/{id}/profile/pkcs12
func (g *Gateway) HandleDownloadIPSecPKCS12(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	data, err := g.loadConnectionProfileData(r, connectionID)
	if err != nil {
		logger.Error("Failed to load profile data for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Generate PKCS12 bundle (LegacyDES for raw .p12 download - universal compatibility)
	p12Data, p12Password, err := g.generatePKCS12ForConnection(data, PKCS12LegacyDES)
	if err != nil {
		logger.Error("Failed to generate PKCS12 for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Send as downloadable file with password in header
	filename := fmt.Sprintf("%s.p12", services.SanitizeFilename(data.ConnectionName))
	w.Header().Set("Content-Type", "application/x-pkcs12")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(p12Data)))
	w.Header().Set("X-PKCS12-Password", p12Password)
	_, _ = w.Write(p12Data)
}

// HandleDownloadIPSecWindowsProfile generates and downloads a Windows PowerShell
// setup script (.ps1) that configures a native IKEv2 VPN connection with
// certificate-based authentication.
// GET /api/v1/ipsec/connections/{id}/profile/windows
func (g *Gateway) HandleDownloadIPSecWindowsProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	connectionID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}

	data, err := g.loadConnectionProfileData(r, connectionID)
	if err != nil {
		logger.Error("Failed to load profile data for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}
	if refuseProfileWithoutPPK(w, data, "Windows") {
		return
	}

	// Windows IKEv2 requires FQDN as ServerAddress for certificate validation.
	// Unlike iOS (which has separate RemoteAddress + RemoteIdentifier fields),
	// Windows uses ServerAddress for BOTH connection AND cert SAN matching.
	// Using an IP would fail cert validation (error 13801) because the server
	// cert has the FQDN as SAN, not the IP. The setup script resolves FQDN
	// to IPv4 at install time and pins it in the hosts file to prevent IPv6
	// routing loops and ensure reconnection works without DNS.

	// Generate PKCS12 bundle (Modern AES-256 for Windows - required by Win11 22H2+ crypto policy)
	p12Data, p12Password, err := g.generatePKCS12ForConnection(data, PKCS12Modern)
	if err != nil {
		logger.Error("Failed to generate PKCS12 for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Cross-protocol bypass/excluded model (matches WireGuard): ONLY excluded
	// networks belong in the client profile — the client routes those out its
	// own local network (client-side egress). BYPASS networks are handled
	// server-side by the agent (source-based ip-rules keyed on the client VIP,
	// routing table 50), so the client tunnels them and they exit via the
	// SERVER. This path used to merge bypass into the Windows client exclude
	// list, which (a) flipped bypass traffic to client-side egress — the wrong
	// semantics — and (b) was unnecessary, since the agent applies bypass
	// routing for every client platform regardless of the profile. Windows now
	// behaves like the mobile/Linux generators: only excluded in the profile.
	winExcludeList, err := g.getIPSecExcludedNetworkStrings(r.Context(), connectionID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot read the excluded networks", err)
		return
	}

	// Build profile parameters - use FQDN (data.RemoteAddress) not resolved IP
	params := buildMobileProfileParams(
		data.ConnectionName,
		data.RemoteAddress,
		data.RemoteID,
		data.LocalID,
		data.IKEProposals,
		data.ESPProposals,
		p12Data,
		p12Password,
		winExcludeList,
		data.OrgName,
		data.serverTrustCAPEM(false),
		data.CAKeyType,
		data.effectiveServerNetworks(),
		data.PeerNetworks,
		data.DNSServers,
	)
	params.InterfaceRole = data.InterfaceRole

	// Add internal domain suffixes for Windows DNS suffix and NRPT rules
	params.DomainSuffixes = data.DomainSuffixes

	// Generate Windows PowerShell script
	scriptData, err := services.GenerateWindowsPowerShellProfile(params)
	if err != nil {
		logger.Error("Failed to generate Windows profile for connection %d: %v", connectionID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate profile", nil)
		return
	}

	// Send as downloadable .cmd file (polyglot batch + PowerShell)
	filename := fmt.Sprintf("%s-vpn-setup.cmd", services.SanitizeFilename(data.ConnectionName))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(scriptData)))
	_, _ = w.Write(scriptData)
}

// mergeUniqueCIDRs concatenates two CIDR slices and de-duplicates the
// result while preserving insertion order. Used by the Windows profile
// generator to fold `excluded` + `bypass` network rows into a single
// client-side exclude list (Windows IKEv2 cannot express the mobile-
// profile distinction between client-side-exclude and server-side-only-
// skip; both map to "don't tunnel" on the client).
func mergeUniqueCIDRs(a, b []string) []string {
	seen := make(map[string]struct{}, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, src := range [][]string{a, b} {
		for _, cidr := range src {
			c := strings.TrimSpace(cidr)
			if c == "" {
				continue
			}
			if _, dup := seen[c]; dup {
				continue
			}
			seen[c] = struct{}{}
			out = append(out, c)
		}
	}
	return out
}

// HandleDownloadIPSecWindowsEAPProfile generates and downloads a Windows PowerShell
// setup script (.cmd) for IKEv2 VPN with EAP-MSCHAPv2 authentication.
// Unlike cert-based profiles, EAP users have no "connection" row in the DB --
// they authenticate against the interface-level EAP user table. So this endpoint
// operates on an interface ID, not a connection ID.
// GET /api/v1/ipsec/interfaces/{id}/profile/windows-eap
func (g *Gateway) HandleDownloadIPSecWindowsEAPProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	ctx := r.Context()

	// Load the interface
	iface, err := g.getIPSecInterfaceByID(ctx, interfaceID)
	if err != nil {
		logger.Error("Failed to load interface %d for EAP profile: %v", interfaceID, err)
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	// Verify EAP is enabled on this interface
	if !iface.EAPEnabled {
		respondWithError(w, http.StatusBadRequest, "EAP is not enabled on this interface", nil)
		return
	}

	// Server address priority:
	//   1. ipsec_interfaces.public_cert_domain -- on a public-cert interface the
	//      server presents an LE cert whose only SAN is this hostname; the agent
	//      apex would be a SAN mismatch and Windows IKEv2 rejects the server.
	//   2. agent_configurations.public_fqdn (self-signed interfaces)
	//   3. the interface's local_addrs
	var serverAddress string
	if domain, derr := repository.NewIPSecSQL(g.dbManager.GetDB()).GetInterfacePublicCertDomain(ctx, interfaceID); derr == nil {
		serverAddress = strings.TrimSpace(domain)
	}
	if serverAddress == "" {
		publicFQDN, ferr := repository.NewAgentSQL(g.dbManager.GetDB()).GetPublicFQDN(ctx, iface.AgentID)
		err = ferr
		if err == nil && publicFQDN.Valid && publicFQDN.String != "" {
			serverAddress = publicFQDN.String
		} else {
			// Fallback: use the interface's local_addrs if available
			if len(iface.LocalAddrs) > 0 && iface.LocalAddrs[0] != "%any" {
				serverAddress = iface.LocalAddrs[0]
			} else {
				respondWithError(w, http.StatusBadRequest, "No server address configured (set public_fqdn in endpoint settings)", nil)
				return
			}
		}
	}

	// Load CA certificate for trust root import
	if iface.CAID == nil {
		respondWithError(w, http.StatusBadRequest, "No CA configured on this interface", nil)
		return
	}

	ca, err := g.getIPSecCAByID(ctx, *iface.CAID)
	if err != nil {
		logger.Error("Failed to load CA %d for EAP profile: %v", *iface.CAID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load CA certificate", nil)
		return
	}

	// Convert CA cert PEM to DER base64
	var caCertBase64 string
	if ca.CACertificate != "" {
		block, _ := pem.Decode([]byte(ca.CACertificate))
		if block != nil {
			caCertBase64 = base64.StdEncoding.EncodeToString(block.Bytes)
		}
	}
	if caCertBase64 == "" {
		respondWithError(w, http.StatusInternalServerError, "Failed to decode CA certificate", nil)
		return
	}

	// Convert proposals from []string to comma-joined string
	ikeProposals := strings.Join(iface.IKEProposals, ",")
	espProposals := strings.Join(iface.ESPProposals, ",")

	// Build a connection name from the interface name
	connectionName := fmt.Sprintf("Privycs %s", iface.InterfaceName)

	// Generate the EAP profile
	// Load DNS servers and domain suffixes for this interface's agent. By
	// agent_id, not interface_name: a twin keeps the source's interface_name and
	// would otherwise ship the SOURCE agent's resolvers.
	eapDNSServers := g.loadAgentDNSServers(ctx, iface.AgentID)
	eapDomainSuffixes := g.loadDomainSuffixes(ctx)
	scriptData, err := services.GenerateWindowsEAPProfile(connectionName, serverAddress, caCertBase64, ikeProposals, espProposals, eapDNSServers, eapDomainSuffixes)
	if err != nil {
		logger.Error("Failed to generate Windows EAP profile for interface %d: %v", interfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate profile", nil)
		return
	}

	// Send as downloadable .cmd file
	filename := fmt.Sprintf("%s-eap-vpn-setup.cmd", services.SanitizeFilename(iface.InterfaceName))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(scriptData)))
	_, _ = w.Write(scriptData)
}

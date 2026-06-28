package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// ============================================================================
// IPSec Mobile Profile Download API
// ============================================================================
//
// HTTP handlers for downloading IPSec/IKEv2 mobile device profiles.
// Each handler: loads connection + interface + cert from DB -> generates
// PKCS12 -> generates profile -> returns with proper Content-Type.
//
// Routes:
//   GET /api/v1/ipsec/connections/{id}/profile/ios      - Apple .mobileconfig
//   GET /api/v1/ipsec/connections/{id}/profile/android   - strongSwan .sswan
//   GET /api/v1/ipsec/connections/{id}/profile/windows   - Windows .cmd setup script
//   GET /api/v1/ipsec/connections/{id}/profile/linux     - Linux .sh setup script
//   GET /api/v1/ipsec/connections/{id}/profile/pkcs12    - PKCS#12 .p12 bundle
// ============================================================================

// connectionProfileData holds all DB data needed for profile generation.
type connectionProfileData struct {
	// Connection
	ConnectionName string
	RemoteAddress  string
	RemoteID       string
	LocalID        string

	// Interface
	InterfaceName string
	InterfaceRole string
	IKEProposals  string
	ESPProposals  string

	// Certificate
	CertPEM   string
	KeyPEM    string
	CACertPEM string
	CACName   string
	CAKeyType string
	OrgName   string

	// PublicCertDomain: when non-empty the interface presents a publicly-trusted
	// (ACME/Let's Encrypt) server cert. Apple's IKEv2 client validates it via the
	// system trust store (so its profile pins NO server CA), but strongSwan-based
	// clients (Android .sswan, Linux, Windows) do NOT fall back to the OS store
	// when no CA is shipped — they need the LE chain embedded to validate the
	// server cert. PublicCertChainPEM carries that chain. The client p12 identity
	// keeps the self-signed Privycs CA chain (CACertPEM) in all cases.
	PublicCertDomain   string
	PublicCertChainPEM string
	// PublicCertFullChainPEM is the full PUBLIC intermediate chain + root
	// (intermediate(s) + ISRG Root X1) as a PEM bundle, emitted into the Android
	// .sswan as remote.cert_chain. The Privycs Android client imports these into
	// strongSwan's own trusted-cert store (bypassing Android's KeyChain, which
	// strips them from the P12) so it can validate the LE server cert without an
	// AIA fetch and without the server transmitting the chain.
	PublicCertFullChainPEM string

	// Networks
	PushRoutes     []string // from ipsec_interfaces (server networks default)
	PeerNetworks   []string // from ipsec_connections (networks behind peer)
	ServerNetworks []string // from ipsec_connections (per-client server networks override)

	// DNS servers from agent_configurations
	DNSServers []string

	// Internal domain suffixes for SupplementalMatchDomains (iOS)
	DomainSuffixes []string

	// PQ-Safe / RFC 8784 PPK material from ipsec_interfaces. Populated only
	// when the interface has pq_safe=true AND ppk_id/ppk_secret_encrypted are
	// set AND decryption with the agent key succeeds. PPKSecret is the raw
	// hex-encoded 64-char string of the 256-bit secret.
	PPKID     string
	PPKSecret string
}

// effectiveServerNetworks returns the per-client server networks if set,
// otherwise falls back to the interface-level push_routes.
func (d *connectionProfileData) effectiveServerNetworks() []string {
	if len(d.ServerNetworks) > 0 {
		return d.ServerNetworks
	}
	return d.PushRoutes
}

// serverTrustCAPEM returns the CA PEM to embed as the SERVER trust anchor in a
// generated client profile.
//
//   - self-signed interface: the Privycs CA, for every platform (unchanged).
//   - public-cert interface, apple=true (iOS/macOS .mobileconfig): "" — Apple
//     validates the LE server cert via the system trust store and would reject
//     a pinned private CA.
//   - public-cert interface, apple=false (strongSwan: Android .sswan, Linux,
//     Windows): the LE chain — these clients do NOT fall back to the OS trust
//     store and need the chain embedded to validate the public server cert.
//
// The client p12 identity always uses CACertPEM directly and is unaffected.
func (d *connectionProfileData) serverTrustCAPEM(apple bool) string {
	if d.PublicCertDomain == "" {
		return d.CACertPEM
	}
	if apple {
		return ""
	}
	return d.PublicCertChainPEM
}

// loadConnectionProfileData loads all data needed for profile generation from the DB.
func (g *Gateway) loadConnectionProfileData(r *http.Request, connectionID int) (*connectionProfileData, error) {
	ctx := r.Context()

	// Load connection + interface data, including the site's public FQDN
	// from agent_configurations for use as the server address in profiles.
	var data connectionProfileData
	var remoteAddress, remoteID, localID, ikeProposals, espProposals, publicFQDN sql.NullString
	var certID sql.NullInt64
	var pqSafe sql.NullBool
	// agent_id is NOT NULL on ipsec_interfaces, but ppk_id and
	// ppk_secret_encrypted are nullable until pq_safe is enabled.
	var ppkID, ppkSecretEncrypted sql.NullString
	var agentID string

	var interfaceRole sql.NullString
	err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetMobileProfileConnectionRow(ctx, connectionID).Scan(
		&data.ConnectionName,
		&remoteAddress, &remoteID, &localID,
		&data.InterfaceName, &ikeProposals, &espProposals,
		&certID,
		&publicFQDN,
		pq.Array(&data.PushRoutes),
		pq.Array(&data.PeerNetworks),
		pq.Array(&data.ServerNetworks),
		&interfaceRole,
		&pqSafe, &ppkID, &ppkSecretEncrypted, &agentID,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("connection not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to load connection: %w", err)
	}

	if interfaceRole.Valid {
		data.InterfaceRole = interfaceRole.String
	}

	// PQ-Safe / PPK plumbing for mobile profiles. Mirrors
	// ipsec_interfaces_api.go:662 — only emit PPK material when the
	// interface is flagged pq_safe and both id + encrypted secret are
	// present. Decryption can fail if the agent key has rotated; in that
	// case we omit the PPK fields rather than aborting the whole profile
	// download (the client still negotiates over the certificate path,
	// just without RFC 8784 mixin).
	if pqSafe.Valid && pqSafe.Bool && ppkID.Valid && ppkSecretEncrypted.Valid {
		decrypted, decErr := g.agentKeyManager.DecryptWithAnyAgentKey(agentID, ppkSecretEncrypted.String)
		if decErr != nil {
			logger.Warning("loadConnectionProfileData: PPK decrypt failed for connection %d (agent=%s): %v — omitting PPK from profile",
				connectionID, agentID, decErr)
		} else {
			data.PPKID = ppkID.String
			data.PPKSecret = decrypted
		}
	}

	// For mobile/desktop profiles, the RemoteAddress is the server the client
	// connects TO.  The DB field ipsec_connections.remote_address stores the
	// CLIENT's last-known address (what the server sees as the remote peer),
	// which is NOT suitable as a server address in a client profile.
	//
	// Priority:
	//   1. public_fqdn from agent_configurations (e.g. "ipsShield1.vpn1.example.com")
	//   2. local_id from ipsec_interfaces (often the server FQDN used in IKE)
	//   3. Fallback: remote_address (only useful for site-to-site)
	switch {
	case publicFQDN.Valid && publicFQDN.String != "":
		data.RemoteAddress = publicFQDN.String
	case localID.Valid && localID.String != "" && localID.String != "%any":
		data.RemoteAddress = localID.String
	default:
		data.RemoteAddress = nullStr(remoteAddress)
	}

	// Swap identities for client-side profile: the server stores identities from
	// its own perspective, but mobile profiles are from the CLIENT's perspective.
	// Server's local_id (= server identity) becomes the client's RemoteID.
	// Server's remote_id (= client identity) becomes the client's LocalID.
	data.RemoteID = nullStr(localID)
	data.LocalID = nullStr(remoteID)
	data.IKEProposals = nullStr(ikeProposals)
	data.ESPProposals = nullStr(espProposals)

	// Load client certificate associated with this connection
	// Try remote_cert_id first, then fall back to finding a client cert on the same interface
	var certQueryID int64
	if certID.Valid && certID.Int64 > 0 {
		certQueryID = certID.Int64
	} else {
		// Find latest client certificate for this interface's CA. Shared
		// query with ipsec_rename_cert_reissue.go (migrated to repo in
		// Phase 2.3f) -- reused here via the same repository method.
		var foundID int
		foundID, err = repository.NewIPSecSQL(g.dbManager.GetDB()).GetLatestClientCertForConnection(ctx, connectionID)
		if err != nil {
			return nil, fmt.Errorf("no client certificate found for this connection")
		}
		certQueryID = int64(foundID)
	}

	// Load certificate + CA data
	cert, err := g.getIPSecCertificateByID(ctx, int(certQueryID))
	if err != nil {
		return nil, fmt.Errorf("failed to load certificate: %w", err)
	}

	ca, err := g.getIPSecCAByID(ctx, cert.CAID)
	if err != nil {
		return nil, fmt.Errorf("failed to load CA: %w", err)
	}

	data.CertPEM = cert.Certificate
	if cert.PrivateKeyEncrypted != nil {
		keyPlain, kerr := g.decryptIPSecKey(ca.AgentID, *cert.PrivateKeyEncrypted)
		if kerr != nil {
			return nil, fmt.Errorf("failed to decrypt cert private key: %w", kerr)
		}
		data.KeyPEM = keyPlain
	}
	data.CACertPEM = ca.CACertificate
	data.CACName = ca.CommonName
	data.CAKeyType = ca.KeyType

	if ca.Organization != nil {
		data.OrgName = *ca.Organization
	}

	// Public ACME server cert? Then the client profiles must not pin the
	// self-signed Privycs CA as the server trust anchor (see serverTrustCAPEM).
	_ = g.dbManager.GetDB().QueryRowContext(ctx,
		"SELECT COALESCE(public_cert_domain,'') FROM ipsec_interfaces WHERE interface_name = $1",
		data.InterfaceName).Scan(&data.PublicCertDomain)

	// A public-cert interface presents its OWN dedicated hostname
	// (public_cert_domain == local_id == cert SAN). The client must connect to,
	// and validate the server cert against, that exact name — not the agent's
	// shared public_fqdn — or iOS/macOS reject the server address as not present
	// in the certificate SAN.
	if data.PublicCertDomain != "" {
		data.RemoteAddress = data.PublicCertDomain
		// strongSwan-based profiles (.sswan/Linux/Windows) don't use the OS trust
		// store; they need a self-signed trust ANCHOR embedded to validate the
		// public LE server cert. Ship ISRG Root X1 (the LE root) — NOT the
		// intermediate: strongSwan rejects a non-self-signed cert as an anchor.
		// iOS/macOS ignore this (system store). A missing root is logged but
		// non-fatal.
		if root, rerr := loadISRGRootX1(); rerr == nil {
			data.PublicCertChainPEM = root
			// Bundle the public intermediate chain (+ root) into the client P12
			// CA bag. strongSwan-based clients (Android) load EVERY CA cert from
			// the P12 into their trust store. With no AIA fetch and a server
			// (strongSwan 5.9.x) that transmits only the leaf, this is the only
			// way the client can build leaf -> intermediates -> root and validate
			// the public server. iOS/macOS ignore the extra certs (system store);
			// the client cert still chains to the Privycs CA (also present).
			lineage := strings.ToLower(data.PublicCertDomain) + ipsecPublicCertLineageSuffix
			if chain, cerr := sudoReadFile("/etc/letsencrypt/live/" + lineage + "/chain.pem"); cerr == nil {
				data.CACertPEM = strings.TrimRight(data.CACertPEM, "\n") + "\n" +
					strings.TrimRight(chain, "\n") + "\n" + root
				// Full public chain (intermediates + root) for the Android .sswan
				// remote.cert_chain — the client imports it into strongSwan's store.
				data.PublicCertFullChainPEM = strings.TrimRight(chain, "\n") + "\n" + root
			} else {
				logger.Warning("Public-cert interface %s: LE chain unreadable (%v) — Android P12 will lack intermediates", data.InterfaceName, cerr)
			}
		} else {
			logger.Warning("Public-cert interface %s: ISRG root unreadable (%v) — non-Apple profiles may not validate", data.InterfaceName, rerr)
		}
	}

	// Load DNS servers from agent_configurations
	data.DNSServers = g.loadAgentDNSServers(ctx, data.InterfaceName)

	// Load internal domain suffixes for SupplementalMatchDomains (iOS)
	data.DomainSuffixes = g.loadDomainSuffixes(ctx)

	return &data, nil
}

// loadAgentDNSServers retrieves DNS server addresses from agent_configurations
// for the agent associated with the given IPSec interface.
func (g *Gateway) loadAgentDNSServers(ctx context.Context, interfaceName string) []string {
	dns, err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetInterfaceDNSServers(ctx, interfaceName)
	if err != nil {
		logger.Warning("Failed to load DNS servers for interface %s: %v", interfaceName, err)
		return nil
	}
	dnsIPv4Primary, dnsIPv4Secondary, dnsIPv6Primary, dnsIPv6Secondary := dns.IPv4Primary, dns.IPv4Secondary, dns.IPv6Primary, dns.IPv6Secondary

	var servers []string
	if dnsIPv4Primary.Valid && dnsIPv4Primary.String != "" {
		servers = append(servers, dnsIPv4Primary.String)
	}
	if dnsIPv4Secondary.Valid && dnsIPv4Secondary.String != "" {
		servers = append(servers, dnsIPv4Secondary.String)
	}
	if dnsIPv6Primary.Valid && dnsIPv6Primary.String != "" {
		servers = append(servers, dnsIPv6Primary.String)
	}
	if dnsIPv6Secondary.Valid && dnsIPv6Secondary.String != "" {
		servers = append(servers, dnsIPv6Secondary.String)
	}

	return servers
}

// loadDomainSuffixes retrieves internal domain suffixes from global_dns_settings
// for use in iOS SupplementalMatchDomains (forces iOS to resolve these via VPN DNS).
func (g *Gateway) loadDomainSuffixes(ctx context.Context) []string {
	var suffixesJSON []byte
	err := repository.NewGlobalDNSSettingsSQL(g.dbManager.GetDB()).GetDomainSuffixesRow(ctx).Scan(&suffixesJSON)

	if err != nil {
		// Fallback to single domain_suffix
		var suffix sql.NullString
		err2 := repository.NewGlobalDNSSettingsSQL(g.dbManager.GetDB()).GetDomainSuffixRow(ctx).Scan(&suffix)
		if err2 == nil && suffix.Valid && suffix.String != "" {
			return []string{suffix.String}
		}
		return nil
	}

	var suffixes []string
	if err := json.Unmarshal(suffixesJSON, &suffixes); err != nil {
		logger.Warning("Failed to parse domain_suffixes JSON: %v", err)
		return nil
	}

	return suffixes
}

// generatePKCS12ForConnection creates a PKCS12 bundle from the connection's certificate data.
// The encoding parameter controls PKCS12 encryption:
//   - PKCS12LegacyDES for iOS/macOS/Android (universal compatibility)
//   - PKCS12Modern for Windows 11 (AES-256, avoids RC2 policy block)
func (g *Gateway) generatePKCS12ForConnection(data *connectionProfileData, encoding PKCS12Encoding) ([]byte, string, error) {
	return g.generatePKCS12ForConnectionWithOptions(data, encoding, true)
}

// generatePKCS12ForConnectionWithOptions extends the default generator with
// control over CA-chain inclusion. Set includeCA=false when the eventual
// .mobileconfig consumer already installs the CA via a trust-root payload —
// that's the macOS-Sequoia path where double-importing the same CA cert
// (once from trust-root, once as a P12 chain cert) trips
// `CSSMERR_CSP_INVALID_KEYATTR_MASK` in mdmclient and prevents the
// VPN service from materialising in `scutil --nc list`.
func (g *Gateway) generatePKCS12ForConnectionWithOptions(data *connectionProfileData, encoding PKCS12Encoding, includeCA bool) ([]byte, string, error) {
	if data.CertPEM == "" || data.KeyPEM == "" || data.CACertPEM == "" {
		return nil, "", fmt.Errorf("missing certificate data (cert, key, or CA)")
	}

	// Random 12-char password per PKCS#12 bundle. Embedded in the .sswan /
	// .mobileconfig the client downloads, so the client UI can pre-populate
	// it for the user (e.g. copy to clipboard before the Android KeyChain
	// install dialog). A static password here would let anyone who scrapes
	// one .sswan file decrypt every other user's bundle.
	password, err := services.RandomPKCS12Password()
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate PKCS12 password: %w", err)
	}

	p12Data, err := generatePKCS12BundleWithOptions(data.CACertPEM, data.CertPEM, data.KeyPEM, password, encoding, includeCA)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate PKCS12: %w", err)
	}

	return p12Data, password, nil
}

// ============================================================================
// API HANDLERS
// ============================================================================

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
	bypassNetworks, _ := g.getIPSecExcludedNetworkStrings(r.Context(), connectionID)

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
	bypassNetworks, _ := g.getIPSecExcludedNetworkStrings(r.Context(), connectionID)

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
	bypassNetworks, _ := g.getIPSecExcludedNetworkStrings(r.Context(), connectionID)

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
	winExcludeList, _ := g.getIPSecExcludedNetworkStrings(r.Context(), connectionID)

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

	// Get server address from agent_configurations.public_fqdn
	var serverAddress string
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
	// Load DNS servers and domain suffixes for this interface's agent
	eapDNSServers := g.loadAgentDNSServers(ctx, iface.InterfaceName)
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

// ============================================================================
// MOBILECONFIG SIGNING
// ============================================================================

// buildSignedMacOSMobileConfig generates a .mobileconfig from the same
// services.MobileProfileParams the iOS endpoint uses, then signs it with the
// gateway's S/MIME signing cert. The Apple IKE stack on macOS treats
// the iOS-shape .mobileconfig the same way it treats one downloaded
// to an iPhone — fields specific to one platform (iOS-only Cloud
// Private Relay restriction, Cellular OnDemand rule) are silently
// ignored on the other side.
//
// The result is meant to be embedded inline in the .sswan as
// macos_signed_profile so the desktop-macOS-Pro client never has to
// roll its own (unsigned) variant.
//
// Returns a non-nil error only when a step the caller can usefully
// log about fails. signMobileConfig itself logs and falls through to
// returning the unsigned bytes when the signing cert is missing —
// in that case we treat the result as "not signed, don't embed" so
// the client-side fallback path still kicks in instead of installing
// an unsigned profile on the macOS-Pro user.
func buildSignedMacOSMobileConfig(params services.MobileProfileParams, caCommonName string) ([]byte, error) {
	// PayloadScope = System makes macOS install the profile at
	// system scope. Without this it lands at user scope, which on
	// Sonoma+ means the VPN payload does NOT get a scutil --nc
	// service registered — the user sees "Profile installed" but
	// the VPN is invisible to the IKE-stack pre-flight check (and
	// to `scutil --nc start <name>`). System scope requires the
	// install dialog to prompt for an admin password, which is the
	// expected UX on macOS for a privileged service like VPN.
	params.MacOSPayloadScope = "System"
	// OS-level Connect-on-Demand stays OFF for the embedded macOS
	// profile. The Privycs Mac Pro app drives CoD itself via
	// NetworkMonitor + Settings.ConnectOnDemand; an OS-level
	// OnDemand handler running alongside causes flapping connects
	// (both reach for the same VPN service in opposite directions).
	params.SuppressOSOnDemand = true
	unsigned, err := services.GenerateIOSMobileConfig(params, caCommonName)
	if err != nil {
		return nil, fmt.Errorf("generate iOS-style mobileconfig: %w", err)
	}
	signed := signMobileConfig(unsigned)
	// signMobileConfig falls through silently when the cert is
	// missing or openssl smime fails — in those cases `signed` ==
	// `unsigned`. We don't want to embed an unsigned profile under
	// the "signed" field, so detect identity and fail upward.
	if bytes.Equal(signed, unsigned) {
		return nil, fmt.Errorf("signMobileConfig returned unsigned bytes (cert missing or openssl failed)")
	}
	return signed, nil
}

// signMobileConfig signs an iOS .mobileconfig profile using S/MIME (PKCS#7)
// with a publicly trusted TLS certificate (Let's Encrypt).
// This makes iOS show "Verified" instead of "Not Verified" when installing.
//
// If signing fails (cert missing, openssl error), the unsigned profile is
// returned as-is — signing is a UX improvement, not a hard requirement.
func signMobileConfig(unsignedProfile []byte) []byte {
	// Signing certificate paths (copied from Let's Encrypt by certbot deploy hook)
	certPath := "/etc/privycs/signing-cert/cert.pem"
	keyPath := "/etc/privycs/signing-cert/privkey.pem"
	chainPath := "/etc/privycs/signing-cert/chain.pem"

	// Verify cert files exist before attempting
	for _, path := range []string{certPath, keyPath, chainPath} {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			logger.Warning("Signing cert not found at %s, returning unsigned profile", path)
			return unsignedProfile
		}
	}

	// openssl smime -sign produces a DER-encoded PKCS#7 signed-data structure
	// that iOS recognizes as a verified mobileconfig.
	//
	// -nodetach: embeds the original profile inside the signature (opaque signing)
	// -outform der: binary DER output (required by iOS, not PEM/base64)
	// -certfile: includes the intermediate CA chain for trust verification
	cmd := exec.Command("openssl", "smime", "-sign",
		"-signer", certPath,
		"-inkey", keyPath,
		"-certfile", chainPath,
		"-nodetach",
		"-outform", "der",
	)

	cmd.Stdin = bytes.NewReader(unsignedProfile)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to sign mobileconfig (openssl smime): %v — %s", err, stderr.String())
		return unsignedProfile
	}

	logger.Info("Successfully signed mobileconfig (%d bytes unsigned -> %d bytes signed)",
		len(unsignedProfile), stdout.Len())
	return stdout.Bytes()
}

// ============================================================================
// HELPERS
// ============================================================================

// nullStr converts sql.NullString to plain string.
func nullStr(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// resolveToIP resolves a hostname to an IP address string.
// Returns empty string if the input is already an IP or if resolution fails.
// Prefers IPv4 addresses; falls back to IPv6 if no IPv4 is available.
func resolveToIP(host string) string {
	if host == "" {
		return ""
	}
	// Already an IP address - return as-is
	if net.ParseIP(host) != nil {
		return host
	}
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		logger.Warning("Failed to resolve %s to IP for iOS profile: %v", host, err)
		return ""
	}
	// Prefer IPv4
	for _, ip := range ips {
		if ip.To4() != nil {
			return ip.String()
		}
	}
	// Fall back to first available (IPv6)
	return ips[0].String()
}

// randomPKCS12Password moved to internal/gateway/services (services.RandomPKCS12Password).

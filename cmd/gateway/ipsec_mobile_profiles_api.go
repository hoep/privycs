package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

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

	// PQ-Safe / RFC 8784: this client's own PPK (ipsec_connections). Set only
	// when the interface has pq_safe=true, the client has a key and it opens.
	// PPKSecret is the 64-char hex form of the 256-bit secret.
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
	// agent_id is NOT NULL on ipsec_interfaces; the connection's ppk_id and
	// ppk_secret_encrypted are NULL until it gets a PPK.
	var ppkID, ppkSecretEncrypted sql.NullString
	var agentID string

	var interfaceRole sql.NullString
	// A client on a PPK interface gets its key before the profile is read.
	if ifaceID := resolveIPSecConnInterface(ctx, g.dbManager.GetDB(), connectionID); ifaceID > 0 {
		g.ensureClientPPKForProfile(ctx, ifaceID)
	}
	err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetMobileProfileConnectionRow(ctx, connectionID).Scan(
		&data.ConnectionName,
		&remoteAddress, &remoteID, &localID,
		&data.InterfaceName, &ikeProposals, &espProposals,
		&certID,
		&publicFQDN,
		// public_cert_domain comes from the id-joined interface row. It must NOT be
		// re-fetched by interface_name: ipsec_interfaces is unique on
		// (agent_id, interface_name), and a twin keeps the source's interface_name,
		// so a by-name lookup can hand the twin the SOURCE's cert hostname.
		// COALESCE'd to '' in the query, so a plain string is safe here.
		&data.PublicCertDomain,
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

	// PQ-Safe / PPK (RFC 8784): the profile carries THIS client's own PPK
	// (ipsec_connections.ppk_id / ppk_secret_encrypted, ipsec_ppk_mode.go).
	// It is emitted only when the interface has PPKs on and the client has a
	// key; otherwise the profile is still valid, just classical-only.
	// openPPKSecret never forwards an unopenable value: the client would mix
	// the raw envelope in as its key and IKE_AUTH would fail outright.
	if pqSafe.Valid && pqSafe.Bool && ppkID.Valid && ppkSecretEncrypted.Valid {
		if secret, decErr := g.openPPKSecret(agentID, ppkSecretEncrypted.String); decErr != nil {
			logger.Warning("loadConnectionProfileData: PPK of connection %d cannot be opened (agent=%s): %v; profile without PPK",
				connectionID, agentID, decErr)
		} else {
			data.PPKID = ppkID.String
			data.PPKSecret = secret
		}
	}

	// For mobile/desktop profiles, the RemoteAddress is the server the client
	// connects TO.  The DB field ipsec_connections.remote_address stores the
	// CLIENT's last-known address (what the server sees as the remote peer),
	// which is NOT suitable as a server address in a client profile.
	//
	// Priority:
	//   1. public_cert_domain from ipsec_interfaces -- the interface's OWN cert SAN.
	//      A public-cert interface presents a cert issued for exactly this name; the
	//      agent apex would be a SAN mismatch, and on a twin it is a different box.
	//   2. public_fqdn from agent_configurations (self-signed twins put this in the
	//      SAN on purpose -- see peer_clone_move_ipsec_pki.go)
	//   3. local_id from ipsec_interfaces (often the server FQDN used in IKE)
	//   4. Fallback: remote_address (only useful for site-to-site)
	switch {
	case data.PublicCertDomain != "":
		data.RemoteAddress = data.PublicCertDomain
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
	//
	// The server's IKE identity is public_cert_domain whenever it presents a public
	// cert -- applyIPSecServerCertData (ipsec_interfaces_helpers.go) sets
	// local_id = the cert SAN in that case, and only falls back to the stored
	// local_id otherwise. Mirror that rule here instead of trusting local_id to be
	// already aligned: on a fresh clone (or after a failed cert reconcile) local_id
	// still carries the SOURCE's hostname. This matters most on iOS, where
	// RemoteAddress is resolved to a bare IP before the profile is built, so
	// RemoteID is the ONLY value Apple matches against the server cert SAN.
	if data.PublicCertDomain != "" {
		data.RemoteID = data.PublicCertDomain
	} else {
		data.RemoteID = nullStr(localID)
	}
	data.LocalID = nullStr(remoteID)
	data.IKEProposals = proposalsFromColumn(nullStr(ikeProposals))
	data.ESPProposals = proposalsFromColumn(nullStr(espProposals))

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
	// PublicCertDomain was already loaded above from the id-joined interface row;
	// this block has to run HERE (not with the RemoteAddress/RemoteID decision)
	// because it appends the LE chain to data.CACertPEM, which only exists once the
	// cert/CA load above has completed.
	if data.PublicCertDomain != "" {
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

	// Load DNS servers from agent_configurations. Keyed by the agent_id scanned
	// from the id-joined interface row above -- NOT by interface_name, which is
	// ambiguous across a twin (see GetMobileProfileConnectionRow). A source-agent
	// resolver in a twin's profile is unreachable through the twin's tunnel and
	// its address does not match the DoT ServerName (= this interface's own cert
	// domain), so internal DNS would be dead on the clone.
	data.DNSServers = g.loadAgentDNSServers(ctx, agentID)

	// Load internal domain suffixes for SupplementalMatchDomains (iOS)
	data.DomainSuffixes = g.loadDomainSuffixes(ctx)

	return &data, nil
}

// loadAgentDNSServers retrieves the DNS server addresses configured for the
// given agent. Callers must pass the agent that OWNS the interface the profile
// is generated for (a twin's interface_name is not unique across agents).
func (g *Gateway) loadAgentDNSServers(ctx context.Context, agentID string) []string {
	dns, err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetAgentDNSServers(ctx, agentID)
	if err != nil {
		logger.Warning("Failed to load DNS servers for agent %s: %v", agentID, err)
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

// proposalsFromColumn turns the stored proposals into "a,b". The create path
// writes them with pq.Array into a varchar column, which stores the array
// literal {"aes256gcm16-sha384-ecp384"}; the Apple profile parser split that
// on ',' and '-' and fell back to AES-CBC/modp2048, so a custom proposal
// never matched the server (NO_PROPOSAL_CHOSEN on iOS/macOS).
func proposalsFromColumn(v string) string {
	t := strings.TrimSpace(v)
	if !strings.HasPrefix(t, "{") || !strings.HasSuffix(t, "}") {
		return v
	}
	var arr pq.StringArray
	if err := arr.Scan(t); err != nil {
		return v
	}
	return strings.Join(arr, ",")
}

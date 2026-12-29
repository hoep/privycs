package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// Helper Functions
// ============================================================================

func convertIPSecInterfaceToResponse(iface IPSecInterface) IPSecInterfaceResponse {
	return IPSecInterfaceResponse{
		ID:                         iface.ID,
		AgentID:                    iface.AgentID,
		InterfaceName:              iface.InterfaceName,
		InterfaceType:              iface.InterfaceType,
		InterfaceRole:              iface.InterfaceRole,
		InterfaceMode:              iface.InterfaceMode,
		ListenPort:                 iface.ListenPort,
		LocalID:                    iface.LocalID,
		RemoteID:                   iface.RemoteID,
		LocalAddrs:                 iface.LocalAddrs,
		RemoteAddrs:                iface.RemoteAddrs,
		Address:                    iface.Address,
		VirtualIPPool:              iface.VirtualIPPool,
		VirtualIPPoolIPv6:          iface.VirtualIPPoolIPv6,
		LocalTS:                    iface.LocalTS,
		RemoteTS:                   iface.RemoteTS,
		PushDNS:                    iface.PushDNS,
		PushRoutes:                 iface.PushRoutes,
		IKEVersion:                 iface.IKEVersion,
		IKEProposals:               iface.IKEProposals,
		IKELifetime:                iface.IKELifetime,
		DPDDelay:                   iface.DPDDelay,
		DPDTimeout:                 iface.DPDTimeout,
		ESPProposals:               iface.ESPProposals,
		ESPLifetime:                iface.ESPLifetime,
		MobIKE:                     iface.MobIKE,
		Encap:                      iface.Encap,
		AuthMethod:                 iface.AuthMethod,
		CAID:                       iface.CAID,
		LocalCertID:                iface.LocalCertID,
		CAName:                     iface.CAName,
		EAPEnabled:                 iface.EAPEnabled,
		Status:                     iface.Status,
		Autostart:                  iface.Autostart,
		ConnectionCount:            iface.ConnectionCount,
		ConnectedCount:             iface.ConnectedCount,
		OverlayProviderInterfaceID: iface.OverlayProviderInterfaceID,
		OverlayProviderVPNType:     iface.OverlayProviderVPNType,
		OverlayRoutingPolicy:       iface.OverlayRoutingPolicy,
		CreatedAt:                  iface.CreatedAt,
		UpdatedAt:                  iface.UpdatedAt,
	}
}

// resolveIPSecCertPaths looks up certificate and CA names from the DB
// and returns the file paths (e.g., ["my-cert.pem"]) for swanctl config.
// ipsecPublicCertFileNames returns the swanctl x509 / x509ca filenames the
// public (ACME / Let's Encrypt) server cert and its chain are deployed under for
// an apex hostname. Single source of truth shared by the provisioner (which
// deploys the files to the agent) and the start-payload builder (which
// references them in local.certs / local.cacerts) so the two never drift.
func ipsecPublicCertFileNames(apex string) (certFile, chainFile string) {
	base := services.SanitizeCertName(apex + "-ike")
	return base + ".pem", base + "-chain.pem"
}

// applyIPSecServerCertData fills the IKE server-identity + certificate fields of
// an interface start/restart payload.
//
// When the interface has public_cert_domain set it emits a publicly-trusted
// (ACME/LE) RSA server cert with SPLIT auth so Apple's native IKEv2 client
// (which validates the server cert against the system trust store and cannot
// pin a private root) trusts the server: local.certs = the LE cert,
// local.cacerts = the LE chain (the server sends it), remote.cacerts stays the
// self-signed Privycs CLIENT CA (client-cert auth unchanged), send_cert =
// always, and local_id = the apex (the literal cert SAN, also the client's
// remote.id). Otherwise it preserves the legacy self-signed behaviour
// byte-for-byte.
func (g *Gateway) applyIPSecServerCertData(ctx context.Context, data map[string]interface{}, existing *IPSecInterface, interfaceID int, localCerts, caCerts []string) {
	var publicCertDomain sql.NullString
	_ = g.dbManager.GetDB().QueryRowContext(ctx,
		"SELECT public_cert_domain FROM ipsec_interfaces WHERE id = $1", interfaceID).Scan(&publicCertDomain)

	if existing.RemoteID != nil {
		data["remote_id"] = *existing.RemoteID
	}

	if publicCertDomain.Valid && strings.TrimSpace(publicCertDomain.String) != "" {
		apex := strings.TrimSpace(publicCertDomain.String)
		certFile, chainFile := ipsecPublicCertFileNames(apex)
		data["local_certs"] = []string{certFile}
		data["ca_certs"] = []string{chainFile} // LE chain in local block (server sends it)
		if len(caCerts) > 0 {
			data["remote_ca_certs"] = caCerts // Privycs client CA stays for client-cert auth
		}
		data["local_id"] = apex // literal cert SAN; also the client's remote.id
		data["send_cert"] = "always"
		return
	}

	if existing.LocalID != nil {
		data["local_id"] = *existing.LocalID
	}
	if len(localCerts) > 0 {
		data["local_certs"] = localCerts
	}
	if len(caCerts) > 0 {
		data["ca_certs"] = caCerts
		// Constrain peer-config matching to clients signed by this CA (avoids
		// roadwarrior %any interfaces surfacing the wrong server cert to
		// Windows IKEv2, error 13801).
		data["remote_ca_certs"] = caCerts
	}
}

func (g *Gateway) resolveIPSecCertPaths(ctx context.Context, iface *IPSecInterface) (localCerts, caCerts []string) {
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())

	// Resolve local certificate path from local_cert_id
	if iface.LocalCertID != nil {
		certName, err := repo.GetCertificateCommonName(ctx, *iface.LocalCertID)
		if err == nil && certName != "" {
			localCerts = append(localCerts, services.SanitizeCertName(certName)+".pem")
		} else if err != nil {
			logger.Warning("Could not resolve cert name for local_cert_id=%d: %v", *iface.LocalCertID, err)
		}
	}

	// Resolve CA certificate path from ca_id
	if iface.CAID != nil {
		caName, err := repo.GetCertificateAuthorityName(ctx, *iface.CAID)
		if err == nil && caName != "" {
			caCerts = append(caCerts, services.SanitizeCertName(caName)+".pem")
		} else if err != nil {
			logger.Warning("Could not resolve CA name for ca_id=%d: %v", *iface.CAID, err)
		}
	}

	return localCerts, caCerts
}

// autoProvisonIPSecPKI creates a CA, issues a server certificate, deploys both
// to the agent, and links them to the interface. Errors are logged but non-fatal:
// the interface is always created regardless of PKI provisioning outcome.
func (g *Gateway) autoProvisonIPSecPKI(ctx context.Context, agentID, interfaceName string, req *CreateIPSecInterfaceRequest, interfaceID int) {
	org := "Privycs"

	// 1. Generate CA certificate and key. A deleted interface leaves its CA
	// behind (ipsec_ca_agent_name_unique), and re-creating an interface of
	// the same name used to fail here silently, leaving it without any
	// certificate. The old CA is NOT reused: the deleted interface's client
	// certificates were issued by it and would be accepted again. A fresh
	// CA gets a unique name instead.
	caName := interfaceName + "-CA"
	var existingCAID int
	if err := repository.NewIPSecSQL(g.dbManager.GetDB()).FindCAIDByAgentAndNameRow(ctx, agentID, caName).Scan(&existingCAID); err == nil {
		caName = fmt.Sprintf("%s-CA-%d", interfaceName, interfaceID)
	}
	caReq := &CreateIPSecCARequest{
		AgentID:      agentID,
		Name:         caName,
		CommonName:   interfaceName + " IPSec CA",
		Organization: &org,
		KeyType:      "rsa",
		KeySize:      4096,
		ValidityDays: 3650,
	}
	certPEM, keyPEM, err := generateIPSecCACertKeyPair(caReq)
	if err != nil {
		logger.Warning("Auto-PKI: failed to generate CA for interface %s: %v", interfaceName, err)
		return
	}
	caReq.CACertificate = certPEM
	caReq.CAKey = keyPEM

	// 2. Store CA in database
	ca, err := g.createIPSecCA(ctx, caReq)
	if err != nil {
		logger.Warning("Auto-PKI: failed to create CA in DB for interface %s: %v", interfaceName, err)
		return
	}
	logger.Info("Auto-PKI: created CA %q (id=%d) for interface %s", ca.Name, ca.ID, interfaceName)

	// 3. Deploy CA certificate to agent (fire-and-forget)
	if deployErr := g.deployIPSecCAToAgent(agentID, ca.ID, ca.Name, certPEM); deployErr != nil {
		logger.Warning("Auto-PKI: failed to deploy CA to agent (can retry later): %v", deployErr)
	}

	// 4.-7. Issue, store, deploy and link the server certificate.
	g.issueIPSecInterfaceServerCert(ctx, agentID, interfaceName, req, interfaceID, ca, certPEM, keyPEM)
}

// issueIPSecInterfaceServerCert issues a new IPsec interface's server
// certificate from ca (caCertPEM/caKeyPEM are its certificate and plain key),
// stores it, deploys it to the site and links CA and certificate to the
// interface. Shared by the automatic PKI and a CA chosen in the wizard.
// Failures are logged; the interface then stays linked to the CA only.
func (g *Gateway) issueIPSecInterfaceServerCert(ctx context.Context, agentID, interfaceName string, req *CreateIPSecInterfaceRequest, interfaceID int, ca *IPSecCertificateAuthority, caCertPEM, caKeyPEM string) {
	serial, err := g.getAndIncrementCASerial(ctx, ca.ID)
	if err != nil {
		logger.Warning("Auto-PKI: failed to get serial for CA %d: %v", ca.ID, err)
		// Still link the CA even without a server cert
		g.linkCertToInterface(ctx, interfaceID, ca.ID, 0)
		return
	}

	certReq := &CreateIPSecCertificateRequest{
		CAID:                  ca.ID,
		CommonName:            interfaceName + "-server",
		CertificateType:       "server",
		ValidityDays:          365,
		SubjectAltNames:       buildSANsFromInterface(req),
		CRLDistributionPoints: ca.CRLDistributionPoints,
	}

	serverCertPEM, serverKeyPEM, err := generateIPSecCertKeyPair(caCertPEM, caKeyPEM, certReq, serial)
	if err != nil {
		logger.Warning("Auto-PKI: failed to generate server cert for interface %s: %v", interfaceName, err)
		g.linkCertToInterface(ctx, interfaceID, ca.ID, 0)
		return
	}

	// Store the server certificate in the database
	cert, err := g.createIPSecCertificate(ctx, certReq, serverCertPEM, serverKeyPEM)
	if err != nil {
		logger.Warning("Auto-PKI: failed to create server cert in DB for interface %s: %v", interfaceName, err)
		g.linkCertToInterface(ctx, interfaceID, ca.ID, 0)
		return
	}
	logger.Info("Auto-PKI: issued server cert %q (id=%d) for interface %s", cert.CommonName, cert.ID, interfaceName)

	// Deploy server cert and key to agent (fire-and-forget)
	if deployErr := g.deployIPSecCertToAgent(agentID, cert.ID, certReq.CommonName, serverCertPEM, serverKeyPEM); deployErr != nil {
		logger.Warning("Auto-PKI: failed to deploy server cert to agent (can retry later): %v", deployErr)
	}

	// Link CA and cert to the interface
	g.linkCertToInterface(ctx, interfaceID, ca.ID, cert.ID)
}

// buildSANsFromInterface extracts Subject Alternative Names from the interface request.
// If LocalID is set, it is added as a SAN (IP or DNS name).
func buildSANsFromInterface(req *CreateIPSecInterfaceRequest) []string {
	var sans []string
	if req.LocalID != nil && *req.LocalID != "" {
		sans = append(sans, *req.LocalID)
	}
	return sans
}

// linkCertToInterface updates the interface's ca_id and optionally local_cert_id.
func (g *Gateway) linkCertToInterface(ctx context.Context, interfaceID, caID, certID int) {
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())
	if certID > 0 {
		if err := repo.SetInterfaceCAAndCert(ctx, interfaceID, caID, certID); err != nil {
			logger.Warning("Auto-PKI: failed to link ca_id=%d cert_id=%d to interface %d: %v", caID, certID, interfaceID, err)
		}
	} else {
		if err := repo.SetInterfaceCA(ctx, interfaceID, caID); err != nil {
			logger.Warning("Auto-PKI: failed to link ca_id=%d to interface %d: %v", caID, interfaceID, err)
		}
	}
}

func (g *Gateway) logIPSecControlEvent(agentID, interfaceName, action string, r *http.Request, success bool, details string) {
	err := repository.NewIPSecSQL(g.dbManager.GetDB()).InsertControlEvent(
		r.Context(), agentID, interfaceName, action, success, details,
		r.UserAgent(), r.RemoteAddr,
	)
	if err != nil {
		logger.Warning("Failed to log IPSec control event: %v", err)
	}
}

// resolveIPSecPoolDNS returns the DNS servers for an IPSec interface pool.
// It ensures the agent's own DNS IP (dns_ipv4_primary from agent_configurations)
// is always included as the first entry, so VPN clients can resolve internal
// domains (e.g. *.privycs.internal) served by CoreDNS/dnsmasq on the agent.
// If the interface has explicit push_dns configured, those are appended after.
// Otherwise falls back to upstream_servers from dns_configurations.
func (g *Gateway) resolveIPSecPoolDNS(ctx context.Context, pushDNS []string, agentID string) []string {
	// Load the agent's own DNS IP (where CoreDNS/dnsmasq runs)
	var agentDNSIP string
	if g.dbManager != nil {
		dnsPrimary, err := repository.NewAgentSQL(g.dbManager.GetDB()).GetDNSIPv4Primary(ctx, agentID)
		if err == nil && dnsPrimary.Valid && dnsPrimary.String != "" {
			agentDNSIP = dnsPrimary.String
		}
	}

	var result []string

	// Agent DNS IP first — ensures internal domain resolution works
	if agentDNSIP != "" {
		result = append(result, agentDNSIP)
	}

	if len(pushDNS) > 0 {
		// Append explicit push_dns, skip duplicates of agentDNSIP
		for _, dns := range pushDNS {
			if dns != agentDNSIP {
				result = append(result, dns)
			}
		}
		if len(result) > 0 {
			return result
		}
		return pushDNS
	}

	// Fallback: load upstream DNS servers from agent's DNS configuration
	dnsRepo := NewDNSRepository(g.dbManager.GetDB())
	dnsConfig, err := dnsRepo.GetDNSConfigByAgentID(ctx, agentID)
	if err != nil {
		logger.Debug("Failed to load DNS config for agent %s (IPSec DNS fallback): %v", agentID, err)
		if len(result) > 0 {
			return result
		}
		return nil
	}
	if dnsConfig != nil && len(dnsConfig.UpstreamServers) > 0 {
		for _, dns := range dnsConfig.UpstreamServers {
			if dns != agentDNSIP {
				result = append(result, dns)
			}
		}
		logger.Info("IPSec DNS for agent %s: %v", agentID, result)
	}

	if len(result) > 0 {
		return result
	}
	return nil
}

// resolveIPSecPoolDNSDomains returns the internal domain suffixes from global DNS settings.
// These are pushed to VPN clients as IKEv2 INTERNAL_DNS_DOMAIN (attribute 25),
// which tells iOS/macOS system resolver (getaddrinfo, used by ping/Safari)
// which domains to resolve via VPN DNS. Without attribute 25, iOS ignores
// VPN-pushed DNS for the system resolver even with IncludeAllNetworks=true.
func (g *Gateway) resolveIPSecPoolDNSDomains(ctx context.Context) []string {
	if g.dbManager == nil {
		return nil
	}
	settings, err := GetGlobalDNSSettings(ctx, g.dbManager.GetDB())
	if err != nil {
		logger.Warning("Failed to load global DNS settings for IPSec pool domains: %v", err)
		return nil
	}
	if len(settings.DomainSuffixes) > 0 {
		return settings.DomainSuffixes
	}
	if settings.DomainSuffix != "" {
		return []string{settings.DomainSuffix}
	}
	return nil
}

// resolveIPv6Pool returns the explicit IPv6 pool if provided, otherwise auto-generates from IPv4.
func resolveIPv6Pool(explicitIPv6 *string, ipv4Pool *string) string {
	if explicitIPv6 != nil && *explicitIPv6 != "" {
		return *explicitIPv6
	}
	return services.GenerateIPv6PoolFromIPv4Ptr(ipv4Pool)
}

// generateIPv6PoolFromIPv4 + generateIPv6PoolFromIPv4Ptr moved to
// internal/gateway/services.GenerateIPv6PoolFromIPv4(Ptr).

// ============================================================================
// SERVER-SIDE TRAFFIC SELECTOR NARROWING
// ============================================================================

// buildIPSecConnectionTSOverrides queries all connections on an interface that have
// bypass networks and computes per-identity local_ts overrides (CIDR complement).
// This enables server-side TS narrowing: when a client with bypass networks connects,
// strongSwan responds with narrowed TS instead of 0.0.0.0/0, so the client only
// installs routes for non-bypass traffic. This works across ALL platforms.
//
// For certificate-based clients, TWO bypass blocks are generated per connection:
//   - One with the email-format identity (e.g., "user@privycs.com") for Linux/iOS
//   - One with the Subject DN identity (e.g., "O=Privycs, CN=user") for Windows
//
// Windows IKEv2 with MachineCertificate auth sends the certificate's Subject DN as
// the IKE identity, while Linux strongSwan sends the explicitly configured local.id
// (email format). Both must match a bypass connection block for TS narrowing to work.
//
// The site writes its connection file from the result, so what could not be
// read is an error: without its override a client tunnels excluded networks.
func (g *Gateway) buildIPSecConnectionTSOverrides(ctx context.Context, interfaceID int) ([]map[string]interface{}, error) {
	db := g.dbManager.GetDB()

	// Query all connections for this interface that have bypass networks enabled.
	// For each, compute per-identity local_ts overrides (CIDR complement).
	type connOverride struct {
		ConnectionID int
		RemoteID     string
		CertID       sql.NullInt64
	}
	var connections []connOverride
	rows, err := repository.NewIPSecSQL(db).QueryConnectionsWithBypassNetworksByInterfaceID(ctx, interfaceID)
	if err = readRows(rows, err, func() error {
		var co connOverride
		if err := rows.Scan(&co.ConnectionID, &co.RemoteID, &co.CertID); err != nil {
			return err
		}
		connections = append(connections, co)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("connections with bypass networks of interface %d: %w", interfaceID, err)
	}

	if len(connections) == 0 {
		return nil, nil
	}

	// Resolve the pool DNS servers for this interface so we can ensure they're always
	// reachable through the tunnel, even if their subnets are configured as bypass networks.
	var poolDNSServers []string
	ifacePushDNS, ifaceAgentID, ifaceV6Pool, err := repository.NewIPSecSQL(db).GetInterfacePoolDNSAndAgent(ctx, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("DNS and address pool of interface %d: %w", interfaceID, err)
	}
	poolDNSServers = g.resolveIPSecPoolDNS(ctx, ifacePushDNS, ifaceAgentID)
	// Interface has v6 reachability iff a v6 virtual-IP pool is configured.
	// Used below to decide whether to advertise blanket ::/0 as a v6 SA
	// when the connection has no v6 excludes: pointless (and harmful) on
	// interfaces without v6 egress because the client tunnels every v6
	// packet into a v6-less server, black-holing all IPv6 traffic.
	interfaceHasV6 := ifaceV6Pool.Valid && strings.TrimSpace(ifaceV6Pool.String) != ""

	var overrides []map[string]interface{}
	for _, conn := range connections {
		// Load EXCLUDED networks (network_type='excluded') for per-connection
		// swanctl override. These shrink the child SA's local_ts to the
		// CIDR complement so the IKE client doesn't tunnel them — equivalent
		// to the "exclude from VPN" semantic on the client side. Bypass-type
		// networks are server-side only and must not narrow the SA's
		// local_ts; including them here would make the client refuse to
		// tunnel LAN-targeted packets, breaking LAN-via-VPN access
		// (observed 2026-05-06).
		excludedNetworks, err := g.getIPSecExcludedNetworkStrings(ctx, conn.ConnectionID)
		if err != nil {
			return nil, fmt.Errorf("excluded networks of connection %d: %w", conn.ConnectionID, err)
		}
		if len(excludedNetworks) == 0 {
			continue
		}

		// Separate v4 and v6 excludes so each family is complemented from
		// its own full range. Previously the v6 family was always blanket
		// ::/0, sending every IPv6 packet on the client into the tunnel
		// regardless of the user's exclude list — the four v6 entries
		// (example per-site prefixes: /64, /64, /56,
		// /56) were carried as iOS ExcludedRoutes only, but the server-side
		// SA still advertised ::/0 so non-iOS clients tunneled them.
		var v4Excludes, v6Excludes []string
		for _, n := range excludedNetworks {
			t := strings.TrimSpace(n)
			if t == "" {
				continue
			}
			if strings.Contains(t, ":") {
				v6Excludes = append(v6Excludes, t)
			} else {
				v4Excludes = append(v4Excludes, t)
			}
		}

		// IPv4 complement (existing behaviour)
		var localTS []string
		if len(v4Excludes) > 0 {
			complementIPv4 := services.ComputeIPv4ComplementCIDRs(v4Excludes)
			localTS = append(localTS, complementIPv4...)
		} else {
			localTS = append(localTS, "0.0.0.0/0")
		}

		// IPv6 complement (mirror of the v4 path — was missing). When the
		// connection has v6 excludes, narrow ::/0 to the complement;
		// otherwise advertise blanket ::/0 only if the interface itself has
		// v6 egress (a v6 virtual-IP pool). On v4-only interfaces, omit the
		// v6 TS entry entirely — clients fall back to native v6 because no
		// SA matches, instead of black-holing every v6 packet into a tunnel
		// the server cannot route out.
		if len(v6Excludes) > 0 {
			complementIPv6 := services.SubtractMultipleCIDRs("::/0", v6Excludes)
			localTS = append(localTS, complementIPv6...)
		} else if interfaceHasV6 {
			localTS = append(localTS, "::/0")
		}

		// Include pool DNS server IPs as host routes so DNS stays reachable
		// even when its subnet was excluded from the tunnel. /32 for IPv4,
		// /128 for IPv6 — the latter was missing, so v6 DNS resolved
		// through the wrong path whenever its /64 was in the exclude list.
		for _, dnsIP := range poolDNSServers {
			ip := strings.TrimSpace(dnsIP)
			if ip == "" {
				continue
			}
			if strings.Contains(ip, ":") {
				localTS = append(localTS, ip+"/128")
			} else {
				localTS = append(localTS, ip+"/32")
			}
		}

		logger.Debug("IPSec TS override for '%s': %d excluded (v4=%d, v6=%d) -> %d CIDRs",
			conn.RemoteID, len(excludedNetworks), len(v4Excludes), len(v6Excludes), len(localTS))

		// Override 1: Email-format identity (for Linux/iOS strongSwan clients)
		override := map[string]interface{}{
			"remote_id": conn.RemoteID,
			"local_ts":  localTS,
		}
		overrides = append(overrides, override)

		// Override 2: Subject DN identity (for Windows MachineCertificate clients).
		// Windows IKEv2 sends the certificate Subject DN as the IKE identity,
		// e.g., "O=Privycs, CN=workstation-shielded" instead of the email SAN.
		// Windows only honors FIRST TS entry, so use 0.0.0.0/0
		// (full tunnel at IPsec level, split routing via OS routes).
		if conn.CertID.Valid && conn.CertID.Int64 > 0 {
			subjectDN := g.extractCertSubjectDN(ctx, int(conn.CertID.Int64))
			if subjectDN != "" && subjectDN != conn.RemoteID {
				dnOverride := map[string]interface{}{
					"remote_id": subjectDN,
					"local_ts":  []string{"0.0.0.0/0", "::/0"},
				}
				overrides = append(overrides, dnOverride)
				logger.Debug("IPSec TS override (DN/Windows) for '%s': 2 TS entries",
					subjectDN)
			}
		}
	}

	return overrides, nil
}

// extractCertSubjectDN loads a certificate by ID and returns its Subject DN in the
// format strongSwan uses for identity matching (e.g., "O=Privycs, CN=name").
func (g *Gateway) extractCertSubjectDN(ctx context.Context, certID int) string {
	certPEM, err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetCertificatePEM(ctx, certID)
	if err != nil || certPEM == "" {
		return ""
	}

	cert, err := parsePEMCertificate(certPEM)
	if err != nil {
		return ""
	}

	// Build the DN in the same format strongSwan reports: "O=Org, CN=Name"
	// strongSwan uses forward-order (root-to-leaf) with comma-space separator.
	var parts []string
	if len(cert.Subject.Country) > 0 {
		parts = append(parts, "C="+cert.Subject.Country[0])
	}
	if len(cert.Subject.Organization) > 0 {
		parts = append(parts, "O="+cert.Subject.Organization[0])
	}
	if len(cert.Subject.OrganizationalUnit) > 0 {
		parts = append(parts, "OU="+cert.Subject.OrganizationalUnit[0])
	}
	if cert.Subject.CommonName != "" {
		parts = append(parts, "CN="+cert.Subject.CommonName)
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ", ")
}

// regenerateIPSecInterfaceConfig triggers a swanctl config regeneration on the agent
// with updated TS overrides. Called when bypass networks change while the interface is running.
func (g *Gateway) regenerateIPSecInterfaceConfig(ctx context.Context, interfaceID int) {
	// Started as a goroutine from request handlers: the work must not end
	// with the request.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
	defer cancel()

	existing, err := g.getIPSecInterfaceByID(ctx, interfaceID)
	if err != nil {
		logger.Warning("regenerateIPSecInterfaceConfig: failed to load interface %d: %v", interfaceID, err)
		return
	}

	if existing.Status != "active" {
		// Interface not running, no need to regenerate
		return
	}

	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		logger.Warning("regenerateIPSecInterfaceConfig: agent not connected for interface %d", interfaceID)
		return
	}

	// Resolve certs (needed for config regeneration)
	localCerts, caCerts := g.resolveIPSecCertPaths(ctx, existing)

	// Build the same start data as HandleStartIPSecInterface
	startData := map[string]interface{}{
		"interface_name": existing.InterfaceName,
		"interface_id":   interfaceID,
		"interface_type": existing.InterfaceType,
		"create_config":  true,
		"auth_method":    existing.AuthMethod,
	}
	g.applyIPSecServerCertData(ctx, startData, existing, existing.ID, localCerts, caCerts)
	if existing.VirtualIPPool != nil {
		startData["pool_name"] = existing.InterfaceName + "-pool"
		startData["pool_addrs"] = *existing.VirtualIPPool
		startData["server_address"], _, _ = strings.Cut(ptrToString(existing.Address), "/")
		// Prefer DB-configured IPv6 pool (see other start path for full
		// rationale; this third copy exists for the autostart code path).
		if existing.VirtualIPPoolIPv6 != nil && *existing.VirtualIPPoolIPv6 != "" {
			startData["pool_addrs_ipv6"] = *existing.VirtualIPPoolIPv6
		} else if ipv6Pool := services.GenerateIPv6PoolFromIPv4(*existing.VirtualIPPool); ipv6Pool != "" {
			startData["pool_addrs_ipv6"] = ipv6Pool
		}
	}
	if poolDNS := g.resolveIPSecPoolDNS(ctx, existing.PushDNS, existing.AgentID); len(poolDNS) > 0 {
		startData["pool_dns"] = poolDNS
	}
	if dnsDomains := g.resolveIPSecPoolDNSDomains(ctx); len(dnsDomains) > 0 {
		startData["pool_dns_domains"] = dnsDomains
	}
	if len(existing.IKEProposals) > 0 {
		startData["ike_proposals"] = existing.IKEProposals
	}
	if len(existing.ESPProposals) > 0 {
		startData["esp_proposals"] = existing.ESPProposals
	}
	if len(existing.LocalAddrs) > 0 {
		startData["local_addrs"] = existing.LocalAddrs
	}
	if len(existing.RemoteAddrs) > 0 {
		startData["remote_addrs"] = existing.RemoteAddrs
	}
	if len(existing.LocalTS) > 0 {
		startData["local_ts"] = existing.LocalTS
	}
	// Default local_ts = full-tunnel (0.0.0.0/0, ::/0). push_routes is
	// reserved for client-side route injection, NOT local_ts narrowing.
	// See HandleStartIPSecInterface for the full reasoning.
	if _, hasLocalTS := startData["local_ts"]; !hasLocalTS {
		localTS := []string{"0.0.0.0/0"}
		if existing.VirtualIPPoolIPv6 != nil && strings.TrimSpace(*existing.VirtualIPPoolIPv6) != "" {
			localTS = append(localTS, "::/0")
		}
		startData["local_ts"] = localTS
	}
	if len(existing.RemoteTS) > 0 {
		startData["remote_ts"] = existing.RemoteTS
	}
	if existing.MobIKE != nil && *existing.MobIKE {
		startData["mobike"] = true
	}
	if existing.Encap != nil && *existing.Encap {
		startData["encap"] = true
	}
	if existing.EAPEnabled {
		startData["eap_enabled"] = true
		eapUsers, err := g.getIPSecEAPUsers(ctx, interfaceID)
		if err != nil {
			logger.Error("IPSec interface %s keeps its current configuration: %v", existing.InterfaceName, err)
			return
		}
		if len(eapUsers) > 0 {
			var users []map[string]string
			for _, u := range eapUsers {
				users = append(users, map[string]string{
					"username": u.Username,
					"password": u.PasswordEncrypted,
				})
			}
			startData["eap_users"] = users
		}
	}

	// Add TS overrides
	connectionOverrides, err := g.buildIPSecConnectionTSOverrides(ctx, interfaceID)
	if err != nil {
		logger.Error("IPSec interface %s keeps its current configuration: %v", existing.InterfaceName, err)
		return
	}
	if len(connectionOverrides) > 0 {
		startData["connection_overrides"] = connectionOverrides
	}

	msg := GatewayMessage{
		Type:      "ipsec_start_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      startData,
	}

	logger.Info("Regenerating IPSec config for interface %s (bypass network change, %d TS overrides)", existing.InterfaceName, len(connectionOverrides))
	_, err = g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Warning("Failed to regenerate IPSec config for interface %s: %v", existing.InterfaceName, err)
	}
}

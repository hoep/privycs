package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WIREGUARD CLIENT CONFIG API
// ============================================================================
//
// This API provides complete client configuration data including decrypted
// private keys for WireGuard client setup.
//
// SECURITY: Admin authentication required
// COMPLIANCE: CLAUDE.md - Private key encryption/decryption handled securely

// ClientConfigData contains all data needed for WireGuard client configuration
type ClientConfigData struct {
	// Peer configuration
	PeerID         string  `json:"peer_id"`
	PeerName       string  `json:"peer_name"`
	PeerType       string  `json:"peer_type"`        // client or router
	PeerPrivateKey string  `json:"peer_private_key"` // Decrypted for client use
	PeerPublicKey  string  `json:"peer_public_key"`
	PeerAddress    string  `json:"peer_address"`            // WireGuard interface IP (wg_interface_ip or derived from allowed_ips)
	PresharedKey   *string `json:"preshared_key,omitempty"` // Decrypted if present

	// Network configuration
	AllowedIPs     string `json:"allowed_ips"`               // For backwards compatibility (client peers)
	PeerNetworks   string `json:"peer_networks,omitempty"`   // Networks behind peer (for server config)
	ServerNetworks string `json:"server_networks,omitempty"` // Networks behind server (for peer config AllowedIPs)

	// Server configuration
	ServerPublicKey string `json:"server_public_key"`
	ServerEndpoint  string `json:"server_endpoint"`
	ServerPort      int    `json:"server_port"`

	// Interface configuration
	InterfaceID   int    `json:"interface_id"`
	InterfaceName string `json:"interface_name"`
	DNS           string `json:"dns,omitempty"`

	// Optional settings
	PersistentKeepalive int `json:"persistent_keepalive"`
	MTU                 int `json:"mtu,omitempty"`

	// Endpoint route protection: resolved endpoint IP for PostUp host route.
	// Prevents routing loop when split-tunnel AllowedIPs cover the endpoint IP.
	// Safe to include always - a /32 host route for the endpoint never hurts.
	EndpointRouteIP string `json:"endpoint_route_ip,omitempty"`

	// AmneziaWG obfuscation. ObfuscationEnabled signals the parent interface
	// runs awg-quick; ObfuscationConfigLines is the pre-rendered `Jc = 7`,
	// `Jmin = 16`, ... block that must be appended to the [Interface] section
	// for AWG clients (Jc/Jmin/Jmax already merged from per-peer override on
	// top of interface defaults). Empty when the parent is vanilla-WG so the
	// frontend's configContent stays byte-identical to pre-AWG output.
	ObfuscationEnabled     bool   `json:"obfuscation_enabled"`
	ObfuscationConfigLines string `json:"obfuscation_config_lines,omitempty"`
}

// handleGetPeerClientConfig returns complete client configuration data
// reHomePeerIPsToInterface rewrites each host IP (/32, /128) so its
// network prefix matches the parent interface's subnet, preserving the
// host octet / IPv6 suffix. Defense against stranded clone addressing:
// the transform mirrors the migration service's extractSubnetPrefix /
// extractIPv6Prefix REPLACE logic byte-for-byte and is a no-op when the
// prefixes already match (the normal case).
func reHomePeerIPsToInterface(peerIPs []string, interfaceAddress, peerName string) []string {
	var ifV4Prefix, ifV6Prefix string
	for _, a := range strings.Split(interfaceAddress, ",") {
		a = strings.TrimSpace(a)
		if strings.Contains(a, ":") {
			if ifV6Prefix == "" {
				ifV6Prefix = extractIPv6Prefix(a)
			}
		} else if ifV4Prefix == "" {
			ifV4Prefix = extractSubnetPrefix(a)
		}
	}
	out := make([]string, 0, len(peerIPs))
	for _, ip := range peerIPs {
		fixed := ip
		if strings.Contains(ip, ":") {
			if ifV6Prefix != "" {
				if op := extractIPv6Prefix(ip); op != "" && op != ifV6Prefix {
					fixed = strings.Replace(ip, op, ifV6Prefix, 1)
					logger.Warning("[ClientConfig] re-homed stranded IPv6 peer addr for %s: %s -> %s", peerName, ip, fixed)
				}
			}
		} else if ifV4Prefix != "" {
			if op := extractSubnetPrefix(ip); op != "" && op != ifV4Prefix {
				fixed = strings.Replace(ip, op, ifV4Prefix, 1)
				logger.Warning("[ClientConfig] re-homed stranded IPv4 peer addr for %s: %s -> %s", peerName, ip, fixed)
			}
		}
		out = append(out, fixed)
	}
	return out
}

func (g *Gateway) handleGetPeerClientConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerIDStr := vars["peer_id"]

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Query peer with interface details AND agent endpoint configuration.
	// AmneziaWG fields (obfuscation_enabled, obfuscation_config,
	// obfuscation_overrides) come along so the .conf the client downloads
	// includes the Jc/Jmin/Jmax/S/H lines when the parent interface is
	// running awg-quick. Without these the downloaded conf is vanilla WG
	// even on AWG interfaces — peer connects without DPI bypass.
	query := `
		SELECT
			p.id,
			p.peer_name,
			p.peer_type,
			p.private_key_encrypted,
			p.public_key,
			p.allowed_ips,
			p.wg_interface_ip,
			p.peer_networks,
			p.server_networks,
			p.preshared_key_encrypted,
			p.persistent_keepalive,
			p.obfuscation_overrides,
			i.id as interface_id,
			i.interface_name,
			i.address as interface_address,
			i.public_key as server_public_key,
			i.listen_port,
			i.dns,
			i.agent_id,
			i.interface_role,
			COALESCE(i.obfuscation_enabled, false),
			i.obfuscation_config,
			ac.public_fqdn,
			ac.public_ipv4,
			ac.public_ipv6,
			ac.endpoint_preference,
			ac.dns_ipv4_primary,
			ac.dns_ipv4_secondary,
			ac.dns_ipv6_primary,
			ac.dns_ipv6_secondary
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN agent_configurations ac ON i.agent_id = ac.agent_id
		WHERE p.id = $1
	`

	var config ClientConfigData
	var privateKeyEncrypted *string
	var presharedKeyEncrypted *string
	var wgInterfaceIP *string
	var peerNetworks *string
	var serverNetworks *string
	var interfaceAddress *string
	var dns *string
	var agentID string
	var interfaceRole *string
	var publicFQDN *string
	var publicIPv4 *string
	var publicIPv6 *string
	var endpointPreference *string
	var dnsIPv4Primary *string
	var dnsIPv4Secondary *string
	var dnsIPv6Primary *string
	var dnsIPv6Secondary *string
	// AWG: peer per-peer overrides JSONB + interface defaults JSONB. Both
	// can be nil for vanilla-WG interfaces; the merge helper below
	// short-circuits to "no AWG block" in that case.
	var peerObfuscationOverridesJSON []byte
	var interfaceObfuscationConfigJSON []byte

	err := db.QueryRowContext(ctx, query, peerIDStr).Scan(
		&config.PeerID,
		&config.PeerName,
		&config.PeerType,
		&privateKeyEncrypted,
		&config.PeerPublicKey,
		&config.AllowedIPs,
		&wgInterfaceIP,
		&peerNetworks,
		&serverNetworks,
		&presharedKeyEncrypted,
		&config.PersistentKeepalive,
		&peerObfuscationOverridesJSON,
		&config.InterfaceID,
		&config.InterfaceName,
		&interfaceAddress,
		&config.ServerPublicKey,
		&config.ServerPort,
		&dns,
		&agentID,
		&interfaceRole,
		&config.ObfuscationEnabled,
		&interfaceObfuscationConfigJSON,
		&publicFQDN,
		&publicIPv4,
		&publicIPv6,
		&endpointPreference,
		&dnsIPv4Primary,
		&dnsIPv4Secondary,
		&dnsIPv6Primary,
		&dnsIPv6Secondary,
	)

	if err != nil {
		logger.Error("Failed to fetch peer config: %v", err)
		respondWithError(w, http.StatusNotFound, "peer not found", nil)
		return
	}

	// Set PeerAddress from allowed_ips (peers do NOT have wg_interface_ip)
	// PeerAddress = ALL peer IPs (both IPv4 and IPv6) from allowed_ips
	// Example: "10.100.110.5/32, fd42:42:42::5/128"
	if config.AllowedIPs != "" {
		// Extract ONLY host IPs (e.g., /32 for IPv4, /128 for IPv6) from allowed_ips
		// Exclude network ranges (e.g., 10.100.0.0/16) which are used for routing
		parts := strings.Split(config.AllowedIPs, ",")
		var peerIPs []string
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			// Include only /32 (IPv4 host) or /128 (IPv6 host) addresses
			if strings.HasSuffix(trimmed, "/32") || strings.HasSuffix(trimmed, "/128") {
				peerIPs = append(peerIPs, trimmed)
			}
		}
		// Defense-in-depth: re-home the client's tunnel Address into the
		// PARENT INTERFACE subnet. A clone whose peer-subnet remap did not
		// take (historical migration ordering bug) can leave allowed_ips
		// stranded in the SOURCE interface's subnet. The server interface
		// conf masks this, but the client would receive an Address outside
		// the interface subnet and never route. No-op when already aligned.
		if interfaceAddress != nil && *interfaceAddress != "" && len(peerIPs) > 0 {
			peerIPs = reHomePeerIPsToInterface(peerIPs, *interfaceAddress, config.PeerName)
		}
		if len(peerIPs) > 0 {
			config.PeerAddress = strings.Join(peerIPs, ", ")
		}
	}

	// Set network fields
	if peerNetworks != nil {
		config.PeerNetworks = *peerNetworks
	}

	// Check interface role
	isOverlayClient := interfaceRole != nil && *interfaceRole == "overlay_clients"

	// Set MTU based on interface role:
	// - overlay_clients (shielded): 1340 (double WireGuard encapsulation: 1500 - 60 - 60 - 40 headroom)
	// - normal clients: 1420 (single WireGuard encapsulation: 1500 - 80)
	if isOverlayClient {
		config.MTU = 1340
	} else {
		config.MTU = 1420
	}

	// Read server_networks from the peer record (wireguard_peers.server_networks field)
	// This is used for AllowedIPs in client config (networks reachable through server)
	var serverNetworksField string
	if serverNetworks != nil && *serverNetworks != "" {
		serverNetworksField = *serverNetworks
	}

	// For overlay_clients ONLY: Read bypass_networks from peer_bypass_networks table
	// These are networks that should NOT go through the VPN exit (server-side routing)
	var bypassNetworksFromTable string
	if isOverlayClient {
		rows, err := db.QueryContext(ctx, `
			SELECT network::text
			FROM peer_bypass_networks
			WHERE peer_id = $1 AND enabled = true
			ORDER BY priority DESC, network ASC
		`, peerIDStr)
		if err != nil {
			logger.Error("Failed to query bypass networks for overlay client %s: %v", peerIDStr, err)
		} else {
			defer rows.Close()
			var networks []string
			for rows.Next() {
				var network string
				if err := rows.Scan(&network); err != nil {
					logger.Error("Failed to scan bypass network: %v", err)
					continue
				}
				networks = append(networks, network)
			}
			if len(networks) > 0 {
				bypassNetworksFromTable = strings.Join(networks, ", ")
				logger.Info("[ClientConfig] Overlay client %s has bypass networks: %s", config.PeerName, bypassNetworksFromTable)
			}
		}
	}

	config.ServerNetworks = serverNetworksField

	// CLIENT CONFIG AllowedIPs LOGIC:
	// - For router peers: Use server_networks field as AllowedIPs (networks behind server)
	// - For overlay_clients peers:
	//   - If server_networks is set: Use as split-tunnel (only these networks through VPN-Exit)
	//   - If server_networks is empty: Full tunnel (0.0.0.0/0, ::/0)
	//   - Note: peer_bypass_networks are for SERVER-SIDE routing (IP rules), NOT client AllowedIPs
	// - For other client peers (server/standard): Use server_networks field if set, otherwise full tunnel

	ifAddr := ""
	if interfaceAddress != nil {
		ifAddr = *interfaceAddress
	}
	config.AllowedIPs = ComputeWGClientAllowedIPsBase(config.PeerType, isOverlayClient, serverNetworksField, ifAddr)
	if config.PeerType == "router" && config.AllowedIPs != "" && config.ServerNetworks == "" {
		// Router fallback case: when ComputeWGClientAllowedIPsBase derives
		// AllowedIPs from interfaceAddress (because server_networks was empty),
		// also mirror the value into ServerNetworks for the rest of the config
		// generator to surface in the response and downstream UI.
		config.ServerNetworks = config.AllowedIPs
		logger.Info("[ClientConfig] Router peer %s using interface fallback for AllowedIPs: %s", config.PeerName, config.AllowedIPs)
	} else if config.AllowedIPs != "" {
		logger.Info("[ClientConfig] Peer %s AllowedIPs computed: %s", config.PeerName, config.AllowedIPs)
	}

	// Apply excluded networks (peer_bypass_networks with network_type='excluded')
	// to whatever AllowedIPs has been computed above — works for full-tunnel,
	// split-tunnel, or any mixed configuration. The previous strict equality
	// check (config.AllowedIPs == "0.0.0.0/0, ::/0") silently dropped excluded
	// networks for split-tunnel peers; applyExcludedNetworksToAllowedIPs now
	// subtracts per-family from each existing prefix in the AllowedIPs list.
	if config.PeerType != "router" {
		excludedRows, err := db.QueryContext(ctx, `
			SELECT network::text
			FROM peer_bypass_networks
			WHERE peer_id = $1 AND network_type = 'excluded' AND enabled = true
			ORDER BY network ASC
		`, peerIDStr)
		if err != nil {
			logger.Error("Failed to query excluded networks for peer %s: %v", peerIDStr, err)
		} else {
			defer excludedRows.Close()
			var excludedCIDRs []string
			for excludedRows.Next() {
				var network string
				if err := excludedRows.Scan(&network); err != nil {
					logger.Error("Failed to scan excluded network: %v", err)
					continue
				}
				excludedCIDRs = append(excludedCIDRs, network)
			}
			if len(excludedCIDRs) > 0 {
				config.AllowedIPs = applyExcludedNetworksToAllowedIPs(config.AllowedIPs, excludedCIDRs)
				logger.Info("[ClientConfig] Excluded %d networks from AllowedIPs for peer %s: %s",
					len(excludedCIDRs), config.PeerName, strings.Join(excludedCIDRs, ", "))
			}
		}
	}

	// Determine server endpoint based on agent configuration
	serverEndpoint := determineEndpoint(publicFQDN, publicIPv4, publicIPv6, endpointPreference)
	if serverEndpoint == "" {
		// Fallback to request host if no agent endpoint configured
		serverEndpoint = r.Host
		if serverEndpoint == "" || strings.HasPrefix(serverEndpoint, "localhost") {
			serverEndpoint = "gateway.privycs.com"
		}
		// Remove port from host if present
		if colonIndex := strings.Index(serverEndpoint, ":"); colonIndex != -1 {
			serverEndpoint = serverEndpoint[:colonIndex]
		}
	}
	config.ServerEndpoint = serverEndpoint

	// Resolve endpoint to IP for PostUp host route protection.
	// This prevents a routing loop when split-tunnel AllowedIPs cover the endpoint.
	config.EndpointRouteIP = resolveHostnameToIPv4(serverEndpoint)

	// Decrypt private key using agent encryption key (if available)
	if privateKeyEncrypted != nil && *privateKeyEncrypted != "" {
		// Try to decrypt with Agent Key first (for keys encrypted by Agent Monitor)
		decryptedKey, err := g.agentKeyManager.DecryptWithAgentKey(agentID, *privateKeyEncrypted)
		if err != nil {
			// Fallback: try Gateway Master Key (for imported keys)
			decryptedKey, err = g.agentKeyManager.decryptKey(*privateKeyEncrypted)
			if err != nil {
				logger.Error("Failed to decrypt peer private key with both agent and master key: %v", err)
				respondWithError(w, http.StatusInternalServerError, "failed to decrypt private key", nil)
				return
			}
		}
		config.PeerPrivateKey = decryptedKey
	} else {
		// Private key not stored in database (client-generated key)
		logger.Warning("Peer %s does not have encrypted private key in database", peerIDStr)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "private key not available - peer uses client-generated key",
		})
		return
	}

	// Decrypt preshared key if present (non-fatal -- config works without PSK)
	if presharedKeyEncrypted != nil && *presharedKeyEncrypted != "" {
		// Try to decrypt with Agent Key first (for keys encrypted by Agent Monitor)
		decryptedPSK, err := g.agentKeyManager.DecryptWithAgentKey(agentID, *presharedKeyEncrypted)
		if err != nil {
			// Fallback: try Gateway Master Key (for imported keys)
			decryptedPSK, err = g.agentKeyManager.decryptKey(*presharedKeyEncrypted)
			if err != nil {
				logger.Warning("Failed to decrypt preshared key (skipping PSK in config): %v", err)
				// Continue without PSK -- config still works, just without preshared key
			} else {
				config.PresharedKey = &decryptedPSK
			}
		} else {
			config.PresharedKey = &decryptedPSK
		}
	}

	// Use DNS servers from agent configuration (preferred) or interface fallback
	var dnsServers []string
	if dnsIPv4Primary != nil && *dnsIPv4Primary != "" {
		dnsServers = append(dnsServers, *dnsIPv4Primary)
	}
	if dnsIPv4Secondary != nil && *dnsIPv4Secondary != "" {
		dnsServers = append(dnsServers, *dnsIPv4Secondary)
	}
	if dnsIPv6Primary != nil && *dnsIPv6Primary != "" {
		dnsServers = append(dnsServers, *dnsIPv6Primary)
	}
	if dnsIPv6Secondary != nil && *dnsIPv6Secondary != "" {
		dnsServers = append(dnsServers, *dnsIPv6Secondary)
	}

	// Build DNS string from agent config
	if len(dnsServers) > 0 {
		config.DNS = strings.Join(dnsServers, ", ")
	} else if dns != nil && *dns != "" {
		// Fallback to interface DNS if no agent DNS configured
		config.DNS = *dns
	}

	// AmneziaWG: when the parent interface runs awg-quick, merge the
	// per-peer override (Jc/Jmin/Jmax) on top of the interface defaults
	// and pre-render the conf lines so the frontend can splice them
	// straight into the [Interface] section. Empty when ObfuscationEnabled
	// is false — the .conf stays byte-identical to vanilla WG.
	if config.ObfuscationEnabled && len(interfaceObfuscationConfigJSON) > 0 {
		var ifaceObf entities.AWGObfuscationConfig
		if uErr := json.Unmarshal(interfaceObfuscationConfigJSON, &ifaceObf); uErr == nil {
			var peerOverrides *entities.AWGPeerObfuscationOverrides
			if len(peerObfuscationOverridesJSON) > 0 && string(peerObfuscationOverridesJSON) != "null" {
				var po entities.AWGPeerObfuscationOverrides
				if oErr := json.Unmarshal(peerObfuscationOverridesJSON, &po); oErr == nil && !po.IsEmpty() {
					peerOverrides = &po
				}
			}
			merged := entities.MergeAWGObfuscation(ifaceObf, peerOverrides)
			config.ObfuscationConfigLines = merged.RenderInterfaceFields()
		} else {
			logger.Warning("Failed to unmarshal interface obfuscation_config for peer %s: %v", peerIDStr, uErr)
		}
	}

	// Build NAT traversal info if STUN/TURN is configured
	natInfo := g.buildNATTraversalInfo(ctx, agentID, peerIDStr, config.ServerEndpoint)

	response := map[string]interface{}{
		"success": true,
		"config":  config,
	}
	if natInfo != nil {
		response["nat_traversal"] = natInfo
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)

	logger.Info("[ClientConfig] Generated for peer %s (%s)", config.PeerName, config.PeerID)
}

// determineEndpoint selects the best endpoint based on agent configuration
// Priority: FQDN > IPv4 > IPv6 (or custom based on endpoint_preference)
func determineEndpoint(fqdn, ipv4, ipv6, preference *string) string {
	// Parse preference (default: auto = fqdn->ipv4->ipv6)
	pref := "auto"
	if preference != nil && *preference != "" {
		pref = *preference
	}

	switch pref {
	case "fqdn":
		// Only use FQDN
		if fqdn != nil && *fqdn != "" {
			return *fqdn
		}
	case "ipv4":
		// Only use IPv4
		if ipv4 != nil && *ipv4 != "" {
			return *ipv4
		}
	case "ipv6":
		// Only use IPv6
		if ipv6 != nil && *ipv6 != "" {
			return *ipv6
		}
	case "auto", "fqdn->ipv4->ipv6":
		// Default: Try FQDN first, then IPv4, then IPv6
		if fqdn != nil && *fqdn != "" {
			return *fqdn
		}
		if ipv4 != nil && *ipv4 != "" {
			return *ipv4
		}
		if ipv6 != nil && *ipv6 != "" {
			return *ipv6
		}
	case "ipv4->ipv6->fqdn":
		// IPv4 first, then IPv6, then FQDN
		if ipv4 != nil && *ipv4 != "" {
			return *ipv4
		}
		if ipv6 != nil && *ipv6 != "" {
			return *ipv6
		}
		if fqdn != nil && *fqdn != "" {
			return *fqdn
		}
	case "ipv6->ipv4->fqdn":
		// IPv6 first, then IPv4, then FQDN
		if ipv6 != nil && *ipv6 != "" {
			return *ipv6
		}
		if ipv4 != nil && *ipv4 != "" {
			return *ipv4
		}
		if fqdn != nil && *fqdn != "" {
			return *fqdn
		}
	}

	// No endpoint found
	return ""
}

// resolveHostnameToIPv4 resolves a hostname (without port) to an IPv4 address string.
// Returns the IP string if already an IP, resolves DNS otherwise.
// Returns empty string if resolution fails. Used for PostUp endpoint route protection.
func resolveHostnameToIPv4(host string) string {
	if host == "" {
		return ""
	}
	// Strip port if accidentally included
	if idx := strings.LastIndex(host, ":"); idx != -1 {
		host = host[:idx]
	}
	// Already an IP?
	if ip := net.ParseIP(host); ip != nil {
		if ip.To4() != nil {
			return ip.String()
		}
		return ""
	}
	// Resolve hostname with 2-second timeout to avoid blocking the API request
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	resolver := net.Resolver{}
	ips, err := resolver.LookupHost(ctx, host)
	if err != nil || len(ips) == 0 {
		return ""
	}
	for _, ip := range ips {
		if parsed := net.ParseIP(ip); parsed != nil && parsed.To4() != nil {
			return ip
		}
	}
	return ""
}

// buildNATTraversalInfo creates NAT traversal connection info for client configs
func (g *Gateway) buildNATTraversalInfo(ctx context.Context, agentID, peerID, serverEndpoint string) *ClientNATTraversalInfo {
	cfg, err := g.GetNATTraversalConfig(ctx)
	if err != nil || cfg == nil {
		return nil
	}

	if !cfg.STUNEnabled && !cfg.TURNEnabled {
		return nil
	}

	// Use gateway's server endpoint (FQDN or IP) for STUN/TURN server address
	gatewayHost := serverEndpoint
	if gatewayHost == "" {
		gatewayHost = detectExternalIP()
	}

	info := &ClientNATTraversalInfo{}

	if cfg.STUNEnabled {
		info.STUNServer = fmt.Sprintf("%s:%d", gatewayHost, cfg.STUNPort)
	}

	if cfg.TURNEnabled {
		info.TURNServer = fmt.Sprintf("%s:%d", gatewayHost, cfg.STUNPort)

		if cfg.TURNTLSEnabled && cfg.TURNTLSPort > 0 {
			info.TURNSServer = fmt.Sprintf("%s:%d", gatewayHost, cfg.TURNTLSPort)
		}

		// Generate a TURN credential for this peer
		credSvc := NewNATTraversalCredentialService(g)
		cred, err := credSvc.GenerateCredential(ctx, &NATTraversalCredentialRequest{
			AgentID:  agentID,
			Protocol: "wireguard",
		}, peerID)
		if err == nil && cred != nil {
			info.TURNUsername = cred.Username
			info.TURNCredential = cred.Credential
			info.ExpiresAt = cred.ExpiresAt.Unix()
		}
	}

	// Check for TCP tunnel on this agent
	agentCfg, err := g.GetNATTraversalAgentConfig(ctx, agentID)
	if err == nil && agentCfg != nil && agentCfg.TCPTunnelEnabled {
		info.TCPTunnelHost = gatewayHost
		info.TCPTunnelPort = agentCfg.TCPTunnelPort
	}

	return info
}

// RegisterWireGuardClientConfigRoutes registers client config API routes
func (g *Gateway) RegisterWireGuardClientConfigRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/wireguard/peers/{peer_id}/client-config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetPeerClientConfig))))).Methods("GET", "OPTIONS")

	logger.Info("Registered WireGuard client config API routes")
}

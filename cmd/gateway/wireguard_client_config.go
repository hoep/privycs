package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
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
	// ObfuscationOverridden: this peer has its own Jc/Jmin/Jmax.
	ObfuscationOverridden bool `json:"obfuscation_overridden,omitempty"`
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
				ifV6Prefix = services.ExtractIPv6Prefix(a)
			}
		} else if ifV4Prefix == "" {
			ifV4Prefix = services.ExtractSubnetPrefix(a)
		}
	}
	nets := wgInterfaceNetworks(interfaceAddress)
	out := make([]string, 0, len(peerIPs))
	for _, ip := range peerIPs {
		// Already in the interface's network, whatever its size: the comparison
		// below looks at three octets only and rewrote the address of every
		// peer beyond the first /24 of a larger network.
		if p, err := parseWGPrefix(ip); err == nil && wgNetworksContain(nets, p.Addr()) {
			out = append(out, ip)
			continue
		}
		fixed := ip
		if strings.Contains(ip, ":") {
			if ifV6Prefix != "" {
				if op := services.ExtractIPv6Prefix(ip); op != "" && op != ifV6Prefix {
					fixed = strings.Replace(ip, op, ifV6Prefix, 1)
					logger.Warning("[ClientConfig] re-homed stranded IPv6 peer addr for %s: %s -> %s", peerName, ip, fixed)
				}
			}
		} else if ifV4Prefix != "" {
			if op := services.ExtractSubnetPrefix(ip); op != "" && op != ifV4Prefix {
				fixed = strings.Replace(ip, op, ifV4Prefix, 1)
				logger.Warning("[ClientConfig] re-homed stranded IPv4 peer addr for %s: %s -> %s", peerName, ip, fixed)
			}
		}
		out = append(out, fixed)
	}
	return out
}

// computeWGAllowedIPsWithExclusions subtracts the peer's excluded networks
// (peer_bypass_networks, network_type='excluded') from a base AllowedIPs string.
// Centralized so every WireGuard client config path -- the admin download
// (handleGetPeerClientConfig), the unified connections API, and connect
// enrollment -- produces the same narrowed AllowedIPs instead of silently
// shipping full-tunnel (which would route a client's excluded/local networks
// through the VPN). Router peers are returned unchanged. If the networks cannot
// be read there is no configuration rather than one without the exclusions.
func (g *Gateway) computeWGAllowedIPsWithExclusions(ctx context.Context, peerIDStr, peerType, baseAllowedIPs string) (string, error) {
	if peerType == "router" {
		return baseAllowedIPs, nil
	}
	var excludedCIDRs []string
	rows, err := repository.NewWGClientConfigSQL(g.dbManager.GetDB()).ListPeerExcludedNetworksRows(ctx, peerIDStr)
	if err = readRows(rows, err, func() error {
		var network string
		if err := rows.Scan(&network); err != nil {
			return err
		}
		excludedCIDRs = append(excludedCIDRs, network)
		return nil
	}); err != nil {
		return "", fmt.Errorf("excluded networks of peer %s: %w", peerIDStr, err)
	}
	if len(excludedCIDRs) == 0 {
		return baseAllowedIPs, nil
	}
	logger.Info("[ClientConfig] Excluding %d network(s) from AllowedIPs for peer %s", len(excludedCIDRs), peerIDStr)
	return services.ApplyExcludedNetworksToAllowedIPs(baseAllowedIPs, excludedCIDRs), nil
}

// peerClientConfigError is why a client configuration could not be built,
// with the HTTP answer the admin endpoint has always given for it.
type peerClientConfigError struct {
	status  int
	message string
	// soft: answered as 200 {"success": false, "error": ...}, as before.
	soft bool
}

func (e *peerClientConfigError) respond(w http.ResponseWriter) {
	if e.soft {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(e.status)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   e.message,
		})
		return
	}
	respondWithError(w, e.status, e.message, nil)
}

// buildPeerClientConfig assembles everything a WireGuard client needs for the
// peer: tunnel address, AllowedIPs (full/split tunnel, router fallback,
// exclusions), endpoint, keys, DNS, MTU and AmneziaWG lines. It is shared by
// the admin client-config endpoint and the self-service portal, so both hand
// out the same configuration. requestHost is the last-resort endpoint when the
// agent has none configured. The agent ID is returned for follow-up lookups.
func (g *Gateway) buildPeerClientConfig(ctx context.Context, peerIDStr, requestHost string) (*ClientConfigData, string, *peerClientConfigError) {
	db := g.dbManager.GetDB()

	// Query peer with interface details AND agent endpoint configuration.
	// AmneziaWG fields (obfuscation_enabled, obfuscation_config,
	// obfuscation_overrides) come along so the .conf the client downloads
	// includes the Jc/Jmin/Jmax/S/H lines when the parent interface is
	// running awg-quick. Without these the downloaded conf is vanilla WG
	// even on AWG interfaces — peer connects without DPI bypass.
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

	err := repository.NewWGClientConfigSQL(db).GetWGClientConfigDataRow(ctx, peerIDStr).Scan(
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
		return nil, "", &peerClientConfigError{status: http.StatusNotFound, message: "peer not found"}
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

	// Set MTU based on interface role (single source: services.RecommendedMTU):
	// - overlay_clients (shielded): 1280 (double WireGuard encapsulation, with
	//   margin for client lines that carry less than 1500 bytes)
	// - normal clients: 1420 (single WireGuard encapsulation: 1500 - 80)
	if isOverlayClient {
		config.MTU = services.RecommendedMTU("overlay_clients")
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
		rows, err := repository.NewWGClientConfigSQL(db).ListPeerBypassNetworksRows(ctx, peerIDStr)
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
			logIncompleteRead("the bypass networks of a peer", rows, nil)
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
	config.AllowedIPs = services.ComputeWGClientAllowedIPsBase(config.PeerType, isOverlayClient, serverNetworksField, ifAddr)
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
	// to whatever AllowedIPs has been computed above. Centralized in
	// computeWGAllowedIPsWithExclusions so the unified connections API and
	// connect-enrollment paths produce the same narrowed result.
	config.AllowedIPs, err = g.computeWGAllowedIPsWithExclusions(ctx, peerIDStr, config.PeerType, config.AllowedIPs)
	if err != nil {
		logger.Error("[ClientConfig] %v", err)
		return nil, "", &peerClientConfigError{status: http.StatusInternalServerError, message: "Cannot read the excluded networks"}
	}

	// Determine server endpoint based on agent configuration
	serverEndpoint := determineEndpoint(publicFQDN, publicIPv4, publicIPv6, endpointPreference)
	if serverEndpoint == "" {
		// Fallback to request host if no agent endpoint configured
		serverEndpoint = requestHost
		if serverEndpoint == "" || strings.HasPrefix(serverEndpoint, "localhost") {
			// Last resort: this server's own hostname, not a foreign brand domain
			// (gateway.privycs.com would be wrong on every other deployment).
			serverEndpoint = getHostname()
		}
		// Remove port from host if present
		if colonIndex := strings.Index(serverEndpoint, ":"); colonIndex != -1 {
			serverEndpoint = serverEndpoint[:colonIndex]
		}
	}
	config.ServerEndpoint = serverEndpoint

	// Resolve endpoint to IP for PostUp host route protection.
	// This prevents a routing loop when split-tunnel AllowedIPs cover the endpoint.
	config.EndpointRouteIP = resolveHostnameToIP(serverEndpoint)

	// Decrypt private key using agent encryption key (if available)
	if privateKeyEncrypted != nil && *privateKeyEncrypted != "" {
		// Try to decrypt with Agent Key first (for keys encrypted by Agent Monitor)
		decryptedKey, err := g.agentKeyManager.DecryptWithAgentKey(agentID, *privateKeyEncrypted)
		if err != nil {
			// Fallback: try Gateway Master Key (for imported keys)
			decryptedKey, err = g.agentKeyManager.decryptKey(*privateKeyEncrypted)
			if err != nil {
				// Digital-twin / shielded clones are sealed with the source
				// agent's key (cross-agent clone path).
				decryptedKey, err = g.agentKeyManager.DecryptWithAnyAgentKey(agentID, *privateKeyEncrypted)
			}
			if err != nil {
				logger.Error("Failed to decrypt peer private key with both agent and master key: %v", err)
				return nil, "", &peerClientConfigError{status: http.StatusInternalServerError, message: "failed to decrypt private key"}
			}
		}
		config.PeerPrivateKey = decryptedKey
	} else {
		// Private key not stored in database (client-generated key)
		logger.Warning("Peer %s does not have encrypted private key in database", peerIDStr)
		return nil, "", &peerClientConfigError{status: http.StatusOK, message: "private key not available - peer uses client-generated key", soft: true}
	}

	// Decrypt preshared key if present (non-fatal -- config works without PSK)
	if presharedKeyEncrypted != nil && *presharedKeyEncrypted != "" {
		// Try to decrypt with Agent Key first (for keys encrypted by Agent Monitor)
		decryptedPSK, err := g.agentKeyManager.DecryptWithAgentKey(agentID, *presharedKeyEncrypted)
		if err != nil {
			// Fallback: try Gateway Master Key (for imported keys)
			decryptedPSK, err = g.agentKeyManager.decryptKey(*presharedKeyEncrypted)
			if err != nil {
				decryptedPSK, err = g.agentKeyManager.DecryptWithAnyAgentKey(agentID, *presharedKeyEncrypted)
			}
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
	config.applyObfuscation(interfaceObfuscationConfigJSON, peerObfuscationOverridesJSON)

	return &config, agentID, nil
}

// applyObfuscation fills the AmneziaWG fields from the interface's settings
// and the peer's own ones.
func (c *ClientConfigData) applyObfuscation(interfaceJSON, overridesJSON []byte) {
	if !c.ObfuscationEnabled || len(interfaceJSON) == 0 {
		return
	}
	var ifaceObf entities.AWGObfuscationConfig
	if err := json.Unmarshal(interfaceJSON, &ifaceObf); err != nil {
		logger.Warning("Failed to unmarshal interface obfuscation_config for peer %s: %v", c.PeerID, err)
		return
	}
	var overrides *entities.AWGPeerObfuscationOverrides
	if len(overridesJSON) > 0 {
		var po entities.AWGPeerObfuscationOverrides
		if err := json.Unmarshal(overridesJSON, &po); err == nil && !po.IsEmpty() {
			overrides = &po
			c.ObfuscationOverridden = true
		}
	}
	merged := entities.MergeAWGObfuscation(ifaceObf, overrides)
	c.ObfuscationConfigLines = merged.RenderInterfaceFields()
}

func (g *Gateway) handleGetPeerClientConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerIDStr := vars["peer_id"]

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	config, agentID, cfgErr := g.buildPeerClientConfig(ctx, peerIDStr, r.Host)
	if cfgErr != nil {
		cfgErr.respond(w)
		return
	}

	// Build NAT traversal info if STUN/TURN is configured
	natInfo := g.buildNATTraversalInfo(ctx, agentID, peerIDStr, config.ServerEndpoint)

	response := map[string]interface{}{
		"success": true,
		"config":  *config,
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

// resolveHostnameToIP resolves a hostname (optionally with port) to an IP
// address string, preferring IPv4 and falling back to IPv6. The v6 fallback
// lets a v6-only (or AAAA-only) endpoint still yield a usable endpoint-route IP
// for client-side bypass; for the common dual-stack case the v4 is returned, so
// existing behavior is unchanged. Returns "" if resolution fails. Used for
// PostUp endpoint route protection.
func resolveHostnameToIP(host string) string {
	if host == "" {
		return ""
	}
	// Strip a port if present. SplitHostPort handles [v6]:port and host:port and
	// fails (leaving host untouched) for bare hostnames or bare v6 literals.
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	// Already an IP literal (v4 or v6)?
	if ip := net.ParseIP(host); ip != nil {
		return ip.String()
	}
	// Resolve hostname with 2-second timeout to avoid blocking the API request
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	resolver := net.Resolver{}
	ips, err := resolver.LookupHost(ctx, host)
	if err != nil || len(ips) == 0 {
		return ""
	}
	// Prefer IPv4; remember the first IPv6 as a fallback.
	var v6 string
	for _, ip := range ips {
		parsed := net.ParseIP(ip)
		if parsed == nil {
			continue
		}
		if parsed.To4() != nil {
			return ip
		}
		if v6 == "" {
			v6 = ip
		}
	}
	return v6
}

// buildNATTraversalInfo creates NAT traversal connection info for client configs
func (g *Gateway) buildNATTraversalInfo(ctx context.Context, agentID, peerID, serverEndpoint string) *ClientNATTraversalInfo {
	cfg, err := g.GetNATTraversalConfig(ctx)
	stunTurn := err == nil && cfg != nil && (cfg.STUNEnabled || cfg.TURNEnabled)
	// A TCP tunnel is announced on its own: before v0.9.6.1 the info was
	// dropped whenever STUN and TURN were off, tunnel or not.
	tcpPort := g.peerTCPTunnelPort(ctx, agentID, peerID)
	if !stunTurn && tcpPort == 0 {
		return nil
	}

	// The TCP tunnel runs on the agent: its endpoint is the agent's.
	agentHost := serverEndpoint
	if agentHost == "" {
		agentHost = detectExternalIP()
	}

	info := &ClientNATTraversalInfo{}

	// STUN and TURN run on the GATEWAY, not on the agent: clients get the
	// address the TURN server announces for its relays. Until v0.9.6.32 they
	// got the agent's endpoint, where nothing answers unless the agent runs
	// on the gateway host.
	turnHost := ""
	if stunTurn {
		turnHost = cfg.TURNExternalIP
		if turnHost == "" {
			turnHost = detectExternalIP()
		}
	}

	if stunTurn && cfg.STUNEnabled {
		info.STUNServer = net.JoinHostPort(turnHost, strconv.Itoa(cfg.STUNPort))
	}

	if stunTurn && cfg.TURNEnabled {
		info.TURNServer = net.JoinHostPort(turnHost, strconv.Itoa(cfg.STUNPort))

		// Only announced while the TLS listener actually runs.
		if g.natTraversalServer != nil && cfg.TURNTLSEnabled && cfg.TURNTLSHostname != "" {
			if addr, _ := g.natTraversalServer.TLSStatus(); addr != "" {
				info.TURNSServer = net.JoinHostPort(cfg.TURNTLSHostname, strconv.Itoa(cfg.TURNTLSPort))
			}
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

	if tcpPort > 0 {
		info.TCPTunnelHost = agentHost
		info.TCPTunnelPort = tcpPort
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

// renderWireGuardClientConf renders the platform-neutral .conf for cfg, the
// same text the admin download dialog produces for Windows and mobile (no
// Linux/macOS PostUp route lines). name is written as a comment.
func renderWireGuardClientConf(cfg *ClientConfigData, name string) string {
	var b strings.Builder
	b.WriteString("[Interface]\n")
	if name != "" {
		fmt.Fprintf(&b, "# %s\n", name)
	}
	fmt.Fprintf(&b, "PrivateKey = %s\n", cfg.PeerPrivateKey)
	if cfg.PeerAddress != "" {
		fmt.Fprintf(&b, "Address = %s\n", cfg.PeerAddress)
	}
	if cfg.DNS != "" {
		fmt.Fprintf(&b, "DNS = %s\n", cfg.DNS)
	}
	if cfg.MTU > 0 {
		fmt.Fprintf(&b, "MTU = %d\n", cfg.MTU)
	}
	if cfg.ObfuscationEnabled && cfg.ObfuscationConfigLines != "" {
		b.WriteString(cfg.ObfuscationConfigLines)
	}
	b.WriteString("\n[Peer]\n")
	fmt.Fprintf(&b, "PublicKey = %s\n", cfg.ServerPublicKey)
	if cfg.PresharedKey != nil && *cfg.PresharedKey != "" {
		fmt.Fprintf(&b, "PresharedKey = %s\n", *cfg.PresharedKey)
	}
	fmt.Fprintf(&b, "AllowedIPs = %s\n", cfg.AllowedIPs)
	host := cfg.ServerEndpoint
	if ip := net.ParseIP(host); ip != nil && ip.To4() == nil {
		host = "[" + host + "]" // IPv6 literal: WireGuard needs brackets
	}
	fmt.Fprintf(&b, "Endpoint = %s:%d\n", host, cfg.ServerPort)
	if cfg.PersistentKeepalive > 0 {
		fmt.Fprintf(&b, "PersistentKeepalive = %d\n", cfg.PersistentKeepalive)
	}
	return b.String()
}

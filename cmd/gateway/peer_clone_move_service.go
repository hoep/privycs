package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"strings"
	"time"
)

// mapKeys returns the keys of a map[string]interface{} as a []string,
// useful for logging "what did we send to the agent" without dumping
// the full payload (which would include sensitive key material).
func mapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// PeerCloneMoveRequest represents a request to clone or move peers between interfaces
type PeerCloneMoveRequest struct {
	PeerIDs           []int  `json:"peer_ids"`
	TargetInterfaceID int    `json:"target_interface_id"`
	Mode              string `json:"mode"`     // "clone" or "move"
	Protocol          string `json:"protocol"` // "wireguard", "openvpn", "ipsec"
}

// PeerCloneMoveResult represents the result for a single peer operation
type PeerCloneMoveResult struct {
	SourcePeerID int    `json:"source_peer_id"`
	NewPeerID    int    `json:"new_peer_id,omitempty"`
	PeerName     string `json:"peer_name"`
	SourceIP     string `json:"source_ip"`
	TargetIP     string `json:"target_ip"`
	Status       string `json:"status"` // "ok", "error", "ip_conflict"
	Error        string `json:"error,omitempty"`
}

// PeerCloneMoveResponse is the full response for a clone/move operation
type PeerCloneMoveResponse struct {
	Mode    string                `json:"mode"`
	Results []PeerCloneMoveResult `json:"results"`
	Summary struct {
		Total   int `json:"total"`
		Success int `json:"success"`
		Failed  int `json:"failed"`
	} `json:"summary"`
}

// peerSourceData holds all data needed to clone/move a single peer
type peerSourceData struct {
	ID                  int
	PeerName            string
	PublicKey           string
	PrivateKeyEncrypted string
	PresharedKeyEnc     string
	EncryptionMethod    string
	Endpoint            string
	AllowedIPs          string
	PersistentKeepalive int
	PeerType            string
	UserID              *string
	CountryCode         string
	WgInterfaceIP       string
	PeerNetworks        string
	ServerNetworks      string
	NetworkNamespace    string
	OverlayAutostart    bool
	InterfaceID         int
	InterfaceName       string
	AgentID             string
	// ObfuscationOverrides carries per-peer AmneziaWG Jc/Jmin/Jmax overrides
	// (JSONB on wireguard_peers). NULL when the peer inherits from the
	// interface. Cloning preserves it as-is; if target interface is non-AWG
	// the column is benign because the agent only renders AWG fields when
	// the interface has obfuscation_enabled=true.
	ObfuscationOverrides sql.NullString
}

// targetInterfaceInfo holds information about the target interface
type targetInterfaceInfo struct {
	ID            int
	InterfaceName string
	AgentID       string
	Address       string
	InterfaceRole string
	Protocol      string // "wireguard", "openvpn", "ipsec"
}

// executePeerCloneMove performs the clone/move operation for a set of peers
func (g *Gateway) executePeerCloneMove(ctx context.Context, req PeerCloneMoveRequest) (*PeerCloneMoveResponse, error) {
	db := g.dbManager.GetDB()

	// 1. Load target interface info
	target, err := g.loadTargetInterface(ctx, db, req.TargetInterfaceID)
	if err != nil {
		return nil, fmt.Errorf("target interface %d: %w", req.TargetInterfaceID, err)
	}

	// Verify target agent is connected
	agent := g.GetAgentByID(target.AgentID)
	if agent == nil {
		return nil, fmt.Errorf("target agent %s is not connected", target.AgentID)
	}

	// 2. Collect used IPs on the target interface
	usedIPs, usedIPv6s, err := g.collectUsedIPs(ctx, db, req.TargetInterfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to collect used IPs: %w", err)
	}

	// 3. Parse target interface address for subnet mapping
	targetV4Prefix, targetV6Prefix := parseInterfacePrefixes(target.Address)

	// 4. Process each peer
	resp := &PeerCloneMoveResponse{Mode: req.Mode}

	for _, peerID := range req.PeerIDs {
		result := g.processOnePeer(ctx, db, peerID, target, targetV4Prefix, targetV6Prefix, usedIPs, usedIPv6s, req.Mode)
		resp.Results = append(resp.Results, result)
		resp.Summary.Total++
		if result.Status == "ok" {
			resp.Summary.Success++
			// Mark the mapped IPs as used for subsequent peers
			if result.TargetIP != "" {
				for _, ip := range strings.Split(result.TargetIP, ",") {
					ip = strings.TrimSpace(ip)
					ipOnly := strings.Split(ip, "/")[0]
					if strings.Contains(ipOnly, ":") {
						usedIPv6s[ipOnly] = true
					} else {
						usedIPs[ipOnly] = true
					}
				}
			}
		} else {
			resp.Summary.Failed++
		}
	}

	return resp, nil
}

// processOnePeer handles clone/move for a single peer (agent-first pattern)
func (g *Gateway) processOnePeer(
	ctx context.Context, db *sql.DB,
	peerID int, target *targetInterfaceInfo,
	targetV4Prefix, targetV6Prefix string,
	usedIPs, usedIPv6s map[string]bool,
	mode string,
) PeerCloneMoveResult {
	// 1. Load source peer data
	src, err := g.loadSourcePeer(ctx, db, peerID)
	if err != nil {
		return PeerCloneMoveResult{SourcePeerID: peerID, Status: "error", Error: fmt.Sprintf("load peer: %v", err)}
	}

	result := PeerCloneMoveResult{
		SourcePeerID: peerID,
		PeerName:     src.PeerName,
		SourceIP:     src.AllowedIPs,
	}

	// 2. Check if public key already exists on target interface
	var existingCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1 AND public_key = $2`,
		target.ID, src.PublicKey).Scan(&existingCount)
	if existingCount > 0 {
		result.Status = "error"
		result.Error = fmt.Sprintf("peer with public key %s... already exists on target interface", src.PublicKey[:12])
		return result
	}

	// 3. Map IPs from source subnet to target subnet.
	// Fallback: older peers (pre-schema-bump) have wg_interface_ip
	// stored as empty string in the DB even though allowed_ips carries
	// a /32 or /128 that is effectively the interface IP. remapPeerIPs
	// expects the interface IP, so derive it from allowed_ips when
	// missing — takes the first IPv4/IPv6 entry that's a host-mask
	// (/32 or /128). Without this, the agent rejects peer.add with
	// "validation failed: wg_interface_ip is required".
	srcWgInterfaceIP := src.WgInterfaceIP
	if srcWgInterfaceIP == "" && src.AllowedIPs != "" {
		for _, part := range strings.Split(src.AllowedIPs, ",") {
			p := strings.TrimSpace(part)
			if strings.HasSuffix(p, "/32") || strings.HasSuffix(p, "/128") {
				srcWgInterfaceIP = p
				break
			}
		}
	}
	newAllowedIPs, newWgInterfaceIP, ipConflicts := remapPeerIPs(src.AllowedIPs, srcWgInterfaceIP, targetV4Prefix, targetV6Prefix, usedIPs, usedIPv6s)
	if len(ipConflicts) > 0 {
		result.Status = "ip_conflict"
		result.Error = fmt.Sprintf("IP conflict on target interface: %s", strings.Join(ipConflicts, ", "))
		return result
	}
	result.TargetIP = newAllowedIPs

	// 4. Decrypt keys
	presharedKeyPlain := ""
	if src.PresharedKeyEnc != "" {
		presharedKeyPlain, err = g.agentKeyManager.DecryptWithAnyAgentKey(src.AgentID, src.PresharedKeyEnc)
		if err != nil {
			presharedKeyPlain, _ = g.agentKeyManager.decryptKey(src.PresharedKeyEnc)
		}
	}

	// 5. AGENT-FIRST: Deploy peer to target agent BEFORE writing to DB
	allowedIPsList := strings.Split(newAllowedIPs, ",")
	for i := range allowedIPsList {
		allowedIPsList[i] = strings.TrimSpace(allowedIPsList[i])
	}

	// Carry target-interface obfuscation flag so the agent picks the
	// right conf-file directory + userspace tool when splicing the
	// [Peer] block. Without this, an AWG target gets its peers written
	// to /etc/wireguard/ and the live awg interface stays unaware.
	var targetObfEnabled bool
	_ = g.dbManager.GetDB().QueryRowContext(ctx,
		`SELECT COALESCE(obfuscation_enabled, false) FROM wireguard_interfaces WHERE id = $1`,
		target.ID).Scan(&targetObfEnabled)

	peerAddPayload := map[string]interface{}{
		"interface_name":       target.InterfaceName,
		"public_key":           src.PublicKey,
		"wg_interface_ip":      newWgInterfaceIP,
		"allowed_ips":          allowedIPsList,
		"persistent_keepalive": src.PersistentKeepalive,
		"obfuscation_enabled":  targetObfEnabled,
	}
	if presharedKeyPlain != "" {
		peerAddPayload["preshared_key"] = presharedKeyPlain
	}
	if src.Endpoint != "" {
		peerAddPayload["endpoint"] = src.Endpoint
	}

	logger.Info("[PeerCloneMove] Deploying peer %d (%s) to agent %s interface %s", peerID, src.PeerName, target.AgentID, target.InterfaceName)

	_, err = g.SendCommandAndWait(target.AgentID, "peer.add", peerAddPayload, 30*time.Second)
	if err != nil {
		// Surface the exact agent-returned error in the gateway log
		// (not just "1 peer failed") so the frontend's generic failure
		// message isn't the only diagnostic the user sees. The err from
		// SendCommandAndWait already unwraps agent response.Data.error
		// into "agent command failed: <message>", so %v here gives us
		// the full chain: target interface, peer, and agent root cause.
		logger.Warning("[PeerCloneMove] Deploy failed: peer=%d (%s) target=%s/%s payload_keys=%v err=%v",
			peerID, src.PeerName, target.AgentID, target.InterfaceName,
			mapKeys(peerAddPayload), err)
		result.Status = "error"
		result.Error = fmt.Sprintf("agent deploy failed: %v", err)
		return result
	}

	logger.Info("[PeerCloneMove] Agent confirmed peer %d deployed, saving to DB", peerID)

	// 6. Agent confirmed OK — now write to DB
	isCrossAgent := src.AgentID != target.AgentID

	// Re-encrypt keys for target agent if cross-agent
	newPrivKeyEnc := src.PrivateKeyEncrypted
	newPSKEnc := src.PresharedKeyEnc
	if isCrossAgent {
		if src.PrivateKeyEncrypted != "" {
			if re, err := g.agentKeyManager.ReEncryptForAgent(src.AgentID, target.AgentID, src.PrivateKeyEncrypted); err == nil {
				newPrivKeyEnc = re
			} else {
				logger.Info("[PeerCloneMove] WARNING: Failed to re-encrypt private key for peer %d: %v", peerID, err)
			}
		}
		if src.PresharedKeyEnc != "" {
			if re, err := g.agentKeyManager.ReEncryptForAgent(src.AgentID, target.AgentID, src.PresharedKeyEnc); err == nil {
				newPSKEnc = re
			} else {
				logger.Info("[PeerCloneMove] WARNING: Failed to re-encrypt PSK for peer %d: %v", peerID, err)
			}
		}
	}

	var newPeerID int
	err = db.QueryRowContext(ctx, `
		INSERT INTO wireguard_peers
			(interface_id, public_key, peer_name, private_key_encrypted, preshared_key_encrypted,
			 encryption_method, endpoint, allowed_ips, persistent_keepalive,
			 peer_type, user_id, country_code, wg_interface_ip, peer_networks, server_networks,
			 network_namespace, overlay_autostart, obfuscation_overrides, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id`,
		target.ID, src.PublicKey, src.PeerName, newPrivKeyEnc, newPSKEnc,
		src.EncryptionMethod, src.Endpoint, newAllowedIPs, src.PersistentKeepalive,
		src.PeerType, src.UserID, src.CountryCode, newWgInterfaceIP, src.PeerNetworks, src.ServerNetworks,
		src.NetworkNamespace, src.OverlayAutostart, src.ObfuscationOverrides,
	).Scan(&newPeerID)
	if err != nil {
		// Peer is deployed on agent but DB insert failed — log critical error
		logger.Info("[PeerCloneMove] CRITICAL: Peer %d deployed to agent but DB insert failed: %v", peerID, err)
		result.Status = "error"
		result.Error = fmt.Sprintf("DB insert failed (peer deployed on agent): %v", err)
		return result
	}

	result.NewPeerID = newPeerID

	// 7. Copy related data
	g.copyPeerRelatedData(ctx, db, peerID, newPeerID, src.InterfaceID, target.ID, isCrossAgent)

	// 8. If mode == "move": remove from source
	if mode == "move" {
		g.removePeerFromSource(ctx, db, peerID, src)
	}

	result.Status = "ok"
	logger.Info("[PeerCloneMove] Peer %d (%s) %sd successfully → new peer %d on %s", peerID, src.PeerName, mode, newPeerID, target.InterfaceName)
	return result
}

// loadTargetInterface loads target interface metadata for any protocol
func (g *Gateway) loadTargetInterface(ctx context.Context, db *sql.DB, interfaceID int) (*targetInterfaceInfo, error) {
	t := &targetInterfaceInfo{}
	// Try WireGuard first
	err := db.QueryRowContext(ctx, `
		SELECT id, interface_name, agent_id, COALESCE(address, ''), COALESCE(interface_role, 'server')
		FROM wireguard_interfaces WHERE id = $1`, interfaceID,
	).Scan(&t.ID, &t.InterfaceName, &t.AgentID, &t.Address, &t.InterfaceRole)
	if err == nil {
		t.Protocol = "wireguard"
		return t, nil
	}
	// Try OpenVPN
	err = db.QueryRowContext(ctx, `
		SELECT id, interface_name, agent_id, '', COALESCE(interface_role, 'server')
		FROM openvpn_interfaces WHERE id = $1`, interfaceID,
	).Scan(&t.ID, &t.InterfaceName, &t.AgentID, &t.Address, &t.InterfaceRole)
	if err == nil {
		t.Protocol = "openvpn"
		return t, nil
	}
	// Try IPSec
	err = db.QueryRowContext(ctx, `
		SELECT id, interface_name, agent_id, '', COALESCE(interface_role, 'server')
		FROM ipsec_interfaces WHERE id = $1`, interfaceID,
	).Scan(&t.ID, &t.InterfaceName, &t.AgentID, &t.Address, &t.InterfaceRole)
	if err == nil {
		t.Protocol = "ipsec"
		return t, nil
	}
	return nil, fmt.Errorf("interface not found in any protocol table")
}

// loadSourcePeer loads complete peer data from database
func (g *Gateway) loadSourcePeer(ctx context.Context, db *sql.DB, peerID int) (*peerSourceData, error) {
	src := &peerSourceData{}
	err := db.QueryRowContext(ctx, `
		SELECT p.id, COALESCE(p.peer_name, ''), p.public_key,
			COALESCE(p.private_key_encrypted, ''), COALESCE(p.preshared_key_encrypted, ''),
			COALESCE(p.encryption_method, ''), COALESCE(p.endpoint, ''),
			COALESCE(p.allowed_ips, ''), COALESCE(p.persistent_keepalive, 0),
			COALESCE(p.peer_type, ''), p.user_id, COALESCE(p.country_code, ''),
			COALESCE(p.wg_interface_ip, ''), COALESCE(p.peer_networks, ''),
			COALESCE(p.server_networks, ''), COALESCE(p.network_namespace, ''),
			COALESCE(p.overlay_autostart, false),
			p.interface_id, i.interface_name, i.agent_id,
			p.obfuscation_overrides
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1`, peerID,
	).Scan(&src.ID, &src.PeerName, &src.PublicKey,
		&src.PrivateKeyEncrypted, &src.PresharedKeyEnc,
		&src.EncryptionMethod, &src.Endpoint,
		&src.AllowedIPs, &src.PersistentKeepalive,
		&src.PeerType, &src.UserID, &src.CountryCode,
		&src.WgInterfaceIP, &src.PeerNetworks, &src.ServerNetworks,
		&src.NetworkNamespace, &src.OverlayAutostart,
		&src.InterfaceID, &src.InterfaceName, &src.AgentID,
		&src.ObfuscationOverrides)
	if err != nil {
		return nil, err
	}
	return src, nil
}

// collectUsedIPs returns maps of used IPv4 and IPv6 addresses on an interface
func (g *Gateway) collectUsedIPs(ctx context.Context, db *sql.DB, interfaceID int) (map[string]bool, map[string]bool, error) {
	usedIPs := make(map[string]bool)
	usedIPv6s := make(map[string]bool)

	rows, err := db.QueryContext(ctx, `
		SELECT allowed_ips FROM wireguard_peers
		WHERE interface_id = $1 AND allowed_ips IS NOT NULL AND allowed_ips != ''`, interfaceID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var allowedIPs string
		_ = rows.Scan(&allowedIPs)
		for _, ip := range strings.Split(allowedIPs, ",") {
			ip = strings.TrimSpace(ip)
			if ip == "" {
				continue
			}
			ipOnly := strings.Split(ip, "/")[0]
			if strings.Contains(ipOnly, ":") {
				usedIPv6s[ipOnly] = true
			} else {
				usedIPs[ipOnly] = true
			}
		}
	}
	return usedIPs, usedIPv6s, nil
}

// parseInterfacePrefixes extracts the IPv4 and IPv6 network prefixes from an interface address
// e.g., "10.101.113.254/24,fd53:53:55::1/64" → "10.101.113", "fd53:53:55"
func parseInterfacePrefixes(address string) (string, string) {
	var v4Prefix, v6Prefix string
	for _, part := range strings.Split(address, ",") {
		part = strings.TrimSpace(part)
		ipOnly := strings.Split(part, "/")[0]
		if strings.Contains(ipOnly, ":") {
			// IPv6: take prefix before ::
			if idx := strings.Index(ipOnly, "::"); idx >= 0 {
				v6Prefix = ipOnly[:idx]
			}
		} else {
			// IPv4: take first 3 octets
			octets := strings.Split(ipOnly, ".")
			if len(octets) == 4 {
				v4Prefix = strings.Join(octets[:3], ".")
			}
		}
	}
	return v4Prefix, v6Prefix
}

// remapPeerIPs maps peer IPs from source subnet to target subnet, preserving the host part.
// Returns new allowed_ips, new wg_interface_ip, and any IP conflicts.
func remapPeerIPs(srcAllowedIPs, srcWgInterfaceIP, targetV4Prefix, targetV6Prefix string, usedIPs, usedIPv6s map[string]bool) (string, string, []string) {
	var conflicts []string
	var remappedParts []string

	for _, part := range strings.Split(srcAllowedIPs, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		ipOnly := strings.Split(part, "/")[0]
		cidr := ""
		if idx := strings.Index(part, "/"); idx >= 0 {
			cidr = part[idx:]
		}

		if strings.Contains(ipOnly, ":") {
			// IPv6: extract last segment after ::, map to target prefix
			if targetV6Prefix == "" {
				remappedParts = append(remappedParts, part) // keep as-is if no target v6
				continue
			}
			lastSeg := ""
			if idx := strings.Index(ipOnly, "::"); idx >= 0 {
				lastSeg = ipOnly[idx+2:]
			}
			newIP := targetV6Prefix + "::" + lastSeg
			if usedIPv6s[newIP] {
				conflicts = append(conflicts, newIP+cidr)
			} else {
				remappedParts = append(remappedParts, newIP+cidr)
			}
		} else {
			// IPv4: extract last octet, map to target prefix
			if targetV4Prefix == "" {
				remappedParts = append(remappedParts, part) // keep as-is if no target v4
				continue
			}
			octets := strings.Split(ipOnly, ".")
			if len(octets) != 4 {
				remappedParts = append(remappedParts, part)
				continue
			}
			lastOctet := octets[3]
			newIP := targetV4Prefix + "." + lastOctet
			if usedIPs[newIP] {
				conflicts = append(conflicts, newIP+cidr)
			} else {
				remappedParts = append(remappedParts, newIP+cidr)
			}
		}
	}

	newAllowedIPs := strings.Join(remappedParts, ",")

	// Remap wg_interface_ip the same way
	newWgInterfaceIP := ""
	if srcWgInterfaceIP != "" {
		ipOnly := strings.Split(srcWgInterfaceIP, "/")[0]
		cidr := ""
		if idx := strings.Index(srcWgInterfaceIP, "/"); idx >= 0 {
			cidr = srcWgInterfaceIP[idx:]
		}
		if strings.Contains(ipOnly, ":") {
			if targetV6Prefix != "" {
				lastSeg := ""
				if idx := strings.Index(ipOnly, "::"); idx >= 0 {
					lastSeg = ipOnly[idx+2:]
				}
				newWgInterfaceIP = targetV6Prefix + "::" + lastSeg + cidr
			}
		} else {
			if targetV4Prefix != "" {
				octets := strings.Split(ipOnly, ".")
				if len(octets) == 4 {
					newWgInterfaceIP = targetV4Prefix + "." + octets[3] + cidr
				}
			}
		}
	}

	return newAllowedIPs, newWgInterfaceIP, conflicts
}

// copyPeerRelatedData copies bypass networks, routing rules, and connect credentials
func (g *Gateway) copyPeerRelatedData(ctx context.Context, db *sql.DB, srcPeerID, newPeerID, srcInterfaceID, targetInterfaceID int, isCrossAgent bool) {
	// Copy peer bypass networks
	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks (peer_id, network, description, enabled, priority, created_at, updated_at)
		SELECT $1, network, description, enabled, priority, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_bypass_networks WHERE peer_id = $2
		ON CONFLICT (peer_id, network) DO NOTHING`,
		newPeerID, srcPeerID)
	if err == nil {
		if affected, _ := result.RowsAffected(); affected > 0 {
			logger.Info("[PeerCloneMove] Copied %d bypass networks for peer %d → %d", affected, srcPeerID, newPeerID)
		}
	}

	// Copy routing rules (if source peer has one)
	var routingPolicy, roundRobinRegion, clientProtocol, exitProtocol, protocolPreference string
	var roundRobinInterval int
	err = db.QueryRowContext(ctx, `
		SELECT COALESCE(routing_policy, 'geo_nearest'), COALESCE(round_robin_region, ''),
			COALESCE(round_robin_interval_seconds, 300),
			COALESCE(client_protocol, 'wireguard'), COALESCE(exit_protocol, 'wireguard'),
			COALESCE(protocol_preference, 'any')
		FROM peer_routing_rules WHERE peer_id = $1 AND enabled = true LIMIT 1`,
		srcPeerID,
	).Scan(&routingPolicy, &roundRobinRegion, &roundRobinInterval, &clientProtocol, &exitProtocol, &protocolPreference)
	if err == nil {
		// For cross-agent: routing_provider_peer_id = NULL (auto-select on connect)
		_, err = db.ExecContext(ctx, `
			INSERT INTO peer_routing_rules
				(server_interface_id, peer_id, routing_policy, round_robin_region,
				 round_robin_interval_seconds, client_protocol, exit_protocol, protocol_preference,
				 enabled, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
			DO UPDATE SET routing_policy = $3, updated_at = CURRENT_TIMESTAMP`,
			targetInterfaceID, newPeerID, routingPolicy, roundRobinRegion,
			roundRobinInterval, clientProtocol, exitProtocol, protocolPreference)
		if err != nil {
			logger.Info("[PeerCloneMove] WARNING: Failed to copy routing rule for peer %d: %v", srcPeerID, err)
		} else {
			logger.Info("[PeerCloneMove] Copied routing rule (policy=%s) for peer %d → %d", routingPolicy, srcPeerID, newPeerID)
		}
	}

	// Copy connect client credentials (generate new JWT secret)
	var hasCredentials bool
	_ = db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM connect_client_credentials WHERE peer_id = $1)`, srcPeerID).Scan(&hasCredentials)
	if hasCredentials {
		newSecret := make([]byte, 32)
		rand.Read(newSecret)
		_, err := db.ExecContext(ctx, `
			INSERT INTO connect_client_credentials (peer_id, jwt_secret, hostname, os, arch, enrolled_via, created_at, updated_at)
			SELECT $1, $3, hostname, os, arch, enrolled_via, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
			FROM connect_client_credentials WHERE peer_id = $2
			ON CONFLICT (peer_id) DO NOTHING`,
			newPeerID, srcPeerID, hex.EncodeToString(newSecret))
		if err != nil {
			logger.Info("[PeerCloneMove] WARNING: Failed to copy connect credentials for peer %d: %v", srcPeerID, err)
		} else {
			logger.Info("[PeerCloneMove] Copied connect credentials for peer %d → %d (new JWT secret)", srcPeerID, newPeerID)
		}
	}
}

// removePeerFromSource removes a peer from the source interface (for move operations)
func (g *Gateway) removePeerFromSource(ctx context.Context, db *sql.DB, peerID int, src *peerSourceData) {
	// 1. Remove from agent
	_, err := g.SendCommandAndWait(src.AgentID, "remove_wireguard_peer", map[string]interface{}{
		"interface":  src.InterfaceName,
		"public_key": src.PublicKey,
	}, 15*time.Second)
	if err != nil {
		logger.Info("[PeerCloneMove] WARNING: Failed to remove peer %d from agent %s: %v (DB will still be cleaned up)", peerID, src.AgentID, err)
	}

	// 2. Remove related data from DB
	_, _ = db.ExecContext(ctx, `DELETE FROM peer_bypass_networks WHERE peer_id = $1`, peerID)
	_, _ = db.ExecContext(ctx, `DELETE FROM peer_routing_rules WHERE peer_id = $1`, peerID)
	_, _ = db.ExecContext(ctx, `DELETE FROM connect_client_credentials WHERE peer_id = $1`, peerID)

	// 3. Remove peer record
	_, err = db.ExecContext(ctx, `DELETE FROM wireguard_peers WHERE id = $1`, peerID)
	if err != nil {
		logger.Info("[PeerCloneMove] WARNING: Failed to delete source peer %d from DB: %v", peerID, err)
	} else {
		logger.Info("[PeerCloneMove] Removed source peer %d from interface %s on %s", peerID, src.InterfaceName, src.AgentID)
	}
}

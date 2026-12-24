package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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
	// SourceInterfaceID is internal bookkeeping for the post-loop IPSec
	// re-deploy of the interface a moved connection was taken from; it is not
	// part of the API contract.
	SourceInterfaceID int `json:"-"`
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
	// DeployError reports a failed post-clone/move agent re-deploy. The DB
	// rows in Results are correct, but the agent config of at least one
	// interface is stale until the next deploy.
	DeployError string `json:"deploy_error,omitempty"`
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
	// RoutingPolicy / DNSOnly / ExpiresAt are plain per-peer settings the clone
	// must be born with: they are absolute (never re-homed), and a clone that
	// starts without them is only repaired on the next twin reconcile.
	// RoutingPolicy is read through COALESCE(...,''), so "" means SQL NULL —
	// it must be written back as NULL, not as an empty string.
	RoutingPolicy string
	DNSOnly       bool
	ExpiresAt     sql.NullTime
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
	existingCount, _ := repository.NewWireGuardSQL(db).CountPeersByPublicKeyOnInterface(ctx, target.ID, src.PublicKey)
	if existingCount > 0 {
		result.Status = "error"
		keyPreview := src.PublicKey
		if len(keyPreview) > 12 {
			keyPreview = keyPreview[:12]
		}
		result.Error = fmt.Sprintf("peer with public key %s... already exists on target interface", keyPreview)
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
	return g.deployClonedPeer(ctx, db, src, target, newAllowedIPs, newWgInterfaceIP, mode, result)
}

// deployClonedPeer creates a copy of src with the given addresses on the target
// interface: first on the site, then in the database, and removes the source
// when the peer is moved.
func (g *Gateway) deployClonedPeer(
	ctx context.Context, db *sql.DB,
	src *peerSourceData, target *targetInterfaceInfo,
	newAllowedIPs, newWgInterfaceIP, mode string, result PeerCloneMoveResult,
) PeerCloneMoveResult {
	peerID := src.ID
	result.TargetIP = newAllowedIPs
	var err error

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
	targetObfEnabled, _ := repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceObfuscationEnabled(ctx, target.ID)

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
	err = repository.NewWireGuardSQL(db).InsertWireGuardClonePeerRow(ctx,
		target.ID, src.PublicKey, src.PeerName, newPrivKeyEnc, newPSKEnc,
		src.EncryptionMethod, src.Endpoint, newAllowedIPs, src.PersistentKeepalive,
		src.PeerType, src.UserID, src.CountryCode, newWgInterfaceIP, src.PeerNetworks, src.ServerNetworks,
		src.NetworkNamespace, src.OverlayAutostart, src.ObfuscationOverrides,
		nullIfEmpty(src.RoutingPolicy), src.DNSOnly, src.ExpiresAt,
	).Scan(&newPeerID)
	if err != nil {
		logger.Error("[PeerCloneMove] Peer %d deployed to agent but DB insert failed: %v", peerID, err)
		result.Status = "error"
		result.Error = fmt.Sprintf("the copy could not be saved: %v", err)
		// Without a record nobody could remove it from the console.
		if _, undoErr := g.SendCommandAndWait(target.AgentID, "remove_wireguard_peer", map[string]interface{}{
			"interface":           target.InterfaceName,
			"public_key":          src.PublicKey,
			"obfuscation_enabled": targetObfEnabled,
		}, 30*time.Second); undoErr != nil {
			logger.Error("[PeerCloneMove] Peer %d stays on %s without a record: %v", peerID, target.InterfaceName, undoErr)
			result.Error += " (and it is still active on the target site)"
		}
		return result
	}

	result.NewPeerID = newPeerID
	// The agent confirmed the peer above; record it, or a later delete treats the
	// row as orphaned (see HandleDeletePeer).
	if flagErr := repository.NewWireGuardSQL(db).SetPeerInConfigFile(ctx, newPeerID, true); flagErr != nil {
		logger.Warning("[PeerCloneMove] peer %d in_config_file=true failed: %v - the next WireGuard sync corrects it", newPeerID, flagErr)
	}

	// 7. Copy related data
	g.copyPeerRelatedData(ctx, db, peerID, newPeerID, src.InterfaceID, target.ID, isCrossAgent)

	// 8. If mode == "move": remove from source
	if mode == "move" {
		// The device's OpenVPN and IPSec clients stay with it.
		if err := repository.NewConnectEnrollmentSQL(db).MoveDeviceClients(ctx, peerID, newPeerID); err != nil {
			logger.Error("[PeerCloneMove] Clients of the device of peer %d were not reassigned to %d: %v", peerID, newPeerID, err)
		}
		if err := g.removePeerFromSource(ctx, db, peerID, src); err != nil {
			result.Status = "error"
			result.Error = fmt.Sprintf("copied to %s, but still on %s as well: %v. Delete it there once the site is reachable.",
				target.InterfaceName, src.InterfaceName, err)
			return result
		}
	}

	result.Status = "ok"
	logger.Info("[PeerCloneMove] Peer %d (%s) %sd successfully → new peer %d on %s", peerID, src.PeerName, mode, newPeerID, target.InterfaceName)
	return result
}

// loadTargetInterface loads target interface metadata for any protocol
func (g *Gateway) loadTargetInterface(ctx context.Context, db *sql.DB, interfaceID int) (*targetInterfaceInfo, error) {
	t := &targetInterfaceInfo{}
	// Try WireGuard first
	err := repository.NewWireGuardSQL(db).GetInterfaceForCloneTargetRow(ctx, interfaceID).Scan(
		&t.ID, &t.InterfaceName, &t.AgentID, &t.Address, &t.InterfaceRole,
	)
	if err == nil {
		t.Protocol = "wireguard"
		return t, nil
	}
	// Try OpenVPN
	err = repository.NewOpenVPNSQL(db).GetInterfaceForCloneTargetRow(ctx, interfaceID).Scan(
		&t.ID, &t.InterfaceName, &t.AgentID, &t.Address, &t.InterfaceRole,
	)
	if err == nil {
		t.Protocol = "openvpn"
		return t, nil
	}
	// Try IPSec
	err = repository.NewIPSecSQL(db).GetInterfaceForCloneTargetRow(ctx, interfaceID).Scan(
		&t.ID, &t.InterfaceName, &t.AgentID, &t.Address, &t.InterfaceRole,
	)
	if err == nil {
		t.Protocol = "ipsec"
		return t, nil
	}
	return nil, fmt.Errorf("interface not found in any protocol table")
}

// loadSourcePeer loads complete peer data from database
func (g *Gateway) loadSourcePeer(ctx context.Context, db *sql.DB, peerID int) (*peerSourceData, error) {
	src := &peerSourceData{}
	err := repository.NewWireGuardSQL(db).GetSourcePeerForCloneRow(ctx, peerID).Scan(
		&src.ID, &src.PeerName, &src.PublicKey,
		&src.PrivateKeyEncrypted, &src.PresharedKeyEnc,
		&src.EncryptionMethod, &src.Endpoint,
		&src.AllowedIPs, &src.PersistentKeepalive,
		&src.PeerType, &src.UserID, &src.CountryCode,
		&src.WgInterfaceIP, &src.PeerNetworks, &src.ServerNetworks,
		&src.NetworkNamespace, &src.OverlayAutostart,
		&src.InterfaceID, &src.InterfaceName, &src.AgentID,
		&src.ObfuscationOverrides,
		&src.RoutingPolicy, &src.DNSOnly, &src.ExpiresAt,
	)
	if err != nil {
		return nil, err
	}
	return src, nil
}

// collectUsedIPs returns maps of used IPv4 and IPv6 addresses on an interface
func (g *Gateway) collectUsedIPs(ctx context.Context, db *sql.DB, interfaceID int) (map[string]bool, map[string]bool, error) {
	usedIPs := make(map[string]bool)
	usedIPv6s := make(map[string]bool)

	rows, err := repository.NewWireGuardSQL(db).ListPeerAllowedIPsByInterfaceRows(ctx, interfaceID)
	if err = readRows(rows, err, func() error {
		var allowedIPs string
		if err := rows.Scan(&allowedIPs); err != nil {
			return err
		}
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
		return nil
	}); err != nil {
		return nil, nil, err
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
// Networks behind the peer stay as they are: they exist independently of the tunnel.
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

		if p, err := parseWGPrefix(part); err == nil && !p.IsSingleIP() && p == p.Masked() {
			if usedIPs[ipOnly] || usedIPv6s[ipOnly] {
				conflicts = append(conflicts, part)
			} else {
				remappedParts = append(remappedParts, part)
			}
			continue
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
	wgRepo := repository.NewWireGuardSQL(db)

	// Copy peer bypass networks. The error must never be discarded: this INSERT
	// targeted dropped columns for months and failed on every call, and because
	// the result was swallowed the clones simply came up with no bypass/excluded
	// networks and looked healthy.
	affected, err := wgRepo.CopyPeerBypassNetworksToClone(ctx, newPeerID, srcPeerID)
	switch {
	case err != nil:
		logger.Warning("[PeerCloneMove] Failed to copy bypass networks for peer %d → %d: %v", srcPeerID, newPeerID, err)
	case affected > 0:
		logger.Info("[PeerCloneMove] Copied %d bypass networks for peer %d → %d", affected, srcPeerID, newPeerID)
	}

	// Copy routing rules (if source peer has one)
	var routingPolicy, roundRobinRegion, clientProtocol, exitProtocol, protocolPreference string
	var roundRobinInterval int
	err = wgRepo.GetSourcePeerRoutingRuleRow(ctx, srcPeerID).Scan(
		&routingPolicy, &roundRobinRegion, &roundRobinInterval, &clientProtocol, &exitProtocol, &protocolPreference,
	)
	if err == nil {
		// For cross-agent: routing_provider_peer_id = NULL (auto-select on connect)
		err = wgRepo.UpsertCopyOfPeerRoutingRule(ctx,
			targetInterfaceID, newPeerID, routingPolicy, roundRobinRegion,
			roundRobinInterval, clientProtocol, exitProtocol, protocolPreference,
		)
		if err != nil {
			logger.Info("[PeerCloneMove] WARNING: Failed to copy routing rule for peer %d: %v", srcPeerID, err)
		} else {
			logger.Info("[PeerCloneMove] Copied routing rule (policy=%s) for peer %d → %d", routingPolicy, srcPeerID, newPeerID)
		}
	}

	// Copy connect client credentials (generate new JWT secret)
	hasCredentials, _ := wgRepo.ExistsConnectClientCredentialsByPeer(ctx, srcPeerID)
	if hasCredentials {
		newSecret := make([]byte, 32)
		rand.Read(newSecret)
		// The secret is stored sealed; a plain hex value would still work and
		// be sealed at the next gateway start, so a sealing failure is not fatal.
		stored := hex.EncodeToString(newSecret)
		if sealed, serr := sealCredentialSecret(g.agentKeyManager, stored); serr == nil {
			stored = sealed
		}
		err := wgRepo.CopyConnectClientCredentials(ctx, newPeerID, srcPeerID, stored)
		if err != nil {
			logger.Info("[PeerCloneMove] WARNING: Failed to copy connect credentials for peer %d: %v", srcPeerID, err)
		} else {
			logger.Info("[PeerCloneMove] Copied connect credentials for peer %d → %d (new JWT secret)", srcPeerID, newPeerID)
		}
	}
}

// removePeerFromSource removes a moved peer from its old interface. The record
// goes only when the site has removed the peer: a key that still opens the old
// tunnel must not disappear from the console.
func (g *Gateway) removePeerFromSource(ctx context.Context, db *sql.DB, peerID int, src *peerSourceData) error {
	// 1. Remove from agent. obfuscation_enabled selects the AWG conf
	// dir + tool on the agent (issue #10) — without it an obfuscated
	// source interface keeps the moved peer in its running config.
	obfEnabled, _ := repository.NewWireGuardSQL(db).IsInterfaceObfuscationEnabled(ctx, src.InterfaceID)
	_, err := g.SendCommandAndWait(src.AgentID, "remove_wireguard_peer", map[string]interface{}{
		"interface":           src.InterfaceName,
		"public_key":          src.PublicKey,
		"obfuscation_enabled": obfEnabled,
	}, 15*time.Second)
	if err != nil {
		logger.Error("[PeerCloneMove] Failed to remove peer %d from agent %s: %v (record kept)", peerID, src.AgentID, err)
		return fmt.Errorf("the site did not remove it: %w", err)
	}

	// 2. Remove related data from DB
	wgRepo := repository.NewWireGuardSQL(db)
	_ = wgRepo.DeletePeerBypassNetworks(ctx, peerID)
	_ = wgRepo.DeletePeerRoutingRules(ctx, peerID)
	_ = wgRepo.DeleteConnectClientCredentials(ctx, peerID)

	// 3. Remove peer record
	_, err = wgRepo.DeletePeer(ctx, peerID)
	if err != nil {
		return fmt.Errorf("its record could not be deleted: %w", err)
	}
	logger.Info("[PeerCloneMove] Removed source peer %d from interface %s on %s", peerID, src.InterfaceName, src.AgentID)
	return nil
}

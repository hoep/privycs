package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"strings"
	"time"
)

// PeerCloneMoveAPIRequest is the HTTP request body for peer clone/move
type PeerCloneMoveAPIRequest struct {
	PeerIDs           []int  `json:"peer_ids"`
	TargetInterfaceID int    `json:"target_interface_id"`
	Mode              string `json:"mode"`           // "clone" or "move"
	Protocol          string `json:"protocol"`       // "wireguard", "openvpn", "ipsec" (default: wireguard)
	AllowReassign     bool   `json:"allow_reassign"` // if true, assign next free IP on conflict instead of failing
}

// HandlePeerCloneMovePreview returns what would happen without executing
func (g *Gateway) HandlePeerCloneMovePreview(w http.ResponseWriter, r *http.Request) {
	var req PeerCloneMoveAPIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if err := validateCloneMoveRequest(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	db := g.dbManager.GetDB()

	// Load target interface
	target, err := g.loadTargetInterface(r.Context(), db, req.TargetInterfaceID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, fmt.Sprintf("Target interface %d not found", req.TargetInterfaceID), nil)
		return
	}

	// For non-WireGuard, use simplified preview
	if req.Protocol == "openvpn" || req.Protocol == "ipsec" {
		g.handleNonWGPreview(r.Context(), w, db, req, target)
		return
	}

	// Collect used IPs (WireGuard only)
	usedIPs, usedIPv6s, err := g.collectUsedIPs(r.Context(), db, req.TargetInterfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to collect used IPs", nil)
		return
	}

	targetV4Prefix, targetV6Prefix := parseInterfacePrefixes(target.Address)

	type previewItem struct {
		PeerID      int    `json:"peer_id"`
		PeerName    string `json:"peer_name"`
		SourceIP    string `json:"source_ip"`
		TargetIP    string `json:"target_ip"`
		Status      string `json:"status"` // "ok", "ip_conflict", "reassigned", "error"
		Error       string `json:"error,omitempty"`
		SourceAgent string `json:"source_agent"`
		TargetAgent string `json:"target_agent"`
	}
	var items []previewItem

	for _, peerID := range req.PeerIDs {
		src, err := g.loadSourcePeer(r.Context(), db, peerID)
		if err != nil {
			items = append(items, previewItem{PeerID: peerID, Status: "error", Error: fmt.Sprintf("peer not found: %v", err)})
			continue
		}

		// Check duplicate public key
		var existingCount int
		_ = db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1 AND public_key = $2`,
			target.ID, src.PublicKey).Scan(&existingCount)
		if existingCount > 0 {
			items = append(items, previewItem{
				PeerID: peerID, PeerName: src.PeerName, SourceIP: src.AllowedIPs,
				SourceAgent: src.AgentID, TargetAgent: target.AgentID,
				Status: "error", Error: "public key already exists on target interface",
			})
			continue
		}

		newAllowedIPs, _, ipConflicts := remapPeerIPs(src.AllowedIPs, src.WgInterfaceIP, targetV4Prefix, targetV6Prefix, usedIPs, usedIPv6s)

		item := previewItem{
			PeerID:      peerID,
			PeerName:    src.PeerName,
			SourceIP:    src.AllowedIPs,
			TargetIP:    newAllowedIPs,
			SourceAgent: src.AgentID,
			TargetAgent: target.AgentID,
		}

		if len(ipConflicts) > 0 {
			if req.AllowReassign {
				// Find next free IPs as alternative
				altIPv4 := findNextFreeIPv4(target.Address, usedIPs)
				altIPv6 := findNextFreeIPv6(target.Address, usedIPv6s)
				altParts := []string{}
				if altIPv4 != "" {
					altParts = append(altParts, altIPv4)
				}
				if altIPv6 != "" {
					altParts = append(altParts, altIPv6)
				}
				item.TargetIP = strings.Join(altParts, ",")
				item.Status = "reassigned"
				item.Error = fmt.Sprintf("original IP(s) %s in use, reassigned to %s", strings.Join(ipConflicts, ", "), item.TargetIP)
				// Mark reassigned IPs as used for subsequent peers
				for _, ip := range altParts {
					ipOnly := strings.Split(ip, "/")[0]
					if strings.Contains(ipOnly, ":") {
						usedIPv6s[ipOnly] = true
					} else {
						usedIPs[ipOnly] = true
					}
				}
			} else {
				item.Status = "ip_conflict"
				item.Error = fmt.Sprintf("IP(s) already in use: %s (enable allow_reassign to auto-assign)", strings.Join(ipConflicts, ", "))
			}
		} else {
			item.Status = "ok"
			// Mark mapped IPs as used for subsequent peers in the batch
			for _, ip := range strings.Split(newAllowedIPs, ",") {
				ip = strings.TrimSpace(ip)
				ipOnly := strings.Split(ip, "/")[0]
				if strings.Contains(ipOnly, ":") {
					usedIPv6s[ipOnly] = true
				} else {
					usedIPs[ipOnly] = true
				}
			}
		}

		items = append(items, item)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"mode":             req.Mode,
		"target_interface": target.InterfaceName,
		"target_agent":     target.AgentID,
		"allow_reassign":   req.AllowReassign,
		"peers":            items,
	})
}

// HandlePeerCloneMoveExecute executes the clone/move operation
func (g *Gateway) HandlePeerCloneMoveExecute(w http.ResponseWriter, r *http.Request) {
	var req PeerCloneMoveAPIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if err := validateCloneMoveRequest(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()

	logger.Info("[PeerCloneMove] Starting %s for %d peers → interface %d (allow_reassign=%v)",
		req.Mode, len(req.PeerIDs), req.TargetInterfaceID, req.AllowReassign)

	// Dispatch to protocol-specific handler
	resp, err := g.executePeerCloneMoveMultiProtocol(ctx, req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// executePeerCloneMoveWithReassign wraps executePeerCloneMove with IP reassignment support
func (g *Gateway) executePeerCloneMoveWithReassign(ctx context.Context, req PeerCloneMoveAPIRequest) (*PeerCloneMoveResponse, error) {
	db := g.dbManager.GetDB()

	target, err := g.loadTargetInterface(ctx, db, req.TargetInterfaceID)
	if err != nil {
		return nil, fmt.Errorf("target interface %d: %w", req.TargetInterfaceID, err)
	}

	agent := g.GetAgentByID(target.AgentID)
	if agent == nil {
		return nil, fmt.Errorf("target agent %s is not connected", target.AgentID)
	}

	usedIPs, usedIPv6s, err := g.collectUsedIPs(ctx, db, req.TargetInterfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to collect used IPs: %w", err)
	}

	targetV4Prefix, targetV6Prefix := parseInterfacePrefixes(target.Address)

	resp := &PeerCloneMoveResponse{Mode: req.Mode}

	for _, peerID := range req.PeerIDs {
		// Pre-check IP conflicts and handle reassignment if needed
		src, err := g.loadSourcePeer(ctx, db, peerID)
		if err != nil {
			resp.Results = append(resp.Results, PeerCloneMoveResult{
				SourcePeerID: peerID, Status: "error", Error: fmt.Sprintf("load peer: %v", err),
			})
			resp.Summary.Total++
			resp.Summary.Failed++
			continue
		}

		_, _, ipConflicts := remapPeerIPs(src.AllowedIPs, src.WgInterfaceIP, targetV4Prefix, targetV6Prefix, usedIPs, usedIPv6s)

		if len(ipConflicts) > 0 && req.AllowReassign {
			// Override source AllowedIPs with next free IPs on target
			altIPv4 := findNextFreeIPv4(target.Address, usedIPs)
			altIPv6 := findNextFreeIPv6(target.Address, usedIPv6s)
			altParts := []string{}
			if altIPv4 != "" {
				altParts = append(altParts, altIPv4)
			}
			if altIPv6 != "" {
				altParts = append(altParts, altIPv6)
			}
			if len(altParts) == 0 {
				resp.Results = append(resp.Results, PeerCloneMoveResult{
					SourcePeerID: peerID, PeerName: src.PeerName, Status: "error",
					Error: "IP conflict and no free IPs available on target interface",
				})
				resp.Summary.Total++
				resp.Summary.Failed++
				continue
			}
			// Temporarily override the source allowed_ips and wg_interface_ip in the DB query
			// We do this by directly processing with remapped IPs
			result := g.processOnePeerWithOverrideIPs(ctx, db, peerID, target, strings.Join(altParts, ","), altIPv4, usedIPs, usedIPv6s, req.Mode)
			resp.Results = append(resp.Results, result)
			resp.Summary.Total++
			if result.Status == "ok" {
				resp.Summary.Success++
				for _, ip := range altParts {
					ipOnly := strings.Split(ip, "/")[0]
					if strings.Contains(ipOnly, ":") {
						usedIPv6s[ipOnly] = true
					} else {
						usedIPs[ipOnly] = true
					}
				}
			} else {
				resp.Summary.Failed++
			}
		} else {
			// Normal processing (no conflict or conflict without reassign)
			result := g.processOnePeer(ctx, db, peerID, target, targetV4Prefix, targetV6Prefix, usedIPs, usedIPv6s, req.Mode)
			resp.Results = append(resp.Results, result)
			resp.Summary.Total++
			if result.Status == "ok" {
				resp.Summary.Success++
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
	}

	return resp, nil
}

// processOnePeerWithOverrideIPs processes a peer with explicitly assigned IPs (for reassignment)
func (g *Gateway) processOnePeerWithOverrideIPs(
	ctx context.Context, db *sql.DB,
	peerID int, target *targetInterfaceInfo,
	overrideAllowedIPs, overrideWgInterfaceIP string,
	usedIPs, usedIPv6s map[string]bool,
	mode string,
) PeerCloneMoveResult {
	src, err := g.loadSourcePeer(ctx, db, peerID)
	if err != nil {
		return PeerCloneMoveResult{SourcePeerID: peerID, Status: "error", Error: fmt.Sprintf("load peer: %v", err)}
	}

	result := PeerCloneMoveResult{
		SourcePeerID: peerID,
		PeerName:     src.PeerName,
		SourceIP:     src.AllowedIPs,
		TargetIP:     overrideAllowedIPs,
	}

	// Check duplicate public key
	var existingCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1 AND public_key = $2`,
		target.ID, src.PublicKey).Scan(&existingCount)
	if existingCount > 0 {
		result.Status = "error"
		result.Error = fmt.Sprintf("peer with public key %s... already exists on target interface", src.PublicKey[:12])
		return result
	}

	// Decrypt PSK
	presharedKeyPlain := ""
	if src.PresharedKeyEnc != "" {
		presharedKeyPlain, err = g.agentKeyManager.DecryptWithAnyAgentKey(src.AgentID, src.PresharedKeyEnc)
		if err != nil {
			presharedKeyPlain, _ = g.agentKeyManager.decryptKey(src.PresharedKeyEnc)
		}
	}

	// Build allowed_ips list
	allowedIPsList := strings.Split(overrideAllowedIPs, ",")
	for i := range allowedIPsList {
		allowedIPsList[i] = strings.TrimSpace(allowedIPsList[i])
	}

	// AGENT-FIRST: Deploy to agent. obfuscation_enabled lookup matches
	// the peer_clone_move_service equivalent — see comment there.
	var targetObfEnabled bool
	_ = g.dbManager.GetDB().QueryRowContext(ctx,
		`SELECT COALESCE(obfuscation_enabled, false) FROM wireguard_interfaces WHERE id = $1`,
		target.ID).Scan(&targetObfEnabled)

	peerAddPayload := map[string]interface{}{
		"interface_name":       target.InterfaceName,
		"public_key":           src.PublicKey,
		"wg_interface_ip":      overrideWgInterfaceIP,
		"allowed_ips":          allowedIPsList,
		"persistent_keepalive": src.PersistentKeepalive,
		"obfuscation_enabled":  targetObfEnabled,
	}
	if presharedKeyPlain != "" {
		peerAddPayload["preshared_key"] = presharedKeyPlain
	}

	logger.Info("[PeerCloneMove] Deploying peer %d (%s) with reassigned IPs to agent %s", peerID, src.PeerName, target.AgentID)

	_, err = g.SendCommandAndWait(target.AgentID, "peer.add", peerAddPayload, 30*time.Second)
	if err != nil {
		result.Status = "error"
		result.Error = fmt.Sprintf("agent deploy failed: %v", err)
		return result
	}

	// Agent confirmed — write to DB
	isCrossAgent := src.AgentID != target.AgentID
	newPrivKeyEnc := src.PrivateKeyEncrypted
	newPSKEnc := src.PresharedKeyEnc
	if isCrossAgent {
		if src.PrivateKeyEncrypted != "" {
			if re, err := g.agentKeyManager.ReEncryptForAgent(src.AgentID, target.AgentID, src.PrivateKeyEncrypted); err == nil {
				newPrivKeyEnc = re
			}
		}
		if src.PresharedKeyEnc != "" {
			if re, err := g.agentKeyManager.ReEncryptForAgent(src.AgentID, target.AgentID, src.PresharedKeyEnc); err == nil {
				newPSKEnc = re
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
		src.EncryptionMethod, src.Endpoint, overrideAllowedIPs, src.PersistentKeepalive,
		src.PeerType, src.UserID, src.CountryCode, overrideWgInterfaceIP, src.PeerNetworks, src.ServerNetworks,
		src.NetworkNamespace, src.OverlayAutostart, src.ObfuscationOverrides,
	).Scan(&newPeerID)
	if err != nil {
		logger.Info("[PeerCloneMove] CRITICAL: Peer %d deployed to agent but DB insert failed: %v", peerID, err)
		result.Status = "error"
		result.Error = fmt.Sprintf("DB insert failed (peer deployed on agent): %v", err)
		return result
	}

	result.NewPeerID = newPeerID
	g.copyPeerRelatedData(ctx, db, peerID, newPeerID, src.InterfaceID, target.ID, isCrossAgent)

	if mode == "move" {
		g.removePeerFromSource(ctx, db, peerID, src)
	}

	result.Status = "ok"
	logger.Info("[PeerCloneMove] Peer %d (%s) %sd with reassigned IP → new peer %d", peerID, src.PeerName, mode, newPeerID)
	return result
}

// validateCloneMoveRequest validates the API request
func validateCloneMoveRequest(req *PeerCloneMoveAPIRequest) error {
	if len(req.PeerIDs) == 0 {
		return fmt.Errorf("peer_ids is required and must not be empty")
	}
	if req.TargetInterfaceID == 0 {
		return fmt.Errorf("target_interface_id is required")
	}
	if req.Mode != "clone" && req.Mode != "move" {
		return fmt.Errorf("mode must be 'clone' or 'move'")
	}
	if req.Protocol == "" {
		req.Protocol = "wireguard" // default
	}
	if req.Protocol != "wireguard" && req.Protocol != "openvpn" && req.Protocol != "ipsec" {
		return fmt.Errorf("protocol must be 'wireguard', 'openvpn', or 'ipsec'")
	}
	if len(req.PeerIDs) > 100 {
		return fmt.Errorf("maximum 100 peers per operation")
	}
	return nil
}

// executePeerCloneMoveMultiProtocol dispatches to protocol-specific handlers
func (g *Gateway) executePeerCloneMoveMultiProtocol(ctx context.Context, req PeerCloneMoveAPIRequest) (*PeerCloneMoveResponse, error) {
	db := g.dbManager.GetDB()

	target, err := g.loadTargetInterface(ctx, db, req.TargetInterfaceID)
	if err != nil {
		return nil, fmt.Errorf("target interface %d: %w", req.TargetInterfaceID, err)
	}

	agent := g.GetAgentByID(target.AgentID)
	if agent == nil {
		return nil, fmt.Errorf("target agent %s is not connected", target.AgentID)
	}

	resp := &PeerCloneMoveResponse{Mode: req.Mode}

	for _, peerID := range req.PeerIDs {
		var result PeerCloneMoveResult
		switch req.Protocol {
		case "openvpn":
			result = g.processOneOpenVPNClient(ctx, db, peerID, target, req.Mode)
		case "ipsec":
			result = g.processOneIPSecConnection(ctx, db, peerID, target, req.Mode)
		default:
			// WireGuard uses the existing flow with IP remapping
			return g.executePeerCloneMoveWithReassign(ctx, req)
		}
		resp.Results = append(resp.Results, result)
		resp.Summary.Total++
		if result.Status == "ok" {
			resp.Summary.Success++
		} else {
			resp.Summary.Failed++
		}
	}

	return resp, nil
}

// handleNonWGPreview generates preview for OpenVPN/IPSec clone/move (no IP remapping needed)
func (g *Gateway) handleNonWGPreview(ctx context.Context, w http.ResponseWriter, db *sql.DB, req PeerCloneMoveAPIRequest, target *targetInterfaceInfo) {
	type previewItem struct {
		PeerID      int    `json:"peer_id"`
		PeerName    string `json:"peer_name"`
		SourceIP    string `json:"source_ip"`
		TargetIP    string `json:"target_ip"`
		Status      string `json:"status"`
		Error       string `json:"error,omitempty"`
		SourceAgent string `json:"source_agent"`
		TargetAgent string `json:"target_agent"`
	}
	var items []previewItem

	for _, peerID := range req.PeerIDs {
		item := previewItem{PeerID: peerID, TargetAgent: target.AgentID}

		if req.Protocol == "openvpn" {
			src, err := g.loadOpenVPNClient(ctx, db, peerID)
			if err != nil {
				item.Status = "error"
				item.Error = fmt.Sprintf("client not found: %v", err)
			} else {
				item.PeerName = src.ClientName
				item.SourceIP = src.AssignedIP
				item.TargetIP = src.AssignedIP
				item.SourceAgent = src.AgentID
				var cnt int
				_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM openvpn_clients WHERE interface_id = $1 AND client_name = $2`,
					target.ID, src.ClientName).Scan(&cnt)
				if cnt > 0 {
					item.Status = "error"
					item.Error = fmt.Sprintf("client '%s' already exists on target", src.ClientName)
				} else {
					item.Status = "ok"
				}
			}
		} else if req.Protocol == "ipsec" {
			src, err := g.loadIPSecConnection(ctx, db, peerID)
			if err != nil {
				item.Status = "error"
				item.Error = fmt.Sprintf("connection not found: %v", err)
			} else {
				item.PeerName = src.ConnectionName
				item.SourceIP = src.VirtualIP
				item.TargetIP = src.VirtualIP
				item.SourceAgent = src.AgentID
				var cnt int
				_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ipsec_connections WHERE interface_id = $1 AND connection_name = $2`,
					target.ID, src.ConnectionName).Scan(&cnt)
				if cnt > 0 {
					item.Status = "error"
					item.Error = fmt.Sprintf("connection '%s' already exists on target", src.ConnectionName)
				} else {
					item.Status = "ok"
				}
			}
		}

		items = append(items, item)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"mode":             req.Mode,
		"protocol":         req.Protocol,
		"target_interface": target.InterfaceName,
		"target_agent":     target.AgentID,
		"peers":            items,
	})
}

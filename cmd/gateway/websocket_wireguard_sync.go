package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ipv4PrefixOf returns the IPv4 prefix length from a comma-separated dual-stack
// address string (e.g. "10.0.0.1/24,fd::/64" -> 24), or -1 if there is none.
func ipv4PrefixOf(addr string) int {
	for _, part := range strings.Split(addr, ",") {
		part = strings.TrimSpace(part)
		if !strings.Contains(part, ".") {
			continue // not the IPv4 part
		}
		if i := strings.IndexByte(part, '/'); i >= 0 {
			if m, err := strconv.Atoi(strings.TrimSpace(part[i+1:])); err == nil {
				return m
			}
		}
	}
	return -1
}

// warnIfSubnetMaskShrank emits a warning (log + dashboard activity event) when the
// agent's live config reports a SMALLER IPv4 subnet than what was stored. The
// mirror-back still applies it (no block), but a shrink (e.g. /24 -> /32) almost
// always means a stale/wrong on-disk config the operator should check.
func (g *Gateway) warnIfSubnetMaskShrank(agentID, interfaceName, prior, incoming string) {
	oldMask := ipv4PrefixOf(prior)
	newMask := ipv4PrefixOf(incoming)
	if oldMask <= 0 || newMask <= oldMask {
		return // new interface, no IPv4, or not a shrink
	}

	msg := fmt.Sprintf("Interface %s: agent config reports a /%d IPv4 mask, shrinking the stored /%d (config: %s). Applied, but the on-disk config may be stale/wrong.",
		interfaceName, newMask, oldMask, incoming)
	logger.Warning("[SUBNET-DRIFT] %s on %s: %s", interfaceName, agentID, msg)

	_ = g.LogSystemEvent(&SystemActivityEvent{
		EventType:     "interface_subnet_mask_shrink",
		EventCategory: "configuration",
		Severity:      "warning",
		Success:       false,
		TargetType:    "wireguard_interface",
		TargetID:      interfaceName,
		TargetName:    interfaceName,
		ErrorMessage:  msg,
		Metadata: map[string]interface{}{
			"agent_id":    agentID,
			"old_address": prior,
			"new_address": incoming,
			"old_mask":    oldMask,
			"new_mask":    newMask,
		},
	})
}

// handleWireGuardSync processes encrypted WireGuard interface sync from agent
func (g *Gateway) handleWireGuardSync(agent *AgentConnection, msg GatewayMessage) {
	// Convert message data to InterfaceSyncPayload
	payloadData, err := convertToInterfaceSyncPayload(msg.Data)
	if err != nil {
		logger.Error("Failed to parse WireGuard sync payload from agent %s: %v", agent.ID, err)
		return
	}

	// Validate agent ID matches
	if payloadData.AgentID != agent.ID {
		logger.Error("Agent ID mismatch in WireGuard sync - expected %s, got %s", agent.ID, payloadData.AgentID)
		return
	}

	// Store encrypted interface data in database
	if err := g.storeEncryptedInterface(payloadData); err != nil {
		logger.Error("Failed to store encrypted WireGuard interface from agent %s: %v", agent.ID, err)
		return
	}

	logger.Info("Stored encrypted WireGuard interface %s from agent %s with %d peers",
		payloadData.InterfaceName, agent.ID, len(payloadData.Peers))
}

// convertToInterfaceSyncPayload converts map data to InterfaceSyncPayload struct
func convertToInterfaceSyncPayload(data map[string]interface{}) (InterfaceSyncPayload, error) {
	// Use JSON marshaling/unmarshaling for type conversion
	jsonData, err := json.Marshal(data)
	if err != nil {
		return InterfaceSyncPayload{}, fmt.Errorf("failed to marshal data: %w", err)
	}

	var payload InterfaceSyncPayload
	if err := json.Unmarshal(jsonData, &payload); err != nil {
		return InterfaceSyncPayload{}, fmt.Errorf("failed to unmarshal to InterfaceSyncPayload: %w", err)
	}

	return payload, nil
}

// storeEncryptedInterface stores interface with encrypted keys in database
func (g *Gateway) storeEncryptedInterface(payload InterfaceSyncPayload) error {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return fmt.Errorf("database manager not available")
	}

	db := g.dbManager.GetDB()

	// Skip interfaces that belong to overlay namespace peers
	// These interfaces run inside network namespaces and should not be synced as separate interfaces
	// The config files exist in /etc/wireguard/ but the interface runs in ns-{peer_name}
	//
	// Check 1: Pattern-based detection for VPN provider peers (XX-XX-... or XX-XXX-... format)
	// Examples: AT-VIE-MV-001, BE-WS-BRU-GUILD, UA-WS-DUB-KHAL
	// Provider codes can be 2-4 letters (WS=Windscribe, MV=Mullvad, etc.)
	// This catches overlay peer configs even if they were deleted from DB
	var matchesOverlayPattern bool
	err := db.QueryRowContext(context.Background(), `SELECT $1 ~ '^[A-Z]{2}-[A-Z]{2,4}-'`, payload.InterfaceName).Scan(&matchesOverlayPattern)
	if err == nil && matchesOverlayPattern {
		logger.Debug("Skipping interface sync for %s - matches overlay peer naming pattern (XX-XXX-...)", payload.InterfaceName)
		return nil
	}

	// Check 2: DB-based detection for peers with active namespace OR on overlay_providers interfaces
	var isOverlayPeer bool
	err = db.QueryRowContext(context.Background(), `
		SELECT EXISTS(
			SELECT 1 FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE p.peer_name = $1
			AND (p.network_namespace IS NOT NULL OR i.interface_role = 'overlay_providers')
		)
	`, payload.InterfaceName).Scan(&isOverlayPeer)
	if err == nil && isOverlayPeer {
		logger.Debug("Skipping interface sync for %s - belongs to overlay provider peer", payload.InterfaceName)
		return nil
	}

	// Begin transaction
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		// ErrTxDone = already committed: the deferred rollback is a no-op then
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			logger.Warning("Failed to rollback transaction: %v", err)
		}
	}()

	// Upsert interface with encrypted private key
	logger.Info("[SYNC-DEBUG] Interface %s from %s: type=%q role=%q mode=%q", payload.InterfaceName, payload.AgentID, payload.InterfaceType, payload.InterfaceRole, payload.InterfaceMode)

	// Capture the currently stored address BEFORE the upsert so we can warn (not
	// block) when the agent's live config would SHRINK the configured IPv4 mask.
	var priorAddress string
	_ = tx.QueryRowContext(context.Background(),
		`SELECT COALESCE(address, '') FROM wireguard_interfaces WHERE agent_id = $1 AND interface_name = $2`,
		payload.AgentID, payload.InterfaceName).Scan(&priorAddress)

	var interfaceID int
	// Note on obfuscation_enabled / obfuscation_config: this round-trip sync
	// is the agent reporting its live on-disk config back to the gateway. The
	// agent does NOT currently parse AWG fields from the conf file, so the sync
	// payload has no obfuscation info. For NEW rows we INSERT defaults
	// (FALSE, NULL). For existing rows we deliberately do NOT touch the AWG
	// columns in the ON CONFLICT branch — they remain whatever the gateway-side
	// API set previously. This preserves AWG configuration across sync cycles.
	err = tx.QueryRowContext(context.Background(), `
		INSERT INTO wireguard_interfaces (
			agent_id, interface_name, interface_type, interface_role, interface_mode,
			listen_port, private_key_encrypted, public_key, address, dns, mtu,
			pre_up, post_up, pre_down, post_down, config_file_path,
			config_file_mtime, status, updated_at, autostart,
			obfuscation_enabled, obfuscation_config
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, true, FALSE, NULL)
		ON CONFLICT (agent_id, interface_name) DO UPDATE SET
			interface_type = EXCLUDED.interface_type,
			-- Always preserve existing role - agent auto-detection is unreliable
			-- (e.g. cloned interfaces without PostUp NAT rules get detected as 'overlay')
			interface_role = COALESCE(NULLIF(wireguard_interfaces.interface_role, ''), NULLIF(EXCLUDED.interface_role, ''), wireguard_interfaces.interface_role),
			interface_mode = EXCLUDED.interface_mode,
			listen_port = EXCLUDED.listen_port,
			-- NEVER overwrite a stored secret with an empty agent report: agents report
			-- public state (pubkey, peers, handshakes) but do NOT send the private key back,
			-- so EXCLUDED.private_key_encrypted is empty on every sync. Preserve the DB value
			-- unless the agent genuinely supplied a non-empty one (mirrors public_key below).
			private_key_encrypted = COALESCE(NULLIF(EXCLUDED.private_key_encrypted, ''), wireguard_interfaces.private_key_encrypted),
			public_key = COALESCE(NULLIF(EXCLUDED.public_key, ''), wireguard_interfaces.public_key),
			address = EXCLUDED.address,
			dns = EXCLUDED.dns,
			mtu = EXCLUDED.mtu,
			pre_up = EXCLUDED.pre_up,
			post_up = EXCLUDED.post_up,
			pre_down = EXCLUDED.pre_down,
			post_down = EXCLUDED.post_down,
			config_file_path = EXCLUDED.config_file_path,
			config_file_mtime = EXCLUDED.config_file_mtime,
			status = EXCLUDED.status,
			updated_at = EXCLUDED.updated_at
			-- obfuscation_enabled / obfuscation_config intentionally NOT updated here
		RETURNING id`,
		payload.AgentID, payload.InterfaceName, payload.InterfaceType,
		payload.InterfaceRole, payload.InterfaceMode,
		payload.ListenPort, payload.PrivateKeyEncrypted, payload.PublicKey,
		strings.Join(payload.Address, ","), strings.Join(payload.DNS, ","),
		payload.MTU,
		// Hook scripts joined with newlines for multi-line support
		strings.Join(payload.PreUp, "\n"), strings.Join(payload.PostUp, "\n"),
		strings.Join(payload.PreDown, "\n"), strings.Join(payload.PostDown, "\n"),
		payload.ConfigFilePath, payload.ConfigFileMTime, payload.Status, time.Now(),
	).Scan(&interfaceID)

	if err != nil {
		return fmt.Errorf("failed to save interface: %w", err)
	}

	// Warn (do NOT block) when the live config shrank the configured IPv4 mask.
	g.warnIfSubnetMaskShrank(payload.AgentID, payload.InterfaceName, priorAddress, strings.Join(payload.Address, ","))

	// First, mark all existing peers as NOT in config file (will be updated if they appear in sync)
	_, err = tx.ExecContext(context.Background(), `UPDATE wireguard_peers SET in_config_file = false WHERE interface_id = $1`, interfaceID)
	if err != nil {
		return fmt.Errorf("failed to reset in_config_file flags: %w", err)
	}

	// Upsert peers (preserve manually set peer_name and peer_type)
	for _, peer := range payload.Peers {
		// Calculate health_status based on is_connected and last_handshake
		// Simple logic: connected with recent handshake = healthy, connected without = degraded, not connected = offline
		healthStatus := "offline"
		if peer.IsConnected {
			if peer.LastHandshake != nil && time.Since(*peer.LastHandshake) < 3*time.Minute {
				healthStatus = "healthy"
			} else {
				healthStatus = "degraded"
			}
		}

		_, err = tx.ExecContext(context.Background(), `
			INSERT INTO wireguard_peers (
				interface_id, public_key, peer_name, preshared_key_encrypted,
				endpoint, allowed_ips, persistent_keepalive, peer_type,
				last_handshake, rx_bytes, tx_bytes, is_connected, latency_ms,
				health_status, in_config_file, created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
			ON CONFLICT (interface_id, public_key)
			DO UPDATE SET
				peer_name = COALESCE(NULLIF(EXCLUDED.peer_name, ''), wireguard_peers.peer_name, ''),
				-- Same secret-preservation rule as the interface private key above: the agent
				-- never reports per-peer PSKs, so EXCLUDED.preshared_key_encrypted is empty on
				-- every sync. Keep the stored PSK unless the agent supplied a non-empty one.
				preshared_key_encrypted = COALESCE(NULLIF(EXCLUDED.preshared_key_encrypted, ''), wireguard_peers.preshared_key_encrypted),
				endpoint = CASE WHEN EXCLUDED.is_connected = true THEN EXCLUDED.endpoint ELSE wireguard_peers.endpoint END,
				allowed_ips = EXCLUDED.allowed_ips,
				persistent_keepalive = EXCLUDED.persistent_keepalive,
				peer_type = COALESCE(NULLIF(wireguard_peers.peer_type, 'other'), 'other'),
				last_handshake = EXCLUDED.last_handshake,
				rx_bytes = EXCLUDED.rx_bytes,
				tx_bytes = EXCLUDED.tx_bytes,
				is_connected = EXCLUDED.is_connected,
				latency_ms = EXCLUDED.latency_ms,
				health_status = EXCLUDED.health_status,
				in_config_file = true,
				updated_at = CURRENT_TIMESTAMP`,
			interfaceID, peer.PublicKey, peer.PeerName, peer.PresharedKeyEncrypted,
			peer.Endpoint, strings.Join(peer.AllowedIPs, ","), peer.PersistentKeepalive,
			"other", peer.LastHandshake, peer.RxBytes, peer.TxBytes,
			peer.IsConnected, peer.LatencyMs, healthStatus, true, time.Now(), time.Now(),
		)
		if err != nil {
			return fmt.Errorf("failed to save peer %s: %w", peer.PublicKey, err)
		}
	}

	logger.Debug("Agent sync marked %d peers as in_config_file=true for interface %d", len(payload.Peers), interfaceID)

	// Cross-reference from existing peers with same public_key on other interfaces:
	// Copy private_key_encrypted, server_networks, and peer_type if the discovered
	// peer is missing them. This enables client config downloads and correct AllowedIPs
	// for auto-discovered Site2Site peers whose keys were originally generated via the API.
	crossRefCount := 0
	for _, peer := range payload.Peers {
		result, execErr := tx.ExecContext(context.Background(), `
			UPDATE wireguard_peers dst
			SET private_key_encrypted = COALESCE(NULLIF(dst.private_key_encrypted, ''), src.private_key_encrypted),
			    encryption_method = COALESCE(NULLIF(dst.encryption_method, ''), src.encryption_method),
			    server_networks = COALESCE(NULLIF(dst.server_networks, ''), src.server_networks),
			    peer_type = CASE WHEN dst.peer_type = 'other' AND src.peer_type != 'other'
			                     THEN src.peer_type ELSE dst.peer_type END
			FROM (
				SELECT private_key_encrypted, encryption_method, server_networks, peer_type
				FROM wireguard_peers
				WHERE public_key = $2
				  AND id NOT IN (SELECT id FROM wireguard_peers WHERE interface_id = $1 AND public_key = $2)
				  AND (private_key_encrypted IS NOT NULL AND private_key_encrypted != ''
				       OR server_networks IS NOT NULL AND server_networks != '')
				LIMIT 1
			) src
			WHERE dst.interface_id = $1
			  AND dst.public_key = $2
			  AND (
			    (dst.private_key_encrypted IS NULL OR dst.private_key_encrypted = '')
			    OR (dst.server_networks IS NULL OR dst.server_networks = '')
			    OR dst.peer_type = 'other'
			  )`,
			interfaceID, peer.PublicKey,
		)
		if execErr != nil {
			logger.Warning("Failed to cross-reference peer data for %s: %v", peer.PublicKey, execErr)
		} else if rows, _ := result.RowsAffected(); rows > 0 {
			crossRefCount++
			logger.Info("Cross-referenced data for peer %s from existing peer record", peer.PeerName)
		}
	}
	if crossRefCount > 0 {
		logger.Info("Cross-referenced data for %d peers on interface %d", crossRefCount, interfaceID)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

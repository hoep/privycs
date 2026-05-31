package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ipsecConnectionSource holds data for cloning an IPSec connection
type ipsecConnectionSource struct {
	ID               int
	ConnectionName   string
	InterfaceID      int
	InterfaceName    string
	AgentID          string
	RemoteID         string
	RemoteIDType     string
	RemoteAddress    string
	RemotePort       int
	LocalTS          string
	RemoteTS         string
	ConnectionType   string
	StartAction      string
	CloseAction      string
	DPDAction        string
	AuthMethod       string
	RemoteCertID     int
	PSKEncrypted     string
	EAPIdentity      string
	EAPPwdEncrypted  string
	VirtualIP        string
	VirtualIPv6      string
	RequestVirtualIP bool
	UserID           *string
	PeerNetworks     string
	InterfaceRole    string
}

// processOneIPSecConnection handles clone/move for a single IPSec connection
func (g *Gateway) processOneIPSecConnection(
	ctx context.Context, db *sql.DB,
	connID int, target *targetInterfaceInfo,
	mode string,
) PeerCloneMoveResult {
	src, err := g.loadIPSecConnection(ctx, db, connID)
	if err != nil {
		return PeerCloneMoveResult{SourcePeerID: connID, Status: "error", Error: fmt.Sprintf("load connection: %v", err)}
	}

	result := PeerCloneMoveResult{
		SourcePeerID: connID,
		PeerName:     src.ConnectionName,
		SourceIP:     src.VirtualIP,
	}

	// Check if connection name exists on target
	var existingCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ipsec_connections WHERE interface_id = $1 AND connection_name = $2`,
		target.ID, src.ConnectionName).Scan(&existingCount)
	if existingCount > 0 {
		result.Status = "error"
		result.Error = fmt.Sprintf("connection '%s' already exists on target interface", src.ConnectionName)
		return result
	}

	// AGENT-FIRST: Add connection to target agent
	logger.Info("[PeerCloneMove] Adding IPSec connection '%s' on agent %s", src.ConnectionName, target.AgentID)

	_, err = g.SendCommandAndWait(target.AgentID, "ipsec_add_connection", map[string]interface{}{
		"interface_name":  target.InterfaceName,
		"interface_id":    target.ID,
		"connection_name": src.ConnectionName,
		"child_name":      src.ConnectionName,
		"remote_id":       src.RemoteID,
		"remote_address":  src.RemoteAddress,
		"local_ts":        src.LocalTS,
		"remote_ts":       src.RemoteTS,
	}, 30*time.Second)
	if err != nil {
		result.Status = "error"
		result.Error = fmt.Sprintf("agent deploy failed: %v", err)
		return result
	}

	logger.Info("[PeerCloneMove] Agent confirmed IPSec connection deployed, saving to DB")

	// Re-encrypt PSK and EAP password for target agent if cross-agent
	// Re-seal the connection secrets for the target agent. PSK / EAP
	// values are stored plaintext today; reEncryptKeyMaterial copies a
	// plaintext value verbatim and re-seals a genuine envelope — either
	// way the result is usable on the clone, never an abort.
	isCrossAgent := src.AgentID != target.AgentID
	newPSK := src.PSKEncrypted
	newEAPPwd := src.EAPPwdEncrypted
	if isCrossAgent {
		newPSK = g.reEncryptKeyMaterial(src.AgentID, target.AgentID, src.PSKEncrypted)
		newEAPPwd = g.reEncryptKeyMaterial(src.AgentID, target.AgentID, src.EAPPwdEncrypted)
	}

	// Mirror the connection's remote/client certificate under the clone
	// interface's CA and deploy it, so certificate (pubkey) auth works on
	// the clone exactly as on the source. Verbatim copy → same client
	// cert validates against either side.
	var newRemoteCertID interface{} // NULL unless mirrored
	if src.RemoteCertID != 0 {
		var tgtCAID sql.NullInt64
		_ = db.QueryRowContext(ctx, `SELECT ca_id FROM ipsec_interfaces WHERE id = $1`, target.ID).Scan(&tgtCAID)
		if tgtCAID.Valid && tgtCAID.Int64 != 0 {
			rid, certPEM, keyPEM, _, cn, cerr := g.cloneIPSecCertUnderCA(ctx, db, src.RemoteCertID, int(tgtCAID.Int64))
			if cerr != nil {
				result.Status = "error"
				result.Error = fmt.Sprintf("clone remote cert: %v", cerr)
				return result
			}
			if derr := g.deployIPSecCertToAgent(target.AgentID, rid, cn, certPEM, keyPEM); derr != nil {
				result.Status = "error"
				result.Error = fmt.Sprintf("deploy remote cert: %v", derr)
				return result
			}
			newRemoteCertID = rid
		} else {
			logger.Warning("[PeerCloneMove] IPSec conn '%s' has remote_cert_id but clone interface %d has no CA — cert not mirrored", src.ConnectionName, target.ID)
		}
	}

	var newConnID int
	err = db.QueryRowContext(ctx, `
		INSERT INTO ipsec_connections
			(interface_id, connection_name, remote_id, remote_id_type, remote_address, remote_port,
			 local_ts, remote_ts, connection_type, start_action, close_action, dpd_action,
			 auth_method, remote_cert_id, psk_encrypted, eap_identity, eap_password_encrypted,
			 virtual_ip, virtual_ip_ipv6, request_virtual_ip, user_id, peer_networks,
			 created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id`,
		target.ID, src.ConnectionName, src.RemoteID, src.RemoteIDType, src.RemoteAddress, src.RemotePort,
		src.LocalTS, src.RemoteTS, src.ConnectionType, src.StartAction, src.CloseAction, src.DPDAction,
		src.AuthMethod, newRemoteCertID, newPSK, src.EAPIdentity, newEAPPwd,
		src.VirtualIP, src.VirtualIPv6, src.RequestVirtualIP, src.UserID, src.PeerNetworks,
	).Scan(&newConnID)
	if err != nil {
		logger.Info("[PeerCloneMove] CRITICAL: IPSec connection deployed on agent but DB insert failed: %v", err)
		result.Status = "error"
		result.Error = fmt.Sprintf("DB insert failed (deployed on agent): %v", err)
		return result
	}

	result.NewPeerID = newConnID
	result.TargetIP = src.VirtualIP

	// Copy routing rules
	g.copyIPSecRoutingRule(ctx, db, connID, newConnID, target.ID)

	// Copy bypass networks
	_, _ = db.ExecContext(ctx, `
		INSERT INTO ipsec_bypass_networks (connection_id, network, description, enabled, priority, created_at, updated_at)
		SELECT $1, network, description, enabled, priority, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM ipsec_bypass_networks WHERE connection_id = $2
		ON CONFLICT DO NOTHING`, newConnID, connID)

	if mode == "move" {
		g.removeIPSecConnectionFromSource(ctx, db, connID, src)
	}

	result.Status = "ok"
	logger.Info("[PeerCloneMove] IPSec connection %d (%s) %sd → new connection %d on %s", connID, src.ConnectionName, mode, newConnID, target.InterfaceName)
	return result
}

func (g *Gateway) loadIPSecConnection(ctx context.Context, db *sql.DB, connID int) (*ipsecConnectionSource, error) {
	src := &ipsecConnectionSource{}
	err := db.QueryRowContext(ctx, `
		SELECT c.id, c.connection_name, c.interface_id, i.interface_name, i.agent_id,
			COALESCE(c.remote_id, ''), COALESCE(c.remote_id_type, 'keyid'),
			COALESCE(c.remote_address, ''), COALESCE(c.remote_port, 500),
			COALESCE(c.local_ts, ''), COALESCE(c.remote_ts, ''),
			COALESCE(c.connection_type, 'tunnel'),
			COALESCE(c.start_action, 'none'), COALESCE(c.close_action, 'none'), COALESCE(c.dpd_action, 'clear'),
			COALESCE(c.auth_method, 'pubkey'), COALESCE(c.remote_cert_id, 0),
			COALESCE(c.psk_encrypted, ''), COALESCE(c.eap_identity, ''), COALESCE(c.eap_password_encrypted, ''),
			COALESCE(c.virtual_ip, ''), COALESCE(c.virtual_ip_ipv6, ''),
			COALESCE(c.request_virtual_ip, false),
			c.user_id, COALESCE(c.peer_networks, ''),
			COALESCE(i.interface_role, 'server')
		FROM ipsec_connections c
		JOIN ipsec_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1`, connID,
	).Scan(&src.ID, &src.ConnectionName, &src.InterfaceID, &src.InterfaceName, &src.AgentID,
		&src.RemoteID, &src.RemoteIDType, &src.RemoteAddress, &src.RemotePort,
		&src.LocalTS, &src.RemoteTS, &src.ConnectionType,
		&src.StartAction, &src.CloseAction, &src.DPDAction,
		&src.AuthMethod, &src.RemoteCertID, &src.PSKEncrypted, &src.EAPIdentity, &src.EAPPwdEncrypted,
		&src.VirtualIP, &src.VirtualIPv6, &src.RequestVirtualIP,
		&src.UserID, &src.PeerNetworks, &src.InterfaceRole)
	return src, err
}

func (g *Gateway) copyIPSecRoutingRule(ctx context.Context, db *sql.DB, srcConnID, newConnID, targetInterfaceID int) {
	var routingPolicy, roundRobinRegion, clientProtocol, exitProtocol, protocolPreference string
	var roundRobinInterval int
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(routing_policy, 'geo_nearest'), COALESCE(round_robin_region, ''),
			COALESCE(round_robin_interval_seconds, 300),
			COALESCE(client_protocol, 'ipsec'), COALESCE(exit_protocol, 'wireguard'),
			COALESCE(protocol_preference, 'any')
		FROM peer_routing_rules WHERE ipsec_connection_id = $1 AND enabled = true LIMIT 1`,
		srcConnID,
	).Scan(&routingPolicy, &roundRobinRegion, &roundRobinInterval, &clientProtocol, &exitProtocol, &protocolPreference)
	if err == nil {
		_, _ = db.ExecContext(ctx, `
			INSERT INTO peer_routing_rules
				(server_interface_id, ipsec_connection_id, routing_policy, round_robin_region,
				 round_robin_interval_seconds, client_protocol, exit_protocol, protocol_preference,
				 enabled, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT DO NOTHING`,
			targetInterfaceID, newConnID, routingPolicy, roundRobinRegion,
			roundRobinInterval, clientProtocol, exitProtocol, protocolPreference)
		logger.Info("[PeerCloneMove] Copied IPSec routing rule (policy=%s) for connection %d → %d", routingPolicy, srcConnID, newConnID)
	}
}

func (g *Gateway) removeIPSecConnectionFromSource(ctx context.Context, db *sql.DB, connID int, src *ipsecConnectionSource) {
	_, _ = g.SendCommandAndWait(src.AgentID, "ipsec_remove_connection", map[string]interface{}{
		"interface_name":  src.InterfaceName,
		"interface_id":    src.InterfaceID,
		"connection_name": src.ConnectionName,
		"connection_id":   connID,
	}, 15*time.Second)

	_, _ = db.ExecContext(ctx, `DELETE FROM ipsec_bypass_networks WHERE connection_id = $1`, connID)
	_, _ = db.ExecContext(ctx, `DELETE FROM peer_routing_rules WHERE ipsec_connection_id = $1`, connID)
	_, _ = db.ExecContext(ctx, `DELETE FROM ipsec_connections WHERE id = $1`, connID)
	logger.Info("[PeerCloneMove] Removed source IPSec connection %d from %s", connID, src.InterfaceName)
}

// reEncryptIPSecConnectionSecretsForAgent re-seals every connection's PSK
// and EAP password under an interface for the target agent. The migrate
// path copies ipsec_connections via a raw SQL SELECT, so for a cross-
// agent twin those blobs are still sealed with the source agent's key
// and undecryptable on the clone. Best-effort per row — a failure leaves
// that row's secret as-is and logs, rather than aborting the migration.
func (g *Gateway) reEncryptIPSecConnectionSecretsForAgent(ctx context.Context, db *sql.DB, interfaceID int, srcAgentID, tgtAgentID string) {
	if srcAgentID == tgtAgentID || srcAgentID == "" || tgtAgentID == "" || g.agentKeyManager == nil {
		return
	}
	rows, err := db.QueryContext(ctx,
		`SELECT id, COALESCE(psk_encrypted, ''), COALESCE(eap_password_encrypted, '')
		   FROM ipsec_connections WHERE interface_id = $1`, interfaceID)
	if err != nil {
		logger.Warning("[MigrationService] IPSec secret re-encrypt: list connections failed: %v", err)
		return
	}
	type connSecret struct {
		id       int
		psk, eap string
	}
	var list []connSecret
	for rows.Next() {
		var c connSecret
		if rows.Scan(&c.id, &c.psk, &c.eap) == nil {
			list = append(list, c)
		}
	}
	_ = rows.Close()

	for _, c := range list {
		// reEncryptKeyMaterial returns the value unchanged for a
		// plaintext secret (the common case — PSK/EAP are plaintext)
		// and a re-sealed blob for a genuine envelope; write only when
		// it actually changed.
		ipsecRepo := repository.NewIPSecSQL(db)
		if c.psk != "" {
			if re := g.reEncryptKeyMaterial(srcAgentID, tgtAgentID, c.psk); re != c.psk {
				_ = ipsecRepo.SetConnectionEncryptedPSK(ctx, c.id, re)
			}
		}
		if c.eap != "" {
			if re := g.reEncryptKeyMaterial(srcAgentID, tgtAgentID, c.eap); re != c.eap {
				_ = ipsecRepo.SetConnectionEncryptedEAPPassword(ctx, c.id, re)
			}
		}
	}

	// ipsec_eap_users.password_encrypted shares the same encryption
	// envelope as ipsec_connections.eap_password_encrypted, so a cross-
	// agent twin needs the same re-seal pass. Without this the cloned
	// EAP usernames carry source-agent-sealed blobs the target agent
	// cannot decrypt -- every EAP-MSCHAPv2/EAP-MD5 login attempt fails
	// with a generic "credentials invalid" on the agent side.
	eapRows, err := db.QueryContext(ctx,
		`SELECT id, COALESCE(password_encrypted, '')
		   FROM ipsec_eap_users WHERE interface_id = $1`, interfaceID)
	if err != nil {
		logger.Warning("[MigrationService] IPSec EAP user re-encrypt: list users failed: %v", err)
		return
	}
	type eapUser struct {
		id  int
		pwd string
	}
	var users []eapUser
	for eapRows.Next() {
		var u eapUser
		if eapRows.Scan(&u.id, &u.pwd) == nil {
			users = append(users, u)
		}
	}
	_ = eapRows.Close()
	for _, u := range users {
		if u.pwd == "" {
			continue
		}
		if re := g.reEncryptKeyMaterial(srcAgentID, tgtAgentID, u.pwd); re != u.pwd {
			_, _ = db.ExecContext(ctx, `UPDATE ipsec_eap_users SET password_encrypted = $1 WHERE id = $2`, re, u.id)
		}
	}
}

package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"time"
)

// openvpnClientSource holds data for cloning an OpenVPN client
type openvpnClientSource struct {
	ID               int
	ClientName       string
	InterfaceID      int
	InterfaceName    string
	AgentID          string
	CertificateCN    string
	CertificatePEM   string
	PrivKeyEncrypted string
	AssignedIP       string
	AssignedIPv6     string
	PushRoutes       string
	IRoute           string
	CCDConfig        string
	UserID           *string
	InterfaceRole    string
}

// processOneOpenVPNClient handles clone/move for a single OpenVPN client
func (g *Gateway) processOneOpenVPNClient(
	ctx context.Context, db *sql.DB,
	clientID int, target *targetInterfaceInfo,
	mode string,
) PeerCloneMoveResult {
	// 1. Load source client
	src, err := g.loadOpenVPNClient(ctx, db, clientID)
	if err != nil {
		return PeerCloneMoveResult{SourcePeerID: clientID, Status: "error", Error: fmt.Sprintf("load client: %v", err)}
	}

	result := PeerCloneMoveResult{
		SourcePeerID: clientID,
		PeerName:     src.ClientName,
		SourceIP:     src.AssignedIP,
	}

	// 2. Check if client name already exists on target interface
	var existingCount int
	db.QueryRowContext(ctx, `SELECT COUNT(*) FROM openvpn_clients WHERE interface_id = $1 AND client_name = $2`,
		target.ID, src.ClientName).Scan(&existingCount)
	if existingCount > 0 {
		result.Status = "error"
		result.Error = fmt.Sprintf("client '%s' already exists on target interface", src.ClientName)
		return result
	}

	// 3. Get target interface CA for certificate generation
	var caID int
	var caCert, caKey string
	err = db.QueryRowContext(ctx, `
		SELECT oi.ca_id, COALESCE(c.certificate, ''), COALESCE(c.private_key, '')
		FROM openvpn_interfaces oi
		LEFT JOIN openvpn_cas c ON oi.ca_id = c.id
		WHERE oi.id = $1`, target.ID).Scan(&caID, &caCert, &caKey)
	if err != nil || caCert == "" {
		result.Status = "error"
		result.Error = "target interface has no CA configured for certificate generation"
		return result
	}

	// 4. AGENT-FIRST: Generate certificate on target agent
	logger.Info("[PeerCloneMove] Generating OpenVPN client cert for '%s' on agent %s", src.ClientName, target.AgentID)

	certResp, err := g.SendCommandAndWait(target.AgentID, "openvpn_create_client", map[string]interface{}{
		"interface_name": target.InterfaceName,
		"client_name":    src.ClientName,
		"client_type":    "device",
		"ca_id":          caID,
		"ca_cert":        caCert,
		"ca_key":         caKey,
		"days_valid":     365,
	}, 30*time.Second)
	if err != nil {
		result.Status = "error"
		result.Error = fmt.Sprintf("agent cert generation failed: %v", err)
		return result
	}

	// Extract generated cert/key from response
	certPEM, _ := certResp["certificate"].(string)
	keyPEM, _ := certResp["private_key"].(string)
	certCN, _ := certResp["common_name"].(string)
	certSerial, _ := certResp["serial"].(string)

	if certPEM == "" {
		result.Status = "error"
		result.Error = "agent returned empty certificate"
		return result
	}

	logger.Info("[PeerCloneMove] Agent confirmed OpenVPN client cert generated, saving to DB")

	// 5. Encrypt private key for target agent
	encryptedKey := ""
	if keyPEM != "" {
		if enc, err := g.agentKeyManager.EncryptWithAgentKey(target.AgentID, keyPEM); err == nil {
			encryptedKey = enc
		}
	}

	// 6. Insert into DB
	var newClientID int
	err = db.QueryRowContext(ctx, `
		INSERT INTO openvpn_clients
			(interface_id, client_name, user_id, certificate_cn, certificate_serial,
			 certificate_pem, private_key_encrypted, assigned_ip, assigned_ip_ipv6,
			 push_routes, iroute, ccd_config, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id`,
		target.ID, src.ClientName, src.UserID, certCN, certSerial,
		certPEM, encryptedKey, src.AssignedIP, src.AssignedIPv6,
		src.PushRoutes, src.IRoute, src.CCDConfig,
	).Scan(&newClientID)
	if err != nil {
		logger.Info("[PeerCloneMove] CRITICAL: OpenVPN cert generated on agent but DB insert failed: %v", err)
		result.Status = "error"
		result.Error = fmt.Sprintf("DB insert failed (cert generated on agent): %v", err)
		return result
	}

	result.NewPeerID = newClientID
	result.TargetIP = src.AssignedIP

	// 7. Copy routing rules
	g.copyOpenVPNClientRoutingRule(ctx, db, clientID, newClientID, target.ID)

	// 8. Update CCD on target agent
	if src.PushRoutes != "" || src.AssignedIP != "" || src.IRoute != "" {
		ccd := map[string]interface{}{
			"interface_name": target.InterfaceName,
			"client_name":    src.ClientName,
			"assigned_ip":    src.AssignedIP,
			"push_routes":    src.PushRoutes,
			"iroutes":        src.IRoute,
			"interface_role": target.InterfaceRole,
		}
		for k, v := range g.buildOpenVPNCCDIPv6Fields(ctx, target.ID, src.AssignedIP) {
			ccd[k] = v
		}
		g.SendCommandAndWait(target.AgentID, "openvpn_update_client_ccd", ccd, 15*time.Second)
	}

	// 9. If move: remove from source
	if mode == "move" {
		g.removeOpenVPNClientFromSource(ctx, db, clientID, src)
	}

	result.Status = "ok"
	logger.Info("[PeerCloneMove] OpenVPN client %d (%s) %sd → new client %d on %s", clientID, src.ClientName, mode, newClientID, target.InterfaceName)
	return result
}

func (g *Gateway) loadOpenVPNClient(ctx context.Context, db *sql.DB, clientID int) (*openvpnClientSource, error) {
	src := &openvpnClientSource{}
	err := db.QueryRowContext(ctx, `
		SELECT c.id, c.client_name, c.interface_id, i.interface_name, i.agent_id,
			COALESCE(c.certificate_cn, ''), COALESCE(c.certificate_pem, ''),
			COALESCE(c.private_key_encrypted, ''),
			COALESCE(c.assigned_ip, ''), COALESCE(c.assigned_ip_ipv6, ''),
			COALESCE(c.push_routes, ''), COALESCE(c.iroute, ''), COALESCE(c.ccd_config, ''),
			c.user_id, COALESCE(i.interface_role, 'server')
		FROM openvpn_clients c
		JOIN openvpn_interfaces i ON c.interface_id = i.id
		WHERE c.id = $1`, clientID,
	).Scan(&src.ID, &src.ClientName, &src.InterfaceID, &src.InterfaceName, &src.AgentID,
		&src.CertificateCN, &src.CertificatePEM, &src.PrivKeyEncrypted,
		&src.AssignedIP, &src.AssignedIPv6,
		&src.PushRoutes, &src.IRoute, &src.CCDConfig,
		&src.UserID, &src.InterfaceRole)
	return src, err
}

func (g *Gateway) copyOpenVPNClientRoutingRule(ctx context.Context, db *sql.DB, srcClientID, newClientID, targetInterfaceID int) {
	var routingPolicy, roundRobinRegion, clientProtocol, exitProtocol, protocolPreference string
	var roundRobinInterval int
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(routing_policy, 'geo_nearest'), COALESCE(round_robin_region, ''),
			COALESCE(round_robin_interval_seconds, 300),
			COALESCE(client_protocol, 'openvpn'), COALESCE(exit_protocol, 'wireguard'),
			COALESCE(protocol_preference, 'any')
		FROM peer_routing_rules WHERE openvpn_client_id = $1 AND enabled = true LIMIT 1`,
		srcClientID,
	).Scan(&routingPolicy, &roundRobinRegion, &roundRobinInterval, &clientProtocol, &exitProtocol, &protocolPreference)
	if err == nil {
		db.ExecContext(ctx, `
			INSERT INTO peer_routing_rules
				(server_interface_id, openvpn_client_id, routing_policy, round_robin_region,
				 round_robin_interval_seconds, client_protocol, exit_protocol, protocol_preference,
				 enabled, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT DO NOTHING`,
			targetInterfaceID, newClientID, routingPolicy, roundRobinRegion,
			roundRobinInterval, clientProtocol, exitProtocol, protocolPreference)
		logger.Info("[PeerCloneMove] Copied OpenVPN routing rule (policy=%s) for client %d → %d", routingPolicy, srcClientID, newClientID)
	}
}

func (g *Gateway) removeOpenVPNClientFromSource(ctx context.Context, db *sql.DB, clientID int, src *openvpnClientSource) {
	g.SendCommandAndWait(src.AgentID, "openvpn_delete_client", map[string]interface{}{
		"interface_name": src.InterfaceName,
		"client_name":    src.ClientName,
		"client_id":      clientID,
	}, 15*time.Second)

	db.ExecContext(ctx, `DELETE FROM peer_routing_rules WHERE openvpn_client_id = $1`, clientID)
	db.ExecContext(ctx, `DELETE FROM openvpn_clients WHERE id = $1`, clientID)
	logger.Info("[PeerCloneMove] Removed source OpenVPN client %d from %s", clientID, src.InterfaceName)
}

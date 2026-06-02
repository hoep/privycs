package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// openvpnClientSource holds data for cloning an OpenVPN client
type openvpnClientSource struct {
	ID                int
	ClientName        string
	InterfaceID       int
	InterfaceName     string
	AgentID           string
	CertificateCN     string
	CertificateSerial string
	CertificatePEM    string
	PrivKeyEncrypted  string
	AssignedIP        string
	AssignedIPv6      string
	PushRoutes        string
	IRoute            string
	CCDConfig         string
	UserID            *string
	InterfaceRole     string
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
	existingCount, _ := repository.NewOpenVPNSQL(db).CountClientsByNameOnInterface(ctx, target.ID, src.ClientName)
	if existingCount > 0 {
		result.Status = "error"
		result.Error = fmt.Sprintf("client '%s' already exists on target interface", src.ClientName)
		return result
	}

	// 3. Mirror the source client's certificate VERBATIM (digital-twin
	//    parity). The clone interface shares the source CA (the twin is
	//    created by interface migration, which copies ca_id + CA cert/key
	//    verbatim), so the exact same client certificate validates on
	//    both servers and one downloaded .ovpn profile works against
	//    either. We do NOT issue a new certificate. Only the private key
	//    is re-encrypted for the target agent; the certificate PEM is
	//    public and copied as-is.
	if src.CertificatePEM == "" {
		result.Status = "error"
		result.Error = "source client has no certificate to mirror"
		return result
	}
	certPEM := src.CertificatePEM
	certCN := src.CertificateCN
	certSerial := src.CertificateSerial
	encryptedKey := src.PrivKeyEncrypted
	// OpenVPN client keys are stored plaintext PEM (the "_encrypted"
	// column name is historical). A plaintext key is not agent-specific
	// and is copied verbatim; only a real agent-key envelope needs
	// re-sealing for the target agent.
	if src.PrivKeyEncrypted != "" && src.AgentID != target.AgentID &&
		!strings.Contains(src.PrivKeyEncrypted, "-----BEGIN") {
		re, rerr := g.agentKeyManager.ReEncryptForAgent(src.AgentID, target.AgentID, src.PrivKeyEncrypted)
		if rerr != nil {
			result.Status = "error"
			result.Error = fmt.Sprintf("re-encrypt client key for target agent failed: %v", rerr)
			return result
		}
		encryptedKey = re
	}
	logger.Info("[PeerCloneMove] Mirroring OpenVPN client cert '%s' (CN=%s) verbatim to %s", src.ClientName, certCN, target.InterfaceName)

	// 4. Insert into DB with the mirrored certificate
	var newClientID int
	err = repository.NewOpenVPNSQL(db).InsertClonedOpenVPNClientRow(ctx,
		target.ID, src.ClientName, src.UserID, certCN, certSerial,
		certPEM, encryptedKey, src.AssignedIP, src.AssignedIPv6,
		src.PushRoutes, src.IRoute, src.CCDConfig,
	).Scan(&newClientID)
	if err != nil {
		logger.Info("[PeerCloneMove] OpenVPN client mirror DB insert failed: %v", err)
		result.Status = "error"
		result.Error = fmt.Sprintf("DB insert failed: %v", err)
		return result
	}

	result.NewPeerID = newClientID
	result.TargetIP = src.AssignedIP

	// 5. Copy routing rules
	g.copyOpenVPNClientRoutingRule(ctx, db, clientID, newClientID, target.ID)

	// 6. Update CCD on target agent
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
		_, _ = g.SendCommandAndWait(target.AgentID, "openvpn_update_client_ccd", ccd, 15*time.Second)
	}

	// 7. If move: remove from source
	if mode == "move" {
		g.removeOpenVPNClientFromSource(ctx, db, clientID, src)
	}

	result.Status = "ok"
	logger.Info("[PeerCloneMove] OpenVPN client %d (%s) %sd → new client %d on %s", clientID, src.ClientName, mode, newClientID, target.InterfaceName)
	return result
}

func (g *Gateway) loadOpenVPNClient(ctx context.Context, db *sql.DB, clientID int) (*openvpnClientSource, error) {
	src := &openvpnClientSource{}
	err := repository.NewOpenVPNSQL(db).LoadOpenVPNClientForCloneRow(ctx, clientID).Scan(
		&src.ID, &src.ClientName, &src.InterfaceID, &src.InterfaceName, &src.AgentID,
		&src.CertificateCN, &src.CertificateSerial, &src.CertificatePEM, &src.PrivKeyEncrypted,
		&src.AssignedIP, &src.AssignedIPv6,
		&src.PushRoutes, &src.IRoute, &src.CCDConfig,
		&src.UserID, &src.InterfaceRole)
	return src, err
}

func (g *Gateway) copyOpenVPNClientRoutingRule(ctx context.Context, db *sql.DB, srcClientID, newClientID, targetInterfaceID int) {
	var routingPolicy, roundRobinRegion, clientProtocol, exitProtocol, protocolPreference string
	var roundRobinInterval int
	ovRepo := repository.NewOpenVPNSQL(db)
	err := ovRepo.GetOpenVPNClientRoutingRuleRow(ctx, srcClientID).
		Scan(&routingPolicy, &roundRobinRegion, &roundRobinInterval, &clientProtocol, &exitProtocol, &protocolPreference)
	if err == nil {
		_ = ovRepo.InsertOpenVPNClientRoutingRule(ctx,
			targetInterfaceID, newClientID, routingPolicy, roundRobinRegion,
			roundRobinInterval, clientProtocol, exitProtocol, protocolPreference)
		logger.Info("[PeerCloneMove] Copied OpenVPN routing rule (policy=%s) for client %d → %d", routingPolicy, srcClientID, newClientID)
	}
}

func (g *Gateway) removeOpenVPNClientFromSource(ctx context.Context, db *sql.DB, clientID int, src *openvpnClientSource) {
	_, _ = g.SendCommandAndWait(src.AgentID, "openvpn_delete_client", map[string]interface{}{
		"interface_name": src.InterfaceName,
		"client_name":    src.ClientName,
		"client_id":      clientID,
	}, 15*time.Second)

	ovRepo := repository.NewOpenVPNSQL(db)
	_ = ovRepo.DeleteClientRoutingRules(ctx, clientID)
	_ = ovRepo.DeleteClient(ctx, clientID)
	logger.Info("[PeerCloneMove] Removed source OpenVPN client %d from %s", clientID, src.InterfaceName)
}

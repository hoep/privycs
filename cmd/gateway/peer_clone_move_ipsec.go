package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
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
	ServerNetworks   string
	DeviceType       string
	InterfaceRole    string
}

// pgTextArrayToSlice decodes the Postgres array literal ({a,b}) carried by the
// text[] columns local_ts / remote_ts / peer_networks into a real slice. An
// empty array MUST decode to nil, not to an empty slice: the agent's
// getStringSliceArg falls back to its defaults only when the key is absent or
// carries a non-slice value, so an empty JSON array would strip the traffic
// selectors the create path leaves to that default.
func pgTextArrayToSlice(literal string) []string {
	trimmed := strings.TrimSpace(literal)
	trimmed = strings.TrimPrefix(trimmed, "{")
	trimmed = strings.TrimSuffix(trimmed, "}")
	var out []string
	for _, part := range strings.Split(trimmed, ",") {
		v := strings.Trim(strings.TrimSpace(part), `"`)
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

// processOneIPSecConnection handles clone/move for a single IPSec connection
func (g *Gateway) processOneIPSecConnection(
	ctx context.Context, db *sql.DB,
	connID int, target *targetInterfaceInfo,
	mode string,
) PeerCloneMoveResult {
	src, err := g.loadIPSecConnection(ctx, db, connID)
	if err != nil {
		// Only path in this function that returns before the first Info log:
		// without this warning a failing loader is invisible in the gateway log
		// while the twin engine still counts the add as done.
		logger.Warning("[PeerCloneMove] load IPSec connection %d failed: %v", connID, err)
		return PeerCloneMoveResult{SourcePeerID: connID, Status: "error", Error: fmt.Sprintf("load connection: %v", err)}
	}

	result := PeerCloneMoveResult{
		SourcePeerID:      connID,
		PeerName:          src.ConnectionName,
		SourceIP:          src.VirtualIP,
		SourceInterfaceID: src.InterfaceID,
	}

	// Check if connection name exists on target
	existingCount, _ := repository.NewIPSecSQL(db).CountConnectionsByNameOnInterface(ctx, target.ID, src.ConnectionName)
	if existingCount > 0 {
		result.Status = "error"
		result.Error = fmt.Sprintf("connection '%s' already exists on target interface", src.ConnectionName)
		return result
	}

	// AGENT-FIRST: Add connection to target agent
	logger.Info("[PeerCloneMove] Adding IPSec connection '%s' on agent %s", src.ConnectionName, target.AgentID)

	// Same traffic-selector resolution as the create path
	// (HandleCreateIPSecConnection): an explicit remote_ts wins, otherwise the
	// peer networks, otherwise nil so the agent keeps its own default.
	remoteTS := services.ResolveConnectionRemoteTS(
		pgTextArrayToSlice(src.RemoteTS), pgTextArrayToSlice(src.PeerNetworks))

	_, err = g.SendCommandAndWait(target.AgentID, "ipsec_add_connection", map[string]interface{}{
		"interface_name":  target.InterfaceName,
		"interface_id":    target.ID,
		"connection_name": src.ConnectionName,
		"child_name":      src.ConnectionName,
		"remote_id":       src.RemoteID,
		"remote_address":  src.RemoteAddress,
		"local_ts":        pgTextArrayToSlice(src.LocalTS),
		"remote_ts":       remoteTS,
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
		tgtCAID, _ := repository.NewIPSecSQL(db).GetInterfaceCAID(ctx, target.ID)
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
	err = repository.NewIPSecSQL(db).InsertClonedConnectionRow(ctx,
		target.ID, src.ConnectionName, src.RemoteID, src.RemoteIDType, src.RemoteAddress, src.RemotePort,
		src.LocalTS, src.RemoteTS, src.ConnectionType, src.StartAction, src.CloseAction, src.DPDAction,
		src.AuthMethod, newRemoteCertID, newPSK, src.EAPIdentity, newEAPPwd,
		src.VirtualIP, src.VirtualIPv6, src.RequestVirtualIP, src.UserID, src.PeerNetworks,
		src.DeviceType, src.ServerNetworks,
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
	_ = repository.NewIPSecSQL(db).CopyConnectionBypassNetworks(ctx, newConnID, connID)

	if mode == "move" {
		g.removeIPSecConnectionFromSource(ctx, db, connID, src)
	}

	result.Status = "ok"
	logger.Info("[PeerCloneMove] IPSec connection %d (%s) %sd → new connection %d on %s", connID, src.ConnectionName, mode, newConnID, target.InterfaceName)
	return result
}

func (g *Gateway) loadIPSecConnection(ctx context.Context, db *sql.DB, connID int) (*ipsecConnectionSource, error) {
	src := &ipsecConnectionSource{}
	err := repository.NewIPSecSQL(db).LoadConnectionForCloneRow(ctx, connID).Scan(
		&src.ID, &src.ConnectionName, &src.InterfaceID, &src.InterfaceName, &src.AgentID,
		&src.RemoteID, &src.RemoteIDType, &src.RemoteAddress, &src.RemotePort,
		&src.LocalTS, &src.RemoteTS, &src.ConnectionType,
		&src.StartAction, &src.CloseAction, &src.DPDAction,
		&src.AuthMethod, &src.RemoteCertID, &src.PSKEncrypted, &src.EAPIdentity, &src.EAPPwdEncrypted,
		&src.VirtualIP, &src.VirtualIPv6, &src.RequestVirtualIP,
		&src.UserID, &src.PeerNetworks, &src.ServerNetworks, &src.DeviceType,
		&src.InterfaceRole)
	return src, err
}

// redeployIPSecAfterCloneMove regenerates the swanctl config of every interface
// a successful IPSec clone/move touched: the target interface always, plus each
// source interface a connection was moved off. The agent has no working
// incremental connection command (ipsec_add_connection never writes
// swanctl.conf, ipsec_remove_connection never rewrites it), so a connection
// change only reaches strongSwan through a full interface re-deploy. Returns
// the first deploy error so the caller can report it instead of claiming a
// working connection.
func (g *Gateway) redeployIPSecAfterCloneMove(ctx context.Context, mode string, targetInterfaceID int, results []PeerCloneMoveResult) error {
	ifaceIDs := []int{targetInterfaceID}
	seen := map[int]bool{targetInterfaceID: true}
	if mode == "move" {
		for _, r := range results {
			if r.Status != "ok" || r.SourceInterfaceID == 0 || seen[r.SourceInterfaceID] {
				continue
			}
			seen[r.SourceInterfaceID] = true
			ifaceIDs = append(ifaceIDs, r.SourceInterfaceID)
		}
	}
	var firstErr error
	for _, ifaceID := range ifaceIDs {
		if err := g.deployIPSecInterfaceToAgent(ctx, ifaceID); err != nil {
			logger.Warning("[PeerCloneMove] IPSec interface %d re-deploy failed: %v", ifaceID, err)
			if firstErr == nil {
				firstErr = fmt.Errorf("ipsec re-deploy interface %d: %w", ifaceID, err)
			}
			continue
		}
		logger.Info("[PeerCloneMove] IPSec interface %d re-deployed", ifaceID)
	}
	return firstErr
}

func (g *Gateway) copyIPSecRoutingRule(ctx context.Context, db *sql.DB, srcConnID, newConnID, targetInterfaceID int) {
	var routingPolicy, roundRobinRegion, clientProtocol, exitProtocol, protocolPreference string
	var roundRobinInterval int
	ipsecRepo := repository.NewIPSecSQL(db)
	err := ipsecRepo.GetConnectionRoutingRuleRow(ctx, srcConnID).Scan(
		&routingPolicy, &roundRobinRegion, &roundRobinInterval, &clientProtocol, &exitProtocol, &protocolPreference)
	if err == nil {
		_ = ipsecRepo.InsertConnectionRoutingRule(ctx,
			targetInterfaceID, newConnID, routingPolicy, roundRobinRegion,
			roundRobinInterval, clientProtocol, exitProtocol, protocolPreference)
		logger.Info("[PeerCloneMove] Copied IPSec routing rule (policy=%s) for connection %d → %d", routingPolicy, srcConnID, newConnID)
	}
}

func (g *Gateway) removeIPSecConnectionFromSource(ctx context.Context, db *sql.DB, connID int, src *ipsecConnectionSource) {
	// child_name is required by the agent handler; without it the command is
	// rejected and the source child SA is never terminated. The source config
	// itself is rewritten by the interface re-deploy the caller issues after
	// the DB rows are gone.
	if _, err := g.SendCommandAndWait(src.AgentID, "ipsec_remove_connection", map[string]interface{}{
		"interface_name":  src.InterfaceName,
		"interface_id":    src.InterfaceID,
		"connection_name": src.ConnectionName,
		"child_name":      src.ConnectionName,
		"connection_id":   connID,
	}, 15*time.Second); err != nil {
		logger.Warning("[PeerCloneMove] agent %s ipsec_remove_connection for '%s' failed: %v — source config is rewritten by the follow-up interface re-deploy",
			src.AgentID, src.ConnectionName, err)
	}

	ipsecRepo := repository.NewIPSecSQL(db)
	_ = ipsecRepo.DeleteConnectionBypassNetworks(ctx, connID)
	_ = ipsecRepo.DeleteConnectionRoutingRules(ctx, connID)
	_ = ipsecRepo.DeleteConnection(ctx, connID)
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
	rows, err := repository.NewIPSecSQL(db).ListConnectionSecretsRows(ctx, interfaceID)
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
	eapRows, err := repository.NewIPSecSQL(db).ListEAPUserSecretsRows(ctx, interfaceID)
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
			_ = repository.NewIPSecSQL(db).SetEAPUserEncryptedPassword(ctx, u.id, re)
		}
	}
}

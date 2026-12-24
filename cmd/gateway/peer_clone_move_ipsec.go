package main

import (
	"context"
	"database/sql"
	"errors"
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

	// Copy bypass networks. The error must never be discarded: this INSERT
	// targeted a dropped column and failed on every call, and because the result
	// was thrown away the clone simply came up with no bypass/excluded networks
	// and looked healthy. The connection itself is already deployed and stored,
	// so a copy failure degrades the clone's routing rather than voiding it —
	// hence a warning, not an error result.
	if err := repository.NewIPSecSQL(db).CopyConnectionBypassNetworks(ctx, newConnID, connID); err != nil {
		logger.Warning("[PeerCloneMove] Failed to copy IPSec bypass networks for connection %d → %d: %v",
			connID, newConnID, err)
	}

	// Carry the client's post-quantum PPK: the same client (and, on a twin,
	// the same profile) must present the same key on the target. Sealed with
	// the gateway master key, so a verbatim copy opens on any agent. A failure
	// is a warning: the target's next deploy gives the client a key of its
	// own, and twin sync copies the source's key on its next pass.
	if err := repository.NewIPSecSQL(db).CopyConnectionExpiry(ctx, newConnID, connID); err != nil {
		result.Status = "error"
		result.Error = fmt.Sprintf("the client was copied, but not when its access ends: %v", err)
		return result
	}
	if err := repository.NewIPSecSQL(db).CopyConnectionPPK(ctx, newConnID, connID); err != nil {
		logger.Warning("[PeerCloneMove] Failed to copy IPSec PPK for connection %d → %d: %v", connID, newConnID, err)
	}

	if mode == "move" {
		if err := g.removeIPSecConnectionFromSource(ctx, db, connID, src); err != nil {
			result.Status = "error"
			result.Error = fmt.Sprintf("copied to %s, but still on %s as well: %v. Delete it there once the site is reachable.",
				target.InterfaceName, src.InterfaceName, err)
			return result
		}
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

// resolveIPSecCloneProviderInterface returns the wireguard_interfaces id that the
// peer_routing_rules row of an IPSec connection on the interface targetInterfaceID
// must carry in server_interface_id.
//
// peer_routing_rules.server_interface_id is NOT NULL and FK-checked against
// wireguard_interfaces(id) — never against ipsec_interfaces. The value every live
// IPSec rule carries is the OWNING AGENT's overlay-PROVIDER WireGuard interface
// (interface_role='overlay_providers', wgVPNProviders*).
//
// The resolution MIRRORS OpenVPNSQL.resolveCloneProviderInterface — the rule the
// twin RECONCILE path uses — column for column, so the create path here can never
// write an interface the reconciler would then rewrite on every tick (which would
// redeploy the clone forever). Two rules for one column is how drift is born:
//
//  1. PREFER the parent interface's EXPLICIT ipsec_interfaces.overlay_provider_interface_id.
//     That is the column the IPSec routing engine's own creation path reads
//     (InsertIPSecRoutingRuleViaInterfaceRow / InsertAutoRoutingRuleRow), so
//     preferring it keeps this writer and that writer in agreement.
//  2. VALIDATE it before trusting it: that column has NO foreign key, so it counts
//     only when it really names a wireguard_interfaces row with
//     interface_role='overlay_providers' on the CLONE's OWN agent. server_interface_id
//     IS FK-checked, and pointing it at a foreign agent's interface is precisely the
//     class of bug this change closes — an unvalidated hint must not reintroduce it.
//  3. FALL BACK to the by-agent lookup when it is NULL or fails validation. This
//     covers the IPSec interfaces whose overlay_provider_interface_id is still NULL
//     (live: the 'server'-role ipsMobile1). The tie-break (ORDER BY id ASC LIMIT 1)
//     is the OpenVPN resolver's; live data has exactly one overlay_providers
//     interface per agent, so it never actually fires.
//
// On today's rows the two rules agree on every IPSec interface that has the column
// set (ipsShield1->2939, ipsShield2->188701, ipsShield3->358251, ipsShieldUS->355452),
// so this is a no-op on live data and a divergence guard on tomorrow's.
//
// ok=false means the target agent has no overlay-provider interface at all; the
// caller must then write NO rule — there is no legal value for a NOT NULL,
// FK-checked column — and log that it skipped.
func (g *Gateway) resolveIPSecCloneProviderInterface(ctx context.Context, db *sql.DB, targetInterfaceID int) (int, string, bool) {
	var agentID string
	var providerInterfaceID sql.NullInt64
	err := db.QueryRowContext(ctx, `
		SELECT i.agent_id,
		       COALESCE(
		           (SELECT w.id FROM wireguard_interfaces w
		             WHERE w.id = i.overlay_provider_interface_id
		               AND w.agent_id = i.agent_id
		               AND w.interface_role = 'overlay_providers'),
		           (SELECT w2.id FROM wireguard_interfaces w2
		             WHERE w2.agent_id = i.agent_id
		               AND w2.interface_role = 'overlay_providers'
		             ORDER BY w2.id ASC
		             LIMIT 1)
		       )
		  FROM ipsec_interfaces i
		 WHERE i.id = $1`, targetInterfaceID).Scan(&agentID, &providerInterfaceID)
	if err != nil {
		logger.Warning("[PeerCloneMove] IPSec routing rule: resolving overlay provider of target interface %d failed: %v",
			targetInterfaceID, err)
		return 0, "", false
	}
	if !providerInterfaceID.Valid {
		return 0, agentID, false
	}
	return int(providerInterfaceID.Int64), agentID, true
}

// warnOnDroppedIPSecExitBinding reports the source rule's exit binding that the
// clone's rule does NOT inherit.
//
// Exit IDs are interface-scoped: routing_provider_peer_id names a row the SOURCE
// agent hosts, and openvpn_exit_id has NO foreign key at all — copying such an ID
// onto a clone on a different agent is silent corruption, which is why
// InsertConnectionRoutingRule carries neither of them and the clone's rule is born
// with both NULL. That is also exactly what the twin RECONCILE path decided
// (SyncConnectionRoutingRuleToClone copies the POLICY but never the binding): the
// clone's own optimizer, applyDynamicIPSecRouting, re-selects an exit its agent
// actually hosts, and a copied binding would fight it on every tick.
//
// Leaving the column NULL is therefore correct — but it must not be SILENT, because a
// silent skip is what let this whole bug class hide. Live data has every enabled IPSec
// rule on an auto-select policy (geo_nearest / lowest_latency), so the clone re-selects
// and this warning does not fire in practice; it fires only if a source rule ever pins
// an exit by hand, where the operator does need to know the pin was not carried over.
func warnOnDroppedIPSecExitBinding(ctx context.Context, db *sql.DB, srcConnID, newConnID int, routingPolicy string) {
	var wgExit, ovExit sql.NullInt64
	err := db.QueryRowContext(ctx, `
		SELECT routing_provider_peer_id, openvpn_exit_id
		  FROM peer_routing_rules
		 WHERE ipsec_connection_id = $1 AND enabled = true
		 LIMIT 1`, srcConnID).Scan(&wgExit, &ovExit)
	if err != nil || (!wgExit.Valid && !ovExit.Valid) {
		return
	}
	logger.Warning("[PeerCloneMove] IPSec connection %d → %d: source rule pins an exit "+
		"(routing_provider_peer_id=%v, openvpn_exit_id=%v) that is scoped to the SOURCE agent — "+
		"the clone's rule is written with NO exit binding (policy=%s) and its own optimizer selects an exit its agent hosts",
		srcConnID, newConnID, wgExit, ovExit, routingPolicy)
}

// copyIPSecRoutingRule copies the source connection's enabled routing rule onto the
// cloned connection.
//
// server_interface_id used to be set to targetInterfaceID — an ipsec_interfaces id
// — while the column is FK-checked against wireguard_interfaces(id). Every insert
// therefore died with a foreign-key violation, the error was discarded, and the
// cloned connection came up with no routing rule at all while the clone/move
// reported success. It now carries the TARGET AGENT's overlay_providers WireGuard
// interface, and both the resolution failure and the insert failure are logged
// instead of swallowed.
func (g *Gateway) copyIPSecRoutingRule(ctx context.Context, db *sql.DB, srcConnID, newConnID, targetInterfaceID int) {
	var routingPolicy, roundRobinRegion, clientProtocol, exitProtocol, protocolPreference string
	var roundRobinInterval int
	ipsecRepo := repository.NewIPSecSQL(db)
	err := ipsecRepo.GetConnectionRoutingRuleRow(ctx, srcConnID).Scan(
		&routingPolicy, &roundRobinRegion, &roundRobinInterval, &clientProtocol, &exitProtocol, &protocolPreference)
	if err != nil {
		// No enabled rule on the source is the normal case for a plain client:
		// nothing to copy, and the clone's own routing engine creates a rule when
		// it first connects.
		if !errors.Is(err, sql.ErrNoRows) {
			logger.Warning("[PeerCloneMove] Failed to read IPSec routing rule of source connection %d: %v", srcConnID, err)
		}
		return
	}

	serverInterfaceID, agentID, ok := g.resolveIPSecCloneProviderInterface(ctx, db, targetInterfaceID)
	if !ok {
		logger.Warning("[PeerCloneMove] Target agent %q (ipsec interface %d) has no overlay_providers interface — no routing rule written for cloned connection %d",
			agentID, targetInterfaceID, newConnID)
		return
	}

	if err := ipsecRepo.InsertConnectionRoutingRule(ctx,
		serverInterfaceID, newConnID, routingPolicy, roundRobinRegion,
		roundRobinInterval, clientProtocol, exitProtocol, protocolPreference); err != nil {
		logger.Warning("[PeerCloneMove] Failed to copy IPSec routing rule for connection %d → %d: %v",
			srcConnID, newConnID, err)
		return
	}
	// The rule exists now, but its exit columns are NULL: they are agent-scoped and
	// are never copied. Say so instead of skipping silently.
	warnOnDroppedIPSecExitBinding(ctx, db, srcConnID, newConnID, routingPolicy)
	logger.Info("[PeerCloneMove] Copied IPSec routing rule (policy=%s, server_interface_id=%d) for connection %d → %d",
		routingPolicy, serverInterfaceID, srcConnID, newConnID)
}

// removeIPSecConnectionFromSource takes a moved client off its old interface.
// The record goes only when the site has let go of the client: a certificate
// that still opens the old tunnel must not disappear from the console.
func (g *Gateway) removeIPSecConnectionFromSource(ctx context.Context, db *sql.DB, connID int, src *ipsecConnectionSource) error {
	if g.GetAgentByID(src.AgentID) == nil {
		return errors.New("the site is offline")
	}
	session, err := g.loadIPSecClientSession(ctx, connID)
	if err != nil {
		return fmt.Errorf("load client: %w", err)
	}
	if err := g.endIPSecClientOnSite(ctx, session); err != nil {
		return err
	}
	if err := repository.NewIPSecSQL(db).DeleteConnection(ctx, connID); err != nil {
		return fmt.Errorf("delete the old record: %w", err)
	}
	logger.Info("[PeerCloneMove] Removed source IPSec connection %d from %s", connID, src.InterfaceName)
	return nil
}

// reEncryptIPSecConnectionSecretsForAgent re-seals every connection's PSK
// and EAP password under an interface for the target agent. The migrate
// path copies ipsec_connections via a raw SQL SELECT, so for a cross-
// agent twin those blobs are still sealed with the source agent's key
// and undecryptable on the clone. Best-effort per row — a failure leaves
// that row's secret as-is and logs, rather than aborting the migration.
//
// SCOPE — read this before adding a column here. This function re-seals
// AGENT-KEY material only, and it touches exactly two columns:
//
//	ipsec_connections.psk_encrypted          — agent-key (see below)
//	ipsec_connections.eap_password_encrypted — agent-key (see below)
//
// Neither appears in encryption_backfill.go's masterKeyEncryptedColumns, no
// write path encrypts them under the master key, and no read path decrypts
// them under the master key; per key_material.go's header they are among the
// "*_encrypted" columns whose encryption was left as a TODO and which in
// practice hold plaintext (live: 0 of 36 ipsec_connections rows carry a value
// at all). reEncryptKeyMaterial returns plaintext unchanged, so the pass is a
// no-op on today's data and re-seals correctly should a genuine agent-key
// envelope ever land there.
//
// ipsec_eap_users.password_encrypted is deliberately NOT re-sealed here — it
// is MASTER-KEY material. See the note at the end of this function; do not
// add it back.
func (g *Gateway) reEncryptIPSecConnectionSecretsForAgent(ctx context.Context, db *sql.DB, interfaceID int, srcAgentID, tgtAgentID string) error {
	if srcAgentID == tgtAgentID || srcAgentID == "" || tgtAgentID == "" || g.agentKeyManager == nil {
		return nil
	}
	rows, err := repository.NewIPSecSQL(db).ListConnectionSecretsRows(ctx, interfaceID)
	type connSecret struct {
		id       int
		psk, eap string
	}
	var list []connSecret
	if err := readRows(rows, err, func() error {
		var c connSecret
		if err := rows.Scan(&c.id, &c.psk, &c.eap); err != nil {
			return err
		}
		list = append(list, c)
		return nil
	}); err != nil {
		return fmt.Errorf("re-encrypt secrets: read connections: %w", err)
	}

	for _, c := range list {
		// reEncryptKeyMaterial returns the value unchanged for a
		// plaintext secret (the common case — PSK/EAP are plaintext)
		// and a re-sealed blob for a genuine envelope; write only when
		// it actually changed.
		ipsecRepo := repository.NewIPSecSQL(db)
		if c.psk != "" {
			if re := g.reEncryptKeyMaterial(srcAgentID, tgtAgentID, c.psk); re != c.psk {
				if err := ipsecRepo.SetConnectionEncryptedPSK(ctx, c.id, re); err != nil {
					return fmt.Errorf("re-encrypt secrets: store PSK of connection %d: %w", c.id, err)
				}
			}
		}
		if c.eap != "" {
			if re := g.reEncryptKeyMaterial(srcAgentID, tgtAgentID, c.eap); re != c.eap {
				if err := ipsecRepo.SetConnectionEncryptedEAPPassword(ctx, c.id, re); err != nil {
					return fmt.Errorf("re-encrypt secrets: store EAP password of connection %d: %w", c.id, err)
				}
			}
		}
	}

	// ipsec_eap_users.password_encrypted is NOT re-sealed here, and must
	// never be. It is MASTER-KEY field encryption, not agent-key material:
	//
	//   - encryption_backfill.go:43 lists {"ipsec_eap_users",
	//     "password_encrypted"} in masterKeyEncryptedColumns.
	//   - The write path (ipsec_eap_users_api.go, EncryptedString.Value ->
	//     encrypted_string.go:60) seals it with the MASTER key.
	//   - The ONLY reader (ipsec_eap_users_api.go:40-46, getIPSecEAPUsers,
	//     scanning into EncryptedString -> encrypted_string.go:93) tries the
	//     MASTER key and NOTHING else. On failure it does not error: it passes
	//     the raw stored blob through VERBATIM.
	//
	// This function once ran the column through reEncryptKeyMaterial on the
	// false premise that it shared the envelope of
	// ipsec_connections.eap_password_encrypted. It does not.
	// AgentKeyManager.ReEncryptForAgent (agent_key_manager.go:337-347) opens a
	// master envelope via its master-key fallback and then re-seals it with the
	// TARGET AGENT's key — so the clone's row held an agent-key blob that the
	// master-key-only reader could not open, and buildIPSecStartPayload
	// (ipsec_interfaces_api.go:751-757) handed that base64 blob to the agent as the
	// EAP secret. charon loads it happily and every EAP username/password login
	// on the clone fails; certificate (pubkey) auth is unaffected, which is why
	// this stayed latent. Live evidence: ipsShield3 / ipsShieldUS were sealed
	// with their agents' keys while ipsShield1 / ipsShield2 hold the correct
	// master envelope of the SAME plaintext.
	//
	// The master key is one gateway-wide key, identical for every agent, so a
	// clone needs NO re-seal at all: the verbatim copy that
	// MigrationService.copyIPSecEAPUsers makes is already readable everywhere.
	// Do not "restore" a re-seal pass here.
	return nil
}

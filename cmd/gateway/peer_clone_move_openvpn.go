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

	// 4. Re-home the client's addresses onto the TARGET interface's own pools.
	//    A twin clone no longer shares the source's subnet (the interface
	//    clone re-homes it, see rehomeOpenVPNClone), so a verbatim copy of
	//    assigned_ip would push the client an ifconfig-push address outside
	//    the clone server's ifconfig-pool: tunnel up, no route. When source
	//    and target DO share a subnet the re-home is the identity, so the
	//    move-mode and same-subnet cases are unchanged.
	assignedIP, assignedIPv6, ccdConfig := g.rehomeOpenVPNClientToTarget(ctx, db, src, target.ID)

	// 5. Insert into DB with the mirrored certificate
	var newClientID int
	err = repository.NewOpenVPNSQL(db).InsertClonedOpenVPNClientRow(ctx,
		target.ID, src.ClientName, src.UserID, certCN, certSerial,
		certPEM, encryptedKey, assignedIP, assignedIPv6,
		src.PushRoutes, src.IRoute, ccdConfig,
	).Scan(&newClientID)
	if err != nil {
		logger.Info("[PeerCloneMove] OpenVPN client mirror DB insert failed: %v", err)
		result.Status = "error"
		result.Error = fmt.Sprintf("DB insert failed: %v", err)
		return result
	}

	result.NewPeerID = newClientID
	result.TargetIP = assignedIP

	// 6. Copy routing rules. A failure here is NOT fatal to the clone -- the client
	//    row and its certificate already exist on the target -- but it is never
	//    silent: without a rule the client routes out the target agent's default
	//    route instead of its exit, so the miss is logged as a Warning and reported
	//    back on the result the API returns.
	if ruleErr := g.copyOpenVPNClientRoutingRule(ctx, db, clientID, newClientID, target.ID); ruleErr != nil {
		logger.Warning("[PeerCloneMove] OpenVPN client %d → %d: routing rule NOT copied, client will use the target agent's default route: %v",
			clientID, newClientID, ruleErr)
		result.Error = fmt.Sprintf("routing rule not copied: %v", ruleErr)
	}

	// 7. Copy the source client's bypass/excluded networks onto the clone. The
	//    CCD below re-states them as net_gateway exceptions; without the rows
	//    the clone starts with none and the full-tunnel push swallows the LANs
	//    the operator had excluded on the source.
	g.copyOpenVPNClientBypassNetworksToClone(ctx, db, clientID, newClientID)

	// 8. Update CCD on target agent, built from the shared builder so the clone
	//    lands with everything the create path produces (overlay full-tunnel +
	//    redirect-gateway defaults, pushed DNS, excluded networks). A partial
	//    CCD would leave the client on a full tunnel with no resolver, because
	//    the agent's push-reset drops the server-level pushes.
	if src.PushRoutes != "" || assignedIP != "" || src.IRoute != "" {
		ccd, _, ccdErr := g.buildOpenVPNClientCCDArgs(ctx, newClientID)
		if ccdErr != nil {
			logger.Info("[PeerCloneMove] WARNING: CCD build for cloned OpenVPN client %d failed: %v", newClientID, ccdErr)
		} else {
			_, _ = g.SendCommandAndWait(target.AgentID, "openvpn_update_client_ccd", ccd, 15*time.Second)
		}
	}

	// 9. If move: remove from source
	if mode == "move" {
		g.removeOpenVPNClientFromSource(ctx, db, clientID, src)
	}

	result.Status = "ok"
	logger.Info("[PeerCloneMove] OpenVPN client %d (%s) %sd → new client %d on %s", clientID, src.ClientName, mode, newClientID, target.InterfaceName)
	return result
}

// rehomeOpenVPNClientToTarget maps a source client's assigned addresses (and the
// addresses cached in its ccd_config) from the source interface's pools onto the
// target interface's pools, preserving the host part — the same transform
// rehomeOpenVPNClone applies when the twin interface is first created.
//
// This is what keeps the INCREMENTAL twin path honest: twin_autosync and the
// backstop worker clone every client added to the source after the twin already
// exists, and the clone's pools are no longer the source's. The agent turns
// assigned_ip straight into `ifconfig-push`, so a verbatim copy hands the client
// an address the clone server does not route.
//
// Best-effort by design: when either interface has no network of a family, or an
// address does not live in the source pool, the original value is returned
// unchanged. Never returns an empty address for a non-empty input — dropping a
// client's static IP is worse than leaving it where it was.
func (g *Gateway) rehomeOpenVPNClientToTarget(ctx context.Context, db *sql.DB,
	src *openvpnClientSource, targetInterfaceID int) (string, string, string) {
	assignedIP, assignedIPv6, ccd := src.AssignedIP, src.AssignedIPv6, src.CCDConfig
	if src.InterfaceID == targetInterfaceID {
		return assignedIP, assignedIPv6, ccd
	}

	srcV4, srcV6, err := loadOpenVPNInterfaceNetworks(ctx, db, src.InterfaceID)
	if err != nil {
		logger.Warning("[PeerCloneMove] read source interface %d networks failed, copying client IPs verbatim: %v", src.InterfaceID, err)
		return assignedIP, assignedIPv6, ccd
	}
	dstV4, dstV6, err := loadOpenVPNInterfaceNetworks(ctx, db, targetInterfaceID)
	if err != nil {
		logger.Warning("[PeerCloneMove] read target interface %d networks failed, copying client IPs verbatim: %v", targetInterfaceID, err)
		return assignedIP, assignedIPv6, ccd
	}

	for _, fam := range []struct {
		addr     *string
		src, dst string
		label    string
	}{
		{&assignedIP, srcV4, dstV4, "IPv4"},
		{&assignedIPv6, srcV6, dstV6, "IPv6"},
	} {
		if *fam.addr == "" || fam.src == "" || fam.dst == "" {
			continue
		}
		moved := rebaseAddr(*fam.addr, fam.src, fam.dst)
		if moved == "" {
			logger.Warning("[PeerCloneMove] client %s: %s address %s cannot be re-homed from %s to %s — copied verbatim",
				src.ClientName, fam.label, *fam.addr, fam.src, fam.dst)
			continue
		}
		if moved != *fam.addr {
			logger.Info("[PeerCloneMove] client %s: re-homed %s %s -> %s (interface %d -> %d)",
				src.ClientName, fam.label, *fam.addr, moved, src.InterfaceID, targetInterfaceID)
		}
		ccd = rebaseAddrsInText(ccd, fam.src, fam.dst)
		*fam.addr = moved
	}
	return assignedIP, assignedIPv6, ccd
}

// loadOpenVPNInterfaceNetworks returns an interface's IPv4 and IPv6 pools.
func loadOpenVPNInterfaceNetworks(ctx context.Context, db *sql.DB, interfaceID int) (string, string, error) {
	var v4, v6 string
	err := db.QueryRowContext(ctx,
		`SELECT COALESCE(server_network, ''), COALESCE(server_network_ipv6, '')
		   FROM openvpn_interfaces WHERE id = $1`, interfaceID).Scan(&v4, &v6)
	if err != nil {
		return "", "", err
	}
	return strings.TrimSpace(v4), strings.TrimSpace(v6), nil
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

// copyOpenVPNClientBypassNetworksToClone mirrors the WG-side
// CopyPeerBypassNetworksToClone for the openvpn_client_id branch of the shared
// peer_bypass_networks table. Best-effort: a failure is logged, the clone still
// exists (its CCD then carries no net_gateway exceptions).
func (g *Gateway) copyOpenVPNClientBypassNetworksToClone(ctx context.Context, db *sql.DB, srcClientID, newClientID int) {
	affected, err := repository.NewOpenVPNSQL(db).CopyClientBypassNetworksToClone(ctx, newClientID, srcClientID)
	if err != nil {
		logger.Info("[PeerCloneMove] WARNING: Failed to copy OpenVPN bypass networks %d → %d: %v", srcClientID, newClientID, err)
		return
	}
	if affected > 0 {
		logger.Info("[PeerCloneMove] Copied %d bypass/excluded networks for OpenVPN client %d → %d", affected, srcClientID, newClientID)
	}
}

// copyOpenVPNClientRoutingRule propagates the source client's routing rule onto the
// clone/moved client.
//
// It delegates to OpenVPNSQL.SyncRoutingRuleToClone -- the reconcile path's
// implementation -- instead of writing its own INSERT, for two reasons:
//
//  1. CORRECTNESS. The previous revision passed targetInterfaceID (an
//     openvpn_interfaces.id) into peer_routing_rules.server_interface_id, but that
//     column is FK'd to wireguard_interfaces(id)
//     (peer_routing_rules_server_interface_id_fkey). No openvpn_interfaces.id exists
//     in wireguard_interfaces, so EVERY insert died on a foreign-key violation and
//     the error was discarded -- a cloned or moved OpenVPN client was born with no
//     routing rule and fell back to the default route (straight out eth0) instead of
//     its exit. The value the live rules actually hold is the OWNING AGENT's overlay
//     PROVIDER WireGuard interface (interface_role='overlay_providers',
//     wgVPNProviders*), which is what resolveCloneProviderInterface returns for the
//     TARGET agent.
//
//  2. NO SECOND RULE. resolveCloneProviderInterface, the exit-binding re-map onto the
//     target agent, and the upsert arbiter (partial index
//     idx_peer_routing_rules_unique_openvpn, predicate repeated verbatim) all live in
//     SyncRoutingRuleToClone. Re-implementing any of them here is how create and
//     reconcile drift apart. The create path (seedOpenVPNCloneClientState) already
//     reuses it for exactly this reason.
//
// A target agent with no overlay_providers interface makes SyncRoutingRuleToClone
// return an error rather than writing a dangling or NULL FK; the rule is then skipped
// and the error is returned to the caller, never swallowed.
func (g *Gateway) copyOpenVPNClientRoutingRule(ctx context.Context, db *sql.DB, srcClientID, newClientID, targetInterfaceID int) error {
	changed, err := repository.NewOpenVPNSQL(db).SyncRoutingRuleToClone(ctx, srcClientID, newClientID, targetInterfaceID)
	if err != nil {
		return fmt.Errorf("copy routing rule for OpenVPN client %d -> %d: %w", srcClientID, newClientID, err)
	}
	if changed {
		logger.Info("[PeerCloneMove] Copied OpenVPN routing rule for client %d → %d (target interface %d)",
			srcClientID, newClientID, targetInterfaceID)
	}
	return nil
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

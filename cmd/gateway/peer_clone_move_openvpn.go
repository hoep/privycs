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

	// Every post-insert step below records its failure in `problems` instead of
	// overwriting a single Error field. Each step can fail independently, and a
	// report that names only the LAST failure is still a report that hides work
	// that did not happen -- the operator fixes the one error he was shown,
	// retries, and the other silent miss survives the retry.
	var problems []string

	// 6. Copy routing rules. A failure here is NOT fatal to the clone -- the client
	//    row and its certificate already exist on the target -- but it is never
	//    silent: without a rule the client routes out the target agent's default
	//    route instead of its exit, so the miss is logged as a Warning and reported
	//    back on the result the API returns.
	if ruleErr := g.copyOpenVPNClientRoutingRule(ctx, db, clientID, newClientID, target.ID); ruleErr != nil {
		logger.Warning("[PeerCloneMove] OpenVPN client %d → %d: routing rule NOT copied, client will use the target agent's default route: %v",
			clientID, newClientID, ruleErr)
		problems = append(problems, fmt.Sprintf("routing rule not copied: %v", ruleErr))
	}

	// 7. Copy the source client's bypass/excluded networks onto the clone. The
	//    CCD below re-states them as net_gateway exceptions; without the rows
	//    the clone starts with none and the full-tunnel push swallows the LANs
	//    the operator had excluded on the source.
	//
	//    The copy's error is NOT swallowed. A clone that silently lands with none
	//    of the operator's bypass/excluded networks, reported as a clean success,
	//    IS the "bypass networks are missing on the twin" defect -- the failure is
	//    invisible precisely because the only record of it was a log line. If the
	//    rows did not make it, the operation says so.
	if bypassErr := g.copyOpenVPNClientBypassNetworksToClone(ctx, db, clientID, newClientID); bypassErr != nil {
		logger.Error("[PeerCloneMove] OpenVPN client %d → %d: bypass/excluded networks NOT copied: %v - "+
			"the clone is on a full tunnel and the LANs excluded on the source are swallowed by it",
			clientID, newClientID, bypassErr)
		problems = append(problems, fmt.Sprintf("bypass/excluded networks not copied: %v", bypassErr))
	}

	// 8. Update CCD on target agent, built from the shared builder so the clone
	//    lands with everything the create path produces (overlay full-tunnel +
	//    redirect-gateway defaults, pushed DNS, excluded networks). A partial
	//    CCD would leave the client on a full tunnel with no resolver, because
	//    the agent's push-reset drops the server-level pushes.
	//    The agent's result is NOT discarded: a CCD that never reached the target
	//    is exactly the "partial CCD" this step exists to prevent, and reporting
	//    the clone as fully configured while it has no CCD hides that.
	if src.PushRoutes != "" || assignedIP != "" || src.IRoute != "" {
		ccd, _, ccdErr := g.buildOpenVPNClientCCDArgs(ctx, newClientID)
		if ccdErr != nil {
			logger.Warning("[PeerCloneMove] CCD build for cloned OpenVPN client %d failed: %v - "+
				"the clone has NO CCD (no pushed DNS, no excluded networks)", newClientID, ccdErr)
			problems = append(problems, fmt.Sprintf("CCD not built: %v", ccdErr))
		} else if _, err := g.SendCommandAndWait(target.AgentID, "openvpn_update_client_ccd", ccd, 15*time.Second); err != nil {
			logger.Error("[PeerCloneMove] CCD for cloned OpenVPN client %d was NOT applied on agent %s: %v - "+
				"the clone is on a full tunnel with no resolver until the CCD is pushed",
				newClientID, target.AgentID, err)
			problems = append(problems, fmt.Sprintf("CCD not applied on target: %v", err))
		}
	}

	// 9. If move: remove from source. A move whose source-side removal fails has
	//    NOT moved the client -- it has cloned it. The client keeps connecting to
	//    the source server, so the failure is surfaced instead of swallowed.
	//
	//    The removal is SKIPPED when any step above failed. Removing the source
	//    revokes the client's certificate on the source agent and deletes the only
	//    database row that records it -- irreversibly -- in exchange for a clone we
	//    already know is misconfigured (no routing rule, no bypass networks, or no
	//    CCD). That trade takes a working client down and cannot be retried, since
	//    the retry's source no longer exists. Keeping the source leaves the client
	//    connectable exactly where it is today and leaves the move repeatable once
	//    the reported problem is fixed.
	if mode == "move" {
		if len(problems) > 0 {
			logger.Error("[PeerCloneMove] MOVE ABORTED: OpenVPN client %d (%s) was NOT removed from source %s - "+
				"the clone on %s is not correctly configured (%s). The client stays on the source and keeps working; "+
				"fix the reported problem and retry the move.",
				clientID, src.ClientName, src.InterfaceName, target.InterfaceName, strings.Join(problems, "; "))
			problems = append(problems, "source client kept (not removed): the clone is not correctly configured, "+
				"removing the source would have left the client with no working server")
		} else if rmErr := g.removeOpenVPNClientFromSource(ctx, db, clientID, src); rmErr != nil {
			problems = append(problems, fmt.Sprintf("source client not removed: %v", rmErr))
		}
	}

	// Steps 6-9 record their failures in `problems`. Reporting "ok" on top of a
	// non-empty problem list would put the operation back into the summary's
	// Success bucket (peer_clone_move_api.go counts Status == "ok"), which is the
	// exact lie those steps stopped swallowing: a move whose source-side revoke
	// failed left the client connectable on the source, a clone whose CCD never
	// reached the agent is on a full tunnel with no resolver, and a clone whose
	// bypass networks never copied is the twin that "lost" them. None is a
	// success. The row keeps NewPeerID, so the operator can still see what was
	// created before the step failed.
	if len(problems) > 0 {
		result.Status = "error"
		result.Error = strings.Join(problems, "; ")
		logger.Error("[PeerCloneMove] OpenVPN client %d (%s) %s to %s did NOT complete: %s",
			clientID, src.ClientName, mode, target.InterfaceName, result.Error)
		return result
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
// peer_bypass_networks table.
//
// The copy's error used to be swallowed: it was logged at Info and the function
// returned void, so processOneOpenVPNClient could not see the failure and went
// on to report the clone as a clean success. That is the gateway-side instance
// of the defect the whole "bypass networks disappear on the twin" hunt was
// about -- the rows were never copied, the miss existed only as a log line, and
// the operation said it had worked. The database was then blamed for a state the
// clone path itself had failed to write.
//
// The error is now RETURNED. The clone still exists (the caller does not roll the
// row back -- a client with no bypass networks is more recoverable than no client
// at all), but the operation reports that the networks did not make it, so the
// missing exceptions are visible at the API instead of being rediscovered as a
// full-tunnel outage weeks later.
func (g *Gateway) copyOpenVPNClientBypassNetworksToClone(ctx context.Context, db *sql.DB, srcClientID, newClientID int) error {
	affected, err := repository.NewOpenVPNSQL(db).CopyClientBypassNetworksToClone(ctx, newClientID, srcClientID)
	if err != nil {
		return fmt.Errorf("copy bypass/excluded networks for OpenVPN client %d -> %d: %w", srcClientID, newClientID, err)
	}
	if affected > 0 {
		logger.Info("[PeerCloneMove] Copied %d bypass/excluded networks for OpenVPN client %d → %d", affected, srcClientID, newClientID)
	}
	return nil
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

// removeOpenVPNClientFromSource revokes a moved client on the SOURCE agent and
// only then drops its database rows.
//
// The agent command's result used to be discarded ("_, _ ="), and the rows were
// deleted unconditionally. When the source agent was unreachable, or the revoke
// failed, the client's certificate was never revoked and it was never removed
// from the source server -- it kept connecting -- while the database row that
// was the only record of it being there was deleted anyway, and the move
// reported status "ok". That is the same failure as the access-expiry one: the
// database said the client was gone while the live session kept running.
//
// The row is now deleted only after the agent CONFIRMS the client is off the
// source interface. If it does not, the row is KEPT -- a client that is still on
// the source is a client the database must still show -- and the error is
// returned so the move can report that it did not complete.
func (g *Gateway) removeOpenVPNClientFromSource(ctx context.Context, db *sql.DB, clientID int, src *openvpnClientSource) error {
	// Revoke the certificate on the source CA first: openvpn_delete_client
	// only removes files, and the source server kept accepting the moved
	// client's old configuration.
	if _, err := g.revokeOpenVPNClientForRemoval(ctx, clientID); err != nil {
		logger.Error("[PeerCloneMove] MOVE INCOMPLETE: OpenVPN client %d (%s) not revoked on source %s: %v", clientID, src.ClientName, src.InterfaceName, err)
		return fmt.Errorf("revoke on source %s failed: %w", src.InterfaceName, err)
	}
	if _, err := g.SendCommandAndWait(src.AgentID, "openvpn_delete_client", map[string]interface{}{
		"interface_name": src.InterfaceName,
		"client_name":    src.ClientName,
		"client_id":      clientID,
	}, 15*time.Second); err != nil {
		logger.Error("[PeerCloneMove] MOVE INCOMPLETE: OpenVPN client %d (%s) was NOT removed from source %s on agent %s: %v - "+
			"the client is still able to connect there; its database row is KEPT so the move can be retried. "+
			"MANUAL INTERVENTION REQUIRED.", clientID, src.ClientName, src.InterfaceName, src.AgentID, err)
		return fmt.Errorf("revoke on source agent %s failed: %w", src.AgentID, err)
	}

	// The agent has confirmed the client is off the source interface. Only now is
	// deleting its rows the truth.
	ovRepo := repository.NewOpenVPNSQL(db)
	if err := ovRepo.DeleteClientRoutingRules(ctx, clientID); err != nil {
		logger.Error("[PeerCloneMove] OpenVPN client %d was revoked on source %s but its routing rules could not be "+
			"deleted: %v - stale rows remain", clientID, src.InterfaceName, err)
		return fmt.Errorf("delete routing rules of source client %d: %w", clientID, err)
	}
	if err := ovRepo.DeleteClient(ctx, clientID); err != nil {
		logger.Error("[PeerCloneMove] OpenVPN client %d was revoked on source %s but its row could not be deleted: %v - "+
			"stale row remains", clientID, src.InterfaceName, err)
		return fmt.Errorf("delete source client %d: %w", clientID, err)
	}

	logger.Info("[PeerCloneMove] Removed source OpenVPN client %d from %s", clientID, src.InterfaceName)
	return nil
}

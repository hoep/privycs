package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/netutil"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// overlayRoutingCommandTimeout bounds how long we wait for an agent to answer a
// routing command. The agent applies ip rules / iptables marks synchronously,
// so a healthy answer arrives in well under a second; this ceiling only exists
// so a wedged agent cannot pin a goroutine forever.
const overlayRoutingCommandTimeout = 30 * time.Second

// overlayRoutingCommandAttempts and overlayRoutingRetryBackoff bound the retry of a
// TIMED-OUT routing command on the async dispatch path. A timeout means the agent did
// not answer within overlayRoutingCommandTimeout -- most often a transient
// reconnect-storm backlog on a busy agent (a shield's peers all reconnecting at once),
// not a real apply failure. Retrying after a short backoff lets the command land once
// the burst clears, which removes the spurious "routing not applied" critical without
// hiding a genuinely wedged agent (which still times out on every attempt, then alerts).
const (
	overlayRoutingCommandAttempts = 3
	overlayRoutingRetryBackoff    = 5 * time.Second
)

// triggerRoutingUpdate sends a WebSocket command to the agent to update routing
func (g *Gateway) triggerRoutingUpdate(ctx context.Context, clientPeerID, exitPeerID, serverInterfaceID int) {
	// Get agent ID for this interface
	agentID, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceAgentID(ctx, serverInterfaceID)
	if err != nil {
		logger.Error("Failed to get agent ID for routing update: %v", err)
		return
	}

	// Get interface, peer details for the routing command.
	// We need BOTH the single wg_interface_ip (for the IPv4-only routing
	// setup command) AND the full allowed_ips string (so bypass network
	// commands carry the client's v6 address too — otherwise the agent
	// can't install IPv6 bypass rules because v4/v6 family mismatch
	// silently drops them).
	var interfaceName string
	var exitNamespace string
	var wgInterfaceIP, allowedIPs sql.NullString

	var interfaceDNS sql.NullString
	err = repository.NewWireGuardSQL(g.dbManager.GetDB()).TwinPeerRoutingDetailsRow(ctx, exitPeerID, clientPeerID).Scan(
		&interfaceName, &exitNamespace, &wgInterfaceIP, &allowedIPs, &interfaceDNS,
	)

	if err != nil {
		// CRITICAL — cross-protocol case (exit is OpenVPN/IPSec, not WireGuard):
		// the JOIN on `wireguard_peers ep ON ep.id = exitPeerID` matches no row
		// when exitPeerID is actually an openvpn_overlay_exits.id or similar.
		// The triggerRoutingUpdate path was WG-exit-only. Loud error so the
		// silent-fail that left cross-protocol peers without ip rules stops
		// being invisible. TODO: implement cross-protocol routing setup
		// (separate command path; agent already has the namespace-resolution
		// logic for OpenVPN exits via openvpn_overlay_exits table).
		if err == sql.ErrNoRows {
			logger.Error("[triggerRoutingUpdate] Cross-protocol routing not wired: client_peer=%d, exit_peer=%d not found in wireguard_peers (exit likely OpenVPN/IPSec). No setup_overlay_client_routing command sent. Workaround: assign a WireGuard exit instead.", clientPeerID, exitPeerID)
		} else {
			logger.Error("Failed to get routing details: %v", err)
		}
		return
	}

	// v0.8.2.1: pushed-DNS list for the per-client /32 pin. Without this,
	// shielded clients with empty Bypass would route DNS-to-internal-IP
	// through the exit veth (where the gateway DNS is unreachable) and
	// see "DNS server unreachable / internet dead". The interface's `dns`
	// column is the source of truth for what we tell the client to use.
	pushedDNS := netutil.SplitCommaSpace(interfaceDNS.String)

	// For the single-IPv4 routing-setup command prefer wg_interface_ip,
	// fall back to allowed_ips (matches the previous COALESCE behavior).
	peerAllowedIP := wgInterfaceIP.String
	if peerAllowedIP == "" {
		peerAllowedIP = allowedIPs.String
	}

	// Extract client IPv4 for the setup command (strip /32 suffix, take
	// only the v4 segment if the string has both families).
	clientIP := peerAllowedIP
	if commaIdx := strings.Index(clientIP, ","); commaIdx != -1 {
		clientIP = clientIP[:commaIdx]
	}
	if idx := strings.Index(clientIP, "/"); idx != -1 {
		clientIP = clientIP[:idx]
	}

	// For the bypass-networks command we want the full allowed_ips string
	// so the agent sees both v4 and v6 client addresses and can install
	// bypass rules in both families. Fall back to whatever we resolved
	// above when allowed_ips is NULL.
	bypassPeerAllowedIP := allowedIPs.String
	if bypassPeerAllowedIP == "" {
		bypassPeerAllowedIP = peerAllowedIP
	}

	// Send WebSocket command to agent for routing setup
	cmd := map[string]interface{}{
		"command": "setup_overlay_client_routing",
		"args": map[string]interface{}{
			"client_peer_id":      clientPeerID,
			"exit_peer_id":        exitPeerID,
			"client_interface":    interfaceName,
			"client_allowed_ip":   clientIP, // Add client IP to avoid lookup confusion
			"exit_namespace":      exitNamespace,
			"server_interface_id": serverInterfaceID,
			"pushed_dns":          pushedDNS,
		},
	}

	// The routing setup and the bypass rules are ORDER-DEPENDENT: the bypass ip
	// rules point at the routing table the setup command creates. They are
	// therefore dispatched as a single ordered chain on one goroutine, not as
	// two independent sends that could race and land out of order.
	cmds := []map[string]interface{}{cmd}

	// Get all bypass networks for this peer (from peer_bypass_networks table + interface level)
	routingManager := NewOverlayClientRoutingManager(g)
	cleanNetworks, err := routingManager.GetAllBypassNetworksForPeer(ctx, clientPeerID)
	if err != nil {
		// Not fatal for the routing setup itself, but it must not pass as "no
		// bypass networks configured": that is the difference between a client
		// with no exceptions and a client whose exceptions we failed to read.
		logger.Error("[triggerRoutingUpdate] Failed to load bypass networks for peer %d: %v. Routing setup is still sent; bypass networks are NOT applied.", clientPeerID, err)
	} else if len(cleanNetworks) > 0 {
		cmds = append(cmds, map[string]interface{}{
			"command": "update_peer_bypass_networks",
			"args": map[string]interface{}{
				"peer_id":         clientPeerID,
				"interface_name":  interfaceName,
				"peer_allowed_ip": bypassPeerAllowedIP,
				"networks":        cleanNetworks,
			},
		})
		logger.Info("Sending bypass networks for peer %d: %d networks", clientPeerID, len(cleanNetworks))
	}

	// Async by necessity: this function is reachable from the agent's WebSocket
	// message-queue workers (handlePeerConnected, handleSyncOverlayClientRouting),
	// where a blocking wait would deadlock the pipeline. The answers are read and
	// escalated inside the chain, so a failure is no longer lost -- but it cannot
	// be returned to this caller, which is why the signature stays void.
	g.dispatchOverlayRoutingCommandsAsync(agentID, cmds...)
}

// triggerBypassNetworkUpdate sends a WebSocket command to update bypass networks
// and WAITS for the agent's answer.
//
// Returns the agent's own error when the bypass networks were not applied, so
// the caller can surface it (API response / sync status) instead of reporting a
// success it did not achieve. Every caller runs on an HTTP or background
// goroutine, never on the agent's message-queue workers, so blocking here is
// safe. The failure is additionally escalated to an operator notification, so it
// is heard even where a caller still discards the return value.
func (g *Gateway) triggerBypassNetworkUpdate(ctx context.Context, interfaceID int) error {
	// Get agent ID and bypass networks
	agentID, interfaceName, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).GetInterfaceAgentAndName(ctx, interfaceID)
	if err != nil {
		logger.Error("Failed to get agent ID for bypass update: %v", err)
		return fmt.Errorf("interface %d agent lookup: %w", interfaceID, err)
	}

	routingManager := NewOverlayClientRoutingManager(g)
	networks, err := routingManager.GetBypassNetworks(ctx, interfaceID)
	if err != nil {
		logger.Error("Failed to get bypass networks: %v", err)
		return fmt.Errorf("interface %d bypass networks: %w", interfaceID, err)
	}

	// Convert to simple string list
	var networkCIDRs []string
	for _, n := range networks {
		if n.Enabled {
			networkCIDRs = append(networkCIDRs, n.Network)
		}
	}

	// Send WebSocket command to agent
	cmd := map[string]interface{}{
		"command": "update_bypass_networks",
		"args": map[string]interface{}{
			"interface_id":   interfaceID,
			"interface_name": interfaceName,
			"networks":       networkCIDRs,
		},
	}

	if err := g.sendOverlayRoutingCommandSync(agentID, cmd); err != nil {
		g.reportOverlayRoutingFailure(agentID, cmd, err)
		return err
	}
	return nil
}

// overlayRoutingCommandArgs splits a routing command map into the command name
// and the argument map that SendCommandAndWait expects.
//
// Most routing commands nest their payload under "args". The CCD command is
// flat (its fields sit at the top level); the agent's handleCommand falls back
// to using the whole Data map as args in that case, so passing the flat map
// through as args reproduces exactly what the agent already receives.
func overlayRoutingCommandArgs(cmd map[string]interface{}) (string, map[string]interface{}) {
	cmdName, _ := cmd["command"].(string)
	if args, ok := cmd["args"].(map[string]interface{}); ok {
		return cmdName, args
	}
	return cmdName, cmd
}

// overlayRoutingCommandSource builds a per-target identifier for the failure
// notification. It is used as the notification cooldown key, so it must
// distinguish one client from another: keying only on the agent would let a
// single failing peer's cooldown suppress the alerts for every other peer on
// the same agent.
func overlayRoutingCommandSource(agentID string, args map[string]interface{}) string {
	for _, key := range []string{"peer_id", "link_id", "interface_id", "client_name", "interface_name"} {
		if v, ok := args[key]; ok {
			return fmt.Sprintf("%s/%v", agentID, v)
		}
	}
	return agentID
}

// sendOverlayRoutingCommandSync sends a routing command and WAITS for the
// agent's answer, returning the agent's own error verbatim.
//
// This is the whole point of the function. The agent reports precisely which
// bypass networks it could not install; SendCommandAndWait turns a
// success:false reply into a Go error carrying that text. Dispatching
// fire-and-forget (the previous behaviour) threw that answer away, which made
// every agent-side honesty fix cosmetic: the agent told the truth into a socket
// nobody was reading.
//
// Callers must not run this on an agent's WebSocket message-queue worker. See
// dispatchOverlayRoutingCommandsAsync.
func (g *Gateway) sendOverlayRoutingCommandSync(agentID string, cmd map[string]interface{}) error {
	cmdName, args := overlayRoutingCommandArgs(cmd)
	logger.Info("Sending overlay routing command to agent %s: %s", agentID, cmdName)

	if _, err := g.SendCommandAndWait(agentID, cmdName, args, overlayRoutingCommandTimeout); err != nil {
		return fmt.Errorf("agent %s did not apply %s: %w", agentID, cmdName, err)
	}

	// The command landed. Clear any standing "not applied" alert for this agent: the
	// condition it reported is now demonstrably fixed. This alert type is CRITICAL and
	// therefore excluded from age-based auto-resolve, so nothing else would ever close
	// it -- which is why healed conditions (a transient timeout, or a bug fixed in a
	// later release) used to linger as open criticals forever.
	g.resolveOverlayRoutingAlert(agentID)

	logger.Debug("Overlay routing command applied by agent %s: %s", agentID, cmdName)
	return nil
}

// A dispatch can fail in three ways, and they call for different answers:
//
//	transport  the command never reached the agent (not connected, socket write
//	           failed mid-flight). Nothing ran, so a retry cannot do harm.
//	timeout    the agent got it but did not answer in time, usually a transient
//	           reconnect backlog.
//	apply      the agent ran it and reported why it failed. Retrying would only
//	           reproduce the same failure and delay a real alert.
//
// Retrying the first two is safe because these commands are declarative: each
// carries the FULL desired set and the agent clears the previous state before
// applying it (removeStaleBypassRules), so applying one twice lands on the same
// result as applying it once.
//
// Treating transport failures as non-retryable is what let a gateway restart
// silently drop a client's bypass networks: "failed to send command: connection
// closed" is not a timeout, so the retry loop gave up after the first attempt
// even though the agent had demonstrably never seen the command.

// isCommandTimeout reports whether err is the agent-command timeout (the agent did not
// answer), as distinct from an agent-reported apply failure. sendCommandWithTimeout
// returns a plain "command timeout after <d>" error rather than a wrapped sentinel, so
// this matches on that text.
func isCommandTimeout(err error) bool {
	return err != nil && strings.Contains(err.Error(), "command timeout after")
}

// transportFailureMarkers are the errors raised before the agent could act on a
// command. They come from SendCommandAndWait (no live connection for the agent)
// and sendCommandWithTimeout (the websocket write itself failed).
var transportFailureMarkers = []string{
	"not connected",
	"failed to send command",
	"connection closed",
	"use of closed network connection",
	"broken pipe",
	"websocket: close sent",
}

// isTransportFailure reports whether the command never reached the agent.
func isTransportFailure(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	// An agent-reported apply failure is always prefixed by the gateway before it
	// reaches here. Checking it first keeps an agent error that happens to quote a
	// socket message from being mistaken for a transport failure.
	if strings.Contains(msg, "agent command failed") {
		return false
	}
	for _, marker := range transportFailureMarkers {
		if strings.Contains(msg, marker) {
			return true
		}
	}
	return false
}

// isRetryableDispatchError reports whether a failed dispatch is worth repeating.
func isRetryableDispatchError(err error) bool {
	return isCommandTimeout(err) || isTransportFailure(err)
}

// resolveOverlayRoutingAlert marks any open overlay_routing_not_applied alert for the
// agent as resolved after a routing command succeeds. If the condition is in fact still
// broken for a different peer, the periodic reconciler re-detects it and re-raises the
// alert on its next cycle, so clearing here is safe and self-correcting. Runs off the
// caller's goroutine; a failure to resolve is logged, never propagated.
func (g *Gateway) resolveOverlayRoutingAlert(agentID string) {
	if g.dbManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := db.ExecContext(ctx, `
			UPDATE system_alerts_history
			SET resolved = true, resolved_at = NOW(), resolution_method = 'auto_reconciled'
			WHERE alert_type = 'overlay_routing_not_applied'
			  AND resolved = false
			  AND metadata->>'agent_id' = $1`, agentID); err != nil {
			logger.Warning("[OverlayRouting] could not auto-resolve alerts for agent %s: %v", agentID, err)
		}
	}()
}

// reportOverlayRoutingFailure makes an unapplied routing command impossible to
// miss.
//
// An honest error that nobody reads is still a silent failure. A log line is
// one grep away from invisible, and that is exactly where this class of bug
// lived for months. So the failure is ALSO dispatched as an operator-visible
// notification, which the dispatcher persists to system_alert_history and fans
// out to the admins. The message names the command and repeats the agent's own
// error, which lists the networks that were not applied.
func (g *Gateway) reportOverlayRoutingFailure(agentID string, cmd map[string]interface{}, err error) {
	cmdName, args := overlayRoutingCommandArgs(cmd)

	logger.Error("[OverlayRouting] NOT APPLIED: command=%s agent=%s target=%s: %v",
		cmdName, agentID, overlayRoutingCommandSource(agentID, args), err)

	if g.notificationDispatcher == nil {
		return
	}

	g.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     "overlay_routing_not_applied",
		Severity: SeverityCritical,
		Category: CategoryVPNChanges,
		Title:    "VPN routing command not applied",
		Message: fmt.Sprintf("Agent %s did not apply %s. The database and the live interface have diverged - the client is not routed as configured. Agent reported: %v",
			agentID, cmdName, err),
		Source:   cmdName,
		SourceID: overlayRoutingCommandSource(agentID, args),
		Metadata: map[string]interface{}{
			"agent_id": agentID,
			"command":  cmdName,
			"args":     args,
			"error":    err.Error(),
		},
		NotifyAll: true,
	})
}

// dispatchOverlayRoutingCommandsAsync applies an ORDERED chain of routing
// commands off the caller's goroutine, reading every answer and escalating the
// first failure.
//
// Why not simply block in the caller: an agent's inbound messages -- INCLUDING
// the command responses this code waits for -- are processed by a pool of only
// 4 worker goroutines per agent (processMessageQueue). Several callers of these
// triggers (handlePeerConnected, handleSyncOverlayClientRouting, the OpenVPN
// and IPSec client-connected handlers) run ON that pool. Blocking such a worker
// on SendCommandAndWait means waiting for a reply that only a worker can
// deliver; four concurrent peer-connect events would occupy all four workers and
// deadlock the agent's entire message pipeline until every command timed out.
// Doing the wait on a fresh goroutine keeps the workers free while still reading
// the answer.
//
// The chain is sequential and stops at the first failure: the commands are
// order-dependent (bypass rules are installed into the routing table that the
// preceding setup command creates), so continuing after a failed step would
// install rules against a table that does not exist.
func (g *Gateway) dispatchOverlayRoutingCommandsAsync(agentID string, cmds ...map[string]interface{}) {
	// Record every intent BEFORE dispatching anything, on the caller's
	// goroutine. Doing it here rather than inside the goroutine means the
	// obligations exist even if the process dies before the goroutine runs --
	// which is exactly the window a gateway restart opens.
	hashes := g.recordRoutingIntents(agentID, cmds)
	go g.runOverlayRoutingCommands(agentID, cmds, hashes)
}

func (g *Gateway) recordRoutingIntents(agentID string, cmds []map[string]interface{}) []string {
	hashes := make([]string, len(cmds))
	for i, cmd := range cmds {
		hashes[i] = g.recordRoutingIntent(agentID, cmd)
	}
	return hashes
}

// runOverlayRoutingCommands sends the commands in order and waits for each
// answer.
func (g *Gateway) runOverlayRoutingCommands(agentID string, cmds []map[string]interface{}, hashes []string) {
	for i, cmd := range cmds {
		err := g.sendOverlayRoutingCommandWithRetry(agentID, cmd)
		g.settleRoutingIntent(agentID, cmd, hashes[i], err)
		if err != nil {
			forgetAppliedRouting(cmds[i:])
			g.reportOverlayRoutingFailure(agentID, cmd, err)
			if remaining := len(cmds) - i - 1; remaining > 0 {
				logger.Error("[OverlayRouting] Skipping %d dependent command(s) for agent %s: the preceding command failed",
					remaining, agentID)
			}
			// The skipped commands keep their recorded intents, so the agent is
			// handed them again on its next connect rather than losing them
			// because an earlier command in the batch failed.
			return
		}
	}
}

// forgetAppliedRouting drops the remembered decision of clients whose routing was
// not set up. It is stored before the command is sent; left in place, the next
// report of the client would be skipped as unchanged.
func forgetAppliedRouting(cmds []map[string]interface{}) {
	for _, cmd := range cmds {
		name, args := overlayRoutingCommandArgs(cmd)
		switch name {
		case "setup_overlay_client_routing":
			globalOverlayAppliedState.invalidate(fmt.Sprintf("wg:%v", args["client_peer_id"]))
		case "setup_ipsec_overlay_client_routing":
			globalOverlayAppliedState.invalidate(fmt.Sprintf("ipsec:%v", args["connection_id"]))
		}
	}
}

// sendOverlayRoutingCommandWithRetry sends a routing command and, if it TIMES OUT (the
// agent did not answer -- typically a transient reconnect-storm backlog), retries it
// after a short backoff before giving up. An agent-reported apply failure is NOT
// retried, since it would only recur and delay a real alert. This retry is used only on
// the async dispatch path, where blocking a fresh goroutine is free; the synchronous
// HTTP callers keep the single-attempt sendOverlayRoutingCommandSync so a manual request
// can never block for the full retry budget.
func (g *Gateway) sendOverlayRoutingCommandWithRetry(agentID string, cmd map[string]interface{}) error {
	var err error
	for attempt := 1; attempt <= overlayRoutingCommandAttempts; attempt++ {
		if err = g.sendOverlayRoutingCommandSync(agentID, cmd); err == nil {
			return nil
		}
		if attempt == overlayRoutingCommandAttempts || !isRetryableDispatchError(err) {
			break
		}
		cmdName, _ := overlayRoutingCommandArgs(cmd)
		reason := "timed out"
		if isTransportFailure(err) {
			reason = "did not reach the agent"
		}
		logger.Warning("[OverlayRouting] %s to agent %s %s (attempt %d/%d); retrying in %v",
			cmdName, agentID, reason, attempt, overlayRoutingCommandAttempts, overlayRoutingRetryBackoff)
		time.Sleep(overlayRoutingRetryBackoff)
	}
	return err
}

// sendOverlayRoutingCommand dispatches a single routing command without blocking
// the caller, reads the agent's answer, and escalates a failure.
//
// The non-blocking contract is deliberate and load-bearing: callers outside this
// file invoke it from the agent's WebSocket message-queue workers, where
// blocking would deadlock the pipeline (see dispatchOverlayRoutingCommandsAsync).
// Unlike the previous implementation, the agent's reply is no longer discarded.
func (g *Gateway) sendOverlayRoutingCommand(agentID string, cmd map[string]interface{}) {
	g.dispatchOverlayRoutingCommandsAsync(agentID, cmd)
}

// triggerPeerBypassNetworkUpdate sends a WebSocket command to update peer bypass
// networks and WAITS for the agent's answer.
// Supports both WireGuard peers and OpenVPN clients.
//
// Returns the agent's own error (which names the individual networks it could
// not install) when the bypass networks were not applied. Both callers are HTTP
// handlers, so blocking is safe.
//
// IPSec caveat, stated plainly rather than papered over: the IPSec branch hands
// off to replaceIPSecBypassNetworksAsync, which lives in another file and
// dispatches asynchronously. Its failure IS escalated -- it routes through
// sendOverlayRoutingCommand, which now reads the reply and raises the operator
// notification -- but it cannot be returned from here without changing that
// file. So this function returns nil for IPSec on successful dispatch; it does
// not claim the rules were applied.
func (g *Gateway) triggerPeerBypassNetworkUpdate(ctx context.Context, clientType ClientType, clientID int) error {
	db := g.dbManager.GetDB()
	routingManager := NewOverlayClientRoutingManager(g)

	var agentID, interfaceName, clientAllowedIPs string

	switch clientType {
	case ClientTypeIPSec:
		// Get IPSec connection details - use virtual_ip as clientAllowedIPs,
		// and virtual_ip_ipv6 so IPv6 bypass rules get the correct source.
		var clientIPv6Raw sql.NullString
		err := repository.NewIPSecSQL(db).GetConnectionRoutingDetailsRow(ctx, clientID).Scan(
			&agentID, &interfaceName, &clientAllowedIPs, &clientIPv6Raw,
		)
		if err != nil {
			logger.Error("Failed to get IPSec connection details for bypass update: %v", err)
			return fmt.Errorf("IPSec connection %d details: %w", clientID, err)
		}

		// For IPSec, use the dedicated IPSec bypass sync instead
		if clientAllowedIPs != "" {
			clientV6 := ""
			if clientIPv6Raw.Valid {
				clientV6 = clientIPv6Raw.String
				if idx := strings.Index(clientV6, "/"); idx != -1 {
					clientV6 = clientV6[:idx]
				}
			}
			g.replaceIPSecBypassNetworksAsync(ctx, clientID, clientAllowedIPs, clientV6, agentID)
		}
		return nil
	case ClientTypeOpenVPN:
		// Get OpenVPN client details
		err := repository.NewOpenVPNSQL(db).GetClientBypassUpdateDetailsRow(ctx, clientID).Scan(
			&agentID, &interfaceName, &clientAllowedIPs,
		)
		if err != nil {
			logger.Error("Failed to get OpenVPN client details for bypass update: %v", err)
			return fmt.Errorf("OpenVPN client %d details: %w", clientID, err)
		}
		// The address is the one of the running connection. Without one there is
		// nothing to change on the site; connecting applies the stored networks.
		if clientAllowedIPs == "" {
			return nil
		}
	default:
		// Get WireGuard peer details
		err := repository.NewWireGuardSQL(db).GetPeerBypassUpdateDetailsRow(ctx, clientID).Scan(
			&agentID, &interfaceName, &clientAllowedIPs,
		)
		if err != nil {
			logger.Error("Failed to get WireGuard peer details for bypass update: %v", err)
			return fmt.Errorf("WireGuard peer %d details: %w", clientID, err)
		}
	}

	defer lockBypassUpdate(clientType, clientID)()
	networks, err := routingManager.GetPeerBypassNetworks(ctx, clientType, clientID)
	if err != nil {
		logger.Error("Failed to get peer bypass networks: %v", err)
		return fmt.Errorf("peer %d bypass networks: %w", clientID, err)
	}

	// Convert to simple string list
	var networkCIDRs []string
	for _, n := range networks {
		if n.Enabled {
			networkCIDRs = append(networkCIDRs, n.Network)
		}
	}

	// Send WebSocket command to agent
	cmd := map[string]interface{}{
		"command": "update_peer_bypass_networks",
		"args": map[string]interface{}{
			"peer_id":         clientID,
			"client_type":     string(clientType),
			"interface_name":  interfaceName,
			"peer_allowed_ip": clientAllowedIPs,
			"networks":        networkCIDRs,
		},
	}

	if err := g.sendOverlayRoutingCommandSync(agentID, cmd); err != nil {
		g.reportOverlayRoutingFailure(agentID, cmd, err)
		return err
	}
	return nil
}

// buildOpenVPNClientCCDArgs assembles the COMPLETE openvpn_update_client_ccd
// argument map for an OpenVPN client from DB state and returns the agent that
// owns the client's interface.
//
// Every CCD writer must go through this builder. The agent rewrites the CCD file wholesale (tee) and emits push-reset
// as soon as push_routes is present, which discards every server-level push --
// including the interface's `push "dhcp-option DNS ..."`. A payload that carries
// push_routes but omits push_dns / excluded_networks therefore does not merge
// with what is on disk, it erases it: the client ends up on a full tunnel with
// no resolver and without its net_gateway exceptions.
func (g *Gateway) buildOpenVPNClientCCDArgs(ctx context.Context, clientID int) (map[string]interface{}, string, error) {
	db := g.dbManager.GetDB()
	ovRepo := repository.NewOpenVPNSQL(db)

	var clientName, interfaceName, agentID, interfaceRole string
	var assignedIP sql.NullString
	var persistentTunnel, expired bool
	var interfaceID int
	var storedIPv6, serverNetwork string

	if err := ovRepo.GetClientCCDDetailsRow(ctx, clientID).Scan(
		&clientName, &interfaceName, &agentID, &assignedIP, &persistentTunnel, &interfaceID, &interfaceRole,
		&storedIPv6, &serverNetwork, &expired,
	); err != nil {
		return nil, "", fmt.Errorf("client %d CCD details: %w", clientID, err)
	}

	// Get push_routes and iroutes from client
	pushRoutesRaw, iroutesRaw, pushRoutesErr := ovRepo.GetClientPushRoutesAndIroute(ctx, clientID)
	if pushRoutesErr != nil {
		return nil, "", fmt.Errorf("client %d push_routes: %w", clientID, pushRoutesErr)
	}

	// Interface push_routes: the fallback source for an overlay_clients client
	// that carries none of its own. A query error is NOT the same as "interface
	// defines no routes" — falling through would apply the full-tunnel catch-all
	// to an interface that may well define split-tunnel routes, so the CCD is
	// refused instead of guessed.
	ifacePushRoutes, ifaceRoutesErr := ovRepo.GetInterfacePushRoutes(ctx, interfaceID)
	if ifaceRoutesErr != nil && interfaceRole == "overlay_clients" {
		return nil, "", fmt.Errorf("interface %d push_routes: %w", interfaceID, ifaceRoutesErr)
	}

	// Get interface DNS servers and resolve with agent's CoreDNS IP
	pushDNSRaw, _ := ovRepo.GetInterfacePushDNS(ctx, interfaceID)
	var ifacePushDNS []string
	if pushDNSRaw.Valid && pushDNSRaw.String != "" {
		for _, dns := range strings.Split(pushDNSRaw.String, ",") {
			dns = strings.TrimSpace(dns)
			if dns != "" {
				ifacePushDNS = append(ifacePushDNS, dns)
			}
		}
	}
	// Prepend agent's own CoreDNS IP for internal domain resolution
	resolvedDNS := g.resolveOpenVPNPushDNS(ctx, ifacePushDNS, agentID)

	// Get excluded networks
	routingManager := NewOverlayClientRoutingManager(g)
	excludedNetworks, err := routingManager.GetPeerBypassNetworks(ctx, ClientTypeOpenVPN, clientID, "excluded")
	if err != nil {
		return nil, "", fmt.Errorf("excluded networks for client %d: %w", clientID, err)
	}

	var excludedCIDRs []string
	for _, n := range excludedNetworks {
		if n.Enabled {
			excludedCIDRs = append(excludedCIDRs, n.Network)
		}
	}

	ccdData := map[string]interface{}{
		"interface_name":    interfaceName,
		"client_name":       clientName,
		"persistent_tunnel": persistentTunnel,
		// interface_role drives the agent's MTU handling and its wide-prefix
		// route guard (overlay_clients need reduced MTU).
		"interface_role": interfaceRole,
	}

	// Also for a client with an address from the pool: without the gateway of the
	// tunnel it sets up none of the routes it is given.
	srvIP, srvNet, perr := net.ParseCIDR(serverNetwork)
	if perr == nil && srvIP.To4() != nil {
		ccdData["server_ipv4"] = srvIP.String()
	} else {
		srvNet = nil
	}
	if assignedIP.Valid && assignedIP.String != "" {
		clientIPv4 := stripHostPrefix(assignedIP.String)
		ccdData["assigned_ip"] = clientIPv4
		if srvNet != nil {
			ccdData["assigned_netmask"] = net.IP(srvNet.Mask).String()
		}
		for k, v := range g.buildOpenVPNCCDIPv6Fields(ctx, interfaceID, clientIPv4) {
			ccdData[k] = v
		}
		if derived, ok := ccdData["assigned_ipv6"].(string); ok {
			serverIPv6, _ := ccdData["server_ipv6"].(string)
			ccdData["assigned_ipv6"] = openvpnClientStoredIPv6(storedIPv6, derived, serverIPv6)
		}
	}
	applyOpenVPNCCDIPv6Policy(ccdData)
	if expired {
		ccdData["disabled"] = true // the server refuses the client
	}
	if pushRoutesRaw.Valid && pushRoutesRaw.String != "" {
		ccdData["push_routes"] = pushRoutesRaw.String
	}
	applyOpenVPNCCDOverlayPushRoutes(ccdData, interfaceRole, ifacePushRoutes.String)
	if iroutesRaw.Valid && iroutesRaw.String != "" {
		ccdData["iroutes"] = iroutesRaw.String
	}
	applyOpenVPNCCDRedirectGateway(ccdData, interfaceName, interfaceRole)
	if len(resolvedDNS) > 0 {
		ccdData["push_dns"] = strings.Join(resolvedDNS, ",")
	}
	if len(excludedCIDRs) > 0 {
		ccdData["excluded_networks"] = strings.Join(excludedCIDRs, ",")
	}

	return ccdData, agentID, nil
}

// triggerExcludedNetworkCCDUpdate fetches excluded networks for an OpenVPN client
// and sends a full CCD update command to the agent so the CCD file includes
// push "route X.X.X.X MASK net_gateway" directives.
//
// It WAITS for the agent's answer and returns its error. Previously the send was
// fire-and-forget and only the transport error was logged, so a CCD the agent
// failed to write left the client on a full tunnel without its net_gateway
// exceptions while the Gateway logged "CCD update sent". Callers are HTTP
// handlers, the twin autosync worker and the migration service -- none of them
// run on the agent's message-queue workers, so blocking is safe.
func (g *Gateway) triggerExcludedNetworkCCDUpdate(ctx context.Context, clientID int) error {
	// An older file must not reach the site after a newer one.
	defer lockChange("openvpn-client-ccd", clientID)()
	ccdData, agentID, err := g.buildOpenVPNClientCCDArgs(ctx, clientID)
	if err != nil {
		logger.Error("Failed to build CCD update for OpenVPN client %d: %v", clientID, err)
		return fmt.Errorf("client %d CCD args: %w", clientID, err)
	}
	ccdData["command"] = "openvpn_update_client_ccd"

	return g.applyOpenVPNClientCCDSync(agentID, ccdData)
}

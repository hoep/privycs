package main

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/overlay-service/infrastructure/config"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// BULK EXIT IMPORT - WireGuard slice
// ============================================================================
//
// This file implements the WireGuard slice of the bulk-exit-import feature.
// It parses a single WireGuard .conf and creates ONE overlay-provider PEER
// (peer_type='vpn_exit') on the provider interface job.ProviderInterfaceID,
// mirroring the single "Add WireGuard exit" flow in interfaces_peers_api.go.
//
// REFERENCE MIRRORED (single-create path):
//   - cmd/gateway/interfaces_peers_api.go :: (*Gateway).insertPeerToDB
//     (lines 382-588) — the overlay_providers branch: allowed_ips =
//     "0.0.0.0/0,::/0", wg_interface_ip = joined tunnel addresses from the
//     [Interface] Address, endpoint kept, 18-column InsertPeerReturningIDRow.
//   - cmd/gateway/interfaces_peers_api.go :: (*Gateway).HandleAddPeerToInterface
//     (lines 162-229) — key encryption, sendAddPeerCommand, SetPeerInConfigFile,
//     and the overlay_providers auto-activation via ActivatePeerNamespace.
//
// DEVIATIONS FROM THE SINGLE-CREATE PATH (documented, not silently guessed):
//   1. Activation is SYNCHRONOUS here (the contract requires it so the caller
//      can attribute an activation failure to THIS exit). The single-create
//      path activates in a background goroutine to keep the HTTP response fast.
//   2. Key encryption uses g.agentKeyManager.EncryptKey(...) directly, exactly
//      as the contract specifies. This is identical to the single path's
//      encryptWithAgentKey(g.agentKeyManager, agentID, plaintext) helper, which
//      is a thin wrapper that calls km.EncryptKey(plaintext) (master-key path).
//   3. The add-peer agent command (peer.add) and the optimistic
//      SetPeerInConfigFile(true) are sent only on a best-effort basis: a
//      transient agent-command failure does NOT roll back the row (the row is
//      retryable and the namespace activation re-pushes the peer config). The
//      single path rolls the peer back on agent-command failure; for a bulk
//      import we keep the row so the operator can retry without re-parsing.

// bulkCreateWireGuardExit parses one WireGuard .conf and creates a single
// overlay-provider peer (vpn_exit) on job.ProviderInterfaceID, then enriches
// geo from the peer endpoint and SYNCHRONOUSLY activates the namespace.
//
// Returns:
//   - (peerID, nil)  on full success (row created AND namespace activated)
//   - (peerID, err)  if the row was created but ACTIVATION failed (row kept,
//     retryable)
//   - (0, err)       if parsing or row creation failed
func (g *Gateway) bulkCreateWireGuardExit(ctx context.Context, job bulkJobMeta, exitName string, content []byte) (int, error) {
	// 1. Parse the .conf. A WireGuard exit needs exactly the [Interface] tunnel
	//    address/private key plus one [Peer] (the provider's server endpoint).
	parsed, err := config.NewWireGuardConfigParser().Parse(string(content))
	if err != nil {
		return 0, fmt.Errorf("parse wireguard config: %w", err)
	}
	if parsed.InterfaceSection == nil {
		return 0, fmt.Errorf("wireguard config missing [Interface] section")
	}
	peer := parsed.GetFirstPeer()
	if peer == nil {
		return 0, fmt.Errorf("wireguard config has no [Peer] section")
	}
	if peer.PublicKey == "" {
		return 0, fmt.Errorf("wireguard peer missing PublicKey")
	}
	if peer.Endpoint == "" {
		return 0, fmt.Errorf("wireguard peer missing Endpoint")
	}

	// 2. Derive a unique exit/peer name (exitName is already sanitised UPPERCASE).
	peerName := g.uniqueBulkExitName(ctx, "wireguard_peers", "peer_name", exitName)

	// 3. Geo enrichment from the endpoint host (strip :port / [v6]:port).
	geo := g.enrichGeoFromHost(endpointHost(peer.Endpoint))

	// 4. Insert the overlay-provider peer. Mirrors insertPeerToDB's
	//    overlay_providers branch in interfaces_peers_api.go.
	peerID, err := g.insertBulkWireGuardExitRow(ctx, job, peerName, parsed.InterfaceSection, peer, geo)
	if err != nil {
		return 0, fmt.Errorf("insert wireguard exit peer: %w", err)
	}

	// 5. Push the peer into the agent's WG config (best-effort — see DEVIATIONS).
	//    A transient agent-command failure must NOT discard the created row; the
	//    namespace activation below re-applies the peer config on the agent.
	g.sendBulkWireGuardAddPeer(ctx, job, peerID, peer)

	// 6. SYNCHRONOUS namespace activation. On failure return (peerID, err) so the
	//    caller keeps the (retryable) row but knows activation did not complete.
	nsManager := NewOverlayNamespaceManager(g.dbManager.GetDB, g)
	if err := nsManager.ActivatePeerNamespace(ctx, peerID, job.ProviderInterfaceID); err != nil {
		return peerID, fmt.Errorf("activate namespace for peer %d: %w", peerID, err)
	}

	logger.Info("Bulk WireGuard exit %q created and activated (peer_id=%d, interface_id=%d, country=%s)",
		peerName, peerID, job.ProviderInterfaceID, geo.CountryCode)
	return peerID, nil
}

// insertBulkWireGuardExitRow inserts the overlay-provider (vpn_exit) peer row,
// mirroring the overlay_providers branch of (*Gateway).insertPeerToDB and the
// 18-column wireguard_peers INSERT in InsertPeerReturningIDRow. Private and
// preshared keys are encrypted before storage.
func (g *Gateway) insertBulkWireGuardExitRow(
	ctx context.Context,
	job bulkJobMeta,
	peerName string,
	iface *config.InterfaceConfig,
	peer *config.PeerConfig,
	geo bulkGeoResult,
) (int, error) {
	// Overlay-provider semantics (identical to the single path):
	//   - allowed_ips  = "0.0.0.0/0,::/0"  (route all traffic out the exit)
	//   - wg_interface_ip = the tunnel address(es) from [Interface] Address,
	//     joined; becomes the namespace WG interface [Interface] Address.
	const allowedIPsStr = "0.0.0.0/0,::/0"

	var wgInterfaceIP interface{}
	if len(iface.Address) > 0 {
		wgInterfaceIP = strings.Join(iface.Address, ",")
	}

	// Sustainable guard against silent key generation: a bulk-imported exit MUST carry its
	// own [Interface] PrivateKey, else the agent would mint a throwaway key the upstream does
	// not know -> dead exit. Fail the import instead of creating one. Mirror of the single-add
	// guard in HandleAddPeerToInterface. See project_add_exit_point_drops_imported_keys.
	if iface.PrivateKey == "" {
		return 0, fmt.Errorf("exit config has no [Interface] PrivateKey - refusing to create a keyless exit")
	}

	// Encrypt the provider's tunnel private key (from [Interface] PrivateKey)
	// and the optional preshared key (from [Peer] PresharedKey). Per the
	// contract, use g.agentKeyManager.EncryptKey directly.
	var privateKeyEncrypted, presharedKeyEncrypted string
	{
		enc, err := g.agentKeyManager.EncryptKey(iface.PrivateKey)
		if err != nil {
			return 0, fmt.Errorf("encrypt private key: %w", err)
		}
		privateKeyEncrypted = enc
	}
	if peer.PresharedKey != "" {
		enc, err := g.agentKeyManager.EncryptKey(peer.PresharedKey)
		if err != nil {
			return 0, fmt.Errorf("encrypt preshared key: %w", err)
		}
		presharedKeyEncrypted = enc
	}

	// Geo -> NULL-able provider columns (only set when non-empty, matching the
	// single path which leaves them NULL when blank).
	var providerCountryCode, providerCity interface{}
	if geo.CountryCode != "" {
		providerCountryCode = geo.CountryCode
	}
	if geo.City != "" {
		providerCity = geo.City
	}

	// 18-column INSERT, exact order of InsertPeerReturningIDRow:
	//   interface_id, peer_name, peer_type, public_key, private_key_encrypted,
	//   wg_interface_ip, allowed_ips, server_networks, peer_networks, endpoint,
	//   persistent_keepalive, preshared_key_encrypted, user_id,
	//   provider_country_code, provider_city, overlay_autostart, routing_policy,
	//   expires_at
	var peerID int
	err := repository.NewWireGuardSQL(g.dbManager.GetDB()).InsertPeerReturningIDRow(ctx,
		job.ProviderInterfaceID,  // interface_id
		peerName,                 // peer_name
		"vpn_exit",               // peer_type
		peer.PublicKey,           // public_key
		privateKeyEncrypted,      // private_key_encrypted
		wgInterfaceIP,            // wg_interface_ip (tunnel addr(s) or NULL)
		allowedIPsStr,            // allowed_ips (full tunnel)
		nil,                      // server_networks (unused for provider exits)
		"",                       // peer_networks
		peer.Endpoint,            // endpoint (provider server addr; kept for providers)
		peer.PersistentKeepalive, // persistent_keepalive
		presharedKeyEncrypted,    // preshared_key_encrypted
		nil,                      // user_id
		providerCountryCode,      // provider_country_code
		providerCity,             // provider_city
		true,                     // overlay_autostart (default true, as single path)
		nil,                      // routing_policy
		nil,                      // expires_at (NULL = permanent)
	).Scan(&peerID)
	if err != nil {
		return 0, err
	}
	return peerID, nil
}

// sendBulkWireGuardAddPeer best-effort pushes the new exit peer into the
// agent's running WireGuard config (peer.add) and optimistically flags it
// in_config_file=true, mirroring HandleAddPeerToInterface. Failures are logged
// but not fatal: the subsequent ActivatePeerNamespace re-applies peer config,
// and the row is intentionally retained for retry (see DEVIATIONS).
func (g *Gateway) sendBulkWireGuardAddPeer(ctx context.Context, job bulkJobMeta, peerID int, peer *config.PeerConfig) {
	if job.AgentID == "" {
		logger.Debug("bulk WireGuard exit: no agent id on job %d; skipping peer.add (namespace activation will apply config)", job.ID)
		return
	}

	agentID, interfaceName, err := g.getInterfaceAgentInfo(ctx, job.ProviderInterfaceID)
	if err != nil {
		logger.Warning("bulk WireGuard exit: cannot resolve provider interface %d agent/name: %v (namespace activation will apply config)", job.ProviderInterfaceID, err)
		return
	}

	// Overlay-provider peers route all traffic; the agent-side [Peer] AllowedIPs
	// is the full tunnel, matching the stored allowed_ips.
	payload := AddPeerWebSocketPayload{
		InterfaceName:       interfaceName,
		PublicKey:           peer.PublicKey,
		AllowedIPs:          []string{"0.0.0.0/0", "::/0"},
		Endpoint:            peer.Endpoint,
		PersistentKeepalive: peer.PersistentKeepalive,
		PresharedKey:        peer.PresharedKey,
	}
	parentObfEnabled, _ := repository.NewWireGuardSQL(g.dbManager.GetDB()).IsInterfaceObfuscationEnabled(ctx, job.ProviderInterfaceID)
	payload.ObfuscationEnabled = parentObfEnabled

	if err := g.sendAddPeerCommand(ctx, agentID, peerID, payload); err != nil {
		logger.Warning("bulk WireGuard exit: peer.add to agent %s failed for peer %d: %v (kept row; namespace activation will apply config)", agentID, peerID, err)
		return
	}

	if err := repository.NewWireGuardSQL(g.dbManager.GetDB()).SetPeerInConfigFile(ctx, peerID, true); err != nil {
		logger.Debug("bulk WireGuard exit: failed to set in_config_file=true for peer %d: %v (self-heals on WG sync)", peerID, err)
	}
}

// endpointHost returns the host portion of a WireGuard endpoint ("host:port" or
// "[v6]:port"), without the port. If there is no port, the input is returned
// trimmed. Used to feed geo enrichment (which expects a bare host/IP).
func endpointHost(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(endpoint); err == nil {
		return host
	}
	// No port present: strip surrounding brackets from a bare IPv6 literal.
	return strings.Trim(endpoint, "[]")
}

package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/netutil"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// ============================================================================
// Database Operations
// ============================================================================

func (g *Gateway) getIPSecInterfaces(ctx context.Context, filter *IPSecInterfaceFilter) ([]IPSecInterface, int, error) {
	db := g.dbManager.GetDB()

	// Build query
	query := `
		SELECT i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role, i.interface_mode,
		       i.listen_port, i.local_id, i.remote_id, i.local_addrs, i.remote_addrs,
		       i.virtual_ip_pool, i.virtual_ip_pool_ipv6, i.push_dns, i.push_routes,
		       i.ike_version, i.ike_proposals, i.ike_lifetime, i.rekey_time, i.dpd_delay, i.dpd_timeout,
		       i.fragmentation, i.mobike, i.encap, i.send_cert_request, i.send_cert,
		       i.esp_proposals, i.esp_lifetime, i.local_ts, i.remote_ts, i.start_action, i.close_action,
		       i.dpd_action, i.mode, i.replay_window, i.compress,
		       i.auth_method, i.local_auth_method, i.remote_auth_method, i.local_cert_id, i.remote_cert_id,
		       i.ca_id, i.psk_encrypted, i.local_key_encrypted, i.eap_identity, i.eap_method,
		       COALESCE(i.eap_enabled, false) as eap_enabled,
		       i.status, i.autostart, COALESCE(i.pq_safe, false) AS pq_safe,
		       i.ppk_id, i.ppk_secret_encrypted, i.created_at, i.updated_at,
		       i.overlay_provider_interface_id, i.overlay_provider_vpn_type, i.overlay_routing_policy,
		       COALESCE(ca.name, '') as ca_name,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id), 0) as connection_count,
		       COALESCE((SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = i.id AND c.is_connected = true), 0) as connected_count
		FROM ipsec_interfaces i
		LEFT JOIN ipsec_certificate_authorities ca ON i.ca_id = ca.id
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if filter.AgentID != nil {
		query += fmt.Sprintf(" AND i.agent_id = $%d", argIdx)
		args = append(args, *filter.AgentID)
		argIdx++
	}
	if filter.Status != nil {
		query += fmt.Sprintf(" AND i.status = $%d", argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.InterfaceType != nil {
		query += fmt.Sprintf(" AND i.interface_type = $%d", argIdx)
		args = append(args, *filter.InterfaceType)
		argIdx++
	}
	if filter.InterfaceRole != nil {
		query += fmt.Sprintf(" AND i.interface_role = $%d", argIdx)
		args = append(args, *filter.InterfaceRole)
		argIdx++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM ipsec_interfaces i WHERE 1=1"
	countArgs := []interface{}{}
	countIdx := 1
	if filter.AgentID != nil {
		countQuery += fmt.Sprintf(" AND i.agent_id = $%d", countIdx)
		countArgs = append(countArgs, *filter.AgentID)
		countIdx++
	}
	if filter.Status != nil {
		countQuery += fmt.Sprintf(" AND i.status = $%d", countIdx)
		countArgs = append(countArgs, *filter.Status)
		countIdx++
	}
	if filter.InterfaceType != nil {
		countQuery += fmt.Sprintf(" AND i.interface_type = $%d", countIdx)
		countArgs = append(countArgs, *filter.InterfaceType)
		countIdx++
	}
	if filter.InterfaceRole != nil {
		countQuery += fmt.Sprintf(" AND i.interface_role = $%d", countIdx)
		countArgs = append(countArgs, *filter.InterfaceRole)
	}

	var total int
	if err := db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Add pagination
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY i.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	interfaces := []IPSecInterface{}
	for rows.Next() {
		var iface IPSecInterface
		err := rows.Scan(
			&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
			&iface.ListenPort, &iface.LocalID, &iface.RemoteID, pq.Array(&iface.LocalAddrs), pq.Array(&iface.RemoteAddrs),
			&iface.VirtualIPPool, &iface.VirtualIPPoolIPv6, pq.Array(&iface.PushDNS), pq.Array(&iface.PushRoutes),
			&iface.IKEVersion, pq.Array(&iface.IKEProposals), &iface.IKELifetime, &iface.RekeyTime, &iface.DPDDelay, &iface.DPDTimeout,
			&iface.Fragmentation, &iface.MobIKE, &iface.Encap, &iface.SendCertRequest, &iface.SendCert,
			pq.Array(&iface.ESPProposals), &iface.ESPLifetime, pq.Array(&iface.LocalTS), pq.Array(&iface.RemoteTS), &iface.StartAction, &iface.CloseAction,
			&iface.DPDAction, &iface.Mode, &iface.ReplayWindow, &iface.Compress,
			&iface.AuthMethod, &iface.LocalAuthMethod, &iface.RemoteAuthMethod, &iface.LocalCertID, &iface.RemoteCertID,
			&iface.CAID, &iface.PSKEncrypted, &iface.LocalKeyEncrypted, &iface.EAPIdentity, &iface.EAPMethod,
			&iface.EAPEnabled,
			&iface.Status, &iface.Autostart, &iface.PQSafe,
			&iface.PPKID, &iface.PPKSecretEncrypted, &iface.CreatedAt, &iface.UpdatedAt,
			&iface.OverlayProviderInterfaceID, &iface.OverlayProviderVPNType, &iface.OverlayRoutingPolicy,
			&iface.CAName, &iface.ConnectionCount, &iface.ConnectedCount,
		)
		if err != nil {
			logger.Error("Failed to scan IPSec interface: %v", err)
			continue
		}
		interfaces = append(interfaces, iface)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return interfaces, total, nil
}

func (g *Gateway) getIPSecInterfaceByID(ctx context.Context, id int) (*IPSecInterface, error) {
	filter := &IPSecInterfaceFilter{Limit: 1}

	var iface IPSecInterface
	err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetInterfaceRowByID(ctx, id).Scan(
		&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
		&iface.ListenPort, &iface.LocalID, &iface.RemoteID, pq.Array(&iface.LocalAddrs), pq.Array(&iface.RemoteAddrs),
		&iface.VirtualIPPool, &iface.VirtualIPPoolIPv6, pq.Array(&iface.PushDNS), pq.Array(&iface.PushRoutes),
		&iface.IKEVersion, pq.Array(&iface.IKEProposals), &iface.IKELifetime, &iface.RekeyTime, &iface.DPDDelay, &iface.DPDTimeout,
		&iface.Fragmentation, &iface.MobIKE, &iface.Encap, &iface.SendCertRequest, &iface.SendCert,
		pq.Array(&iface.ESPProposals), &iface.ESPLifetime, pq.Array(&iface.LocalTS), pq.Array(&iface.RemoteTS), &iface.StartAction, &iface.CloseAction,
		&iface.DPDAction, &iface.Mode, &iface.ReplayWindow, &iface.Compress,
		&iface.AuthMethod, &iface.LocalAuthMethod, &iface.RemoteAuthMethod, &iface.LocalCertID, &iface.RemoteCertID,
		&iface.CAID, &iface.PSKEncrypted, &iface.LocalKeyEncrypted, &iface.EAPIdentity, &iface.EAPMethod,
		&iface.EAPEnabled,
		&iface.Status, &iface.Autostart, &iface.PQSafe,
		&iface.PPKID, &iface.PPKSecretEncrypted, &iface.CreatedAt, &iface.UpdatedAt,
		&iface.OverlayProviderInterfaceID, &iface.OverlayProviderVPNType, &iface.OverlayRoutingPolicy,
		&iface.CAName, &iface.ConnectionCount, &iface.ConnectedCount,
		// The local address was never read here, so GET and the edit form
		// always showed it empty although it is stored.
		&iface.Address,
	)
	if err != nil {
		return nil, err
	}

	_ = filter // Used for consistent pattern with list query
	return &iface, nil
}

func (g *Gateway) getIPSecInterfaceByName(ctx context.Context, agentID, name string) (*IPSecInterface, error) {
	id, err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetInterfaceIDByName(ctx, agentID, name)
	if err != nil {
		return nil, err
	}
	return g.getIPSecInterfaceByID(ctx, id)
}

func (g *Gateway) createIPSecInterface(ctx context.Context, req *CreateIPSecInterfaceRequest) (*IPSecInterface, error) {
	db := g.dbManager.GetDB()

	// Post-quantum safe (RFC 8784): pq_safe starts the interface in
	// "optional" mode. Every client gets its own PPK (ipsec_ppk_mode.go), so
	// the interface-level ppk_id/ppk_secret_encrypted columns stay empty.
	var ppkID, ppkSecretEncrypted *string

	// Encrypt PSK if provided (reads go through decryptKeyMaterial, tolerant).
	var pskEncrypted *string
	if req.PSK != nil && *req.PSK != "" {
		enc := *req.PSK
		if e, encErr := g.agentKeyManager.EncryptKey(*req.PSK); encErr == nil {
			enc = e
		} else {
			logger.Error("Failed to encrypt IPSec PSK: %v", encErr)
		}
		pskEncrypted = &enc
	}

	// Set interface_mode based on IKE version if not provided
	interfaceMode := req.InterfaceMode
	if interfaceMode == "" {
		if req.IKEVersion == 1 {
			interfaceMode = "ikev1"
		} else {
			interfaceMode = "ikev2" // Default to IKEv2
		}
	}

	// Set interface_role if not provided (derive from type)
	interfaceRole := req.InterfaceRole
	if interfaceRole == "" {
		switch req.InterfaceType {
		case "roadwarrior":
			interfaceRole = "server"
		case "overlay_providers":
			interfaceRole = "overlay_providers"
		case "overlay_clients":
			interfaceRole = "overlay_clients"
		default:
			interfaceRole = "client"
		}
	}

	// A client-facing interface hands out addresses from its pool. The console
	// wizard asks for the client network as "Server Address" and sends it as
	// address only, so the interface was created without a pool and clients
	// could connect but got no virtual IP. Derive the pool from that network
	// when none is given, as the existing interfaces are configured.
	if (req.VirtualIPPool == nil || *req.VirtualIPPool == "") && req.Address != nil &&
		(interfaceRole == "server" || interfaceRole == "overlay_clients") {
		if pool := netutil.CIDRToSubnet(strings.TrimSpace(*req.Address)); pool != "" {
			req.VirtualIPPool = &pool
		}
	}

	var id int
	var createdAt, updatedAt time.Time
	err := repository.NewIPSecSQL(db).InsertInterfaceRow(ctx,
		req.AgentID, req.InterfaceName, req.InterfaceType, interfaceRole, interfaceMode,
		req.ListenPort, req.LocalID, req.RemoteID, pq.Array(req.LocalAddrs), pq.Array(req.RemoteAddrs),
		req.VirtualIPPool, pq.Array(req.PushDNS), pq.Array(req.PushRoutes),
		req.IKEVersion, pq.Array(req.IKEProposals), req.IKELifetime, req.DPDDelay, req.DPDTimeout,
		pq.Array(req.ESPProposals), req.ESPLifetime, pq.Array(req.LocalTS), pq.Array(req.RemoteTS),
		req.AuthMethod, req.CAID, req.LocalCertID, pskEncrypted, req.EAPIdentity, req.EAPMethod,
		"inactive", req.Autostart, req.Address, req.MobIKE, req.Encap, req.PQSafe,
		ppkID, ppkSecretEncrypted,
		// Sent by the wizard and the expert form but never stored before:
		// the IPv6 pool fell back to a derived ULA and a new Shield interface
		// had no provider link (no dynamic routing, no exit selection).
		req.VirtualIPPoolIPv6, req.OverlayProviderInterfaceID, nullIfEmpty(req.OverlayProviderVPNType), req.OverlayRoutingPolicy,
		req.StartAction, req.CloseAction, req.DPDAction,
	).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	// Ensure VPN network entry exists for this IPSec interface
	vpnSubnet := ""
	if req.VirtualIPPool != nil && *req.VirtualIPPool != "" {
		vpnSubnet = *req.VirtualIPPool
	} else if req.Address != nil && *req.Address != "" {
		vpnSubnet = netutil.CIDRToSubnet(*req.Address)
	}
	if vpnSubnet != "" {
		go g.ensureVPNNetwork(ctx, "IPSec", req.InterfaceName, vpnSubnet, req.AgentID)
	}

	return g.getIPSecInterfaceByID(ctx, id)
}

func (g *Gateway) updateIPSecInterface(ctx context.Context, id int, req *UpdateIPSecInterfaceRequest) (*IPSecInterface, error) {
	db := g.dbManager.GetDB()

	_, err := repository.NewIPSecSQL(db).UpdateInterfacePartial(ctx, id,
		req.ListenPort, req.LocalID, req.RemoteID,
		pq.Array(req.LocalAddrs), pq.Array(req.RemoteAddrs),
		req.VirtualIPPool, pq.Array(req.PushDNS), pq.Array(req.PushRoutes),
		pq.Array(req.IKEProposals), req.IKELifetime, req.DPDDelay, req.DPDTimeout,
		pq.Array(req.ESPProposals), req.ESPLifetime, pq.Array(req.LocalTS), pq.Array(req.RemoteTS),
		req.Autostart,
		req.CAID, req.LocalCertID, req.AuthMethod,
		req.EAPEnabled,
		req.MobIKE, req.Encap,
		req.VirtualIPPoolIPv6,
		// The edit form sends the local address; it was never written.
		req.Address,
	)
	if err != nil {
		return nil, err
	}

	// Ensure VPN network entry exists when VIP pool or address is set/updated
	vpnSubnet := ""
	if req.VirtualIPPool != nil && *req.VirtualIPPool != "" {
		vpnSubnet = *req.VirtualIPPool
	} else if req.Address != nil && *req.Address != "" {
		vpnSubnet = netutil.CIDRToSubnet(*req.Address)
	}
	if vpnSubnet != "" {
		iface, _ := g.getIPSecInterfaceByID(ctx, id)
		if iface != nil {
			go g.ensureVPNNetwork(ctx, "IPSec", iface.InterfaceName, vpnSubnet, iface.AgentID)
		}
	}

	return g.getIPSecInterfaceByID(ctx, id)
}

// ensureVPNNetwork creates the networks table entry for a VPN interface's subnet, or
// moves it when the subnet changed.
// This ensures VPN subnets appear in /connectivity/networks and in the network group management modal.
// vpnType should be "IPSec", "OpenVPN", or "WireGuard" for log messages and descriptions.
func (g *Gateway) ensureVPNNetwork(ctx context.Context, vpnType, interfaceName, subnetCIDR, agentID string) {
	// Callers pass interface addresses ("10.11.0.254/24"); the networks table
	// stores the network ("10.11.0.0/24") in a cidr column, which rejects host
	// bits. Normalise here so no caller can forget it.
	subnetCIDR = netutil.CIDRToSubnet(strings.TrimSpace(subnetCIDR))
	if subnetCIDR == "" {
		return
	}
	// Callers run this in a goroutine with their request context, which is
	// cancelled as soon as the response is written. Keep the values, drop the
	// cancellation, and bound the work instead.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()

	netRepo := repository.NewNetworksSQL(g.dbManager.GetDB())
	networkName := interfaceName + " VPN Net"
	description := fmt.Sprintf("Auto-discovered from %s interface %s", vpnType, interfaceName)

	// An existing entry is left alone: its name and description may have been
	// edited, and a deleted or inactive one must not come back with its grants.
	listed, deleted, err := netRepo.VPNNetworkState(ctx, subnetCIDR, networkName)
	if err != nil {
		logger.Warning("[%s] Networks not readable for %s: %v", vpnType, interfaceName, err)
		return
	}
	if listed || deleted {
		return
	}
	moved, err := netRepo.MoveVPNNetwork(ctx, networkName, agentID, subnetCIDR)
	if err != nil {
		logger.Warning("[%s] Failed to change the VPN network of %s to %s: %v", vpnType, interfaceName, subnetCIDR, err)
		return
	}
	if moved {
		logger.Info("[%s] VPN network of %s is now %s", vpnType, interfaceName, subnetCIDR)
	} else if err := netRepo.InsertVPNNetwork(ctx, networkName, subnetCIDR, description, agentID); err != nil {
		logger.Warning("[%s] Failed to create VPN network for %s: %v", vpnType, interfaceName, err)
		return
	} else {
		logger.Info("[%s] Created VPN network entry for %s: %s", vpnType, interfaceName, subnetCIDR)
	}
	if !testing.Testing() {
		g.resyncAssignedRoutes(ctx)
		g.resyncUserAccess()
	}
}

func (g *Gateway) deleteIPSecInterface(ctx context.Context, id int) error {
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())

	// Delete connections first. Original handler logs but proceeds on
	// failure (operator-visible semantics during interface removal).
	if err := repo.DeleteConnectionsByInterfaceID(ctx, id); err != nil {
		logger.Warning("Failed to delete connections for interface %d: %v", id, err)
	}

	// Delete interface
	return repo.DeleteInterface(ctx, id)
}

func (g *Gateway) updateIPSecInterfaceStatus(ctx context.Context, id int, status string) error {
	return repository.NewIPSecSQL(g.dbManager.GetDB()).SetInterfaceStatus(ctx, id, status)
}

func (g *Gateway) updateIPSecInterfaceAutostart(ctx context.Context, id int, agentID, name string, enabled bool) error {
	return setIPSecAutostartOnSite(ctx, g.SendCommandAndWait,
		repository.NewIPSecSQL(g.dbManager.GetDB()).SetInterfaceAutostart, agentID, id, name, enabled)
}

// setIPSecAutostartOnSite tells the site whether the interface starts with
// the system, then records it. Until 0.9.5.210 only the row changed: strongSwan
// loads every conf.d file at boot, so every IPsec interface started with the
// system whatever the console showed.
func setIPSecAutostartOnSite(ctx context.Context, send agentCommandFunc, setDB func(context.Context, int, bool) error,
	agentID string, id int, name string, enabled bool) error {
	if _, err := send(agentID, "ipsec_set_autostart", map[string]interface{}{
		"interface_name": name,
		"autostart":      enabled,
	}, 30*time.Second); err != nil {
		return fmt.Errorf("site %s: %w", agentID, err)
	}
	return setDB(ctx, id, enabled)
}

// respondIPSecAutostartError answers a failed autostart change: 409
// site_offline when the site is not connected, otherwise 500 with the reason.
func respondIPSecAutostartError(w http.ResponseWriter, err error) {
	if isAgentOffline(err) {
		respondSiteOffline(w)
		return
	}
	respondWithError(w, http.StatusInternalServerError, "Failed to update autostart: "+err.Error(), nil)
}

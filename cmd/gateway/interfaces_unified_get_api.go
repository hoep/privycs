package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleGetInterfaceByID returns a protocol-agnostic view of an interface
// by ID. The frontend several places hold only `interface_id` (coming from a
// unified connections list) without knowing whether it's a WireGuard, OpenVPN,
// or IPSec interface — they need a single URL to fetch the minimal interface
// info (protocol, role, overlay_provider_interface_id, server_network_ipv6,
// etc.) without having to try three different protocol-specific endpoints.
//
// The three protocol tables use independent SERIAL ID sequences so the same
// integer can in principle exist in more than one table. We probe in a fixed
// order — wireguard, openvpn, ipsec — and return the first match; collisions
// are vanishingly rare in practice because each protocol's tables grow
// independently, and if one ever did occur the frontend would still get a
// usable answer (the caller is typically following an explicit
// `conn.interface_id` that was joined against the right protocol anyway).
//
// GET /api/v1/interfaces/{id}
func (g *Gateway) HandleGetInterfaceByID(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	db := g.dbManager.GetDB()
	ctx := r.Context()

	type unifiedIface struct {
		ID                         int         `json:"id"`
		Protocol                   string      `json:"protocol"`
		InterfaceName              string      `json:"interface_name"`
		InterfaceRole              string      `json:"interface_role,omitempty"`
		InterfaceType              string      `json:"interface_type,omitempty"`
		InterfaceMode              string      `json:"interface_mode,omitempty"`
		AgentID                    string      `json:"agent_id,omitempty"`
		ServerNetwork              string      `json:"server_network,omitempty"`
		ServerNetworkIPv6          string      `json:"server_network_ipv6,omitempty"`
		OverlayProviderInterfaceID interface{} `json:"overlay_provider_interface_id,omitempty"`
		OverlayProviderVPNType     string      `json:"overlay_provider_vpn_type,omitempty"`
		OverlayRoutingPolicy       string      `json:"overlay_routing_policy,omitempty"`
		Status                     string      `json:"status,omitempty"`
		// WireGuard edit-mode fields. The edit modal in
		// UnifiedInterfacesView calls this endpoint to pre-fill, so any
		// field it needs must round-trip here.
		ListenPort interface{} `json:"listen_port,omitempty"`
		Address    []string    `json:"address,omitempty"`
		DNS        []string    `json:"dns,omitempty"`
		MTU        interface{} `json:"mtu,omitempty"`
		FWMark     interface{} `json:"fw_mark,omitempty"`
		Table      string      `json:"table,omitempty"`
		// The operator's own hook commands (custom_* columns); post_up etc.
		// mirror the generated conf.
		CustomPostUp   string      `json:"custom_post_up"`
		CustomPreDown  string      `json:"custom_pre_down"`
		CustomPostDown string      `json:"custom_post_down"`
		Description    string      `json:"description,omitempty"`
		Autostart      interface{} `json:"autostart,omitempty"`
		PreUp          string      `json:"pre_up,omitempty"`
		PostUp         string      `json:"post_up,omitempty"`
		PreDown        string      `json:"pre_down,omitempty"`
		PostDown       string      `json:"post_down,omitempty"`
		// AmneziaWG obfuscation state — the edit modal's ObfuscationSection
		// pre-fills toggle + values from these, and the variant-switch
		// warning modal compares pre-edit vs post-edit on submit.
		ObfuscationEnabled bool            `json:"obfuscation_enabled"`
		ObfuscationConfig  json.RawMessage `json:"obfuscation_config,omitempty"`
		// NAT configuration — derived from PostUp commands at request time,
		// not stored in DB. Without this the edit modal's NAT-IPv6 toggle
		// always read `undefined → false` and the operator's actual NAT-v6
		// MASQUERADE rules looked like the toggle was off. The legacy
		// HandleGetInterface (in interfaces_api.go) computed this but the
		// route `/api/v1/interfaces/{id}` actually dispatches to THIS
		// unified handler, so the legacy detection never ran.
		NATConfig *NATConfigResponse `json:"nat_config,omitempty"`
		// Overlay exit counts. For an overlay_providers interface these are the
		// exit points the provider offers; the ExitPoolConfigModal reads them to
		// render Total / Connected / Offline. The list endpoints already compute
		// these, but this unified single-GET historically omitted them, so the
		// modal always showed 0 exits even when the provider had many connected.
		PeerCount        int `json:"peer_count,omitempty"`
		ConnectedPeers   int `json:"connected_peers,omitempty"`
		ClientCount      int `json:"client_count,omitempty"`
		ConnectedClients int `json:"connected_clients,omitempty"`
	}

	// Probe wireguard first. WG has fewer columns than OpenVPN — no
	// server_network / server_network_ipv6 / overlay_provider_vpn_type. Keep
	// the query minimal to avoid "column does not exist" errors. Pull all
	// edit-mode fields here so the unified edit modal can pre-fill without
	// having to call a second protocol-specific endpoint.
	{
		var iface unifiedIface
		var (
			role, ifaceType, ifaceMode, opol, status, address, dns sql.NullString
			description, preUp, postUp, preDown, postDown          sql.NullString
			routingTable                                           sql.NullString
			opid, listenPort, mtu, fwMark                          sql.NullInt64
			autostart, obfuscationEnabled                          sql.NullBool
			obfuscationConfig                                      []byte
		)
		// routing_table holds the form's Table choice (auto/off/number); it
		// is returned as "table" so the edit form reopens with it.
		err := repository.NewUnifiedInterfaceGetSQL(db).GetWireGuardInterfaceRow(ctx, id).Scan(
			&iface.ID, &iface.InterfaceName,
			&role, &ifaceType,
			&ifaceMode,
			&iface.AgentID,
			&opid,
			&opol,
			&status,
			&listenPort,
			&address, &dns,
			&mtu, &fwMark,
			&description,
			&autostart,
			&preUp, &postUp,
			&preDown, &postDown,
			&routingTable,
			&obfuscationEnabled,
			&obfuscationConfig,
		)
		if err == nil {
			iface.Protocol = "wireguard"
			iface.InterfaceRole = role.String
			iface.InterfaceType = ifaceType.String
			iface.InterfaceMode = ifaceMode.String
			if opid.Valid {
				iface.OverlayProviderInterfaceID = opid.Int64
			}
			iface.OverlayProviderVPNType = "wireguard"
			iface.OverlayRoutingPolicy = opol.String
			iface.Status = status.String
			if listenPort.Valid {
				iface.ListenPort = listenPort.Int64
			}
			// address / dns are stored as comma-separated strings in the DB
			// and exposed to the frontend as arrays.
			if address.String != "" {
				iface.Address = services.SplitAndTrim(address.String)
			}
			if dns.String != "" {
				iface.DNS = services.SplitAndTrim(dns.String)
			}
			if mtu.Valid {
				iface.MTU = mtu.Int64
			}
			if fwMark.Valid {
				iface.FWMark = fwMark.Int64
			}
			iface.Description = description.String
			if autostart.Valid {
				iface.Autostart = autostart.Bool
			}
			iface.PreUp = preUp.String
			iface.PostUp = postUp.String
			iface.PreDown = preDown.String
			iface.PostDown = postDown.String
			iface.Table = routingTable.String
			if hooks, herr := repository.NewWireGuardSQL(db).GetInterfaceCustomHooks(ctx, id); herr == nil {
				iface.CustomPostUp, iface.CustomPreDown, iface.CustomPostDown = hooks.PostUp, hooks.PreDown, hooks.PostDown
			} else {
				logger.Warning("WireGuard interface %d: custom hooks not loaded: %v", id, herr)
			}
			iface.ObfuscationEnabled = obfuscationEnabled.Bool
			if len(obfuscationConfig) > 0 {
				iface.ObfuscationConfig = json.RawMessage(obfuscationConfig)
			}

			// Exit counts (mirrors the interfaces-list computation in
			// interfaces_api.go): every WG peer on an overlay_providers
			// interface is an exit point; is_connected marks the live ones.
			if cErr := db.QueryRowContext(ctx,
				`SELECT COUNT(id), COUNT(CASE WHEN is_connected = true THEN 1 END) FROM wireguard_peers WHERE interface_id = $1`,
				iface.ID,
			).Scan(&iface.PeerCount, &iface.ConnectedPeers); cErr != nil {
				logger.Warning("HandleGetInterfaceByID: WG exit count for id=%d failed: %v", id, cErr)
			}

			// Derive NAT state from PostUp content. ip4tables/ip6tables
			// MASQUERADE rules are the source of truth — there's no DB
			// column for the v4/v6 toggles. Mirrors the same detection in
			// interfaces_api.go HandleGetInterface (unused-by-route path).
			// PostUp is stored newline-separated, NOT comma-separated, so
			// strings.Split on "\n" — splitAndTrim (used for address/dns
			// above) is comma-aware and would return the whole blob as one
			// element here, defeating the per-line regex match.
			if postUp.String != "" {
				natService := NewNATPreservationService()
				detection := natService.DetectNATFromPostUp(strings.Split(postUp.String, "\n"))
				iface.NATConfig = &NATConfigResponse{
					EnableIPv4NAT:     detection.HasIPv4NAT,
					EnableIPv6NAT:     detection.HasIPv6NAT,
					ExternalInterface: detection.ExternalInterface,
				}
			}

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(iface)
			return
		}
	}

	// Probe OpenVPN
	{
		var iface unifiedIface
		var (
			role, ifaceType, srvNet, srvNet6, opvpn, opol, status sql.NullString
			opid                                                  sql.NullInt64
		)
		err := repository.NewUnifiedInterfaceGetSQL(db).GetOpenVPNInterfaceRow(ctx, id).Scan(
			&iface.ID, &iface.InterfaceName,
			&role, &ifaceType,
			&iface.AgentID,
			&srvNet, &srvNet6,
			&opid,
			&opvpn, &opol,
			&status,
		)
		if err == nil {
			iface.Protocol = "openvpn"
			iface.InterfaceRole = role.String
			iface.InterfaceType = ifaceType.String
			iface.ServerNetwork = srvNet.String
			iface.ServerNetworkIPv6 = srvNet6.String
			if opid.Valid {
				iface.OverlayProviderInterfaceID = opid.Int64
			}
			iface.OverlayProviderVPNType = opvpn.String
			iface.OverlayRoutingPolicy = opol.String
			iface.Status = status.String

			// Exit counts (mirrors openvpn_interfaces_repository_queries.go):
			// clients on this interface, and the is_connected subset.
			if cErr := db.QueryRowContext(ctx,
				`SELECT COUNT(*), COUNT(CASE WHEN is_connected = true THEN 1 END) FROM openvpn_clients WHERE interface_id = $1`,
				iface.ID,
			).Scan(&iface.ClientCount, &iface.ConnectedClients); cErr != nil {
				logger.Warning("HandleGetInterfaceByID: OpenVPN client count for id=%d failed: %v", id, cErr)
			}

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(iface)
			return
		}
		if err != sql.ErrNoRows {
			logger.Warning("HandleGetInterfaceByID: openvpn probe for id=%d failed: %v", id, err)
		}
	}

	// Probe IPSec. The previous version claimed "no overlay fields on IPSec
	// interfaces" and returned a minimal DTO, but ipsec_interfaces DOES
	// carry overlay_provider_interface_id / overlay_provider_vpn_type /
	// overlay_routing_policy exactly like wireguard_interfaces does.
	// Returning them matches the contract the overlay UI expects: the
	// PeerRoutingConfig.vue component reads overlay_provider_interface_id
	// from this endpoint when the parent didn't pass it as a prop, and
	// without the field it failed with "Provider interface not found.
	// Cannot save routing policy." on every IPSec shielded client.
	{
		var iface unifiedIface
		var (
			role, ifaceType, status sql.NullString
			opid                    sql.NullInt64
			opvpn, opolicy          sql.NullString
		)
		err := repository.NewUnifiedInterfaceGetSQL(db).GetIPSecInterfaceRow(ctx, id).Scan(
			&iface.ID, &iface.InterfaceName,
			&role, &ifaceType,
			&iface.AgentID,
			&status,
			&opid, &opvpn, &opolicy,
		)
		if err == nil {
			iface.Protocol = "ipsec"
			iface.InterfaceRole = role.String
			iface.InterfaceType = ifaceType.String
			iface.Status = status.String
			if opid.Valid {
				iface.OverlayProviderInterfaceID = opid.Int64
			}
			iface.OverlayProviderVPNType = opvpn.String
			iface.OverlayRoutingPolicy = opolicy.String
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(iface)
			return
		}
	}

	logger.Warning("HandleGetInterfaceByID: id=%d not found in any of wireguard/openvpn/ipsec_interfaces", id)
	respondWithError(w, http.StatusNotFound, "Interface not found", nil)
}

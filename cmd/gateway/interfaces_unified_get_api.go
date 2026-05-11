package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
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
		ListenPort  interface{} `json:"listen_port,omitempty"`
		Address     []string    `json:"address,omitempty"`
		DNS         []string    `json:"dns,omitempty"`
		MTU         interface{} `json:"mtu,omitempty"`
		FWMark      interface{} `json:"fw_mark,omitempty"`
		Table       string      `json:"table,omitempty"`
		Description string      `json:"description,omitempty"`
		Autostart   interface{} `json:"autostart,omitempty"`
		PreUp       string      `json:"pre_up,omitempty"`
		PostUp      string      `json:"post_up,omitempty"`
		PreDown     string      `json:"pre_down,omitempty"`
		PostDown    string      `json:"post_down,omitempty"`
		// AmneziaWG obfuscation state — the edit modal's ObfuscationSection
		// pre-fills toggle + values from these, and the variant-switch
		// warning modal compares pre-edit vs post-edit on submit.
		ObfuscationEnabled bool            `json:"obfuscation_enabled"`
		ObfuscationConfig  json.RawMessage `json:"obfuscation_config,omitempty"`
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
			opid, listenPort, mtu, fwMark                          sql.NullInt64
			autostart, obfuscationEnabled                          sql.NullBool
			obfuscationConfig                                      []byte
		)
		// Note: wireguard_interfaces has no "table" column. The frontend's
		// table field is purely a UI concept (auto/off/main/custom number) —
		// the agent emits Table=... in the generated conf based on other
		// fields. Leave it as default "" on the API; the modal handles that.
		err := db.QueryRowContext(ctx, `
			SELECT id, interface_name,
			       COALESCE(interface_role, ''), COALESCE(interface_type, ''),
			       COALESCE(interface_mode, ''),
			       agent_id,
			       overlay_provider_interface_id,
			       COALESCE(overlay_routing_policy, ''),
			       COALESCE(status, ''),
			       listen_port,
			       COALESCE(address, ''), COALESCE(dns, ''),
			       mtu, fw_mark,
			       COALESCE(description, ''),
			       autostart,
			       COALESCE(pre_up, ''), COALESCE(post_up, ''),
			       COALESCE(pre_down, ''), COALESCE(post_down, ''),
			       COALESCE(obfuscation_enabled, false),
			       obfuscation_config
			FROM wireguard_interfaces WHERE id = $1
		`, id).Scan(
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
				iface.Address = splitAndTrim(address.String)
			}
			if dns.String != "" {
				iface.DNS = splitAndTrim(dns.String)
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
			iface.ObfuscationEnabled = obfuscationEnabled.Bool
			if len(obfuscationConfig) > 0 {
				iface.ObfuscationConfig = json.RawMessage(obfuscationConfig)
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(iface)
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
		err := db.QueryRowContext(ctx, `
			SELECT id, interface_name,
			       COALESCE(interface_role, ''), COALESCE(interface_type, ''),
			       agent_id,
			       COALESCE(server_network, ''), COALESCE(server_network_ipv6, ''),
			       overlay_provider_interface_id,
			       COALESCE(overlay_provider_vpn_type, ''), COALESCE(overlay_routing_policy, ''),
			       COALESCE(status, '')
			FROM openvpn_interfaces WHERE id = $1
		`, id).Scan(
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
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(iface)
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
		err := db.QueryRowContext(ctx, `
			SELECT id, interface_name,
			       COALESCE(interface_role, ''), COALESCE(interface_type, ''),
			       agent_id,
			       COALESCE(status, ''),
			       overlay_provider_interface_id,
			       COALESCE(overlay_provider_vpn_type, ''),
			       COALESCE(overlay_routing_policy, '')
			FROM ipsec_interfaces WHERE id = $1
		`, id).Scan(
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
			json.NewEncoder(w).Encode(iface)
			return
		}
	}

	logger.Warning("HandleGetInterfaceByID: id=%d not found in any of wireguard/openvpn/ipsec_interfaces", id)
	respondWithError(w, http.StatusNotFound, "Interface not found", nil)
}

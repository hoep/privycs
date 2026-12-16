package main

import (
	"context"
	"database/sql"
	"net/http"
)

// PUT /api/v1/vpn/interfaces/wireguard/{id} sent update_wireguard_config to
// the site without config content: the site refused with "config content
// required", nothing changed, and the caller got "failed to send command to
// agent" (seen when changing a port through this API). The console edits
// WireGuard interfaces through PUT /api/v1/interfaces/{id}, which builds the
// config, validates it, stores it and deploys it. The unified update now runs
// that handler, as the unified create does since 0.9.5.206.

// wireGuardUpdateBody maps a unified update onto the body of
// PUT /api/v1/interfaces/{id}. Only fields the caller sent are included:
// that handler keeps port, MTU, addresses, DNS, role and mode when they are
// missing, but writes autostart and description as given, so those two are
// filled from the stored interface when the caller did not send them.
func wireGuardUpdateBody(req UpdateUnifiedInterfaceRequest, storedAutostart bool, storedDescription string) map[string]interface{} {
	body := make(map[string]interface{}, len(req.ProtocolConfig)+6)
	for k, v := range req.ProtocolConfig {
		body[k] = v
	}
	if addr, ok := body["address"].(string); ok {
		body["address"] = []string{addr}
	}
	if req.InterfaceName != nil {
		body["interface_name"] = *req.InterfaceName
	}
	if req.InterfaceRole != nil {
		body["interface_role"] = *req.InterfaceRole
	}
	if req.InterfaceMode != nil {
		body["interface_mode"] = *req.InterfaceMode
	}
	if req.ListenPort != nil {
		body["listen_port"] = *req.ListenPort
	}
	if req.Autostart != nil {
		body["autostart"] = *req.Autostart
	} else {
		body["autostart"] = storedAutostart
	}
	if _, ok := body["description"]; !ok {
		body["description"] = storedDescription
	}
	return body
}

// updateWireGuardInterfaceUnified runs the console's WireGuard update.
func (g *Gateway) updateWireGuardInterfaceUnified(w http.ResponseWriter, r *http.Request, id int, iface *UnifiedVPNInterface, req UpdateUnifiedInterfaceRequest) {
	description, err := storedWireGuardDescription(r.Context(), g.dbManager.GetDB(), id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to read interface", nil)
		return
	}
	g.forwardCreate(w, r, wireGuardUpdateBody(req, iface.Autostart, description), g.HandleUpdateInterface)
}

func storedWireGuardDescription(ctx context.Context, db *sql.DB, id int) (string, error) {
	var d string
	err := db.QueryRowContext(ctx, `SELECT COALESCE(description, '') FROM wireguard_interfaces WHERE id = $1`, id).Scan(&d)
	return d, err
}

package main

import "net/http"

// PUT /api/v1/vpn/interfaces/openvpn/{id} sent openvpn_update_interface to the
// site with only the fields the caller gave. The site writes the whole server
// config from that command, so changing a port wrote a config without network,
// cipher and role, and nothing was stored in the database. The unified update
// now runs PUT /api/v1/openvpn/interfaces/{id}, which keeps every field that
// is missing in the request, validates, deploys and stores.

func openVPNUpdateBody(req UpdateUnifiedInterfaceRequest) map[string]interface{} {
	body := make(map[string]interface{}, len(req.ProtocolConfig)+5)
	for k, v := range req.ProtocolConfig {
		body[k] = v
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
	}
	return body
}

func (g *Gateway) updateOpenVPNInterfaceUnified(w http.ResponseWriter, r *http.Request, req UpdateUnifiedInterfaceRequest) {
	g.forwardCreate(w, r, openVPNUpdateBody(req), g.HandleUpdateOpenVPNInterface)
}

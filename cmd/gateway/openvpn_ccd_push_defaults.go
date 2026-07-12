package main

// Shared CCD push defaults for OpenVPN clients.
//
// A CCD that carries push_routes makes the agent emit push-reset, which wipes
// every server-level push directive — including redirect-gateway. Whatever the
// client must still receive therefore has to be re-stated inside the CCD. The
// create/update path did this inline; the clone/migration paths did not, which
// left cloned overlay_clients without a default route (they kept their LAN
// default and egressed via their own ISP). These two helpers are the single
// decision both paths now share.

// applyOpenVPNCCDRedirectGateway sets ccd["redirect_gateway"].
//
// MUST be called after buildOpenVPNCCDIPv6Fields() has been merged into ccd:
// the "ipv6" modifier is decided from ccd["server_ipv6"].
//
// readRedirectGatewayFromConfig() reads the GATEWAY host's own
// /etc/openvpn/server/<iface>.conf, so it only ever returns a value for
// interfaces hosted on the gateway itself. For an interface on a remote agent
// it always returns "", which makes the overlay_clients default below the only
// branch that fires — a non-overlay role cloned to a remote agent still gets no
// redirect_gateway (unchanged from the create path; widening it would alter
// split-tunnel behavior for role "server").
func applyOpenVPNCCDRedirectGateway(ccd map[string]interface{}, interfaceName, interfaceRole string) {
	if rgw := readRedirectGatewayFromConfig(interfaceName); rgw != "" {
		ccd["redirect_gateway"] = rgw
	}
	if interfaceRole != "overlay_clients" {
		return
	}
	if _, has := ccd["redirect_gateway"]; has {
		return
	}
	// The directive string is validated against safeOpenVPNDirective on the
	// agent; any format change is silently dropped there.
	rgw := "redirect-gateway def1 bypass-dhcp"
	if srvV6, ok := ccd["server_ipv6"].(string); ok && srvV6 != "" {
		rgw = "redirect-gateway def1 ipv6 bypass-dhcp"
	}
	ccd["redirect_gateway"] = rgw
}

// applyOpenVPNCCDOverlayPushRoutes sets ccd["push_routes"] for overlay_clients.
//
// The agent only writes push-reset + redirect-gateway when push_routes is
// non-empty, and overlay_clients rows usually carry no client-level push_routes
// (the fallback is applied at CCD-build time and never persisted). Without this
// the redirect_gateway key is dropped on the floor by the agent.
//
// ifacePushRoutes is the comma-joined push_routes of the parent interface.
// MUST be called after the buildOpenVPNCCDIPv6Fields() merge: the IPv6
// catch-all is decided from ccd["server_ipv6"].
func applyOpenVPNCCDOverlayPushRoutes(ccd map[string]interface{}, interfaceRole, ifacePushRoutes string) {
	if interfaceRole != "overlay_clients" {
		return
	}
	if pr, ok := ccd["push_routes"].(string); ok && pr != "" {
		return
	}
	if ifacePushRoutes != "" {
		ccd["push_routes"] = ifacePushRoutes
		return
	}
	// Full tunnel. What actually carries the v6 default is the "ipv6" modifier
	// on redirect-gateway (see applyOpenVPNCCDRedirectGateway); the agent drops
	// these wide prefixes again for overlay_clients (route guard: /8 for v4,
	// /16 for v6). The string is kept verbatim from the create path — its
	// remaining job is to be non-empty, which is what makes the agent emit
	// push-reset and re-state redirect-gateway at all.
	def := "0.0.0.0/1,128.0.0.0/1"
	if srvV6, ok := ccd["server_ipv6"].(string); ok && srvV6 != "" {
		def += ",::/1,8000::/1"
	}
	ccd["push_routes"] = def
}

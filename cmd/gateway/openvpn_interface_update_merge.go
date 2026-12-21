package main

import "slices"

// openvpnUpdateEffective holds the values an OpenVPN interface edit resolves
// to for the fields that can be switched off or cleared.
//
// The update request decodes into OpenVPNInterfaceCreateRequest, whose fields
// are plain values; the old merge (coalesceBool = new || existing, empty list
// or string = keep) made it impossible to switch autostart / client-to-client
// off, remove DNS servers or push routes, disable the IPv6 pool, clear the
// description or save log verbosity 0. Here a key that was SENT wins even
// when it is empty/false/0; a key that was not sent keeps the stored value.
type openvpnUpdateEffective struct {
	Description       string
	PushDNS           []string
	PushRoutes        []string
	ServerNetworkIPv6 *string
	Compress          *string
	LogVerbosity      int
	ClientToClient    bool
	DuplicateCN       bool
	Autostart         bool
}

// mergeOpenVPNUpdate resolves the clearable fields of an edit. sent reports
// whether the request body carried a key.
func mergeOpenVPNUpdate(req OpenVPNInterfaceCreateRequest, existing *OpenVPNInterface, sent func(string) bool) openvpnUpdateEffective {
	eff := openvpnUpdateEffective{
		Description:       existing.Description,
		PushDNS:           existing.PushDNS,
		PushRoutes:        existing.PushRoutes,
		ServerNetworkIPv6: existing.ServerNetworkIPv6,
		Compress:          existing.Compress,
		LogVerbosity:      existing.LogVerbosity,
		ClientToClient:    existing.ClientToClient,
		DuplicateCN:       existing.DuplicateCN,
		Autostart:         existing.Autostart,
	}
	if sent("description") {
		eff.Description = req.Description
	}
	if sent("push_dns") {
		eff.PushDNS = req.PushDNS
	}
	if sent("push_routes") {
		eff.PushRoutes = req.PushRoutes
	}
	if sent("server_network_ipv6") {
		eff.ServerNetworkIPv6 = optionalString(req.ServerNetworkIPv6)
	}
	if sent("compress") {
		// The edit form sends "none" for no compression; the row stores ''.
		// Treat both alike so an unchanged save is not a config change.
		if req.Compress == "none" {
			eff.Compress = nil
		} else {
			eff.Compress = optionalString(req.Compress)
		}
	}
	if sent("log_verbosity") {
		eff.LogVerbosity = req.LogVerbosity
	}
	if sent("client_to_client") {
		eff.ClientToClient = req.ClientToClient
	}
	if sent("duplicate_cn") {
		eff.DuplicateCN = req.DuplicateCN
	}
	if sent("autostart") {
		eff.Autostart = req.Autostart
	}
	return eff
}

// optionalString maps "" to nil (column NULL) and anything else to a pointer.
func optionalString(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

// openvpnServerConfigChanged reports whether an edit changes anything that
// is rendered into the server configuration. Description and autostart are
// not: before, a description-only save restarted the server and dropped
// every connected client.
func openvpnServerConfigChanged(existing *OpenVPNInterface, eff openvpnUpdateEffective, listenPort int, protocol, serverNetwork, cipher, authDigest string,
	keepaliveInterval, keepaliveTimeout, maxClients, tunMTU int, tlsMode, role, mode, ifType string) bool {
	return listenPort != existing.ListenPort ||
		protocol != existing.Protocol ||
		serverNetwork != ptrToString(existing.ServerNetwork) ||
		ptrToString(eff.ServerNetworkIPv6) != ptrToString(existing.ServerNetworkIPv6) ||
		!slices.Equal(eff.PushDNS, existing.PushDNS) ||
		!slices.Equal(eff.PushRoutes, existing.PushRoutes) ||
		cipher != existing.Cipher ||
		authDigest != existing.AuthDigest ||
		ptrToString(eff.Compress) != ptrToString(existing.Compress) ||
		keepaliveInterval != existing.KeepaliveInterval ||
		keepaliveTimeout != existing.KeepaliveTimeout ||
		maxClients != existing.MaxClients ||
		eff.ClientToClient != existing.ClientToClient ||
		eff.DuplicateCN != existing.DuplicateCN ||
		eff.LogVerbosity != existing.LogVerbosity ||
		tunMTU != existing.TunMTU ||
		tlsMode != existing.TLSMode ||
		role != existing.InterfaceRole ||
		mode != existing.InterfaceMode ||
		ifType != existing.InterfaceType
}

// openvpnStoredCompress maps the form's compression value to the column:
// "" and "none" are stored as NULL.
func openvpnStoredCompress(v string) *string {
	if v == "none" {
		return nil
	}
	return optionalString(v)
}

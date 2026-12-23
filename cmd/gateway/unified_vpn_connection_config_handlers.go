package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleDownloadUnifiedConnectionConfig handles GET /api/v1/vpn/connections/{protocol}/{id}/config
func (g *Gateway) HandleDownloadUnifiedConnectionConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid connection ID", nil)
		return
	}

	// Get connection
	conn, err := g.unifiedVPNRepo.GetConnection(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleDownloadUnifiedConnectionConfig get: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connection", nil)
		return
	}
	if conn == nil {
		respondWithError(w, http.StatusNotFound, "connection not found", nil)
		return
	}

	// Dispatch to protocol-specific config generation
	switch protocol {
	case "wireguard":
		g.downloadWireGuardPeerConfig(w, r, conn)
	case "openvpn":
		g.downloadOpenVPNClientConfig(w, r, conn)
	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
	}
}

// downloadWireGuardPeerConfig generates and returns WireGuard peer configuration
func (g *Gateway) downloadWireGuardPeerConfig(w http.ResponseWriter, r *http.Request, conn *UnifiedVPNConnection) {
	ctx := r.Context()

	// Get the interface for this connection
	iface, err := g.unifiedVPNRepo.GetInterface(ctx, "wireguard", conn.InterfaceID)
	if err != nil || iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	// Build WireGuard client config
	var config string
	config += "[Interface]\n"

	// Client needs their own private key - we only have public key stored
	// The actual private key must be generated client-side or retrieved from secure storage
	config += "# PrivateKey = <CLIENT_PRIVATE_KEY>\n"

	// Only include Address if peer has a tunnel IP
	// For routers, AssignedNetworks may contain the network behind the peer, not a tunnel IP
	// Check if it's a host address (/32 or /128) before including
	if conn.AssignedNetworks != nil && *conn.AssignedNetworks != "" {
		networks := *conn.AssignedNetworks
		// Only include if it looks like a host address (contains /32 or /128)
		if strings.Contains(networks, "/32") || strings.Contains(networks, "/128") {
			config += fmt.Sprintf("Address = %s\n", networks)
		}
	}

	// Get interface DNS if available
	if iface.DNSServers != nil && *iface.DNSServers != "" {
		config += fmt.Sprintf("DNS = %s\n", *iface.DNSServers)
	}

	config += "\n[Peer]\n"

	// Server public key
	if iface.PublicKey != nil && *iface.PublicKey != "" {
		config += fmt.Sprintf("PublicKey = %s\n", *iface.PublicKey)
	}

	// AllowedIPs: base = the peer's server_networks (split tunnel) or full
	// tunnel, then subtract excluded networks -- the same computation the admin
	// download path uses, so this endpoint no longer ships full-tunnel and
	// leaks the client's excluded/local networks through the VPN.
	baseAllowedIPs := "0.0.0.0/0, ::/0"
	if conn.ServerNetworks != nil && *conn.ServerNetworks != "" {
		baseAllowedIPs = *conn.ServerNetworks
	}
	allowedIPs, err := g.computeWGAllowedIPsWithExclusions(ctx, fmt.Sprintf("%d", conn.ID), conn.PeerType, baseAllowedIPs)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Cannot read the excluded networks", err)
		return
	}
	config += fmt.Sprintf("AllowedIPs = %s\n", allowedIPs)

	// Server endpoint (needs to be constructed)
	config += fmt.Sprintf("# Endpoint = <SERVER_IP>:%d\n", iface.ListenPort)

	if conn.PersistentKeepalive != nil && *conn.PersistentKeepalive > 0 {
		config += fmt.Sprintf("PersistentKeepalive = %d\n", *conn.PersistentKeepalive)
	}

	// Set response headers for file download
	filename := fmt.Sprintf("%s.conf", conn.ConnectionName)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(config)))

	if _, err := w.Write([]byte(config)); err != nil {
		logger.Error("downloadWireGuardPeerConfig write: %v", err)
	}
}

// downloadOpenVPNClientConfig retrieves OpenVPN client configuration (.ovpn)
func (g *Gateway) downloadOpenVPNClientConfig(w http.ResponseWriter, r *http.Request, conn *UnifiedVPNConnection) {
	// For OpenVPN, we need to request the config from the agent
	// as it contains certificates and keys stored on the agent

	cmdData := map[string]interface{}{
		"interface_id":   conn.InterfaceID,
		"interface_name": conn.InterfaceName,
		"client_id":      conn.ID,
		"client_name":    conn.ConnectionName,
	}
	if conn.CertificateCN != nil {
		cmdData["common_name"] = *conn.CertificateCN
	}

	// Since we need a synchronous response for config download,
	// we use a different approach - check if config exists in database
	// For now, return a placeholder indicating the config must be generated

	config := fmt.Sprintf(`# OpenVPN Client Configuration for %s
# This configuration must be generated via the OpenVPN management interface
# Use the OpenVPN-specific API to generate and download the complete .ovpn file

client
dev tun
proto udp
# remote <SERVER_IP> <PORT>
resolv-retry infinite
nobind
persist-key
persist-tun

# Certificates and keys must be embedded or referenced
# <ca>
# </ca>
# <cert>
# </cert>
# <key>
# </key>
`, conn.ConnectionName)

	// Set response headers for file download
	filename := fmt.Sprintf("%s.ovpn", conn.ConnectionName)
	w.Header().Set("Content-Type", "application/x-openvpn-profile")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(config)))

	if _, err := w.Write([]byte(config)); err != nil {
		logger.Error("downloadOpenVPNClientConfig write: %v", err)
	}
}

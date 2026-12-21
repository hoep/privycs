package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
	"text/template"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OPENVPN CONFIG GENERATOR - PHASE 4.4
// ============================================================================
//
// This file implements template-based OpenVPN configuration generation.
// Generates server configs, client configs, and CCD files.
//
// Compliance:
// - Template-based (no hardcoded values)
// - All parameters from input config
// - Proper validation and error handling

// cidrToNetmask converts CIDR notation to IP and netmask
// Example: "10.100.150.0/24" -> "10.100.150.0 255.255.255.0"
func cidrToNetmask(cidr string) string {
	if cidr == "" {
		return ""
	}

	// Parse CIDR
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		// If parsing fails, return as-is (might already be in correct format)
		return cidr
	}

	// Convert netmask to dotted decimal
	mask := ipNet.Mask
	netmask := fmt.Sprintf("%d.%d.%d.%d", mask[0], mask[1], mask[2], mask[3])

	// Return IP and netmask separated by space
	return fmt.Sprintf("%s %s", ipNet.IP.String(), netmask)
}

// ipNetworkComponents holds parsed IP network information
type ipNetworkComponents struct {
	gatewayIP  net.IP
	networkIP  net.IP
	mask       net.IPMask
	netmaskStr string
}

// parseIPAndMask extracts gateway IP and netmask from CIDR notation
func parseIPAndMask(cidr string) (*ipNetworkComponents, error) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, err
	}

	ip = ip.To4()
	if ip == nil {
		return nil, fmt.Errorf("not a valid IPv4 address")
	}

	networkIP := ipNet.IP.To4()
	if networkIP == nil {
		return nil, fmt.Errorf("not a valid IPv4 network")
	}

	mask := ipNet.Mask
	return &ipNetworkComponents{
		gatewayIP:  ip,
		networkIP:  networkIP,
		mask:       mask,
		netmaskStr: fmt.Sprintf("%d.%d.%d.%d", mask[0], mask[1], mask[2], mask[3]),
	}, nil
}

// calculateClientPool computes IP pool range excluding gateway
func calculateClientPool(comp *ipNetworkComponents) (poolStart, poolEnd string) {
	// 32-bit arithmetic: the old code built addresses from the network's
	// first three octets plus the gateway's last octet, which only works for
	// a /24 (10.8.0.254/25 gave a pool outside 10.8.0.128/25; a /16 with the
	// gateway at the end gave a pool ending in the first /24).
	nw := comp.networkIP.To4()
	gw := comp.gatewayIP.To4()
	mask := net.IP(comp.mask).To4()
	if nw == nil || gw == nil || len(comp.mask) < 4 {
		return
	}
	network := binary.BigEndian.Uint32(nw)
	gateway := binary.BigEndian.Uint32(gw)
	broadcast := network | ^binary.BigEndian.Uint32(mask)
	toIP := func(v uint32) string {
		ip := make(net.IP, 4)
		binary.BigEndian.PutUint32(ip, v)
		return ip.String()
	}

	// Gateway is the first host (or the network address): pool after it.
	if gateway <= network+1 {
		poolStart = toIP(network + 2)
		poolEnd = toIP(broadcast - 1)
		return
	}
	// Otherwise the pool runs from the first host up to just before the gateway.
	poolStart = toIP(network + 1)
	poolEnd = toIP(gateway - 1)
	return
}

// parseGatewayIPConfig parses Gateway-IP/CIDR and returns interface IP, netmask, and client pool
// Example: "10.100.150.254/24" -> gatewayIP="10.100.150.254", netmask="255.255.255.0", poolStart="10.100.150.1", poolEnd="10.100.150.253"
func parseGatewayIPConfig(cidr string) (gatewayIP, netmask, poolStart, poolEnd string) {
	if cidr == "" {
		return
	}

	comp, err := parseIPAndMask(cidr)
	if err != nil {
		return
	}

	gatewayIP = comp.gatewayIP.String()
	netmask = comp.netmaskStr
	poolStart, poolEnd = calculateClientPool(comp)
	return
}

// parseIPv6Network is the IPv6 analogue of parseGatewayIPConfig. Given a
// CIDR such as "fd47:42:42::ffff:ffff:ffff:ffff/64" (Privycs-WG convention
// where the gateway is the highest host in the /64) or "fd47:42:42::1/64"
// (conventional gateway-IP form) or "fd47:42:42::/64" (pure network form),
// it returns the values needed for ifconfig-ipv6 + ifconfig-ipv6-pool:
//
//   - gatewayIPv6  — the server's own IPv6 address on the tunnel. If the
//     input has host bits set, those are preserved as-is. If the input is
//     the pure network (all host bits zero), ::1 is synthesised.
//   - prefix       — the parsed prefix length (e.g. 64).
//   - peer         — a point-to-point peer address for ifconfig-ipv6. Must
//     differ from the server address and sit inside the /prefix. Uses the
//     pool-start so the peer and the first client are the same slot.
//   - poolStart    — the start of the address pool for clients. Uses
//     network+1 (e.g. fd47:42:42::1). If that collides with the server
//     address, network+2 is used instead.
//
// Returns ok=false if the input cannot be parsed as an IPv6 CIDR.
func parseIPv6Network(cidr string) (gatewayIPv6 string, prefix int, peer string, poolStart string, ok bool) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil || ip.To4() != nil {
		return
	}
	ones, bits := ipNet.Mask.Size()
	if bits != 128 {
		return
	}
	prefix = ones

	// network+1 — the canonical low-end of any IPv6 pool.
	lowHost := make(net.IP, len(ipNet.IP))
	copy(lowHost, ipNet.IP)
	lowHost[len(lowHost)-1] = 1

	// Determine the server's own address. If the supplied CIDR has any host
	// bits set (compared to the masked network), keep them verbatim. That
	// lets Privycs WG-style max-host input (::ffff:ffff:ffff:ffff) function
	// as an explicit gateway address without forcing the user to change
	// conventions. If no host bits are set (pure network form), synthesise
	// network+1 as a reasonable default.
	srvBytes := make(net.IP, len(ip))
	copy(srvBytes, ip)
	hasHostBits := false
	for i, b := range srvBytes {
		if b != ipNet.IP[i] {
			hasHostBits = true
			break
		}
	}
	if !hasHostBits {
		srvBytes[len(srvBytes)-1] = 1
	}
	gatewayIPv6 = srvBytes.String()

	// Pool must not overlap the server address. If network+1 collides with
	// the server (i.e. server is ::1), start the pool at ::2 instead.
	poolStartIP := make(net.IP, len(lowHost))
	copy(poolStartIP, lowHost)
	if srvBytes.Equal(poolStartIP) {
		poolStartIP[len(poolStartIP)-1] = 2
	}
	poolStart = poolStartIP.String()

	// ifconfig-ipv6 requires a distinct point-to-point peer. Use the pool
	// start — it is guaranteed to differ from the server address and sit
	// inside the /prefix.
	peer = poolStart

	ok = true
	return
}

// OpenVPN Server Config Template
const serverConfigTemplate = `# OpenVPN Server Configuration
# Generated by Privycs Agent
# Interface: {{.InterfaceName}}
# Role: {{.InterfaceRole}} | Mode: {{.InterfaceMode}}

# Network Settings
{{if eq .InterfaceMode "client"}}client{{else}}mode server
tls-server{{end}}
port {{.Port}}
proto {{.Protocol}}
{{if ne .InterfaceMode "client"}}multihome{{end}}
dev {{.DeviceType}}
{{if ne .InterfaceMode "client"}}topology {{.Topology}}
push "topology {{.Topology}}"{{end}}

# Server network and routing
{{if ne .InterfaceMode "client"}}{{if .GatewayIP}}ifconfig {{.GatewayIP}} {{.Netmask}}
ifconfig-pool {{.PoolStart}} {{.PoolEnd}}
# OpenVPN-Connect 3.x on Windows fails to initialise the wintun
# tunnel adapter in topology-subnet mode if the server does not
# push an explicit route-gateway -- the client substitutes UNSPEC
# for the missing v4 gateway and the ovpnagent rejects tun-setup
# with ip_exception: error parsing IP UNSPEC. Pushing the server
# tunnel IP fixes wintun without affecting Linux/macOS/Android.
push "route-gateway {{.GatewayIP}}"{{else if .ServerNetwork}}server {{.ServerNetwork}}{{end}}
{{if .GatewayIPv6}}ifconfig-ipv6 {{.GatewayIPv6}}/{{.GatewayIPv6Prefix}} {{.PeerIPv6}}
ifconfig-ipv6-pool {{.PoolStartIPv6}}/{{.PoolPrefixIPv6}}
# IPv6 default routing: pushed per-client via ccd/push_routes as the
# ::/1 + 8000::/1 pair (equivalent of def1 for IPv6). Not pushed server-
# wide here because routing role (shielded/full-tunnel vs split) varies
# by client. A global catch-all would clash with per-client carve-outs
# anyway. route-ipv6 net_gateway is NOT supported by OpenVPN: IPv6 LAN
# bypass must happen client-side (Privycs Desktop App post-connect
# adds more-specific routes with the correct physical-interface scope).{{end}}
{{end}}

{{range .PushRoutes}}{{if containsColon .}}push "route-ipv6 {{.}}"
{{else}}push "route {{.}}"
{{end}}{{end}}

{{/* Per-DNS-server tunnel-exception. When the gateway pushes a wider
     net_gateway route for the LAN /24 that contains the DNS server (so
     the LAN keeps direct routing), the DNS-server IP itself MUST be a
     more-specific tunnel exception, otherwise clients with a site-to-site
     tunnel to the gateway hit asymmetric routing: forward via direct LAN,
     return via the WG site-to-site tunnel — stateful firewalls drop the
     UDP/TCP replies as unsolicited. Longest-prefix-match makes the /32 (or
     /128 for v6) win over the /24 net_gateway. The pin is unconditional —
     it is a no-op for clients without a redirect-gateway or site-to-site
     path, and a fix for those who have one. */}}
{{range .PushDNS}}{{if containsColon .}}push "dhcp-option DNS6 {{.}}"
push "route-ipv6 {{.}}/128 vpn_gateway"
{{else}}push "dhcp-option DNS {{.}}"
push "route {{.}} 255.255.255.255 vpn_gateway"
{{end}}{{end}}

# Role-specific configuration
{{if eq .InterfaceRole "routing"}}# ROUTING MODE: No NAT, client-to-client routing enabled
client-to-client
{{else if eq .InterfaceRole "server"}}# SERVER MODE: Full tunnel with NAT for Internet access
# v0.8.2.3: when the interface is dual-stack (.GatewayIPv6 set), the
# ipv6 flag tells OpenVPN to redirect BOTH families. Without it,
# dual-stack clients keep their native v6 default and exit IPv6
# traffic via the underlying network (= leak). Mirrors the per-client
# CCD enrichment in websocket_agent_openvpn_client.go that handles
# the overlay_clients role.
push "redirect-gateway {{if .GatewayIPv6}}ipv6 {{end}}def1 bypass-dhcp"
{{else if eq .InterfaceRole "overlay"}}# OVERLAY MODE: Chaining configuration
{{else if eq .InterfaceRole "overlay_clients"}}# OVERLAY CLIENTS: Reduced MTU for double encapsulation (OpenVPN + WireGuard exit)
# Default 1320: 1500 (Ethernet) - 60 (WG outer) - 60 (OpenVPN header) - 60 (safety).
# Use a higher value only if the outer path supports jumbo frames end-to-end.
tun-mtu {{if gt .TunMTU 0}}{{.TunMTU}}{{else}}1320{{end}}
push "tun-mtu {{if gt .TunMTU 0}}{{.TunMTU}}{{else}}1320{{end}}"
# mtu-disc yes: let kernel do PMTU discovery on the outer UDP socket so large
# datagrams get IP-fragmented at the outer layer instead of silently dropped.
# Replaces the previous "fragment 1300 + push fragment 1300" pair, which
# caused data-channel corruption on OpenVPN 2.5 clients (Synology DSM) when
# the 2.7 server emitted frag framing the 2.5 client could not parse
# (symptom: FRAG_IN error flags=0x4500003c: spurious FRAG_WHOLE flags /
# fragment buffer overflow / FRAG TTL expired, followed by inactivity
# ping-restart loops). TCP is already MTU-safe via mssfix below.
mtu-disc yes
# mssfix: clamps TCP MSS on outgoing SYN so end-to-end TCP naturally stays
# under MTU. Prevents PMTU-discovery blackholes which are common behind NAT
# + firewalls that drop ICMP "Fragmentation Needed".
mssfix 1260
push "mssfix 1260"
{{else if eq .InterfaceRole "overlay_providers"}}# OVERLAY PROVIDERS: Provider-side tunnel
{{end}}
{{if and (ne .InterfaceRole "overlay_clients") (gt .TunMTU 0)}}# Custom MTU configuration
tun-mtu {{.TunMTU}}
push "tun-mtu {{.TunMTU}}"
{{end}}

# PKI and Encryption
{{if .CAPath}}ca {{.CAPath}}{{end}}
{{if .ServerCertPath}}cert {{.ServerCertPath}}{{end}}
{{if .ServerKeyPath}}key {{.ServerKeyPath}}{{end}}
{{if .DHParamsPath}}dh {{.DHParamsPath}}{{end}}
{{if .TLSAuthKeyPath}}tls-auth {{.TLSAuthKeyPath}} 0{{end}}
{{if .TLSCryptKeyPath}}tls-crypt {{.TLSCryptKeyPath}}{{end}}
{{if .TLSCryptV2ServerKeyPath}}tls-crypt-v2 {{.TLSCryptV2ServerKeyPath}}{{end}}

# Security
cipher {{.Cipher}}
auth {{.AuthDigest}}
{{if .TLSVersionMin}}tls-version-min {{.TLSVersionMin}}{{end}}
{{if ne .InterfaceMode "client"}}remote-cert-tls client{{else}}remote-cert-tls server{{end}}

# Connection
keepalive {{.KeepaliveInterval}} {{.KeepaliveTimeout}}
{{if ne .InterfaceMode "client"}}max-clients {{.MaxClients}}{{end}}
{{if .DuplicateCN}}duplicate-cn{{end}}
{{if and .ClientToClient (ne .InterfaceRole "routing")}}client-to-client{{end}}
{{if .CompressDirective}}{{.CompressDirective}}{{end}}

# NAT Traversal - Allow client IP/port to change without disconnect
{{if ne .InterfaceMode "client"}}float{{end}}

# Faster reconnect detection for NAT environments
explicit-exit-notify 1

# Privileges
user nobody
group nogroup
persist-key
persist-tun

# OpenVPN 2.7+ DCO Compatibility
# Disable Data Channel Offload due to kernel module compatibility issues
disable-dco

# Logging
{{if .LogFile}}log-append {{.LogFile}}{{end}}
{{if .StatusFile}}status {{.StatusFile}} {{.StatusInterval}}{{end}}
verb {{.LogVerbosity}}

# Management Interface
{{if .ManagementPort}}management 127.0.0.1 {{.ManagementPort}}{{end}}
{{if .ManagementPassword}}management-client-auth{{end}}

# Client Configuration Directory
{{if ne .InterfaceMode "client"}}{{if .CCDDir}}client-config-dir {{.CCDDir}}{{end}}{{end}}

# Scripts (NAT for server role)
{{if eq .InterfaceRole "server"}}script-security 2
up /etc/openvpn/scripts/{{.InterfaceName}}-nat-up.sh
down /etc/openvpn/scripts/{{.InterfaceName}}-nat-down.sh
{{end}}
{{if .ClientConnectScript}}client-connect {{.ClientConnectScript}}{{end}}
{{if .ClientDisconnectScript}}client-disconnect {{.ClientDisconnectScript}}{{end}}

# CRL
{{if .CRLPath}}crl-verify {{.CRLPath}}{{end}}
`

// OpenVPN Client Config Template
const clientConfigTemplate = `# OpenVPN Client Configuration
# Generated by Privycs Agent
# Client: {{.ClientName}}

client
dev tun
proto {{.Protocol}}
remote {{.ServerAddress}} {{.ServerPort}}
resolv-retry infinite
nobind
persist-key
persist-tun

# Security
cipher {{.Cipher}}
auth {{.AuthDigest}}
{{if .TLSVersionMin}}tls-version-min {{.TLSVersionMin}}{{end}}

# Authentication
remote-cert-tls server
{{if .TLSAuth}}key-direction 1{{end}}

# Logging
verb 3

# NAT Traversal and reconnect
explicit-exit-notify

{{if .EmbedCerts}}
# Embedded Certificates
<ca>
{{.CACert}}
</ca>

<cert>
{{.ClientCert}}
</cert>

<key>
{{.ClientKey}}
</key>

{{if .TLSAuth}}<tls-auth>
{{.TLSAuth}}
</tls-auth>{{end}}
{{else}}
# Certificate Files
ca ca.crt
cert {{.ClientName}}.crt
key {{.ClientName}}.key
{{if .TLSAuth}}tls-auth ta.key 1{{end}}
{{end}}
`

// BasicServerConfig holds basic server configuration
type BasicServerConfig struct {
	InterfaceName string
	Port          int
	Protocol      string
	DeviceType    string
	Topology      string
}

// NetworkServerConfig holds network configuration
type NetworkServerConfig struct {
	ServerNetwork     string // Deprecated: Use GatewayIP instead
	ServerNetworkIPv6 string // Raw DB value (e.g. "fd47:42:42::ffff:ffff:ffff:ffff/64")

	GatewayIP string // IPv4 gateway from CIDR (e.g. 10.100.150.254)
	Netmask   string // IPv4 netmask (e.g. 255.255.255.0)
	PoolStart string // IPv4 client pool start
	PoolEnd   string // IPv4 client pool end

	// IPv6 analogues — derived from ServerNetworkIPv6 at template-generation
	// time. Symmetric to the IPv4 Gateway/Pool split so any Privycs-convention
	// input (gateway-IP form, network form, or WG-style max-host form) can be
	// used as the server address. Emitted as ifconfig-ipv6 + ifconfig-ipv6-pool
	// instead of the `server-ipv6` shortcut, which otherwise picks its own
	// pool layout and ignores the stored host portion.
	GatewayIPv6       string // Server's IPv6 endpoint (e.g. fd47:42:42::ffff:ffff:ffff:ffff)
	GatewayIPv6Prefix int    // Prefix length (e.g. 64)
	PeerIPv6          string // Point-to-point peer for ifconfig-ipv6 (must exist in /64, distinct from server)
	PoolStartIPv6     string // First client address (e.g. fd47:42:42::1)
	PoolPrefixIPv6    int    // Pool allocation prefix (same as GatewayIPv6Prefix)

	PushRoutes []string
	PushDNS    []string
	CRLPath    string
}

// PKIServerConfig holds PKI configuration
type PKIServerConfig struct {
	CAPath                  string
	ServerCertPath          string
	ServerKeyPath           string
	DHParamsPath            string
	TLSAuthKeyPath          string
	TLSCryptKeyPath         string
	TLSCryptV2ServerKeyPath string
}

// SecurityServerConfig holds security configuration
type SecurityServerConfig struct {
	Cipher        string
	AuthDigest    string
	TLSVersionMin string
}

// ConnectionServerConfig holds connection configuration
type ConnectionServerConfig struct {
	KeepaliveInterval int
	KeepaliveTimeout  int
	MaxClients        int
	DuplicateCN       bool
	TunMTU            int // Configurable tunnel MTU (0 = use OpenVPN default)
	// ClientToClient lets clients reach each other through the server. The
	// routing role always has it; other roles only when the operator asks.
	ClientToClient bool
	// CompressDirective is the rendered compression line ("" = none).
	CompressDirective string
}

// LoggingServerConfig holds logging configuration
type LoggingServerConfig struct {
	LogFile        string
	StatusFile     string
	StatusInterval int
	LogVerbosity   int
}

// ManagementServerConfig holds management configuration
type ManagementServerConfig struct {
	ManagementPort         int
	ManagementPassword     string
	CCDDir                 string
	ClientConnectScript    string
	ClientDisconnectScript string
}

// RoleModeServerConfig holds role and mode classification
type RoleModeServerConfig struct {
	InterfaceRole string // 'server', 'routing', 'overlay'
	InterfaceMode string // 'server', 'client', 'hybrid'
}

// ServerConfigData holds data for server config generation
type ServerConfigData struct {
	BasicServerConfig
	NetworkServerConfig
	PKIServerConfig
	SecurityServerConfig
	ConnectionServerConfig
	LoggingServerConfig
	ManagementServerConfig
	RoleModeServerConfig
}

// ClientConfigData holds data for client config generation
type ClientConfigData struct {
	ClientName    string
	Protocol      string
	ServerAddress string
	ServerPort    int
	Cipher        string
	AuthDigest    string
	TLSVersionMin string
	EmbedCerts    bool
	CACert        string
	ClientCert    string
	ClientKey     string
	TLSAuth       string
}

// GenerateServerConfig generates OpenVPN server configuration
func GenerateServerConfig(data ServerConfigData) (string, error) {
	// containsColon lets the template distinguish IPv6 routes (which contain
	// ':' by definition) from IPv4 routes so each is emitted with the right
	// directive: "push route-ipv6 ..." vs "push route ...". Same push_routes
	// field accepts either, mixed lists work.
	funcMap := template.FuncMap{
		"containsColon": func(s string) bool { return strings.Contains(s, ":") },
	}
	tmpl, err := template.New("server").Funcs(funcMap).Parse(serverConfigTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %v", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %v", err)
	}

	return buf.String(), nil
}

// GenerateClientConfig generates OpenVPN client configuration
func GenerateClientConfig(data ClientConfigData) (string, error) {
	tmpl, err := template.New("client").Parse(clientConfigTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %v", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %v", err)
	}

	return buf.String(), nil
}

// GenerateCCDConfig generates client-specific config (CCD)
func GenerateCCDConfig(assignedIP string, pushRoutes []string, iroutes []string) string {
	var buf strings.Builder

	// ifconfig-push for static IP assignment
	if assignedIP != "" {
		buf.WriteString(fmt.Sprintf("ifconfig-push %s 255.255.255.0\n", assignedIP))
	}

	// Push routes to client
	for _, route := range pushRoutes {
		if route != "" {
			buf.WriteString(fmt.Sprintf("push \"route %s\"\n", route))
		}
	}

	// Internal routes accessible via this client
	for _, iroute := range iroutes {
		if iroute != "" {
			buf.WriteString(fmt.Sprintf("iroute %s\n", iroute))
		}
	}

	return buf.String()
}

// getServerConfigDefaults returns default server configuration values
func getServerConfigDefaults() ServerConfigData {
	return ServerConfigData{
		BasicServerConfig: BasicServerConfig{
			Port: 1194,
			// SERVER side: udp6 enables dual-stack (IPv4 + IPv6) listening on
			// Linux — IPV6_V6ONLY=0 lets v4 connect via v4-mapped-v6. Do NOT
			// confuse this with the CLIENT-side proto: the client .ovpn uses
			// proto udp (Happy Eyeballs, with v4 fallback) — that's a separate
			// field on ClientConfigData and populated independently.
			Protocol:   "udp6",
			DeviceType: "tun",
			Topology:   "subnet",
		},
		SecurityServerConfig: SecurityServerConfig{
			Cipher:        "AES-256-GCM",
			AuthDigest:    "SHA256",
			TLSVersionMin: "1.2",
		},
		ConnectionServerConfig: ConnectionServerConfig{
			KeepaliveInterval: 10,
			KeepaliveTimeout:  120,
			MaxClients:        100,
			DuplicateCN:       false,
		},
		LoggingServerConfig: LoggingServerConfig{
			LogVerbosity:   3,
			StatusInterval: 10,
		},
	}
}

// parseBasicServerConfig extracts basic server configuration from args
func parseBasicServerConfig(args map[string]interface{}, data *ServerConfigData) {
	if name, ok := args["interface_name"].(string); ok {
		data.InterfaceName = name
	}
	if port, ok := args["listen_port"].(float64); ok {
		data.Port = int(port)
	}
	if proto, ok := args["protocol"].(string); ok {
		data.Protocol = proto
	}
	if dev, ok := args["device_type"].(string); ok {
		data.DeviceType = dev
	}
	if topo, ok := args["topology"].(string); ok {
		data.Topology = topo
	}
}

// parseNetworkConfig extracts network configuration from args
func parseNetworkConfig(args map[string]interface{}, data *ServerConfigData) {
	if sn, ok := args["server_network"].(string); ok {
		logger.Info("[CONFIG] Parsing server_network: '%s'", sn)
		gatewayIP, netmask, poolStart, poolEnd := parseGatewayIPConfig(sn)
		logger.Info("[CONFIG] Parsed values: gatewayIP=%s, netmask=%s, poolStart=%s, poolEnd=%s", gatewayIP, netmask, poolStart, poolEnd)
		if gatewayIP != "" {
			data.GatewayIP, data.Netmask, data.PoolStart, data.PoolEnd = gatewayIP, netmask, poolStart, poolEnd
			logger.Info("[CONFIG] Using ifconfig mode with gateway IP: %s", gatewayIP)
		} else {
			data.ServerNetwork = cidrToNetmask(sn)
			logger.Info("[CONFIG] Using server directive with network: %s", data.ServerNetwork)
		}
	} else {
		logger.Warning("[CONFIG] No server_network found in args")
	}
	if sn6, ok := args["server_network_ipv6"].(string); ok && sn6 != "" {
		data.ServerNetworkIPv6 = sn6
		// Derive ifconfig-ipv6 + ifconfig-ipv6-pool from the stored CIDR so
		// the server address can be ANY host in the /prefix — symmetric to
		// how IPv4 splits into `ifconfig <srv> <mask>` + `ifconfig-pool ...`.
		// Without this we'd fall back to the `server-ipv6` shortcut which
		// forces its own pool-offset layout (4th-hextet-shift).
		if gw, prefix, peer, poolStart, ok := parseIPv6Network(sn6); ok {
			data.GatewayIPv6 = gw
			data.GatewayIPv6Prefix = prefix
			data.PeerIPv6 = peer
			data.PoolStartIPv6 = poolStart
			data.PoolPrefixIPv6 = prefix
			logger.Info("[CONFIG] IPv6 ifconfig mode: server=%s/%d peer=%s pool-start=%s", gw, prefix, peer, poolStart)
		} else {
			logger.Warning("[CONFIG] Could not parse server_network_ipv6=%q into ifconfig-ipv6 form; skipping IPv6", sn6)
		}
	}
	// Handle push_routes - can be string (comma-separated) or array
	if routes, ok := args["push_routes"].(string); ok && routes != "" {
		data.PushRoutes = strings.Split(routes, ",")
		for i := range data.PushRoutes {
			data.PushRoutes[i] = strings.TrimSpace(data.PushRoutes[i])
		}
	} else if routesArr, ok := args["push_routes"].([]interface{}); ok && len(routesArr) > 0 {
		for _, r := range routesArr {
			if routeStr, ok := r.(string); ok && routeStr != "" {
				data.PushRoutes = append(data.PushRoutes, strings.TrimSpace(routeStr))
			}
		}
	} else if routesStrArr, ok := args["push_routes"].([]string); ok && len(routesStrArr) > 0 {
		for _, r := range routesStrArr {
			if r != "" {
				data.PushRoutes = append(data.PushRoutes, strings.TrimSpace(r))
			}
		}
	}
	// Handle push_dns - can be string (comma-separated) or array
	if dns, ok := args["push_dns"].(string); ok && dns != "" {
		data.PushDNS = strings.Split(dns, ",")
		for i := range data.PushDNS {
			data.PushDNS[i] = strings.TrimSpace(data.PushDNS[i])
		}
	} else if dnsArr, ok := args["push_dns"].([]interface{}); ok && len(dnsArr) > 0 {
		// Handle array format (from JSON)
		for _, d := range dnsArr {
			if dnsStr, ok := d.(string); ok && dnsStr != "" {
				data.PushDNS = append(data.PushDNS, strings.TrimSpace(dnsStr))
			}
		}
	} else if dnsStrArr, ok := args["push_dns"].([]string); ok && len(dnsStrArr) > 0 {
		// Handle []string format directly
		for _, d := range dnsStrArr {
			if d != "" {
				data.PushDNS = append(data.PushDNS, strings.TrimSpace(d))
			}
		}
	}
	data.PushRoutes = normalizeOpenVPNPushRoutes(data.PushRoutes, data.PushDNS)
}

// normalizeOpenVPNPushRoutes prepares the user's push routes for the server
// template:
//   - the DNS pin routes the template writes itself ("<dns> 255.255.255.255
//     vpn_gateway", "<dns6>/128 vpn_gateway") are dropped: the config sync used
//     to store them as user routes, and every save wrote them once more
//     (3x on a production interface);
//   - duplicates are dropped;
//   - IPv4 CIDR ("192.168.1.0/24") becomes "network netmask", the form the
//     OpenVPN "route" option takes. IPv6 stays CIDR (route-ipv6).
func normalizeOpenVPNPushRoutes(routes, dns []string) []string {
	pins := make(map[string]bool, 2*len(dns))
	for _, d := range dns {
		if strings.Contains(d, ":") {
			pins[d+"/128 vpn_gateway"] = true
		} else {
			pins[d+" 255.255.255.255 vpn_gateway"] = true
		}
	}
	seen := make(map[string]bool, len(routes))
	out := make([]string, 0, len(routes))
	for _, r := range routes {
		r = strings.Join(strings.Fields(r), " ")
		if r == "" || pins[r] {
			continue
		}
		if !strings.Contains(r, ":") && !strings.Contains(r, " ") && strings.Contains(r, "/") {
			r = cidrToNetmask(r)
		}
		if seen[r] {
			continue
		}
		seen[r] = true
		out = append(out, r)
	}
	return out
}

// parsePKIConfig extracts PKI paths from args
func parsePKIConfig(args map[string]interface{}, data *ServerConfigData) {
	if ca, ok := args["ca_path"].(string); ok {
		data.CAPath = ca
	}
	if cert, ok := args["server_cert_path"].(string); ok {
		data.ServerCertPath = cert
	}
	if key, ok := args["server_key_path"].(string); ok {
		data.ServerKeyPath = key
	}
	if dh, ok := args["dh_params_path"].(string); ok {
		data.DHParamsPath = dh
	}
	// TLS protection mode is mutually exclusive: tls-auth, tls-crypt, and
	// tls-crypt-v2 each emit their own directive and only one may be active.
	// The active mode is selected by tls_mode (defaults to tls-crypt when the
	// gateway sends a tls_crypt_key but no explicit mode, preserving v1
	// behaviour). Only the active mode's path is set so the template emits a
	// single directive.
	tlsMode, _ := args["tls_mode"].(string)
	taPath, _ := args["tls_auth_key_path"].(string)
	tcPath, _ := args["tls_crypt_key_path"].(string)
	tcv2Path, _ := args["tls_crypt_v2_server_key_path"].(string)

	switch tlsMode {
	case "none":
		// No TLS-protection directive emitted.
	case "tls-auth":
		data.TLSAuthKeyPath = taPath
	case "tls-crypt":
		// TLS-Crypt v1 uses a static key of the same format as tls-auth
		// ("openvpn --genkey secret"). No separate key is ever provisioned,
		// so the interface's ta.key is used. Before, the path stayed empty
		// and the server ran without any control-channel protection.
		if tcPath == "" {
			tcPath = taPath
		}
		data.TLSCryptKeyPath = tcPath
	case "tls-crypt-v2":
		data.TLSCryptV2ServerKeyPath = tcv2Path
	default:
		// Backward-compatible: no explicit mode. Honour whichever key path the
		// gateway supplied (legacy v1 behaviour where the mode was implicit).
		if taPath != "" {
			data.TLSAuthKeyPath = taPath
		}
		if tcPath != "" {
			data.TLSCryptKeyPath = tcPath
		}
		if tcv2Path != "" {
			data.TLSCryptV2ServerKeyPath = tcv2Path
		}
	}
}

// parseSecurityConfig extracts security settings from args
func parseSecurityConfig(args map[string]interface{}, data *ServerConfigData) {
	if cipher, ok := args["cipher"].(string); ok {
		data.Cipher = cipher
	}
	if auth, ok := args["auth_digest"].(string); ok {
		data.AuthDigest = auth
	}
	if tlsmin, ok := args["tls_version_min"].(string); ok {
		data.TLSVersionMin = tlsmin
	}
}

// parseConnectionConfig extracts connection settings from args
func parseConnectionConfig(args map[string]interface{}, data *ServerConfigData) {
	if ka, ok := args["keepalive_interval"].(float64); ok {
		data.KeepaliveInterval = int(ka)
	}
	if kat, ok := args["keepalive_timeout"].(float64); ok {
		data.KeepaliveTimeout = int(kat)
	}
	if max, ok := args["max_clients"].(float64); ok {
		data.MaxClients = int(max)
	}
	if c2c, ok := args["client_to_client"].(bool); ok {
		data.ClientToClient = c2c
	}
	if comp, ok := args["compress"].(string); ok {
		data.CompressDirective = openvpnCompressDirective(comp)
	}
	if dup, ok := args["duplicate_cn"].(bool); ok {
		data.DuplicateCN = dup
	}
	if mtu, ok := args["tun_mtu"].(float64); ok && int(mtu) > 0 {
		data.TunMTU = int(mtu)
	}
}

// parseLoggingConfig extracts logging settings from args
func parseLoggingConfig(args map[string]interface{}, data *ServerConfigData) {
	if log, ok := args["log_file"].(string); ok {
		data.LogFile = log
	}
	if status, ok := args["status_file"].(string); ok {
		data.StatusFile = status
	}
	if si, ok := args["status_interval"].(float64); ok {
		data.StatusInterval = int(si)
	}
	if verb, ok := args["log_verbosity"].(float64); ok {
		data.LogVerbosity = int(verb)
	}
}

// parseScriptsConfig extracts management and scripts settings from args
func parseScriptsConfig(args map[string]interface{}, data *ServerConfigData) {
	if mgmt, ok := args["management_port"].(float64); ok {
		data.ManagementPort = int(mgmt)
	} else {
		// Auto-assign management port: 6000 + OpenVPN port (e.g., 1194 → 7194)
		data.ManagementPort = 6000 + data.Port
	}
	if pass, ok := args["management_password"].(string); ok {
		data.ManagementPassword = pass
	}
	if ccd, ok := args["ccd_dir"].(string); ok {
		data.CCDDir = ccd
	}
	if connect, ok := args["client_connect_script"].(string); ok {
		data.ClientConnectScript = connect
	}
	if disconnect, ok := args["client_disconnect_script"].(string); ok {
		data.ClientDisconnectScript = disconnect
	}
	if crl, ok := args["crl_path"].(string); ok {
		data.CRLPath = crl
	}
}

// parseRoleModeConfig extracts role and mode classification from args
func parseRoleModeConfig(args map[string]interface{}, data *ServerConfigData) {
	if role, ok := args["interface_role"].(string); ok {
		data.InterfaceRole = role
	}
	if mode, ok := args["interface_mode"].(string); ok {
		data.InterfaceMode = mode
	}
}

// ParseServerConfigFromArgs converts WebSocket args to ServerConfigData
func ParseServerConfigFromArgs(args map[string]interface{}) ServerConfigData {
	data := getServerConfigDefaults()
	parseBasicServerConfig(args, &data)
	parseNetworkConfig(args, &data)
	parsePKIConfig(args, &data)
	parseSecurityConfig(args, &data)
	parseConnectionConfig(args, &data)
	parseLoggingConfig(args, &data)
	parseScriptsConfig(args, &data)
	parseRoleModeConfig(args, &data)
	return data
}

// openvpnCompressDirective renders the server-side compression line for the
// value the console stores. The client .ovpn already carried it while the
// server config had none, so client and server disagreed.
func openvpnCompressDirective(v string) string {
	switch strings.TrimSpace(v) {
	case "lz4", "lz4-v2", "stub", "stub-v2":
		return "compress " + strings.TrimSpace(v)
	case "lzo", "comp-lzo":
		return "comp-lzo yes"
	default:
		return ""
	}
}

package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/version"
)

// enrollmentRequest matches gateway ConnectEnrollmentRequest
type enrollmentRequest struct {
	Token    string `json:"token"`
	Hostname string `json:"hostname"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Version  string `json:"version"`
}

// enrollmentResponse matches gateway ConnectEnrollmentResponse
type enrollmentResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
	PeerID  int    `json:"peer_id"`
	AgentID string `json:"agent_id"`
	Config  struct {
		Interface struct {
			PrivateKey string `json:"private_key"`
			Address    string `json:"address"`
			DNS        string `json:"dns"`
			MTU        int    `json:"mtu,omitempty"`
		} `json:"interface"`
		Peer struct {
			PublicKey           string `json:"public_key"`
			PresharedKey        string `json:"preshared_key,omitempty"`
			Endpoint            string `json:"endpoint"`
			AllowedIPs          string `json:"allowed_ips"`
			PersistentKeepalive int    `json:"persistent_keepalive"`
		} `json:"peer"`
	} `json:"config"`
	NATTraversal *NATTraversalInfo `json:"nat_traversal,omitempty"`
	JWTToken     string            `json:"connect_token"`
	Router       *RouterConfig     `json:"router,omitempty"`
}

// RunEnroll performs the enrollment process
func RunEnroll(gatewayURL, token string, log *Logger) error {
	// Normalize gateway URL
	gatewayURL = strings.TrimRight(gatewayURL, "/")
	if !strings.HasPrefix(gatewayURL, "http") {
		gatewayURL = "https://" + gatewayURL
	}

	// Gather client info
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}

	log.Info("Enrolling with gateway %s", gatewayURL)
	log.Info("Client: %s (%s/%s)", hostname, runtime.GOOS, runtime.GOARCH)

	// Build enrollment request
	reqBody := enrollmentRequest{
		Token:    token,
		Hostname: hostname,
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
		Version:  version.GetVersionString(),
	}

	bodyJSON, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	// Call enrollment API
	client := &http.Client{
		Timeout: enrollTimeout,
		Transport: &http.Transport{
			// #nosec G402 -- insecureTLS is false by default; verification is skipped only when the user passes the explicit --insecure/-k flag (curl-style opt-out for self-signed gateways)
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureTLS},
		},
	}

	enrollURL := gatewayURL + "/api/v1/connect/enroll"
	req, err := http.NewRequest("POST", enrollURL, bytes.NewReader(bodyJSON))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("enrollment request failed: %w", err)
	}
	defer resp.Body.Close()

	var result enrollmentResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if resp.StatusCode != http.StatusCreated || !result.Success {
		errMsg := result.Error
		if errMsg == "" {
			errMsg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return fmt.Errorf("enrollment failed: %s", errMsg)
	}

	log.Info("Enrollment successful: peer_id=%d agent=%s", result.PeerID, result.AgentID)
	log.Info("Assigned IP: %s", result.Config.Interface.Address)
	log.Info("Server endpoint: %s", result.Config.Peer.Endpoint)

	// Save enrollment state
	state := &ConnectState{
		GatewayURL: gatewayURL,
		AgentID:    result.AgentID,
		PeerID:     result.PeerID,
		JWTToken:   result.JWTToken,
		InterfName: "privycs0",
		EnrolledAt: time.Now(),
	}
	if err := SaveState(state); err != nil {
		return fmt.Errorf("failed to save state: %w", err)
	}

	// Save WireGuard config
	enrolledCfg := &EnrolledConfig{}
	enrolledCfg.Interface.PrivateKey = result.Config.Interface.PrivateKey
	enrolledCfg.Interface.Address = result.Config.Interface.Address
	enrolledCfg.Interface.DNS = result.Config.Interface.DNS
	enrolledCfg.Interface.MTU = result.Config.Interface.MTU
	enrolledCfg.Peer.PublicKey = result.Config.Peer.PublicKey
	enrolledCfg.Peer.PresharedKey = result.Config.Peer.PresharedKey
	enrolledCfg.Peer.Endpoint = result.Config.Peer.Endpoint
	enrolledCfg.Peer.AllowedIPs = result.Config.Peer.AllowedIPs
	enrolledCfg.Peer.PersistentKeepalive = result.Config.Peer.PersistentKeepalive
	enrolledCfg.NATTraversal = result.NATTraversal
	enrolledCfg.Router = result.Router
	if enrolledCfg.Router != nil && enrolledCfg.Router.Enabled {
		log.Info("Router mode: advertising %s (NAT=%v)", enrolledCfg.Router.AdvertisedRoutes, enrolledCfg.Router.NAT)
	}
	if err := SaveEnrolledConfig(enrolledCfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Generate WireGuard .conf file
	confPath := statePath("privycs0.conf")
	if err := WriteWireGuardConf(enrolledCfg, confPath); err != nil {
		return fmt.Errorf("failed to write WireGuard config: %w", err)
	}

	log.Info("Configuration saved to %s", stateDir())
	log.Info("")
	log.Info("To connect, run: privycs-connect up")
	log.Info("To check status: privycs-connect status")

	return nil
}

// WriteWireGuardConf writes a standard WireGuard .conf file
// For full-tunnel configs (AllowedIPs contains 0.0.0.0/0), it detects local
// private network routes and adds PostUp/PreDown commands to preserve them.
// This prevents the VPN from breaking connectivity to internal networks.
func WriteWireGuardConf(cfg *EnrolledConfig, path string) error {
	var b strings.Builder

	routerMode := cfg.Router != nil && cfg.Router.Enabled

	b.WriteString("[Interface]\n")
	b.WriteString(fmt.Sprintf("PrivateKey = %s\n", cfg.Interface.PrivateKey))
	b.WriteString(fmt.Sprintf("Address = %s\n", cfg.Interface.Address))
	if cfg.Interface.DNS != "" {
		b.WriteString(fmt.Sprintf("DNS = %s\n", cfg.Interface.DNS))
	}
	if cfg.Interface.MTU > 0 {
		b.WriteString(fmt.Sprintf("MTU = %d\n", cfg.Interface.MTU))
	}

	// Router mode: let wg-quick install NO routes. A router forwards for a
	// downstream LAN, so wg-quick's default-route/fwmark machinery (especially
	// for a 0.0.0.0/0 peer) would hijack the LAN and the box's own traffic into
	// the tunnel. The specific return route(s) into the tunnel are added by the
	// router-forwarding step after the interface is up.
	if routerMode {
		b.WriteString("Table = off\n")
	}

	// For full tunnel: preserve local private network routes.
	// Skipped in router mode -- Table=off means wg-quick installs no routes to
	// preserve, and the router must not full-tunnel.
	if !routerMode && isFullTunnel(cfg.Peer.AllowedIPs) {
		postUp, preDown := generateRoutePreservation(cfg.Peer.Endpoint)
		for _, cmd := range postUp {
			b.WriteString(fmt.Sprintf("PostUp = %s\n", cmd))
		}
		for _, cmd := range preDown {
			b.WriteString(fmt.Sprintf("PreDown = %s\n", cmd))
		}
	}

	b.WriteString("\n")

	b.WriteString("[Peer]\n")
	b.WriteString(fmt.Sprintf("PublicKey = %s\n", cfg.Peer.PublicKey))
	if cfg.Peer.PresharedKey != "" {
		b.WriteString(fmt.Sprintf("PresharedKey = %s\n", cfg.Peer.PresharedKey))
	}
	b.WriteString(fmt.Sprintf("Endpoint = %s\n", cfg.Peer.Endpoint))
	b.WriteString(fmt.Sprintf("AllowedIPs = %s\n", cfg.Peer.AllowedIPs))
	if cfg.Peer.PersistentKeepalive > 0 {
		b.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", cfg.Peer.PersistentKeepalive))
	}

	return os.WriteFile(path, []byte(b.String()), 0600)
}

// isFullTunnel checks if AllowedIPs routes all traffic through the VPN
func isFullTunnel(allowedIPs string) bool {
	return strings.Contains(allowedIPs, "0.0.0.0/0") || strings.Contains(allowedIPs, "::/0")
}

// generateRoutePreservation creates PostUp/PreDown commands to keep the client's
// existing local/private network routes working when the full VPN tunnel activates.
//
// How wg-quick full tunnel works on Linux:
//   - Creates routing table 51820 with "default dev privycs0"
//   - ip rule: not fwmark 51820 → table 51820 (VPN catches all unmarked traffic)
//   - ip rule: table main suppress_prefixlength 0 (preserves main table routes
//     with prefix > 0, but suppresses the default route which has prefix = 0)
//
// This means routes already in the main table like "10.100.11.0/24 dev eth0"
// survive automatically (prefix 24 > 0). BUT any network the client reaches ONLY
// via the default route (e.g. 10.100.10.0/24 via default gw) will now be routed
// through the VPN tunnel instead, because the default route is suppressed.
//
// Fix: Detect the client's existing private network routes and add them explicitly
// to the main table. Only add routes that are reachable via a gateway (not directly
// connected, since kernel routes for directly connected networks survive on their own).
// Also add the broader subnet of the client's directly connected network to cover
// sibling subnets reachable via the same gateway.
func generateRoutePreservation(serverEndpoint string) (postUp, preDown []string) {
	routes, err := DetectLocalRoutes()
	if err != nil || len(routes) == 0 {
		return nil, nil
	}

	defaultGW, defaultDev := GetDefaultGateway(routes)
	if defaultGW == "" || defaultDev == "" {
		return nil, nil
	}

	// CRITICAL: Add host route for the WireGuard endpoint IP via default gateway.
	// Split-tunnel AllowedIPs (e.g. 64.0.0.0/2) cover the endpoint IP but wg-quick
	// only adds fwmark protection for literal 0.0.0.0/0, not for split routes that
	// happen to cover the endpoint. Without this, a routing loop occurs where
	// WireGuard packets destined for the endpoint get routed back into the tunnel.
	endpointIP := resolveEndpointIP(serverEndpoint)
	if endpointIP != "" {
		postUp = append(postUp, fmt.Sprintf("ip route add %s/32 via %s dev %s || true", endpointIP, defaultGW, defaultDev))
		preDown = append(preDown, fmt.Sprintf("ip route del %s/32 via %s dev %s || true", endpointIP, defaultGW, defaultDev))
	}

	// Collect existing private routes (non-default)
	privateRoutes := GetPrivateRoutes(routes)

	// Track which CIDRs we've already added to avoid duplicates
	added := make(map[string]bool)

	for _, r := range privateRoutes {
		if added[r.Network] {
			continue
		}

		dev := r.Device
		if dev == "" {
			dev = defaultDev
		}

		if r.Gateway != "" {
			// Route via gateway - add as explicit route
			postUp = append(postUp, fmt.Sprintf("ip route add %s via %s dev %s metric 50 || true", r.Network, r.Gateway, dev))
			preDown = append(preDown, fmt.Sprintf("ip route del %s via %s dev %s metric 50 || true", r.Network, r.Gateway, dev))
			added[r.Network] = true
		}
		// Directly connected routes (no gateway) are kernel routes - they survive
		// suppress_prefixlength 0 automatically since they have prefix > 0
	}

	// For the client's own directly connected network (e.g. 10.100.11.0/24),
	// also add the parent /16 via the default gateway so sibling subnets
	// (e.g. 10.100.10.0/24, 10.100.12.0/24) reachable via the same gateway work too.
	// This covers the common case where the client is on 10.100.11.0/24 and needs
	// to reach 10.100.10.0/24 via the gateway at 10.100.11.1.
	for _, r := range privateRoutes {
		if r.Gateway == "" && r.Device != "" {
			// This is a directly connected network, add parent /16 via default gw
			parentNet := toParent16(r.Network)
			if parentNet != "" && !added[parentNet] {
				postUp = append(postUp, fmt.Sprintf("ip route add %s via %s dev %s metric 100 || true", parentNet, defaultGW, r.Device))
				preDown = append(preDown, fmt.Sprintf("ip route del %s via %s dev %s metric 100 || true", parentNet, defaultGW, r.Device))
				added[parentNet] = true
			}
		}
	}

	return postUp, preDown
}

// resolveEndpointIP extracts or resolves the IP from a WireGuard endpoint string
// (e.g. "vpn1.example.com:51823" -> "203.0.113.7")
func resolveEndpointIP(endpoint string) string {
	host := endpoint
	if idx := strings.LastIndex(host, ":"); idx != -1 {
		host = host[:idx]
	}
	// Check if already an IP
	if ip := net.ParseIP(host); ip != nil {
		return ip.String()
	}
	// Resolve hostname to IP
	ips, err := net.LookupHost(host)
	if err != nil || len(ips) == 0 {
		return ""
	}
	// Prefer IPv4
	for _, ip := range ips {
		if net.ParseIP(ip) != nil && !strings.Contains(ip, ":") {
			return ip
		}
	}
	return ips[0]
}

// toParent16 converts a CIDR like "10.100.11.0/24" to its parent /16 "10.100.0.0/16"
// Returns "" if the network is already /16 or broader, or if parsing fails.
func toParent16(cidr string) string {
	parts := strings.Split(cidr, "/")
	if len(parts) != 2 {
		return ""
	}
	prefix := 0
	_, _ = fmt.Sscan(parts[1], &prefix)
	if prefix <= 16 {
		return "" // Already /16 or broader, no need for parent
	}
	octets := strings.Split(parts[0], ".")
	if len(octets) != 4 {
		return ""
	}
	// Zero out the 3rd and 4th octets for /16
	return fmt.Sprintf("%s.%s.0.0/16", octets[0], octets[1])
}

// extractEndpointIP extracts the IP from an endpoint string (IP:port or [IPv6]:port).
// If the endpoint is a hostname, it resolves it to an IP address because
// ip route add requires a numeric IP, not a hostname.
func extractEndpointIP(endpoint string) string {
	if endpoint == "" {
		return ""
	}
	// IPv6: [::1]:51820
	if strings.HasPrefix(endpoint, "[") {
		idx := strings.Index(endpoint, "]")
		if idx > 0 {
			return endpoint[1:idx]
		}
	}
	// IPv4: 1.2.3.4:51820 or hostname:51820
	host := endpoint
	if idx := strings.LastIndex(endpoint, ":"); idx > 0 {
		host = endpoint[:idx]
	}
	// If already an IP, return as-is
	if net.ParseIP(host) != nil {
		return host
	}
	// Resolve hostname to IP for use in ip route commands
	ips, err := net.LookupHost(host)
	if err == nil && len(ips) > 0 {
		return ips[0]
	}
	return host
}

package main

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// validClientName validates that a client/interface name is safe for file paths.
// Prevents path traversal via "../" in names.
var validClientNameRegex = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._@-]*$`)

// safeOpenVPNDirective validates that a string only contains safe characters
// for OpenVPN config directives. Prevents injection of arbitrary directives
// via crafted push values (e.g. newlines, quotes).
var safeOpenVPNDirective = regexp.MustCompile(`^[a-zA-Z0-9 ._:/-]+$`)

// validateIPAddress checks that a string is a valid IPv4 or IPv6 address.
// Returns error if the string contains newlines, quotes, or is not a valid IP.
func validateIPAddress(ip string) error {
	if strings.ContainsAny(ip, "\n\r\"'\\") {
		return fmt.Errorf("IP address contains unsafe characters: %q", ip)
	}
	if net.ParseIP(ip) == nil {
		return fmt.Errorf("invalid IP address: %q", ip)
	}
	return nil
}

// validateCIDROrRoute checks that a string is a valid CIDR (e.g. "10.0.0.0/8")
// or a simple route in OpenVPN format. Prevents config injection via crafted routes.
func validateCIDROrRoute(route string) error {
	if strings.ContainsAny(route, "\n\r\"'\\") {
		return fmt.Errorf("route contains unsafe characters: %q", route)
	}
	// Try CIDR first
	if strings.Contains(route, "/") {
		_, _, err := net.ParseCIDR(route)
		if err != nil {
			return fmt.Errorf("invalid CIDR route: %q: %w", route, err)
		}
		return nil
	}
	// IPv6 with colon
	if strings.Contains(route, ":") {
		if net.ParseIP(route) == nil {
			return fmt.Errorf("invalid IPv6 route: %q", route)
		}
		return nil
	}
	// Plain IP (e.g. "10.0.0.0 255.0.0.0" OpenVPN format)
	parts := strings.Fields(route)
	for _, p := range parts {
		if net.ParseIP(p) == nil {
			return fmt.Errorf("invalid route component: %q in %q", p, route)
		}
	}
	return nil
}

func validateClientName(name string) error {
	if name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if len(name) > 64 {
		return fmt.Errorf("name too long (max 64 chars)")
	}
	if !validClientNameRegex.MatchString(name) {
		return fmt.Errorf("name contains invalid characters: %q", name)
	}
	if strings.Contains(name, "..") {
		return fmt.Errorf("name contains path traversal: %q", name)
	}
	return nil
}

// ============================================================================
// OPENVPN CLIENT COMMAND HANDLERS - PHASE 4.2
// ============================================================================
//
// This file implements OpenVPN client management commands for the Agent.
// These commands handle certificate generation, CCD file management,
// revocation, and client disconnection.
//
// Architecture Compliance:
// - NO database access (Agent only does system operations)
// - Returns certificate data to Gateway for DB storage
// - All openssl commands with sudo for proper permissions
// - CCD files owned by privycs user

// cidrToOpenVPNRoute converts CIDR notation (e.g., "10.0.0.0/8") to OpenVPN route format
// (e.g., "10.0.0.0 255.0.0.0"). Returns the original string if parsing fails.
func cidrToOpenVPNRoute(cidr string) string {
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		// If not CIDR format, return as-is (might already be in correct format)
		return cidr
	}
	// Convert the mask to dotted-decimal format
	mask := net.IP(ipNet.Mask).String()
	return fmt.Sprintf("%s %s", ipNet.IP.String(), mask)
}

// routePrefixLength returns the prefix length of a route expressed in either
// CIDR form ("10.0.0.0/8") or OpenVPN dotted-netmask form ("10.0.0.0 255.0.0.0").
// Returns -1 when the route cannot be parsed into one of those forms. IPv6
// prefixes are returned directly; IPv4 covers both CIDR and netmask inputs.
func routePrefixLength(route string) int {
	route = strings.TrimSpace(route)
	if route == "" {
		return -1
	}
	if strings.Contains(route, "/") {
		if _, ipNet, err := net.ParseCIDR(route); err == nil {
			ones, _ := ipNet.Mask.Size()
			return ones
		}
		return -1
	}
	parts := strings.Fields(route)
	if len(parts) == 2 {
		mask := net.ParseIP(parts[1])
		if mask == nil {
			return -1
		}
		v4 := mask.To4()
		if v4 == nil {
			return -1
		}
		ones, _ := net.IPv4Mask(v4[0], v4[1], v4[2], v4[3]).Size()
		return ones
	}
	return -1
}

// ============================================================================
// TODO-4.2.1: Generate OpenVPN Client Certificate
// ============================================================================

// generateOpenVPNClientCertCommand generates client certificate
func (w *WebSocketAgent) generateOpenVPNClientCertCommand(args map[string]interface{}) *CommandResult {
	clientName, _ := args["client_name"].(string)
	interfaceName, _ := args["interface_name"].(string)

	if clientName == "" || interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "client_name and interface_name are required",
		}
	}

	logger.Info("Generating client certificate: %s for interface %s", clientName, interfaceName)

	// Extract CA information from args
	caID, _ := args["ca_id"].(float64)
	caCert, _ := args["ca_cert"].(string)
	caKey, _ := args["ca_key"].(string)
	daysValid := 365
	if days, ok := args["days_valid"].(float64); ok {
		daysValid = int(days)
	}

	if caCert == "" || caKey == "" {
		return &CommandResult{
			Success: false,
			Error:   "ca_cert and ca_key are required",
		}
	}

	// Create temporary directory for PKI operations
	tmpDir, err := os.MkdirTemp("", "openvpn-pki-*")
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create temp dir: %v", err),
		}
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	// Write CA cert and key to temp files
	caCertPath := filepath.Join(tmpDir, "ca.crt")
	caKeyPath := filepath.Join(tmpDir, "ca.key")
	if err := os.WriteFile(caCertPath, []byte(caCert), 0600); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write CA cert: %v", err),
		}
	}
	if err := os.WriteFile(caKeyPath, []byte(caKey), 0600); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write CA key: %v", err),
		}
	}

	// Generate client key (use WithoutSudo since we're working in temp dir owned by agent)
	clientKeyPath := filepath.Join(tmpDir, "client.key")
	cmd := execCommandWithoutSudo("openssl", "genrsa", "-out", clientKeyPath, "2048")
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate client key: %v", err),
		}
	}

	// Generate CSR (use WithoutSudo for temp dir operations)
	csrPath := filepath.Join(tmpDir, "client.csr")
	cmd = execCommandWithoutSudo("openssl", "req", "-new", "-key", clientKeyPath,
		"-out", csrPath, "-subj", fmt.Sprintf("/CN=%s", clientName))
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate CSR: %v", err),
		}
	}

	// Create extensions file for client certificate
	extFilePath := filepath.Join(tmpDir, "client_ext.cnf")
	extContent := "keyUsage = digitalSignature\nextendedKeyUsage = clientAuth\n"
	if err := os.WriteFile(extFilePath, []byte(extContent), 0600); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write extensions file: %v", err),
		}
	}

	// Sign with CA including key usage extensions (use WithoutSudo for temp dir operations)
	clientCertPath := filepath.Join(tmpDir, "client.crt")
	cmd = execCommandWithoutSudo("openssl", "x509", "-req", "-in", csrPath,
		"-CA", caCertPath, "-CAkey", caKeyPath,
		"-CAcreateserial", "-out", clientCertPath,
		"-days", strconv.Itoa(daysValid),
		"-sha256", "-extfile", extFilePath)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to sign certificate: %v", err),
		}
	}

	// Read generated cert and key
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	certPEM, err := os.ReadFile(clientCertPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read cert: %v", err),
		}
	}

	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	keyPEM, err := os.ReadFile(clientKeyPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read key: %v", err),
		}
	}

	// Parse certificate to extract metadata
	block, _ := pem.Decode(certPEM)
	if block == nil {
		return &CommandResult{
			Success: false,
			Error:   "failed to parse certificate PEM",
		}
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to parse certificate: %v", err),
		}
	}

	// Calculate fingerprint
	fingerprint := sha256.Sum256(cert.Raw)
	fingerprintHex := hex.EncodeToString(fingerprint[:])

	logger.Info("Client certificate generated: %s (Serial: %s)", clientName, cert.SerialNumber.String())

	// Build result for Gateway to store in DB
	result := map[string]interface{}{
		"client_name":     clientName,
		"certificate_pem": string(certPEM),
		"private_key_pem": string(keyPEM),
		"serial_number":   cert.SerialNumber.String(),
		"fingerprint":     fingerprintHex,
		"issued_at":       cert.NotBefore.Unix(),
		"expires_at":      cert.NotAfter.Unix(),
		"ca_id":           int(caID),
	}

	// TLS-Crypt-v2: derive a per-client control-channel key wrapped with the
	// interface's tls-crypt-v2 server key. Only done when the interface is in
	// tls-crypt-v2 mode and the server key was passed by the gateway.
	if tlsMode, _ := args["tls_mode"].(string); tlsMode == "tls-crypt-v2" {
		serverKey, _ := args["tls_crypt_v2_server_key"].(string)
		if serverKey == "" {
			return &CommandResult{
				Success: false,
				Error:   "tls_crypt_v2_server_key is required for tls-crypt-v2 client key generation",
			}
		}
		clientKey, err := generateTLSCryptV2ClientKey(serverKey)
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to generate TLS-Crypt-v2 client key: %v", err),
			}
		}
		result["tls_crypt_v2_client_key"] = clientKey
		logger.Info("TLS-Crypt-v2 client key generated for: %s", clientName)
	}

	return &CommandResult{
		Success: true,
		Result:  result,
	}
}

// ============================================================================
// TODO-4.2.2: Update OpenVPN Client CCD
// ============================================================================

// updateOpenVPNClientCCDCommand updates client-specific configuration
func (w *WebSocketAgent) updateOpenVPNClientCCDCommand(args map[string]interface{}) *CommandResult {
	clientName, _ := args["client_name"].(string)
	interfaceName, _ := args["interface_name"].(string)
	interfaceRole, _ := args["interface_role"].(string)

	if clientName == "" || interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "client_name and interface_name are required",
		}
	}

	logger.Info("Updating CCD for client: %s on interface %s", clientName, interfaceName)

	// CCD directory path
	ccdDir := filepath.Join(openVPNServerConfigDir, interfaceName, "ccd")
	// #nosec G301 -- OpenVPN CCD directory must be readable by the openvpn process
	if err := os.MkdirAll(ccdDir, 0755); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create ccd directory: %v", err),
		}
	}

	// Preserve redirect-gateway from existing CCD if gateway command doesn't include it
	// This handles the case where redirect-gateway was set per-client (not in server config)
	ccdFilePath := filepath.Join(ccdDir, clientName)
	if _, hasRGW := args["redirect_gateway"]; !hasRGW {
		existingCCD, readErr := readFileWithSudo(ccdFilePath)
		if readErr == nil {
			for _, line := range strings.Split(string(existingCCD), "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "push \"redirect-gateway") {
					// Extract the directive: redirect-gateway def1 bypass-dhcp
					content := strings.TrimPrefix(line, "push \"")
					content = strings.TrimSuffix(content, "\"")
					args["redirect_gateway"] = content
					logger.Info("Preserved redirect-gateway from existing CCD for client %s: %s", clientName, content)
					break
				}
			}
		}
	}

	// Build CCD configuration
	var ccdConfig strings.Builder

	// Assigned IP (ifconfig-push) — validate to prevent config injection
	if assignedIP, ok := args["assigned_ip"].(string); ok && assignedIP != "" {
		if err := validateIPAddress(assignedIP); err != nil {
			logger.Warning("Skipping invalid assigned_ip for client %s: %v", clientName, err)
		} else {
			// Default to /24 netmask
			ccdConfig.WriteString(fmt.Sprintf("ifconfig-push %s 255.255.255.0\n", assignedIP))
		}
	}

	// Assigned IPv6 (ifconfig-ipv6-push) — analogous to ifconfig-push for v4.
	// Without this every dual-stack client collapses onto the same pool-start
	// IPv6 (e.g. ::1) because OpenVPN has no per-client IPv6 mapping; the
	// status file then shows identical Virtual IPv6 Address for every
	// connected client and only one client's return route works. Server
	// IPv6 is also required as the second argument (the tunnel peer).
	//
	// Both values come from the gateway in the openvpn_client_connect message
	// as `assigned_ipv6` (e.g. "fd47:42:42::2/64") and `server_ipv6`
	// (e.g. "fd47:42:42:0:ffff:ffff:ffff:ffff"). Validation is the same
	// regex used for IPv4 (validateIPAddress accepts both families).
	clientHasIPv6 := false
	if assignedIPv6, ok := args["assigned_ipv6"].(string); ok && assignedIPv6 != "" {
		// Strip any CIDR suffix from the client address; ifconfig-ipv6-push
		// expects <addr>/<prefix>, so we rebuild the full form below.
		addrPart := assignedIPv6
		prefixPart := "64"
		if before, after, ok := strings.Cut(assignedIPv6, "/"); ok {
			addrPart = before
			prefixPart = after
		}
		if err := validateIPAddress(addrPart); err != nil {
			logger.Warning("Skipping invalid assigned_ipv6 for client %s: %v", clientName, err)
		} else {
			serverIPv6, _ := args["server_ipv6"].(string)
			if serverIPv6 == "" {
				logger.Warning("ifconfig-ipv6-push for client %s: server_ipv6 missing, falling back to link-local peer", clientName)
				serverIPv6 = "fe80::1"
			}
			if err := validateIPAddress(serverIPv6); err != nil {
				logger.Warning("Skipping ifconfig-ipv6-push for client %s: invalid server_ipv6 %q: %v", clientName, serverIPv6, err)
			} else {
				ccdConfig.WriteString(fmt.Sprintf("ifconfig-ipv6-push %s/%s %s\n", addrPart, prefixPart, serverIPv6))
				clientHasIPv6 = true
			}
		}
	}

	// Client routes to push (push "route ..." for IPv4, push "route-ipv6 ..." for IPv6)
	// When custom push_routes are defined, we add push-reset to clear server defaults
	// (like redirect-gateway) so only the specific routes are applied (split tunneling)
	// Build set of excluded networks to avoid duplicate routes
	// Excluded networks get net_gateway routing, so they must NOT appear as normal push routes
	excludedSet := make(map[string]bool)
	if excludedNetworks, ok := args["excluded_networks"].(string); ok && excludedNetworks != "" {
		for _, network := range strings.Split(excludedNetworks, ",") {
			network = strings.TrimSpace(network)
			if network != "" {
				excludedSet[network] = true
			}
		}
	}

	if pushRoutes, ok := args["push_routes"].(string); ok && pushRoutes != "" {
		// Reset server defaults to enable split tunneling
		ccdConfig.WriteString("push-reset\n")

		// Re-add topology subnet after push-reset (required for correct routing in OpenVPN 2.4+)
		ccdConfig.WriteString("push \"topology subnet\"\n")

		// Re-add redirect-gateway if server has it (push-reset cleared it)
		// The gateway sends redirect_gateway flag so we know to re-add it.
		// Validate directive to prevent injection of arbitrary OpenVPN commands.
		//
		// v0.8.2.2 dual-stack fix: when the client has an IPv6 assignment
		// (ifconfig-ipv6-push above succeeded), inject the `ipv6` flag into
		// the redirect-gateway directive. Without it OpenVPN only redirects
		// IPv4 default; clients keep using their native IPv6 default and
		// leak v6 traffic outside the tunnel — observed as
		// "VPN public IP shows exit IP for v4 but home prefix for v6"
		// on client-macbook-shielded with home v6 prefix
		// 2001:db8:f604:8b00::/56. The DB stores the v4-only directive
		// (`redirect-gateway def1 bypass-dhcp`); the agent enriches it
		// here per-client based on whether v6 is actually assigned.
		if redirectGW, ok := args["redirect_gateway"].(string); ok && redirectGW != "" {
			if !safeOpenVPNDirective.MatchString(redirectGW) {
				logger.Warning("Skipping unsafe redirect_gateway directive for client %s: %q", clientName, redirectGW)
			} else {
				if clientHasIPv6 && strings.HasPrefix(redirectGW, "redirect-gateway ") &&
					!strings.Contains(redirectGW, " ipv6 ") && !strings.HasSuffix(redirectGW, " ipv6") {
					// Insert "ipv6" right after "redirect-gateway " token.
					redirectGW = "redirect-gateway ipv6 " + strings.TrimPrefix(redirectGW, "redirect-gateway ")
				}
				ccdConfig.WriteString(fmt.Sprintf("push \"%s\"\n", redirectGW))
				logger.Info("Re-added push \"%s\" after push-reset for client %s", redirectGW, clientName)
			}
		}

		// Add route-gateway after push-reset (required for routes to work in topology subnet mode)
		// Calculate server gateway IP from assigned client IP (server is always .254 in the network)
		if assignedIP, ok := args["assigned_ip"].(string); ok && assignedIP != "" {
			if err := validateIPAddress(assignedIP); err == nil {
				parts := strings.Split(assignedIP, ".")
				if len(parts) == 4 {
					gatewayIP := fmt.Sprintf("%s.%s.%s.254", parts[0], parts[1], parts[2])
					ccdConfig.WriteString(fmt.Sprintf("push \"route-gateway %s\"\n", gatewayIP))
				}
			}
		}

		// Re-add DNS servers after push-reset (they were cleared by push-reset)
		// Only use dhcp-option DNS — works with all OpenVPN versions (2.5, 2.6, 2.7).
		// The "dns server N address" format (OpenVPN 2.7 NRPT) is not safe to push
		// because older clients reject unknown push options and lose DNS entirely.
		// OpenVPN 2.7 clients handle dhcp-option DNS correctly via NRPT when the
		// server pushes only a single DNS address.
		if pushDNS, ok := args["push_dns"].(string); ok && pushDNS != "" {
			dnsServers := strings.Split(pushDNS, ",")
			for _, dns := range dnsServers {
				dns = strings.TrimSpace(dns)
				if dns == "" {
					continue
				}
				// Validate each DNS IP to prevent config injection
				if err := validateIPAddress(dns); err != nil {
					logger.Warning("Skipping invalid DNS server for client %s: %v", clientName, err)
					continue
				}
				// Per-DNS-server tunnel-exception. The /32 (or /128) pin
				// overrides a wider net_gateway LAN-bypass push for the
				// DNS server's IP, fixing asymmetric routing for clients
				// with a site-to-site tunnel back to the gateway (stateful
				// firewalls drop replies when forward goes direct and
				// return goes via tunnel). Unconditional — no-op when no
				// net_gateway / site-to-site is in play, otherwise the fix.
				if strings.Contains(dns, ":") {
					ccdConfig.WriteString(fmt.Sprintf("push \"dhcp-option DNS6 %s\"\n", dns))
					ccdConfig.WriteString(fmt.Sprintf("push \"route-ipv6 %s/128 vpn_gateway\"\n", dns))
				} else {
					ccdConfig.WriteString(fmt.Sprintf("push \"dhcp-option DNS %s\"\n", dns))
					ccdConfig.WriteString(fmt.Sprintf("push \"route %s 255.255.255.255 vpn_gateway\"\n", dns))
				}
			}
		}

		routes := strings.Split(pushRoutes, ",")
		// Guard against legacy "complement-of-RFC1918" push_routes (e.g. 0.0.0.0/5,
		// 8.0.0.0/7, ...) that used to be stored before excluded_networks existed.
		// In overlay_clients redirect-gateway already pushes 0.0.0.0/1 + 128.0.0.0/1;
		// stacking wide-prefix routes on top pushes Synology DSM's route-install
		// pipeline past its limit and breaks IPv4 on the client. Threshold: IPv4
		// /8 or shorter, IPv6 /16 or shorter. Narrower prefixes (/24 LAN additions,
		// /64 IPv6 LAN) pass through unchanged.
		rgwDirective, _ := args["redirect_gateway"].(string)
		widePrefixGuardActive := interfaceRole == "overlay_clients" && rgwDirective != ""
		skippedWide := 0
		for _, route := range routes {
			route = strings.TrimSpace(route)
			if route == "" {
				continue
			}
			// Skip routes that are in the excluded set (they'll be added with net_gateway below)
			if excludedSet[route] {
				continue
			}
			// Strip "route " prefix if already present (DB may store with or without prefix)
			routeValue := strings.TrimPrefix(route, "route ")
			// Validate route to prevent config injection
			if err := validateCIDROrRoute(routeValue); err != nil {
				logger.Warning("Skipping invalid push route for client %s: %v", clientName, err)
				continue
			}
			if widePrefixGuardActive {
				prefix := routePrefixLength(routeValue)
				limit := 8
				if strings.Contains(routeValue, ":") {
					limit = 16
				}
				if prefix >= 0 && prefix <= limit {
					skippedWide++
					if skippedWide <= 3 {
						logger.Warning("Skipping wide push_route %q on overlay_clients client %s (prefix /%d <= /%d, redundant with redirect-gateway)",
							routeValue, clientName, prefix, limit)
					}
					continue
				}
			}
			// Detect IPv6 by presence of colon
			if strings.Contains(route, ":") {
				ccdConfig.WriteString(fmt.Sprintf("push \"route-ipv6 %s\"\n", route))
			} else {
				// Convert CIDR notation (e.g., "10.0.0.0/8") to OpenVPN format (e.g., "10.0.0.0 255.0.0.0")
				ccdConfig.WriteString(fmt.Sprintf("push \"route %s\"\n", cidrToOpenVPNRoute(routeValue)))
			}
		}
		if skippedWide > 0 {
			logger.Warning("Filtered %d wide push_routes for overlay_clients client %s — redirect-gateway already covers full IPv4/IPv6 space",
				skippedWide, clientName)
		}
	}

	// Excluded networks - client-side local routing via net_gateway
	// These networks are routed via the client's original local default gateway,
	// never entering the VPN tunnel. Works in both full-tunnel and split-tunnel modes.
	if len(excludedSet) > 0 {
		excludedNetworksStr := args["excluded_networks"].(string)
		networks := strings.Split(excludedNetworksStr, ",")
		addedCount := 0
		for _, network := range networks {
			network = strings.TrimSpace(network)
			if network == "" {
				continue
			}
			// Validate each excluded network to prevent config injection
			if err := validateCIDROrRoute(network); err != nil {
				logger.Warning("Skipping invalid excluded network for client %s: %v", clientName, err)
				continue
			}
			if strings.Contains(network, ":") {
				// IPv6 excluded networks: emit route-ipv6 with the
				// `net_gateway_ipv6` keyword. This is the IPv6-specific
				// equivalent proposed in OpenVPN community ticket #1161 and
				// patchwork submission 20211123083758.15933-1-fkooman@tuxed.net
				// ("implement net_gateway_ipv6 for --route-ipv6"), which has
				// been stuck in "Changes Requested" since 2022 and is NOT in
				// mainline OpenVPN 2.6/2.7 as of this writing. The keyword
				// is intentionally distinct from IPv4's `net_gateway` because
				// the patch creates a separate `ipv6_get_special_addr()`
				// resolver rather than overloading the v4 one.
				//
				// Behaviour by client build:
				//   patched / future-mainline build: routes <network> via the
				//     client's local IPv6 default gateway, bypassing the
				//     tunnel as the admin intended (excluded == bypass).
				//   current mainline 2.6/2.7 / OpenVPN3-based clients
				//     (incl. iOS / Android OpenVPN Connect): unknown keyword,
				//     directive is rejected with a soft warning and skipped.
				//     Traffic to <network> falls back under the catch-all
				//     route-ipv6 ::/0 / redirect-gateway ipv6 already pushed
				//     for shielded profiles, so it goes through the tunnel
				//     instead of leaking via the home v6 interface.
				//
				// The "worst case" the admin opts into when adding an IPv6
				// excluded prefix: on patched clients the home / mobile IPv6
				// becomes visible as source for that prefix's destinations,
				// because that is what "exclude" means. Outside the prefix
				// the tunnel still wins.
				ccdConfig.WriteString(fmt.Sprintf("push \"route-ipv6 %s net_gateway_ipv6\"\n", network))
				addedCount++
				continue
			}
			// IPv4: convert CIDR to dotted netmask format
			routeStr := cidrToOpenVPNRoute(network)
			ccdConfig.WriteString(fmt.Sprintf("push \"route %s net_gateway\"\n", routeStr))
			addedCount++
		}
		logger.Info("Added %d excluded networks (net_gateway) to CCD for client %s", addedCount, clientName)
	}

	// Internal routes (iroute for client subnets)
	if iroutes, ok := args["iroutes"].(string); ok && iroutes != "" {
		routes := strings.Split(iroutes, ",")
		for _, route := range routes {
			route = strings.TrimSpace(route)
			if route == "" {
				continue
			}
			// Validate each iroute to prevent config injection
			if err := validateCIDROrRoute(route); err != nil {
				logger.Warning("Skipping invalid iroute for client %s: %v", clientName, err)
				continue
			}
			ccdConfig.WriteString(fmt.Sprintf("iroute %s\n", route))
		}
	}

	// Persistent tunnel option - previously pushed ping-restart 0 but this caused
	// clients to never reconnect after NAT timeout. Server keepalive handles this better.
	// Keeping the flag for future use but not pushing ping-restart 0 anymore.
	if persistentTunnel, ok := args["persistent_tunnel"].(bool); ok && persistentTunnel {
		logger.Debug("Persistent tunnel enabled for client %s - using server keepalive defaults", clientName)
	}

	// IPv6 leak-prevention policy. Driven by two boolean / string fields the
	// gateway sets in the CCD command (mutually exclusive):
	//
	//   block_ipv6 = true
	//     interface has no server_network_ipv6. Push block-ipv6 so the client
	//     installs reject-routes for ::/0 outside the tunnel. AAAA lookups
	//     succeed but connect() to the resulting v6 address fails immediately,
	//     so applications fall back to v4. Without this directive the client
	//     uses its native interface for IPv6 and leaks the home address.
	//
	//   push_route_ipv6_default = "::/0"
	//     interface has IPv6 configured. Force v6 traffic through the tunnel
	//     even when the catch-all redirect-gateway directive doesn't already
	//     cover it. Belt-and-suspenders for non-overlay_clients roles where
	//     redirect-gateway is not auto-emitted.
	if blockIPv6, ok := args["block_ipv6"].(bool); ok && blockIPv6 {
		ccdConfig.WriteString("push \"block-ipv6\"\n")
		logger.Debug("Pushed block-ipv6 for client %s (interface has no IPv6 configured)", clientName)
	}
	if v6Default, ok := args["push_route_ipv6_default"].(string); ok && v6Default != "" {
		ccdConfig.WriteString(fmt.Sprintf("push \"route-ipv6 %s\"\n", v6Default))
		logger.Debug("Pushed route-ipv6 %s for client %s", v6Default, clientName)
	}

	// Note: MTU for overlay_clients is set in the server config (tun-mtu 1320),
	// not per-client CCD. Per-CCD push "tun-mtu" gets overridden by OpenVPN 2.7
	// server default (tun-mtu 1500) in the PUSH_REPLY. Server-level tun-mtu applies
	// globally and cannot be overridden.

	// Write CCD file using sudo tee (directory is owned by root)
	ccdPath := filepath.Join(ccdDir, clientName)
	ccdContent := ccdConfig.String()

	logger.Debug("Writing CCD file: %s with content length: %d", ccdPath, len(ccdContent))

	// Use sudo tee to write as root since /etc/openvpn is owned by root
	cmd := execCommand("tee", ccdPath)
	cmd.Stdin = strings.NewReader(ccdContent)
	if output, err := cmd.CombinedOutput(); err != nil {
		logger.Error("Failed to write CCD file: %v, output: %s", err, string(output))
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write ccd file: %v", err),
		}
	}

	// Set proper permissions
	chmodCmd := execCommand("chmod", "644", ccdPath)
	if err := chmodCmd.Run(); err != nil {
		logger.Warning("Failed to set ccd file permissions: %v", err)
	}

	logger.Info("CCD file updated: %s", ccdPath)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"client_name": clientName,
			"ccd_path":    ccdPath,
		},
	}
}

// ============================================================================
// TODO-4.2.3: Revoke OpenVPN Client Certificate
// ============================================================================

// revokeOpenVPNClientCommand revokes a client certificate
func (w *WebSocketAgent) revokeOpenVPNClientCommand(args map[string]interface{}) *CommandResult {
	clientName, _ := args["client_name"].(string)
	certPEM, _ := args["certificate_pem"].(string)
	caCert, _ := args["ca_cert"].(string)
	caKey, _ := args["ca_key"].(string)

	if clientName == "" || certPEM == "" || caCert == "" || caKey == "" {
		return &CommandResult{
			Success: false,
			Error:   "client_name, certificate_pem, ca_cert, and ca_key are required",
		}
	}

	logger.Info("Revoking client certificate: %s", clientName)

	// Create temporary directory for revocation
	tmpDir, err := os.MkdirTemp("", "openvpn-revoke-*")
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create temp dir: %v", err),
		}
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	// Write files
	caCertPath := filepath.Join(tmpDir, "ca.crt")
	caKeyPath := filepath.Join(tmpDir, "ca.key")
	clientCertPath := filepath.Join(tmpDir, "client.crt")
	crlPath := filepath.Join(tmpDir, "crl.pem")
	indexPath := filepath.Join(tmpDir, "index.txt")
	serialPath := filepath.Join(tmpDir, "serial")

	if err := os.WriteFile(caCertPath, []byte(caCert), 0600); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write CA cert: %v", err),
		}
	}
	if err := os.WriteFile(caKeyPath, []byte(caKey), 0600); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write CA key: %v", err),
		}
	}
	if err := os.WriteFile(clientCertPath, []byte(certPEM), 0600); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write client cert: %v", err),
		}
	}

	// Create minimal openssl.cnf for revocation
	opensslConf := fmt.Sprintf(`[ ca ]
default_ca = CA_default

[ CA_default ]
database = %s
serial = %s
default_md = sha256
`, indexPath, serialPath)

	opensslConfPath := filepath.Join(tmpDir, "openssl.cnf")
	if err := os.WriteFile(opensslConfPath, []byte(opensslConf), 0600); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write openssl.cnf: %v", err),
		}
	}

	// Create empty index and serial files
	_ = os.WriteFile(indexPath, []byte(""), 0600)
	_ = os.WriteFile(serialPath, []byte("01\n"), 0600)

	// Revoke certificate
	cmd := execCommand("openssl", "ca", "-config", opensslConfPath,
		"-revoke", clientCertPath, "-keyfile", caKeyPath, "-cert", caCertPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Warning("Revocation command output: %s", string(output))
		// Continue anyway - revocation might have succeeded
	}

	// Generate new CRL
	cmd = execCommand("openssl", "ca", "-config", opensslConfPath,
		"-gencrl", "-keyfile", caKeyPath, "-cert", caCertPath,
		"-out", crlPath)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate CRL: %v", err),
		}
	}

	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	// Read CRL
	crlPEM, err := os.ReadFile(crlPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read CRL: %v", err),
		}
	}

	logger.Info("Client certificate revoked: %s", clientName)

	// Return CRL for Gateway to update in DB
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"client_name": clientName,
			"crl_pem":     string(crlPEM),
			"revoked_at":  time.Now().Unix(),
		},
	}
}

// ============================================================================
// TODO-4.2.4: Disconnect OpenVPN Client
// ============================================================================

// disconnectOpenVPNClientCommand disconnects a client via management interface
func (w *WebSocketAgent) disconnectOpenVPNClientCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	commonName, _ := args["common_name"].(string)

	if interfaceName == "" || commonName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name and common_name are required",
		}
	}

	logger.Info("Disconnecting client: %s from interface %s", commonName, interfaceName)

	// Get management port from config (default: 7505)
	managementPort := 7505
	if port, ok := args["management_port"].(float64); ok {
		managementPort = int(port)
	}

	// Validate commonName to prevent injection
	if err := validateShellIdentifier(commonName); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("invalid common name: %v", err),
		}
	}

	// Send kill command via management interface using Go net.Dial (no shell)
	addr := fmt.Sprintf("localhost:%d", managementPort)
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to connect to management interface at %s: %v", addr, err),
		}
	}
	defer conn.Close()

	killCmd := fmt.Sprintf("kill %s\n", commonName)
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write([]byte(killCmd)); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to send disconnect command: %v", err),
		}
	}

	// Read response (brief wait for acknowledgment)
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 4096)
	n, _ := conn.Read(buf) // Ignore read errors — command may have already taken effect
	output := buf[:n]
	_ = output // Response logged below

	logger.Info("Client disconnected: %s", commonName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name":  interfaceName,
			"common_name":     commonName,
			"disconnected_at": time.Now().Unix(),
		},
	}
}

// ============================================================================
// TODO-4.2.5: Delete OpenVPN Client (Complete Removal)
// ============================================================================

// deleteOpenVPNClientCommand deletes a client completely (revoke cert + remove CCD)
// All file operations use sudo since /etc/openvpn requires root privileges
func (w *WebSocketAgent) deleteOpenVPNClientCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	clientName, _ := args["client_name"].(string)

	if err := validateClientName(interfaceName); err != nil {
		return &CommandResult{Success: false, Error: "invalid interface name: " + err.Error()}
	}
	if err := validateClientName(clientName); err != nil {
		return &CommandResult{Success: false, Error: "invalid client name: " + err.Error()}
	}
	if interfaceName == "" || clientName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name and client_name are required",
		}
	}

	logger.Info("Deleting client %s from interface %s", clientName, interfaceName)

	// Helper to remove file with sudo
	removeWithSudo := func(path string) error {
		cmd := execCommand("rm", "-f", path)
		return cmd.Run()
	}

	// Remove CCD file if it exists
	ccdPath := filepath.Join("/etc/openvpn/server", interfaceName, "ccd", clientName)
	if err := removeWithSudo(ccdPath); err != nil {
		logger.Warning("Failed to remove CCD file %s: %v", ccdPath, err)
	} else {
		logger.Info("Removed CCD file: %s", ccdPath)
	}

	// Remove client config file if it exists
	clientConfPath := filepath.Join("/etc/openvpn/clients", interfaceName, clientName+".ovpn")
	if err := removeWithSudo(clientConfPath); err != nil {
		logger.Warning("Failed to remove client config %s: %v", clientConfPath, err)
	} else {
		logger.Info("Removed client config: %s", clientConfPath)
	}

	// Remove client certificate and key from PKI if they exist
	pkiDir := filepath.Join("/etc/openvpn/pki", interfaceName)
	clientCertPath := filepath.Join(pkiDir, "issued", clientName+".crt")
	clientKeyPath := filepath.Join(pkiDir, "private", clientName+".key")
	clientReqPath := filepath.Join(pkiDir, "reqs", clientName+".req")

	for _, path := range []string{clientCertPath, clientKeyPath, clientReqPath} {
		if err := removeWithSudo(path); err != nil {
			logger.Warning("Failed to remove %s: %v", path, err)
		} else {
			logger.Info("Removed: %s", path)
		}
	}

	logger.Info("Client %s deleted from interface %s", clientName, interfaceName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"client_name":    clientName,
			"deleted_at":     time.Now().Unix(),
		},
	}
}

// ============================================================================
// TODO-4.2.6: Regenerate OpenVPN Client Certificate
// ============================================================================

// regenerateOpenVPNClientCertCommand regenerates a client certificate
func (w *WebSocketAgent) regenerateOpenVPNClientCertCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	clientName, _ := args["client_name"].(string)
	caCert, _ := args["ca_cert"].(string)
	caKey, _ := args["ca_key"].(string)
	validityDays := 3650 // 10 years default

	if days, ok := args["validity_days"].(float64); ok {
		validityDays = int(days)
	}

	if interfaceName == "" || clientName == "" || caCert == "" || caKey == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name, client_name, ca_cert, and ca_key are required",
		}
	}

	logger.Info("Regenerating certificate for client %s on interface %s", clientName, interfaceName)

	// Use the existing generateOpenVPNClientCertCommand logic
	return w.generateOpenVPNClientCertCommand(map[string]interface{}{
		"interface_name": interfaceName,
		"client_name":    clientName,
		"ca_cert":        caCert,
		"ca_key":         caKey,
		"validity_days":  float64(validityDays),
	})
}

// ============================================================================
// TODO-4.2.7: Update OpenVPN CRL
// ============================================================================

// updateOpenVPNCRLCommand updates the CRL file for an interface
// All file operations use sudo since /etc/openvpn requires root privileges
func (w *WebSocketAgent) updateOpenVPNCRLCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	crlPEM, _ := args["crl_pem"].(string)

	if interfaceName == "" || crlPEM == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface_name and crl_pem are required",
		}
	}

	// The name becomes a path: refuse anything that is not a plain name.
	if strings.ContainsAny(interfaceName, "/\\") || strings.Contains(interfaceName, "..") {
		return &CommandResult{Success: false, Error: "invalid interface_name"}
	}
	if !strings.HasPrefix(strings.TrimSpace(crlPEM), "-----BEGIN X509 CRL-----") {
		return &CommandResult{Success: false, Error: "crl_pem is not a PEM CRL"}
	}

	logger.Info("Updating CRL for interface %s", interfaceName)

	// The CRL the server checks (crl-verify in its config). This used to
	// write /etc/openvpn/server/<iface>/crl.pem, which no server reads, so
	// revocations never took effect.
	crlPath := GetPKIPaths(interfaceName).CRLPath

	// Ensure directory exists with sudo
	crlDir := filepath.Dir(crlPath)
	cmd := execCommand("mkdir", "-p", crlDir)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create CRL directory: %v", err),
		}
	}

	// Write CRL file with sudo (via temp file)
	tmpFile, err := os.CreateTemp("", "crl-*.pem")
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create temp file: %v", err),
		}
	}
	tmpPath := tmpFile.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := tmpFile.WriteString(crlPEM); err != nil {
		_ = tmpFile.Close()
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write CRL to temp: %v", err),
		}
	}
	_ = tmpFile.Close()

	// Refuse a CRL the server's CA did not sign: with crl-verify, OpenVPN
	// would then reject every client. The server keeps its current list.
	if err := verifyCRLAgainstServerCA(interfaceName, tmpPath); err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}

	// Move with sudo
	cmd = execCommand("mv", tmpPath, crlPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to install CRL: %v, output: %s", err, string(output)),
		}
	}

	// The server reloads the CRL when it changes, after dropping privileges
	// (user nobody): the file must be readable and its directory traversable
	// by that user. 711 lets it reach the CRL without listing the directory;
	// the keys in it stay 600.
	if output, err := execCommand("chmod", "644", crlPath).CombinedOutput(); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to set CRL permissions: %v, output: %s", err, string(output))}
	}
	if output, err := execCommand("chmod", "711", crlDir).CombinedOutput(); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to make the CRL directory traversable: %v, output: %s", err, string(output))}
	}

	logger.Info("CRL updated for interface %s at %s", interfaceName, crlPath)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"crl_path":       crlPath,
			"updated_at":     time.Now().Unix(),
		},
	}
}

// verifyCRLAgainstServerCA checks that crlFile is signed by the CA the
// interface's server trusts (its config's "ca" file or inline <ca>).
func verifyCRLAgainstServerCA(interfaceName, crlFile string) error {
	caFile, cleanup, err := openvpnServerCAFile(interfaceName)
	if err != nil {
		return fmt.Errorf("the server's CA could not be read, revocation list not installed: %v", err)
	}
	defer cleanup()
	out, err := execCommand("openssl", "crl", "-in", crlFile, "-CAfile", caFile, "-noout").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "verify OK") {
		return fmt.Errorf("the revocation list is not signed by the CA this server trusts (%s); not installed, the server keeps its current list",
			strings.TrimSpace(string(out)))
	}
	return nil
}

// openvpnServerCAFile returns a file holding the CA the interface's server
// trusts: the path its config names, or its inline <ca> block written to a
// temporary file (removed by the returned cleanup). Without a readable
// config it falls back to the interface's PKI CA.
func openvpnServerCAFile(interfaceName string) (string, func(), error) {
	noop := func() {}
	conf, err := readFileWithSudo(filepath.Join("/etc/openvpn/server", interfaceName+".conf"))
	if err != nil {
		return GetPKIPaths(interfaceName).CACertPath, noop, nil
	}
	text := string(conf)
	if start := strings.Index(text, "<ca>"); start >= 0 {
		end := strings.Index(text[start:], "</ca>")
		if end < 0 {
			return "", noop, fmt.Errorf("unterminated <ca> block in the server config")
		}
		tmp, err := os.CreateTemp("", "ovpn-ca-*.pem")
		if err != nil {
			return "", noop, err
		}
		_, werr := tmp.WriteString(text[start+len("<ca>") : start+end])
		_ = tmp.Close()
		if werr != nil {
			_ = os.Remove(tmp.Name())
			return "", noop, werr
		}
		return tmp.Name(), func() { _ = os.Remove(tmp.Name()) }, nil
	}
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 2 && fields[0] == "ca" {
			return fields[1], noop, nil
		}
	}
	return GetPKIPaths(interfaceName).CACertPath, noop, nil
}

// openvpnCRLUsable reports why the CRL at crlPath cannot be enabled for the
// interface's server: not readable, not signed by the server's CA, or not
// valid until validUntil. nil means it is usable.
func openvpnCRLUsable(interfaceName, crlPath string, validUntil time.Time) error {
	data, err := readFileWithSudo(crlPath)
	if err != nil {
		return fmt.Errorf("not readable: %v", err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return fmt.Errorf("not a PEM CRL")
	}
	list, err := x509.ParseRevocationList(block.Bytes)
	if err != nil {
		return fmt.Errorf("not a CRL: %v", err)
	}
	if list.NextUpdate.Before(validUntil) {
		return fmt.Errorf("it expires %s", list.NextUpdate.UTC().Format(time.RFC3339))
	}
	return verifyCRLAgainstServerCA(interfaceName, crlPath)
}

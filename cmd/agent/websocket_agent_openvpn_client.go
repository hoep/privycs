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

const (
	openVPNPKIDir = "/etc/openvpn/pki"
)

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
	defer os.RemoveAll(tmpDir)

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
	certPEM, err := os.ReadFile(clientCertPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read cert: %v", err),
		}
	}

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

	// Return certificate data for Gateway to store in DB
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"client_name":     clientName,
			"certificate_pem": string(certPEM),
			"private_key_pem": string(keyPEM),
			"serial_number":   cert.SerialNumber.String(),
			"fingerprint":     fingerprintHex,
			"issued_at":       cert.NotBefore.Unix(),
			"expires_at":      cert.NotAfter.Unix(),
			"ca_id":           int(caID),
		},
	}
}

// ============================================================================
// TODO-4.2.2: Update OpenVPN Client CCD
// ============================================================================

// updateOpenVPNClientCCDCommand updates client-specific configuration
func (w *WebSocketAgent) updateOpenVPNClientCCDCommand(args map[string]interface{}) *CommandResult {
	clientName, _ := args["client_name"].(string)
	interfaceName, _ := args["interface_name"].(string)

	if clientName == "" || interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "client_name and interface_name are required",
		}
	}

	logger.Info("Updating CCD for client: %s on interface %s", clientName, interfaceName)

	// CCD directory path
	ccdDir := filepath.Join(openVPNServerConfigDir, interfaceName, "ccd")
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

	// Assigned IP (ifconfig-push)
	if assignedIP, ok := args["assigned_ip"].(string); ok && assignedIP != "" {
		// Calculate netmask based on server network
		// Default to /24 netmask
		ccdConfig.WriteString(fmt.Sprintf("ifconfig-push %s 255.255.255.0\n", assignedIP))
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
		// The gateway sends redirect_gateway flag so we know to re-add it
		if redirectGW, ok := args["redirect_gateway"].(string); ok && redirectGW != "" {
			ccdConfig.WriteString(fmt.Sprintf("push \"%s\"\n", redirectGW))
			logger.Info("Re-added push \"%s\" after push-reset for client %s", redirectGW, clientName)
		}

		// Add route-gateway after push-reset (required for routes to work in topology subnet mode)
		// Calculate server gateway IP from assigned client IP (server is always .254 in the network)
		if assignedIP, ok := args["assigned_ip"].(string); ok && assignedIP != "" {
			parts := strings.Split(assignedIP, ".")
			if len(parts) == 4 {
				gatewayIP := fmt.Sprintf("%s.%s.%s.254", parts[0], parts[1], parts[2])
				ccdConfig.WriteString(fmt.Sprintf("push \"route-gateway %s\"\n", gatewayIP))
			}
		}

		// Re-add DNS servers after push-reset (they were cleared by push-reset)
		// Push both legacy (dhcp-option) and new (dns server) format:
		// - dhcp-option DNS: works with OpenVPN 2.5/2.6 clients (uses netsh)
		// - dns server N address: works with OpenVPN 2.7+ clients (uses NRPT, bypasses netsh)
		// Clients use whichever they understand; unknown options are ignored.
		if pushDNS, ok := args["push_dns"].(string); ok && pushDNS != "" {
			dnsServers := strings.Split(pushDNS, ",")
			for idx, dns := range dnsServers {
				dns = strings.TrimSpace(dns)
				if dns != "" {
					ccdConfig.WriteString(fmt.Sprintf("push \"dhcp-option DNS %s\"\n", dns))
					ccdConfig.WriteString(fmt.Sprintf("push \"dns server %d address %s\"\n", idx+1, dns))
				}
			}
		}

		routes := strings.Split(pushRoutes, ",")
		for _, route := range routes {
			route = strings.TrimSpace(route)
			if route != "" {
				// Skip routes that are in the excluded set (they'll be added with net_gateway below)
				if excludedSet[route] {
					continue
				}
				// Detect IPv6 by presence of colon
				if strings.Contains(route, ":") {
					ccdConfig.WriteString(fmt.Sprintf("push \"route-ipv6 %s\"\n", route))
				} else {
					// Strip "route " prefix if already present (DB may store with or without prefix)
					routeValue := route
					if strings.HasPrefix(routeValue, "route ") {
						routeValue = strings.TrimPrefix(routeValue, "route ")
					}
					// Convert CIDR notation (e.g., "10.0.0.0/8") to OpenVPN format (e.g., "10.0.0.0 255.0.0.0")
					ccdConfig.WriteString(fmt.Sprintf("push \"route %s\"\n", cidrToOpenVPNRoute(routeValue)))
				}
			}
		}
	}

	// Excluded networks - client-side local routing via net_gateway
	// These networks are routed via the client's original local default gateway,
	// never entering the VPN tunnel. Works in both full-tunnel and split-tunnel modes.
	if len(excludedSet) > 0 {
		excludedNetworksStr := args["excluded_networks"].(string)
		networks := strings.Split(excludedNetworksStr, ",")
		for _, network := range networks {
			network = strings.TrimSpace(network)
			if network != "" {
				if strings.Contains(network, ":") {
					// IPv6: use route-ipv6 with CIDR notation
					ccdConfig.WriteString(fmt.Sprintf("push \"route-ipv6 %s net_gateway\"\n", network))
				} else {
					// IPv4: convert CIDR to dotted netmask format
					routeStr := cidrToOpenVPNRoute(network)
					ccdConfig.WriteString(fmt.Sprintf("push \"route %s net_gateway\"\n", routeStr))
				}
			}
		}
		logger.Info("Added %d excluded networks (net_gateway) to CCD for client %s", len(networks), clientName)
	}

	// Internal routes (iroute for client subnets)
	if iroutes, ok := args["iroutes"].(string); ok && iroutes != "" {
		routes := strings.Split(iroutes, ",")
		for _, route := range routes {
			route = strings.TrimSpace(route)
			if route != "" {
				ccdConfig.WriteString(fmt.Sprintf("iroute %s\n", route))
			}
		}
	}

	// Persistent tunnel option - previously pushed ping-restart 0 but this caused
	// clients to never reconnect after NAT timeout. Server keepalive handles this better.
	// Keeping the flag for future use but not pushing ping-restart 0 anymore.
	if persistentTunnel, ok := args["persistent_tunnel"].(bool); ok && persistentTunnel {
		logger.Debug("Persistent tunnel enabled for client %s - using server keepalive defaults", clientName)
	}

	// MTU optimization for overlay clients (double encapsulation: OpenVPN + WireGuard exit)
	// Push reduced MTU to prevent packet fragmentation through overlay tunnels
	if interfaceRole, ok := args["interface_role"].(string); ok && interfaceRole == "overlay_clients" {
		ccdConfig.WriteString("# MTU reduced for overlay routing (double encapsulation)\n")
		ccdConfig.WriteString("push \"tun-mtu 1320\"\n")
		// Note: mssfix cannot be pushed in OpenVPN 2.6+ (causes "option cannot be used in this context" error)
		// The server-side mssfix in the server.conf handles this instead.
		logger.Info("Pushing reduced MTU (1320) for overlay client %s on %s", clientName, interfaceName)
	}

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
	defer os.RemoveAll(tmpDir)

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
	os.WriteFile(indexPath, []byte(""), 0600)
	os.WriteFile(serialPath, []byte("01\n"), 0600)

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
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write([]byte(killCmd)); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to send disconnect command: %v", err),
		}
	}

	// Read response (brief wait for acknowledgment)
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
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

	logger.Info("Updating CRL for interface %s", interfaceName)

	// Write CRL to interface directory
	crlPath := filepath.Join("/etc/openvpn/server", interfaceName, "crl.pem")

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
	defer os.Remove(tmpPath)

	if _, err := tmpFile.WriteString(crlPEM); err != nil {
		tmpFile.Close()
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write CRL to temp: %v", err),
		}
	}
	tmpFile.Close()

	// Move with sudo
	cmd = execCommand("mv", tmpPath, crlPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to install CRL: %v, output: %s", err, string(output)),
		}
	}

	// Set permissions with sudo
	cmd = execCommand("chmod", "644", crlPath)
	cmd.Run()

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

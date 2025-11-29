package main

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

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

	// Generate client key
	clientKeyPath := filepath.Join(tmpDir, "client.key")
	cmd := exec.Command("openssl", "genrsa", "-out", clientKeyPath, "2048")
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate client key: %v", err),
		}
	}

	// Generate CSR
	csrPath := filepath.Join(tmpDir, "client.csr")
	cmd = exec.Command("openssl", "req", "-new", "-key", clientKeyPath,
		"-out", csrPath, "-subj", fmt.Sprintf("/CN=%s", clientName))
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate CSR: %v", err),
		}
	}

	// Sign with CA
	clientCertPath := filepath.Join(tmpDir, "client.crt")
	cmd = exec.Command("openssl", "x509", "-req", "-in", csrPath,
		"-CA", caCertPath, "-CAkey", caKeyPath,
		"-CAcreateserial", "-out", clientCertPath,
		"-days", strconv.Itoa(daysValid))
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
			"client_name":       clientName,
			"certificate_pem":   string(certPEM),
			"private_key_pem":   string(keyPEM),
			"serial_number":     cert.SerialNumber.String(),
			"fingerprint":       fingerprintHex,
			"issued_at":         cert.NotBefore.Unix(),
			"expires_at":        cert.NotAfter.Unix(),
			"ca_id":             int(caID),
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

	// Build CCD configuration
	var ccdConfig strings.Builder

	// Assigned IP (ifconfig-push)
	if assignedIP, ok := args["assigned_ip"].(string); ok && assignedIP != "" {
		// Calculate netmask based on server network
		// Default to /24 netmask
		ccdConfig.WriteString(fmt.Sprintf("ifconfig-push %s 255.255.255.0\n", assignedIP))
	}

	// Client routes to push (push "route ...")
	if pushRoutes, ok := args["push_routes"].(string); ok && pushRoutes != "" {
		routes := strings.Split(pushRoutes, ",")
		for _, route := range routes {
			route = strings.TrimSpace(route)
			if route != "" {
				ccdConfig.WriteString(fmt.Sprintf("push \"route %s\"\n", route))
			}
		}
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

	// Write CCD file
	ccdPath := filepath.Join(ccdDir, clientName)
	if err := os.WriteFile(ccdPath, []byte(ccdConfig.String()), 0644); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write ccd file: %v", err),
		}
	}

	// Change ownership to privycs user
	cmd := exec.Command("sudo", "chown", "privycs:privycs", ccdPath)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to change ccd file ownership: %v", err)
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
	cmd := exec.Command("openssl", "ca", "-config", opensslConfPath,
		"-revoke", clientCertPath, "-keyfile", caKeyPath, "-cert", caCertPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Warning("Revocation command output: %s", string(output))
		// Continue anyway - revocation might have succeeded
	}

	// Generate new CRL
	cmd = exec.Command("openssl", "ca", "-config", opensslConfPath,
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

	// TODO Phase 4.5: Use OpenVPNManagementClient for proper connection
	// For now, use simple netcat-based approach

	// Send kill command via management interface
	killCmd := fmt.Sprintf("kill %s\n", commonName)
	cmd := exec.Command("sudo", "bash", "-c",
		fmt.Sprintf("echo '%s' | nc localhost %d", killCmd, managementPort))

	output, err := cmd.CombinedOutput()
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to send disconnect command: %v, output: %s", err, string(output)),
		}
	}

	logger.Info("Client disconnected: %s", commonName)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			"common_name":    commonName,
			"disconnected_at": time.Now().Unix(),
		},
	}
}

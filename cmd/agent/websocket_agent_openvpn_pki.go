package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OPENVPN PKI COMMAND HANDLERS - PHASE 4.3
// ============================================================================
//
// This file implements OpenVPN PKI (Public Key Infrastructure) management
// commands for the Agent. These commands handle CA creation, server
// certificate generation, DH parameters, and TLS-Auth keys.
//
// Architecture Compliance:
// - NO database access (Agent only generates crypto material)
// - Returns all keys/certs to Gateway for encrypted DB storage
// - Everything up to the TLS-Auth key works in a temporary directory of the agent
//   and runs without sudo: a key written by root is 0600 and the agent, which
//   runs as an ordinary user, could not read it back
// - Temporary files cleaned up after operations

// ============================================================================
// TODO-4.3.1: Create OpenVPN CA
// ============================================================================

// openVPNCASubject builds the subject of a new CA from the fields that were
// given. A field nobody filled in stays out of the certificate.
func openVPNCASubject(args map[string]interface{}, caName string) string {
	field := func(name string) string {
		value, _ := args[name].(string)
		return strings.TrimSpace(value)
	}
	organization, commonName := field("organization"), field("common_name")
	if organization == "" {
		organization = "Privycs"
	}
	if commonName == "" {
		commonName = caName
	}
	var subject strings.Builder
	for _, part := range [][2]string{
		{"C", field("country")}, {"ST", field("state")}, {"L", field("locality")}, {"O", organization},
		{"OU", field("organizational_unit")}, {"CN", commonName}, {"emailAddress", field("email")},
	} {
		if part[1] != "" {
			subject.WriteString("/" + part[0] + "=" + strings.NewReplacer(`\`, `\\`, "/", `\/`).Replace(part[1]))
		}
	}
	return subject.String()
}

// createOpenVPNCACommand creates a new Certificate Authority
func (w *WebSocketAgent) createOpenVPNCACommand(args map[string]interface{}) *CommandResult {
	caName, _ := args["name"].(string)
	keySize := 2048
	if ks, ok := args["key_size"].(float64); ok {
		keySize = int(ks)
	}
	daysValid := 3650 // 10 years default
	if days, ok := args["days_valid"].(float64); ok {
		daysValid = int(days)
	}

	if caName == "" {
		return &CommandResult{
			Success: false,
			Error:   "ca name is required",
		}
	}

	logger.Info("Creating OpenVPN CA: %s (key_size: %d, days: %d)", caName, keySize, daysValid)

	// Create temporary directory for CA generation
	tmpDir, err := os.MkdirTemp("", "openvpn-ca-*")
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create temp dir: %v", err),
		}
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	caKeyPath := filepath.Join(tmpDir, "ca.key")
	caCertPath := filepath.Join(tmpDir, "ca.crt")

	subject := openVPNCASubject(args, caName)

	// Generate CA key
	cmd := execCommandWithoutSudo("openssl", "genrsa", "-out", caKeyPath, strconv.Itoa(keySize))
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate CA key: %v", err),
		}
	}

	// Generate self-signed CA certificate
	cmd = execCommandWithoutSudo("openssl", "req", "-x509", "-new", "-nodes",
		"-key", caKeyPath, "-sha256", "-days", strconv.Itoa(daysValid),
		"-out", caCertPath, "-utf8", "-subj", subject)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate CA certificate: %v", err),
		}
	}

	// Read generated CA cert and key
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	caCertPEM, err := os.ReadFile(caCertPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read CA cert: %v", err),
		}
	}

	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	caKeyPEM, err := os.ReadFile(caKeyPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read CA key: %v", err),
		}
	}

	logger.Info("CA created successfully: %s", caName)

	// Return CA cert and key for Gateway to encrypt and store in DB
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"ca_name":    caName,
			"ca_cert":    string(caCertPEM),
			"ca_key":     string(caKeyPEM),
			"key_size":   keySize,
			"days_valid": daysValid,
		},
	}
}

// ============================================================================
// TODO-4.3.2: Generate OpenVPN Server Certificate
// ============================================================================

// generateOpenVPNServerCertCommand generates server certificate
func (w *WebSocketAgent) generateOpenVPNServerCertCommand(args map[string]interface{}) *CommandResult {
	serverName, _ := args["server_name"].(string)
	caCert, _ := args["ca_cert"].(string)
	caKey, _ := args["ca_key"].(string)

	daysValid := 365
	if days, ok := args["days_valid"].(float64); ok {
		daysValid = int(days)
	}

	if serverName == "" || caCert == "" || caKey == "" {
		return &CommandResult{
			Success: false,
			Error:   "server_name, ca_cert, and ca_key are required",
		}
	}

	logger.Info("Generating server certificate: %s", serverName)

	// Create temporary directory
	tmpDir, err := os.MkdirTemp("", "openvpn-server-cert-*")
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create temp dir: %v", err),
		}
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	// Write CA files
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

	// Generate server key
	serverKeyPath := filepath.Join(tmpDir, "server.key")
	cmd := execCommandWithoutSudo("openssl", "genrsa", "-out", serverKeyPath, "2048")
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate server key: %v", err),
		}
	}

	// Generate server CSR
	csrPath := filepath.Join(tmpDir, "server.csr")
	cmd = execCommandWithoutSudo("openssl", "req", "-new", "-key", serverKeyPath,
		"-out", csrPath, "-subj", fmt.Sprintf("/CN=%s", serverName))
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate server CSR: %v", err),
		}
	}

	// Sign with CA
	serverCertPath := filepath.Join(tmpDir, "server.crt")
	cmd = execCommandWithoutSudo("openssl", "x509", "-req", "-in", csrPath,
		"-CA", caCertPath, "-CAkey", caKeyPath,
		"-CAcreateserial", "-out", serverCertPath,
		"-days", strconv.Itoa(daysValid), "-sha256")
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to sign server certificate: %v", err),
		}
	}

	// Read generated cert and key
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	serverCertPEM, err := os.ReadFile(serverCertPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read server cert: %v", err),
		}
	}

	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	serverKeyPEM, err := os.ReadFile(serverKeyPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read server key: %v", err),
		}
	}

	logger.Info("Server certificate generated: %s", serverName)

	// Return server cert and key for Gateway to encrypt and store
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"server_name": serverName,
			"server_cert": string(serverCertPEM),
			"server_key":  string(serverKeyPEM),
		},
	}
}

// ============================================================================
// TODO-4.3.3: Generate OpenVPN DH Parameters
// ============================================================================

// generateOpenVPNDHCommand generates Diffie-Hellman parameters
func (w *WebSocketAgent) generateOpenVPNDHCommand(args map[string]interface{}) *CommandResult {
	keySize := 2048
	if ks, ok := args["key_size"].(float64); ok {
		keySize = int(ks)
	}

	// Validate key size
	if keySize != 2048 && keySize != 4096 {
		return &CommandResult{
			Success: false,
			Error:   "key_size must be 2048 or 4096",
		}
	}

	logger.Info("Generating DH parameters (size: %d) - this may take several minutes...", keySize)

	// Create temporary directory
	tmpDir, err := os.MkdirTemp("", "openvpn-dh-*")
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create temp dir: %v", err),
		}
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	dhPath := filepath.Join(tmpDir, "dh.pem")

	// Generate DH parameters (this is SLOW - 30s+ for 2048-bit, minutes for 4096-bit)
	cmd := execCommandWithoutSudo("openssl", "dhparam", "-out", dhPath, strconv.Itoa(keySize))
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate DH parameters: %v", err),
		}
	}

	// Read DH parameters
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	dhPEM, err := os.ReadFile(dhPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read DH parameters: %v", err),
		}
	}

	logger.Info("DH parameters generated successfully (size: %d)", keySize)

	// Return DH parameters for Gateway to store
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"dh_params": string(dhPEM),
			"key_size":  keySize,
		},
	}
}

// ============================================================================
// TODO-4.3.4: Generate OpenVPN TLS-Auth Key
// ============================================================================

// generateOpenVPNTLSAuthCommand generates TLS-Auth key
func (w *WebSocketAgent) generateOpenVPNTLSAuthCommand(args map[string]interface{}) *CommandResult {
	logger.Info("Generating TLS-Auth key...")

	// Create temporary directory
	tmpDir, err := os.MkdirTemp("", "openvpn-tlsauth-*")
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create temp dir: %v", err),
		}
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	taKeyPath := filepath.Join(tmpDir, "ta.key")

	// Generate TLS-Auth key using openvpn --genkey
	cmd := execCommandWithoutSudo("openvpn", "--genkey", "secret", taKeyPath)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate TLS-Auth key: %v", err),
		}
	}

	// Read TLS-Auth key
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	taKey, err := os.ReadFile(taKeyPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read TLS-Auth key: %v", err),
		}
	}

	logger.Info("TLS-Auth key generated successfully")

	// Return TLS-Auth key for Gateway to store
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"tls_auth_key": string(taKey),
		},
	}
}

// ============================================================================
// TODO-4.3.5: Generate OpenVPN TLS-Crypt-v2 Server Key
// ============================================================================

// openvpnTLSCryptV2Supported reports whether the locally installed openvpn is
// >= 2.5 (the first release supporting tls-crypt-v2), returning the detected
// version line for diagnostics. openvpn --version exits non-zero by design, so
// the output is used regardless of the exit status.
func openvpnTLSCryptV2Supported() (bool, string) {
	out, _ := execCommand("openvpn", "--version").CombinedOutput()
	verLine := ""
	for _, ln := range strings.Split(string(out), "\n") {
		if strings.Contains(ln, "OpenVPN") {
			verLine = strings.TrimSpace(ln)
			break
		}
	}
	fields := strings.Fields(verLine)
	if len(fields) < 2 {
		return false, verLine
	}
	// fields[1] is the version token, e.g. "2.7_rc3" or "2.4.7".
	parts := strings.SplitN(fields[1], ".", 2)
	major := leadingDigits(parts[0])
	minor := 0
	if len(parts) > 1 {
		minor = leadingDigits(parts[1])
	}
	return major > 2 || (major == 2 && minor >= 5), verLine
}

// leadingDigits parses the leading run of digits in s (e.g. "7_rc3" -> 7),
// returning 0 when there is none.
func leadingDigits(s string) int {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0
	}
	n, _ := strconv.Atoi(s[:end])
	return n
}

// generateOpenVPNTLSCryptV2ServerCommand generates a tls-crypt-v2 server key.
// The server key is used both as the server config directive
// (tls-crypt-v2 <server.key>) and as the wrapping key from which per-client
// keys are derived (openvpn --tls-crypt-v2 <server.key> --genkey tls-crypt-v2-client ...).
func (w *WebSocketAgent) generateOpenVPNTLSCryptV2ServerCommand(args map[string]interface{}) *CommandResult {
	logger.Info("Generating TLS-Crypt-v2 server key...")

	// Guard: tls-crypt-v2 needs openvpn >= 2.5. Fail with a clear, actionable
	// message instead of a cryptic "unrecognized option" from an old binary.
	if ok, ver := openvpnTLSCryptV2Supported(); !ok {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("OpenVPN does not support tls-crypt-v2 (requires 2.5+); detected %q. Use tls-crypt or tls-auth instead.", ver),
		}
	}

	// Create temporary directory
	tmpDir, err := os.MkdirTemp("", "openvpn-tlscryptv2-*")
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create temp dir: %v", err),
		}
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	serverKeyPath := filepath.Join(tmpDir, "tls-crypt-v2-server.key")

	// Generate the server key using openvpn --genkey tls-crypt-v2-server
	cmd := execCommand("openvpn", "--genkey", "tls-crypt-v2-server", serverKeyPath)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate TLS-Crypt-v2 server key: %v", err),
		}
	}

	// The genkey runs via sudo on a non-root agent, so the key file is owned by
	// root; read it back with the same privilege. readFileWithSudo is
	// sudo-optional (execCommand runs a plain cat when the agent is already root).
	serverKey, err := readFileWithSudo(serverKeyPath)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to read TLS-Crypt-v2 server key: %v", err),
		}
	}

	logger.Info("TLS-Crypt-v2 server key generated successfully")

	// Return the server key for the Gateway to store
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"tls_crypt_v2_server_key": string(serverKey),
		},
	}
}

// generateTLSCryptV2ClientKey wraps the given tls-crypt-v2 server key into a
// fresh per-client key. Returns the client key PEM block. Used by the client
// certificate handler when the interface is in tls-crypt-v2 mode.
func generateTLSCryptV2ClientKey(serverKey string) (string, error) {
	tmpDir, err := os.MkdirTemp("", "openvpn-tlscryptv2-client-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	serverKeyPath := filepath.Join(tmpDir, "tls-crypt-v2-server.key")
	clientKeyPath := filepath.Join(tmpDir, "tls-crypt-v2-client.key")

	if err := os.WriteFile(serverKeyPath, []byte(serverKey), 0600); err != nil {
		return "", fmt.Errorf("failed to write server key: %v", err)
	}

	// openvpn --tls-crypt-v2 <server.key> --genkey tls-crypt-v2-client <client.key>
	cmd := execCommand("openvpn", "--tls-crypt-v2", serverKeyPath, "--genkey", "tls-crypt-v2-client", clientKeyPath)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to generate TLS-Crypt-v2 client key: %v", err)
	}

	// Read the root-owned output with the same privilege (sudo-optional: runs a
	// plain cat when the agent is already root).
	clientKey, err := readFileWithSudo(clientKeyPath)
	if err != nil {
		return "", fmt.Errorf("failed to read TLS-Crypt-v2 client key: %v", err)
	}

	return string(clientKey), nil
}

// generateOpenVPNTLSCryptV2ClientCommand wraps the interface's tls-crypt-v2
// server (wrapping) key into a fresh per-client key. Used to re-key EXISTING
// clients when an interface is switched INTO tls-crypt-v2 mode (the per-client
// key is otherwise only generated during client-create). Reads
// tls_crypt_v2_server_key from args and returns the derived client key.
func (w *WebSocketAgent) generateOpenVPNTLSCryptV2ClientCommand(args map[string]interface{}) *CommandResult {
	serverKey, _ := args["tls_crypt_v2_server_key"].(string)
	if serverKey == "" {
		return &CommandResult{
			Success: false,
			Error:   "tls_crypt_v2_server_key is required",
		}
	}

	clientKey, err := generateTLSCryptV2ClientKey(serverKey)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to generate TLS-Crypt-v2 client key: %v", err),
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"tls_crypt_v2_client_key": clientKey,
		},
	}
}

// ============================================================================
// Deploy PKI (migrated / digital-twin clone interfaces)
// ============================================================================

// deployOpenVPNPKICommand writes gateway-supplied PKI material to disk at
// the standard GetPKIPaths locations for an interface. OpenVPN agents
// otherwise only ever GENERATE their own PKI — there is no other import
// path — so a migrated or digital-twin clone interface, whose PKI lives
// only in the gateway DB, depends on this command to get its CA, server
// cert/key, DH params, TLS-Auth key and CRL onto a fresh agent. Once the
// files are present, openvpn_create_interface with use_existing_ca=true
// succeeds. Mirrors the IPSec ipsec_load_cert/ipsec_load_key pattern.
func (w *WebSocketAgent) deployOpenVPNPKICommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	if interfaceName == "" {
		return &CommandResult{Success: false, Error: "interface_name is required"}
	}
	if !isValidInterfaceName(interfaceName) {
		return &CommandResult{Success: false, Error: "invalid interface name"}
	}

	caCert, _ := args["ca_cert"].(string)
	serverCert, _ := args["server_cert"].(string)
	serverKey, _ := args["server_key"].(string)
	if caCert == "" || serverCert == "" || serverKey == "" {
		return &CommandResult{Success: false, Error: "ca_cert, server_cert and server_key are required"}
	}
	caKey, _ := args["ca_key"].(string)
	dhParams, _ := args["dh_params"].(string)
	tlsAuthKey, _ := args["tls_auth_key"].(string)
	crl, _ := args["crl"].(string)
	// tls-crypt-v2 server (wrapping) key for a cloned/migrated v2 interface.
	// The clone reuses the SAME server key as the source, so existing client
	// v2 keys stay valid — we only have to land the server key on disk.
	tlsCryptV2ServerKey, _ := args["tls_crypt_v2_server_key"].(string)

	paths := GetPKIPaths(interfaceName)
	if err := createPKIDirectory(paths.BaseDir); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to create PKI directory: %v", err)}
	}

	// Optional material is skipped when empty rather than written blank.
	write := func(path, content string) error {
		if content == "" {
			return nil
		}
		return writeFileWithSudo(path, []byte(content), 0600)
	}
	for _, f := range []struct{ path, content string }{
		{paths.CACertPath, caCert},
		{paths.CAKeyPath, caKey},
		{paths.ServerCertPath, serverCert},
		{paths.ServerKeyPath, serverKey},
		{paths.DHParamsPath, dhParams},
		{paths.TLSAuthKeyPath, tlsAuthKey},
		{paths.TLSCryptV2ServerKeyPath, tlsCryptV2ServerKey},
		{paths.CRLPath, crl},
	} {
		if err := write(f.path, f.content); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("failed to write %s: %v", f.path, err)}
		}
	}

	// The server config references crl-verify; if no CRL was supplied but
	// the CA key is present, mint a fresh empty CRL so OpenVPN can start.
	if crl == "" && caKey != "" {
		if err := generateCRL(paths); err != nil {
			logger.Warning("OpenVPN deploy PKI: CRL generation failed for %s: %v", interfaceName, err)
		}
	}

	logger.Info("OpenVPN PKI deployed to disk for interface %s", interfaceName)

	// Writing the material to disk is NOT the same as putting it into effect.
	// OpenVPN reads its PKI exactly once, at process start, and never re-reads it,
	// so a RUNNING server keeps serving the superseded material from memory. The
	// failure that causes is brutally deceptive: every freshly generated client
	// profile carries the new material and cannot complete the tls-auth handshake
	// ("TLS Error: cannot locate HMAC in incoming packet"), while profiles cached
	// from before the rotation keep working -- and every on-disk check looks clean,
	// because the disk IS correct; only the process is stale. Returning success here
	// without restarting would report success for work that has no effect on the
	// running server.
	//
	// IPSec already gets this right (ipsecLoadCertCommand runs `swanctl --load-creds`
	// and fails loudly if the reload fails); charon can reload credentials live,
	// OpenVPN cannot, so here it takes a restart. Only a running service needs one --
	// a stopped one reads the new material when it is next started.
	restarted := false
	if isOpenVPNServiceRunning(interfaceName) {
		serviceName := fmt.Sprintf("openvpn-server@%s", interfaceName)
		cmd := execCommand("systemctl", "restart", serviceName)
		if output, err := cmd.CombinedOutput(); err != nil {
			return &CommandResult{
				Success: false,
				Error: fmt.Sprintf(
					"PKI written for %s but restarting %s failed, so the server is still serving the PREVIOUS key material and new client profiles cannot connect: %v - %s",
					interfaceName, serviceName, err, string(output)),
			}
		}
		restarted = true
		logger.Info("OpenVPN PKI activated for %s: restarted %s", interfaceName, serviceName)
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"interface_name": interfaceName,
			// Whether the new material is actually LIVE, or merely on disk awaiting
			// the next start. The caller must not read Success alone as "in effect".
			"restarted": restarted,
		},
	}
}

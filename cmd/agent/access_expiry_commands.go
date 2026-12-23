package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// openvpnManagementPortForInterface reads the management port out of the interface's
// server config. The port is not something the gateway can tell us: it is assigned per
// interface in the generated .conf, and the running server is the only authority on it.
func openvpnManagementPortForInterface(interfaceName string) (int, error) {
	confPath := fmt.Sprintf("/etc/openvpn/server/%s.conf", interfaceName)

	// The config is written by the agent under sudo and is root-owned.
	data, err := readFileWithSudo(confPath)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", confPath, err)
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		fields := strings.Fields(strings.TrimSpace(scanner.Text()))
		// "management <address> <port>"
		if len(fields) >= 3 && fields[0] == "management" {
			port, convErr := strconv.Atoi(fields[2])
			if convErr != nil {
				return 0, fmt.Errorf("management port %q in %s is not a number", fields[2], confPath)
			}
			return port, nil
		}
	}

	return 0, fmt.Errorf("no management directive in %s -- the interface cannot be controlled at runtime", confPath)
}

// isOpenVPNClientNotConnected reports whether a kill failed only because the client was
// not connected in the first place.
//
// The management interface answers `kill <cn>` for an absent client with
// "ERROR: common name '<cn>' not found". For access expiry that is the DESIRED end
// state, not a failure -- so it must be reported as success, or the gateway would
// refuse to mark a grant revoked that is in fact already gone. Any other error is real.
func isOpenVPNClientNotConnected(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "not found")
}

// Access-expiry revocation.
//
// The gateway's PeerExpiryWorker dispatches openvpn_kill_client and ipsec_terminate_sa
// when a time-limited access grant runs out. NEITHER COMMAND HAD A HANDLER: both fell
// through executeCommand's switch to the default branch and came back as "Unknown
// command". The worker logged that at Warning and then marked the row disconnected
// anyway (peer_expiry_worker.go). So an expired OpenVPN or IPSec grant was recorded as
// revoked in the database while the live session kept running -- indefinitely. Only the
// WireGuard path (remove_wireguard_peer) ever actually revoked anything.
//
// Both capabilities already existed on the agent; only the handlers were missing:
//   - OpenVPNManagementClient.KillClient(cn) speaks the management interface
//   - terminateConnection(ike, child, force) drives swanctl
//
// These handlers wire the commands to those, and -- crucially -- report failure
// truthfully, so the gateway can refuse to mark a session revoked that is still up.

// killOpenVPNClientCommand disconnects a single OpenVPN client by common name.
//
// Args: interface_name (the OpenVPN server interface), client_name (the certificate CN).
func (w *WebSocketAgent) killOpenVPNClientCommand(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface_name"].(string)
	clientName, _ := args["client_name"].(string)

	if interfaceName == "" {
		return &CommandResult{Success: false, Error: "interface_name is required"}
	}
	if clientName == "" {
		return &CommandResult{Success: false, Error: "client_name is required"}
	}

	managementPort, err := openvpnManagementPortForInterface(interfaceName)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("cannot reach the management interface of %s: %v", interfaceName, err),
		}
	}

	mgmt := NewOpenVPNManagementClient("127.0.0.1", managementPort, "")
	if err := mgmt.Connect(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("management interface of %s unreachable on port %d: %v", interfaceName, managementPort, err),
		}
	}
	defer func() { _ = mgmt.Close() }()

	if err := mgmt.KillClient(clientName); err != nil {
		// A client that is not connected is not a failure to revoke: the session we
		// were told to end is already gone, which is exactly the end state the caller
		// wants. Anything else is a real failure and must not be reported as success.
		if isOpenVPNClientNotConnected(err) {
			logger.Info("OpenVPN client %s is not connected on %s; nothing to revoke", clientName, interfaceName)
			return &CommandResult{
				Success: true,
				Result:  map[string]interface{}{"status": "not_connected", "client_name": clientName},
			}
		}
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to kill OpenVPN client %s on %s: %v", clientName, interfaceName, err),
		}
	}

	logger.Info("Ended the session of OpenVPN client %s on %s", clientName, interfaceName)
	return &CommandResult{
		Success: true,
		Result:  map[string]interface{}{"status": "killed", "client_name": clientName},
	}
}

// terminateIPSecSACommand tears down the IKE SA of a single IPSec connection.
//
// Args: connection_name (the swanctl connection / IKE SA name).
func (w *WebSocketAgent) terminateIPSecSACommand(args map[string]interface{}) *CommandResult {
	connectionName, _ := args["connection_name"].(string)
	if connectionName == "" {
		return &CommandResult{Success: false, Error: "connection_name is required"}
	}

	// force=true: an expired grant must go down now, not after a graceful rekey.
	// child="" terminates the whole IKE SA, which is what expiry means -- not one
	// child of a session that otherwise stays up.
	if err := terminateConnection(connectionName, "", true); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to terminate IPSec SA %s: %v", connectionName, err),
		}
	}

	logger.Info("Revoked expired IPSec connection %s", connectionName)
	return &CommandResult{
		Success: true,
		Result:  map[string]interface{}{"status": "terminated", "connection_name": connectionName},
	}
}

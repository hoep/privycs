package main

import (
	"errors"
	"fmt"
)

// errRecoveryRunning means that exits are being started or repaired right now.
var errRecoveryRunning = errors.New("exits are already being started or repaired on this site")

// recoverOverlayExitCommand restarts one exit of this site that the gateway
// reports as offline. args: exit_type ("wireguard" or "openvpn"), exit_name.
func (w *WebSocketAgent) recoverOverlayExitCommand(args map[string]interface{}) *CommandResult {
	exitType, _ := args["exit_type"].(string)
	name, _ := args["exit_name"].(string)
	if name == "" {
		return &CommandResult{Success: false, Error: "exit_name is required"}
	}

	var err error
	switch {
	case exitType == "wireguard" && w.overlayHealthRecovery != nil:
		err = w.overlayHealthRecovery.RecoverOne(name)
	case exitType == "openvpn" && w.ovpnOverlayHealthRecovery != nil:
		err = w.ovpnOverlayHealthRecovery.RecoverOne(name)
	default:
		err = fmt.Errorf("cannot recover exits of type %q", exitType)
	}
	if err != nil {
		return &CommandResult{Success: false, Error: err.Error()}
	}
	return &CommandResult{Success: true, Result: map[string]interface{}{"exit_name": name}}
}

// RecoverOne restarts one WireGuard exit, unless it carries traffic again.
func (r *OverlayHealthRecovery) RecoverOne(name string) error {
	entry, ok := r.state.GetNamespace(name)
	if !ok {
		return fmt.Errorf("exit %s is not known on this site", name)
	}
	if !entry.Autostart {
		return fmt.Errorf("exit %s is switched off", name)
	}
	if !r.cycle.TryLock() {
		return errRecoveryRunning
	}
	defer r.cycle.Unlock()

	if IsWireGuardRunningInNamespace(name) && r.checkConnectivity(name) {
		entry.Status, entry.LastError, entry.RetryCount = "active", "", 0
		return nil
	}
	if r.recoverUnhealthyNamespaces([]unhealthyEntry{{entry, "requested by the gateway"}}) == 0 {
		return errors.New(entry.LastError)
	}
	r.syncHealthStatusToGateway()
	return nil
}

// RecoverOne restarts one OpenVPN exit, unless it carries traffic again.
func (r *OvpnOverlayHealthRecovery) RecoverOne(name string) error {
	entry, ok := r.state.GetExit(name)
	if !ok {
		return fmt.Errorf("exit %s is not known on this site", name)
	}
	if !entry.Autostart {
		return fmt.Errorf("exit %s is switched off", name)
	}
	if r.startup != nil {
		if !r.startup.startMu.TryLock() {
			return errRecoveryRunning
		}
		defer r.startup.startMu.Unlock()
	}
	if !r.cycle.TryLock() {
		return errRecoveryRunning
	}
	defer r.cycle.Unlock()

	if r.checkConnectivity(name) { // also checks that the tunnel is up
		entry.Status, entry.LastError, entry.RetryCount = "active", "", 0
		return nil
	}
	if r.recoverUnhealthyExits([]ovpnUnhealthyEntry{{entry, "requested by the gateway"}}) == 0 {
		return errors.New(entry.LastError)
	}
	r.syncHealthStatusToGateway()
	return nil
}

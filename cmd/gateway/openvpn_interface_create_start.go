package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// agentCommandFunc sends one command to an agent and waits for its answer;
// Gateway.SendCommandAndWait in production.
type agentCommandFunc func(agentID, command string, args map[string]interface{}, timeout time.Duration) (map[string]interface{}, error)

// openvpnStatusSetter persists an interface's status; the OpenVPN interfaces
// repository in production.
type openvpnStatusSetter interface {
	UpdateStatus(ctx context.Context, id int, status string, processID *int) error
}

// bringUpNewOpenVPNInterface starts a newly created OpenVPN interface and
// enables its unit for boot, for an interface created with autostart.
//
// openvpn_create_interface only writes the configuration. Before this, the
// wizard's "start with the system" (on by default) was not even stored: the
// server stayed stopped and did not come back after a reboot, unlike a
// WireGuard interface, which runs right after it is created. The clone path
// learned the same lesson (interface_migration_openvpn.go).
//
// The interface exists whatever this returns; an error says which step failed
// so the caller can tell the operator that it still has to be started.
func bringUpNewOpenVPNInterface(ctx context.Context, send agentCommandFunc, repo openvpnStatusSetter, created *OpenVPNInterface) error {
	name := created.InterfaceName
	if _, err := send(created.AgentID, "openvpn_start", map[string]interface{}{
		"interface_name": name,
	}, 30*time.Second); err != nil {
		return fmt.Errorf("the interface was created but could not be started: %w", err)
	}
	created.Status = "active"
	if err := repo.UpdateStatus(ctx, created.ID, "active", nil); err != nil {
		logger.Warning("OpenVPN %s started, but its status was not saved: %v", name, err)
	}

	if _, err := send(created.AgentID, "openvpn_set_autostart", map[string]interface{}{
		"interface_name": name,
		"autostart":      true,
	}, 30*time.Second); err != nil {
		return fmt.Errorf("the interface is running but was not enabled to start at boot: %w", err)
	}
	return nil
}

// openvpnCreateResponse is the created interface, plus a warning when it was
// created but could not be started or enabled for boot. The interface is
// still returned with 201: it exists, and a retry would fail on its name.
func openvpnCreateResponse(iface OpenVPNInterfaceResponse, warning string) interface{} {
	return createResponseWithWarning(iface, warning)
}

// createResponseWithWarning returns a created interface's response body,
// with a "warning" field added when warning is not empty.
func createResponseWithWarning(iface interface{}, warning string) interface{} {
	if warning == "" {
		return iface
	}
	raw, err := json.Marshal(iface)
	if err != nil {
		return iface
	}
	var body map[string]interface{}
	if err := json.Unmarshal(raw, &body); err != nil {
		return iface
	}
	body["warning"] = warning
	return body
}

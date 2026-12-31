package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
)

// errIPSecSiteOffline: the interface's site is not connected.
var errIPSecSiteOffline = errors.New("the site is offline")

// ipsecStartSendError: the site did not answer the start command.
type ipsecStartSendError struct{ err error }

func (e *ipsecStartSendError) Error() string { return "the site did not answer: " + e.err.Error() }
func (e *ipsecStartSendError) Unwrap() error { return e.err }

// ipsecStartRefusedError: the site answered that it could not load the
// connection; reason is the site's own message.
type ipsecStartRefusedError struct{ reason string }

func (e *ipsecStartRefusedError) Error() string { return "the site refused it: " + e.reason }

// startIPSecInterfaceOnSite writes an IPsec interface's connection on its
// site, loads it, and records it as running. The "Start" button and the
// create of an interface with autostart both use it, so a new interface runs
// with exactly the configuration a manual start would deploy.
//
// id is the interface's ID (the one in the request URL for a start).
func (g *Gateway) startIPSecInterfaceOnSite(ctx context.Context, existing *IPSecInterface, id int) error {
	agent := g.GetAgentByID(existing.AgentID)
	if agent == nil {
		return errIPSecSiteOffline
	}

	// Not while another full configuration of it is on its way.
	defer lockIPSecDeploy(id)()

	// Build the full ipsec_start_interface payload. Shared with the
	// digital-twin deploy path (deployIPSecInterfaceToAgent) so a cloned
	// interface renders a byte-identical, working swanctl config.
	startData, err := g.buildIPSecStartPayload(ctx, existing, id)
	if err != nil {
		return fmt.Errorf("build configuration of %s: %w", existing.InterfaceName, err)
	}

	msg := GatewayMessage{
		Type:      "ipsec_start_interface",
		AgentID:   existing.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      startData,
	}

	logger.Info("Sending ipsec_start_interface command for interface %s (eap: %v)", existing.InterfaceName, existing.EAPEnabled)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Failed to start IPSec interface on agent: %v", err)
		return &ipsecStartSendError{err: err}
	}

	if resp != nil && resp.Data != nil {
		if success, _ := resp.Data["success"].(bool); !success {
			errMsg, _ := resp.Data["error"].(string)
			logger.Error("Agent reported failure: %s", errMsg)
			return &ipsecStartRefusedError{reason: errMsg}
		}
	}

	// Update status in database to 'active' AND is_running=true.
	// Without is_running the dashboard shows "not running" even though
	// swanctl has the connection loaded — observed for overlay_clients
	// shields where the API returned success but the DB flag stayed
	// false (mirror of the deployIPSecToAgent pattern in the
	// migration-service).
	if err := g.updateIPSecInterfaceStatus(ctx, id, "active"); err != nil {
		logger.Warning("Failed to update interface status: %v", err)
	}
	if _, err := g.dbManager.GetDB().ExecContext(ctx,
		`UPDATE ipsec_interfaces SET is_running = true, updated_at = NOW() WHERE id = $1`,
		id); err != nil {
		logger.Warning("Failed to set is_running=true for IPSec interface %d: %v", id, err)
	}
	return nil
}

// ipsecCreateStartWarning starts a newly created IPsec interface when it was
// created with autostart and returns the warning for the response when that
// failed ("" when it was started or autostart is off).
//
// Before, an interface created with autostart stayed unloaded with no
// configuration on the site until someone pressed Start, and so did not come
// up after a reboot either, unlike WireGuard and OpenVPN interfaces, which
// run right after they are created. Without autostart it is still only
// stored, as the operator asked.
func (g *Gateway) ipsecCreateStartWarning(ctx context.Context, created *IPSecInterface, autostart bool) string {
	if !autostart {
		return ""
	}
	if err := g.startIPSecInterfaceOnSite(ctx, created, created.ID); err != nil {
		logger.Warning("IPSec %s created but not started: %v", created.InterfaceName, err)
		return fmt.Sprintf("the interface was created but could not be started (%v); start it from the interfaces list", err)
	}
	return ""
}

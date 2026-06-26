package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// ============================================================================
// OpenVPN Interface Control API Handlers
// ============================================================================

// openvpnControlContext holds common context for control operations
type openvpnControlContext struct {
	InterfaceID   int
	Interface     *OpenVPNInterface
	Agent         *AgentConnection
	Repository    *OpenVPNInterfacesRepository
	CommandType   string
	SuccessStatus string
}

// prepareOpenVPNControlContext extracts and validates common control operation parameters
func (g *Gateway) prepareOpenVPNControlContext(w http.ResponseWriter, r *http.Request, commandType string) (*openvpnControlContext, bool) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return nil, false
	}

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return nil, false
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return nil, false
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return nil, false
	}

	return &openvpnControlContext{
		InterfaceID: id,
		Interface:   iface,
		Agent:       agent,
		Repository:  repo,
		CommandType: commandType,
	}, true
}

// sendOpenVPNControlCommand sends a control command to the agent asynchronously
func (g *Gateway) sendOpenVPNControlCommand(ctx *openvpnControlContext, data map[string]interface{}) {
	msg := GatewayMessage{
		Type:      ctx.CommandType,
		AgentID:   ctx.Interface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      data,
	}

	go func() {
		if err := ctx.Agent.SendMessage(msg); err != nil {
			logger.Error("Failed to send %s command to agent: %v", ctx.CommandType, err)
		}
	}()
}

// updateOpenVPNInterfaceStatus updates the interface status in database
func (g *Gateway) updateOpenVPNInterfaceStatus(ctx context.Context, repo *OpenVPNInterfacesRepository, id int, status string) {
	if err := repo.UpdateStatus(ctx, id, status, nil); err != nil {
		logger.Error("Failed to update interface status: %v", err)
	}
}

// HandleStartOpenVPNInterface starts an OpenVPN interface.
// POST /api/v1/openvpn/interfaces/{id}/start
func (g *Gateway) HandleStartOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_start")
	if !ok {
		return
	}

	g.sendOpenVPNControlCommand(ctx, map[string]interface{}{
		"interface_name": ctx.Interface.InterfaceName,
	})

	g.updateOpenVPNInterfaceStatus(r.Context(), ctx.Repository, ctx.InterfaceID, "active")
	g.logOpenVPNControlEvent(ctx.Interface.AgentID, ctx.Interface.InterfaceName, "start", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface started successfully",
	})
}

// HandleStopOpenVPNInterface stops an OpenVPN interface.
// POST /api/v1/openvpn/interfaces/{id}/stop
func (g *Gateway) HandleStopOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_stop")
	if !ok {
		return
	}

	g.sendOpenVPNControlCommand(ctx, map[string]interface{}{
		"interface_name": ctx.Interface.InterfaceName,
	})

	g.updateOpenVPNInterfaceStatus(r.Context(), ctx.Repository, ctx.InterfaceID, "inactive")
	g.logOpenVPNControlEvent(ctx.Interface.AgentID, ctx.Interface.InterfaceName, "stop", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface stopped successfully",
	})
}

// HandleRestartOpenVPNInterface restarts an OpenVPN interface.
// POST /api/v1/openvpn/interfaces/{id}/restart
func (g *Gateway) HandleRestartOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_restart")
	if !ok {
		return
	}

	g.sendOpenVPNControlCommand(ctx, map[string]interface{}{
		"interface_name": ctx.Interface.InterfaceName,
	})

	g.updateOpenVPNInterfaceStatus(r.Context(), ctx.Repository, ctx.InterfaceID, "active")
	g.logOpenVPNControlEvent(ctx.Interface.AgentID, ctx.Interface.InterfaceName, "restart", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface restarted successfully",
	})
}

// HandleReloadOpenVPNInterface reloads an OpenVPN interface configuration.
// POST /api/v1/openvpn/interfaces/{id}/reload
func (g *Gateway) HandleReloadOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_reload")
	if !ok {
		return
	}

	g.sendOpenVPNControlCommand(ctx, map[string]interface{}{
		"interface_name": ctx.Interface.InterfaceName,
	})

	g.logOpenVPNControlEvent(ctx.Interface.AgentID, ctx.Interface.InterfaceName, "reload", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Interface configuration reloaded successfully",
	})
}

// HandleGetOpenVPNInterfaceStatus returns the current status of an OpenVPN interface.
// GET /api/v1/openvpn/interfaces/{id}/status
func (g *Gateway) HandleGetOpenVPNInterfaceStatus(w http.ResponseWriter, r *http.Request) {
	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_status")
	if !ok {
		return
	}

	msg := GatewayMessage{
		Type:      ctx.CommandType,
		AgentID:   ctx.Interface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data:      map[string]interface{}{"interface_name": ctx.Interface.InterfaceName},
	}

	response, err := g.sendCommandWithTimeout(ctx.Agent, msg, 10*time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get interface status", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response.Data)
}

// HandleSetOpenVPNAutostart enables or disables autostart for an OpenVPN interface.
// PUT /api/v1/openvpn/interfaces/{id}/autostart
func (g *Gateway) HandleSetOpenVPNAutostart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Autostart bool `json:"autostart"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	ctx, ok := g.prepareOpenVPNControlContext(w, r, "openvpn_set_autostart")
	if !ok {
		return
	}

	// Send command to agent and WAIT for response
	responseChan, requestID, err := g.sendAgentCommand(ctx.Agent, "openvpn_set_autostart", map[string]interface{}{
		"interface_name": ctx.Interface.InterfaceName,
		"autostart":      req.Autostart,
	})

	if err != nil {
		logger.Error("Failed to send autostart command to agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", nil)
		return
	}

	// Wait for response with timeout
	select {
	case response := <-responseChan:
		g.cleanupPendingCommand(requestID, responseChan)

		if response == nil {
			logger.Error("No response received from agent for autostart command")
			respondWithError(w, http.StatusGatewayTimeout, "Agent did not respond", nil)
			return
		}

		// Check if command was successful
		success, _ := response.Data["success"].(bool)
		if !success {
			errorMsg, _ := response.Data["error"].(string)
			logger.Error("Agent failed to set autostart: %s", errorMsg)
			w.Header().Set("Content-Type", "application/json")
			g.respondJSON(w, map[string]interface{}{
				"success": false,
				"error":   errorMsg,
			})
			return
		}

		// SUCCESS: Update database with actual systemd status
		systemdEnabled, _ := response.Data["result"].(map[string]interface{})["systemd_enabled"].(bool)

		if err := ctx.Repository.SetAutostart(r.Context(), ctx.InterfaceID, systemdEnabled); err != nil {
			logger.Error("Failed to update autostart in database: %v", err)
		}

		g.logOpenVPNControlEvent(ctx.Interface.AgentID, ctx.Interface.InterfaceName, "set_autostart", r, true, "")

		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success":        true,
			"message":        "Autostart setting updated successfully",
			"autostart":      systemdEnabled,
			"systemd_status": systemdEnabled,
		})

	case <-time.After(10 * time.Second):
		g.cleanupPendingCommand(requestID, responseChan)
		logger.Error("Timeout waiting for agent response on autostart command")
		respondWithError(w, http.StatusGatewayTimeout, "Timeout waiting for agent response", nil)
	}
}

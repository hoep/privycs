package main

import (
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// MTURecommendation calculates the optimal MTU values for an interface
type MTURecommendation struct {
	InterfaceName     string `json:"interface_name"`
	InterfaceRole     string `json:"interface_role"`
	CurrentMTU        int    `json:"current_mtu"`
	RecommendedMTU    int    `json:"recommended_mtu"`
	ClientMTU         int    `json:"client_mtu"`
	Explanation       string `json:"explanation"`
	NeedsFix          bool   `json:"needs_fix"`
	EncapsulationInfo string `json:"encapsulation_info"`
}

// HandleMTURecommendations returns MTU recommendations for all interfaces of an agent
func (g *Gateway) HandleMTURecommendations(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	db := g.connectionPool.GetDB()

	var recs []MTURecommendation

	// WireGuard interfaces
	wgRows, err := db.QueryContext(r.Context(), `SELECT interface_name, interface_role, COALESCE(mtu, 1420) FROM wireguard_interfaces WHERE agent_id = $1 ORDER BY interface_name`, agentID)
	if err == nil {
		for wgRows.Next() {
			var name, role string
			var mtu int
			_ = wgRows.Scan(&name, &role, &mtu)
			rec := calculateMTURecommendation(name, role, mtu, "wireguard")
			recs = append(recs, rec)
		}
		_ = wgRows.Close()
	}

	// OpenVPN interfaces
	ovpnRows, err := db.QueryContext(r.Context(), `SELECT interface_name, interface_role FROM openvpn_interfaces WHERE agent_id = $1 ORDER BY interface_name`, agentID)
	if err == nil {
		for ovpnRows.Next() {
			var name, role string
			_ = ovpnRows.Scan(&name, &role)
			mtu := 1420
			if role == "overlay_clients" {
				mtu = 1320
			}
			rec := calculateMTURecommendation(name, role, mtu, "openvpn")
			recs = append(recs, rec)
		}
		_ = ovpnRows.Close()
	}

	// IPSec interfaces
	ipsecRows, err := db.QueryContext(r.Context(), `SELECT interface_name, interface_role FROM ipsec_interfaces WHERE agent_id = $1 ORDER BY interface_name`, agentID)
	if err == nil {
		for ipsecRows.Next() {
			var name, role string
			_ = ipsecRows.Scan(&name, &role)
			mtu := 1400
			if role == "overlay_clients" {
				mtu = 1320
			}
			rec := calculateMTURecommendation(name, role, mtu, "ipsec")
			recs = append(recs, rec)
		}
		_ = ipsecRows.Close()
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":         true,
		"recommendations": recs,
	})
}

func calculateMTURecommendation(name, role string, currentMTU int, protocol string) MTURecommendation {
	rec := MTURecommendation{
		InterfaceName: name,
		InterfaceRole: role,
		CurrentMTU:    currentMTU,
	}

	switch {
	case role == "overlay_clients" && protocol == "wireguard":
		rec.RecommendedMTU = 1420
		rec.ClientMTU = 1340
		rec.EncapsulationInfo = "Double encapsulation (Client WG + Provider WG)"
		rec.Explanation = "Shielded WireGuard: Client MTU 1340 (1500 - 60 outer WG - 60 inner WG - 40 safety). Server MTU 1420."

	case role == "overlay_clients" && protocol == "openvpn":
		rec.RecommendedMTU = 1320
		rec.ClientMTU = 1320
		rec.EncapsulationInfo = "Double encapsulation (Client OVPN + Provider WG)"
		rec.Explanation = "Shielded OpenVPN: tun-mtu 1320, mssfix 1280 (1500 - 60 WG exit - 70 OpenVPN/TLS - 50 safety)."

	case role == "overlay_clients" && protocol == "ipsec":
		rec.RecommendedMTU = 1320
		rec.ClientMTU = 1320
		rec.EncapsulationInfo = "Double encapsulation (Client IPSec + Provider WG)"
		rec.Explanation = "Shielded IPSec: MTU 1320 (1500 - 60 WG exit - 80 ESP/IKE - 40 safety). Namespace veth MTU 1400."

	case role == "overlay_providers":
		rec.RecommendedMTU = 1420
		rec.ClientMTU = 0
		rec.EncapsulationInfo = "Provider tunnel (outbound to VPN provider)"
		rec.Explanation = "Provider tunnel: MTU 1420 (1500 - 80 WG overhead). No client config."

	case role == "routing":
		rec.RecommendedMTU = 1420
		rec.ClientMTU = 1420
		rec.EncapsulationInfo = fmt.Sprintf("Single encapsulation (site-to-site %s)", protocol)
		rec.Explanation = fmt.Sprintf("Site-to-site: MTU 1420. Both sides same MTU.")

	case protocol == "openvpn":
		rec.RecommendedMTU = 1420
		rec.ClientMTU = 1420
		rec.EncapsulationInfo = "Single encapsulation (OpenVPN tun)"
		rec.Explanation = "Standard OpenVPN: tun-mtu defaults to kernel MTU. No explicit tun-mtu needed for non-overlay."

	case protocol == "ipsec":
		rec.RecommendedMTU = 1400
		rec.ClientMTU = 1400
		rec.EncapsulationInfo = "Single encapsulation (IPSec ESP)"
		rec.Explanation = "Standard IPSec: MTU 1400 (1500 - ~100 ESP overhead including IV, padding, auth tag)."

	default: // WireGuard server/client
		rec.RecommendedMTU = 1420
		rec.ClientMTU = 1420
		rec.EncapsulationInfo = fmt.Sprintf("Single encapsulation (%s)", protocol)
		rec.Explanation = fmt.Sprintf("Standard %s: MTU 1420 (1500 - 80 overhead).", protocol)
	}

	rec.NeedsFix = currentMTU != rec.RecommendedMTU
	return rec
}

// HandleFixMTU updates the interface MTU in DB and on the agent
func (g *Gateway) HandleFixMTU(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req struct {
		InterfaceName string `json:"interface_name"`
		NewMTU        int    `json:"new_mtu"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request", nil)
		return
	}

	if req.NewMTU < 1280 || req.NewMTU > 1500 {
		respondWithError(w, http.StatusBadRequest, "MTU must be between 1280 and 1500", nil)
		return
	}

	db := g.connectionPool.GetDB()

	// Step 1: Update DB
	result, err := db.ExecContext(r.Context(), `UPDATE wireguard_interfaces SET mtu = $1, updated_at = NOW()
		WHERE agent_id = $2 AND interface_name = $3`,
		req.NewMTU, agentID, req.InterfaceName)
	if err != nil {
		logger.Info("[MTU Fix] DB update failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update database", nil)
		return
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	logger.Info("[MTU Fix] Updated %s on %s: MTU -> %d", req.InterfaceName, agentID, req.NewMTU)

	// Step 2: Tell agent to update .conf and restart interface
	// This ensures the .conf file matches the DB value
	// The next WireGuard sync will read the new MTU from .conf and confirm it
	agentResult, err := g.SendCommandAndWait(agentID, "update_interface_mtu", map[string]interface{}{
		"interface": req.InterfaceName,
		"mtu":       req.NewMTU,
	}, 30*time.Second)

	agentSuccess := false
	agentMsg := ""
	if err != nil {
		agentMsg = fmt.Sprintf("Agent command failed: %v", err)
		logger.Info("[MTU Fix] Agent command failed for %s: %v", agentID, err)
	} else if success, ok := agentResult["success"].(bool); ok && success {
		agentSuccess = true
		agentMsg = "Interface restarted with new MTU"
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":       true,
		"db_updated":    true,
		"agent_applied": agentSuccess,
		"agent_message": agentMsg,
		"new_mtu":       req.NewMTU,
	})
}

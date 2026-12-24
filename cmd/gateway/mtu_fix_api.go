package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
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
	mtuRepo := repository.NewMTUFixSQL(db)
	wgRows, err := mtuRepo.ListAgentWGInterfacesForMTURows(r.Context(), agentID)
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
	if err == nil {
		err = wgRows.Err()
	}
	if err != nil {
		logger.Error("Failed to load the WireGuard interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the WireGuard interfaces", nil)
		return
	}

	// OpenVPN interfaces
	ovpnRows, err := mtuRepo.ListAgentOpenVPNInterfacesForMTURows(r.Context(), agentID)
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
	if err == nil {
		err = ovpnRows.Err()
	}
	if err != nil {
		logger.Error("Failed to load the OpenVPN interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the OpenVPN interfaces", nil)
		return
	}

	// IPSec interfaces
	ipsecRows, err := mtuRepo.ListAgentIPSecInterfacesForMTURows(r.Context(), agentID)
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
	if err == nil {
		err = ipsecRows.Err()
	}
	if err != nil {
		logger.Error("Failed to load the IPSec interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the IPSec interfaces", nil)
		return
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
		rec.ClientMTU = services.RecommendedMTU("overlay_clients")
		rec.EncapsulationInfo = "Double encapsulation (Client WG + Provider WG)"
		rec.Explanation = "Shielded WireGuard: Client MTU 1280 (1500 - 60 outer WG - 60 inner WG, with margin for client lines below 1500). Server MTU 1420."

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
		rec.Explanation = "Site-to-site: MTU 1420. Both sides same MTU."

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

// HandleFixMTU changes the MTU of a WireGuard interface on the site, which
// restarts the interface, and stores it.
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

	exists, err := repository.NewMTUFixSQL(g.connectionPool.GetDB()).
		InterfaceExists(r.Context(), agentID, req.InterfaceName)
	if err != nil {
		logger.Error("[MTU Fix] cannot look up %s on %s: %v", req.InterfaceName, agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to look up the interface", nil)
		return
	}
	if !exists {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	// The site first: it owns the .conf, and its next report overwrites the
	// stored value. A value stored for a site that did not take it would be
	// shown as active and then silently disappear.
	if g.GetAgentByID(agentID) == nil {
		respondSiteOffline(w)
		return
	}
	result, err := g.SendCommandAndWait(agentID, "update_interface_mtu", map[string]interface{}{
		"interface": req.InterfaceName,
		"mtu":       req.NewMTU,
	}, 30*time.Second)
	if err == nil {
		if ok, _ := result["success"].(bool); !ok {
			err = errors.New("the site did not confirm the change")
		}
	}
	if err != nil {
		logger.Error("[MTU Fix] %s on %s: %v", req.InterfaceName, agentID, err)
		respondWithError(w, http.StatusBadGateway, "The MTU was not changed: "+err.Error(), nil)
		return
	}

	dbUpdated := true
	if _, err := repository.NewMTUFixSQL(g.connectionPool.GetDB()).
		UpdateInterfaceMTU(r.Context(), req.NewMTU, agentID, req.InterfaceName); err != nil {
		// The next report of the site brings the value.
		logger.Warning("[MTU Fix] %s on %s changed, but not stored: %v", req.InterfaceName, agentID, err)
		dbUpdated = false
	}
	logger.Info("[MTU Fix] Updated %s on %s: MTU -> %d", req.InterfaceName, agentID, req.NewMTU)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":       true,
		"db_updated":    dbUpdated,
		"agent_applied": true,
		"agent_message": "Interface restarted with new MTU",
		"new_mtu":       req.NewMTU,
	})
}

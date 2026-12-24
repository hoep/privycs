package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleDownloadUnifiedConnectionConfig handles GET /api/v1/vpn/connections/{protocol}/{id}/config
func (g *Gateway) HandleDownloadUnifiedConnectionConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid connection ID", nil)
		return
	}

	// Get connection
	conn, err := g.unifiedVPNRepo.GetConnection(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleDownloadUnifiedConnectionConfig get: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connection", nil)
		return
	}
	if conn == nil {
		respondWithError(w, http.StatusNotFound, "connection not found", nil)
		return
	}

	// Dispatch to protocol-specific config generation
	switch protocol {
	case "wireguard":
		g.downloadWireGuardPeerConfig(w, r, conn)
	case "openvpn":
		g.HandleDownloadOpenVPNClientConfig(w, r)
	case "ipsec":
		respondWithError(w, http.StatusBadRequest, "An IPSec client has one profile per platform, download it under /api/v1/ipsec/connections/{id}/profile/", nil)
	default:
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
	}
}

// downloadWireGuardPeerConfig returns the peer's complete configuration, the
// same as the download dialog and the portal.
func (g *Gateway) downloadWireGuardPeerConfig(w http.ResponseWriter, r *http.Request, conn *UnifiedVPNConnection) {
	cfg, _, cfgErr := g.buildPeerClientConfig(r.Context(), strconv.Itoa(conn.ID), r.Host)
	if cfgErr != nil {
		cfgErr.respond(w)
		return
	}
	config := renderWireGuardClientConf(cfg, conn.ConnectionName)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", conn.ConnectionName+".conf"))
	w.Header().Set("Content-Length", strconv.Itoa(len(config)))

	if _, err := w.Write([]byte(config)); err != nil {
		logger.Error("downloadWireGuardPeerConfig write: %v", err)
	}
}

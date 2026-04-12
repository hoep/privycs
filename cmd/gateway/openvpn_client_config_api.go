package main

import (
	"database/sql"
	"encoding/base64"
	"image/png"
	"log"
	"net/http"
	"strconv"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
	"github.com/gorilla/mux"
)

// ============================================================================
// OpenVPN Client Configuration API Handlers
// ============================================================================
// All configuration is generated from database data.
// Server address is resolved from agent_configurations.
// Private keys are decrypted using AgentKeyManager.
// ============================================================================

// HandleDownloadOpenVPNClientConfig downloads a client configuration file.
// GET /api/v1/openvpn/clients/{id}/config
func (g *Gateway) HandleDownloadOpenVPNClientConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", nil)
		return
	}

	// Create config generator
	configGen := NewOpenVPNConfigGenerator(g.dbManager.GetDB(), g.agentKeyManager)

	// Get client name for filename
	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client", nil)
		return
	}

	if client.CertificateRevoked {
		respondWithError(w, http.StatusForbidden, "Client certificate is revoked", nil)
		return
	}

	// Generate complete configuration
	config, err := configGen.GenerateClientConfig(r.Context(), id)
	if err != nil {
		log.Printf("ERROR: Failed to generate config for client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate configuration", err)
		return
	}

	w.Header().Set("Content-Type", "application/x-openvpn-profile")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+client.ClientName+".ovpn\"")
	w.Write([]byte(config))
}

// HandleGetOpenVPNClientQRCode generates a QR code for mobile client setup.
// GET /api/v1/openvpn/clients/{id}/qrcode
// Query params: format=png|base64 (default: base64), size=100-1000 (default: 256)
func (g *Gateway) HandleGetOpenVPNClientQRCode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", nil)
		return
	}

	// Parse query params
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "base64"
	}
	size := 256
	if sizeStr := r.URL.Query().Get("size"); sizeStr != "" {
		if s, err := strconv.Atoi(sizeStr); err == nil && s >= 100 && s <= 1000 {
			size = s
		}
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client", nil)
		return
	}

	if client.CertificateRevoked {
		respondWithError(w, http.StatusForbidden, "Client certificate is revoked", nil)
		return
	}

	// Generate config
	configGen := NewOpenVPNConfigGenerator(g.dbManager.GetDB(), g.agentKeyManager)
	config, err := configGen.GenerateClientConfig(r.Context(), id)
	if err != nil {
		log.Printf("ERROR: Failed to generate config for QR code: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate configuration", nil)
		return
	}

	// Check config size - QR codes have practical limits (~2953 bytes for version 40-L)
	// For OpenVPN configs with certificates, this is usually exceeded
	if len(config) > 2900 {
		// Config too large for QR code - return metadata for alternative download
		g.respondJSON(w, map[string]interface{}{
			"success":      false,
			"error":        "config_too_large",
			"message":      "Configuration too large for QR code (" + strconv.Itoa(len(config)) + " bytes). OpenVPN configs with embedded certificates typically exceed QR code capacity. Please use file download instead.",
			"config_size":  len(config),
			"max_size":     2900,
			"download_url": "/api/v1/openvpn/clients/" + strconv.Itoa(id) + "/config",
		})
		return
	}

	// Generate QR code using Binary encoding for arbitrary data
	qrCode, err := qr.Encode(config, qr.L, qr.Unicode)
	if err != nil {
		log.Printf("ERROR: Failed to encode QR code: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate QR code", nil)
		return
	}

	// Scale QR code to requested size
	qrCode, err = barcode.Scale(qrCode, size, size)
	if err != nil {
		log.Printf("ERROR: Failed to scale QR code: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to scale QR code", nil)
		return
	}

	if format == "png" {
		// Return as PNG image
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Content-Disposition", "inline; filename=\""+client.ClientName+"_qr.png\"")
		if err := png.Encode(w, qrCode); err != nil {
			log.Printf("ERROR: Failed to encode PNG: %v", err)
			return
		}
	} else {
		// Return as base64 JSON response
		// First encode to PNG in memory
		var buf = new(bytesBuffer)
		if err := png.Encode(buf, qrCode); err != nil {
			log.Printf("ERROR: Failed to encode PNG to buffer: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to generate QR code", nil)
			return
		}

		base64Data := base64.StdEncoding.EncodeToString(buf.Bytes())
		g.respondJSON(w, map[string]interface{}{
			"success":     true,
			"client_id":   id,
			"client_name": client.ClientName,
			"qr_code":     "data:image/png;base64," + base64Data,
			"size":        size,
			"config_size": len(config),
		})
	}
}

// bytesBuffer is a simple bytes.Buffer wrapper for PNG encoding
type bytesBuffer struct {
	data []byte
}

func (b *bytesBuffer) Write(p []byte) (n int, err error) {
	b.data = append(b.data, p...)
	return len(p), nil
}

func (b *bytesBuffer) Bytes() []byte {
	return b.data
}

// HandleGetUserOpenVPNConfig retrieves all OpenVPN configurations for a specific user.
// GET /api/v1/openvpn/users/{user_id}/configs
func (g *Gateway) HandleGetUserOpenVPNConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	if userID == "" {
		respondWithError(w, http.StatusBadRequest, "User ID is required", nil)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	clients, err := repo.GetByUserID(r.Context(), userID)
	if err != nil {
		log.Printf("ERROR: Failed to get clients for user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client configurations", nil)
		return
	}

	type UserConfigResponse struct {
		ClientID           int    `json:"client_id"`
		ClientName         string `json:"client_name"`
		InterfaceID        int    `json:"interface_id"`
		InterfaceName      string `json:"interface_name"`
		IsConnected        bool   `json:"is_connected"`
		CertificateRevoked bool   `json:"certificate_revoked"`
		CanDownload        bool   `json:"can_download"`
		AssignedIP         string `json:"assigned_ip,omitempty"`
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())

	var configs []UserConfigResponse
	for _, client := range clients {
		iface, err := interfaceRepo.GetByID(r.Context(), client.InterfaceID)
		if err != nil {
			log.Printf("WARN: Failed to get interface %d for client %d: %v", client.InterfaceID, client.ID, err)
			continue
		}

		config := UserConfigResponse{
			ClientID:           client.ID,
			ClientName:         client.ClientName,
			InterfaceID:        client.InterfaceID,
			InterfaceName:      iface.InterfaceName,
			IsConnected:        client.IsConnected,
			CertificateRevoked: client.CertificateRevoked,
			CanDownload:        !client.CertificateRevoked,
		}

		if client.AssignedIP != nil {
			config.AssignedIP = *client.AssignedIP
		}

		configs = append(configs, config)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"user_id": userID,
		"configs": configs,
		"total":   len(configs),
	})
}

// HandleGetOpenVPNClientConfigMetadata returns metadata about a client configuration.
// GET /api/v1/openvpn/clients/{id}/config/metadata
func (g *Gateway) HandleGetOpenVPNClientConfigMetadata(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", nil)
		return
	}

	configGen := NewOpenVPNConfigGenerator(g.dbManager.GetDB(), g.agentKeyManager)
	metadata, err := configGen.GetConfigMetadata(r.Context(), id)
	if err != nil {
		log.Printf("ERROR: Failed to get config metadata for client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve configuration metadata", err)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"metadata": metadata,
	})
}

// HandleRegenerateOpenVPNInterfaceConfigs regenerates all client configs for an interface.
// POST /api/v1/openvpn/interfaces/{id}/regenerate-configs
// Use this when interface settings change (server address, cipher, etc.)
func (g *Gateway) HandleRegenerateOpenVPNInterfaceConfigs(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	configGen := NewOpenVPNConfigGenerator(g.dbManager.GetDB(), g.agentKeyManager)
	err = configGen.RegenerateAllClientConfigs(r.Context(), id)
	if err != nil {
		log.Printf("ERROR: Failed to regenerate configs for interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to regenerate configurations", err)
		return
	}

	// Get count of affected clients
	var count int
	g.dbManager.GetDB().QueryRowContext(r.Context(), "SELECT COUNT(*) FROM openvpn_clients WHERE interface_id = $1 AND certificate_revoked = false", id).Scan(&count)

	g.respondJSON(w, map[string]interface{}{
		"success":         true,
		"message":         "Configuration files regenerated successfully",
		"interface_id":    id,
		"clients_updated": count,
	})
}

// HandlePreviewOpenVPNClientConfig returns the config without downloading.
// GET /api/v1/openvpn/clients/{id}/config/preview
func (g *Gateway) HandlePreviewOpenVPNClientConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", nil)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Client not found", nil)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client", nil)
		return
	}

	if client.CertificateRevoked {
		respondWithError(w, http.StatusForbidden, "Client certificate is revoked", nil)
		return
	}

	configGen := NewOpenVPNConfigGenerator(g.dbManager.GetDB(), g.agentKeyManager)
	config, err := configGen.GenerateClientConfig(r.Context(), id)
	if err != nil {
		log.Printf("ERROR: Failed to generate config for client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate configuration", err)
		return
	}

	// Return as JSON with config text
	g.respondJSON(w, map[string]interface{}{
		"success":     true,
		"client_id":   id,
		"client_name": client.ClientName,
		"config":      config,
		"config_size": len(config),
	})
}

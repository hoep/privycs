package main

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// ============================================================================
// OpenVPN Client Configuration API Handlers
// ============================================================================

// HandleDownloadOpenVPNClientConfig downloads a client configuration file.
// GET /api/v1/openvpn/clients/{id}/config
func (g *Gateway) HandleDownloadOpenVPNClientConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid client ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get client %d: %v", id, err)
		http.Error(w, "Failed to retrieve client", http.StatusInternalServerError)
		return
	}

	if client.CertificateRevoked {
		http.Error(w, "Client certificate is revoked", http.StatusForbidden)
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByID(r.Context(), client.InterfaceID)
	if err == sql.ErrNoRows {
		http.Error(w, "Interface not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get interface %d: %v", client.InterfaceID, err)
		http.Error(w, "Failed to retrieve interface", http.StatusInternalServerError)
		return
	}

	// TODO: Generate actual OpenVPN client configuration
	// For now, return a placeholder
	config := `# OpenVPN Client Configuration
# Client: ` + client.ClientName + `
# Interface: ` + iface.InterfaceName + `

client
dev tun
proto ` + iface.Protocol + `
remote <server-address> ` + strconv.Itoa(iface.ListenPort) + `
resolv-retry infinite
nobind
persist-key
persist-tun
cipher ` + iface.Cipher + `
auth ` + iface.AuthDigest + `
verb 3

# Add certificates here
<ca>
</ca>
<cert>
</cert>
<key>
</key>
`

	w.Header().Set("Content-Type", "application/x-openvpn-profile")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+client.ClientName+".ovpn\"")
	w.Write([]byte(config))
}

// HandleGetOpenVPNClientQRCode generates a QR code for mobile client setup.
// GET /api/v1/openvpn/clients/{id}/qrcode
func (g *Gateway) HandleGetOpenVPNClientQRCode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid client ID", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		http.Error(w, "Client not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("ERROR: Failed to get client %d: %v", id, err)
		http.Error(w, "Failed to retrieve client", http.StatusInternalServerError)
		return
	}

	if client.CertificateRevoked {
		http.Error(w, "Client certificate is revoked", http.StatusForbidden)
		return
	}

	// TODO: Generate actual QR code for OpenVPN configuration
	// For now, return a placeholder response
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": false,
		"message": "QR code generation not yet implemented",
	})
}

// HandleGetUserOpenVPNConfig retrieves all OpenVPN configurations for a specific user.
// GET /api/v1/openvpn/users/{user_id}/configs
func (g *Gateway) HandleGetUserOpenVPNConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	if userID == "" {
		http.Error(w, "User ID is required", http.StatusBadRequest)
		return
	}

	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	clients, err := repo.GetByUserID(r.Context(), userID)
	if err != nil {
		log.Printf("ERROR: Failed to get clients for user %s: %v", userID, err)
		http.Error(w, "Failed to retrieve client configurations", http.StatusInternalServerError)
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

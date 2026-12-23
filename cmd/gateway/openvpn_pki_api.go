package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OpenVPN PKI API Handlers
// ============================================================================

// HandleGetOpenVPNCAs returns all OpenVPN certificate authorities.
// GET /api/v1/openvpn/cas
func (g *Gateway) HandleGetOpenVPNCAs(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")

	filters := &OpenVPNCAListFilters{}
	if agentID != "" {
		filters.AgentID = &agentID
	}

	repo := NewOpenVPNCARepository(g.dbManager.GetDB())
	cas, total, err := repo.GetAll(r.Context(), filters)
	if err != nil {
		logger.Error("Failed to get OpenVPN CAs: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CAs", nil)
		return
	}

	response := make([]OpenVPNCAResponse, 0, len(cas))
	for _, ca := range cas {
		resp := OpenVPNCAResponse{
			ID:             ca.ID,
			Name:           ca.Name,
			AgentID:        ca.AgentID,
			CASerial:       ca.CASerial,
			KeySize:        ca.KeySize,
			Digest:         ca.Digest,
			DaysValid:      ca.DaysValid,
			CommonName:     ca.CommonName,
			CRLUpdatedAt:   ca.CRLUpdatedAt,
			CRLNextUpdate:  ca.CRLNextUpdate,
			InterfaceCount: ca.InterfaceCount,
			ClientCount:    ca.ClientCount,
			CreatedAt:      ca.CreatedAt,
		}

		// Dereference pointer fields
		if ca.Country != nil {
			resp.Country = *ca.Country
		}
		if ca.State != nil {
			resp.State = *ca.State
		}
		if ca.Locality != nil {
			resp.Locality = *ca.Locality
		}
		if ca.Organization != nil {
			resp.Organization = *ca.Organization
		}
		if ca.OrganizationalUnit != nil {
			resp.OrganizationalUnit = *ca.OrganizationalUnit
		}
		if ca.Email != nil {
			resp.Email = *ca.Email
		}

		response = append(response, resp)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"cas":   response,
		"total": total,
	})
}

// HandleGetOpenVPNCA returns a single OpenVPN certificate authority.
// GET /api/v1/openvpn/cas/{id}
func (g *Gateway) HandleGetOpenVPNCA(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	repo := NewOpenVPNCARepository(g.dbManager.GetDB())
	ca, err := repo.GetByIDPublic(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "CA not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get OpenVPN CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	// Build complete response with all fields
	response := OpenVPNCAResponse{
		ID:                  ca.ID,
		Name:                ca.Name,
		AgentID:             ca.AgentID,
		CACert:              ca.CACert,
		CASerial:            ca.CASerial,
		KeySize:             ca.KeySize,
		Digest:              ca.Digest,
		DaysValid:           ca.DaysValid,
		CommonName:          ca.CommonName,
		CRLUpdatedAt:        ca.CRLUpdatedAt,
		CRLNextUpdate:       ca.CRLNextUpdate,
		InterfaceCount:      ca.InterfaceCount,
		ClientCount:         ca.ClientCount,
		CertificatesIssued:  ca.CertificatesIssued,
		CertificatesRevoked: ca.CertificatesRevoked,
		CreatedAt:           ca.CreatedAt,
		UpdatedAt:           ca.UpdatedAt,
	}

	// Dereference pointer fields from CA subject
	if ca.Country != nil {
		response.Country = *ca.Country
	}
	if ca.State != nil {
		response.State = *ca.State
	}
	if ca.Locality != nil {
		response.Locality = *ca.Locality
	}
	if ca.Organization != nil {
		response.Organization = *ca.Organization
	}
	if ca.OrganizationalUnit != nil {
		response.OrganizationalUnit = *ca.OrganizationalUnit
	}
	if ca.Email != nil {
		response.Email = *ca.Email
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// HandleDeleteOpenVPNCA deletes an OpenVPN certificate authority.
// DELETE /api/v1/openvpn/cas/{id}
func (g *Gateway) HandleDeleteOpenVPNCA(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	repo := NewOpenVPNCARepository(g.dbManager.GetDB())

	// Check if CA exists
	ca, err := repo.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "CA not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	// Check if any interfaces are using this CA
	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	interfaces, _, err := interfaceRepo.GetAll(r.Context(), &OpenVPNInterfaceListFilters{Limit: 1000})
	if err != nil {
		logger.Error("CA %d not deleted, cannot check whether it is in use: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Cannot check whether the CA is in use; it was not deleted", nil)
		return
	}
	for _, iface := range interfaces {
		if iface.CAID != nil && *iface.CAID == id {
			respondWithError(w, http.StatusConflict, fmt.Sprintf("CA is in use by interface '%s'. Please unlink or delete the interface first.", iface.InterfaceName), nil)
			return
		}
	}

	// Delete the CA
	err = repo.Delete(r.Context(), id)
	if err != nil {
		logger.Error("Failed to delete CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete CA", nil)
		return
	}

	logger.Info("Deleted OpenVPN CA %d (%s) for agent %s", id, ca.Name, ca.AgentID)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("CA '%s' deleted successfully", ca.Name),
	})
}

// HandleCreateOpenVPNCA creates a new OpenVPN certificate authority.
// POST /api/v1/openvpn/cas
func (g *Gateway) HandleCreateOpenVPNCA(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name       string `json:"name"`
		AgentID    string `json:"agent_id"`
		CommonName string `json:"common_name"`
		KeySize    int    `json:"key_size,omitempty"`
		ValidDays  int    `json:"valid_days,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Name == "" || req.AgentID == "" {
		respondWithError(w, http.StatusBadRequest, "name and agent_id are required", nil)
		return
	}

	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondSiteOffline(w)
		return
	}

	// Set defaults
	if req.KeySize == 0 {
		req.KeySize = 4096
	}
	if req.ValidDays == 0 {
		req.ValidDays = 3650 // 10 years
	}
	if req.CommonName == "" {
		req.CommonName = req.Name + " CA"
	}

	msg := GatewayMessage{
		Type:      "openvpn_create_ca",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"name":        req.Name,
			"common_name": req.CommonName,
			"key_size":    req.KeySize,
			"valid_days":  req.ValidDays,
		},
	}

	response, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create CA", err)
		return
	}

	// CA creation is handled by agent, database entry is created via WebSocket update
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, response.Data)
}

// HandleRenameOpenVPNCA renames a CA (database-only operation).
// PATCH /api/v1/openvpn/cas/{id}/rename
func (g *Gateway) HandleRenameOpenVPNCA(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate name: required + max 64 chars (no charset check -- see
	// ValidateOpenVPNCAName for the preserved behaviour).
	if ve := services.ValidateOpenVPNCAName(req.Name); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}

	repo := NewOpenVPNCARepository(g.dbManager.GetDB())

	// Check if CA exists
	ca, err := repo.GetByIDPublic(r.Context(), id)
	// errors.Is (not ==): the repo wraps sql.ErrNoRows as "CA not found: %w",
	// so a direct == would miss it and a missing CA would wrongly 500.
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "CA not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	oldName := ca.Name

	// Rename the CA
	err = repo.Rename(r.Context(), id, req.Name)
	if err != nil {
		logger.Error("Failed to rename CA %d: %v", id, err)
		if err.Error() == fmt.Sprintf("CA name '%s' already exists on this agent", req.Name) {
			respondWithError(w, http.StatusConflict, err.Error(), err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to rename CA", nil)
		return
	}

	logger.Info("Renamed OpenVPN CA %d from '%s' to '%s'", id, oldName, req.Name)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"message":  fmt.Sprintf("CA renamed from '%s' to '%s'", oldName, req.Name),
		"old_name": oldName,
		"new_name": req.Name,
	})
}

// HandleRevokeOpenVPNClientCert revokes a client certificate.
// POST /api/v1/openvpn/clients/{id}/revoke
func (g *Gateway) HandleRevokeOpenVPNClientCert(w http.ResponseWriter, r *http.Request) {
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
		logger.Error("Failed to get client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client", nil)
		return
	}

	if client.CertificateRevoked {
		respondWithError(w, http.StatusBadRequest, "Client certificate is already revoked", nil)
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByID(r.Context(), client.InterfaceID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", client.InterfaceID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	if iface.CAID == nil {
		respondWithError(w, http.StatusConflict, "The client's interface has no certificate authority; nothing can be revoked", nil)
		return
	}
	if g.GetAgentByID(iface.AgentID) == nil {
		respondSiteOffline(w)
		return
	}

	// Revoke in the database first, then publish the CA's revocation list
	// to every server that uses it (publishOpenVPNCRL). The revocation used
	// to be a site command that lacked what the site needed; it failed and
	// the console reported success while the certificate kept working.
	if err := repo.RevokeClient(r.Context(), id, "Revoked via API"); err != nil {
		logger.Error("Failed to revoke OpenVPN client %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to revoke certificate", nil)
		return
	}
	persistCtx := context.WithoutCancel(r.Context())
	if err := g.publishOpenVPNCRL(persistCtx, *iface.CAID); err != nil {
		logger.Error("OpenVPN client %d revoked, revocation list not applied: %v", id, err)
		respondWithError(w, http.StatusBadGateway,
			"The certificate is revoked in the console, but the server has not applied the revocation yet: "+openvpnCRLUserMessage(err)+". Use \"Update CRL\" on the CA once the site is reachable.", nil)
		return
	}
	message := "Certificate revoked successfully"
	if err := g.disconnectOpenVPNClient(iface.AgentID, iface.InterfaceName, openvpnClientCommonName(client)); err != nil {
		message = "Certificate revoked; the client cannot connect again, but its running session could not be ended"
	}

	// Twins: revoke the matching clone clients and publish their CRLs.
	go g.propagateOpenVPNRevokeToTwins(context.Background(), id)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": message,
	})
}

// openvpnClientCommonName is the certificate CN the server knows a client
// by (its name when no CN is stored).
func openvpnClientCommonName(c *OpenVPNClient) string {
	if c.CertificateCN != nil && *c.CertificateCN != "" {
		return *c.CertificateCN
	}
	return c.ClientName
}

// HandleUpdateOpenVPNCRL manually triggers a CRL update.
// POST /api/v1/openvpn/cas/{id}/update-crl
func (g *Gateway) HandleUpdateOpenVPNCRL(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	repo := NewOpenVPNCARepository(g.dbManager.GetDB())
	ca, err := repo.GetByIDPublic(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "CA not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	// Rebuild and install the CA's revocation list on every server using it
	// (publishOpenVPNCRL). This used to send the site only the CA name, which
	// its CRL update cannot act on.
	if g.GetAgentByID(ca.AgentID) == nil {
		respondSiteOffline(w)
		return
	}
	if err := g.publishOpenVPNCRL(context.WithoutCancel(r.Context()), ca.ID); err != nil {
		logger.Error("OpenVPN CRL of CA %d not fully applied: %v", ca.ID, err)
		respondWithError(w, http.StatusBadGateway, "Failed to update CRL: "+openvpnCRLUserMessage(err), nil)
		return
	}

	// Twin propagation: the clone CAs' revocation lists. Async best-effort.
	go g.propagateOpenVPNCRLToTwins(context.Background(), id)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "CRL updated successfully",
	})
}

// HandleGetOpenVPNCRL retrieves the Certificate Revocation List for a CA.
// GET /api/v1/openvpn/cas/{id}/crl
func (g *Gateway) HandleGetOpenVPNCRL(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	repo := NewOpenVPNCARepository(g.dbManager.GetDB())
	ca, err := repo.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "CA not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	if ca.CRL == nil || *ca.CRL == "" {
		respondWithError(w, http.StatusNotFound, "CRL not yet generated for this CA", nil)
		return
	}

	format := r.URL.Query().Get("format")
	if format == "pem" {
		w.Header().Set("Content-Type", "application/x-pem-file")
		w.Header().Set("Content-Disposition", "attachment; filename=\""+ca.CommonName+".crl\"")
		_, _ = w.Write([]byte(*ca.CRL))
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	interfaces, _, err := interfaceRepo.GetAll(r.Context(), &OpenVPNInterfaceListFilters{})
	if err != nil {
		logger.Error("Failed to get interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interfaces", nil)
		return
	}

	type RevokedClientInfo struct {
		ClientID   int       `json:"client_id"`
		ClientName string    `json:"client_name"`
		RevokedAt  time.Time `json:"revoked_at"`
	}

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	var revokedList []RevokedClientInfo

	for _, iface := range interfaces {
		if iface.CAID != nil && *iface.CAID == id {
			revokedClients, err := clientRepo.GetRevokedClients(r.Context(), iface.ID)
			if err != nil {
				logger.Warning("Failed to get revoked clients for interface %d: %v", iface.ID, err)
				continue
			}

			for _, client := range revokedClients {
				revokedList = append(revokedList, RevokedClientInfo{
					ClientID:   client.ID,
					ClientName: client.ClientName,
					RevokedAt:  client.UpdatedAt,
				})
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"ca_id":            ca.ID,
		"ca_common_name":   ca.CommonName,
		"crl_last_updated": ca.CRLUpdatedAt,
		"revoked_count":    len(revokedList),
		"revoked_clients":  revokedList,
		"crl_pem":          *ca.CRL,
	})
}

// HandleGenerateDHParams generates Diffie-Hellman parameters for a CA.
// POST /api/v1/openvpn/cas/{id}/generate-dh
func (g *Gateway) HandleGenerateDHParams(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	var req struct {
		KeySize int `json:"key_size,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.KeySize = 2048
	}

	if req.KeySize != 2048 && req.KeySize != 4096 {
		respondWithError(w, http.StatusBadRequest, "key_size must be 2048 or 4096", nil)
		return
	}

	repo := NewOpenVPNCARepository(g.dbManager.GetDB())
	ca, err := repo.GetByIDPublic(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "CA not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	agent := g.GetAgentByID(ca.AgentID)
	if agent == nil {
		respondSiteOffline(w)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_generate_dh",
		AgentID:   ca.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"ca_name":  ca.Name,
			"key_size": req.KeySize,
		},
	}

	response, err := g.sendCommandWithTimeout(agent, msg, 300*time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to generate DH params", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "DH parameters generated successfully",
		"data":    response.Data,
	})
}

// HandleGenerateTLSAuth generates a TLS authentication key for a CA.
// POST /api/v1/openvpn/cas/{id}/generate-tls-auth
func (g *Gateway) HandleGenerateTLSAuth(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	repo := NewOpenVPNCARepository(g.dbManager.GetDB())
	ca, err := repo.GetByIDPublic(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "CA not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	agent := g.GetAgentByID(ca.AgentID)
	if agent == nil {
		respondSiteOffline(w)
		return
	}

	msg := GatewayMessage{
		Type:      "openvpn_generate_tls_auth",
		AgentID:   ca.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"ca_name": ca.Name,
		},
	}

	response, err := g.sendCommandWithTimeout(agent, msg, 10*time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to generate TLS auth key", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "TLS auth key generated successfully",
		"data":    response.Data,
	})
}

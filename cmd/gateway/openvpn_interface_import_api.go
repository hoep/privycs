package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
)

// OpenVPN import-interface handler -- split out of openvpn_interfaces_api.go for cohesion.
// Pure same-package relocation, no logic change.

// ============================================================================
// Import Interface Handler
// ============================================================================

// HandleImportOpenVPNInterface imports an existing OpenVPN interface from the agent filesystem.
// POST /api/v1/openvpn/interfaces/import
// This is useful for importing interfaces that were created before database sync was working.
func (g *Gateway) HandleImportOpenVPNInterface(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AgentID       string `json:"agent_id"`
		InterfaceName string `json:"interface_name"`
		InterfaceRole string `json:"interface_role,omitempty"`
		InterfaceMode string `json:"interface_mode,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.AgentID == "" || req.InterfaceName == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id and interface_name are required", nil)
		return
	}

	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	// Check if interface already exists in database
	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	existing, _ := repo.GetByName(r.Context(), req.AgentID, req.InterfaceName)
	if existing != nil {
		respondWithError(w, http.StatusConflict, "Interface already exists in database", nil)
		return
	}

	// Request PKI data from agent
	msg := GatewayMessage{
		Type:      "openvpn_get_pki_data",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": req.InterfaceName,
		},
	}

	logger.Info("Requesting PKI data from agent for interface %s", req.InterfaceName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		logger.Error("Failed to get PKI data from agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get PKI data from agent", err)
		return
	}

	if resp == nil || resp.Data == nil {
		logger.Error("Empty response from agent")
		respondWithError(w, http.StatusInternalServerError, "Empty response from agent", nil)
		return
	}

	success, _ := resp.Data["success"].(bool)
	if !success {
		errMsg, _ := resp.Data["error"].(string)
		logger.Error("Agent reported failure: %s", errMsg)
		respondWithError(w, http.StatusInternalServerError, "Failed to read PKI data: "+errMsg, nil)
		return
	}

	result, ok := resp.Data["result"].(map[string]interface{})
	if !ok {
		logger.Error("Invalid result format from agent")
		respondWithError(w, http.StatusInternalServerError, "Invalid response format from agent", nil)
		return
	}

	// Extract PKI data from agent response
	caCert, _ := result["ca_cert"].(string)
	caKey, _ := result["ca_key"].(string)
	serverCert, _ := result["server_cert"].(string)
	serverKey, _ := result["server_key"].(string)
	dhParams, _ := result["dh_params"].(string)
	tlsAuthKey, _ := result["tls_auth_key"].(string)
	serverNetwork, _ := result["server_network"].(string)
	listenPort, _ := result["listen_port"].(float64)
	protocol, _ := result["protocol"].(string)
	cipher, _ := result["cipher"].(string)
	systemdEnabled, _ := result["systemd_enabled"].(bool)
	isRunning, _ := result["is_running"].(bool)

	if caCert == "" || caKey == "" {
		respondWithError(w, http.StatusNotFound, "CA certificate or key not found on agent", nil)
		return
	}

	// Create CA entry in database
	caRepo := NewOpenVPNCARepository(g.dbManager.GetDB())
	caName := fmt.Sprintf("%s-CA", req.InterfaceName)

	// Encrypt the CA private key at rest (reads use decryptKeyMaterial,
	// which tolerates this envelope and legacy plaintext PEM alike).
	encryptedCAKey := caKey
	if enc, encErr := g.agentKeyManager.EncryptKey(caKey); encErr == nil {
		encryptedCAKey = enc
	} else {
		logger.Error("Failed to encrypt CA key for interface %s: %v", req.InterfaceName, encErr)
	}

	caReq := &CreateOpenVPNCARequest{
		Name:           caName,
		AgentID:        req.AgentID,
		CACert:         caCert,
		CAKeyEncrypted: encryptedCAKey,
		OVPNCAConfig: OVPNCAConfig{
			KeySize:   4096,
			Digest:    "sha256",
			DaysValid: 3650, // 10 years
		},
		OVPNCASubject: OVPNCASubject{
			Country:      stringPtr("DE"),
			Organization: stringPtr("Privycs OpenVPN"),
			CommonName:   caName,
		},
	}

	createdCA, err := caRepo.Create(r.Context(), caReq)
	if err != nil {
		logger.Error("Failed to create CA: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create CA", err)
		return
	}
	logger.Info("Created CA %d (%s) for interface %s", createdCA.ID, caName, req.InterfaceName)

	// Set defaults for role/mode
	interfaceRole := req.InterfaceRole
	interfaceMode := req.InterfaceMode
	if interfaceRole == "" {
		interfaceRole = "server"
	}
	if interfaceMode == "" {
		interfaceMode = "server"
	}

	// Default protocol
	if protocol == "" {
		protocol = "udp"
	}

	// Convert PKI data to pointers
	var serverNetworkPtr, serverCertPtr, serverKeyPtr, dhParamsPtr, tlsAuthKeyPtr *string
	if serverNetwork != "" {
		serverNetworkPtr = &serverNetwork
	}
	if serverCert != "" {
		serverCertPtr = &serverCert
	}
	if serverKey != "" {
		// Encrypt the server private key at rest; migration/clone reads go
		// through decryptKeyMaterial, which tolerates this envelope.
		enc := serverKey
		if e, encErr := g.agentKeyManager.EncryptKey(serverKey); encErr == nil {
			enc = e
		} else {
			logger.Error("Failed to encrypt OpenVPN server key: %v", encErr)
		}
		serverKeyPtr = &enc
	}
	if dhParams != "" {
		dhParamsPtr = &dhParams
	}
	if tlsAuthKey != "" {
		tlsAuthKeyPtr = &tlsAuthKey
	}

	// Determine status
	status := "inactive"
	if isRunning {
		status = "active"
	}

	// Create interface entry in database
	dbReq := &CreateOpenVPNInterfaceRequest{
		AgentID:       req.AgentID,
		InterfaceName: req.InterfaceName,
		InterfaceType: "server",
		InterfaceRole: interfaceRole,
		InterfaceMode: interfaceMode,
		OVPNInterfaceNetwork: OVPNInterfaceNetwork{
			ListenPort:    int(listenPort),
			Protocol:      protocol,
			ServerNetwork: serverNetworkPtr,
		},
		OVPNInterfacePKI: OVPNInterfacePKI{
			CAID:               &createdCA.ID,
			ServerCert:         serverCertPtr,
			ServerKeyEncrypted: serverKeyPtr,
			DHParams:           dhParamsPtr,
			TLSAuthKey:         tlsAuthKeyPtr,
		},
		OVPNInterfaceSecurity: OVPNInterfaceSecurity{
			Cipher: cipher,
		},
		Autostart: systemdEnabled,
	}

	created, err := repo.Create(r.Context(), dbReq)
	if err != nil {
		logger.Error("Failed to create interface: %v", err)
		// Rollback CA creation
		_ = caRepo.Delete(r.Context(), createdCA.ID)
		respondWithError(w, http.StatusInternalServerError, "Failed to create interface", err)
		return
	}

	// Update status
	_, _ = g.dbManager.GetDB().ExecContext(r.Context(),
		"UPDATE openvpn_interfaces SET status = $1, systemd_enabled = $2 WHERE id = $3",
		status, systemdEnabled, created.ID)

	logger.Info("Successfully imported interface %s (ID: %d) with CA %s (ID: %d)",
		req.InterfaceName, created.ID, caName, createdCA.ID)

	g.logOpenVPNControlEvent(req.AgentID, req.InterfaceName, "import", r, true, "")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"message":   "Interface imported successfully",
		"interface": convertOpenVPNInterfaceToResponse(*created),
		"ca": map[string]interface{}{
			"id":   createdCA.ID,
			"name": createdCA.Name,
		},
	})
}

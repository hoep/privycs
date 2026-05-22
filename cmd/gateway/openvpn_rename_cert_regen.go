package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
)

// regenerateOpenVPNClientCertForRename re-issues the client's X.509 certificate
// with the supplied newClientName as the new CN. Used by HandleUpdateOpenVPNClient
// when the user renames an OpenVPN client. Without this, the .ovpn file
// embeds a cert whose CN still matches the old client name; the OpenVPN
// server's CCD lookup keys off cert CN, so a renamed client downloads a
// fresh .ovpn but the embedded cert silently fails to receive any
// push-directives (split-tunnel, redirect-gateway, DNS) — the connection
// goes up but routing is broken.
//
// Mirrors the synchronous request shape of HandleRegenerateOpenVPNClientCert
// (sends openvpn_create_client to the agent and stores the returned PEMs)
// so the agent-side cert-issuing logic stays the single source of truth.
//
// On any failure the caller MUST NOT proceed with the rename: the connection
// would be left in the same broken state this fix tries to prevent. The
// caller should revert any in-flight DB updates.
//
// Side effects:
//   - DB: openvpn_clients row's certificate_pem / private_key_encrypted /
//     certificate_serial / certificate_fingerprint / certificate_cn /
//     issued_at / expires_at all updated to the new cert.
//   - Agent: receives openvpn_create_client; produces new cert+key with
//     newClientName as CN.
//
// Note: the previous cert is NOT explicitly revoked here; the server config
// still loads only the active cert chain from agent_keys / db. A separate
// revoke pass for orphaned OpenVPN client certs would be a hygiene
// follow-up (the IPSec helper already does this since strongSwan checks
// CRLs more strictly than openvpn does).
func (g *Gateway) regenerateOpenVPNClientCertForRename(ctx context.Context, clientID int, newClientName string) error {
	repo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	client, err := repo.GetByID(ctx, clientID)
	if err != nil {
		return fmt.Errorf("load client: %w", err)
	}

	if client.CertificateRevoked {
		return fmt.Errorf("cannot regenerate certificate for revoked client")
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByID(ctx, client.InterfaceID)
	if err != nil {
		return fmt.Errorf("load interface %d: %w", client.InterfaceID, err)
	}

	agent := g.GetAgentByID(iface.AgentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", iface.AgentID)
	}

	if iface.CAID == nil {
		return fmt.Errorf("interface has no CA configured")
	}

	caRepo := NewOpenVPNCARepository(g.dbManager.GetDB())
	ca, err := caRepo.GetByID(ctx, *iface.CAID)
	if err != nil {
		return fmt.Errorf("load CA %d: %w", *iface.CAID, err)
	}

	// CA key: decrypted tolerantly (plaintext PEM, master-key or agent-key envelope).
	caKey := g.decryptKeyMaterial(iface.AgentID, ca.CAKeyEncrypted)

	msg := GatewayMessage{
		Type:      "openvpn_create_client",
		AgentID:   iface.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"interface_name": iface.InterfaceName,
			"client_name":    newClientName,
			"client_type":    client.ClientType,
			"ca_id":          *iface.CAID,
			"ca_cert":        ca.CACert,
			"ca_key":         caKey,
			"days_valid":     365,
		},
	}

	logger.Info("Reissuing OpenVPN cert on rename: client %d %q -> %q", clientID, client.ClientName, newClientName)
	resp, err := g.sendCommandWithTimeout(agent, msg, 60*time.Second)
	if err != nil {
		return fmt.Errorf("agent cert generation: %w", err)
	}
	if resp == nil || resp.Data == nil {
		return fmt.Errorf("empty response from agent")
	}
	success, _ := resp.Data["success"].(bool)
	if !success {
		errMsg, _ := resp.Data["error"].(string)
		return fmt.Errorf("agent reported failure: %s", errMsg)
	}

	result, ok := resp.Data["result"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid response shape from agent")
	}

	certPEM, _ := result["certificate_pem"].(string)
	keyPEM, _ := result["private_key_pem"].(string)
	serialNumber, _ := result["serial_number"].(string)
	fingerprint, _ := result["fingerprint"].(string)
	issuedAtUnix, _ := result["issued_at"].(float64)
	expiresAtUnix, _ := result["expires_at"].(float64)

	if certPEM == "" || keyPEM == "" {
		return fmt.Errorf("agent returned empty cert or key")
	}

	// Encrypt the client private key at rest (reads via decryptKeyMaterial).
	encKeyPEM := keyPEM
	if enc, encErr := g.agentKeyManager.EncryptKey(keyPEM); encErr == nil {
		encKeyPEM = enc
	} else {
		logger.Error("Failed to encrypt OpenVPN client key: %v", encErr)
	}
	certUpdate := &UpdateCertificateRequest{
		CertificateCN:       newClientName,
		CertificateSerial:   serialNumber,
		Fingerprint:         fingerprint,
		IssuedAt:            time.Unix(int64(issuedAtUnix), 0),
		ExpiresAt:           time.Unix(int64(expiresAtUnix), 0),
		CertificatePEM:      certPEM,
		PrivateKeyEncrypted: encKeyPEM,
	}

	if err := repo.UpdateCertificate(ctx, clientID, certUpdate); err != nil {
		return fmt.Errorf("persist new cert: %w", err)
	}

	return nil
}

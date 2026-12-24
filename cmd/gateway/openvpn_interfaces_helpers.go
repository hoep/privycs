package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
)

// OpenVPN interface helper functions -- split out of openvpn_interfaces_api.go for cohesion.
// Pure same-package relocation, no logic change.

// ============================================================================
// Helper Functions
// ============================================================================

// resolveAgentPublicEndpoint resolves the public endpoint for an agent from agent_configurations
// Returns the endpoint in order of preference: FQDN > IPv4 > IPv6, or empty string if not found
func resolveAgentPublicEndpoint(ctx context.Context, db *sql.DB, agentID string) string {
	var publicIPv4, publicIPv6, publicFQDN, endpointPreference sql.NullString

	query := `
		SELECT public_ipv4, public_ipv6, public_fqdn, endpoint_preference
		FROM agent_configurations
		WHERE agent_id = $1`

	err := db.QueryRowContext(ctx, query, agentID).Scan(&publicIPv4, &publicIPv6, &publicFQDN, &endpointPreference)
	if err != nil {
		return ""
	}

	// Determine which endpoint to use based on preference
	preference := "auto"
	if endpointPreference.Valid && endpointPreference.String != "" {
		preference = endpointPreference.String
	}

	switch preference {
	case "fqdn":
		if publicFQDN.Valid && publicFQDN.String != "" {
			return publicFQDN.String
		}
	case "ipv4":
		if publicIPv4.Valid && publicIPv4.String != "" {
			return publicIPv4.String
		}
	case "ipv6":
		if publicIPv6.Valid && publicIPv6.String != "" {
			return publicIPv6.String
		}
	default: // "auto" - FQDN > IPv4 > IPv6
		if publicFQDN.Valid && publicFQDN.String != "" {
			return publicFQDN.String
		}
		if publicIPv4.Valid && publicIPv4.String != "" {
			return publicIPv4.String
		}
		if publicIPv6.Valid && publicIPv6.String != "" {
			return publicIPv6.String
		}
	}

	return ""
}

// resolveAgentPublicEndpoints batch resolves public endpoints for multiple agents
// Returns a map of agentID -> public endpoint
func resolveAgentPublicEndpoints(ctx context.Context, db *sql.DB, agentIDs []string) map[string]string {
	result := make(map[string]string)
	if len(agentIDs) == 0 {
		return result
	}

	// Build placeholders for IN clause
	placeholders := make([]string, len(agentIDs))
	args := make([]interface{}, len(agentIDs))
	for i, id := range agentIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	// #nosec G201 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query := fmt.Sprintf(`
		SELECT agent_id, public_ipv4, public_ipv6, public_fqdn, endpoint_preference
		FROM agent_configurations
		WHERE agent_id IN (%s)`, strings.Join(placeholders, ","))

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		logger.Warning("Failed to batch resolve agent endpoints: %v", err)
		return result
	}
	defer rows.Close()

	for rows.Next() {
		var agentID string
		var publicIPv4, publicIPv6, publicFQDN, endpointPreference sql.NullString

		if err := rows.Scan(&agentID, &publicIPv4, &publicIPv6, &publicFQDN, &endpointPreference); err != nil {
			continue
		}

		// Determine which endpoint to use based on preference
		preference := "auto"
		if endpointPreference.Valid && endpointPreference.String != "" {
			preference = endpointPreference.String
		}

		var endpoint string
		switch preference {
		case "fqdn":
			if publicFQDN.Valid && publicFQDN.String != "" {
				endpoint = publicFQDN.String
			}
		case "ipv4":
			if publicIPv4.Valid && publicIPv4.String != "" {
				endpoint = publicIPv4.String
			}
		case "ipv6":
			if publicIPv6.Valid && publicIPv6.String != "" {
				endpoint = publicIPv6.String
			}
		default: // "auto" - FQDN > IPv4 > IPv6
			switch {
			case publicFQDN.Valid && publicFQDN.String != "":
				endpoint = publicFQDN.String
			case publicIPv4.Valid && publicIPv4.String != "":
				endpoint = publicIPv4.String
			case publicIPv6.Valid && publicIPv6.String != "":
				endpoint = publicIPv6.String
			}
		}

		if endpoint != "" {
			result[agentID] = endpoint
		}
	}
	if err := rows.Err(); err != nil {
		logger.Warning("Failed to batch resolve agent endpoints: %v", err)
		return result
	}

	return result
}

func convertOpenVPNInterfaceToResponse(iface OpenVPNInterface) OpenVPNInterfaceResponse {
	resp := OpenVPNInterfaceResponse{
		ID:                   iface.ID,
		AgentID:              iface.AgentID,
		InterfaceName:        iface.InterfaceName,
		InterfaceType:        iface.InterfaceType,
		InterfaceRole:        iface.InterfaceRole,
		InterfaceMode:        iface.InterfaceMode,
		ListenAddress:        iface.ListenAddress,
		ListenPort:           iface.ListenPort,
		Protocol:             iface.Protocol,
		DeviceType:           iface.DeviceType,
		Topology:             iface.Topology,
		CAID:                 iface.CAID,
		CRLVerify:            iface.CRLVerify,
		AuthType:             iface.AuthType,
		AuthUserPassOptional: iface.AuthUserPassOptional,
		UsernameAsCommonName: iface.UsernameAsCommonName,
		Cipher:               iface.Cipher,
		AuthDigest:           iface.AuthDigest,
		TLSVersionMin:        iface.TLSVersionMin,
		TLSMode:              iface.TLSMode,
		KeepaliveInterval:    iface.KeepaliveInterval,
		KeepaliveTimeout:     iface.KeepaliveTimeout,
		MaxClients:           iface.MaxClients,
		DuplicateCN:          iface.DuplicateCN,
		ClientToClient:       iface.ClientToClient,
		LogVerbosity:         iface.LogVerbosity,
		StatusInterval:       iface.StatusInterval,
		Status:               iface.Status,
		Autostart:            iface.Autostart,
		SystemdEnabled:       iface.SystemdEnabled,
		ClientCount:          iface.ClientCount,
		ConnectedClientCount: iface.ConnectedClients,
		CreatedAt:            iface.CreatedAt,
		UpdatedAt:            iface.UpdatedAt,
	}

	if iface.ServerNetwork != nil {
		resp.ServerNetwork = *iface.ServerNetwork
	}
	if iface.ServerNetworkIPv6 != nil {
		resp.ServerNetworkIPv6 = *iface.ServerNetworkIPv6
	}
	if iface.ProcessID != nil {
		resp.ProcessID = iface.ProcessID
	}

	// MTU and Description
	resp.TunMTU = iface.TunMTU
	resp.Description = iface.Description

	// Network configuration arrays
	resp.PushRoutes = iface.PushRoutes
	resp.PushDNS = iface.PushDNS
	resp.PushOptions = iface.PushOptions

	// Compression
	if iface.Compress != nil {
		resp.Compress = *iface.Compress
	}

	// TLS configuration
	if iface.TLSCipher != nil {
		resp.TLSCipher = *iface.TLSCipher
	}

	// Overlay configuration (for overlay_clients role)
	if iface.OverlayProviderInterfaceID != nil {
		resp.OverlayProviderInterfaceID = iface.OverlayProviderInterfaceID
	}
	if iface.OverlayProviderVPNType != nil {
		resp.OverlayProviderVPNType = *iface.OverlayProviderVPNType
	}
	resp.OverlayRoutingPolicy = iface.OverlayRoutingPolicy

	return resp
}

func convertOpenVPNClientToResponse(client OpenVPNClient) OpenVPNClientResponse {
	// Check if certificate exists and is not empty
	hasCertificate := client.CertificatePEM != nil && *client.CertificatePEM != ""
	canDownload := hasCertificate && !client.CertificateRevoked

	resp := OpenVPNClientResponse{
		ID:                 client.ID,
		InterfaceID:        client.InterfaceID,
		ClientName:         client.ClientName,
		ClientType:         client.ClientType,
		CertificateRevoked: client.CertificateRevoked,
		BytesReceived:      client.BytesReceived,
		BytesSent:          client.BytesSent,
		IsConnected:        client.IsConnected,
		PersistentTunnel:   client.PersistentTunnel,
		CanDownloadConfig:  canDownload,
		CreatedAt:          client.CreatedAt,
		UpdatedAt:          client.UpdatedAt,
	}

	if client.UserID != nil {
		resp.UserID = *client.UserID
	}
	if client.AssignedIP != nil {
		resp.AssignedIP = *client.AssignedIP
	}
	if client.AssignedIPIPv6 != nil {
		resp.AssignedIPIPv6 = stripHostPrefix(*client.AssignedIPIPv6)
	}
	resp.ExpiresAt = client.ExpiresAt
	resp.LastRef = client.LastRef

	// Certificate details
	if client.CertificateCN != nil {
		resp.CertificateCN = *client.CertificateCN
	}
	if client.CertificateSerial != nil {
		resp.CertificateSerial = *client.CertificateSerial
	}
	if client.CertificateFingerprint != nil {
		resp.CertificateFingerprint = *client.CertificateFingerprint
	}
	resp.CertificateIssuedAt = client.CertificateIssuedAt
	resp.CertificateExpiresAt = client.CertificateExpiresAt
	resp.CertificateRevokedAt = client.CertificateRevokedAt
	if client.CertificateRevokedReason != nil {
		resp.CertificateRevokedReason = *client.CertificateRevokedReason
	}

	// Copy CCD options (networks behind server / client networks)
	resp.PushRoutes = client.PushRoutes
	resp.IRoutes = client.IRoute

	// Connection state fields
	resp.ConnectedSince = client.ConnectedSince
	if client.RealAddress != nil {
		resp.RealAddress = *client.RealAddress
	}
	if client.VirtualAddress != nil {
		resp.VirtualAddress = *client.VirtualAddress
	}
	if client.VirtualAddressIPv6 != nil {
		resp.VirtualAddressV6 = *client.VirtualAddressIPv6
	}

	return resp
}

func (g *Gateway) logOpenVPNControlEvent(agentID, interfaceName, eventType string, r *http.Request, success bool, errorMsg string) {
	userEmail := ""
	if email := r.Context().Value(ctxKeyUserEmail); email != nil {
		userEmail = email.(string)
	}

	eventID := uuid.New().String()

	_, err := g.dbManager.GetDB().ExecContext(r.Context(), `
		INSERT INTO openvpn_control_events
		(event_id, interface_name, agent_id, event_type, user_email, success, error_message, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, eventID, interfaceName, agentID, eventType, userEmail, success, errorMsg, time.Now())

	if err != nil {
		logger.Warning("Failed to log OpenVPN control event: %v", err)
	}
}

// validateOpenVPNRoleModeCombination validates OpenVPN interface role and mode combination
// Returns HTTP status code and error message if validation fails, (0, "") if valid
func validateOpenVPNRoleModeCombination(req OpenVPNInterfaceCreateRequest) (int, string) {
	// Validate Role and Mode are provided together
	if (req.InterfaceRole == "" && req.InterfaceMode != "") || (req.InterfaceRole != "" && req.InterfaceMode == "") {
		return http.StatusBadRequest, "both interface_role and interface_mode must be provided together, or neither"
	}

	// If neither Role nor Mode provided, use legacy InterfaceType (backward compatibility)
	if req.InterfaceRole == "" && req.InterfaceMode == "" {
		// Legacy validation: ensure InterfaceType is valid
		// Server only (see the mode check below).
		validTypes := []string{"server"}
		isValid := false
		for _, t := range validTypes {
			if req.InterfaceType == t {
				isValid = true
				break
			}
		}
		if !isValid {
			return http.StatusBadRequest, "invalid interface_type: OpenVPN interfaces must be of type server"
		}
		return 0, ""
	}

	// Validate Role
	validRoles := []string{"server", "client", "routing", "overlay", "overlay_providers", "overlay_clients"}
	isValidRole := false
	for _, role := range validRoles {
		if req.InterfaceRole == role {
			isValidRole = true
			break
		}
	}
	if !isValidRole {
		return http.StatusBadRequest, "invalid interface_role: must be server, client, routing, overlay, overlay_providers, or overlay_clients"
	}

	// Validate Mode. OpenVPN interfaces run as servers only: client and
	// hybrid mode had no remote endpoint, client certificate or client unit
	// behind them and could never connect. A connection to a remote OpenVPN
	// server is an OpenVPN exit (.ovpn import).
	if req.InterfaceMode != "server" {
		return http.StatusBadRequest, "OpenVPN interfaces support only interface_mode \"server\"; to connect to a remote OpenVPN server, add it as an OpenVPN exit"
	}

	// Server mode must have a listen port.
	if req.ListenPort <= 0 {
		return http.StatusBadRequest, "server mode requires a valid listen_port"
	}

	return 0, ""
}

// ============================================================================
// Helper functions for merging update requests with existing data
// ============================================================================

// coalesceString returns newVal if non-empty, otherwise existing
func coalesceString(newVal, existing string) string {
	if newVal != "" {
		return newVal
	}
	return existing
}

// coalesceStringPtr returns a pointer to newVal if non-empty, otherwise existing
func coalesceStringPtr(newVal string, existing *string) *string {
	if newVal != "" {
		return &newVal
	}
	return existing
}

// coalesceStringPtrFromString returns a pointer to newVal if non-empty, otherwise existing
func coalesceStringPtrFromString(newVal string, existing *string) *string {
	if newVal != "" {
		return &newVal
	}
	return existing
}

// coalesceInt returns newVal if non-zero, otherwise existing
func coalesceInt(newVal, existing int) int {
	if newVal != 0 {
		return newVal
	}
	return existing
}

// coalesceIntPtr returns the pointer value if non-nil, otherwise the fallback.
func coalesceIntPtr(ptr *int, fallback int) int {
	if ptr != nil {
		return *ptr
	}
	return fallback
}

// coalesceBool returns newVal (since we can't distinguish false from unset)
// For boolean fields, the request value is always used
func coalesceBool(newVal, existing bool) bool {
	// For bool, we can't distinguish "explicitly set to false" from "not set"
	// So we prefer the existing value unless the update explicitly changes behavior
	// In practice, the frontend should send all boolean values
	return newVal || existing
}

// coalesceStringSlice returns newVal if non-empty, otherwise existing
func coalesceStringSlice(newVal, existing []string) []string {
	if len(newVal) > 0 {
		return newVal
	}
	return existing
}

// ptrToString safely dereferences a string pointer, returning empty string if nil
func ptrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// resolveOpenVPNPushDNS returns the DNS servers for an OpenVPN interface push.
// It ensures the agent's own DNS IP (dns_ipv4_primary from agent_configurations)
// is always included as the first entry, so VPN clients can resolve internal
// domains (e.g. *.privycs.internal) served by CoreDNS on the agent.
// If the interface has explicit push_dns configured, those are appended after.
// This mirrors the IPSec pattern in resolveIPSecPoolDNS().
func (g *Gateway) resolveOpenVPNPushDNS(ctx context.Context, pushDNS []string, agentID string) []string {
	// Load the agent's own DNS IP (where CoreDNS runs)
	var agentDNSIP string
	if g.dbManager != nil {
		var dnsPrimary sql.NullString
		err := g.dbManager.GetDB().QueryRowContext(ctx,
			`SELECT dns_ipv4_primary FROM agent_configurations WHERE agent_id = $1`,
			agentID,
		).Scan(&dnsPrimary)
		if err == nil && dnsPrimary.Valid && dnsPrimary.String != "" {
			agentDNSIP = dnsPrimary.String
		}
	}

	var result []string

	// Agent DNS IP first -- ensures internal domain resolution works
	if agentDNSIP != "" {
		result = append(result, agentDNSIP)
	}

	if len(pushDNS) > 0 {
		// Append explicit push_dns, skip duplicates of agentDNSIP
		for _, dns := range pushDNS {
			if dns != agentDNSIP {
				result = append(result, dns)
			}
		}
	}

	return result
}

// openvpnActor resolves the acting operator for a tracked OpenVPN command from
// the request context, the same way logOpenVPNControlEvent does. Command.Validate
// rejects an empty user id/username, so it never returns "".
func openvpnActor(r *http.Request) string {
	if email, ok := r.Context().Value(ctxKeyUserEmail).(string); ok && email != "" {
		return email
	}
	if id, ok := r.Context().Value(ctxKeyUserID).(string); ok && id != "" {
		return id
	}
	return "system"
}

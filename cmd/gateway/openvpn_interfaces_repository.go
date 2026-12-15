package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// ============================================================================
// OpenVPN Interfaces Repository - Core CRUD Operations
// ============================================================================
// Types are defined in openvpn_repository_types.go
// Query operations are in openvpn_interfaces_repository_queries.go
// ============================================================================

// OpenVPNInterfacesRepository handles OpenVPN interface database operations
type OpenVPNInterfacesRepository struct {
	db *sql.DB
}

// NewOpenVPNInterfacesRepository creates a new OpenVPN interfaces repository
func NewOpenVPNInterfacesRepository(db *sql.DB) *OpenVPNInterfacesRepository {
	return &OpenVPNInterfacesRepository{db: db}
}

// Create creates a new OpenVPN interface configuration
func (r *OpenVPNInterfacesRepository) Create(ctx context.Context, req *CreateOpenVPNInterfaceRequest) (*OpenVPNInterface, error) {
	applyInterfaceDefaults(req)

	query := `
		INSERT INTO openvpn_interfaces (
			agent_id, interface_name, interface_type, interface_role, interface_mode,
			listen_address, listen_port, protocol, device_type, topology,
			server_network, server_network_ipv6, push_routes, push_dns, push_options,
			ca_id, server_cert, server_key_encrypted, dh_params, tls_auth_key, tls_crypt_key, crl_verify,
			auth_type, auth_user_pass_verify, auth_user_pass_optional, username_as_common_name,
			cipher, auth_digest, tls_version_min, tls_cipher,
			keepalive_interval, keepalive_timeout, max_clients, duplicate_cn, client_to_client,
			compress, log_file, log_verbosity, status_file, status_interval,
			management_address, management_port, management_password_encrypted,
			client_connect_script, client_disconnect_script, up_script, down_script, learn_address_script,
			overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			autostart, tun_mtu, description,
			tls_mode, tls_crypt_v2_server_key,
			status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15,
			$16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30,
			$31, $32, $33, $34, $35, $36, $37, $38, $39, $40, $41, $42, $43, $44, $45,
			$46, $47, $48, $49, $50, $51, $52, $53, $54, $55, $56, 'inactive', NOW(), NOW()
		)
		RETURNING id
	`

	var id int
	err := r.db.QueryRowContext(ctx, query,
		req.AgentID, req.InterfaceName, req.InterfaceType, req.InterfaceRole, req.InterfaceMode,
		req.ListenAddress, req.ListenPort, req.Protocol, req.DeviceType, req.Topology,
		req.ServerNetwork, req.ServerNetworkIPv6, pq.Array(req.PushRoutes), pq.Array(req.PushDNS), pq.Array(req.PushOptions),
		req.CAID, req.ServerCert, req.ServerKeyEncrypted, req.DHParams, req.TLSAuthKey, req.TLSCryptKey, req.CRLVerify,
		req.AuthType, req.AuthUserPassVerify, req.AuthUserPassOptional, req.UsernameAsCommonName,
		req.Cipher, req.AuthDigest, req.TLSVersionMin, req.TLSCipher,
		req.KeepaliveInterval, req.KeepaliveTimeout, req.MaxClients, req.DuplicateCN, req.ClientToClient,
		req.Compress, req.LogFile, req.LogVerbosity, req.StatusFile, req.StatusInterval,
		req.ManagementAddress, req.ManagementPort, req.ManagementPasswordEncrypted,
		req.ClientConnectScript, req.ClientDisconnectScript, req.UpScript, req.DownScript, req.LearnAddressScript,
		req.OverlayProviderInterfaceID, req.OverlayProviderVPNType, req.OverlayRoutingPolicy,
		req.Autostart, req.TunMTU, req.Description,
		req.TLSMode, req.TLSCryptV2ServerKey,
	).Scan(&id)

	if err != nil {
		return nil, handleInterfaceError(err, req.InterfaceName, req.AgentID)
	}

	return r.GetByID(ctx, id)
}

// Update updates an existing OpenVPN interface
func (r *OpenVPNInterfacesRepository) Update(ctx context.Context, id int, req *CreateOpenVPNInterfaceRequest) (*OpenVPNInterface, error) {
	query := `
		UPDATE openvpn_interfaces SET
			interface_type = $1, interface_role = $2, interface_mode = $3,
			listen_address = $4, listen_port = $5, protocol = $6, device_type = $7, topology = $8,
			server_network = $9, server_network_ipv6 = $10, push_routes = $11, push_dns = $12, push_options = $13,
			ca_id = $14, server_cert = $15, server_key_encrypted = $16, dh_params = $17,
			tls_auth_key = $18, tls_crypt_key = $19, crl_verify = $20,
			auth_type = $21, auth_user_pass_verify = $22, auth_user_pass_optional = $23, username_as_common_name = $24,
			cipher = $25, auth_digest = $26, tls_version_min = $27, tls_cipher = $28,
			keepalive_interval = $29, keepalive_timeout = $30, max_clients = $31, duplicate_cn = $32, client_to_client = $33,
			compress = $34, log_file = $35, log_verbosity = $36, status_file = $37, status_interval = $38,
			management_address = $39, management_port = $40, management_password_encrypted = $41,
			client_connect_script = $42, client_disconnect_script = $43, up_script = $44, down_script = $45,
			learn_address_script = $46,
			overlay_provider_interface_id = $47, overlay_provider_vpn_type = $48, overlay_routing_policy = $49,
			autostart = $50, tun_mtu = $52, description = $53,
			tls_mode = $54, tls_crypt_v2_server_key = $55,
			updated_at = NOW()
		WHERE id = $51
	`

	result, err := r.db.ExecContext(ctx, query,
		req.InterfaceType, req.InterfaceRole, req.InterfaceMode,
		req.ListenAddress, req.ListenPort, req.Protocol, req.DeviceType, req.Topology,
		req.ServerNetwork, req.ServerNetworkIPv6, pq.Array(req.PushRoutes), pq.Array(req.PushDNS), pq.Array(req.PushOptions),
		req.CAID, req.ServerCert, req.ServerKeyEncrypted, req.DHParams,
		req.TLSAuthKey, req.TLSCryptKey, req.CRLVerify,
		req.AuthType, req.AuthUserPassVerify, req.AuthUserPassOptional, req.UsernameAsCommonName,
		req.Cipher, req.AuthDigest, req.TLSVersionMin, req.TLSCipher,
		req.KeepaliveInterval, req.KeepaliveTimeout, req.MaxClients, req.DuplicateCN, req.ClientToClient,
		req.Compress, req.LogFile, req.LogVerbosity, req.StatusFile, req.StatusInterval,
		req.ManagementAddress, req.ManagementPort, req.ManagementPasswordEncrypted,
		req.ClientConnectScript, req.ClientDisconnectScript, req.UpScript, req.DownScript,
		req.LearnAddressScript,
		req.OverlayProviderInterfaceID, req.OverlayProviderVPNType, req.OverlayRoutingPolicy,
		req.Autostart, id,
		req.TunMTU, req.Description,
		req.TLSMode, req.TLSCryptV2ServerKey,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to update OpenVPN interface: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return nil, fmt.Errorf("OpenVPN interface not found: %d", id)
	}

	return r.GetByID(ctx, id)
}

// Delete deletes an OpenVPN interface by ID
func (r *OpenVPNInterfacesRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM openvpn_interfaces WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete OpenVPN interface: %w", err)
	}
	repository.DeleteTwinLinks(ctx, r.db, "openvpn", id)

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN interface not found: %d", id)
	}

	return nil
}

// UpdateStatus updates the runtime status of an OpenVPN interface
func (r *OpenVPNInterfacesRepository) UpdateStatus(ctx context.Context, id int, status string, processID *int) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_interfaces SET status = $1, process_id = $2, updated_at = NOW() WHERE id = $3`,
		status, processID, id)
	if err != nil {
		return fmt.Errorf("failed to update interface status: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN interface not found: %d", id)
	}
	return nil
}

// UpdateConfigFilePath updates the config file path after deployment
func (r *OpenVPNInterfacesRepository) UpdateConfigFilePath(ctx context.Context, id int, configPath string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_interfaces SET config_file_path = $1, updated_at = NOW() WHERE id = $2`,
		configPath, id)
	if err != nil {
		return fmt.Errorf("failed to update config file path: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN interface not found: %d", id)
	}
	return nil
}

// SetAutostart sets the autostart flag for an interface
func (r *OpenVPNInterfacesRepository) SetAutostart(ctx context.Context, id int, autostart bool) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_interfaces SET autostart = $1, updated_at = NOW() WHERE id = $2`,
		autostart, id)
	if err != nil {
		return fmt.Errorf("failed to set autostart: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN interface not found: %d", id)
	}
	return nil
}

// SetSystemdEnabled sets the systemd_enabled flag for an interface
func (r *OpenVPNInterfacesRepository) SetSystemdEnabled(ctx context.Context, id int, enabled bool) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_interfaces SET systemd_enabled = $1, updated_at = NOW() WHERE id = $2`,
		enabled, id)
	if err != nil {
		return fmt.Errorf("failed to set systemd enabled: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN interface not found: %d", id)
	}
	return nil
}

// applyInterfaceDefaults applies default values to interface request
func applyInterfaceDefaults(req *CreateOpenVPNInterfaceRequest) {
	applyInterfaceTypeDefaults(req)
	applyInterfaceNetworkDefaults(req)
	applyInterfaceSecurityDefaults(req)
	applyInterfaceConnectionDefaults(req)
	applyInterfaceOverlayDefaults(req)
}

// applyInterfaceOverlayDefaults sets default overlay routing values
func applyInterfaceOverlayDefaults(req *CreateOpenVPNInterfaceRequest) {
	// Only apply defaults when interface_role is overlay_clients
	if req.InterfaceRole == "overlay_clients" {
		if req.OverlayRoutingPolicy == "" {
			req.OverlayRoutingPolicy = "manual"
		}
	}
}

// applyInterfaceTypeDefaults sets default type/role/mode values
func applyInterfaceTypeDefaults(req *CreateOpenVPNInterfaceRequest) {
	if req.InterfaceType == "" {
		req.InterfaceType = "server"
	}
	if req.InterfaceRole == "" {
		req.InterfaceRole = "server"
	}
	if req.InterfaceMode == "" {
		req.InterfaceMode = "server"
	}
}

// applyInterfaceNetworkDefaults sets default network configuration values
func applyInterfaceNetworkDefaults(req *CreateOpenVPNInterfaceRequest) {
	if req.ListenAddress == "" {
		req.ListenAddress = "0.0.0.0"
	}
	if req.ListenPort == 0 {
		req.ListenPort = 1194
	}
	if req.Protocol == "" {
		req.Protocol = "udp"
	}
	if req.DeviceType == "" {
		req.DeviceType = "tun"
	}
	if req.Topology == "" {
		req.Topology = "subnet"
	}
}

// applyInterfaceSecurityDefaults sets default security configuration values
func applyInterfaceSecurityDefaults(req *CreateOpenVPNInterfaceRequest) {
	if req.AuthType == "" {
		req.AuthType = "certificate"
	}
	if req.Cipher == "" {
		req.Cipher = "AES-256-GCM"
	}
	if req.AuthDigest == "" {
		req.AuthDigest = "SHA256"
	}
	if req.TLSVersionMin == "" {
		req.TLSVersionMin = "1.2"
	}
	// TLS protection mode (none | tls-auth | tls-crypt | tls-crypt-v2).
	// Mirrors the DB column default so an empty request never writes ''.
	if req.TLSMode == "" {
		req.TLSMode = "tls-crypt"
	}
}

// applyInterfaceConnectionDefaults sets default connection/logging values
func applyInterfaceConnectionDefaults(req *CreateOpenVPNInterfaceRequest) {
	if req.KeepaliveInterval == 0 {
		req.KeepaliveInterval = 10
	}
	if req.KeepaliveTimeout == 0 {
		req.KeepaliveTimeout = 120
	}
	if req.MaxClients == 0 {
		req.MaxClients = 100
	}
	if req.LogVerbosity == 0 {
		req.LogVerbosity = 3
	}
	if req.StatusInterval == 0 {
		req.StatusInterval = 30
	}
}

// handleInterfaceError handles PostgreSQL errors for interface operations
func handleInterfaceError(err error, name, agentID string) error {
	if pqErr, ok := err.(*pq.Error); ok {
		if pqErr.Code == "23505" && pqErr.Constraint == "openvpn_interfaces_agent_name_unique" {
			return fmt.Errorf("interface %s already exists on agent %s", name, agentID)
		}
		if pqErr.Code == "23503" {
			return fmt.Errorf("referenced CA does not exist")
		}
		if pqErr.Code == "23514" {
			return fmt.Errorf("invalid value for constrained field: %s", pqErr.Constraint)
		}
	}
	return fmt.Errorf("failed to create OpenVPN interface: %w", err)
}

// scanInterface scans a single row into an OpenVPNInterface struct
func (r *OpenVPNInterfacesRepository) scanInterface(row *sql.Row) (*OpenVPNInterface, error) {
	var iface OpenVPNInterface
	var pushRoutes, pushDNS, pushOptions pq.StringArray

	err := row.Scan(
		&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
		&iface.ListenAddress, &iface.ListenPort, &iface.Protocol, &iface.DeviceType, &iface.Topology,
		&iface.ServerNetwork, &iface.ServerNetworkIPv6, &pushRoutes, &pushDNS, &pushOptions,
		&iface.CAID, &iface.ServerCert, &iface.ServerKeyEncrypted, &iface.DHParams, &iface.TLSAuthKey, &iface.TLSCryptKey,
		&iface.TLSMode, &iface.TLSCryptV2ServerKey, &iface.CRLVerify,
		&iface.AuthType, &iface.AuthUserPassVerify, &iface.AuthUserPassOptional, &iface.UsernameAsCommonName,
		&iface.Cipher, &iface.AuthDigest, &iface.TLSVersionMin, &iface.TLSCipher,
		&iface.KeepaliveInterval, &iface.KeepaliveTimeout, &iface.MaxClients, &iface.DuplicateCN, &iface.ClientToClient,
		&iface.Compress, &iface.LogFile, &iface.LogVerbosity, &iface.StatusFile, &iface.StatusInterval,
		&iface.ManagementAddress, &iface.ManagementPort, &iface.ManagementPasswordEncrypted,
		&iface.ClientConnectScript, &iface.ClientDisconnectScript, &iface.UpScript, &iface.DownScript, &iface.LearnAddressScript,
		&iface.TunMTU, &iface.Description,
		&iface.ConfigFilePath, &iface.Status, &iface.ProcessID, &iface.Autostart, &iface.SystemdEnabled,
		&iface.OverlayProviderInterfaceID, &iface.OverlayProviderVPNType, &iface.OverlayRoutingPolicy,
		&iface.CreatedAt, &iface.UpdatedAt, &iface.CAName, &iface.ClientCount, &iface.ConnectedClients,
	)

	if err == sql.ErrNoRows {
		// Wrap with %w so handlers can detect not-found via
		// errors.Is(err, sql.ErrNoRows) and return 404 (the plain string error
		// previously defeated handlers' direct == sql.ErrNoRows -> dead 404).
		return nil, fmt.Errorf("OpenVPN interface not found: %w", sql.ErrNoRows)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan interface: %w", err)
	}

	iface.PushRoutes = []string(pushRoutes)
	iface.PushDNS = []string(pushDNS)
	iface.PushOptions = []string(pushOptions)

	return &iface, nil
}

// scanInterfaces scans multiple rows into a slice of OpenVPNInterface structs
func (r *OpenVPNInterfacesRepository) scanInterfaces(rows *sql.Rows) ([]OpenVPNInterface, error) {
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var interfaces []OpenVPNInterface
	for rows.Next() {
		var iface OpenVPNInterface
		var pushRoutes, pushDNS, pushOptions pq.StringArray

		err := rows.Scan(
			&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
			&iface.ListenAddress, &iface.ListenPort, &iface.Protocol, &iface.DeviceType, &iface.Topology,
			&iface.ServerNetwork, &iface.ServerNetworkIPv6, &pushRoutes, &pushDNS, &pushOptions,
			&iface.CAID, &iface.ServerCert, &iface.ServerKeyEncrypted, &iface.DHParams, &iface.TLSAuthKey, &iface.TLSCryptKey,
			&iface.TLSMode, &iface.TLSCryptV2ServerKey, &iface.CRLVerify,
			&iface.AuthType, &iface.AuthUserPassVerify, &iface.AuthUserPassOptional, &iface.UsernameAsCommonName,
			&iface.Cipher, &iface.AuthDigest, &iface.TLSVersionMin, &iface.TLSCipher,
			&iface.KeepaliveInterval, &iface.KeepaliveTimeout, &iface.MaxClients, &iface.DuplicateCN, &iface.ClientToClient,
			&iface.Compress, &iface.LogFile, &iface.LogVerbosity, &iface.StatusFile, &iface.StatusInterval,
			&iface.ManagementAddress, &iface.ManagementPort, &iface.ManagementPasswordEncrypted,
			&iface.ClientConnectScript, &iface.ClientDisconnectScript, &iface.UpScript, &iface.DownScript, &iface.LearnAddressScript,
			&iface.TunMTU, &iface.Description,
			&iface.ConfigFilePath, &iface.Status, &iface.ProcessID, &iface.Autostart, &iface.SystemdEnabled,
			&iface.OverlayProviderInterfaceID, &iface.OverlayProviderVPNType, &iface.OverlayRoutingPolicy,
			&iface.CreatedAt, &iface.UpdatedAt, &iface.CAName, &iface.ClientCount, &iface.ConnectedClients,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan interface row: %w", err)
		}

		iface.PushRoutes = []string(pushRoutes)
		iface.PushDNS = []string(pushDNS)
		iface.PushOptions = []string(pushOptions)

		interfaces = append(interfaces, iface)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating interface rows: %w", err)
	}

	return interfaces, nil
}

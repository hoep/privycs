package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// MigrationService handles interface migration/clone operations between agents
type MigrationService struct {
	gateway *Gateway
}

// MigrationRequest defines what to migrate and how
type MigrationRequest struct {
	SourceAgentID           string `json:"source_agent_id"`
	TargetAgentID           string `json:"target_agent_id"`
	Protocol                string `json:"protocol"`
	InterfaceID             int    `json:"interface_id"`
	Mode                    string `json:"mode"` // clone, move
	PortOverride            int    `json:"port_override"`
	NameOverride            string `json:"name_override"`         // Custom interface name for target (auto-generated if empty)
	AddressOverride         string `json:"address_override"`      // IPv4 CIDR override for cloned interface (e.g. "10.100.115.254/24")
	IPv6AddressOverride     string `json:"ipv6_address_override"` // IPv6 CIDR to append as secondary address (e.g. "fd42:42:45::1/64")
	RegenerateKeys          bool   `json:"regenerate_keys"`
	IncludeOverlayProviders bool   `json:"include_overlay_providers"`
	IncludeConnectClients   bool   `json:"include_connect_clients"`
	IncludeEnrollmentTokens bool   `json:"include_enrollment_tokens"`
	TargetOverlayProviderID int    `json:"target_overlay_provider_id,omitempty"`
}

// MigrationPreview shows what will be migrated
type MigrationPreview struct {
	Interface             MigrationInterfaceInfo `json:"interface"`
	TargetPort            int                    `json:"target_port"`
	SuggestedName         string                 `json:"suggested_name"` // Auto-generated unique name for target
	PeersCount            int                    `json:"peers_count"`
	ConnectClientsCount   int                    `json:"connect_clients_count"`
	OverlayProvidersCount int                    `json:"overlay_providers_count"`
	EnrollmentTokensCount int                    `json:"enrollment_tokens_count"`
	PKIItemsCount         int                    `json:"pki_items_count"`
	Conflicts             []MigrationConflict    `json:"conflicts"`
	Warnings              []string               `json:"warnings"`
	EstimatedSteps        int                    `json:"estimated_steps"`
}

// MigrationInterfaceInfo describes the source interface
type MigrationInterfaceInfo struct {
	Name        string `json:"name"`
	Role        string `json:"role"`
	Protocol    string `json:"protocol"`
	CurrentPort int    `json:"current_port"`
}

// MigrationConflict describes a conflict that prevents or requires adjustment
type MigrationConflict struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// MigrationJob represents a running or completed migration
type MigrationJob struct {
	ID                string          `json:"id"`
	SourceAgentID     string          `json:"source_agent_id"`
	TargetAgentID     string          `json:"target_agent_id"`
	Protocol          string          `json:"protocol"`
	SourceInterfaceID int             `json:"source_interface_id"`
	TargetInterfaceID *int            `json:"target_interface_id"`
	Mode              string          `json:"migration_mode"`
	Status            string          `json:"status"`
	Options           json.RawMessage `json:"options"`
	Progress          int             `json:"progress"`
	ProgressDetail    string          `json:"progress_detail"`
	ErrorMessage      string          `json:"error_message"`
	ItemsTotal        int             `json:"items_total"`
	ItemsCompleted    int             `json:"items_completed"`
	RollbackData      json.RawMessage `json:"rollback_data"`
	CreatedBy         string          `json:"created_by"`
	CreatedAt         time.Time       `json:"created_at"`
	StartedAt         *time.Time      `json:"started_at"`
	CompletedAt       *time.Time      `json:"completed_at"`
}

// rollbackInfo tracks created records for potential rollback
type rollbackInfo struct {
	TargetInterfaceID         int      `json:"target_interface_id"`
	CreatedPeerIDs            []int    `json:"created_peer_ids"`
	CreatedProviderIDs        []string `json:"created_provider_ids"`
	CreatedTokenIDs           []int    `json:"created_token_ids"`
	OldProviderInterfaceID    int      `json:"old_provider_interface_id,omitempty"`
	UpdatedClientInterfaceIDs []int    `json:"updated_client_interface_ids,omitempty"`
}

// NewMigrationService creates a new migration service
func NewMigrationService(gateway *Gateway) *MigrationService {
	return &MigrationService{gateway: gateway}
}

// Preview generates a preview of what will be migrated without making changes
func (ms *MigrationService) Preview(ctx context.Context, req MigrationRequest) (*MigrationPreview, error) {
	if err := ms.validate(req); err != nil {
		return nil, err
	}

	db := ms.gateway.connectionPool.GetDB()

	switch req.Protocol {
	case "wireguard":
		return ms.previewWireguard(ctx, db, req)
	case "openvpn":
		return ms.previewOpenVPN(ctx, db, req)
	case "ipsec":
		return ms.previewIPSec(ctx, db, req)
	default:
		return nil, fmt.Errorf("unsupported protocol: %s", req.Protocol)
	}
}

// Execute runs the migration in a background goroutine
func (ms *MigrationService) Execute(ctx context.Context, req MigrationRequest, userID string) (*MigrationJob, error) {
	if err := ms.validate(req); err != nil {
		return nil, err
	}

	db := ms.gateway.connectionPool.GetDB()

	// Create job record
	optionsJSON, _ := json.Marshal(req)
	var jobID string
	err := db.QueryRowContext(ctx, `
		INSERT INTO interface_migration_jobs
			(source_agent_id, target_agent_id, protocol, source_interface_id, migration_mode, status, options, created_by, started_at)
		VALUES ($1, $2, $3, $4, $5, 'in_progress', $6, $7, CURRENT_TIMESTAMP)
		RETURNING id`,
		req.SourceAgentID, req.TargetAgentID, req.Protocol, req.InterfaceID, req.Mode, optionsJSON, userID,
	).Scan(&jobID)
	if err != nil {
		return nil, fmt.Errorf("failed to create migration job: %w", err)
	}

	job := &MigrationJob{
		ID:                jobID,
		SourceAgentID:     req.SourceAgentID,
		TargetAgentID:     req.TargetAgentID,
		Protocol:          req.Protocol,
		SourceInterfaceID: req.InterfaceID,
		Mode:              req.Mode,
		Status:            "in_progress",
		CreatedBy:         userID,
	}

	// Run migration in background
	go ms.executeMigration(job, req)

	return job, nil
}

// executeMigration runs the actual migration (called in goroutine)
func (ms *MigrationService) executeMigration(job *MigrationJob, req MigrationRequest) {
	// Background goroutine: use a fresh context (not the HTTP request context which is already done)
	ctx := context.Background()
	db := ms.gateway.connectionPool.GetDB()

	var err error
	switch req.Protocol {
	case "wireguard":
		err = ms.migrateWireguard(ctx, job, db, req)
	case "openvpn":
		err = ms.migrateOpenVPN(ctx, job, db, req)
	case "ipsec":
		err = ms.migrateIPSec(ctx, job, db, req)
	}

	if err != nil {
		logger.Info("[MigrationService] Migration %s FAILED: %v", job.ID, err)
		ms.updateJobStatus(job.ID, "failed", err.Error())
		return
	}

	// Move mode: handle provider references and cleanup source
	if req.Mode == "move" {
		var targetID int
		_ = db.QueryRowContext(ctx, `SELECT target_interface_id FROM interface_migration_jobs WHERE id = $1`, job.ID).Scan(&targetID)

		if req.Protocol == "wireguard" && targetID > 0 {
			// Check if migrated interface is a provider — update client references
			sourceRole, _ := repository.NewWireGuardSQL(db).GetInterfaceRole(ctx, req.InterfaceID)
			if sourceRole == "overlay_providers" {
				ms.updateJobProgress(job.ID, 88, "Updating client interface references...")
				for _, table := range []string{"wireguard_interfaces", "openvpn_interfaces", "ipsec_interfaces"} {
					if err := checkValidIdentifier(table); err != nil {
						logger.Error("[MigrationService] skipping invalid table %q: %v", table, err)
						continue
					}
					_, _ = db.ExecContext(ctx, fmt.Sprintf(`UPDATE %s SET overlay_provider_interface_id = $1
						WHERE overlay_provider_interface_id = $2`, table), targetID, req.InterfaceID)
				}
				logger.Info("[MigrationService] Updated overlay_provider_interface_id references: %d -> %d", req.InterfaceID, targetID)
			}
		}

		ms.updateJobProgress(job.ID, 90, "Removing source interface...")
		if cleanupErr := ms.cleanupSource(ctx, db, req); cleanupErr != nil {
			logger.Info("[MigrationService] WARNING: Source cleanup failed for job %s: %v", job.ID, cleanupErr)
		}
	}

	ms.updateJobProgress(job.ID, 100, "Migration completed")
	ms.updateJobStatus(job.ID, "completed", "")
	logger.Info("[MigrationService] Migration %s COMPLETED: %s %s from %s to %s",
		job.ID, req.Mode, req.Protocol, req.SourceAgentID, req.TargetAgentID)
}

// validate checks preconditions
func (ms *MigrationService) validate(req MigrationRequest) error {
	if req.SourceAgentID == "" || req.TargetAgentID == "" {
		return fmt.Errorf("source_agent_id and target_agent_id are required")
	}
	if req.SourceAgentID == req.TargetAgentID {
		return fmt.Errorf("source and target agent must be different")
	}
	if req.Protocol != "wireguard" && req.Protocol != "openvpn" && req.Protocol != "ipsec" {
		return fmt.Errorf("protocol must be wireguard, openvpn, or ipsec")
	}
	if req.Mode != "clone" && req.Mode != "move" {
		return fmt.Errorf("mode must be clone or move")
	}
	if req.InterfaceID <= 0 {
		return fmt.Errorf("interface_id is required")
	}

	// Check target agent is connected
	targetAgent := ms.gateway.GetAgentByID(req.TargetAgentID)
	if targetAgent == nil {
		return fmt.Errorf("target agent %s is not connected", req.TargetAgentID)
	}

	return nil
}

// ============================================================================
// IPSec Migration
// ============================================================================

func (ms *MigrationService) previewIPSec(ctx context.Context, db *sql.DB, req MigrationRequest) (*MigrationPreview, error) {
	var name, role string
	var port int
	err := db.QueryRowContext(ctx, `SELECT interface_name, COALESCE(interface_role, 'server'), COALESCE(listen_port, 500)
		FROM ipsec_interfaces WHERE id = $1 AND agent_id = $2`, req.InterfaceID, req.SourceAgentID).Scan(&name, &role, &port)
	if err != nil {
		return nil, fmt.Errorf("source IPSec interface not found: %w", err)
	}

	var connectionsCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ipsec_connections WHERE interface_id = $1`, req.InterfaceID).Scan(&connectionsCount)

	var warnings []string
	if req.RegenerateKeys {
		warnings = append(warnings, "Server certificate will be re-issued for the target agent (new CN/SAN)")
		warnings = append(warnings, "iOS/macOS mobile profiles must be regenerated (new RemoteAddress)")
	} else {
		warnings = append(warnings, "Server certificate and keys will be copied as-is -- all existing client connections work immediately")
		if req.Mode == "clone" {
			warnings = append(warnings, "Both agents share the same IPSec identity -- use DNS-based endpoint or different local_id for separation")
		}
	}
	if connectionsCount > 0 {
		warnings = append(warnings, fmt.Sprintf("%d connections will be cloned with identical settings", connectionsCount))
	}

	return &MigrationPreview{
		Interface:      MigrationInterfaceInfo{Name: name, Role: role, Protocol: "ipsec", CurrentPort: port},
		TargetPort:     port,
		PeersCount:     connectionsCount,
		PKIItemsCount:  2, // CA + server cert
		Warnings:       warnings,
		EstimatedSteps: 5 + connectionsCount,
	}, nil
}

func (ms *MigrationService) migrateIPSec(ctx context.Context, job *MigrationJob, db *sql.DB, req MigrationRequest) error {
	ms.updateJobProgress(job.ID, 5, "Copying IPSec interface...")

	// Copy interface ($3 = target name: the caller's NameOverride when
	// set, otherwise the source interface name).
	targetName := ms.migrationTargetName(ctx, db, req, "ipsec_interfaces")
	var targetInterfaceID int
	err := db.QueryRowContext(ctx, `
		INSERT INTO ipsec_interfaces
			(agent_id, interface_name, interface_type, interface_role, interface_mode,
			 listen_address, listen_port, nat_traversal, nat_port,
			 dpd_delay, dpd_timeout,
			 auth_method, local_id, ca_id, local_cert_id, local_key_encrypted, psk_encrypted,
			 ike_proposals, ike_lifetime, rekey_margin, rekey_fuzz,
			 esp_proposals, child_sa_lifetime,
			 virtual_ip_pool, virtual_ip_pool_ipv6, push_dns, push_routes,
			 overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			 status, is_running, autostart,
			 created_at, updated_at)
		SELECT $1, $3, interface_type, interface_role, interface_mode,
			listen_address, listen_port, nat_traversal, nat_port,
			dpd_delay, dpd_timeout,
			auth_method, local_id, ca_id, local_cert_id, local_key_encrypted, psk_encrypted,
			ike_proposals, ike_lifetime, rekey_margin, rekey_fuzz,
			esp_proposals, child_sa_lifetime,
			virtual_ip_pool, virtual_ip_pool_ipv6, push_dns, push_routes,
			overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			'inactive', false, autostart,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM ipsec_interfaces WHERE id = $2
		RETURNING id`,
		req.TargetAgentID, req.InterfaceID, targetName,
	).Scan(&targetInterfaceID)
	if err != nil {
		return fmt.Errorf("failed to copy IPSec interface: %w", err)
	}

	// Track the freshly-inserted target interface so every subsequent
	// error branch can call rollbackIPSec(rb) for a complete cleanup.
	rb := rollbackInfo{TargetInterfaceID: targetInterfaceID}

	// Re-point overlay_provider_interface_id via shared heuristic
	// (see applyTwinOverlayProvider). Replaces the previous explicit-
	// override-only path; cross-agent dangling refs were the silent
	// "tunnel up but whatismyip shows home IP" symptom on cloned
	// overlay_clients interfaces.
	ms.applyTwinOverlayProvider(ctx, db,
		"ipsec_interfaces", req.InterfaceID,
		"ipsec_interfaces", targetInterfaceID,
		req.TargetAgentID, req.TargetOverlayProviderID)

	ms.updateJobProgress(job.ID, 25, "Copying connections...")

	// Copy connections
	_, err = db.ExecContext(ctx, `
		INSERT INTO ipsec_connections
			(interface_id, connection_name, remote_id, remote_address, remote_port,
			 local_ts, remote_ts, connection_type, start_action, close_action, dpd_action,
			 auth_method, remote_cert_id, psk_encrypted,
			 eap_identity, eap_password_encrypted,
			 virtual_ip, virtual_ip_ipv6, request_virtual_ip,
			 user_id, peer_networks,
			 created_at, updated_at)
		SELECT $1, connection_name, remote_id, remote_address, remote_port,
			local_ts, remote_ts, connection_type, start_action, close_action, dpd_action,
			auth_method, remote_cert_id, psk_encrypted,
			eap_identity, eap_password_encrypted,
			virtual_ip, virtual_ip_ipv6, request_virtual_ip,
			user_id, peer_networks,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM ipsec_connections WHERE interface_id = $2`,
		targetInterfaceID, req.InterfaceID)
	if err != nil {
		ms.rollbackIPSec(ctx, db, rb)
		return fmt.Errorf("failed to copy IPSec connections: %w", err)
	}

	// Copy ipsec_bypass_networks rows (bypass + excluded entries) onto the
	// cloned connections. Without this the twin loses its split-tunnel
	// configuration: excluded networks are not narrowed out of the SA's
	// local_ts (every client tunnels them), bypass networks are not
	// installed as server-side routes (LAN-targeted return traffic exits
	// via the wrong gateway). Match on connection_name, which is unique
	// per interface — that is the same key the autosync engine uses to
	// pair source and clone connections.
	ms.copyIPSecConnectionBypassNetworks(ctx, db, req.InterfaceID, targetInterfaceID)

	// Copy ipsec_eap_users rows so EAP-authenticated tunnels still find
	// their usernames on the clone interface. Keyed by interface_id
	// (CASCADE FK). Without this an EAP-MSCHAPv2/EAP-MD5 IPSec setup
	// loses every configured user when twinned. Passwords are re-sealed
	// for the target agent in the re-encrypt pass below.
	ms.copyIPSecEAPUsers(ctx, db, req.InterfaceID, targetInterfaceID)

	// Cross-agent twin: the bulk copies above carried PSK + EAP password
	// blobs sealed with the SOURCE agent's key. Re-seal them for the
	// target agent so they are decryptable on the clone. The helper
	// walks both ipsec_connections (psk, eap_password) AND ipsec_eap_users
	// (password) for the given interface, so it must run AFTER the
	// connection + EAP-user copies above.
	ms.gateway.reEncryptIPSecConnectionSecretsForAgent(ctx, db, targetInterfaceID, req.SourceAgentID, req.TargetAgentID)

	// Re-home the clone's virtual-IP pool + connection virtual IPs onto
	// the address override (host part preserved). Must run before deploy.
	if req.Mode == "clone" {
		ms.rehomeIPSecClone(ctx, db, req, targetInterfaceID)
	}

	// Remap IPSec connection routing rules (overlay_clients specific)
	ms.updateJobProgress(job.ID, 40, "Remapping connection routing rules...")
	ms.remapIPSecConnectionRoutingRules(ctx, db, req.InterfaceID, targetInterfaceID)

	// Save rollback data
	rbJSON, _ := json.Marshal(rb)
	_, _ = db.ExecContext(ctx, `UPDATE interface_migration_jobs SET target_interface_id = $1, rollback_data = $2 WHERE id = $3`,
		targetInterfaceID, rbJSON, job.ID)

	// Clone + deploy the CA / server cert / per-connection remote certs so
	// the target agent owns an identical, working PKI before the interface
	// is deployed (without this the clone cannot do certificate auth).
	ms.updateJobProgress(job.ID, 45, "Cloning IPSec PKI to target agent...")
	if err := ms.gateway.cloneIPSecPKIForInterface(ctx, db, req.InterfaceID, targetInterfaceID, req.TargetAgentID); err != nil {
		ms.rollbackIPSec(ctx, db, rb)
		return fmt.Errorf("failed to clone IPSec PKI: %w", err)
	}

	// Deploy
	ms.updateJobProgress(job.ID, 50, "Deploying IPSec to target agent...")
	ms.updateJobStatus(job.ID, "deploying", "")

	if err := ms.deployIPSecToAgent(ctx, db, req.TargetAgentID, targetInterfaceID); err != nil {
		ms.rollbackIPSec(ctx, db, rb)
		return fmt.Errorf("failed to deploy IPSec: %w", err)
	}

	// Trigger overlay-routing engine for each cloned IPSec connection so
	// per-connection swanctl TS overrides + agent-side ip rules are
	// installed. Bug B (Build #2438) already copies ipsec_bypass_networks
	// rows for the clone; this is the missing step that pushes them
	// through to the agent. syncIPSecBypassNetworksToAgent is the same
	// code path the normal bypass-network add/update API takes.
	// Best-effort per connection: a failure is logged, not fatal.
	ms.updateJobProgress(job.ID, 80, "Triggering overlay-routing engine for cloned IPSec connections...")
	{
		rows, err := db.QueryContext(ctx,
			"SELECT id FROM ipsec_connections WHERE interface_id = $1", targetInterfaceID)
		if err == nil {
			var clonedIDs []int
			for rows.Next() {
				var id int
				if rows.Scan(&id) == nil {
					clonedIDs = append(clonedIDs, id)
				}
			}
			_ = rows.Close()
			for _, cid := range clonedIDs {
				ms.gateway.syncIPSecBypassNetworksToAgent(ctx, cid)
			}
			if len(clonedIDs) > 0 {
				logger.Info("[MigrationService] Triggered overlay-routing/bypass sync for %d cloned IPSec connections", len(clonedIDs))
			}
		}
	}

	ms.updateJobProgress(job.ID, 85, "IPSec deployed successfully")
	return nil
}

func (ms *MigrationService) deployIPSecToAgent(ctx context.Context, db *sql.DB, agentID string, interfaceID int) error {
	// Reuse the proven full-deploy path: regenerate the complete swanctl
	// config (certs, pools, proposals, PSK/PPK, EAP, TS overrides) on the
	// target agent in one ipsec_start_interface. The previous near-empty
	// ipsec_create_interface / ipsec_add_connection payloads left the
	// clone with an all-default, non-functional swanctl config.
	if err := ms.gateway.deployIPSecInterfaceToAgent(ctx, interfaceID); err != nil {
		return err
	}
	_ = repository.NewIPSecSQL(db).SetInterfaceActiveAndRunning(ctx, interfaceID)
	return nil
}

// ============================================================================
// Shared Helpers
// ============================================================================

func (ms *MigrationService) copyConnectCredentials(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) error {
	// Build mapping from old peer IDs to new peer IDs using public_key match
	_, err := db.ExecContext(ctx, `
		INSERT INTO connect_client_credentials (peer_id, jwt_secret, hostname, os, arch, enrolled_via, is_revoked, created_at)
		SELECT new_peer.id, encode(gen_random_bytes(64), 'hex'), cc.hostname, cc.os, cc.arch, NULL, cc.is_revoked, CURRENT_TIMESTAMP
		FROM connect_client_credentials cc
		JOIN wireguard_peers old_peer ON cc.peer_id = old_peer.id
		JOIN wireguard_peers new_peer ON new_peer.public_key = old_peer.public_key AND new_peer.interface_id = $1
		WHERE old_peer.interface_id = $2`,
		targetInterfaceID, sourceInterfaceID)
	return err
}

func (ms *MigrationService) copyEnrollmentTokens(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	_, _ = db.ExecContext(ctx, `
		INSERT INTO connect_enrollment_tokens
			(token, label, interface_id, peer_type, tunnel_type, server_networks, dns_override,
			 expires_at, max_uses, use_count, is_revoked, created_by, created_at)
		SELECT encode(gen_random_bytes(32), 'hex'), label, $1, peer_type, tunnel_type, server_networks, dns_override,
			expires_at, max_uses, 0, false, created_by, CURRENT_TIMESTAMP
		FROM connect_enrollment_tokens WHERE interface_id = $2 AND is_revoked = false`,
		targetInterfaceID, sourceInterfaceID)
}

// copyPeerBypassNetworks copies bypass network rules for overlay_clients peers
// copyOpenVPNClientBypassNetworks mirrors copyPeerBypassNetworks for the
// OpenVPN side of the peer_bypass_networks table. The table is shared by
// WG (peer_id), OpenVPN (openvpn_client_id) and IPSec (its own
// ipsec_bypass_networks table); the WG helper below only handled
// peer_id. Without this OpenVPN twin clients had ZERO bypass/excluded
// networks after migration, the CCD updater computed an empty
// route-set, and the resulting tunnel had no redirect-gateway push —
// observable as "tunnel up, whatismyip = home IP" on the cloned
// powerhouse client. Join key is certificate_cn, the OpenVPN equivalent
// of WG's public_key (every cloned client carries the source cert
// verbatim by design, so the CN matches across agents).
func (ms *MigrationService) copyOpenVPNClientBypassNetworks(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks
			(openvpn_client_id, network, enabled, priority, network_type, created_at)
		SELECT new_client.id, pbn.network, pbn.enabled, pbn.priority, pbn.network_type,
			CURRENT_TIMESTAMP
		FROM peer_bypass_networks pbn
		JOIN openvpn_clients old_client ON pbn.openvpn_client_id = old_client.id
		JOIN openvpn_clients new_client ON new_client.certificate_cn = old_client.certificate_cn
			AND new_client.interface_id = $1
		WHERE old_client.interface_id = $2
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to copy OpenVPN client bypass networks: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d OpenVPN client bypass/excluded networks", affected)
	}
}

func (ms *MigrationService) copyPeerBypassNetworks(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_bypass_networks (peer_id, network, enabled, priority, network_type, created_at)
		SELECT new_peer.id, pbn.network, pbn.enabled, pbn.priority, pbn.network_type,
			CURRENT_TIMESTAMP
		FROM peer_bypass_networks pbn
		JOIN wireguard_peers old_peer ON pbn.peer_id = old_peer.id
		JOIN wireguard_peers new_peer ON new_peer.public_key = old_peer.public_key
			AND new_peer.interface_id = $1
		WHERE old_peer.interface_id = $2
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to copy bypass networks: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d peer bypass networks", affected)
	}
}

// copyIPSecEAPUsers copies ipsec_eap_users rows from source to target IPSec
// interface. Without this an IPSec twin loses every configured EAP username,
// so EAP-MSCHAPv2 / EAP-MD5 / EAP-Identity logins silently fail on the
// clone. Keyed by interface_id (CASCADE FK to ipsec_interfaces). The
// (interface_id, username) UNIQUE constraint plus ON CONFLICT DO NOTHING
// makes the call idempotent on re-runs. Password re-encryption for cross-
// agent twin happens via the companion helper
// reEncryptIPSecEAPUserPasswordsForAgent — this helper only moves the row.
func (ms *MigrationService) copyIPSecEAPUsers(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO ipsec_eap_users
			(interface_id, username, password_encrypted, enabled,
			 created_at, updated_at)
		SELECT $1, username, password_encrypted, enabled,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM ipsec_eap_users WHERE interface_id = $2
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to copy IPSec EAP users: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d IPSec EAP users", affected)
	}
}

// copyIPSecConnectionBypassNetworks copies ipsec_bypass_networks rows
// (both 'bypass' and 'excluded' types — see network_type CHECK) for every
// connection of the source IPSec interface onto the corresponding cloned
// connection on the target interface. Match key is connection_name (unique
// per interface and stable across twin). Without this the twin loses its
// split-tunnel configuration: excluded networks are not narrowed out of
// the SA's local_ts, bypass networks are not installed as server-side
// routes — observable as "tunnel up, but LAN access broken on the clone".
//
// Extracted from the inline INSERT that lived in migrateIPSec so the IPSec
// path matches the WG/OpenVPN bypass-copy helpers in shape and logging.
func (ms *MigrationService) copyIPSecConnectionBypassNetworks(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	res, err := db.ExecContext(ctx, `
		INSERT INTO ipsec_bypass_networks
			(connection_id, network, description, enabled, priority, network_type, created_at)
		SELECT nc.id, pbn.network, pbn.description, pbn.enabled, pbn.priority, pbn.network_type, NOW()
		FROM ipsec_bypass_networks pbn
		JOIN ipsec_connections oc ON pbn.connection_id = oc.id
		JOIN ipsec_connections nc
		  ON nc.connection_name = oc.connection_name AND nc.interface_id = $1
		WHERE oc.interface_id = $2`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		logger.Warning("[MigrationService] IPSec bypass/excluded networks copy failed: %v", err)
	} else if n, _ := res.RowsAffected(); n > 0 {
		logger.Info("[MigrationService] copied %d IPSec bypass/excluded network rows", n)
	}
}

// copyInterfacePoolAssignmentsForType copies exit_pool assignments for the
// given source interface, filtered by protocol so a WG twin does not pull
// in an OpenVPN row that happened to share a numeric interface_id (the
// table is multi-protocol via interface_vpn_type). Calls from migrate*()
// pass 'wireguard' or 'openvpn'. IPSec is currently locked out by the
// table CHECK constraint and migrateIPSec deliberately does NOT call this
// helper — when the constraint is relaxed later, an 'ipsec' caller can be
// added without touching this helper.
func (ms *MigrationService) copyInterfacePoolAssignmentsForType(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int, vpnType string) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO interface_pool_assignments
			(interface_id, interface_vpn_type, pool_id, priority, weight,
			 traffic_percent, enabled, match_source_nets, match_dest_nets,
			 match_protocols, match_description, created_at, updated_at)
		SELECT $1, $3, pool_id, priority, weight,
			traffic_percent, enabled, match_source_nets, match_dest_nets,
			match_protocols, match_description, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM interface_pool_assignments
		WHERE interface_id = $2 AND interface_vpn_type = $3
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID, vpnType)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to copy %s pool assignments: %v", vpnType, err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Copied %d %s interface pool assignments", affected, vpnType)
	}
}

// reEncryptKeysForTargetAgent re-encrypts all private keys and preshared keys
// on the cloned interface from the source agent's encryption key to the target agent's key.
// This ensures the target agent can decrypt the keys for config generation and deployment.
// Without this step, keys remain encrypted with the source agent's key, causing decryption
// failures on the target agent.
func (ms *MigrationService) reEncryptKeysForTargetAgent(ctx context.Context, db *sql.DB, sourceAgentID, targetAgentID string, targetInterfaceID int) {
	km := ms.gateway.agentKeyManager

	// Re-encrypt interface private key
	var ifaceKeyEncrypted string
	err := db.QueryRowContext(ctx, `SELECT COALESCE(private_key_encrypted, '') FROM wireguard_interfaces WHERE id = $1`, targetInterfaceID).Scan(&ifaceKeyEncrypted)
	if err == nil && ifaceKeyEncrypted != "" {
		reEncrypted, err := km.ReEncryptForAgent(sourceAgentID, targetAgentID, ifaceKeyEncrypted)
		if err != nil {
			logger.Info("[MigrationService] WARNING: Failed to re-encrypt interface key for target agent %s: %v", targetAgentID, err)
		} else {
			_, _ = db.ExecContext(ctx, `UPDATE wireguard_interfaces SET private_key_encrypted = $1 WHERE id = $2`, reEncrypted, targetInterfaceID)
			logger.Info("[MigrationService] Re-encrypted interface private key for target agent %s", targetAgentID)
		}
	}

	// Re-encrypt peer keys (private_key_encrypted and preshared_key_encrypted)
	rows, err := db.QueryContext(ctx, `
		SELECT id, COALESCE(private_key_encrypted, ''), COALESCE(preshared_key_encrypted, '')
		FROM wireguard_peers WHERE interface_id = $1`, targetInterfaceID)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to query peers for key re-encryption: %v", err)
		return
	}
	defer rows.Close()

	reEncryptedCount := 0
	for rows.Next() {
		var peerID int
		var privKeyEnc, pskEnc string
		_ = rows.Scan(&peerID, &privKeyEnc, &pskEnc)

		var newPrivKey, newPSK string
		if privKeyEnc != "" {
			if re, err := km.ReEncryptForAgent(sourceAgentID, targetAgentID, privKeyEnc); err == nil {
				newPrivKey = re
			} else {
				logger.Info("[MigrationService] WARNING: Failed to re-encrypt private key for peer %d: %v", peerID, err)
			}
		}
		if pskEnc != "" {
			if re, err := km.ReEncryptForAgent(sourceAgentID, targetAgentID, pskEnc); err == nil {
				newPSK = re
			} else {
				logger.Info("[MigrationService] WARNING: Failed to re-encrypt PSK for peer %d: %v", peerID, err)
			}
		}

		if newPrivKey != "" || newPSK != "" {
			wgRepo := repository.NewWireGuardSQL(db)
			switch {
			case newPrivKey != "" && newPSK != "":
				_ = wgRepo.SetPeerEncryptedKeys(ctx, peerID, newPrivKey, newPSK)
			case newPrivKey != "":
				_ = wgRepo.SetPeerEncryptedPrivateKey(ctx, peerID, newPrivKey)
			default:
				_, _ = wgRepo.SetPeerEncryptedPresharedKey(ctx, peerID, newPSK)
			}
			reEncryptedCount++
		}
	}

	logger.Info("[MigrationService] Re-encrypted keys for %d peers on interface %d (source=%s, target=%s)", reEncryptedCount, targetInterfaceID, sourceAgentID, targetAgentID)
}

// remapClientRoutingRules copies routing rules for migrated overlay_clients peers
// Maps old client peer IDs to new peer IDs via public_key match.
// For cross-agent clones, routing_provider_peer_id is set to NULL because the exit peers
// on the source agent have different IDs than exits on the target agent.
// The GEO/latency optimizer will auto-select the correct exit on first client connect.
func (ms *MigrationService) remapClientRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	// Detect if this is a cross-agent clone (source and target on different agents)
	wgRepo := repository.NewWireGuardSQL(db)
	sourceAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, sourceInterfaceID)
	targetAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, targetInterfaceID)
	isCrossAgent := sourceAgentID != targetAgentID

	if isCrossAgent {
		logger.Info("[MigrationService] Cross-agent clone detected (%s -> %s): routing_provider_peer_id will be set to NULL (auto-select on connect)", sourceAgentID, targetAgentID)
	}

	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, peer_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 openvpn_exit_id, ipsec_overlay_exit_id, protocol_preference,
			 enabled, created_at, updated_at)
		SELECT $1, new_client.id,
			CASE WHEN $3 THEN NULL ELSE prr.routing_provider_peer_id END,
			prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'wireguard'), COALESCE(prr.exit_protocol, 'wireguard'),
			CASE WHEN $3 THEN NULL ELSE prr.openvpn_exit_id END,
			CASE WHEN $3 THEN NULL ELSE prr.ipsec_overlay_exit_id END,
			COALESCE(prr.protocol_preference, 'any'),
			prr.enabled, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_routing_rules prr
		JOIN wireguard_peers old_client ON prr.peer_id = old_client.id
		JOIN wireguard_peers new_client ON new_client.public_key = old_client.public_key
			AND new_client.interface_id = $1
		WHERE old_client.interface_id = $2
			AND prr.enabled = true
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID, isCrossAgent)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to remap client routing rules: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Remapped %d client-side routing rules (cross-agent=%v)", affected, isCrossAgent)
	}
}

// remapOpenVPNClientRoutingRules copies routing rules for migrated OpenVPN overlay_clients
// Maps old openvpn_client_id to new client IDs via certificate_cn match.
// For cross-agent clones, routing_provider_peer_id is set to NULL (auto-select on connect).
func (ms *MigrationService) remapOpenVPNClientRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	// Detect cross-agent clone
	wgRepo := repository.NewWireGuardSQL(db)
	sourceAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, sourceInterfaceID)
	targetAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, targetInterfaceID)
	isCrossAgent := sourceAgentID != targetAgentID

	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, openvpn_client_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 openvpn_exit_id, ipsec_overlay_exit_id, protocol_preference,
			 enabled, created_at, updated_at)
		SELECT $1, new_client.id,
			CASE WHEN $3 THEN NULL ELSE prr.routing_provider_peer_id END,
			prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'openvpn'), COALESCE(prr.exit_protocol, 'wireguard'),
			CASE WHEN $3 THEN NULL ELSE prr.openvpn_exit_id END,
			CASE WHEN $3 THEN NULL ELSE prr.ipsec_overlay_exit_id END,
			COALESCE(prr.protocol_preference, 'any'),
			prr.enabled, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_routing_rules prr
		JOIN openvpn_clients old_client ON prr.openvpn_client_id = old_client.id
		JOIN openvpn_clients new_client ON new_client.certificate_cn = old_client.certificate_cn
			AND new_client.interface_id = $1
		WHERE old_client.interface_id = $2
			AND prr.enabled = true
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID, isCrossAgent)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to remap OpenVPN client routing rules: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Remapped %d OpenVPN client routing rules (cross-agent=%v)", affected, isCrossAgent)
	}
}

// remapIPSecConnectionRoutingRules copies routing rules for migrated IPSec overlay_clients
// Maps old ipsec_connection_id to new connection IDs via connection_name match.
// For cross-agent clones, routing_provider_peer_id is set to NULL (auto-select on connect).
func (ms *MigrationService) remapIPSecConnectionRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) {
	// Detect cross-agent clone
	wgRepo := repository.NewWireGuardSQL(db)
	sourceAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, sourceInterfaceID)
	targetAgentID, _ := wgRepo.GetInterfaceAgentID(ctx, targetInterfaceID)
	isCrossAgent := sourceAgentID != targetAgentID

	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, ipsec_connection_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 openvpn_exit_id, ipsec_overlay_exit_id, protocol_preference,
			 enabled, created_at, updated_at)
		SELECT $1, new_conn.id,
			CASE WHEN $3 THEN NULL ELSE prr.routing_provider_peer_id END,
			prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'ipsec'), COALESCE(prr.exit_protocol, 'wireguard'),
			CASE WHEN $3 THEN NULL ELSE prr.openvpn_exit_id END,
			CASE WHEN $3 THEN NULL ELSE prr.ipsec_overlay_exit_id END,
			COALESCE(prr.protocol_preference, 'any'),
			prr.enabled, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_routing_rules prr
		JOIN ipsec_connections old_conn ON prr.ipsec_connection_id = old_conn.id
		JOIN ipsec_connections new_conn ON new_conn.connection_name = old_conn.connection_name
			AND new_conn.interface_id = $1
		WHERE old_conn.interface_id = $2
			AND prr.enabled = true
		ON CONFLICT DO NOTHING`,
		targetInterfaceID, sourceInterfaceID, isCrossAgent)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to remap IPSec connection routing rules: %v", err)
	} else if affected, _ := result.RowsAffected(); affected > 0 {
		logger.Info("[MigrationService] Remapped %d IPSec connection routing rules (cross-agent=%v)", affected, isCrossAgent)
	}
}

func (ms *MigrationService) copyOverlayProviders(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int, rb *rollbackInfo) {
	rows, err := db.QueryContext(ctx, `
		INSERT INTO wireguard_peers
			(interface_id, peer_name, provider_country_code, provider_city,
			 endpoint, public_key, preshared_key_encrypted, allowed_ips, persistent_keepalive,
			 private_key_encrypted, wg_interface_ip, network_namespace,
			 is_active, pending_deletion, created_at, updated_at)
		SELECT $1, peer_name, provider_country_code, provider_city,
			endpoint, public_key, preshared_key_encrypted, allowed_ips, persistent_keepalive,
			private_key_encrypted, wg_interface_ip, network_namespace,
			false, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM wireguard_peers WHERE interface_id = $2 AND pending_deletion = false
		RETURNING id`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		logger.Info("[MigrationService] WARNING: Failed to copy overlay providers: %v", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		_ = rows.Scan(&id)
		rb.CreatedProviderIDs = append(rb.CreatedProviderIDs, id)
	}
}

// remapPeerRoutingRules creates new routing rules pointing to the cloned provider peers.
// For each existing routing rule that uses a provider peer from the source interface,
// create a copy that points to the matching new provider peer (matched by public_key)
// on the target interface. The client peer_id stays the same (clients are on another interface).
func (ms *MigrationService) remapPeerRoutingRules(ctx context.Context, db *sql.DB, sourceInterfaceID, targetInterfaceID int) (int, error) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO peer_routing_rules
			(server_interface_id, peer_id, routing_provider_peer_id, routing_policy,
			 round_robin_region, round_robin_interval_seconds, client_protocol, exit_protocol,
			 enabled, created_at, updated_at)
		SELECT $1, prr.peer_id, new_prov.id, prr.routing_policy,
			prr.round_robin_region, prr.round_robin_interval_seconds,
			COALESCE(prr.client_protocol, 'wireguard'), COALESCE(prr.exit_protocol, 'wireguard'),
			prr.enabled, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM peer_routing_rules prr
		JOIN wireguard_peers old_prov ON prr.routing_provider_peer_id = old_prov.id
		JOIN wireguard_peers new_prov ON new_prov.public_key = old_prov.public_key
			AND new_prov.interface_id = $1
		WHERE old_prov.interface_id = $2
			AND prr.enabled = true
			AND prr.peer_id IS NOT NULL`,
		targetInterfaceID, sourceInterfaceID)
	if err != nil {
		return 0, err
	}
	affected, _ := result.RowsAffected()
	return int(affected), nil
}

// generateUniqueInterfaceName creates a unique interface name for the cloned interface.
// WireGuard interface names are limited to 15 characters by Linux.
// Strategy: use original name + numeric suffix, incrementing until unique.
func (ms *MigrationService) generateUniqueInterfaceName(ctx context.Context, db *sql.DB, req MigrationRequest) string {
	// User-specified name takes priority (validated for length)
	if req.NameOverride != "" {
		name := req.NameOverride
		if len(name) > 15 {
			name = name[:15]
		}
		return name
	}

	// Get original name
	originalName, _ := repository.NewWireGuardSQL(db).GetInterfaceName(ctx, req.InterfaceID)
	if originalName == "" {
		originalName = "wgClone"
	}

	// Check if the name is already globally unique (no other interface has it)
	var count int
	count, _ = repository.NewWireGuardSQL(db).CountInterfacesByName(ctx, originalName)
	if count <= 1 {
		return originalName
	}

	// Name already exists — generate a unique variant
	// Strip trailing digits to get the base (e.g. "wgVPNProviders1" -> "wgVPNProviders")
	base := strings.TrimRight(originalName, "0123456789")
	if base == "" {
		base = originalName
	}

	// Truncate base to leave room for suffix (max 15 chars total)
	maxBase := 13 // Leave 2 chars for suffix number
	if len(base) > maxBase {
		base = base[:maxBase]
	}

	for i := 2; i <= 99; i++ {
		candidate := fmt.Sprintf("%s%d", base, i)
		if len(candidate) > 15 {
			candidate = candidate[:15]
		}
		var exists int
		exists, _ = repository.NewWireGuardSQL(db).CountInterfacesByName(ctx, candidate)
		if exists == 0 {
			return candidate
		}
	}

	// Fallback
	return fmt.Sprintf("wg%d", time.Now().Unix()%100000)
}

// generateWireGuardKeyPair generates a new WireGuard key pair using the wg command line tool.
func generateWireGuardKeyPair() (privateKey, publicKey string, err error) {
	privCmd := exec.Command("wg", "genkey")
	privOut, err := privCmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("wg genkey failed: %w", err)
	}
	privateKey = strings.TrimSpace(string(privOut))

	pubCmd := exec.Command("wg", "pubkey")
	pubCmd.Stdin = strings.NewReader(privateKey)
	pubOut, err := pubCmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("wg pubkey failed: %w", err)
	}
	publicKey = strings.TrimSpace(string(pubOut))
	return privateKey, publicKey, nil
}

func (ms *MigrationService) cleanupSource(ctx context.Context, db *sql.DB, req MigrationRequest) error {
	// Stop interface on source agent
	agent := ms.gateway.GetAgentByID(req.SourceAgentID)
	if agent != nil {
		var name string
		switch req.Protocol {
		case "wireguard":
			name, _ = repository.NewWireGuardSQL(db).GetInterfaceName(ctx, req.InterfaceID)
			ms.gateway.sendCommandToAgent(agent, "stop_wireguard_interface", map[string]interface{}{"interface": name}, 15*time.Second)
			ms.gateway.sendCommandToAgent(agent, "delete_wireguard_interface", map[string]interface{}{"interface": name}, 15*time.Second)
		case "openvpn":
			name, _ = repository.NewOpenVPNSQL(db).GetInterfaceName(ctx, req.InterfaceID)
			ms.gateway.sendCommandToAgent(agent, "openvpn_stop", map[string]interface{}{"interface": name}, 15*time.Second)
			ms.gateway.sendCommandToAgent(agent, "openvpn_delete_interface", map[string]interface{}{"interface": name}, 15*time.Second)
		case "ipsec":
			name, _ = repository.NewIPSecSQL(db).GetInterfaceNameByID(ctx, req.InterfaceID)
			ms.gateway.sendCommandToAgent(agent, "ipsec_stop_interface", map[string]interface{}{"interface": name}, 15*time.Second)
			ms.gateway.sendCommandToAgent(agent, "ipsec_delete_interface", map[string]interface{}{"interface": name}, 15*time.Second)
		}
	}

	// Delete DB records (CASCADE handles peers/clients/connections)
	switch req.Protocol {
	case "wireguard":
		err := repository.NewWireGuardSQL(db).DeleteInterface(ctx, req.InterfaceID)
		return err
	case "openvpn":
		err := repository.NewOpenVPNSQL(db).DeleteInterface(ctx, req.InterfaceID)
		return err
	case "ipsec":
		err := repository.NewIPSecSQL(db).DeleteInterface(ctx, req.InterfaceID)
		return err
	}
	return nil
}

func (ms *MigrationService) rollbackWireguard(ctx context.Context, db *sql.DB, rb rollbackInfo) {
	if rb.TargetInterfaceID > 0 {
		// Stop the interface on the target agent before deleting from DB
		var targetAgentID, ifaceName string
		_ = db.QueryRowContext(ctx, `SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1`, rb.TargetInterfaceID).Scan(&targetAgentID, &ifaceName)
		if targetAgentID != "" && ifaceName != "" {
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "stop_wireguard_interface", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
			// Also remove the config file
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "delete_wireguard_config", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
		}
		_, _ = db.ExecContext(ctx, `DELETE FROM interface_pool_assignments WHERE interface_id = $1`, rb.TargetInterfaceID)
		_ = repository.NewWireGuardSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID)
		logger.Info("[MigrationService] Rollback: stopped and deleted interface %d (%s) on %s", rb.TargetInterfaceID, ifaceName, targetAgentID)
	}
}

// rollbackOpenVPN reverses a partially-completed OpenVPN twin/move. Mirrors
// rollbackWireguard: stops the interface on the target agent via openvpn_stop,
// removes the config via openvpn_delete_interface, deletes any
// interface_pool_assignments rows for this interface (filtered by
// interface_vpn_type='openvpn' for safety against accidental cross-protocol
// id collisions), then deletes the openvpn_interfaces row. CASCADE FKs handle
// openvpn_clients and openvpn_client_templates automatically.
func (ms *MigrationService) rollbackOpenVPN(ctx context.Context, db *sql.DB, rb rollbackInfo) {
	if rb.TargetInterfaceID > 0 {
		var targetAgentID, ifaceName string
		_ = db.QueryRowContext(ctx,
			`SELECT agent_id, interface_name FROM openvpn_interfaces WHERE id = $1`,
			rb.TargetInterfaceID).Scan(&targetAgentID, &ifaceName)
		if targetAgentID != "" && ifaceName != "" {
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "openvpn_stop", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "openvpn_delete_interface", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
		}
		_, _ = db.ExecContext(ctx,
			`DELETE FROM interface_pool_assignments WHERE interface_id = $1 AND interface_vpn_type = 'openvpn'`,
			rb.TargetInterfaceID)
		_ = repository.NewOpenVPNSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID)
		logger.Info("[MigrationService] Rollback: stopped and deleted OpenVPN interface %d (%s) on %s", rb.TargetInterfaceID, ifaceName, targetAgentID)
	}
}

// rollbackIPSec reverses a partially-completed IPSec twin/move. Mirrors
// rollbackWireguard: stops the interface on the target agent via
// ipsec_stop_interface + ipsec_delete_interface, then deletes the
// ipsec_interfaces row. CASCADE FKs handle ipsec_connections,
// ipsec_bypass_networks (via the connection->interface cascade),
// ipsec_eap_users, and ipsec_connection_templates automatically. The
// interface_pool_assignments table CHECK constraint forbids
// interface_vpn_type='ipsec' rows so no pool cleanup is needed here.
func (ms *MigrationService) rollbackIPSec(ctx context.Context, db *sql.DB, rb rollbackInfo) {
	if rb.TargetInterfaceID > 0 {
		var targetAgentID, ifaceName string
		_ = db.QueryRowContext(ctx,
			`SELECT agent_id, interface_name FROM ipsec_interfaces WHERE id = $1`,
			rb.TargetInterfaceID).Scan(&targetAgentID, &ifaceName)
		if targetAgentID != "" && ifaceName != "" {
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "ipsec_stop_interface", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "ipsec_delete_interface", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
		}
		_ = repository.NewIPSecSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID)
		logger.Info("[MigrationService] Rollback: stopped and deleted IPSec interface %d (%s) on %s", rb.TargetInterfaceID, ifaceName, targetAgentID)
	}
}

func (ms *MigrationService) resolveTargetPort(ctx context.Context, db *sql.DB, req MigrationRequest, table string) int {
	if err := checkValidIdentifier(table); err != nil {
		logger.Error("[MigrationService] resolveTargetPort rejected invalid table %q: %v — falling back to override/default", table, err)
		if req.PortOverride > 0 {
			return req.PortOverride
		}
		return 51820 // WireGuard default
	}
	if req.PortOverride > 0 {
		return req.PortOverride
	}
	var currentPort int
	_ = db.QueryRowContext(ctx, fmt.Sprintf(`SELECT COALESCE(listen_port, 51820) FROM %s WHERE id = $1`, table), req.InterfaceID).Scan(&currentPort)

	var conflict int
	_ = db.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE agent_id = $1 AND listen_port = $2`, table),
		req.TargetAgentID, currentPort).Scan(&conflict)
	if conflict > 0 {
		return ms.findNextFreePort(db, req.TargetAgentID, currentPort)
	}
	return currentPort
}

func (ms *MigrationService) findNextFreePort(db *sql.DB, agentID string, startPort int) int {
	for port := startPort + 1; port < startPort+100; port++ {
		var count int
		_ = db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM wireguard_interfaces WHERE agent_id = $1 AND listen_port = $2`, agentID, port).Scan(&count)
		if count == 0 {
			return port
		}
	}
	return startPort + 1
}

func (ms *MigrationService) findNextFreePortOpenVPN(db *sql.DB, agentID string, startPort int) int {
	for port := startPort + 1; port < startPort+100; port++ {
		var count int
		_ = db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM openvpn_interfaces WHERE agent_id = $1 AND listen_port = $2`, agentID, port).Scan(&count)
		if count == 0 {
			return port
		}
	}
	return startPort + 1
}

// Rollback reverses a failed migration
func (ms *MigrationService) Rollback(ctx context.Context, jobID string) error {
	db := ms.gateway.connectionPool.GetDB()

	var status, protocol string
	var rbJSON json.RawMessage
	err := db.QueryRowContext(ctx, `SELECT status, protocol, rollback_data FROM interface_migration_jobs WHERE id = $1`, jobID).Scan(&status, &protocol, &rbJSON)
	if err != nil {
		return fmt.Errorf("job not found: %w", err)
	}
	if status != "failed" && status != "deploying" {
		return fmt.Errorf("can only rollback failed or deploying jobs (current: %s)", status)
	}

	var rb rollbackInfo
	if err := json.Unmarshal(rbJSON, &rb); err != nil {
		return fmt.Errorf("invalid rollback data: %w", err)
	}

	// Delete created records (CASCADE handles child records)
	if rb.TargetInterfaceID > 0 {
		switch protocol {
		case "wireguard":
			_ = repository.NewWireGuardSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID)
		case "openvpn":
			_ = repository.NewOpenVPNSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID)
		case "ipsec":
			_ = repository.NewIPSecSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID)
		}
	}

	ms.updateJobStatus(jobID, "rolled_back", "")
	logger.Info("[MigrationService] Job %s rolled back successfully", jobID)
	return nil
}

// GetJob returns a migration job by ID
func (ms *MigrationService) GetJob(ctx context.Context, jobID string) (*MigrationJob, error) {
	db := ms.gateway.connectionPool.GetDB()
	job := &MigrationJob{}
	err := db.QueryRowContext(ctx, `
		SELECT id, source_agent_id, target_agent_id, protocol, source_interface_id,
			target_interface_id, migration_mode, status, options, progress,
			COALESCE(progress_detail, ''), COALESCE(error_message, ''),
			items_total, items_completed, COALESCE(created_by, ''),
			created_at, started_at, completed_at
		FROM interface_migration_jobs WHERE id = $1`, jobID).Scan(
		&job.ID, &job.SourceAgentID, &job.TargetAgentID, &job.Protocol, &job.SourceInterfaceID,
		&job.TargetInterfaceID, &job.Mode, &job.Status, &job.Options, &job.Progress,
		&job.ProgressDetail, &job.ErrorMessage,
		&job.ItemsTotal, &job.ItemsCompleted, &job.CreatedBy,
		&job.CreatedAt, &job.StartedAt, &job.CompletedAt)
	if err != nil {
		return nil, err
	}
	return job, nil
}

// ListJobs returns all migration jobs
func (ms *MigrationService) ListJobs(ctx context.Context) ([]MigrationJob, error) {
	db := ms.gateway.connectionPool.GetDB()
	rows, err := db.QueryContext(ctx, `
		SELECT id, source_agent_id, target_agent_id, protocol, source_interface_id,
			target_interface_id, migration_mode, status, progress,
			COALESCE(progress_detail, ''), COALESCE(error_message, ''),
			items_total, items_completed, COALESCE(created_by, ''),
			created_at, started_at, completed_at
		FROM interface_migration_jobs ORDER BY created_at DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []MigrationJob
	for rows.Next() {
		var job MigrationJob
		_ = rows.Scan(&job.ID, &job.SourceAgentID, &job.TargetAgentID, &job.Protocol, &job.SourceInterfaceID,
			&job.TargetInterfaceID, &job.Mode, &job.Status, &job.Progress,
			&job.ProgressDetail, &job.ErrorMessage,
			&job.ItemsTotal, &job.ItemsCompleted, &job.CreatedBy,
			&job.CreatedAt, &job.StartedAt, &job.CompletedAt)
		jobs = append(jobs, job)
	}
	return jobs, nil
}

// Job progress helpers
func (ms *MigrationService) updateJobProgress(jobID string, progress int, detail string) {
	db := ms.gateway.connectionPool.GetDB()
	_, _ = db.ExecContext(context.Background(), `UPDATE interface_migration_jobs SET progress = $1, progress_detail = $2 WHERE id = $3`,
		progress, detail, jobID)
}

func (ms *MigrationService) updateJobStatus(jobID, status, errorMsg string) {
	db := ms.gateway.connectionPool.GetDB()
	if status == "completed" || status == "failed" || status == "rolled_back" {
		_, _ = db.ExecContext(context.Background(), `UPDATE interface_migration_jobs SET status = $1, error_message = $2, completed_at = CURRENT_TIMESTAMP WHERE id = $3`,
			status, errorMsg, jobID)
	} else {
		_, _ = db.ExecContext(context.Background(), `UPDATE interface_migration_jobs SET status = $1, error_message = $2 WHERE id = $3`,
			status, errorMsg, jobID)
	}
}

// remapClonedPeerSubnets rewrites the freshly-copied peers' allowed_ips
// and wg_interface_ip from the SOURCE interface's subnet to the TARGET
// interface's subnet (clone-with-address-override). It MUST run after
// the peers have been copied onto targetInterfaceID: the UPDATEs are
// keyed by interface_id, so the historical pre-copy placement matched
// zero rows and left clones stranded in the source subnet. Host octet /
// IPv6 suffix are preserved; the REPLACE transform mirrors the original
// inline logic byte-for-byte. No-op when the subnets already match.
func (ms *MigrationService) remapClonedPeerSubnets(ctx context.Context, db *sql.DB, srcInterfaceID, targetInterfaceID int) {
	wgRepo := repository.NewWireGuardSQL(db)
	srcAddrRaw, _ := wgRepo.GetInterfaceAddress(ctx, srcInterfaceID)
	newAddrRaw, _ := wgRepo.GetInterfaceAddress(ctx, targetInterfaceID)
	if !srcAddrRaw.Valid || !newAddrRaw.Valid {
		return
	}
	srcAddresses := strings.Split(srcAddrRaw.String, ",")
	newAddresses := strings.Split(newAddrRaw.String, ",")

	// Remap IPv4 subnet (host octet preserved via prefix REPLACE)
	if len(srcAddresses) > 0 && len(newAddresses) > 0 {
		oldSubnet := services.ExtractSubnetPrefix(strings.TrimSpace(srcAddresses[0]))
		newSubnet := services.ExtractSubnetPrefix(strings.TrimSpace(newAddresses[0]))
		if oldSubnet != "" && newSubnet != "" && oldSubnet != newSubnet {
			_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET allowed_ips = REPLACE(allowed_ips, $1, $2), updated_at = CURRENT_TIMESTAMP WHERE interface_id = $3`,
				oldSubnet, newSubnet, targetInterfaceID)
			_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET wg_interface_ip = REPLACE(wg_interface_ip, $1, $2), updated_at = CURRENT_TIMESTAMP WHERE interface_id = $3 AND wg_interface_ip IS NOT NULL AND wg_interface_ip != ''`,
				oldSubnet, newSubnet, targetInterfaceID)
			logger.Info("[MigrationService] Phase 2b: remapped IPv4 peer AllowedIPs + wg_interface_ip: %s* -> %s*", oldSubnet, newSubnet)
		}
	}

	// Remap IPv6 prefix (host suffix preserved via prefix REPLACE)
	var oldIPv6Prefix, newIPv6Prefix string
	for _, addr := range srcAddresses {
		if strings.Contains(strings.TrimSpace(addr), ":") {
			oldIPv6Prefix = services.ExtractIPv6Prefix(strings.TrimSpace(addr))
			break
		}
	}
	for _, addr := range newAddresses {
		if strings.Contains(strings.TrimSpace(addr), ":") {
			newIPv6Prefix = services.ExtractIPv6Prefix(strings.TrimSpace(addr))
			break
		}
	}
	if oldIPv6Prefix != "" && newIPv6Prefix != "" && oldIPv6Prefix != newIPv6Prefix {
		_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET allowed_ips = REPLACE(allowed_ips, $1, $2), updated_at = CURRENT_TIMESTAMP WHERE interface_id = $3`,
			oldIPv6Prefix, newIPv6Prefix, targetInterfaceID)
		logger.Info("[MigrationService] Phase 2b: remapped IPv6 peer AllowedIPs: %s* -> %s*", oldIPv6Prefix, newIPv6Prefix)
	}
}

// prefixReplace re-homes one address column in place: every value under
// idCol=idVal has the subnet prefix oldP swapped for newP, preserving
// the host part (10.8.0.5 -> 10.101.114.5). The column is read and
// written via ::text so it works for text, cidr and inet columns;
// castType ("cidr" / "inet" / "" for text-like) casts the REPLACE
// result back to the column's type — Postgres rejects a bare text
// expression assigned to a cidr/inet column. No-op when either prefix
// is empty or they match. table/column/idCol/castType are fixed caller
// literals — no injection surface.
func prefixReplace(ctx context.Context, db *sql.DB, table, column, idCol string, idVal int, oldP, newP, castType string) {
	if oldP == "" || newP == "" || oldP == newP {
		return
	}
	expr := fmt.Sprintf("REPLACE(%s::text, $1, $2)", column)
	if castType != "" {
		expr += "::" + castType
	}
	_, _ = db.ExecContext(ctx, fmt.Sprintf(
		"UPDATE %s SET %s = %s WHERE %s = $3 AND %s IS NOT NULL AND %s::text <> ''",
		table, column, expr, idCol, column, column), oldP, newP, idVal)
}

// rehomeOpenVPNClone re-homes a freshly-cloned OpenVPN interface and its
// clients onto the caller's AddressOverride / IPv6AddressOverride. Prior
// to this the clone kept the SOURCE subnet and client IPs verbatim —
// only the WireGuard migrate path re-homed. No-op without an override.
func (ms *MigrationService) rehomeOpenVPNClone(ctx context.Context, db *sql.DB, req MigrationRequest, targetInterfaceID int) {
	var srcV4, srcV6 sql.NullString
	_ = db.QueryRowContext(ctx,
		"SELECT COALESCE(server_network,''), COALESCE(server_network_ipv6,'') FROM openvpn_interfaces WHERE id = $1",
		req.InterfaceID).Scan(&srcV4, &srcV6)

	if req.AddressOverride != "" {
		oldP, newP := services.ExtractSubnetPrefix(srcV4.String), services.ExtractSubnetPrefix(req.AddressOverride)
		prefixReplace(ctx, db, "openvpn_interfaces", "server_network", "id", targetInterfaceID, oldP, newP, "")
		prefixReplace(ctx, db, "openvpn_clients", "assigned_ip", "interface_id", targetInterfaceID, oldP, newP, "inet")
		prefixReplace(ctx, db, "openvpn_clients", "ccd_config", "interface_id", targetInterfaceID, oldP, newP, "")
		logger.Info("[MigrationService] OpenVPN clone %d: re-homed IPv4 %s* -> %s*", targetInterfaceID, oldP, newP)
	}
	if req.IPv6AddressOverride != "" {
		oldP, newP := services.ExtractIPv6Prefix(srcV6.String), services.ExtractIPv6Prefix(req.IPv6AddressOverride)
		prefixReplace(ctx, db, "openvpn_interfaces", "server_network_ipv6", "id", targetInterfaceID, oldP, newP, "")
		prefixReplace(ctx, db, "openvpn_clients", "assigned_ip_ipv6", "interface_id", targetInterfaceID, oldP, newP, "inet")
		prefixReplace(ctx, db, "openvpn_clients", "ccd_config", "interface_id", targetInterfaceID, oldP, newP, "")
		logger.Info("[MigrationService] OpenVPN clone %d: re-homed IPv6 %s* -> %s*", targetInterfaceID, oldP, newP)
	}
}

// rehomeIPSecClone re-homes a freshly-cloned IPSec interface's virtual-IP
// pool and its connections' virtual IPs onto the caller's
// AddressOverride / IPv6AddressOverride. No-op without an override.
func (ms *MigrationService) rehomeIPSecClone(ctx context.Context, db *sql.DB, req MigrationRequest, targetInterfaceID int) {
	// virtual_ip_pool / virtual_ip_pool_ipv6 are cidr-typed — cast to
	// text before COALESCE, or the query errors ('' is not valid cidr).
	var srcV4, srcV6 sql.NullString
	_ = db.QueryRowContext(ctx,
		"SELECT COALESCE(virtual_ip_pool::text,''), COALESCE(virtual_ip_pool_ipv6::text,'') FROM ipsec_interfaces WHERE id = $1",
		req.InterfaceID).Scan(&srcV4, &srcV6)

	if req.AddressOverride != "" {
		oldP, newP := services.ExtractSubnetPrefix(srcV4.String), services.ExtractSubnetPrefix(req.AddressOverride)
		prefixReplace(ctx, db, "ipsec_interfaces", "virtual_ip_pool", "id", targetInterfaceID, oldP, newP, "cidr")
		prefixReplace(ctx, db, "ipsec_connections", "virtual_ip", "interface_id", targetInterfaceID, oldP, newP, "")
		logger.Info("[MigrationService] IPSec clone %d: re-homed IPv4 %s* -> %s*", targetInterfaceID, oldP, newP)
	}
	if req.IPv6AddressOverride != "" {
		oldP, newP := services.ExtractIPv6Prefix(srcV6.String), services.ExtractIPv6Prefix(req.IPv6AddressOverride)
		prefixReplace(ctx, db, "ipsec_interfaces", "virtual_ip_pool_ipv6", "id", targetInterfaceID, oldP, newP, "cidr")
		prefixReplace(ctx, db, "ipsec_connections", "virtual_ip_ipv6", "interface_id", targetInterfaceID, oldP, newP, "")
		logger.Info("[MigrationService] IPSec clone %d: re-homed IPv6 %s* -> %s*", targetInterfaceID, oldP, newP)
	}
}

// resolveTwinOverlayProvider picks the overlay-provider interface id the
// cloned interface should reference on the target agent. The bulk INSERT
// in each migrateXxx() copies the source's overlay_provider_interface_id
// verbatim, which after a cross-agent twin leaves a dangling reference
// to a row that lives on the *source* agent: traffic on the clone tries
// to route via an exit pool that does not exist on its host -> tunnel
// stays up but no packets find an egress (observed as
// "whatismyip shows home IP" on ovnShield2 / ipsShield2).
//
// Priority of resolution:
//
//  1. Explicit user override -- req.TargetOverlayProviderID set in the
//     migration request from the UI's twin-dialog.
//  2. Auto-match -- look on the target agent for an interface with
//     interface_role='overlay_providers' and a matching protocol family.
//     If exactly one exists, use it; if many exist, refuse to guess.
//  3. None -- source has no overlay-provider at all (regular non-overlay
//     interface). No remap needed.
//
// Returns (resolvedID, decision). The decision string is reflected in
// the migration log so the operator can see how the choice was made,
// and in the future surfaced in the preview-API for the UI.
//
// decision values:
//   - "explicit"      operator-set in the request
//   - "auto-matched"  exactly one candidate on target agent
//   - "none-needed"   source has no overlay-provider
//   - "no-match"      source has one, but target agent has none of that
//     protocol -- target_interface.overlay_provider_id
//     must be set to NULL by the caller
//   - "ambiguous"     target agent has multiple candidates -- caller
//     should NULL the column and emit an operator hint
//   - "query-error"   DB error reading source or target lists
func (ms *MigrationService) resolveTwinOverlayProvider(
	ctx context.Context, db *sql.DB,
	sourceTable string,
	sourceInterfaceID int,
	targetAgentID string,
	userOverride int,
) (resolvedID int, decision string) {
	if userOverride > 0 {
		return userOverride, "explicit"
	}

	var srcProviderID sql.NullInt64
	var srcProviderVPNType sql.NullString
	// wireguard_interfaces has NO overlay_provider_vpn_type column (only
	// openvpn_interfaces / ipsec_interfaces do). Selecting it from the WG table
	// fails the whole query -> "query-error" -> NULL, which silently broke the
	// provider auto-detect for EVERY WireGuard/AmneziaWG shield twin. A WG/AWG
	// shield's provider always lives in wireguard_interfaces, so the type is
	// implicit; select only the column that exists for that table.
	if sourceTable == "wireguard_interfaces" {
		if err := db.QueryRowContext(ctx,
			"SELECT overlay_provider_interface_id FROM wireguard_interfaces WHERE id = $1",
			sourceInterfaceID).Scan(&srcProviderID); err != nil {
			return 0, "query-error"
		}
	} else if err := db.QueryRowContext(ctx,
		"SELECT overlay_provider_interface_id, overlay_provider_vpn_type FROM "+sourceTable+" WHERE id = $1",
		sourceInterfaceID).Scan(&srcProviderID, &srcProviderVPNType); err != nil {
		return 0, "query-error"
	}
	if !srcProviderID.Valid || srcProviderID.Int64 == 0 {
		return 0, "none-needed"
	}

	providerVPNType := ""
	if srcProviderVPNType.Valid {
		providerVPNType = strings.ToLower(strings.TrimSpace(srcProviderVPNType.String))
	}

	// Map vpn_type -> provider-side interface table.
	// "amneziawg" lives in wireguard_interfaces.
	var providerTable string
	switch providerVPNType {
	case "wireguard", "amneziawg", "":
		providerTable = "wireguard_interfaces"
	case "openvpn":
		providerTable = "openvpn_interfaces"
	case "ipsec":
		providerTable = "ipsec_interfaces"
	default:
		providerTable = "wireguard_interfaces"
	}

	// #nosec G202 -- providerTable is one of three internal constants
	// ("wireguard_interfaces"/"openvpn_interfaces"/"ipsec_interfaces"),
	// not user input
	rows, err := db.QueryContext(ctx,
		"SELECT id FROM "+providerTable+
			" WHERE agent_id = $1 AND interface_role = 'overlay_providers' ORDER BY id",
		targetAgentID)
	if err != nil {
		return 0, "query-error"
	}
	defer rows.Close()
	var matches []int
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			matches = append(matches, id)
		}
	}
	switch len(matches) {
	case 0:
		return 0, "no-match"
	case 1:
		return matches[0], "auto-matched"
	default:
		return 0, "ambiguous"
	}
}

// applyTwinOverlayProvider runs the heuristic and writes the result onto
// the cloned interface row. Centralised so all three migrateXxx() paths
// log the same decision/outcome and never leave a cross-agent dangling
// reference behind.
func (ms *MigrationService) applyTwinOverlayProvider(
	ctx context.Context, db *sql.DB,
	sourceTable string,
	sourceInterfaceID int,
	targetTable string,
	targetInterfaceID int,
	targetAgentID string,
	userOverride int,
) {
	resolvedID, decision := ms.resolveTwinOverlayProvider(
		ctx, db, sourceTable, sourceInterfaceID, targetAgentID, userOverride)

	switch decision {
	case "explicit", "auto-matched":
		// #nosec G202 -- targetTable is one of three internal constants, not user input
		_, _ = db.ExecContext(ctx,
			"UPDATE "+targetTable+" SET overlay_provider_interface_id = $1 WHERE id = $2",
			resolvedID, targetInterfaceID)
		logger.Info("[MigrationService] overlay_provider for cloned %s id=%d -> %d (%s)",
			targetTable, targetInterfaceID, resolvedID, decision)
	case "none-needed":
		// Source had no provider; nothing to do (verbatim copy already
		// carried NULL/0).
	case "no-match", "ambiguous", "query-error":
		// Refuse to keep the cross-agent ref the bulk INSERT copied;
		// NULL it out so the operator gets a clean dangling-free row
		// and can pick a provider via the UI before re-deploying.
		// #nosec G202 -- targetTable is one of three internal constants, not user input
		_, _ = db.ExecContext(ctx,
			"UPDATE "+targetTable+" SET overlay_provider_interface_id = NULL WHERE id = $1",
			targetInterfaceID)
		logger.Warning("[MigrationService] overlay_provider for cloned %s id=%d -> NULL (%s on agent %s; operator must set manually)",
			targetTable, targetInterfaceID, decision, targetAgentID)
	}
}

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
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
			var sourceRole string
			_ = db.QueryRowContext(ctx, `SELECT COALESCE(interface_role, '') FROM wireguard_interfaces WHERE id = $1`, req.InterfaceID).Scan(&sourceRole)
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
// WireGuard Migration
// ============================================================================

func (ms *MigrationService) previewWireguard(ctx context.Context, db *sql.DB, req MigrationRequest) (*MigrationPreview, error) {
	// Get source interface
	var name, role string
	var port int
	err := db.QueryRowContext(ctx, `SELECT interface_name, COALESCE(interface_role, 'server'), COALESCE(listen_port, 51820)
		FROM wireguard_interfaces WHERE id = $1 AND agent_id = $2`, req.InterfaceID, req.SourceAgentID).Scan(&name, &role, &port)
	if err != nil {
		return nil, fmt.Errorf("source interface not found: %w", err)
	}

	// Count peers
	var peersCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1`, req.InterfaceID).Scan(&peersCount)

	// Count connect clients
	var connectCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM connect_client_credentials cc
		JOIN wireguard_peers wp ON cc.peer_id = wp.id WHERE wp.interface_id = $1`, req.InterfaceID).Scan(&connectCount)

	// Count overlay providers
	var overlayCount int
	if req.IncludeOverlayProviders {
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM overlay_provider_peers WHERE interface_id = $1`, req.InterfaceID).Scan(&overlayCount)
	}

	// Count enrollment tokens
	var tokenCount int
	if req.IncludeEnrollmentTokens {
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM connect_enrollment_tokens WHERE interface_id = $1`, req.InterfaceID).Scan(&tokenCount)
	}

	// Count overlay_clients specific data
	var bypassNetworkCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM peer_bypass_networks pbn
		JOIN wireguard_peers wp ON pbn.peer_id = wp.id
		WHERE wp.interface_id = $1`, req.InterfaceID).Scan(&bypassNetworkCount)

	var routingRulesCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM peer_routing_rules prr
		JOIN wireguard_peers wp ON prr.peer_id = wp.id
		WHERE wp.interface_id = $1`, req.InterfaceID).Scan(&routingRulesCount)

	// Check overlay provider link
	var overlayProviderID sql.NullInt64
	_ = db.QueryRowContext(ctx, `SELECT overlay_provider_interface_id FROM wireguard_interfaces WHERE id = $1`,
		req.InterfaceID).Scan(&overlayProviderID)

	// Check port conflicts on target
	targetPort := port
	if req.PortOverride > 0 {
		targetPort = req.PortOverride
	}
	var conflicts []MigrationConflict
	var portConflict int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wireguard_interfaces WHERE agent_id = $1 AND listen_port = $2`,
		req.TargetAgentID, targetPort).Scan(&portConflict)
	if portConflict > 0 {
		nextPort := ms.findNextFreePort(db, req.TargetAgentID, targetPort)
		conflicts = append(conflicts, MigrationConflict{
			Type:    "port",
			Message: fmt.Sprintf("Port %d already in use on target agent, will use %d", targetPort, nextPort),
		})
		targetPort = nextPort
	}

	// Check name conflicts
	var nameConflict int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wireguard_interfaces WHERE agent_id = $1 AND interface_name = $2`,
		req.TargetAgentID, name).Scan(&nameConflict)
	if nameConflict > 0 {
		conflicts = append(conflicts, MigrationConflict{
			Type:    "name",
			Message: fmt.Sprintf("Interface name '%s' already exists on target agent", name),
		})
	}

	// Warnings
	var warnings []string
	if peersCount > 0 && !req.RegenerateKeys {
		warnings = append(warnings, fmt.Sprintf("%d peers reference the current server endpoint -- clients may need config update after migration", peersCount))
	}
	if connectCount > 0 {
		warnings = append(warnings, fmt.Sprintf("%d connect-clients will need endpoint update (or update DNS record)", connectCount))
	}
	if req.RegenerateKeys {
		warnings = append(warnings, "New keys will be generated -- all peers need updated server public key")
	}

	// Count peer routing rules that reference provider peers on this interface
	var routingRuleCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM peer_routing_rules prr
		JOIN wireguard_peers p ON prr.routing_provider_peer_id = p.id
		WHERE p.interface_id = $1 AND prr.enabled = true`, req.InterfaceID).Scan(&routingRuleCount)
	if routingRuleCount > 0 {
		warnings = append(warnings, fmt.Sprintf("%d peer routing rules will be remapped to new provider peer IDs", routingRuleCount))
	}

	// Move mode: warn about client interfaces referencing this provider
	if req.Mode == "move" {
		var clientRefCount int
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wireguard_interfaces WHERE overlay_provider_interface_id = $1`, req.InterfaceID).Scan(&clientRefCount)
		var ovpnRefCount int
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM openvpn_interfaces WHERE overlay_provider_interface_id = $1`, req.InterfaceID).Scan(&ovpnRefCount)
		var ipsecRefCount int
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ipsec_interfaces WHERE overlay_provider_interface_id = $1`, req.InterfaceID).Scan(&ipsecRefCount)
		totalRefs := clientRefCount + ovpnRefCount + ipsecRefCount
		if totalRefs > 0 {
			warnings = append(warnings, fmt.Sprintf("%d client interface(s) reference this as overlay provider -- their references will be updated to the new interface", totalRefs))
		}
	}

	// Overlay client warnings
	if overlayProviderID.Valid && role == "overlay_clients" {
		if bypassNetworkCount > 0 {
			warnings = append(warnings, fmt.Sprintf("%d bypass network rules will be copied", bypassNetworkCount))
		}
		if routingRulesCount > 0 {
			warnings = append(warnings, fmt.Sprintf("%d client routing rules will be remapped", routingRulesCount))
		}
		warnings = append(warnings, fmt.Sprintf("Overlay provider link (ID %d) will be preserved", overlayProviderID.Int64))
	}

	steps := 3 + peersCount // create + start + autostart + peers
	if req.IncludeOverlayProviders {
		steps += overlayCount * 4 // namespace_create + setup_routing + start_wg + activate
	}

	suggestedName := ms.generateUniqueInterfaceName(ctx, db, req)

	return &MigrationPreview{
		Interface: MigrationInterfaceInfo{
			Name:        name,
			Role:        role,
			Protocol:    "wireguard",
			CurrentPort: port,
		},
		TargetPort:            targetPort,
		SuggestedName:         suggestedName,
		PeersCount:            peersCount,
		ConnectClientsCount:   connectCount,
		OverlayProvidersCount: overlayCount,
		EnrollmentTokensCount: tokenCount,
		Conflicts:             conflicts,
		Warnings:              warnings,
		EstimatedSteps:        steps,
	}, nil
}

func (ms *MigrationService) migrateWireguard(ctx context.Context, job *MigrationJob, db *sql.DB, req MigrationRequest) error {
	ms.updateJobProgress(job.ID, 5, "Copying interface record...")

	// Determine target port
	targetPort := ms.resolveTargetPort(ctx, db, req, "wireguard_interfaces")

	// Generate unique interface name for the target agent.
	// Linux WireGuard interface names are limited to 15 characters.
	targetName := ms.generateUniqueInterfaceName(ctx, db, req)

	// Phase 1: Copy interface record (including PostUp/PostDown for NAT/routing).
	// AWG obfuscation columns are migrated as-is from source — if the source
	// interface had `obfuscation_enabled=true` the migrated copy keeps the same
	// AWG configuration. Capability of the TARGET agent must be verified by the
	// caller before initiating migration; if the target agent is not AWG-capable
	// the interface will fall back to vanilla WireGuard at apply time and the
	// agent will reject the variant in its WS command path.
	var targetInterfaceID int
	err := db.QueryRowContext(ctx, `
		INSERT INTO wireguard_interfaces
			(agent_id, interface_name, interface_type, interface_role, interface_mode,
			 listen_port, address, private_key_encrypted, public_key, dns, mtu,
			 pre_up, post_up, pre_down, post_down,
			 status, autostart, systemd_enabled,
			 fw_mark, description, overlay_provider_interface_id, overlay_routing_policy,
			 obfuscation_enabled, obfuscation_config,
			 created_at, updated_at)
		SELECT $1, $4, interface_type, interface_role, interface_mode,
			$2, address, private_key_encrypted, public_key, dns, mtu,
			pre_up, post_up, pre_down, post_down,
			'inactive', autostart, false,
			fw_mark, description, overlay_provider_interface_id, overlay_routing_policy,
			obfuscation_enabled, obfuscation_config,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM wireguard_interfaces WHERE id = $3
		RETURNING id`,
		req.TargetAgentID, targetPort, req.InterfaceID, targetName,
	).Scan(&targetInterfaceID)
	if err != nil {
		return fmt.Errorf("failed to copy interface: %w", err)
	}

	// Re-point overlay_provider_interface_id via the shared heuristic:
	// user override > auto-match on target agent > NULL. The bulk INSERT
	// above copied the source's value verbatim, which on a cross-agent
	// twin would leave a dangling reference to an interface that lives
	// on the source agent.
	ms.applyTwinOverlayProvider(ctx, db,
		"wireguard_interfaces", req.InterfaceID,
		"wireguard_interfaces", targetInterfaceID,
		req.TargetAgentID, req.TargetOverlayProviderID)

	// Apply address overrides for clone mode
	if req.Mode == "clone" && (req.AddressOverride != "" || req.IPv6AddressOverride != "") {
		// Source-vs-target subnet remap of the copied peers happens in
		// Phase 2b (remapClonedPeerSubnets); here we only set the target
		// interface ADDRESS, whose row already exists pre-copy.
		newAddress := req.AddressOverride
		if newAddress == "" {
			var targetAddr sql.NullString
			_ = db.QueryRowContext(ctx, "SELECT address FROM wireguard_interfaces WHERE id = $1", targetInterfaceID).Scan(&targetAddr)
			newAddress = targetAddr.String
		}
		if req.IPv6AddressOverride != "" && newAddress != "" {
			newAddress = newAddress + "," + req.IPv6AddressOverride
		}
		if newAddress != "" {
			_, err = db.ExecContext(ctx, "UPDATE wireguard_interfaces SET address = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2",
				newAddress, targetInterfaceID)
			if err != nil {
				return fmt.Errorf("failed to apply address override: %w", err)
			}

			// Peer AllowedIPs / wg_interface_ip subnet remap is performed
			// in Phase 2b (remapClonedPeerSubnets), AFTER the peers are
			// copied onto the target interface. Running it here matched
			// zero rows because no peer existed on targetInterfaceID yet,
			// leaving cloned peers stranded in the SOURCE subnet (wrong
			// client-config Address + broken shielded policy routing on
			// the target agent). The target interface ADDRESS update
			// above stays here: that row already exists pre-copy.
		}
	}

	// Remap PostUp/PostDown/PreDown rules: replace source interface name and subnets
	if req.Mode == "clone" {
		var srcName string
		_ = db.QueryRowContext(ctx, "SELECT interface_name FROM wireguard_interfaces WHERE id = $1", req.InterfaceID).Scan(&srcName)
		if srcName != "" && srcName != targetName {
			// Replace interface name (e.g. wgMobile1 -> wgMobile2)
			for _, col := range []string{"post_up", "post_down", "pre_down", "pre_up"} {
				if err := checkValidIdentifier(col); err != nil {
					logger.Error("[MigrationService] skipping invalid column %q: %v", col, err)
					continue
				}
				_, _ = db.ExecContext(ctx, fmt.Sprintf(`UPDATE wireguard_interfaces SET %s = REPLACE(%s, $1, $2) WHERE id = $3`, col, col),
					srcName, targetName, targetInterfaceID)
			}
			logger.Info("[MigrationService] Remapped PostUp/PostDown interface name: %s -> %s", srcName, targetName)
		}

		// Replace IPv4 subnet in PostUp/PostDown (e.g. 10.100.110.0/24 -> 10.101.110.0/24)
		if req.AddressOverride != "" {
			var srcAddr string
			_ = db.QueryRowContext(ctx, "SELECT address FROM wireguard_interfaces WHERE id = $1", req.InterfaceID).Scan(&srcAddr)
			if srcAddr != "" {
				srcParts := strings.Split(srcAddr, ",")
				oldV4Prefix := extractSubnetPrefix(strings.TrimSpace(srcParts[0]))
				newV4Prefix := extractSubnetPrefix(req.AddressOverride)
				if oldV4Prefix != "" && newV4Prefix != "" && oldV4Prefix != newV4Prefix {
					// e.g. "10.100.110." -> "10.101.110." in iptables rules and routes
					oldSubnetCIDR := oldV4Prefix + "0/24"
					newSubnetCIDR := newV4Prefix + "0/24"
					for _, col := range []string{"post_up", "post_down", "pre_down"} {
						if err := checkValidIdentifier(col); err != nil {
							logger.Error("[MigrationService] skipping invalid column %q: %v", col, err)
							continue
						}
						_, _ = db.ExecContext(ctx, fmt.Sprintf(`UPDATE wireguard_interfaces SET %s = REPLACE(REPLACE(%s, $1, $2), $3, $4) WHERE id = $5`, col, col),
							oldSubnetCIDR, newSubnetCIDR, oldV4Prefix, newV4Prefix, targetInterfaceID)
					}
					logger.Info("[MigrationService] Remapped PostUp/PostDown IPv4: %s -> %s", oldV4Prefix, newV4Prefix)
				}

				// Replace IPv6 prefix in PostUp/PostDown
				var oldV6Prefix, newV6Prefix string
				for _, s := range srcParts {
					if strings.Contains(strings.TrimSpace(s), ":") {
						oldV6Prefix = extractIPv6Prefix(strings.TrimSpace(s))
						break
					}
				}
				if req.IPv6AddressOverride != "" {
					newV6Prefix = extractIPv6Prefix(req.IPv6AddressOverride)
				}
				if oldV6Prefix != "" && newV6Prefix != "" && oldV6Prefix != newV6Prefix {
					for _, col := range []string{"post_up", "post_down", "pre_down"} {
						if err := checkValidIdentifier(col); err != nil {
							logger.Error("[MigrationService] skipping invalid column %q: %v", col, err)
							continue
						}
						_, _ = db.ExecContext(ctx, fmt.Sprintf(`UPDATE wireguard_interfaces SET %s = REPLACE(%s, $1, $2) WHERE id = $3`, col, col),
							oldV6Prefix, newV6Prefix, targetInterfaceID)
					}
					logger.Info("[MigrationService] Remapped PostUp/PostDown IPv6: %s -> %s", oldV6Prefix, newV6Prefix)
				}
			}
		}
	}

	rb := rollbackInfo{TargetInterfaceID: targetInterfaceID}
	ms.updateJobProgress(job.ID, 15, "Copying peers...")

	// Phase 2: Copy peers (including encrypted key columns for config download)
	rows, err := db.QueryContext(ctx, `
		INSERT INTO wireguard_peers
			(interface_id, public_key, peer_name, preshared_key_encrypted,
			 private_key_encrypted, encryption_method, endpoint, allowed_ips,
			 persistent_keepalive, peer_type, routing_policy, routing_provider_peer_id,
			 provider_country_code, provider_city, wg_interface_ip, peer_networks, server_networks,
			 user_id, country_code, network_namespace, overlay_autostart,
			 obfuscation_overrides,
			 created_at, updated_at)
		SELECT $1, public_key, peer_name, preshared_key_encrypted,
			private_key_encrypted, encryption_method, endpoint, allowed_ips,
			persistent_keepalive, peer_type, routing_policy, NULL,
			provider_country_code, provider_city, wg_interface_ip, peer_networks, server_networks,
			user_id, country_code, network_namespace, overlay_autostart,
			obfuscation_overrides,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM wireguard_peers WHERE interface_id = $2
		RETURNING id`,
		targetInterfaceID, req.InterfaceID,
	)
	if err != nil {
		ms.rollbackWireguard(ctx, db, rb)
		return fmt.Errorf("failed to copy peers: %w", err)
	}
	for rows.Next() {
		var peerID int
		_ = rows.Scan(&peerID)
		rb.CreatedPeerIDs = append(rb.CreatedPeerIDs, peerID)
	}
	_ = rows.Close()

	peerCount := len(rb.CreatedPeerIDs)
	ms.updateJobProgress(job.ID, 30, fmt.Sprintf("Copied %d peers", peerCount))

	// Phase 2b: Remap cloned peer subnets to the target interface's
	// subnet. MUST run here (after Phase 2) — the peers now exist on
	// targetInterfaceID so the interface_id-keyed UPDATEs match. Same
	// gate as the historical inline block: clone with an address
	// override. No-op when source and target subnets already match.
	if req.Mode == "clone" && peerCount > 0 && (req.AddressOverride != "" || req.IPv6AddressOverride != "") {
		ms.updateJobProgress(job.ID, 31, "Remapping cloned peer subnets...")
		ms.remapClonedPeerSubnets(ctx, db, req.InterfaceID, targetInterfaceID)
	}

	// Phase 3: Copy connect client credentials (map old peer IDs to new)
	if req.IncludeConnectClients && peerCount > 0 {
		ms.updateJobProgress(job.ID, 35, "Copying connect client credentials...")
		err = ms.copyConnectCredentials(ctx, db, req.InterfaceID, targetInterfaceID)
		if err != nil {
			logger.Info("[MigrationService] WARNING: Failed to copy connect credentials: %v", err)
		}
	}

	// Phase 3b: Copy peer bypass networks (overlay_clients specific)
	if peerCount > 0 {
		ms.updateJobProgress(job.ID, 36, "Copying peer bypass networks...")
		ms.copyPeerBypassNetworks(ctx, db, req.InterfaceID, targetInterfaceID)
	}

	// Phase 3c: Copy interface pool assignments (overlay exit pool links)
	ms.updateJobProgress(job.ID, 37, "Copying interface pool assignments...")
	ms.copyInterfacePoolAssignmentsForType(ctx, db, req.InterfaceID, targetInterfaceID, "wireguard")

	// Phase 3d: Remap client-side peer routing rules (overlay_clients peers -> same provider exits)
	if peerCount > 0 {
		ms.updateJobProgress(job.ID, 38, "Remapping client routing rules...")
		ms.remapClientRoutingRules(ctx, db, req.InterfaceID, targetInterfaceID)
	}

	// Phase 3e: Re-encrypt keys for target agent (cross-agent clone only)
	// Keys in DB are encrypted with source agent's key. For the target agent to decrypt
	// them (e.g., config downloads, deploy), they must be re-encrypted with the target agent's key.
	if req.SourceAgentID != req.TargetAgentID {
		ms.updateJobProgress(job.ID, 39, "Re-encrypting keys for target agent...")
		ms.reEncryptKeysForTargetAgent(ctx, db, req.SourceAgentID, req.TargetAgentID, targetInterfaceID)
	}

	// Phase 4: Copy enrollment tokens
	if req.IncludeEnrollmentTokens {
		ms.updateJobProgress(job.ID, 40, "Copying enrollment tokens...")
		ms.copyEnrollmentTokens(ctx, db, req.InterfaceID, targetInterfaceID)
	}

	// Phase 5: Copy overlay providers
	if req.IncludeOverlayProviders {
		ms.updateJobProgress(job.ID, 45, "Copying overlay providers...")
		ms.copyOverlayProviders(ctx, db, req.InterfaceID, targetInterfaceID, &rb)
	}

	// Phase 5b: Remap peer routing rules to new provider peer IDs
	if peerCount > 0 {
		ms.updateJobProgress(job.ID, 48, "Remapping peer routing rules...")
		remapped, remapErr := ms.remapPeerRoutingRules(ctx, db, req.InterfaceID, targetInterfaceID)
		if remapErr != nil {
			logger.Info("[MigrationService] WARNING: Failed to remap peer routing rules: %v", remapErr)
		} else if remapped > 0 {
			logger.Info("[MigrationService] Remapped %d peer routing rules to new provider peer IDs", remapped)
		}
	}

	// Save rollback data
	rbJSON, _ := json.Marshal(rb)
	_, _ = db.ExecContext(ctx, `UPDATE interface_migration_jobs SET target_interface_id = $1, rollback_data = $2,
		items_total = $3 WHERE id = $4`, targetInterfaceID, rbJSON, peerCount, job.ID)

	// Phase 6: Deploy to target agent
	ms.updateJobProgress(job.ID, 50, "Deploying interface to target agent...")
	ms.updateJobStatus(job.ID, "deploying", "")

	if err := ms.deployWireguardToAgent(ctx, db, req.SourceAgentID, req.TargetAgentID, targetInterfaceID, req.IncludeOverlayProviders); err != nil {
		ms.rollbackWireguard(ctx, db, rb)
		return fmt.Errorf("failed to deploy to target agent: %w", err)
	}

	// Defensive trigger of the overlay-routing engine for each cloned
	// WG peer that already has a routing_provider_peer_id set. WG
	// usually gets away without this because freshly-cloned peers are
	// disconnected and the per-peer setup_overlay_client_routing fires
	// at first Connect (via websocket_peer_connected_handler). But the
	// edge case where a cloned peer keeps its provider (in-agent
	// migration -- not cross-agent, where remapClientRoutingRules
	// already NULLs the provider) would otherwise rely on a future
	// reconnect to install ip rules. Mirrors the OpenVPN/IPSec branches
	// added above so the three protocols converge on the same
	// post-migration contract: clones are routing-ready before the
	// first reconnect, not after it.
	ms.updateJobProgress(job.ID, 80, "Triggering overlay-routing engine for cloned WG peers...")
	{
		rows, err := db.QueryContext(ctx, `
			SELECT prr.peer_id, prr.routing_provider_peer_id
			FROM peer_routing_rules prr
			JOIN wireguard_peers p ON p.id = prr.peer_id
			WHERE p.interface_id = $1
			  AND prr.routing_provider_peer_id IS NOT NULL
			  AND prr.enabled = true`, targetInterfaceID)
		if err == nil {
			type pair struct{ peer, exit int }
			var pairs []pair
			for rows.Next() {
				var p pair
				if rows.Scan(&p.peer, &p.exit) == nil && p.peer > 0 && p.exit > 0 {
					pairs = append(pairs, p)
				}
			}
			_ = rows.Close()
			for _, p := range pairs {
				ms.gateway.triggerRoutingUpdate(ctx, p.peer, p.exit, targetInterfaceID)
			}
			if len(pairs) > 0 {
				logger.Info("[MigrationService] Triggered overlay-routing update for %d cloned WG peer/exit pairs", len(pairs))
			}
		}
	}

	ms.updateJobProgress(job.ID, 85, "Interface deployed and running on target agent")
	return nil
}

// DeployWireguardToAgent deploys a WireGuard interface config to an agent.
// Exported for use by the migration redeploy API endpoint.
func (ms *MigrationService) DeployWireguardToAgent(ctx context.Context, db *sql.DB, sourceAgentID, agentID string, interfaceID int) error {
	return ms.deployWireguardToAgent(ctx, db, sourceAgentID, agentID, interfaceID, false)
}

func (ms *MigrationService) deployWireguardToAgent(ctx context.Context, db *sql.DB, sourceAgentID, agentID string, interfaceID int, includeOverlay bool) error {
	agent := ms.gateway.GetAgentByID(agentID)
	if agent == nil {
		return fmt.Errorf("target agent %s not connected", agentID)
	}

	// Read interface config from DB (including PostUp/PostDown for NAT/routing).
	// obfuscation_enabled drives the systemd unit choice (awg-quick@ vs wg-quick@)
	// when we later enable autostart for the migrated interface.
	var name, address, privateKeyEncrypted, publicKey, dns string
	var postUp, postDown, preDown sql.NullString
	var port, mtu int
	var autostart, obfuscationEnabled bool
	err := db.QueryRowContext(ctx, `
		SELECT interface_name, COALESCE(address, ''), COALESCE(private_key_encrypted, ''),
			public_key, COALESCE(dns, ''), COALESCE(listen_port, 51820), COALESCE(mtu, 1420),
			COALESCE(autostart, false), COALESCE(obfuscation_enabled, false),
			post_up, post_down, pre_down
		FROM wireguard_interfaces WHERE id = $1`, interfaceID).Scan(
		&name, &address, &privateKeyEncrypted, &publicKey, &dns, &port, &mtu, &autostart,
		&obfuscationEnabled, &postUp, &postDown, &preDown)
	if err != nil {
		return fmt.Errorf("failed to read interface config: %w", err)
	}

	// Decrypt interface private key before building config for the agent.
	// Order matters: after reEncryptKeysForTargetAgent has run (line ~648 in
	// CloneAndDeploy), the target row's blob is encrypted with the TARGET
	// agent's key, NOT the source agent's. Old code used sourceAgentID only
	// which silently broke cross-agent clones in 0bf6b445 when re-encryption
	// was introduced. Try TARGET first, then SOURCE as fallback (covers the
	// edge case where re-encrypt failed and target row still holds the
	// source-encrypted blob), then master key.
	privateKey := privateKeyEncrypted
	if privateKeyEncrypted != "" {
		decrypted, decErr := ms.gateway.agentKeyManager.DecryptWithAnyAgentKey(agentID, privateKeyEncrypted)
		if decErr != nil {
			decrypted, decErr = ms.gateway.agentKeyManager.DecryptWithAnyAgentKey(sourceAgentID, privateKeyEncrypted)
		}
		if decErr != nil {
			logger.Info("[MigrationService] DecryptWithAnyAgentKey failed for target=%s and source=%s: %v, trying master key", agentID, sourceAgentID, decErr)
			decrypted, decErr = ms.gateway.agentKeyManager.decryptKey(privateKeyEncrypted)
		}
		if decErr != nil {
			logger.Info("[MigrationService] ERROR: All decryption methods failed for interface private key (target=%s, source=%s, encrypted=%s...): %v", agentID, sourceAgentID, privateKeyEncrypted[:20], decErr)
			return fmt.Errorf("cannot decrypt interface private key (target=%s, source=%s): %w", agentID, sourceAgentID, decErr)
		} else {
			privateKey = decrypted
		}
	}

	// Hard-fail when the source has no usable private key. This catches the
	// data-state where the encrypted column is empty (e.g. an interface
	// whose keypair was rotated out-of-band, only the cleartext written to
	// the agent's conf file but never re-encrypted into DB). Emitting
	// `PrivateKey =` with no value produced a broken target conf that
	// wg-quick/awg-quick rejected with "Configuration parsing error" —
	// migration looked like it half-worked but actually left a zombie row.
	if privateKey == "" {
		return fmt.Errorf("source interface has no stored private key — clone requires the source keypair to be re-encrypted into DB first (interface %d, source agent %s)", interfaceID, sourceAgentID)
	}

	// Load interface_role up-front — the peer-render loop below needs it to
	// decide whether to emit Endpoint lines for each [Peer] block. The same
	// variable is also used later in the deploy branch.
	var interfaceRole string
	_ = db.QueryRowContext(ctx, `SELECT COALESCE(interface_role, 'server') FROM wireguard_interfaces WHERE id = $1`, interfaceID).Scan(&interfaceRole)

	// Read peers (decrypt preshared_key_encrypted for config)
	peerRows, err := db.QueryContext(ctx, `
		SELECT public_key, COALESCE(peer_name, ''),
			COALESCE(preshared_key_encrypted, ''),
			COALESCE(endpoint, ''), allowed_ips, COALESCE(persistent_keepalive, 0)
		FROM wireguard_peers WHERE interface_id = $1`, interfaceID)
	if err != nil {
		return fmt.Errorf("failed to read peers: %w", err)
	}
	defer peerRows.Close()

	type peerData struct {
		PublicKey           string
		PeerName            string
		PresharedKey        string
		Endpoint            string
		AllowedIPs          string
		PersistentKeepalive int
	}
	var peers []peerData
	for peerRows.Next() {
		var p peerData
		var pskEncrypted string
		_ = peerRows.Scan(&p.PublicKey, &p.PeerName, &pskEncrypted, &p.Endpoint, &p.AllowedIPs, &p.PersistentKeepalive)
		// Decrypt PSK: same target-first/source-fallback/master-fallback chain
		// as the interface key above. reEncryptKeysForTargetAgent re-encrypts
		// peer PSKs with the target agent key after the migration INSERT.
		if pskEncrypted != "" {
			if decPSK, err := ms.gateway.agentKeyManager.DecryptWithAnyAgentKey(agentID, pskEncrypted); err == nil {
				p.PresharedKey = decPSK
			} else if decPSK, err := ms.gateway.agentKeyManager.DecryptWithAnyAgentKey(sourceAgentID, pskEncrypted); err == nil {
				p.PresharedKey = decPSK
			} else if decPSK, err := ms.gateway.agentKeyManager.decryptKey(pskEncrypted); err == nil {
				p.PresharedKey = decPSK
			}
		}
		peers = append(peers, p)
	}

	// In-memory remap peer AllowedIPs if this is a cloned interface with different address.
	// The source interface peers have AllowedIPs in the source subnet (e.g. 10.100.110.x).
	// We need to remap them to the target subnet (e.g. 10.101.110.x) based on the
	// interface Address which was already updated to the new value.
	// Also remap IPv6 prefixes if present.
	if sourceAgentID != agentID {
		// This is a cross-agent deploy (clone/move) — check if subnet changed
		var sourceAddress string
		// Find source interface address by matching a peer public key back to the source agent
		var firstPeerKey string
		_ = db.QueryRowContext(ctx, `SELECT public_key FROM wireguard_peers WHERE interface_id = $1 LIMIT 1`, interfaceID).Scan(&firstPeerKey)
		rows2, _ := db.QueryContext(ctx, `SELECT wi.address FROM wireguard_interfaces wi
			JOIN wireguard_peers wp ON wp.interface_id = wi.id
			WHERE wi.agent_id = $1 AND wp.public_key = $2 LIMIT 1`,
			sourceAgentID, firstPeerKey)
		if rows2 != nil {
			if rows2.Next() {
				_ = rows2.Scan(&sourceAddress)
			}
			_ = rows2.Close()
		}

		if sourceAddress != "" && sourceAddress != address {
			srcParts := strings.Split(sourceAddress, ",")
			dstParts := strings.Split(address, ",")

			// IPv4 remap
			oldV4Prefix := extractSubnetPrefix(strings.TrimSpace(srcParts[0]))
			newV4Prefix := extractSubnetPrefix(strings.TrimSpace(dstParts[0]))
			if oldV4Prefix != "" && newV4Prefix != "" && oldV4Prefix != newV4Prefix {
				for i := range peers {
					peers[i].AllowedIPs = strings.ReplaceAll(peers[i].AllowedIPs, oldV4Prefix, newV4Prefix)
				}
				logger.Info("[MigrationService] In-memory IPv4 remap: %s* -> %s*", oldV4Prefix, newV4Prefix)
			}

			// IPv6 remap
			var oldV6Prefix, newV6Prefix string
			for _, s := range srcParts {
				if strings.Contains(strings.TrimSpace(s), ":") {
					oldV6Prefix = extractIPv6Prefix(strings.TrimSpace(s))
					break
				}
			}
			for _, s := range dstParts {
				if strings.Contains(strings.TrimSpace(s), ":") {
					newV6Prefix = extractIPv6Prefix(strings.TrimSpace(s))
					break
				}
			}
			if oldV6Prefix != "" && newV6Prefix != "" && oldV6Prefix != newV6Prefix {
				for i := range peers {
					peers[i].AllowedIPs = strings.ReplaceAll(peers[i].AllowedIPs, oldV6Prefix, newV6Prefix)
				}
				logger.Info("[MigrationService] In-memory IPv6 remap: %s* -> %s*", oldV6Prefix, newV6Prefix)
			}
		}
	}

	// Build WireGuard config content
	config := fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = %s\nListenPort = %d\nMTU = %d\n",
		privateKey, address, port, mtu)
	if dns != "" {
		config += fmt.Sprintf("DNS = %s\n", dns)
	}
	// AmneziaWG obfuscation. This migrate/clone deploy path hand-builds
	// the [Interface] block and never emitted the Jc/Jmin/Jmax/S/H/I
	// fields, so a cloned AWG interface silently degraded to vanilla
	// WireGuard (obfuscation_enabled=true in DB but no AWG lines in the
	// pushed config). Reuse the same resolver the working client-config
	// path uses; it loads obfuscation_config by interface id, is gated on
	// obfuscation_enabled internally, and returns "" for vanilla, so this
	// is safe to embed unconditionally.
	config += ms.gateway.resolveAWGObfuscationLines(ctx, interfaceID, 0)
	// Include PostUp/PostDown/PreDown for NAT, forwarding, routing
	if postUp.Valid && postUp.String != "" {
		for _, line := range strings.Split(postUp.String, "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				config += fmt.Sprintf("PostUp = %s\n", line)
			}
		}
	}
	if preDown.Valid && preDown.String != "" {
		for _, line := range strings.Split(preDown.String, "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				config += fmt.Sprintf("PreDown = %s\n", line)
			}
		}
	}
	if postDown.Valid && postDown.String != "" {
		for _, line := range strings.Split(postDown.String, "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				config += fmt.Sprintf("PostDown = %s\n", line)
			}
		}
	}
	// Endpoint in a SERVER-side [Peer] block only makes sense when the
	// gateway acts as a CLIENT to that peer — i.e. overlay_providers
	// interfaces, where each peer IS the external VPN exit and we need
	// to initiate handshakes outward. For every other role (overlay_clients,
	// server, routing) the server waits for the peer to initiate and the
	// kernel auto-learns the endpoint from the first valid handshake.
	// Copying the source peer's stale endpoint into the target's [Peer]
	// block makes the target server attempt outbound handshakes against
	// whatever IP the kernel last saw — usually the wrong NAT IP, often
	// even the gateway's own address from earlier buggy flows. Just omit.
	emitPeerEndpoint := interfaceRole == "overlay_providers"

	for _, p := range peers {
		config += fmt.Sprintf("\n[Peer]\nPublicKey = %s\n", p.PublicKey)
		if p.PresharedKey != "" {
			config += fmt.Sprintf("PresharedKey = %s\n", p.PresharedKey)
		}
		config += fmt.Sprintf("AllowedIPs = %s\n", p.AllowedIPs)
		if emitPeerEndpoint && p.Endpoint != "" {
			config += fmt.Sprintf("Endpoint = %s\n", p.Endpoint)
		}
		if p.PersistentKeepalive > 0 {
			config += fmt.Sprintf("PersistentKeepalive = %d\n", p.PersistentKeepalive)
		}
	}

	if interfaceRole == "overlay_providers" {
		// Overlay provider interfaces do NOT run as a host WG interface.
		// Each provider peer runs in its own network namespace.
		// Skip wg-quick entirely — just trigger overlay_config_sync which
		// creates namespaces via the standard agent boot mechanism.
		logger.Info("[MigrationService] Overlay provider interface — skipping wg-quick, triggering namespace sync")
		_, _ = db.ExecContext(ctx, `UPDATE wireguard_interfaces SET status = 'active' WHERE id = $1`, interfaceID)

		go ms.gateway.sendOverlayPeersToAgent(agent)
		time.Sleep(2 * time.Second)
	} else {
		// Standard interface: write config file and start via wg-quick or
		// awg-quick depending on the variant. Without passing
		// obfuscation_enabled, the agent defaults to vanilla wg-quick —
		// `wg setconf` then chokes on the AmneziaWG-specific fields
		// (`Line unrecognized: Jc=`) and rolls back the deploy. Carrying
		// the flag through here is the same fix pattern as the
		// set_interface_autostart and HandleUpdateInterface paths.
		configTimeout := 60*time.Second + time.Duration(len(peers))*time.Second
		_, err = ms.gateway.SendCommandAndWait(agentID, "update_wireguard_config", map[string]interface{}{
			"interface":           name,
			"config":              config,
			"obfuscation_enabled": obfuscationEnabled,
		}, configTimeout)
		if err != nil {
			return fmt.Errorf("update_wireguard_config failed: %w", err)
		}

		// Note: update_wireguard_config already runs wg-quick up internally.
		// Do NOT call start_wireguard_interface again — it would fail with
		// "already exists" because the interface is already running.

		if autostart {
			// Use the agent's expected key names (interface_name, autostart)
			// and pass obfuscation_enabled so the agent picks awg-quick@ for
			// AWG interfaces. The previous "interface"/"enabled" keys were
			// silently no-ops on the agent side.
			if _, autostartErr := ms.gateway.SendCommandAndWait(agentID, "set_interface_autostart", map[string]interface{}{
				"interface_name":      name,
				"autostart":           true,
				"obfuscation_enabled": obfuscationEnabled,
			}, 10*time.Second); autostartErr == nil {
				// Mirror the host state into DB. The clone INSERT seeds
				// systemd_enabled=false because the symlink doesn't exist yet;
				// after the agent runs `systemctl enable`, the DB must catch up
				// or the UI shows a stale autostart-disabled badge.
				if _, dbErr := db.ExecContext(ctx,
					`UPDATE wireguard_interfaces SET systemd_enabled = true WHERE id = $1`,
					interfaceID); dbErr != nil {
					logger.Warning("Failed to persist systemd_enabled=true after migration for interface %d: %v", interfaceID, dbErr)
				}
			} else {
				logger.Warning("set_interface_autostart failed for interface %d (%s): %v — DB systemd_enabled left at false", interfaceID, name, autostartErr)
			}
		}

		_, _ = db.ExecContext(ctx, `UPDATE wireguard_interfaces SET status = 'active' WHERE id = $1`, interfaceID)
	}

	return nil
}

func (ms *MigrationService) deployOverlayProviders(ctx context.Context, db *sql.DB, agentID string, interfaceID int) error {
	agent := ms.gateway.GetAgentByID(agentID)
	if agent == nil {
		return fmt.Errorf("agent not connected")
	}

	rows, err := db.QueryContext(ctx, `
		SELECT p.id, COALESCE(p.peer_name, ''), COALESCE(p.provider_country_code, ''), COALESCE(p.provider_city, ''),
			COALESCE(p.endpoint, ''), p.public_key, COALESCE(p.preshared_key_encrypted, ''),
			COALESCE(p.allowed_ips, '0.0.0.0/0'),
			COALESCE(p.private_key_encrypted, ''), COALESCE(p.wg_interface_ip, ''),
			COALESCE(p.network_namespace, ''), COALESCE(p.persistent_keepalive, 25)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.interface_id = $1 AND i.interface_role = 'overlay_providers'
			AND p.pending_deletion = false`, interfaceID)
	if err != nil {
		return err
	}
	defer rows.Close()

	deployed := 0
	for rows.Next() {
		var providerID, name, country, city, endpoint, pubKey, psk string
		var clientPrivKey, clientAddr, ifaceName string
		var keepalive int
		var allowedIPsStr string
		if err := rows.Scan(&providerID, &name, &country, &city, &endpoint, &pubKey, &psk, &allowedIPsStr,
			&clientPrivKey, &clientAddr, &ifaceName, &keepalive); err != nil {
			logger.Info("[MigrationService] Failed to scan overlay provider: %v", err)
			continue
		}

		// Parse comma-separated allowed_ips into slice
		allowedIPs := strings.Split(allowedIPsStr, ",")
		for i := range allowedIPs {
			allowedIPs[i] = strings.TrimSpace(allowedIPs[i])
		}

		nsName := fmt.Sprintf("ns-%s", name)

		// Create namespace
		ms.gateway.sendCommandToAgent(agent, "overlay_namespace_create", map[string]interface{}{
			"namespace":   nsName,
			"provider_id": providerID,
		}, 15*time.Second)

		// Setup routing
		ms.gateway.sendCommandToAgent(agent, "overlay_namespace_setup_routing", map[string]interface{}{
			"namespace":   nsName,
			"endpoint":    endpoint,
			"allowed_ips": allowedIPs,
		}, 15*time.Second)

		// Start WireGuard in namespace (include client_private_key for [Interface] section)
		startCmd := map[string]interface{}{
			"namespace":     nsName,
			"public_key":    pubKey,
			"endpoint":      endpoint,
			"preshared_key": psk,
			"allowed_ips":   allowedIPs,
			"keepalive":     keepalive,
		}
		if clientPrivKey != "" {
			startCmd["client_private_key"] = clientPrivKey
		}
		if clientAddr != "" {
			startCmd["client_address"] = clientAddr
		}
		if ifaceName != "" {
			startCmd["interface_name"] = ifaceName
		}
		ms.gateway.sendCommandToAgent(agent, "overlay_namespace_start_wireguard", startCmd, 15*time.Second)

		// Activate
		ms.gateway.sendCommandToAgent(agent, "overlay_namespace_activate", map[string]interface{}{
			"namespace": nsName,
		}, 10*time.Second)

		deployed++
	}

	logger.Info("[MigrationService] Deployed %d overlay providers to agent %s", deployed, agentID)
	return nil
}

// ============================================================================
// OpenVPN Migration
// ============================================================================

func (ms *MigrationService) previewOpenVPN(ctx context.Context, db *sql.DB, req MigrationRequest) (*MigrationPreview, error) {
	var name, role string
	var port int
	err := db.QueryRowContext(ctx, `SELECT interface_name, COALESCE(interface_role, 'server'), COALESCE(listen_port, 1194)
		FROM openvpn_interfaces WHERE id = $1 AND agent_id = $2`, req.InterfaceID, req.SourceAgentID).Scan(&name, &role, &port)
	if err != nil {
		return nil, fmt.Errorf("source OpenVPN interface not found: %w", err)
	}

	var clientsCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM openvpn_clients WHERE interface_id = $1`, req.InterfaceID).Scan(&clientsCount)

	targetPort := port
	if req.PortOverride > 0 {
		targetPort = req.PortOverride
	}

	var conflicts []MigrationConflict
	var portConflict int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM openvpn_interfaces WHERE agent_id = $1 AND listen_port = $2`,
		req.TargetAgentID, targetPort).Scan(&portConflict)
	if portConflict > 0 {
		nextPort := ms.findNextFreePortOpenVPN(db, req.TargetAgentID, targetPort)
		conflicts = append(conflicts, MigrationConflict{
			Type:    "port",
			Message: fmt.Sprintf("Port %d already in use, will use %d", targetPort, nextPort),
		})
		targetPort = nextPort
	}

	var warnings []string
	warnings = append(warnings, "PKI material (CA, server cert, client certs, DH params) will be copied -- all existing clients work immediately")
	if clientsCount > 0 && req.Mode == "move" {
		warnings = append(warnings, fmt.Sprintf("%d clients will need updated .ovpn config if server address changes", clientsCount))
	}

	return &MigrationPreview{
		Interface:      MigrationInterfaceInfo{Name: name, Role: role, Protocol: "openvpn", CurrentPort: port},
		TargetPort:     targetPort,
		PeersCount:     clientsCount,
		PKIItemsCount:  1, // CA
		Conflicts:      conflicts,
		Warnings:       warnings,
		EstimatedSteps: 3 + clientsCount,
	}, nil
}

// migrationTargetName returns the interface name for the clone: the
// caller's NameOverride when set, otherwise the source interface's own
// name (which is fine, since the clone lives on a different agent).
// table is a fixed protocol-specific interface table — no injection.
// migrationTargetName returns the interface_name for the clone row.
// Without an explicit NameOverride it reuses the source name; that
// works for cross-agent twins (source and clone live on different
// agents so UNIQUE(agent_id, interface_name) does not fire), but
// breaks the second time around if a previous twin under the same
// name is still in the target agent's namespace -- the INSERT then
// raises pq: duplicate key value, the migration aborts with a raw
// PG error and the operator is left without a clean retry path.
// To make the failure mode survivable, we probe the target table
// for the auto-derived name and, on collision, append "-2", "-3", ...
// until we find a free slot. NameOverride still wins verbatim so
// the operator can pick whatever they want.
func (ms *MigrationService) migrationTargetName(ctx context.Context, db *sql.DB, req MigrationRequest, table string) string {
	if n := strings.TrimSpace(req.NameOverride); n != "" {
		return n
	}
	var base string
	_ = db.QueryRowContext(ctx, "SELECT interface_name FROM "+table+" WHERE id = $1", req.InterfaceID).Scan(&base)
	if base == "" {
		return base
	}
	name := base
	for i := 2; i < 100; i++ {
		var exists int
		_ = db.QueryRowContext(ctx,
			"SELECT 1 FROM "+table+" WHERE agent_id = $1 AND interface_name = $2 LIMIT 1",
			req.TargetAgentID, name).Scan(&exists)
		if exists == 0 {
			return name
		}
		name = fmt.Sprintf("%s-%d", base, i)
	}
	return name
}

func (ms *MigrationService) migrateOpenVPN(ctx context.Context, job *MigrationJob, db *sql.DB, req MigrationRequest) error {
	ms.updateJobProgress(job.ID, 5, "Copying OpenVPN interface...")

	targetPort := ms.resolveTargetPort(ctx, db, req, "openvpn_interfaces")
	targetName := ms.migrationTargetName(ctx, db, req, "openvpn_interfaces")

	// Copy interface ($4 = target name: the caller's NameOverride when
	// set, otherwise the source interface name).
	var targetInterfaceID int
	err := db.QueryRowContext(ctx, `
		INSERT INTO openvpn_interfaces
			(agent_id, interface_name, interface_type, interface_role, interface_mode,
			 listen_address, listen_port, protocol, device_type, topology,
			 server_network, server_network_ipv6, push_routes, push_dns,
			 ca_id, server_cert, server_key_encrypted, dh_params, tls_auth_key, tls_crypt_key,
			 auth_type, cipher, tls_version_min,
			 keepalive_interval, keepalive_timeout, max_clients,
			 management_address, management_port, management_password_encrypted,
			 autostart, status, config_file_path,
			 overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			 created_at, updated_at)
		SELECT $1, $4, interface_type, interface_role, interface_mode,
			listen_address, $2, protocol, device_type, topology,
			server_network, server_network_ipv6, push_routes, push_dns,
			ca_id, server_cert, server_key_encrypted, dh_params, tls_auth_key, tls_crypt_key,
			auth_type, cipher, tls_version_min,
			keepalive_interval, keepalive_timeout, max_clients,
			management_address, management_port, management_password_encrypted,
			autostart, 'inactive', NULL,
			overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM openvpn_interfaces WHERE id = $3
		RETURNING id`,
		req.TargetAgentID, targetPort, req.InterfaceID, targetName,
	).Scan(&targetInterfaceID)
	if err != nil {
		return fmt.Errorf("failed to copy OpenVPN interface: %w", err)
	}

	// Track the freshly-inserted target interface so every subsequent
	// error branch can call rollbackOpenVPN(rb) for a complete cleanup.
	rb := rollbackInfo{TargetInterfaceID: targetInterfaceID}

	// Re-point overlay_provider_interface_id via shared heuristic
	// (see applyTwinOverlayProvider). Replaces the previous explicit-
	// override-only path which left cross-agent dangling refs when the
	// operator did not pre-pick a provider in the twin dialog.
	ms.applyTwinOverlayProvider(ctx, db,
		"openvpn_interfaces", req.InterfaceID,
		"openvpn_interfaces", targetInterfaceID,
		req.TargetAgentID, req.TargetOverlayProviderID)

	ms.updateJobProgress(job.ID, 25, "Copying clients...")

	// Copy clients
	_, err = db.ExecContext(ctx, `
		INSERT INTO openvpn_clients
			(interface_id, client_name, user_id,
			 certificate_cn, certificate_serial, certificate_pem, private_key_encrypted,
			 assigned_ip, assigned_ip_ipv6, push_routes, iroute, ccd_config,
			 created_at, updated_at)
		SELECT $1, client_name, user_id,
			certificate_cn, certificate_serial, certificate_pem, private_key_encrypted,
			assigned_ip, assigned_ip_ipv6, push_routes, iroute, ccd_config,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		FROM openvpn_clients WHERE interface_id = $2`,
		targetInterfaceID, req.InterfaceID)
	if err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to copy OpenVPN clients: %w", err)
	}

	// The interface server key and client private keys were copied
	// verbatim — still enveloped with the SOURCE agent's key and thus
	// undecryptable on the clone agent. Re-encrypt them for the target.
	{
		var srcAgentID string
		_ = db.QueryRowContext(ctx, `SELECT agent_id FROM openvpn_interfaces WHERE id = $1`, req.InterfaceID).Scan(&srcAgentID)
		ms.reEncryptOpenVPNKeysForTargetAgent(ctx, db, srcAgentID, req.TargetAgentID, targetInterfaceID)
	}

	// Mirror the WG-side copyPeerBypassNetworks for the openvpn_client_id
	// branch of peer_bypass_networks. Without this, every cloned OpenVPN
	// overlay_clients client started its life on the twin with ZERO
	// excluded networks (the table rows were only created against the
	// SOURCE client id and the twin's client.id had no matching rows).
	// The CCD-updater then computed an empty route-set, the agent pushed
	// only a bare DNS host route, and the resulting tunnel was up but
	// carried no default-route redirect — exactly the "whatismyip = home
	// IP" symptom on the powerhouse clone.
	ms.copyOpenVPNClientBypassNetworks(ctx, db, req.InterfaceID, targetInterfaceID)

	// Mirror the WG-side copy of interface_pool_assignments rows so an
	// OpenVPN overlay_clients twin keeps the same exit-pool routing
	// preferences as its source. Filtered by interface_vpn_type='openvpn'
	// to be defensive against numeric-id collisions across the multi-
	// protocol assignments table. IPSec deliberately omitted (table
	// CHECK constraint forbids 'ipsec').
	ms.copyInterfacePoolAssignmentsForType(ctx, db, req.InterfaceID, targetInterfaceID, "openvpn")

	// Re-home the clone's interface subnet + client IPs onto the
	// address override (host part preserved). Must run before deploy.
	if req.Mode == "clone" {
		ms.rehomeOpenVPNClone(ctx, db, req, targetInterfaceID)
	}

	// Remap OpenVPN client routing rules (overlay_clients specific)
	ms.updateJobProgress(job.ID, 40, "Remapping client routing rules...")
	ms.remapOpenVPNClientRoutingRules(ctx, db, req.InterfaceID, targetInterfaceID)

	// Save rollback data
	rbJSON, _ := json.Marshal(rb)
	_, _ = db.ExecContext(ctx, `UPDATE interface_migration_jobs SET target_interface_id = $1, rollback_data = $2 WHERE id = $3`,
		targetInterfaceID, rbJSON, job.ID)

	// Clone the CA onto the target agent and repoint ca_id so the clone
	// interface owns a target-agent-side CA row. Without this the bulk
	// INSERT above copied ca_id verbatim, leaving a dangling cross-agent
	// reference (the deploy still works because keys travel plaintext
	// over the WS, but every later CA op — revoke→CRL, manual cert
	// issuance, rotation — would hit the source agent's row).
	ms.updateJobProgress(job.ID, 45, "Cloning OpenVPN PKI to target agent...")
	if err := ms.gateway.cloneOpenVPNPKIForInterface(ctx, db, req.InterfaceID, targetInterfaceID, req.TargetAgentID); err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to clone OpenVPN PKI: %w", err)
	}

	// Deploy to agent
	ms.updateJobProgress(job.ID, 50, "Deploying OpenVPN to target agent...")
	ms.updateJobStatus(job.ID, "deploying", "")

	if err := ms.deployOpenVPNToAgent(ctx, db, req.TargetAgentID, targetInterfaceID); err != nil {
		ms.rollbackOpenVPN(ctx, db, rb)
		return fmt.Errorf("failed to deploy OpenVPN: %w", err)
	}

	// Trigger the overlay-routing engine for each cloned client so the
	// agent writes a proper CCD on disk (redirect-gateway def1, IPv6
	// ::/0 push, DNS host route, excluded/bypass routes). Without this
	// the twin clients had a complete openvpn_clients row + a complete
	// peer_bypass_networks set (after H1) but the agent's ccd/ dir
	// stayed empty -- the existing twin-deploy only writes a CCD when
	// the raw push_routes/iroute columns are non-empty, which they
	// aren't for overlay_clients (the routes are computed at runtime
	// from the bypass set + interface defaults).
	// triggerExcludedNetworkCCDUpdate is the same code path the normal
	// "add client" UI flow takes, so the result is bit-identical to a
	// freshly-created client. Best-effort per client: a failing CCD
	// update is logged but does not roll back the migration.
	ms.updateJobProgress(job.ID, 80, "Triggering overlay-routing engine for cloned clients...")
	{
		rows, err := db.QueryContext(ctx,
			"SELECT id FROM openvpn_clients WHERE interface_id = $1", targetInterfaceID)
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
				ms.gateway.triggerExcludedNetworkCCDUpdate(ctx, cid)
			}
			if len(clonedIDs) > 0 {
				logger.Info("[MigrationService] Triggered overlay-routing/CCD update for %d cloned OpenVPN clients", len(clonedIDs))
			}
		}
	}

	ms.updateJobProgress(job.ID, 85, "OpenVPN deployed successfully")
	return nil
}

// reEncryptOpenVPNKeysForTargetAgent re-encrypts the cloned OpenVPN
// interface server key and every cloned client private key for the target
// agent. They were copied verbatim by migrateOpenVPN and are still
// enveloped with the source agent's AES-256-GCM key; without this the
// clone agent cannot decrypt them. Best-effort: a row is only rewritten
// when re-encryption succeeds (mirrors reEncryptKeysForTargetAgent).
func (ms *MigrationService) reEncryptOpenVPNKeysForTargetAgent(ctx context.Context, db *sql.DB, sourceAgentID, targetAgentID string, targetInterfaceID int) {
	if sourceAgentID == "" || targetAgentID == "" || sourceAgentID == targetAgentID {
		return
	}
	km := ms.gateway.agentKeyManager
	if km == nil {
		return
	}

	// Interface server key. A plaintext-PEM key is not agent-specific —
	// the verbatim copy already works on the target agent; only an
	// agent-key envelope needs re-sealing.
	var srvKey string
	if db.QueryRowContext(ctx,
		`SELECT COALESCE(server_key_encrypted, '') FROM openvpn_interfaces WHERE id = $1`,
		targetInterfaceID).Scan(&srvKey) == nil && srvKey != "" && !strings.Contains(srvKey, "-----BEGIN") {
		if re, rerr := km.ReEncryptForAgent(sourceAgentID, targetAgentID, srvKey); rerr == nil && re != "" {
			_, _ = db.ExecContext(ctx,
				`UPDATE openvpn_interfaces SET server_key_encrypted = $1 WHERE id = $2`, re, targetInterfaceID)
		} else if rerr != nil {
			logger.Warning("[MigrationService] OVPN server key re-encrypt failed (iface %d): %v", targetInterfaceID, rerr)
		}
	}

	// Client private keys.
	rows, err := db.QueryContext(ctx,
		`SELECT id, COALESCE(private_key_encrypted, '') FROM openvpn_clients WHERE interface_id = $1`,
		targetInterfaceID)
	if err != nil {
		return
	}
	type ck struct {
		id  int
		key string
	}
	var list []ck
	for rows.Next() {
		var c ck
		if rows.Scan(&c.id, &c.key) == nil {
			list = append(list, c)
		}
	}
	_ = rows.Close()
	n := 0
	for _, c := range list {
		if c.key == "" || strings.Contains(c.key, "-----BEGIN") {
			continue // empty, or plaintext PEM that needs no re-sealing
		}
		if re, rerr := km.ReEncryptForAgent(sourceAgentID, targetAgentID, c.key); rerr == nil && re != "" {
			if _, e := db.ExecContext(ctx,
				`UPDATE openvpn_clients SET private_key_encrypted = $1 WHERE id = $2`, re, c.id); e == nil {
				n++
			}
		} else if rerr != nil {
			logger.Warning("[MigrationService] OVPN client %d key re-encrypt failed: %v", c.id, rerr)
		}
	}
	if n > 0 {
		logger.Info("[MigrationService] OVPN re-encrypted %d client key(s) for target agent %s", n, targetAgentID)
	}
}

// DeployOpenVPNToAgent deploys an OpenVPN interface to an agent.
func (ms *MigrationService) DeployOpenVPNToAgent(ctx context.Context, db *sql.DB, agentID string, interfaceID int) error {
	return ms.deployOpenVPNToAgent(ctx, db, agentID, interfaceID)
}

func (ms *MigrationService) deployOpenVPNToAgent(ctx context.Context, db *sql.DB, agentID string, interfaceID int) error {
	g := ms.gateway
	if g.GetAgentByID(agentID) == nil {
		return fmt.Errorf("target agent not connected")
	}

	// Load the full interface config + PKI from the migrated row.
	// server_network_ipv6 is non-optional for dual-stack twins -- without
	// it the agent generator's `if sn6, ok := args["server_network_ipv6"]`
	// branch is silently skipped and the generated ovnShield2.conf ends
	// up IPv4-only (no ifconfig-ipv6, no tun-ipv6, no IPv6 pool), so
	// clients connect but receive no v6 address and route nothing v6.
	var name, role, mode, protocol, serverNetwork, serverNetworkIPv6, cipher string
	var listenPort int
	var caID sql.NullInt64
	var serverCert, serverKeyEnc, dhParams, tlsAuthKey sql.NullString
	var pushDNS pq.StringArray
	err := db.QueryRowContext(ctx, `
		SELECT interface_name, COALESCE(interface_role, 'server'), COALESCE(interface_mode, 'server'),
		       COALESCE(protocol, 'udp'), COALESCE(server_network, ''), COALESCE(server_network_ipv6, ''),
		       COALESCE(cipher, 'AES-256-GCM'),
		       COALESCE(listen_port, 1194), ca_id, server_cert, server_key_encrypted,
		       dh_params, tls_auth_key, push_dns
		  FROM openvpn_interfaces WHERE id = $1`, interfaceID,
	).Scan(&name, &role, &mode, &protocol, &serverNetwork, &serverNetworkIPv6, &cipher, &listenPort,
		&caID, &serverCert, &serverKeyEnc, &dhParams, &tlsAuthKey, &pushDNS)
	if err != nil {
		return fmt.Errorf("load openvpn interface %d: %w", interfaceID, err)
	}

	// Resolve the CA cert / key / CRL from the linked CA row.
	var caCert, caKeyEnc, caCRL string
	if caID.Valid && caID.Int64 != 0 {
		_ = db.QueryRowContext(ctx,
			`SELECT COALESCE(ca_cert, ''), COALESCE(ca_key_encrypted, ''), COALESCE(crl, '')
			   FROM openvpn_certificate_authorities WHERE id = $1`, caID.Int64,
		).Scan(&caCert, &caKeyEnc, &caCRL)
	}
	if caCert == "" {
		return fmt.Errorf("openvpn interface %d has no CA certificate to deploy", interfaceID)
	}

	// Resolve the key material. OpenVPN keys are stored plaintext PEM
	// (the "_encrypted" column names are historical); decryptKeyMaterial
	// passes PEM through and decrypts a genuine envelope.
	serverKey := g.decryptKeyMaterial(agentID, serverKeyEnc.String)
	caKey := g.decryptKeyMaterial(agentID, caKeyEnc)

	// Step 1: push the PKI onto the target agent's disk. OpenVPN agents
	// have no other way to obtain a cloned interface's PKI.
	if _, err := g.SendCommandAndWait(agentID, "openvpn_deploy_pki", map[string]interface{}{
		"interface_name": name,
		"ca_cert":        caCert,
		"ca_key":         caKey,
		"server_cert":    serverCert.String,
		"server_key":     serverKey,
		"dh_params":      dhParams.String,
		"tls_auth_key":   tlsAuthKey.String,
		"crl":            caCRL,
	}, 30*time.Second); err != nil {
		return fmt.Errorf("deploy openvpn PKI: %w", err)
	}

	// Step 2: create the interface — use_existing_ca, the PKI is now on disk.
	// server_network_ipv6 MUST be passed when the twin row has it;
	// otherwise the agent generator skips the entire IPv6 branch and the
	// deployed ovnShield2.conf is IPv4-only.
	createArgs := map[string]interface{}{
		"interface_name":  name,
		"interface_role":  role,
		"interface_mode":  mode,
		"listen_port":     listenPort,
		"protocol":        protocol,
		"server_network":  serverNetwork,
		"push_dns":        g.resolveOpenVPNPushDNS(ctx, []string(pushDNS), agentID),
		"cipher":          cipher,
		"use_existing_ca": true,
		"ca_id":           caID.Int64,
	}
	if serverNetworkIPv6 != "" {
		createArgs["server_network_ipv6"] = serverNetworkIPv6
	}
	if _, err := g.SendCommandAndWait(agentID, "openvpn_create_interface", createArgs, 60*time.Second); err != nil {
		return fmt.Errorf("create openvpn interface on agent: %w", err)
	}

	// Step 3: start the interface.
	if _, err := g.SendCommandAndWait(agentID, "openvpn_start", map[string]interface{}{
		"interface_name": name,
	}, 30*time.Second); err != nil {
		return fmt.Errorf("start openvpn interface on agent: %w", err)
	}

	// Step 4: push each client's CCD (static IP / routes). Best-effort —
	// client certs validate against the CA and are never on the server.
	ms.deployOpenVPNClientCCDs(ctx, db, agentID, name, role, interfaceID)

	_, _ = db.ExecContext(ctx, `UPDATE openvpn_interfaces SET status = 'active' WHERE id = $1`, interfaceID)
	return nil
}

// deployOpenVPNClientCCDs pushes the client-config-dir entry (assigned IP,
// pushed routes, iroutes) for every client of a freshly deployed clone
// interface. Best-effort per client: a CCD failure is logged, not fatal —
// the interface itself is already up.
func (ms *MigrationService) deployOpenVPNClientCCDs(ctx context.Context, db *sql.DB, agentID, interfaceName, role string, interfaceID int) {
	rows, err := db.QueryContext(ctx,
		`SELECT client_name, COALESCE(assigned_ip, ''), COALESCE(push_routes, ''), COALESCE(iroute, '')
		   FROM openvpn_clients WHERE interface_id = $1`, interfaceID)
	if err != nil {
		return
	}
	type ccdRow struct{ name, ip, routes, iroute string }
	var list []ccdRow
	for rows.Next() {
		var c ccdRow
		if rows.Scan(&c.name, &c.ip, &c.routes, &c.iroute) == nil {
			list = append(list, c)
		}
	}
	_ = rows.Close()

	for _, c := range list {
		if c.ip == "" && c.routes == "" && c.iroute == "" {
			continue
		}
		ccd := map[string]interface{}{
			"interface_name": interfaceName,
			"client_name":    c.name,
			"assigned_ip":    c.ip,
			"push_routes":    c.routes,
			"iroutes":        c.iroute,
			"interface_role": role,
		}
		for k, v := range ms.gateway.buildOpenVPNCCDIPv6Fields(ctx, interfaceID, c.ip) {
			ccd[k] = v
		}
		if _, err := ms.gateway.SendCommandAndWait(agentID, "openvpn_update_client_ccd", ccd, 15*time.Second); err != nil {
			logger.Warning("[MigrationService] OVPN CCD push for client %s failed: %v", c.name, err)
		}
	}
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
	_, _ = db.ExecContext(ctx, `UPDATE ipsec_interfaces SET status = 'active', is_running = true WHERE id = $1`, interfaceID)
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
			if newPrivKey != "" && newPSK != "" {
				_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET private_key_encrypted = $1, preshared_key_encrypted = $2 WHERE id = $3`, newPrivKey, newPSK, peerID)
			} else if newPrivKey != "" {
				_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET private_key_encrypted = $1 WHERE id = $2`, newPrivKey, peerID)
			} else {
				_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET preshared_key_encrypted = $1 WHERE id = $2`, newPSK, peerID)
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
	var sourceAgentID, targetAgentID string
	_ = db.QueryRowContext(ctx, "SELECT agent_id FROM wireguard_interfaces WHERE id = $1", sourceInterfaceID).Scan(&sourceAgentID)
	_ = db.QueryRowContext(ctx, "SELECT agent_id FROM wireguard_interfaces WHERE id = $1", targetInterfaceID).Scan(&targetAgentID)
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
	var sourceAgentID, targetAgentID string
	_ = db.QueryRowContext(ctx, "SELECT agent_id FROM wireguard_interfaces WHERE id = $1", sourceInterfaceID).Scan(&sourceAgentID)
	_ = db.QueryRowContext(ctx, "SELECT agent_id FROM wireguard_interfaces WHERE id = $1", targetInterfaceID).Scan(&targetAgentID)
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
	var sourceAgentID, targetAgentID string
	_ = db.QueryRowContext(ctx, "SELECT agent_id FROM wireguard_interfaces WHERE id = $1", sourceInterfaceID).Scan(&sourceAgentID)
	_ = db.QueryRowContext(ctx, "SELECT agent_id FROM wireguard_interfaces WHERE id = $1", targetInterfaceID).Scan(&targetAgentID)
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
	var originalName string
	_ = db.QueryRowContext(ctx, `SELECT interface_name FROM wireguard_interfaces WHERE id = $1`, req.InterfaceID).Scan(&originalName)
	if originalName == "" {
		originalName = "wgClone"
	}

	// Check if the name is already globally unique (no other interface has it)
	var count int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wireguard_interfaces WHERE interface_name = $1`, originalName).Scan(&count)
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
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wireguard_interfaces WHERE interface_name = $1`, candidate).Scan(&exists)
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
			_ = db.QueryRowContext(ctx, `SELECT interface_name FROM wireguard_interfaces WHERE id = $1`, req.InterfaceID).Scan(&name)
			ms.gateway.sendCommandToAgent(agent, "stop_wireguard_interface", map[string]interface{}{"interface": name}, 15*time.Second)
			ms.gateway.sendCommandToAgent(agent, "delete_wireguard_interface", map[string]interface{}{"interface": name}, 15*time.Second)
		case "openvpn":
			_ = db.QueryRowContext(ctx, `SELECT interface_name FROM openvpn_interfaces WHERE id = $1`, req.InterfaceID).Scan(&name)
			ms.gateway.sendCommandToAgent(agent, "openvpn_stop", map[string]interface{}{"interface": name}, 15*time.Second)
			ms.gateway.sendCommandToAgent(agent, "openvpn_delete_interface", map[string]interface{}{"interface": name}, 15*time.Second)
		case "ipsec":
			_ = db.QueryRowContext(ctx, `SELECT interface_name FROM ipsec_interfaces WHERE id = $1`, req.InterfaceID).Scan(&name)
			ms.gateway.sendCommandToAgent(agent, "ipsec_stop_interface", map[string]interface{}{"interface": name}, 15*time.Second)
			ms.gateway.sendCommandToAgent(agent, "ipsec_delete_interface", map[string]interface{}{"interface": name}, 15*time.Second)
		}
	}

	// Delete DB records (CASCADE handles peers/clients/connections)
	switch req.Protocol {
	case "wireguard":
		_, err := db.ExecContext(ctx, `DELETE FROM wireguard_interfaces WHERE id = $1`, req.InterfaceID)
		return err
	case "openvpn":
		_, err := db.ExecContext(ctx, `DELETE FROM openvpn_interfaces WHERE id = $1`, req.InterfaceID)
		return err
	case "ipsec":
		_, err := db.ExecContext(ctx, `DELETE FROM ipsec_interfaces WHERE id = $1`, req.InterfaceID)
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
		_, _ = db.ExecContext(ctx, `DELETE FROM wireguard_interfaces WHERE id = $1`, rb.TargetInterfaceID)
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
		_, _ = db.ExecContext(ctx, `DELETE FROM openvpn_interfaces WHERE id = $1`, rb.TargetInterfaceID)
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
		_, _ = db.ExecContext(ctx, `DELETE FROM ipsec_interfaces WHERE id = $1`, rb.TargetInterfaceID)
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
			_, _ = db.ExecContext(ctx, `DELETE FROM wireguard_interfaces WHERE id = $1`, rb.TargetInterfaceID)
		case "openvpn":
			_, _ = db.ExecContext(ctx, `DELETE FROM openvpn_interfaces WHERE id = $1`, rb.TargetInterfaceID)
		case "ipsec":
			_, _ = db.ExecContext(ctx, `DELETE FROM ipsec_interfaces WHERE id = $1`, rb.TargetInterfaceID)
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
	var srcAddrRaw, newAddrRaw sql.NullString
	_ = db.QueryRowContext(ctx, "SELECT address FROM wireguard_interfaces WHERE id = $1", srcInterfaceID).Scan(&srcAddrRaw)
	_ = db.QueryRowContext(ctx, "SELECT address FROM wireguard_interfaces WHERE id = $1", targetInterfaceID).Scan(&newAddrRaw)
	if !srcAddrRaw.Valid || !newAddrRaw.Valid {
		return
	}
	srcAddresses := strings.Split(srcAddrRaw.String, ",")
	newAddresses := strings.Split(newAddrRaw.String, ",")

	// Remap IPv4 subnet (host octet preserved via prefix REPLACE)
	if len(srcAddresses) > 0 && len(newAddresses) > 0 {
		oldSubnet := extractSubnetPrefix(strings.TrimSpace(srcAddresses[0]))
		newSubnet := extractSubnetPrefix(strings.TrimSpace(newAddresses[0]))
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
			oldIPv6Prefix = extractIPv6Prefix(strings.TrimSpace(addr))
			break
		}
	}
	for _, addr := range newAddresses {
		if strings.Contains(strings.TrimSpace(addr), ":") {
			newIPv6Prefix = extractIPv6Prefix(strings.TrimSpace(addr))
			break
		}
	}
	if oldIPv6Prefix != "" && newIPv6Prefix != "" && oldIPv6Prefix != newIPv6Prefix {
		_, _ = db.ExecContext(ctx, `UPDATE wireguard_peers SET allowed_ips = REPLACE(allowed_ips, $1, $2), updated_at = CURRENT_TIMESTAMP WHERE interface_id = $3`,
			oldIPv6Prefix, newIPv6Prefix, targetInterfaceID)
		logger.Info("[MigrationService] Phase 2b: remapped IPv6 peer AllowedIPs: %s* -> %s*", oldIPv6Prefix, newIPv6Prefix)
	}
}

// extractSubnetPrefix extracts the network prefix from a CIDR address.
// For IPv4 /24: "10.100.110.254/24" -> "10.100.110."
// For IPv4 /16: "10.100.110.254/16" -> "10.100."
// For other masks, extracts up to the last dot before the host part.
func extractSubnetPrefix(cidr string) string {
	// Strip CIDR suffix
	ip := strings.Split(cidr, "/")[0]
	parts := strings.Split(ip, ".")
	if len(parts) == 4 {
		// IPv4: return first 3 octets + dot (assumes /24)
		return parts[0] + "." + parts[1] + "." + parts[2] + "."
	}
	return ""
}

// extractIPv6Prefix extracts the IPv6 network prefix from a CIDR address.
// "fd42:42:42::1/128" -> "fd42:42:42::"
// "fd52:52:52::ffff:ffff:ffff:ffff/64" -> "fd52:52:52::"
func extractIPv6Prefix(cidr string) string {
	ip := strings.Split(cidr, "/")[0]
	// Find the "::" and take everything up to and including it
	if idx := strings.Index(ip, "::"); idx >= 0 {
		return ip[:idx+2]
	}
	// No :: — take up to last colon
	if idx := strings.LastIndex(ip, ":"); idx >= 0 {
		return ip[:idx+1]
	}
	return ""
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
		oldP, newP := extractSubnetPrefix(srcV4.String), extractSubnetPrefix(req.AddressOverride)
		prefixReplace(ctx, db, "openvpn_interfaces", "server_network", "id", targetInterfaceID, oldP, newP, "")
		prefixReplace(ctx, db, "openvpn_clients", "assigned_ip", "interface_id", targetInterfaceID, oldP, newP, "inet")
		prefixReplace(ctx, db, "openvpn_clients", "ccd_config", "interface_id", targetInterfaceID, oldP, newP, "")
		logger.Info("[MigrationService] OpenVPN clone %d: re-homed IPv4 %s* -> %s*", targetInterfaceID, oldP, newP)
	}
	if req.IPv6AddressOverride != "" {
		oldP, newP := extractIPv6Prefix(srcV6.String), extractIPv6Prefix(req.IPv6AddressOverride)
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
		oldP, newP := extractSubnetPrefix(srcV4.String), extractSubnetPrefix(req.AddressOverride)
		prefixReplace(ctx, db, "ipsec_interfaces", "virtual_ip_pool", "id", targetInterfaceID, oldP, newP, "cidr")
		prefixReplace(ctx, db, "ipsec_connections", "virtual_ip", "interface_id", targetInterfaceID, oldP, newP, "")
		logger.Info("[MigrationService] IPSec clone %d: re-homed IPv4 %s* -> %s*", targetInterfaceID, oldP, newP)
	}
	if req.IPv6AddressOverride != "" {
		oldP, newP := extractIPv6Prefix(srcV6.String), extractIPv6Prefix(req.IPv6AddressOverride)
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
	if err := db.QueryRowContext(ctx,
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

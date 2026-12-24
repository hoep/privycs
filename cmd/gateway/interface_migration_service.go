package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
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

	// Warnings is set when the job is started; the finished job shows them in
	// its progress detail.
	Warnings []string `json:"warnings,omitempty"`
}

// rollbackInfo tracks created records for potential rollback
type rollbackInfo struct {
	TargetInterfaceID         int      `json:"target_interface_id"`
	CreatedPeerIDs            []int    `json:"created_peer_ids"`
	CreatedProviderIDs        []string `json:"created_provider_ids"`
	CreatedTokenIDs           []int    `json:"created_token_ids"`
	OldProviderInterfaceID    int      `json:"old_provider_interface_id,omitempty"`
	UpdatedClientInterfaceIDs []int    `json:"updated_client_interface_ids,omitempty"`

	// notDeployed: nothing reached the target agent yet, so a rollback only
	// deletes the rows. Asking the agent to stop an interface it never had
	// fails, and the row would be kept as possibly live.
	notDeployed bool
}

// rollback undoes a partially completed migration of any protocol.
func (ms *MigrationService) rollback(ctx context.Context, db *sql.DB, protocol string, rb rollbackInfo) {
	switch protocol {
	case "wireguard":
		ms.rollbackWireguard(ctx, db, rb)
	case "openvpn":
		ms.rollbackOpenVPN(ctx, db, rb)
	case "ipsec":
		ms.rollbackIPSec(ctx, db, rb)
	}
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
	if err := checkMovable(ctx, db, req); err != nil {
		return nil, err
	}

	var preview *MigrationPreview
	var err error
	switch req.Protocol {
	case "wireguard":
		preview, err = ms.previewWireguard(ctx, db, req)
	case "openvpn":
		preview, err = ms.previewOpenVPN(ctx, db, req)
	case "ipsec":
		preview, err = ms.previewIPSec(ctx, db, req)
	default:
		return nil, fmt.Errorf("unsupported protocol: %s", req.Protocol)
	}
	if err != nil {
		return nil, err
	}
	warnings, err := ms.exitWarnings(ctx, db, req)
	if err != nil {
		return nil, err
	}
	preview.Warnings = append(warnings, preview.Warnings...)
	return preview, nil
}

// Execute runs the migration in a background goroutine
func (ms *MigrationService) Execute(ctx context.Context, req MigrationRequest, userID string) (*MigrationJob, error) {
	if err := ms.validate(req); err != nil {
		return nil, err
	}

	db := ms.gateway.connectionPool.GetDB()

	if err := checkMovable(ctx, db, req); err != nil {
		return nil, err
	}

	// Clone pre-flight: the clone INSERT copies the source's server_network /
	// server_network_ipv6 verbatim, so the clone must be handed its OWN
	// networks before anything is written. Runs here (not in migrateOpenVPN)
	// so a rejected/exhausted allocation surfaces as an HTTP 400 to the
	// operator and no half-built clone interface is ever created. The resolved
	// overrides also land in the job's options JSON for audit.
	if req.Mode == "clone" && req.Protocol == "openvpn" {
		if err := ms.resolveOpenVPNCloneNetworks(ctx, db, &req); err != nil {
			return nil, err
		}
	}

	warnings, err := ms.exitWarnings(ctx, db, req)
	if err != nil {
		return nil, err
	}

	// Create job record
	optionsJSON, _ := json.Marshal(req)
	var jobID string
	err = db.QueryRowContext(ctx, `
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
		Warnings:          warnings,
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

	if req.Mode == "move" {
		ms.updateJobProgress(job.ID, 90, "Removing source interface...")
		if err := ms.finishMove(ctx, db, job.ID, req); err != nil {
			logger.Error("[MigrationService] Move %s not finished, source interface %d kept: %v", job.ID, req.InterfaceID, err)
			ms.updateJobStatus(job.ID, "failed",
				"The interface was set up on the target site, but the source could not be removed and was kept. "+
					"Roll back to remove the copy, or remove the source yourself: "+err.Error())
			return
		}
	}

	ms.updateJobProgress(job.ID, 100, strings.Join(append([]string{"Migration completed."}, job.Warnings...), " "))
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
	if req.Mode == "move" && ms.gateway.GetAgentByID(req.SourceAgentID) == nil {
		return fmt.Errorf("source agent %s is not connected: a move has to stop the interface there", req.SourceAgentID)
	}

	return nil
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

	// A move keeps the source's name: the source goes away. A clone needs a
	// name no interface of any protocol uses -- the source itself has this
	// one, so a clone always gets a numbered variant.
	if req.Mode != "clone" || !interfaceNameTakenGlobally(ctx, db, originalName) {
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
		if !interfaceNameTakenGlobally(ctx, db, candidate) {
			return candidate
		}
	}

	// Fallback
	return fmt.Sprintf("wg%d", time.Now().Unix()%100000)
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

	if rb.TargetInterfaceID > 0 {
		ms.rollback(ctx, db, protocol, rb)
		exists, err := migrationInterfaceExists(ctx, db, protocol, rb.TargetInterfaceID)
		if err != nil {
			return fmt.Errorf("check rollback: %w", err)
		}
		if exists {
			return fmt.Errorf("the target site did not confirm the removal, the interface was kept")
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
	if err := rows.Err(); err != nil {
		return nil, err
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

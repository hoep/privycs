package main

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"
)

// MarkExpiredDecisionsInactive marks decisions whose own expires_at has passed as
// inactive. Expiry is driven by each ban's self-contained TTL, NOT by "absent from
// CrowdSec's active set" (that is MarkOrphanedDecisionsInactive, which must never
// touch suricata). So suricata IS expired here: an autoban with a duration writes an
// expires_at, CrowdSec drops it at that TTL, and the DB must follow -- excluding
// suricata left every temporary autoban is_active=true forever, diverging from the
// kernel. manual/cscli/test stay excluded: those are admin- or test-managed and are
// not meant to auto-clear on a TTL. A permanent suricata ban has expires_at NULL and
// is untouched by the IS NOT NULL guard.
func (r *CrowdSecRepository) MarkExpiredDecisionsInactive(agentID string) (int, error) {
	query := `
		UPDATE crowdsec_decisions
		SET is_active = false, updated_at = NOW()
		WHERE agent_id = $1
		AND is_active = true
		AND origin NOT IN ('manual', 'cscli', 'test')
		AND expires_at IS NOT NULL
		AND expires_at < NOW()`

	result, err := r.getDB().ExecContext(context.Background(), query, agentID)
	if err != nil {
		return 0, fmt.Errorf("failed to mark expired decisions inactive: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return int(rowsAffected), nil
}

// GetUnsynchronizedSuricataBans returns active Suricata bans without decision_id (failed CrowdSec sync)
func (r *CrowdSecRepository) GetUnsynchronizedSuricataBans(agentID string) ([]*CrowdSecDecision, error) {
	query := `
		SELECT id, agent_id, decision_id, ip_address, decision_type, origin, scenario,
		       scope, value, duration, created_at, expires_at, is_active, reason,
		       metadata, created_by, updated_at, cidr_range
		FROM crowdsec_decisions
		WHERE agent_id = $1
		AND origin = 'suricata'
		AND is_active = true
		AND (decision_id IS NULL OR decision_id = '')
		ORDER BY created_at DESC
		LIMIT 500`

	rows, err := r.getDB().QueryContext(context.Background(), query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get unsynchronized suricata bans: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var decisions []*CrowdSecDecision
	for rows.Next() {
		decision := &CrowdSecDecision{}
		var durationInterval *string
		// inet arrives as text; scanning it straight into net.IP kept the
		// ASCII bytes and logged the address as hex ("?3132...").
		var ipStr string

		err := rows.Scan(
			&decision.ID, &decision.AgentID, &decision.DecisionID, &ipStr,
			&decision.DecisionType, &decision.Origin, &decision.Scenario, &decision.Scope,
			&decision.Value, &durationInterval, &decision.CreatedAt, &decision.ExpiresAt,
			&decision.IsActive, &decision.Reason, &decision.Metadata, &decision.CreatedBy,
			&decision.UpdatedAt, &decision.CIDRRange,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan decision: %w", err)
		}
		decision.IPAddress = net.ParseIP(ipStr)

		// Parse duration interval
		if durationInterval != nil && *durationInterval != "" {
			duration, err := time.ParseDuration(*durationInterval)
			if err == nil {
				decision.Duration = &duration
			}
		}

		decisions = append(decisions, decision)
	}

	return decisions, rows.Err()
}

// MarkUnsynchronizedSuricataBansInactive marks active Suricata bans without decision_id as inactive
// These are bans that failed to sync to CrowdSec and should be cleaned up
func (r *CrowdSecRepository) MarkUnsynchronizedSuricataBansInactive(agentID string) (int, error) {
	query := `
		UPDATE crowdsec_decisions
		SET is_active = false, updated_at = NOW()
		WHERE agent_id = $1
		AND origin = 'suricata'
		AND is_active = true
		AND (decision_id IS NULL OR decision_id = '')`

	result, err := r.getDB().ExecContext(context.Background(), query, agentID)
	if err != nil {
		return 0, fmt.Errorf("failed to mark unsynchronized suricata bans inactive: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return int(rowsAffected), nil
}

// MarkOrphanedDecisionsInactive marks decisions not in activeIPs list as inactive
// ONLY affects decisions from CrowdSec - manual/cscli/suricata/test bans are preserved
func (r *CrowdSecRepository) MarkOrphanedDecisionsInactive(agentID string, activeIPs map[string]bool) (int, error) {
	if len(activeIPs) == 0 {
		// If no active IPs from CrowdSec, mark all CrowdSec decisions as inactive
		// Manual/cscli/Suricata/Test bans are NOT affected
		query := `
			UPDATE crowdsec_decisions
			SET is_active = false, updated_at = NOW()
			WHERE agent_id = $1
			AND is_active = true
			AND origin NOT IN ('manual', 'cscli', 'suricata', 'test')`

		result, err := r.getDB().ExecContext(context.Background(), query, agentID)
		if err != nil {
			return 0, fmt.Errorf("failed to mark all crowdsec decisions inactive: %w", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return 0, fmt.Errorf("failed to get rows affected: %w", err)
		}

		return int(rowsAffected), nil
	}

	// Build list of active IPs for SQL IN clause
	ipList := make([]string, 0, len(activeIPs))
	for ip := range activeIPs {
		ipList = append(ipList, ip)
	}

	// Use ANY with ARRAY to handle large IP lists efficiently
	// ONLY affects CrowdSec decisions (not manual/cscli/suricata/test)
	query := `
		UPDATE crowdsec_decisions
		SET is_active = false, updated_at = NOW()
		WHERE agent_id = $1
		AND is_active = true
		AND origin NOT IN ('manual', 'cscli', 'suricata', 'test')
		AND host(ip_address) != ALL($2)`

	result, err := r.getDB().ExecContext(context.Background(), query, agentID, pq.Array(ipList))
	if err != nil {
		return 0, fmt.Errorf("failed to mark orphaned decisions inactive: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return int(rowsAffected), nil
}

// ListUnreportedDecisionIPs returns the addresses of active Suricata and CLI
// bans that are not among the reported ones.
func (r *CrowdSecRepository) ListUnreportedDecisionIPs(ctx context.Context, agentID string, reported map[string]bool) ([]string, error) {
	rows, err := r.getDB().QueryContext(ctx, `
		SELECT host(ip_address) FROM crowdsec_decisions
		WHERE agent_id = $1 AND is_active AND origin IN ('suricata', 'cscli')`, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list decisions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var missing []string
	for rows.Next() {
		var ip string
		if err := rows.Scan(&ip); err != nil {
			return nil, fmt.Errorf("failed to scan decision address: %w", err)
		}
		if !reported[ip] {
			missing = append(missing, ip)
		}
	}
	return missing, rows.Err()
}

// DeactivateDecisions ends the Suricata and CLI bans of the given addresses.
func (r *CrowdSecRepository) DeactivateDecisions(ctx context.Context, agentID string, ips []string) (int64, error) {
	result, err := r.getDB().ExecContext(ctx, `
		UPDATE crowdsec_decisions
		SET is_active = false, updated_at = NOW()
		WHERE agent_id = $1 AND is_active AND origin IN ('suricata', 'cscli')
		  AND ip_address = ANY($2::inet[])`, agentID, pq.Array(ips))
	if err != nil {
		return 0, fmt.Errorf("failed to deactivate decisions: %w", err)
	}
	return result.RowsAffected()
}

// ManualBanRow is a manual ban as one site has it.
type ManualBanRow struct {
	AgentID      string
	Target       string // address or network
	DecisionType string
	Active       bool // active and not run out
	CreatedAt    time.Time
	ExpiresAt    *time.Time
	DeletedAt    *time.Time // set when an admin removed it
	Reason       *string
	CreatedBy    string
}

// ListManualBans returns the manual bans of all sites that were made or
// removed since the given time.
func (r *CrowdSecRepository) ListManualBans(ctx context.Context, since time.Time) ([]ManualBanRow, error) {
	rows, err := r.getDB().QueryContext(ctx, `
		SELECT agent_id, COALESCE(NULLIF(cidr_range, ''), host(ip_address)), decision_type,
		       is_active AND (expires_at IS NULL OR expires_at > NOW()),
		       created_at, expires_at, deleted_at, reason, COALESCE(created_by, '')
		FROM crowdsec_decisions
		WHERE origin = 'manual' AND (created_at > $1 OR deleted_at > $1)`, since)
	if err != nil {
		return nil, fmt.Errorf("failed to list manual bans: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []ManualBanRow
	for rows.Next() {
		var b ManualBanRow
		if err := rows.Scan(&b.AgentID, &b.Target, &b.DecisionType, &b.Active,
			&b.CreatedAt, &b.ExpiresAt, &b.DeletedAt, &b.Reason, &b.CreatedBy); err != nil {
			return nil, fmt.Errorf("failed to scan manual ban: %w", err)
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

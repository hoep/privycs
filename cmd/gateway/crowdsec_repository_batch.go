package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// UpsertDecisionsBatch inserts or updates many CrowdSec decisions in a single
// SQL statement per chunk. Replaces the per-row SELECT+UPDATE loop in
// UpsertDecision used by handleCrowdSecDecisionsFullSync, which incurred
// ~2 N round-trips for an N-decision sync (~54k for a 27k-decision full sync,
// times 12 syncs/min times 3 agents — the dominant Postgres workload on the
// gateway, observed 2026-05-07: 2 billion UPDATEs across a 509k-row table).
//
// Strategy:
//   - One INSERT … VALUES (…), (…), … ON CONFLICT … DO UPDATE … per chunk.
//   - Conflict target is the FULL unique index on (agent_id, ip_address)
//     (migration 20260711170000). A re-ban whose row was deactivated by the
//     reconciliation step (expired / orphaned) is REVIVED in place via
//     DO UPDATE SET is_active = TRUE, deleted_at = NULL — not re-inserted.
//     The previous partial conflict target (WHERE is_active = true) could not
//     see deactivated rows, so every deactivate→resync cycle inserted a
//     duplicate, bloating the table with millions of churn rows.
//   - Conditional UPDATE (WHERE … IS DISTINCT FROM …) prevents heap-writes
//     when nothing actually changed. Only identity-bearing fields are in the
//     diff; `duration` is intentionally excluded because the agent re-derives
//     it (expires_at − now()) every sync, drifting by sub-second amounts
//     that don't reflect a real change. expires_at is the authoritative
//     renewal signal. `NOT is_active` is in the diff so a deactivated row is
//     always revived even when no other field changed.
//   - origin='manual' of an ACTIVE ban is preserved across syncs via CASE
//     expression — manual bans must never be overwritten by an agent's
//     CrowdSec-CLI origin. A revived row is a new ban: it takes origin and start
//     from the sync, and does not inherit the reason of a ban of another origin.
//   - Chunk size 1500: each row carries 25 placeholders, so 1500×25 = 37,500
//     params well under PostgreSQL's 65,535 hard limit. Chunks beyond this
//     would silently fail with "too many bind parameters".
//   - Taxonomy classification still happens per-row (cheap, indexed lookup);
//     the classified fields are folded into the batch parameters.
//
// Returns the number of rows where a write actually occurred (insert or real
// update — Postgres counts only matched-and-updated rows in RowsAffected when
// the UPDATE has a WHERE clause).
func (r *CrowdSecRepository) UpsertDecisionsBatch(ctx context.Context, decisions []*CrowdSecDecision) (int, error) {
	if len(decisions) == 0 {
		return 0, nil
	}
	decisions = dedupeDecisionsByConflictKey(decisions)
	const chunkSize = 1500
	totalAffected := 0
	for i := 0; i < len(decisions); i += chunkSize {
		end := i + chunkSize
		if end > len(decisions) {
			end = len(decisions)
		}
		n, err := r.upsertDecisionsChunk(ctx, decisions[i:end])
		if err != nil {
			return totalAffected, err
		}
		totalAffected += n
	}
	return totalAffected, nil
}

// dedupeDecisionsByConflictKey collapses decisions that share the conflict target
// of upsertDecisionsChunk -- the unique index on (agent_id, ip_address) -- keeping
// the one that ends last (no end counts as last), because that is how long the
// address stays banned. Of equal ones the last occurrence wins, which is what the
// per-row UPSERT loop this batch replaced used to leave behind.
//
// This is not an optimization, it is a correctness requirement. PostgreSQL refuses
// to let one INSERT ... ON CONFLICT DO UPDATE touch the same row twice:
//
//	ERROR:  ON CONFLICT DO UPDATE command cannot affect row a second time
//	HINT:  Ensure that no rows proposed for insertion within the same command have
//	       duplicate constrained values.
//
// The whole chunk is one command, so a single duplicated IP inside a 1500-row chunk
// aborts all 1500 rows, upsertDecisionsChunk returns an error and UpsertDecisionsBatch
// gives up on every remaining chunk -- the rest of that agent's sync is dropped.
// CrowdSec ships duplicates routinely (the same IP banned by two scenarios arrives as
// two decisions with different decision_ids), and the live database logs the abort
// 3,325 times in the 2026-07-05..12 window alone.
//
// Deduplication has to happen BEFORE chunking: duplicates that land in two different
// chunks are two separate commands and upsert correctly, so only same-chunk duplicates
// were ever fatal -- but the chunk boundary is arbitrary, so the only reliable fix is
// to make the key unique across the whole batch.
func dedupeDecisionsByConflictKey(decisions []*CrowdSecDecision) []*CrowdSecDecision {
	out := make([]*CrowdSecDecision, 0, len(decisions))
	pos := make(map[string]int, len(decisions))
	for _, d := range decisions {
		if d == nil {
			continue
		}
		key := d.AgentID + "|" + d.IPAddress.String()
		if i, seen := pos[key]; seen {
			if !endsBefore(d.ExpiresAt, out[i].ExpiresAt) {
				out[i] = d
			}
			continue
		}
		pos[key] = len(out)
		out = append(out, d)
	}
	return out
}

// endsBefore compares two ban ends; nil means the ban does not end.
func endsBefore(a, b *time.Time) bool {
	if a == nil {
		return false
	}
	return b == nil || a.Before(*b)
}

func (r *CrowdSecRepository) upsertDecisionsChunk(ctx context.Context, chunk []*CrowdSecDecision) (int, error) {
	if len(chunk) == 0 {
		return 0, nil
	}

	// Per-batch scenario→classification cache. CrowdSec full-syncs ship
	// many decisions but the *unique scenario count* is tiny — typically
	// 50–200 distinct scenarios across a 27k-decision batch (mostly
	// "crowdsec/community-blocklist", a handful of "Suricata IDS Alert ..."
	// variants, etc.). Each scenario maps deterministically to one
	// classification, so we look up each scenario at most once per batch
	// and apply the result to every decision sharing it. The initial
	// implementation classified per row, which produced ~27k taxonomy
	// SELECTs per batch — observable as the new dominant hot-path right
	// after the v0.8.1.196 batch-upsert deployment.
	taxonomyRepo := NewTaxonomyRepository(r.getDB)
	type classified struct {
		threatDomain, threatCategoryID, threatCategoryName,
		threatSubcategoryID, threatSubcategoryName, threatSeverity, mitreTacticID sql.NullString
		threatPriority           sql.NullInt64
		classificationConfidence sql.NullFloat64
		classifiedAt             sql.NullTime
	}
	scenarioCache := make(map[string]classified)
	classifyScenario := func(scenario string) classified {
		if c, ok := scenarioCache[scenario]; ok {
			return c
		}
		var c classified
		mapping, err := taxonomyRepo.ClassifyCrowdSecDecision(ctx, scenario)
		if err == nil && mapping != nil {
			c = classified{
				threatDomain:             sql.NullString{String: mapping.ThreatDomain, Valid: true},
				threatCategoryID:         sql.NullString{String: mapping.CategoryID, Valid: true},
				threatCategoryName:       sql.NullString{String: mapping.CategoryName, Valid: true},
				threatSubcategoryID:      sql.NullString{String: mapping.SubcategoryID, Valid: mapping.SubcategoryID != ""},
				threatSubcategoryName:    sql.NullString{String: mapping.SubcategoryName, Valid: mapping.SubcategoryName != ""},
				threatSeverity:           sql.NullString{String: mapping.Severity, Valid: true},
				threatPriority:           sql.NullInt64{Int64: int64(mapping.Priority), Valid: true},
				mitreTacticID:            sql.NullString{String: mapping.MitreTacticID, Valid: mapping.MitreTacticID != ""},
				classificationConfidence: sql.NullFloat64{Float64: mapping.Confidence, Valid: true},
				classifiedAt:             sql.NullTime{Time: time.Now(), Valid: true},
			}
		}
		scenarioCache[scenario] = c
		return c
	}

	classifications := make([]classified, len(chunk))
	for idx, d := range chunk {
		if d.Scenario != nil && *d.Scenario != "" {
			classifications[idx] = classifyScenario(*d.Scenario)
		}
	}

	// Build VALUES (...), (...), ... clause and the matching args slice.
	var placeholders []string
	args := make([]interface{}, 0, len(chunk)*25)
	paramIdx := 1
	for idx, d := range chunk {
		c := classifications[idx]

		var durationStr *string
		if d.Duration != nil {
			s := d.Duration.String()
			durationStr = &s
		}

		var metadataValue interface{} = d.Metadata
		if len(d.Metadata) == 0 {
			metadataValue = nil
		}

		row := []interface{}{
			d.AgentID, d.DecisionID, d.IPAddress.String(), d.CIDRRange,
			d.DecisionType, d.Origin, d.Scenario, d.Scope, d.Value,
			durationStr, d.ExpiresAt, d.Reason, metadataValue, d.CreatedBy, true,
			c.threatDomain, c.threatCategoryID, c.threatCategoryName,
			c.threatSubcategoryID, c.threatSubcategoryName,
			c.threatSeverity, c.threatPriority, c.mitreTacticID,
			c.classificationConfidence, c.classifiedAt,
		}

		// Build "($N, $N+1, ..., $N+24)"
		ph := make([]string, len(row))
		for i := range row {
			ph[i] = fmt.Sprintf("$%d", paramIdx)
			paramIdx++
		}
		placeholders = append(placeholders, "("+strings.Join(ph, ", ")+")")
		args = append(args, row...)
	}

	query := `
		INSERT INTO crowdsec_decisions (
			agent_id, decision_id, ip_address, cidr_range, decision_type, origin,
			scenario, scope, value, duration, expires_at,
			reason, metadata, created_by, is_active,
			threat_domain, threat_category_id, threat_category_name,
			threat_subcategory_id, threat_subcategory_name,
			threat_severity, threat_priority, mitre_tactic_id,
			classification_confidence, classified_at
		) VALUES ` + strings.Join(placeholders, ", ") + `
		ON CONFLICT (agent_id, ip_address)
		DO UPDATE SET
			decision_id   = EXCLUDED.decision_id,
			decision_type = EXCLUDED.decision_type,
			cidr_range    = EXCLUDED.cidr_range,
			origin        = CASE WHEN crowdsec_decisions.is_active AND crowdsec_decisions.origin = 'manual' THEN 'manual' ELSE EXCLUDED.origin END,
			reason        = CASE WHEN crowdsec_decisions.is_active OR crowdsec_decisions.origin = EXCLUDED.origin THEN crowdsec_decisions.reason ELSE EXCLUDED.reason END,
			created_by    = CASE WHEN crowdsec_decisions.is_active OR crowdsec_decisions.origin = EXCLUDED.origin THEN crowdsec_decisions.created_by ELSE EXCLUDED.created_by END,
			created_at    = CASE WHEN crowdsec_decisions.is_active THEN crowdsec_decisions.created_at ELSE NOW() END,
			scenario      = EXCLUDED.scenario,
			scope         = EXCLUDED.scope,
			value         = EXCLUDED.value,
			duration      = EXCLUDED.duration,
			expires_at    = EXCLUDED.expires_at,
			is_active     = TRUE,
			deleted_at    = NULL,
			updated_at    = NOW()
		WHERE crowdsec_decisions.decision_id   IS DISTINCT FROM EXCLUDED.decision_id
		   OR crowdsec_decisions.decision_type IS DISTINCT FROM EXCLUDED.decision_type
		   OR crowdsec_decisions.cidr_range IS DISTINCT FROM EXCLUDED.cidr_range
		   OR (crowdsec_decisions.origin <> 'manual'
		         AND crowdsec_decisions.origin IS DISTINCT FROM EXCLUDED.origin)
		   OR crowdsec_decisions.scenario   IS DISTINCT FROM EXCLUDED.scenario
		   OR crowdsec_decisions.scope      IS DISTINCT FROM EXCLUDED.scope
		   OR crowdsec_decisions.value      IS DISTINCT FROM EXCLUDED.value
		   OR crowdsec_decisions.expires_at IS DISTINCT FROM EXCLUDED.expires_at
		   OR NOT crowdsec_decisions.is_active`

	res, err := r.getDB().ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("batch upsert failed (chunk size %d): %w", len(chunk), err)
	}
	affected, _ := res.RowsAffected()
	return int(affected), nil
}

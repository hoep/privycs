package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// ============================================================================
// DNS SYNC REPOSITORY
// ============================================================================
//
// CRUD for dns_sync_sources (external AdGuard Home / Pi-hole servers the
// Gateway pulls custom DNS records from) and dns_synced_records (the records
// pulled from each source).
//
// The merged, precedence-resolved record set for an agent is built at read
// time by ListMergedRecordsForAgent:
//   - sources ordered by priority ASC (lowest number = highest priority = wins)
//   - first source to define a given domain wins (dedupe by domain)
//   - any domain covered by an active domain_routing rule for that agent is
//     EXCLUDED (domain-routing wins over a custom record for the same name)
//
// Tables: migrations/010_dns_custom_record_sync.up.sql

// DNSSyncSource is a configured external DNS server for an agent.
type DNSSyncSource struct {
	ID                  int        `json:"id"`
	AgentID             string     `json:"agent_id"`
	Type                string     `json:"type"` // adguard | pihole
	URL                 string     `json:"url"`
	Username            string     `json:"username"`
	CredentialEncrypted string     `json:"-"` // never serialized; API exposes has_credentials
	HasCredentials      bool       `json:"has_credentials"`
	Priority            int        `json:"priority"`
	Enabled             bool       `json:"enabled"`
	SyncIntervalSeconds int        `json:"sync_interval_seconds"`
	LastSyncAt          *time.Time `json:"last_sync_at,omitempty"`
	LastSyncStatus      string     `json:"last_sync_status,omitempty"`
	LastError           string     `json:"last_error,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// DNSSyncedRecord is one custom DNS record pulled from a source.
type DNSSyncedRecord struct {
	Domain     string `json:"domain"`
	RecordType string `json:"type"`  // A | AAAA | CNAME
	Value      string `json:"value"` // IP or target hostname
	IsWildcard bool   `json:"is_wildcard"`
	// SourceID identifies which sync source this record came from. The merged
	// records list is per-domain (DISTINCT ON domain), so this is the winning
	// (highest-priority) source. Exposed so the UI can label each record with
	// its source (without it the frontend showed "source #undefined").
	SourceID int `json:"source_id,omitempty"`
}

// DNSSyncRepository handles database operations for custom DNS record sync.
type DNSSyncRepository struct {
	db *sql.DB
}

// NewDNSSyncRepository creates a new DNS sync repository instance.
func NewDNSSyncRepository(db *sql.DB) *DNSSyncRepository {
	return &DNSSyncRepository{db: db}
}

// ============================================================================
// SOURCE CRUD
// ============================================================================

const dnsSyncSourceColumns = `id, agent_id, type, url, COALESCE(username, ''),
	COALESCE(credential_encrypted, ''), priority, enabled, sync_interval_seconds,
	last_sync_at, COALESCE(last_sync_status, ''), COALESCE(last_error, ''),
	created_at, updated_at`

func (r *DNSSyncRepository) scanSource(row interface {
	Scan(dest ...interface{}) error
}) (*DNSSyncSource, error) {
	var s DNSSyncSource
	var lastSyncAt sql.NullTime
	if err := row.Scan(
		&s.ID, &s.AgentID, &s.Type, &s.URL, &s.Username,
		&s.CredentialEncrypted, &s.Priority, &s.Enabled, &s.SyncIntervalSeconds,
		&lastSyncAt, &s.LastSyncStatus, &s.LastError,
		&s.CreatedAt, &s.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if lastSyncAt.Valid {
		t := lastSyncAt.Time
		s.LastSyncAt = &t
	}
	s.HasCredentials = s.CredentialEncrypted != ""
	return &s, nil
}

// ListSources returns all sources for an agent, ordered by priority.
func (r *DNSSyncRepository) ListSources(ctx context.Context, agentID string) ([]DNSSyncSource, error) {
	query := `SELECT ` + dnsSyncSourceColumns + `
		FROM dns_sync_sources
		WHERE agent_id = $1
		ORDER BY priority ASC, id ASC`

	rows, err := r.db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list dns sync sources: %w", err)
	}
	defer rows.Close()

	sources := make([]DNSSyncSource, 0)
	for rows.Next() {
		s, err := r.scanSource(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan dns sync source: %w", err)
		}
		sources = append(sources, *s)
	}
	return sources, rows.Err()
}

// GetSource returns a single source by id.
func (r *DNSSyncRepository) GetSource(ctx context.Context, id int) (*DNSSyncSource, error) {
	query := `SELECT ` + dnsSyncSourceColumns + ` FROM dns_sync_sources WHERE id = $1`
	s, err := r.scanSource(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("not found")
		}
		return nil, fmt.Errorf("failed to get dns sync source: %w", err)
	}
	return s, nil
}

// ListEnabledSources returns every enabled source across all agents. The pull
// worker uses this to decide which sources are due for a refresh.
func (r *DNSSyncRepository) ListEnabledSources(ctx context.Context) ([]DNSSyncSource, error) {
	query := `SELECT ` + dnsSyncSourceColumns + `
		FROM dns_sync_sources
		WHERE enabled = true
		ORDER BY agent_id, priority ASC, id ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list enabled dns sync sources: %w", err)
	}
	defer rows.Close()

	sources := make([]DNSSyncSource, 0)
	for rows.Next() {
		s, err := r.scanSource(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan dns sync source: %w", err)
		}
		sources = append(sources, *s)
	}
	return sources, rows.Err()
}

// CreateSource inserts a new source. credentialEncrypted may be "" (no
// credential). Returns the created source with id/timestamps populated.
func (r *DNSSyncRepository) CreateSource(ctx context.Context, s *DNSSyncSource, credentialEncrypted string) (*DNSSyncSource, error) {
	query := `
		INSERT INTO dns_sync_sources
			(agent_id, type, url, username, credential_encrypted, priority, enabled, sync_interval_seconds)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, $8)
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRowContext(ctx, query,
		s.AgentID, s.Type, s.URL, s.Username, credentialEncrypted,
		s.Priority, s.Enabled, s.SyncIntervalSeconds,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create dns sync source: %w", err)
	}
	s.CredentialEncrypted = credentialEncrypted
	s.HasCredentials = credentialEncrypted != ""
	return s, nil
}

// UpdateSource updates the mutable fields of a source. The credential is
// set-only: pass updateCredential=false to keep the existing stored value,
// or updateCredential=true with credentialEncrypted (may be "" to clear).
func (r *DNSSyncRepository) UpdateSource(ctx context.Context, id int, s *DNSSyncSource, updateCredential bool, credentialEncrypted string) error {
	if updateCredential {
		query := `
			UPDATE dns_sync_sources
			SET type = $2, url = $3, username = $4, credential_encrypted = NULLIF($5, ''),
			    priority = $6, enabled = $7, sync_interval_seconds = $8, updated_at = now()
			WHERE id = $1`
		res, err := r.db.ExecContext(ctx, query, id,
			s.Type, s.URL, s.Username, credentialEncrypted,
			s.Priority, s.Enabled, s.SyncIntervalSeconds)
		if err != nil {
			return fmt.Errorf("failed to update dns sync source: %w", err)
		}
		return affectedOrNotFound(res)
	}

	query := `
		UPDATE dns_sync_sources
		SET type = $2, url = $3, username = $4,
		    priority = $5, enabled = $6, sync_interval_seconds = $7, updated_at = now()
		WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id,
		s.Type, s.URL, s.Username,
		s.Priority, s.Enabled, s.SyncIntervalSeconds)
	if err != nil {
		return fmt.Errorf("failed to update dns sync source: %w", err)
	}
	return affectedOrNotFound(res)
}

// DeleteSource removes a source (its synced records cascade via FK).
func (r *DNSSyncRepository) DeleteSource(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM dns_sync_sources WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete dns sync source: %w", err)
	}
	return affectedOrNotFound(res)
}

// UpdateSourceSyncStatus records the outcome of a pull attempt. lastErr "" =
// success. status is a short label such as "ok" or "error".
func (r *DNSSyncRepository) UpdateSourceSyncStatus(ctx context.Context, id int, status, lastErr string) error {
	query := `
		UPDATE dns_sync_sources
		SET last_sync_at = now(), last_sync_status = $2, last_error = NULLIF($3, ''), updated_at = now()
		WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id, status, lastErr)
	if err != nil {
		return fmt.Errorf("failed to update dns sync status: %w", err)
	}
	return nil
}

func affectedOrNotFound(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

// ============================================================================
// SYNCED RECORD OPERATIONS
// ============================================================================

// UpsertSourceRecords replaces ALL records for a source transactionally:
// the source's existing rows are deleted and the supplied set is inserted.
// This gives last-write-wins semantics per source (records removed upstream
// disappear, new ones appear) in a single atomic step.
func (r *DNSSyncRepository) UpsertSourceRecords(ctx context.Context, agentID string, sourceID int, records []DNSSyncedRecord) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, "DELETE FROM dns_synced_records WHERE source_id = $1", sourceID); err != nil {
		return fmt.Errorf("failed to clear source records: %w", err)
	}

	const insert = `
		INSERT INTO dns_synced_records (agent_id, source_id, domain, record_type, value, is_wildcard, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, now())`
	for _, rec := range records {
		domain := strings.ToLower(strings.TrimSpace(rec.Domain))
		if domain == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, insert,
			agentID, sourceID, domain, rec.RecordType, rec.Value, rec.IsWildcard); err != nil {
			return fmt.Errorf("failed to insert synced record %q: %w", domain, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit synced records: %w", err)
	}
	return nil
}

// ListMergedRecordsForAgent returns the precedence-resolved custom DNS record
// set for an agent:
//   - sources ordered by priority ASC (lowest = wins), then id ASC
//   - first source to define a given domain wins (deduped by domain)
//   - domains covered by an active domain_routing rule for the agent are
//     excluded (domain-routing wins)
func (r *DNSSyncRepository) ListMergedRecordsForAgent(ctx context.Context, agentID string) ([]DNSSyncedRecord, error) {
	// Pull every synced record joined to its (enabled) source, ordered so the
	// highest-priority source for each domain comes first. DISTINCT ON (domain)
	// then keeps that first row per domain.
	query := `
		SELECT DISTINCT ON (rec.domain)
		       rec.domain, COALESCE(rec.record_type, ''), COALESCE(rec.value, ''), COALESCE(rec.is_wildcard, false), src.id
		FROM dns_synced_records rec
		JOIN dns_sync_sources src ON src.id = rec.source_id
		WHERE rec.agent_id = $1 AND src.enabled = true
		ORDER BY rec.domain, src.priority ASC, src.id ASC`

	rows, err := r.db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list merged synced records: %w", err)
	}
	defer rows.Close()

	candidates := make([]DNSSyncedRecord, 0)
	for rows.Next() {
		var rec DNSSyncedRecord
		if err := rows.Scan(&rec.Domain, &rec.RecordType, &rec.Value, &rec.IsWildcard, &rec.SourceID); err != nil {
			return nil, fmt.Errorf("failed to scan merged record: %w", err)
		}
		candidates = append(candidates, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Load active domain-routing patterns for the agent; domain-routing wins,
	// so any custom record whose domain is covered by a routing pattern is
	// dropped from the merged set.
	routed, err := r.activeDomainRoutingPatterns(ctx, agentID)
	if err != nil {
		return nil, err
	}

	merged := make([]DNSSyncedRecord, 0, len(candidates))
	for _, rec := range candidates {
		if domainCoveredByRouting(rec.Domain, routed) {
			continue
		}
		merged = append(merged, rec)
	}
	return merged, nil
}

// activeDomainRoutingPatterns returns the lower-cased domain patterns of all
// enabled, non-CIDR rules belonging to enabled domain_routing groups for the
// agent. These take precedence over custom synced records.
func (r *DNSSyncRepository) activeDomainRoutingPatterns(ctx context.Context, agentID string) ([]string, error) {
	query := `
		SELECT DISTINCT lower(rule.domain_pattern)
		FROM domain_routing_rules rule
		JOIN domain_routing_groups grp ON grp.id = rule.group_id
		WHERE grp.agent_id = $1
		  AND grp.enabled = true
		  AND rule.enabled = true
		  AND COALESCE(rule.rule_type, 'domain') <> 'ip_range'`

	rows, err := r.db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to load domain routing patterns: %w", err)
	}
	defer rows.Close()

	patterns := make([]string, 0)
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("failed to scan domain routing pattern: %w", err)
		}
		p = strings.TrimSpace(p)
		if p != "" {
			patterns = append(patterns, p)
		}
	}
	return patterns, rows.Err()
}

// domainCoveredByRouting reports whether a custom record domain is covered by
// any domain-routing pattern. A pattern matches the domain exactly, or as a
// parent suffix (a routing pattern for "example.com" covers "a.example.com"
// and the wildcard pattern "*.example.com"). Leading "*." on either side is
// normalized to its base before comparison.
func domainCoveredByRouting(domain string, patterns []string) bool {
	d := normalizeDomainForMatch(domain)
	if d == "" {
		return false
	}
	for _, raw := range patterns {
		p := normalizeDomainForMatch(raw)
		if p == "" {
			continue
		}
		if d == p || strings.HasSuffix(d, "."+p) {
			return true
		}
	}
	return false
}

// normalizeDomainForMatch lower-cases, trims a trailing dot, and strips a
// leading "*." wildcard label so wildcard and exact patterns compare on the
// same base domain.
func normalizeDomainForMatch(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimSuffix(s, ".")
	s = strings.TrimPrefix(s, "*.")
	return s
}

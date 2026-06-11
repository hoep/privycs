package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// THREAT TAXONOMY REPOSITORY - DATABASE ACCESS LAYER
// ============================================================================
//
// Provides database access for unified threat taxonomy system.
// Gateway-only component (Agent does NOT access database directly).
//
// COMPLIANCE (CLAUDE.md):
// - SQL parameterization for injection prevention
// - Context timeouts for query performance
// - No hardcoded values
// - Clean Architecture: Repository pattern with interface

// TaxonomyRepository provides database access for threat taxonomy
type TaxonomyRepository struct {
	getDB func() *sql.DB // DB connection provider for pooling/testing
}

// NewTaxonomyRepository creates repository with DB connection provider
func NewTaxonomyRepository(getDB func() *sql.DB) *TaxonomyRepository {
	return &TaxonomyRepository{getDB: getDB}
}

// ThreatDomain represents a Level 1 threat domain
type ThreatDomain struct {
	ID              int       `json:"id"`
	Domain          string    `json:"domain"`
	Description     string    `json:"description"`
	Icon            string    `json:"icon"`
	CategoryCount   int       `json:"category_count"`
	AlertCount      int       `json:"alert_count"`
	DecisionCount   int       `json:"decision_count"`
	HighestSeverity string    `json:"highest_severity"`
	CreatedAt       time.Time `json:"created_at"`
}

// ThreatCategory represents a Level 2 unified category
type ThreatCategory struct {
	ID               int       `json:"id"`
	ThreatDomain     string    `json:"threat_domain"`
	CategoryID       string    `json:"category_id"`
	CategoryName     string    `json:"category_name"`
	Description      string    `json:"description"`
	Severity         string    `json:"severity"`
	Priority         int       `json:"priority"`
	MitreTacticID    string    `json:"mitre_tactic_id"`
	MitreTacticName  string    `json:"mitre_tactic_name"`
	MitreTechniqueID string    `json:"mitre_technique_id"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
}

// TaxonomyMapping represents classification mapping result
type TaxonomyMapping struct {
	ThreatDomain    string  `json:"threat_domain"`
	CategoryID      string  `json:"category_id"`
	CategoryName    string  `json:"category_name"`
	SubcategoryID   string  `json:"subcategory_id"`
	SubcategoryName string  `json:"subcategory_name"`
	Severity        string  `json:"severity"`
	Priority        int     `json:"priority"`
	MitreTacticID   string  `json:"mitre_tactic_id"`
	Confidence      float64 `json:"confidence"`
	MappingSource   string  `json:"mapping_source"` // "suricata", "crowdsec", "blocklist"
}

// ============================================================================
// DOMAIN RETRIEVAL
// ============================================================================

// GetAllDomains retrieves all threat domains with counts
func (r *TaxonomyRepository) GetAllDomains(ctx context.Context, agentID string) ([]ThreatDomain, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		SELECT DISTINCT
			t.threat_domain,
			t.domain_description,
			t.domain_icon,
			COUNT(DISTINCT t.category_id) as category_count,
			(SELECT COUNT(*) FROM suricata_alerts WHERE agent_id = $1 AND threat_domain = t.threat_domain) as alert_count,
			(SELECT COUNT(*) FROM crowdsec_decisions WHERE agent_id = $1 AND threat_domain = t.threat_domain) as decision_count,
			COALESCE(
				(SELECT severity FROM unified_threat_taxonomy WHERE threat_domain = t.threat_domain ORDER BY
					CASE severity
						WHEN 'critical' THEN 1
						WHEN 'high' THEN 2
						WHEN 'medium' THEN 3
						WHEN 'low' THEN 4
					END
				LIMIT 1),
				'low'
			) as highest_severity
		FROM unified_threat_taxonomy t
		WHERE t.is_active = TRUE
		GROUP BY t.threat_domain, t.domain_description, t.domain_icon
		ORDER BY t.threat_domain
	`

	rows, err := r.getDB().QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query threat domains: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var domains []ThreatDomain
	for rows.Next() {
		var d ThreatDomain
		err := rows.Scan(
			&d.Domain,
			&d.Description,
			&d.Icon,
			&d.CategoryCount,
			&d.AlertCount,
			&d.DecisionCount,
			&d.HighestSeverity,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan domain row: %w", err)
		}
		domains = append(domains, d)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating domain rows: %w", err)
	}

	return domains, nil
}

// GetDomainStatistics retrieves statistics for a specific domain
func (r *TaxonomyRepository) GetDomainStatistics(ctx context.Context, agentID string, domain string) (*ThreatDomain, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		SELECT
			threat_domain,
			domain_description,
			domain_icon,
			COUNT(DISTINCT category_id) as category_count,
			(SELECT COUNT(*) FROM suricata_alerts WHERE agent_id = $1 AND threat_domain = $2) as alert_count,
			(SELECT COUNT(*) FROM crowdsec_decisions WHERE agent_id = $1 AND threat_domain = $2) as decision_count,
			COALESCE(
				(SELECT severity FROM unified_threat_taxonomy WHERE threat_domain = $2 ORDER BY
					CASE severity
						WHEN 'critical' THEN 1
						WHEN 'high' THEN 2
						WHEN 'medium' THEN 3
						WHEN 'low' THEN 4
					END
				LIMIT 1),
				'low'
			) as highest_severity
		FROM unified_threat_taxonomy
		WHERE is_active = TRUE AND threat_domain = $2
		GROUP BY threat_domain, domain_description, domain_icon
	`

	d := &ThreatDomain{}
	err := r.getDB().QueryRowContext(ctx, query, agentID, domain).Scan(
		&d.Domain,
		&d.Description,
		&d.Icon,
		&d.CategoryCount,
		&d.AlertCount,
		&d.DecisionCount,
		&d.HighestSeverity,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("domain not found: %s", domain)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query domain statistics: %w", err)
	}

	return d, nil
}

// ============================================================================
// CATEGORY RETRIEVAL
// ============================================================================

// GetCategoriesByDomain retrieves all categories for a specific domain
func (r *TaxonomyRepository) GetCategoriesByDomain(ctx context.Context, domain string) ([]ThreatCategory, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		SELECT
			id, threat_domain, category_id, category_name, category_description,
			severity, priority, mitre_tactic_id, mitre_tactic_name, mitre_technique_id,
			is_active, created_at
		FROM unified_threat_taxonomy
		WHERE threat_domain = $1 AND is_active = TRUE
		ORDER BY priority ASC, category_id ASC
	`

	rows, err := r.getDB().QueryContext(ctx, query, domain)
	if err != nil {
		return nil, fmt.Errorf("failed to query categories for domain %s: %w", domain, err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var categories []ThreatCategory
	for rows.Next() {
		var c ThreatCategory
		var description sql.NullString
		var mitreTacticID, mitreTacticName, mitreTechniqueID sql.NullString

		err := rows.Scan(
			&c.ID,
			&c.ThreatDomain,
			&c.CategoryID,
			&c.CategoryName,
			&description,
			&c.Severity,
			&c.Priority,
			&mitreTacticID,
			&mitreTacticName,
			&mitreTechniqueID,
			&c.IsActive,
			&c.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category row: %w", err)
		}

		c.Description = description.String
		c.MitreTacticID = mitreTacticID.String
		c.MitreTacticName = mitreTacticName.String
		c.MitreTechniqueID = mitreTechniqueID.String

		categories = append(categories, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating category rows: %w", err)
	}

	return categories, nil
}

// ============================================================================
// CLASSIFICATION FUNCTIONS
// ============================================================================

// ClassifySuricataAlert classifies a Suricata alert using classtype mapping
func (r *TaxonomyRepository) ClassifySuricataAlert(ctx context.Context, classtype string) (*TaxonomyMapping, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if classtype == "" {
		return nil, fmt.Errorf("classtype is required")
	}

	query := `
		SELECT
			t.threat_domain,
			t.category_id,
			t.category_name,
			COALESCE(m.subcategory_id, ''),
			COALESCE(m.subcategory_name, ''),
			t.severity,
			t.priority,
			COALESCE(t.mitre_tactic_id, ''),
			m.confidence_score
		FROM suricata_taxonomy_mapping m
		JOIN unified_threat_taxonomy t ON m.category_id = t.category_id
		WHERE m.suricata_classtype = $1 AND m.is_active = TRUE AND t.is_active = TRUE
		LIMIT 1
	`

	mapping := &TaxonomyMapping{MappingSource: "suricata"}
	err := r.getDB().QueryRowContext(ctx, query, classtype).Scan(
		&mapping.ThreatDomain,
		&mapping.CategoryID,
		&mapping.CategoryName,
		&mapping.SubcategoryID,
		&mapping.SubcategoryName,
		&mapping.Severity,
		&mapping.Priority,
		&mapping.MitreTacticID,
		&mapping.Confidence,
	)

	if err == sql.ErrNoRows {
		// No mapping found - return default POLICY & REPUTATION classification
		return &TaxonomyMapping{
			ThreatDomain:  "POLICY & REPUTATION",
			CategoryID:    "POLICY-003",
			CategoryName:  "Suspicious Traffic",
			Severity:      "medium",
			Priority:      3,
			MitreTacticID: "",
			Confidence:    0.5,
			MappingSource: "suricata_default",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to classify Suricata alert with classtype %s: %w", classtype, err)
	}

	return mapping, nil
}

// ClassifyCrowdSecDecision classifies a CrowdSec decision using scenario mapping
func (r *TaxonomyRepository) ClassifyCrowdSecDecision(ctx context.Context, scenario string) (*TaxonomyMapping, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if scenario == "" {
		return nil, fmt.Errorf("scenario is required")
	}

	query := `
		SELECT
			t.threat_domain,
			t.category_id,
			t.category_name,
			COALESCE(m.subcategory_id, ''),
			COALESCE(m.subcategory_name, ''),
			t.severity,
			t.priority,
			COALESCE(t.mitre_tactic_id, ''),
			m.confidence_score
		FROM crowdsec_taxonomy_mapping m
		JOIN unified_threat_taxonomy t ON m.category_id = t.category_id
		WHERE m.crowdsec_scenario = $1 AND m.is_active = TRUE AND t.is_active = TRUE
		LIMIT 1
	`

	mapping := &TaxonomyMapping{MappingSource: "crowdsec"}
	err := r.getDB().QueryRowContext(ctx, query, scenario).Scan(
		&mapping.ThreatDomain,
		&mapping.CategoryID,
		&mapping.CategoryName,
		&mapping.SubcategoryID,
		&mapping.SubcategoryName,
		&mapping.Severity,
		&mapping.Priority,
		&mapping.MitreTacticID,
		&mapping.Confidence,
	)

	if err == sql.ErrNoRows {
		// No mapping found - return default classification
		return &TaxonomyMapping{
			ThreatDomain:  "POLICY & REPUTATION",
			CategoryID:    "POLICY-001",
			CategoryName:  "Known Malicious IP",
			Severity:      "high",
			Priority:      2,
			MitreTacticID: "",
			Confidence:    0.7,
			MappingSource: "crowdsec_default",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to classify CrowdSec decision with scenario %s: %w", scenario, err)
	}

	return mapping, nil
}

// ClassifyBlocklistIP classifies an IP based on blocklist provider
func (r *TaxonomyRepository) ClassifyBlocklistIP(ctx context.Context, provider, blocklist string) (*TaxonomyMapping, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if provider == "" {
		return nil, fmt.Errorf("provider is required")
	}

	query := `
		SELECT
			t.threat_domain,
			t.category_id,
			t.category_name,
			t.severity,
			t.priority,
			COALESCE(t.mitre_tactic_id, ''),
			m.confidence_score
		FROM blocklist_taxonomy_mapping m
		JOIN unified_threat_taxonomy t ON m.category_id = t.category_id
		WHERE m.provider_name = $1 AND m.is_active = TRUE AND t.is_active = TRUE
	`

	params := []interface{}{provider}
	if blocklist != "" {
		query += ` AND m.blocklist_name = $2`
		params = append(params, blocklist)
	}
	query += ` LIMIT 1`

	mapping := &TaxonomyMapping{MappingSource: "blocklist"}
	err := r.getDB().QueryRowContext(ctx, query, params...).Scan(
		&mapping.ThreatDomain,
		&mapping.CategoryID,
		&mapping.CategoryName,
		&mapping.Severity,
		&mapping.Priority,
		&mapping.MitreTacticID,
		&mapping.Confidence,
	)

	if err == sql.ErrNoRows {
		// No mapping found - return default POLICY-001
		return &TaxonomyMapping{
			ThreatDomain:  "POLICY & REPUTATION",
			CategoryID:    "POLICY-001",
			CategoryName:  "Known Malicious IP",
			Severity:      "high",
			Priority:      2,
			MitreTacticID: "",
			Confidence:    0.8,
			MappingSource: "blocklist_default",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to classify blocklist IP for provider %s: %w", provider, err)
	}

	return mapping, nil
}

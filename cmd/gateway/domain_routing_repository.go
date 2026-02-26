package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// ============================================================================
// DOMAIN ROUTING REPOSITORY
// ============================================================================
//
// CRUD operations for domain_routing_groups and domain_routing_rules tables.
// Domain routing uses dnsmasq + ipset to route traffic for specific domains
// through designated VPN exit points (streaming service geo-unblocking).
//
// Architecture:
//   Frontend -> Gateway (REST API + DB) -> WebSocket -> Agent (dnsmasq/ipset/iptables)

// DomainRoutingGroup represents a group of domains routed through a VPN exit
type DomainRoutingGroup struct {
	ID                        int                  `json:"id"`
	AgentID                   string               `json:"agent_id"`
	GroupName                 string               `json:"group_name"`
	Description               string               `json:"description"`
	ExitProtocol              string               `json:"exit_protocol"` // wireguard, openvpn, ipsec, default
	ExitID                    int                  `json:"exit_id"`
	Enabled                   bool                 `json:"enabled"`
	TemplateID                *int                 `json:"template_id,omitempty"`
	DnsInterceptEnabled       bool                 `json:"dns_intercept_enabled"`
	AutoResolveEnabled        bool                 `json:"auto_resolve_enabled"`
	ConntrackDiscoveryEnabled bool                 `json:"conntrack_discovery_enabled"`
	CreatedAt                 time.Time            `json:"created_at"`
	UpdatedAt                 time.Time            `json:"updated_at"`
	Rules                     []DomainRoutingRule  `json:"rules,omitempty"`
}

// DomainRoutingRule represents a single domain pattern in a routing group
type DomainRoutingRule struct {
	ID            int       `json:"id"`
	GroupID       int       `json:"group_id"`
	DomainPattern string    `json:"domain_pattern"`
	RuleType      string    `json:"rule_type"` // domain, ip_range (future)
	Enabled       bool      `json:"enabled"`
	CreatedAt     time.Time `json:"created_at"`
}

// DomainRoutingPreset represents a preset streaming service template
type DomainRoutingPreset struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Domains     []string `json:"domains"`
	CIDRs       []string `json:"cidrs,omitempty"` // ASN/CDN CIDR ranges for ipset hash:net
}

// DomainServiceTemplate represents a DB-backed service template with domain pool
type DomainServiceTemplate struct {
	ID          int                          `json:"id"`
	Name        string                       `json:"name"`
	DisplayName string                       `json:"display_name"`
	Description string                       `json:"description"`
	Icon        string                       `json:"icon"`
	Category    string                       `json:"category"`
	IsBuiltin   bool                         `json:"is_builtin"`
	CreatedAt   time.Time                    `json:"created_at"`
	UpdatedAt   time.Time                    `json:"updated_at"`
	Domains     []DomainServiceTemplateDomain `json:"domains,omitempty"`
}

// DomainServiceTemplateDomain represents a single domain in a service template
type DomainServiceTemplateDomain struct {
	ID            int       `json:"id"`
	TemplateID    int       `json:"template_id"`
	DomainPattern string    `json:"domain_pattern"`
	CreatedAt     time.Time `json:"created_at"`
}

// DomainRoutingRepository handles database operations for domain routing
type DomainRoutingRepository struct {
	db *sql.DB
}

// NewDomainRoutingRepository creates a new repository instance
func NewDomainRoutingRepository(db *sql.DB) *DomainRoutingRepository {
	return &DomainRoutingRepository{db: db}
}

// ============================================================================
// GROUP OPERATIONS
// ============================================================================

// ListGroups returns all domain routing groups for an agent
func (r *DomainRoutingRepository) ListGroups(ctx context.Context, agentID string) ([]DomainRoutingGroup, error) {
	query := `
		SELECT id, agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		       dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled,
		       created_at, updated_at
		FROM domain_routing_groups
		WHERE agent_id = $1
		ORDER BY group_name`

	rows, err := r.db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list groups: %w", err)
	}
	defer rows.Close()

	var groups []DomainRoutingGroup
	for rows.Next() {
		var g DomainRoutingGroup
		if err := rows.Scan(&g.ID, &g.AgentID, &g.GroupName, &g.Description,
			&g.ExitProtocol, &g.ExitID, &g.Enabled, &g.TemplateID,
			&g.DnsInterceptEnabled, &g.AutoResolveEnabled, &g.ConntrackDiscoveryEnabled,
			&g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}
		groups = append(groups, g)
	}

	// Load rules for each group
	for i := range groups {
		rules, err := r.ListRules(ctx, groups[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to load rules for group %d: %w", groups[i].ID, err)
		}
		groups[i].Rules = rules
	}

	return groups, nil
}

// GetGroup returns a single domain routing group with its rules
func (r *DomainRoutingRepository) GetGroup(ctx context.Context, id int) (*DomainRoutingGroup, error) {
	query := `
		SELECT id, agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		       dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled,
		       created_at, updated_at
		FROM domain_routing_groups
		WHERE id = $1`

	var g DomainRoutingGroup
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&g.ID, &g.AgentID, &g.GroupName, &g.Description,
		&g.ExitProtocol, &g.ExitID, &g.Enabled, &g.TemplateID,
		&g.DnsInterceptEnabled, &g.AutoResolveEnabled, &g.ConntrackDiscoveryEnabled,
		&g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("not found")
		}
		return nil, fmt.Errorf("failed to get group: %w", err)
	}

	rules, err := r.ListRules(ctx, g.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to load rules: %w", err)
	}
	g.Rules = rules

	return &g, nil
}

// CreateGroup inserts a new domain routing group
func (r *DomainRoutingRepository) CreateGroup(ctx context.Context, group *DomainRoutingGroup) error {
	query := `
		INSERT INTO domain_routing_groups (agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		            dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at`

	return r.db.QueryRowContext(ctx, query,
		group.AgentID, group.GroupName, group.Description,
		group.ExitProtocol, group.ExitID, group.Enabled, group.TemplateID,
		group.DnsInterceptEnabled, group.AutoResolveEnabled, group.ConntrackDiscoveryEnabled,
	).Scan(&group.ID, &group.CreatedAt, &group.UpdatedAt)
}

// UpdateGroup updates a domain routing group
func (r *DomainRoutingRepository) UpdateGroup(ctx context.Context, id int, groupName, description, exitProtocol string, exitID int, enabled bool, dnsInterceptEnabled, autoResolveEnabled, conntrackDiscoveryEnabled bool) error {
	query := `
		UPDATE domain_routing_groups
		SET group_name = $2, description = $3, exit_protocol = $4, exit_id = $5, enabled = $6,
		    dns_intercept_enabled = $7, auto_resolve_enabled = $8, conntrack_discovery_enabled = $9,
		    updated_at = NOW()
		WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id, groupName, description, exitProtocol, exitID, enabled, dnsInterceptEnabled, autoResolveEnabled, conntrackDiscoveryEnabled)
	if err != nil {
		return fmt.Errorf("failed to update group: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

// DeleteGroup removes a domain routing group (cascade deletes rules)
func (r *DomainRoutingRepository) DeleteGroup(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM domain_routing_groups WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete group: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

// ============================================================================
// RULE OPERATIONS
// ============================================================================

// ListRules returns all rules for a group
func (r *DomainRoutingRepository) ListRules(ctx context.Context, groupID int) ([]DomainRoutingRule, error) {
	query := `
		SELECT id, group_id, domain_pattern, rule_type, enabled, created_at
		FROM domain_routing_rules
		WHERE group_id = $1
		ORDER BY domain_pattern`

	rows, err := r.db.QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to list rules: %w", err)
	}
	defer rows.Close()

	var rules []DomainRoutingRule
	for rows.Next() {
		var rule DomainRoutingRule
		if err := rows.Scan(&rule.ID, &rule.GroupID, &rule.DomainPattern,
			&rule.RuleType, &rule.Enabled, &rule.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan rule: %w", err)
		}
		rules = append(rules, rule)
	}

	return rules, nil
}

// AddRule adds a domain pattern to a group
func (r *DomainRoutingRepository) AddRule(ctx context.Context, groupID int, domainPattern, ruleType string) (*DomainRoutingRule, error) {
	if ruleType == "" {
		ruleType = "domain"
	}

	query := `
		INSERT INTO domain_routing_rules (group_id, domain_pattern, rule_type)
		VALUES ($1, $2, $3)
		RETURNING id, group_id, domain_pattern, rule_type, enabled, created_at`

	var rule DomainRoutingRule
	err := r.db.QueryRowContext(ctx, query, groupID, domainPattern, ruleType).Scan(
		&rule.ID, &rule.GroupID, &rule.DomainPattern, &rule.RuleType, &rule.Enabled, &rule.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to add rule: %w", err)
	}
	return &rule, nil
}

// RemoveRule removes a domain rule by ID
func (r *DomainRoutingRepository) RemoveRule(ctx context.Context, ruleID int) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM domain_routing_rules WHERE id = $1", ruleID)
	if err != nil {
		return fmt.Errorf("failed to remove rule: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

// ============================================================================
// PRESET OPERATIONS
// ============================================================================

// GetPresetServiceGroups returns all available streaming service presets
func GetPresetServiceGroups() []DomainRoutingPreset {
	return []DomainRoutingPreset{
		{
			Name:        "netflix",
			DisplayName: "Netflix",
			Description: "Netflix streaming service domains",
			Icon:        "film",
			Domains: []string{
				"netflix.com",
				"nflxvideo.net",
				"nflximg.net",
				"nflxso.net",
				"nflxext.com",
				"fast.com",
				"netflix.net",
			},
			CIDRs: []string{
				// Netflix AS2906 - Open Connect CDN + Netflix infrastructure
				"23.246.0.0/18",
				"37.77.184.0/21",
				"45.57.0.0/17",
				"64.120.128.0/17",
				"66.197.128.0/17",
				"69.53.224.0/19",
				"108.175.32.0/20",
				"185.2.220.0/22",
				"185.9.188.0/22",
				"192.173.64.0/18",
				"198.38.96.0/19",
				"198.45.48.0/20",
				"207.45.72.0/22",
				"208.75.76.0/22",
			},
		},
		{
			Name:        "disney_plus",
			DisplayName: "Disney+",
			Description: "Disney+ streaming service domains and CDN",
			Icon:        "film",
			Domains: []string{
				"disneyplus.com",
				"disney-plus.net",
				"bamgrid.com",
				"dssott.com",
				"disney.api.edge.bamgrid.com",
				"cdn.registerdisney.go.com",
				"disney.my.sentry.io",
				"disneystreaming.com",
			},
			CIDRs: []string{
				// Disney Streaming Services / BAMTech (AS397453)
				"45.138.164.0/22",
				"72.26.192.0/20",
				"137.83.60.0/22",
				"141.193.238.0/24",
				"143.223.240.0/21",
				"159.112.224.0/21",
				"161.38.160.0/20",
				"170.117.168.0/21",
				"199.103.16.0/22",
				"216.120.139.0/24",
			},
		},
		{
			Name:        "amazon_prime",
			DisplayName: "Amazon Prime Video",
			Description: "Amazon Prime Video streaming domains (DNS-based, uses AWS infrastructure)",
			Icon:        "film",
			Domains: []string{
				"primevideo.com",
				"amazonvideo.com",
				"aiv-cdn.net",
				"aiv-delivery.net",
				"atv-ps.amazon.com",
				"fls-na.amazon.com",
				"dmqdd6hw24ucf.cloudfront.net",
				"d25xi40x97liuc.cloudfront.net",
			},
			// No CIDRs: Amazon Prime uses AWS (AS16509) infrastructure shared with
			// millions of other services. IP-based routing would redirect half the internet.
			// DNS-based routing via dnsmasq is the correct approach for this service.
		},
		{
			Name:        "youtube",
			DisplayName: "YouTube",
			Description: "YouTube video streaming domains (DNS-based, shares Google infrastructure)",
			Icon:        "play",
			Domains: []string{
				"youtube.com",
				"googlevideo.com",
				"ytimg.com",
				"youtube-nocookie.com",
				"youtu.be",
				"yt3.ggpht.com",
				"wide-youtube.l.google.com",
			},
			// No CIDRs: YouTube uses Google's AS15169/AS36040 which also hosts Gmail,
			// Google Drive, Search, and GCP. Adding Google CIDRs would route ALL Google
			// traffic through the exit. DNS-based routing via googlevideo.com is precise.
		},
		{
			Name:        "spotify",
			DisplayName: "Spotify",
			Description: "Spotify music streaming domains (DNS-based, uses Akamai/Fastly CDN)",
			Icon:        "musical-note",
			Domains: []string{
				"spotify.com",
				"scdn.co",
				"spotifycdn.com",
				"spotify.map.fastly.net",
				"audio-ak-spotify-com.akamaized.net",
				"audio4-ak-spotify-com.akamaized.net",
			},
			// No CIDRs: Spotify uses third-party CDNs (Akamai, Fastly, Google Cloud)
			// with no dedicated ASN. DNS-based routing is the correct approach.
		},
	}
}

// CreateGroupFromPreset creates a domain routing group from a preset template.
// First tries DB-backed templates, falls back to hardcoded presets for backwards compat.
func (r *DomainRoutingRepository) CreateGroupFromPreset(ctx context.Context, agentID, presetName, exitProtocol string, exitID int) (*DomainRoutingGroup, error) {
	// Try DB-backed template first
	tmpl, err := r.GetTemplateByName(ctx, presetName)
	if err == nil && tmpl != nil {
		return r.CreateGroupFromTemplate(ctx, agentID, tmpl.ID, exitProtocol, exitID)
	}

	// Fallback to hardcoded presets
	var preset *DomainRoutingPreset
	for _, p := range GetPresetServiceGroups() {
		if p.Name == presetName {
			preset = &p
			break
		}
	}
	if preset == nil {
		return nil, fmt.Errorf("unknown preset: %s", presetName)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var group DomainRoutingGroup
	err = tx.QueryRowContext(ctx,
		`INSERT INTO domain_routing_groups (agent_id, group_name, description, exit_protocol, exit_id, enabled)
		 VALUES ($1, $2, $3, $4, $5, true)
		 RETURNING id, agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		           dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled,
		           created_at, updated_at`,
		agentID, preset.DisplayName, preset.Description, exitProtocol, exitID,
	).Scan(&group.ID, &group.AgentID, &group.GroupName, &group.Description,
		&group.ExitProtocol, &group.ExitID, &group.Enabled, &group.TemplateID,
		&group.DnsInterceptEnabled, &group.AutoResolveEnabled, &group.ConntrackDiscoveryEnabled,
		&group.CreatedAt, &group.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create group from preset: %w", err)
	}

	for _, domain := range preset.Domains {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO domain_routing_rules (group_id, domain_pattern, rule_type) VALUES ($1, $2, 'domain')`,
			group.ID, domain)
		if err != nil {
			return nil, fmt.Errorf("failed to add domain rule %s: %w", domain, err)
		}
	}

	// Add CIDR ranges (ASN/CDN IP ranges) as ip_range rules
	for _, cidr := range preset.CIDRs {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO domain_routing_rules (group_id, domain_pattern, rule_type) VALUES ($1, $2, 'ip_range')`,
			group.ID, cidr)
		if err != nil {
			return nil, fmt.Errorf("failed to add CIDR rule %s: %w", cidr, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	group.Rules = make([]DomainRoutingRule, 0, len(preset.Domains))
	rules, err := r.ListRules(ctx, group.ID)
	if err == nil {
		group.Rules = rules
	}

	return &group, nil
}

// CreateGroupFromTemplate creates a domain routing group from a DB-backed template
func (r *DomainRoutingRepository) CreateGroupFromTemplate(ctx context.Context, agentID string, templateID int, exitProtocol string, exitID int) (*DomainRoutingGroup, error) {
	tmpl, err := r.GetTemplate(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var group DomainRoutingGroup
	err = tx.QueryRowContext(ctx,
		`INSERT INTO domain_routing_groups (agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id)
		 VALUES ($1, $2, $3, $4, $5, true, $6)
		 RETURNING id, agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		           dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled,
		           created_at, updated_at`,
		agentID, tmpl.DisplayName, tmpl.Description, exitProtocol, exitID, templateID,
	).Scan(&group.ID, &group.AgentID, &group.GroupName, &group.Description,
		&group.ExitProtocol, &group.ExitID, &group.Enabled, &group.TemplateID,
		&group.DnsInterceptEnabled, &group.AutoResolveEnabled, &group.ConntrackDiscoveryEnabled,
		&group.CreatedAt, &group.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create group from template: %w", err)
	}

	for _, d := range tmpl.Domains {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO domain_routing_rules (group_id, domain_pattern, rule_type) VALUES ($1, $2, 'domain')`,
			group.ID, d.DomainPattern)
		if err != nil {
			return nil, fmt.Errorf("failed to add domain rule %s: %w", d.DomainPattern, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	group.Rules = make([]DomainRoutingRule, 0, len(tmpl.Domains))
	rules, err := r.ListRules(ctx, group.ID)
	if err == nil {
		group.Rules = rules
	}

	return &group, nil
}

// ListAllGroups returns all domain routing groups across all agents (admin view)
func (r *DomainRoutingRepository) ListAllGroups(ctx context.Context) ([]DomainRoutingGroup, error) {
	query := `
		SELECT id, agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		       dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled,
		       created_at, updated_at
		FROM domain_routing_groups
		ORDER BY agent_id, group_name`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list all groups: %w", err)
	}
	defer rows.Close()

	var groups []DomainRoutingGroup
	for rows.Next() {
		var g DomainRoutingGroup
		if err := rows.Scan(&g.ID, &g.AgentID, &g.GroupName, &g.Description,
			&g.ExitProtocol, &g.ExitID, &g.Enabled, &g.TemplateID,
			&g.DnsInterceptEnabled, &g.AutoResolveEnabled, &g.ConntrackDiscoveryEnabled,
			&g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}
		groups = append(groups, g)
	}

	for i := range groups {
		rules, err := r.ListRules(ctx, groups[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to load rules for group %d: %w", groups[i].ID, err)
		}
		groups[i].Rules = rules
	}

	return groups, nil
}

// GetEnabledGroupsForAgent returns only enabled groups with their enabled rules for sync
func (r *DomainRoutingRepository) GetEnabledGroupsForAgent(ctx context.Context, agentID string) ([]DomainRoutingGroup, error) {
	query := `
		SELECT id, agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		       dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled,
		       created_at, updated_at
		FROM domain_routing_groups
		WHERE agent_id = $1 AND enabled = true
		ORDER BY id`

	rows, err := r.db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list enabled groups: %w", err)
	}
	defer rows.Close()

	var groups []DomainRoutingGroup
	for rows.Next() {
		var g DomainRoutingGroup
		if err := rows.Scan(&g.ID, &g.AgentID, &g.GroupName, &g.Description,
			&g.ExitProtocol, &g.ExitID, &g.Enabled, &g.TemplateID,
			&g.DnsInterceptEnabled, &g.AutoResolveEnabled, &g.ConntrackDiscoveryEnabled,
			&g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}
		groups = append(groups, g)
	}

	// Load only enabled rules
	for i := range groups {
		ruleQuery := `
			SELECT id, group_id, domain_pattern, rule_type, enabled, created_at
			FROM domain_routing_rules
			WHERE group_id = $1 AND enabled = true
			ORDER BY domain_pattern`
		ruleRows, err := r.db.QueryContext(ctx, ruleQuery, groups[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to load enabled rules: %w", err)
		}
		var rules []DomainRoutingRule
		for ruleRows.Next() {
			var rule DomainRoutingRule
			if err := ruleRows.Scan(&rule.ID, &rule.GroupID, &rule.DomainPattern,
				&rule.RuleType, &rule.Enabled, &rule.CreatedAt); err != nil {
				ruleRows.Close()
				return nil, fmt.Errorf("failed to scan rule: %w", err)
			}
			rules = append(rules, rule)
		}
		ruleRows.Close()
		groups[i].Rules = rules
	}

	return groups, nil
}

// ============================================================================
// TEMPLATE OPERATIONS (DB-backed service templates)
// ============================================================================

// ListTemplates returns all service templates with their domains
func (r *DomainRoutingRepository) ListTemplates(ctx context.Context) ([]DomainServiceTemplate, error) {
	query := `
		SELECT id, name, display_name, description, icon, category, is_builtin, created_at, updated_at
		FROM domain_service_templates
		ORDER BY is_builtin DESC, display_name`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	var templates []DomainServiceTemplate
	for rows.Next() {
		var t DomainServiceTemplate
		if err := rows.Scan(&t.ID, &t.Name, &t.DisplayName, &t.Description,
			&t.Icon, &t.Category, &t.IsBuiltin, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}
		templates = append(templates, t)
	}

	for i := range templates {
		domains, err := r.ListTemplateDomains(ctx, templates[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to load domains for template %d: %w", templates[i].ID, err)
		}
		templates[i].Domains = domains
	}

	return templates, nil
}

// GetTemplate returns a single template with domains
func (r *DomainRoutingRepository) GetTemplate(ctx context.Context, id int) (*DomainServiceTemplate, error) {
	query := `
		SELECT id, name, display_name, description, icon, category, is_builtin, created_at, updated_at
		FROM domain_service_templates
		WHERE id = $1`

	var t DomainServiceTemplate
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&t.ID, &t.Name, &t.DisplayName, &t.Description,
		&t.Icon, &t.Category, &t.IsBuiltin, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("not found")
		}
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	domains, err := r.ListTemplateDomains(ctx, t.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to load domains: %w", err)
	}
	t.Domains = domains

	return &t, nil
}

// GetTemplateByName returns a template by its unique name
func (r *DomainRoutingRepository) GetTemplateByName(ctx context.Context, name string) (*DomainServiceTemplate, error) {
	query := `
		SELECT id, name, display_name, description, icon, category, is_builtin, created_at, updated_at
		FROM domain_service_templates
		WHERE name = $1`

	var t DomainServiceTemplate
	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&t.ID, &t.Name, &t.DisplayName, &t.Description,
		&t.Icon, &t.Category, &t.IsBuiltin, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("not found")
		}
		return nil, fmt.Errorf("failed to get template by name: %w", err)
	}

	domains, err := r.ListTemplateDomains(ctx, t.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to load domains: %w", err)
	}
	t.Domains = domains

	return &t, nil
}

// CreateTemplate creates a new custom service template
func (r *DomainRoutingRepository) CreateTemplate(ctx context.Context, tmpl *DomainServiceTemplate) error {
	query := `
		INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
		VALUES ($1, $2, $3, $4, $5, false)
		RETURNING id, created_at, updated_at`

	return r.db.QueryRowContext(ctx, query,
		tmpl.Name, tmpl.DisplayName, tmpl.Description, tmpl.Icon, tmpl.Category,
	).Scan(&tmpl.ID, &tmpl.CreatedAt, &tmpl.UpdatedAt)
}

// UpdateTemplate updates template metadata
func (r *DomainRoutingRepository) UpdateTemplate(ctx context.Context, id int, displayName, description, icon, category string) error {
	query := `
		UPDATE domain_service_templates
		SET display_name = $2, description = $3, icon = $4, category = $5, updated_at = NOW()
		WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id, displayName, description, icon, category)
	if err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

// DeleteTemplate removes a non-builtin template
func (r *DomainRoutingRepository) DeleteTemplate(ctx context.Context, id int) error {
	var isBuiltin bool
	err := r.db.QueryRowContext(ctx, "SELECT is_builtin FROM domain_service_templates WHERE id = $1", id).Scan(&isBuiltin)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("not found")
		}
		return fmt.Errorf("failed to check template: %w", err)
	}
	if isBuiltin {
		return fmt.Errorf("cannot delete built-in template")
	}

	result, err := r.db.ExecContext(ctx, "DELETE FROM domain_service_templates WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

// ListTemplateDomains returns all domain patterns for a template
func (r *DomainRoutingRepository) ListTemplateDomains(ctx context.Context, templateID int) ([]DomainServiceTemplateDomain, error) {
	query := `
		SELECT id, template_id, domain_pattern, created_at
		FROM domain_service_template_domains
		WHERE template_id = $1
		ORDER BY domain_pattern`

	rows, err := r.db.QueryContext(ctx, query, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to list template domains: %w", err)
	}
	defer rows.Close()

	var domains []DomainServiceTemplateDomain
	for rows.Next() {
		var d DomainServiceTemplateDomain
		if err := rows.Scan(&d.ID, &d.TemplateID, &d.DomainPattern, &d.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan template domain: %w", err)
		}
		domains = append(domains, d)
	}

	return domains, nil
}

// AddTemplateDomain adds a domain to a template
func (r *DomainRoutingRepository) AddTemplateDomain(ctx context.Context, templateID int, domainPattern string) (*DomainServiceTemplateDomain, error) {
	query := `
		INSERT INTO domain_service_template_domains (template_id, domain_pattern)
		VALUES ($1, $2)
		RETURNING id, template_id, domain_pattern, created_at`

	var d DomainServiceTemplateDomain
	err := r.db.QueryRowContext(ctx, query, templateID, domainPattern).Scan(
		&d.ID, &d.TemplateID, &d.DomainPattern, &d.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to add template domain: %w", err)
	}
	return &d, nil
}

// RemoveTemplateDomain removes a domain from a template by domain record ID
func (r *DomainRoutingRepository) RemoveTemplateDomain(ctx context.Context, domainID int) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM domain_service_template_domains WHERE id = $1", domainID)
	if err != nil {
		return fmt.Errorf("failed to remove template domain: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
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
	ID                        int    `json:"id"`
	AgentID                   string `json:"agent_id"`
	GroupName                 string `json:"group_name"`
	Description               string `json:"description"`
	ExitProtocol              string `json:"exit_protocol"` // wireguard, openvpn, ipsec, default
	ExitID                    int    `json:"exit_id"`
	Enabled                   bool   `json:"enabled"`
	TemplateID                *int   `json:"template_id,omitempty"`
	DnsInterceptEnabled       bool   `json:"dns_intercept_enabled"`
	AutoResolveEnabled        bool   `json:"auto_resolve_enabled"`
	ConntrackDiscoveryEnabled bool   `json:"conntrack_discovery_enabled"`
	// SourceGroupID, when non-nil, marks this group as a synced copy of another
	// group; the learned-rules sync worker merges the source's learned_ips into
	// this group on its interval. LearnedIPsSyncedAt records the last merge.
	SourceGroupID      *int                `json:"source_group_id,omitempty"`
	LearnedIPsSyncedAt *time.Time          `json:"learned_ips_synced_at,omitempty"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
	Rules              []DomainRoutingRule `json:"rules,omitempty"`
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
	ID          int                           `json:"id"`
	Name        string                        `json:"name"`
	DisplayName string                        `json:"display_name"`
	Description string                        `json:"description"`
	Icon        string                        `json:"icon"`
	Category    string                        `json:"category"`
	IsBuiltin   bool                          `json:"is_builtin"`
	CreatedAt   time.Time                     `json:"created_at"`
	UpdatedAt   time.Time                     `json:"updated_at"`
	Domains     []DomainServiceTemplateDomain `json:"domains,omitempty"`
}

// DomainServiceTemplateDomain represents a single domain or IP range in a service template
type DomainServiceTemplateDomain struct {
	ID            int       `json:"id"`
	TemplateID    int       `json:"template_id"`
	DomainPattern string    `json:"domain_pattern"`
	EntryType     string    `json:"entry_type"` // "domain" or "ip_range"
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
		       source_group_id, learned_ips_synced_at,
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
			&g.SourceGroupID, &g.LearnedIPsSyncedAt,
			&g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list groups: %w", err)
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
		       source_group_id, learned_ips_synced_at,
		       created_at, updated_at
		FROM domain_routing_groups
		WHERE id = $1`

	var g DomainRoutingGroup
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&g.ID, &g.AgentID, &g.GroupName, &g.Description,
		&g.ExitProtocol, &g.ExitID, &g.Enabled, &g.TemplateID,
		&g.DnsInterceptEnabled, &g.AutoResolveEnabled, &g.ConntrackDiscoveryEnabled,
		&g.SourceGroupID, &g.LearnedIPsSyncedAt,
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

// ExitScope says which exits an id stands for.
type ExitScope string

const (
	WireGuardExit      ExitScope = `exit_protocol = 'wireguard' AND exit_id = $1`
	WireGuardInterface ExitScope = `exit_protocol = 'wireguard' AND exit_id IN (SELECT id FROM wireguard_peers WHERE interface_id = $1)`
	OpenVPNExit        ExitScope = `exit_protocol = 'openvpn' AND exit_id = $1`
	OpenVPNProvider    ExitScope = `exit_protocol = 'openvpn' AND exit_id IN (SELECT id FROM openvpn_overlay_exits WHERE provider_id = $1)`
)

// GroupNamesUsingExits returns the names of the groups that lead to the given exits.
func (r *DomainRoutingRepository) GroupNamesUsingExits(ctx context.Context, scope ExitScope, id int) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT group_name FROM domain_routing_groups WHERE `+string(scope)+` ORDER BY group_name`, id) // #nosec G202 -- scope is one of the constants above
	if err != nil {
		return nil, fmt.Errorf("failed to look up the rules of an exit: %w", err)
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("failed to read the rules of an exit: %w", err)
		}
		names = append(names, name)
	}
	return names, rows.Err()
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list rules: %w", err)
	}

	return rules, nil
}

// ErrDomainRuleExists is returned when a rule already has the domain or network.
var ErrDomainRuleExists = errors.New("already in this rule")

// DomainRulesKey stands for the domains of a rule. The site sends it back with
// the addresses it learned, which tells what domains they belong to.
func DomainRulesKey(rules []DomainRoutingRule) string {
	domains := []string{}
	for _, rule := range rules {
		if rule.Enabled && rule.RuleType != "ip_range" {
			domains = append(domains, rule.DomainPattern)
		}
	}
	sort.Strings(domains)
	sum := sha256.Sum256([]byte(strings.Join(domains, "\n")))
	return hex.EncodeToString(sum[:8])
}

// AddRule adds a domain pattern to a group
func (r *DomainRoutingRepository) AddRule(ctx context.Context, groupID int, domainPattern, ruleType string) (*DomainRoutingRule, error) {
	if ruleType == "" {
		ruleType = "domain"
	}

	query := `
		INSERT INTO domain_routing_rules (group_id, domain_pattern, rule_type)
		SELECT $1::integer, $2::text, $3::text
		WHERE NOT EXISTS (
			SELECT 1 FROM domain_routing_rules WHERE group_id = $1 AND domain_pattern = $2
		)
		RETURNING id, group_id, domain_pattern, rule_type, enabled, created_at`

	var rule DomainRoutingRule
	err := r.db.QueryRowContext(ctx, query, groupID, domainPattern, ruleType).Scan(
		&rule.ID, &rule.GroupID, &rule.DomainPattern, &rule.RuleType, &rule.Enabled, &rule.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDomainRuleExists
	}
	if err != nil {
		return nil, fmt.Errorf("failed to add rule: %w", err)
	}
	return &rule, nil
}

// RemoveRule removes a domain rule by ID, along with any double of it: older
// data has some, and one left over would keep the domain routed. The learned
// addresses are not kept per domain, so all of them go; the site finds those of
// the remaining domains again.
func (r *DomainRoutingRepository) RemoveRule(ctx context.Context, ruleID int) error {
	result, err := r.db.ExecContext(ctx, `
		WITH target AS (
			SELECT group_id, domain_pattern, rule_type FROM domain_routing_rules WHERE id = $1
		), gone AS (
			DELETE FROM domain_routing_rules r USING target t
			WHERE r.group_id = t.group_id AND r.domain_pattern = t.domain_pattern
		), forgotten AS (
			DELETE FROM domain_routing_learned_ips l USING target t
			WHERE l.group_id = t.group_id AND t.rule_type <> 'ip_range'
		)
		UPDATE domain_routing_groups g
		SET updated_at = NOW()
		FROM target t
		WHERE g.id = t.group_id`, ruleID)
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
		// ====================================================================
		// Enterprise / Productivity
		// ====================================================================
		{
			Name:        "microsoft_365",
			DisplayName: "Microsoft 365 / Azure",
			Description: "Microsoft Office 365, Teams, SharePoint, OneDrive, Azure AD and Azure cloud services",
			Icon:        "globe",
			Domains: []string{
				"office.com",
				"office365.com",
				"office.net",
				"microsoft.com",
				"microsoftonline.com",
				"microsoft365.com",
				"sharepoint.com",
				"onedrive.com",
				"onedrive.live.com",
				"teams.microsoft.com",
				"outlook.office.com",
				"outlook.office365.com",
				"outlook.live.com",
				"login.microsoftonline.com",
				"login.live.com",
				"graph.microsoft.com",
				"azure.com",
				"azure.net",
				"azureedge.net",
				"msftauth.net",
				"msauth.net",
				"msftidentity.com",
				"aadcdn.msftauth.net",
				"windows.net",
				"onenote.com",
				"sway.com",
				"live.com",
				"skype.com",
				"lync.com",
			},
			CIDRs: []string{
				// Microsoft 365 dedicated ranges (from endpoints.office.com)
				// Exchange Online (Optimize)
				"13.107.6.152/31",
				"13.107.18.10/31",
				"13.107.128.0/22",
				"23.103.160.0/20",
				"40.96.0.0/13",
				"40.104.0.0/15",
				"52.96.0.0/14",
				"131.253.33.215/32",
				"132.245.0.0/16",
				"150.171.32.0/22",
				// Exchange Online Protection / Mail Flow
				"40.92.0.0/15",
				"40.107.0.0/16",
				"52.100.0.0/14",
				"104.47.0.0/17",
				// SharePoint Online + OneDrive (Optimize)
				"13.107.136.0/22",
				"40.108.128.0/17",
				"52.104.0.0/14",
				"104.146.128.0/17",
				"150.171.40.0/22",
				// Microsoft Teams Media (Optimize)
				"52.112.0.0/14",
				"52.122.0.0/15",
				// Office Online + Azure AD + Microsoft Graph
				"52.108.0.0/14",
				"20.20.32.0/19",
				"20.190.128.0/18",
				"20.231.128.0/19",
				"40.126.0.0/18",
				"13.107.6.192/32",
				"13.107.9.192/32",
			},
		},
		{
			Name:        "google_workspace",
			DisplayName: "Google Workspace",
			Description: "Gmail, Google Drive, Meet, Calendar, Docs and other Google Workspace productivity services",
			Icon:        "globe",
			Domains: []string{
				"google.com",
				"googleapis.com",
				"gmail.com",
				"googlemail.com",
				"google-analytics.com",
				"googleusercontent.com",
				"googledrive.com",
				"drive.google.com",
				"docs.google.com",
				"sheets.google.com",
				"slides.google.com",
				"meet.google.com",
				"calendar.google.com",
				"chat.google.com",
				"mail.google.com",
				"accounts.google.com",
				"gstatic.com",
				"ggpht.com",
				"googletagmanager.com",
				"google.co",
				"appspot.com",
				"firebaseio.com",
			},
			// No CIDRs: Google AS15169 hosts all Google services - routing by IP
			// would capture Search, YouTube, GCP and everything else.
		},
		{
			Name:        "slack",
			DisplayName: "Slack",
			Description: "Slack enterprise messaging, file sharing and collaboration platform",
			Icon:        "globe",
			Domains: []string{
				"slack.com",
				"slack-edge.com",
				"slack-msgs.com",
				"slack-files.com",
				"slack-imgs.com",
				"slack-redir.net",
				"slack-core.com",
				"slackb.com",
				"api.slack.com",
				"wss-primary.slack.com",
				"wss-backup.slack.com",
				"edgeapi.slack.com",
				"files.slack.com",
			},
			// No CIDRs: Slack uses AWS/Cloudflare shared infrastructure.
		},
		{
			Name:        "zoom",
			DisplayName: "Zoom",
			Description: "Zoom video conferencing, webinars and phone services",
			Icon:        "globe",
			Domains: []string{
				"zoom.us",
				"zoom.com",
				"zoomgov.com",
				"cloudflare.com",
				"zoomcdn.com",
				"zoomapps.com",
				"zoommtg.com",
				"zoomvideo.com",
				"zoom-client.com",
				"zoomcrc.com",
			},
			CIDRs: []string{
				// Zoom official ranges from assets.zoom.us/docs/ipranges/Zoom.txt
				// AWS-hosted but Zoom-listed
				"3.7.35.0/25",
				"3.235.82.0/23",
				"3.235.96.0/23",
				"4.34.125.128/25",
				"4.35.64.128/25",
				"52.61.100.128/25",
				// Zoom-dedicated infrastructure (AS30103)
				"8.5.128.0/23",
				"50.239.202.0/23",
				"50.239.204.0/24",
				"64.125.62.0/24",
				"64.211.144.0/24",
				"64.224.32.0/19",
				"65.39.152.0/24",
				"69.174.57.0/24",
				"69.174.108.0/22",
				"101.36.167.0/24",
				"103.122.166.0/23",
				"111.33.115.0/25",
				"111.33.181.0/25",
				"115.110.154.192/26",
				"115.114.56.192/26",
				"120.29.148.0/24",
				"147.124.96.0/19",
				"149.137.0.0/17",
				"160.1.56.128/25",
				"161.199.136.0/22",
				"162.12.232.0/22",
				"162.255.36.0/22",
				"165.254.88.0/23",
				"170.114.0.0/16",
				"173.231.80.0/20",
				"192.204.12.0/22",
				"198.251.128.0/17",
				"202.177.207.128/27",
				"204.80.104.0/21",
				"204.141.28.0/22",
				"207.226.132.0/24",
				"209.9.211.0/24",
				"209.9.215.0/24",
				"213.19.144.0/24",
				"213.19.153.0/24",
				"213.244.140.0/24",
			},
		},
		// ====================================================================
		// Cloud Provider
		// ====================================================================
		{
			Name:        "aws",
			DisplayName: "Amazon Web Services",
			Description: "AWS Management Console, S3, EC2 and core AWS cloud service endpoints",
			Icon:        "globe",
			Domains: []string{
				"aws.amazon.com",
				"console.aws.amazon.com",
				"amazonaws.com",
				"elasticbeanstalk.com",
				"awsstatic.com",
				"s3.amazonaws.com",
				"cloudfront.net",
				"awsapps.com",
				"awsglobalaccelerator.com",
				"elasticloadbalancing.com",
				"amazonses.com",
				"awscloud.com",
			},
			// No CIDRs: AWS AS16509 is enormous and shared with millions of services.
		},
		{
			Name:        "cloudflare",
			DisplayName: "Cloudflare",
			Description: "Cloudflare CDN, DNS, security and zero-trust network services",
			Icon:        "globe",
			Domains: []string{
				"cloudflare.com",
				"cloudflare-dns.com",
				"cloudflareinsights.com",
				"cloudflarestream.com",
				"cloudflareresolve.com",
				"one.one.one.one",
				"warp.plus",
				"every1dns.net",
				"workers.dev",
				"pages.dev",
				"r2.cloudflarestorage.com",
			},
			CIDRs: []string{
				// Cloudflare AS13335 core anycast ranges
				"1.0.0.0/24",
				"1.1.1.0/24",
				"103.21.244.0/22",
				"103.22.200.0/22",
				"103.31.4.0/22",
				"104.16.0.0/13",
				"104.24.0.0/14",
				"108.162.192.0/18",
				"131.0.72.0/22",
				"141.101.64.0/18",
				"162.158.0.0/15",
				"172.64.0.0/13",
				"173.245.48.0/20",
				"188.114.96.0/20",
				"190.93.240.0/20",
				"197.234.240.0/22",
				"198.41.128.0/17",
			},
		},
		// ====================================================================
		// Social Media / Communication
		// ====================================================================
		{
			Name:        "meta",
			DisplayName: "Meta (Facebook / Instagram / WhatsApp)",
			Description: "Facebook, Instagram, WhatsApp, Messenger and Meta platform services",
			Icon:        "globe",
			Domains: []string{
				"facebook.com",
				"facebook.net",
				"fbcdn.net",
				"fb.com",
				"fb.me",
				"fbsbx.com",
				"facebookcorewwwi.onion",
				"instagram.com",
				"cdninstagram.com",
				"whatsapp.com",
				"whatsapp.net",
				"wa.me",
				"messenger.com",
				"meta.com",
				"threads.net",
				"oculus.com",
				"oculuscdn.com",
				"accountkit.com",
				"facebookblueprint.com",
			},
			CIDRs: []string{
				// Meta AS32934 core ranges
				"31.13.24.0/21",
				"31.13.64.0/18",
				"45.64.40.0/22",
				"66.220.144.0/20",
				"69.63.176.0/20",
				"69.171.224.0/19",
				"74.119.76.0/22",
				"102.132.96.0/20",
				"103.4.96.0/22",
				"129.134.0.0/17",
				"147.75.208.0/20",
				"157.240.0.0/17",
				"163.70.128.0/17",
				"179.60.192.0/22",
				"185.60.216.0/22",
				"185.89.218.0/23",
				"204.15.20.0/22",
			},
		},
		{
			Name:        "tiktok",
			DisplayName: "TikTok",
			Description: "TikTok short video platform and ByteDance content delivery",
			Icon:        "globe",
			Domains: []string{
				"tiktok.com",
				"tiktokv.com",
				"tiktokcdn.com",
				"tiktokcdn-us.com",
				"musical.ly",
				"muscdn.com",
				"byteoversea.com",
				"bytecdn.cn",
				"byteimg.com",
				"ibytedtos.com",
				"ibyteimg.com",
				"pstatp.com",
				"tiktokd.org",
				"sgsnssdk.com",
				"lf16-tiktok-common.ibytedtos.com",
			},
			// No CIDRs: TikTok uses third-party CDNs (Akamai, Fastly, Cloudflare).
		},
		{
			Name:        "twitter_x",
			DisplayName: "Twitter / X",
			Description: "Twitter/X social media platform, API and media delivery",
			Icon:        "globe",
			Domains: []string{
				"twitter.com",
				"x.com",
				"t.co",
				"twimg.com",
				"twitpic.com",
				"twittercommunity.com",
				"twitterinc.com",
				"twitteroauth.com",
				"twitterstat.us",
				"abs.twimg.com",
				"pbs.twimg.com",
				"video.twimg.com",
				"api.twitter.com",
				"api.x.com",
				"periscope.tv",
				"pscp.tv",
			},
			CIDRs: []string{
				// Twitter/X AS13414 core ranges
				"69.195.160.0/19",
				"104.244.40.0/21",
				"185.45.5.0/24",
				"192.133.77.0/24",
				"199.16.156.0/22",
				"199.59.148.0/22",
				"199.96.56.0/21",
			},
		},
		// ====================================================================
		// Gaming
		// ====================================================================
		{
			Name:        "steam",
			DisplayName: "Steam / Valve",
			Description: "Steam game platform, store, community, downloads and multiplayer",
			Icon:        "globe",
			Domains: []string{
				"steampowered.com",
				"steamcommunity.com",
				"steamstatic.com",
				"steamgames.com",
				"steamusercontent.com",
				"steamcontent.com",
				"steamcdn-a.akamaihd.net",
				"steam-chat.com",
				"valvesoftware.com",
				"store.steampowered.com",
				"api.steampowered.com",
				"cdn.akamai.steamstatic.com",
				"media.steampowered.com",
				"client-download.steampowered.com",
			},
			CIDRs: []string{
				// Valve AS32590 dedicated game server and content ranges
				"103.10.124.0/23",
				"103.28.54.0/23",
				"146.66.152.0/21",
				"155.133.224.0/19",
				"162.254.192.0/21",
				"185.25.180.0/22",
				"190.217.32.0/22",
				"192.69.96.0/22",
				"205.196.6.0/24",
				"208.64.200.0/22",
				"208.78.164.0/22",
			},
		},
		{
			Name:        "playstation",
			DisplayName: "PlayStation Network",
			Description: "PlayStation Network, PS Store, remote play and Sony game services",
			Icon:        "globe",
			Domains: []string{
				"playstation.com",
				"playstation.net",
				"sonyentertainmentnetwork.com",
				"sony.com",
				"sony.net",
				"scea.com",
				"psn.net",
				"psnprofiles.com",
				"pushsquare.com",
				"prodg.com",
				"mgcm.sonyentertainmentnetwork.com",
				"store.playstation.com",
				"transact.playstation.com",
			},
			// No CIDRs: Previous blocks were incorrectly attributed to Sony.
			// 35.158/52.29/54.93 are shared AWS Frankfurt (AS16509).
			// 103.1.168.0 belongs to Hebei Broadcasting (AS63590).
			// 110.173.48.0 belongs to Netsec Ltd Hong Kong (AS45753).
			// PSN traffic is best captured by DNS-based routing.
			// Actual Sony AS33353/AS25562 blocks could be added but PSN
			// heavily uses Akamai CDN, making IP-based routing unreliable.
		},
		{
			Name:        "xbox_live",
			DisplayName: "Xbox Live",
			Description: "Xbox Live, Game Pass, Xbox Cloud Gaming and Microsoft gaming services",
			Icon:        "globe",
			Domains: []string{
				"xbox.com",
				"xboxlive.com",
				"xbox.org",
				"xboxab.com",
				"xboxservices.com",
				"xbl.io",
				"gamepass.com",
				"gssv-play-prod.xboxlive.com",
				"xhome.xboxlive.com",
				"xcloud.xboxlive.com",
				"assets.xboxlive.com",
				"xnotify.xboxlive.com",
				"images-eds.xboxlive.com",
				"rta.xboxlive.com",
				"peoplehub.xboxlive.com",
				"xsts.auth.xboxlive.com",
			},
			// No CIDRs: Xbox shares Microsoft AS8075 (covered by microsoft_365 template).
			// DNS-based routing is preferred for game-specific traffic.
		},
		// ====================================================================
		// Streaming (additional)
		// ====================================================================
		{
			Name:        "apple_tv",
			DisplayName: "Apple TV+",
			Description: "Apple TV+ streaming, iTunes and Apple media services",
			Icon:        "globe",
			Domains: []string{
				"tv.apple.com",
				"trailers.apple.com",
				"itunesconnect.apple.com",
				"itunes.apple.com",
				"apple.com",
				"mzstatic.com",
				"apple-cloudkit.com",
				"aaplimg.com",
				"apple-dns.net",
				"cdn-apple.com",
				"hls.itunes.apple.com",
				"play.itunes.apple.com",
				"play-edge.itunes.apple.com",
				"hls-svod.itunes.apple.com",
			},
			CIDRs: []string{
				// Apple AS714 + AS6185 - entire /8 is 100% Apple-owned (ARIN direct allocation since 1990)
				// Safe: no non-Apple IPs exist in this block. Broad but correct.
				// Note: Apple TV+ also uses Akamai/AWS CDNs outside 17.0.0.0/8,
				// so domain-based routing via dnsmasq handles those paths.
				"17.0.0.0/8",
			},
		},
		{
			Name:        "twitch",
			DisplayName: "Twitch",
			Description: "Twitch live streaming, VODs and gaming community platform",
			Icon:        "play",
			Domains: []string{
				"twitch.tv",
				"twitchcdn.net",
				"twitchsvc.net",
				"ttvnw.net",
				"jtvnw.net",
				"ext-twitch.tv",
				"live-video.net",
				"abs.hls.ttvnw.net",
				"vod-secure.twitch.tv",
				"static-cdn.jtvnw.net",
				"usher.ttvnw.net",
				"irc-ws.chat.twitch.tv",
				"pubsub-edge.twitch.tv",
				"api.twitch.tv",
				"gql.twitch.tv",
			},
			// No CIDRs: Twitch uses Amazon CloudFront / AWS infrastructure.
		},
		{
			Name:        "dazn",
			DisplayName: "DAZN",
			Description: "DAZN live and on-demand sports streaming service",
			Icon:        "film",
			Domains: []string{
				"dazn.com",
				"dazn-api.com",
				"daznservices.com",
				"indazn.com",
				"indaznlab.com",
				"dcblivedazn.akamaized.net",
				"dznchls.akamaized.net",
				"d151l6v8er5bdq.cloudfront.net",
				"dazn-msl-lowlatency.akamaized.net",
				"startott.com",
				"ottapp.com",
				"perfrumern.com",
				"sentry.io",
			},
			// No CIDRs: DAZN uses Akamai/AWS CDN infrastructure.
		},
		{
			Name:        "lufthansa_group",
			DisplayName: "Lufthansa Group",
			Description: "Lufthansa, Austrian, Swiss, Brussels Airlines, Eurowings and Miles & More airline services",
			Icon:        "globe",
			Domains: []string{
				"lufthansa.com",
				"lufthansa.de",
				"lufthansa-group.com",
				"lh.com",
				"miles-and-more.com",
				"austrian.com",
				"swiss.com",
				"brusselsairlines.com",
				"eurowings.com",
				"eurowings.de",
				"discover-airlines.com",
			},
			CIDRs: []string{
				"20.101.251.232/32",  // Azure backend (shared by Lufthansa, Miles&More, Brussels, Eurowings)
				"194.107.150.145/32", // Austrian Airlines direct
				"146.216.3.74/32",    // Swiss direct
			},
		},
	}
}

// NewGroupOptions are the fields of a rule made from a template that need not
// come from the template. An empty or nil one does.
type NewGroupOptions struct {
	GroupName                 string
	Description               *string
	DnsInterceptEnabled       *bool
	AutoResolveEnabled        *bool
	ConntrackDiscoveryEnabled *bool
}

// apply returns name and description, falling back to those of the template,
// and the switches with the defaults of a new rule.
func (o NewGroupOptions) apply(name, description string) (string, string, bool, bool, bool) {
	if o.GroupName != "" {
		name = o.GroupName
	}
	if o.Description != nil {
		description = *o.Description
	}
	or := func(v *bool, otherwise bool) bool {
		if v != nil {
			return *v
		}
		return otherwise
	}
	return name, description, or(o.DnsInterceptEnabled, true), or(o.AutoResolveEnabled, true), or(o.ConntrackDiscoveryEnabled, false)
}

// CreateGroupFromPreset creates a domain routing group from a preset template.
// First tries DB-backed templates, falls back to hardcoded presets for backwards compat.
func (r *DomainRoutingRepository) CreateGroupFromPreset(ctx context.Context, agentID, presetName, exitProtocol string, exitID int, opts NewGroupOptions) (*DomainRoutingGroup, error) {
	// Try DB-backed template first
	tmpl, err := r.GetTemplateByName(ctx, presetName)
	if err == nil && tmpl != nil {
		return r.CreateGroupFromTemplate(ctx, agentID, tmpl.ID, exitProtocol, exitID, opts)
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
	name, description, dnsIntercept, autoResolve, conntrack := opts.apply(preset.DisplayName, preset.Description)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var group DomainRoutingGroup
	err = tx.QueryRowContext(ctx,
		`INSERT INTO domain_routing_groups (agent_id, group_name, description, exit_protocol, exit_id, enabled,
		            dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled)
		 VALUES ($1, $2, $3, $4, $5, true, $6, $7, $8)
		 RETURNING id, agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		           dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled,
		           created_at, updated_at`,
		agentID, name, description, exitProtocol, exitID, dnsIntercept, autoResolve, conntrack,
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
func (r *DomainRoutingRepository) CreateGroupFromTemplate(ctx context.Context, agentID string, templateID int, exitProtocol string, exitID int, opts NewGroupOptions) (*DomainRoutingGroup, error) {
	tmpl, err := r.GetTemplate(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}
	name, description, dnsIntercept, autoResolve, conntrack := opts.apply(tmpl.DisplayName, tmpl.Description)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var group DomainRoutingGroup
	err = tx.QueryRowContext(ctx,
		`INSERT INTO domain_routing_groups (agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		            dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled)
		 VALUES ($1, $2, $3, $4, $5, true, $6, $7, $8, $9)
		 RETURNING id, agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		           dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled,
		           created_at, updated_at`,
		agentID, name, description, exitProtocol, exitID, templateID, dnsIntercept, autoResolve, conntrack,
	).Scan(&group.ID, &group.AgentID, &group.GroupName, &group.Description,
		&group.ExitProtocol, &group.ExitID, &group.Enabled, &group.TemplateID,
		&group.DnsInterceptEnabled, &group.AutoResolveEnabled, &group.ConntrackDiscoveryEnabled,
		&group.CreatedAt, &group.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create group from template: %w", err)
	}

	for _, d := range tmpl.Domains {
		ruleType := d.EntryType
		if ruleType == "" {
			ruleType = "domain"
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO domain_routing_rules (group_id, domain_pattern, rule_type) VALUES ($1, $2, $3)`,
			group.ID, d.DomainPattern, ruleType)
		if err != nil {
			return nil, fmt.Errorf("failed to add rule %s (%s): %w", d.DomainPattern, ruleType, err)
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

// FindGroupByNameForAgent returns a group with the given name for an agent, or
// nil (with no error) when none exists. Used to make copy-to-agent idempotent.
func (r *DomainRoutingRepository) FindGroupByNameForAgent(ctx context.Context, agentID, groupName string) (*DomainRoutingGroup, error) {
	var id int
	err := r.db.QueryRowContext(ctx,
		`SELECT id FROM domain_routing_groups WHERE agent_id = $1 AND group_name = $2`,
		agentID, groupName).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to look up group by name: %w", err)
	}
	return r.GetGroup(ctx, id)
}

// CopyGroupToAgent duplicates a source group (and all of its rules) onto a
// target agent with a remapped exit point. Everything that defines WHAT the
// group matches (group name, description, template link, domain/CIDR rules and
// the dns/auto-resolve/conntrack behaviour flags) is preserved verbatim; only
// the agent binding and the exit reference (exit_protocol + exit_id) change.
// The whole copy runs in a single transaction so a partial copy is impossible.
//
// When keepSynced is true, the new group's source_group_id is set to the source
// group id so the background learned-rules sync worker keeps merging the
// source's learned_ips into this copy. Default false preserves the original
// one-shot copy behaviour.
func (r *DomainRoutingRepository) CopyGroupToAgent(ctx context.Context, sourceGroupID int, targetAgentID, exitProtocol string, exitID int, keepSynced bool) (*DomainRoutingGroup, error) {
	source, err := r.GetGroup(ctx, sourceGroupID)
	if err != nil {
		return nil, err
	}

	// Only link source_group_id when the caller asked to keep it synced.
	var sourceGroupRef *int
	if keepSynced {
		sourceGroupRef = &sourceGroupID
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var group DomainRoutingGroup
	err = tx.QueryRowContext(ctx,
		`INSERT INTO domain_routing_groups (agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		            dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled, source_group_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		 RETURNING id, agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		           dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled,
		           source_group_id, learned_ips_synced_at,
		           created_at, updated_at`,
		targetAgentID, source.GroupName, source.Description, exitProtocol, exitID, source.Enabled, source.TemplateID,
		source.DnsInterceptEnabled, source.AutoResolveEnabled, source.ConntrackDiscoveryEnabled, sourceGroupRef,
	).Scan(&group.ID, &group.AgentID, &group.GroupName, &group.Description,
		&group.ExitProtocol, &group.ExitID, &group.Enabled, &group.TemplateID,
		&group.DnsInterceptEnabled, &group.AutoResolveEnabled, &group.ConntrackDiscoveryEnabled,
		&group.SourceGroupID, &group.LearnedIPsSyncedAt,
		&group.CreatedAt, &group.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to copy group: %w", err)
	}

	for _, rule := range source.Rules {
		ruleType := rule.RuleType
		if ruleType == "" {
			ruleType = "domain"
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO domain_routing_rules (group_id, domain_pattern, rule_type, enabled) VALUES ($1, $2, $3, $4)`,
			group.ID, rule.DomainPattern, ruleType, rule.Enabled)
		if err != nil {
			return nil, fmt.Errorf("failed to copy rule %s: %w", rule.DomainPattern, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	rules, err := r.ListRules(ctx, group.ID)
	if err == nil {
		group.Rules = rules
	}

	return &group, nil
}

// ErrDomainsDiffer is returned when a synced copy lacks domains of its source.
var ErrDomainsDiffer = errors.New("the copy no longer has all domains of the original")

// SyncedTargetGroup is a lightweight view of a group that is kept synced to a
// source group, used by the learned-rules sync worker.
type SyncedTargetGroup struct {
	ID            int
	AgentID       string
	SourceGroupID int
}

// ListSyncedTargetGroups returns every group whose source_group_id is non-NULL
// (i.e. a synced copy). The worker iterates this list and merges each source's
// learned_ips into its target.
func (r *DomainRoutingRepository) ListSyncedTargetGroups(ctx context.Context) ([]SyncedTargetGroup, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, agent_id, source_group_id
		FROM domain_routing_groups
		WHERE source_group_id IS NOT NULL`)
	if err != nil {
		return nil, fmt.Errorf("failed to list synced target groups: %w", err)
	}
	defer rows.Close()

	var out []SyncedTargetGroup
	for rows.Next() {
		var t SyncedTargetGroup
		if err := rows.Scan(&t.ID, &t.AgentID, &t.SourceGroupID); err != nil {
			return nil, fmt.Errorf("failed to scan synced target group: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// MergeLearnedIPsFromSource adds the addresses learned for the source group to
// its copy, with the time they were last seen there, so both forget them at the
// same time. The source is found through the copy's own source_group_id. The
// copy must still have all domains of the source: the addresses are not kept per
// domain, and those of a domain removed from the copy would come back;
// ErrDomainsDiffer otherwise. changed is true only if the copy got addresses it
// did not have; mergedCount is how many it has then.
func (r *DomainRoutingRepository) MergeLearnedIPsFromSource(ctx context.Context, targetGroupID int) (changed bool, mergedCount int, err error) {
	var complete bool
	// The statement sees the table as it was before, so "before" plus the rows
	// that upd inserted is the new total.
	row := r.db.QueryRowContext(ctx, `
		WITH tgt AS (
			SELECT id, source_group_id FROM domain_routing_groups
			WHERE id = $1 AND source_group_id IS NOT NULL
		),
		domains AS (
			SELECT NOT EXISTS (
				SELECT 1 FROM tgt
				JOIN domain_routing_rules sr ON sr.group_id = tgt.source_group_id
				WHERE sr.enabled AND sr.rule_type <> 'ip_range'
				  AND NOT EXISTS (
					SELECT 1 FROM domain_routing_rules tr
					WHERE tr.group_id = tgt.id AND tr.enabled AND tr.domain_pattern = sr.domain_pattern
				  )
			) AS complete
		),
		upd AS (
			INSERT INTO domain_routing_learned_ips AS l (group_id, ip, last_seen)
			SELECT tgt.id, s.ip, s.last_seen
			FROM tgt JOIN domain_routing_learned_ips s ON s.group_id = tgt.source_group_id
			WHERE (SELECT complete FROM domains) AND s.last_seen > NOW() - $2::interval
			ON CONFLICT (group_id, ip) DO UPDATE SET last_seen = EXCLUDED.last_seen
				WHERE l.last_seen < EXCLUDED.last_seen
			RETURNING (xmax = 0) AS added
		),
		stamp AS (
			UPDATE domain_routing_groups g SET learned_ips_synced_at = NOW()
			FROM tgt WHERE g.id = tgt.id AND EXISTS (SELECT 1 FROM upd WHERE added)
		)
		SELECT
			EXISTS (SELECT 1 FROM upd WHERE added) AS changed,
			(SELECT count(*) FROM domain_routing_learned_ips WHERE group_id = $1)
				+ (SELECT count(*) FROM upd WHERE added) AS merged_count,
			(SELECT complete FROM domains) AS complete
	`, targetGroupID, learnedIPLifetime)

	if err = row.Scan(&changed, &mergedCount, &complete); err != nil {
		return false, 0, fmt.Errorf("failed to merge learned IPs: %w", err)
	}
	if !complete {
		return false, 0, ErrDomainsDiffer
	}
	return changed, mergedCount, nil
}

// ListAllGroups returns all domain routing groups across all agents (admin view)
func (r *DomainRoutingRepository) ListAllGroups(ctx context.Context) ([]DomainRoutingGroup, error) {
	query := `
		SELECT id, agent_id, group_name, description, exit_protocol, exit_id, enabled, template_id,
		       dns_intercept_enabled, auto_resolve_enabled, conntrack_discovery_enabled,
		       source_group_id, learned_ips_synced_at,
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
			&g.SourceGroupID, &g.LearnedIPsSyncedAt,
			&g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list groups: %w", err)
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list enabled groups: %w", err)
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
				_ = ruleRows.Close()
				return nil, fmt.Errorf("failed to scan rule: %w", err)
			}
			rules = append(rules, rule)
		}
		_ = ruleRows.Close()
		if err := ruleRows.Err(); err != nil {
			return nil, fmt.Errorf("failed to load enabled rules: %w", err)
		}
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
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

// ListTemplateDomains returns all domain patterns and IP ranges for a template
func (r *DomainRoutingRepository) ListTemplateDomains(ctx context.Context, templateID int) ([]DomainServiceTemplateDomain, error) {
	query := `
		SELECT id, template_id, domain_pattern, COALESCE(entry_type, 'domain'), created_at
		FROM domain_service_template_domains
		WHERE template_id = $1
		ORDER BY entry_type, domain_pattern`

	rows, err := r.db.QueryContext(ctx, query, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to list template domains: %w", err)
	}
	defer rows.Close()

	var domains []DomainServiceTemplateDomain
	for rows.Next() {
		var d DomainServiceTemplateDomain
		if err := rows.Scan(&d.ID, &d.TemplateID, &d.DomainPattern, &d.EntryType, &d.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan template domain: %w", err)
		}
		domains = append(domains, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list template domains: %w", err)
	}

	return domains, nil
}

// AddTemplateDomain adds a domain to a template
func (r *DomainRoutingRepository) AddTemplateDomain(ctx context.Context, templateID int, domainPattern, entryType string) (*DomainServiceTemplateDomain, error) {
	query := `
		INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
		VALUES ($1, $2, $3)
		RETURNING id, template_id, domain_pattern, entry_type, created_at`

	var d DomainServiceTemplateDomain
	err := r.db.QueryRowContext(ctx, query, templateID, domainPattern, entryType).Scan(
		&d.ID, &d.TemplateID, &d.DomainPattern, &d.EntryType, &d.CreatedAt)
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

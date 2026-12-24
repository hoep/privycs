package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"
)

// WebAccessDomain represents a base domain for web access proxying
type WebAccessDomain struct {
	ID               int        `json:"id"`
	BaseDomain       string     `json:"base_domain"`
	WildcardCertPath string     `json:"wildcard_cert_path,omitempty"`
	WildcardKeyPath  string     `json:"wildcard_key_path,omitempty"`
	CertExpiry       *time.Time `json:"cert_expiry,omitempty"`
	AutoRenew        bool       `json:"auto_renew"`
	IsActive         bool       `json:"is_active"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// CustomLocation is one path-prefix-based sub-route of a resource. A request
// whose path starts with PathPrefix is proxied to this location's own backend
// (host/port/protocol/path) instead of the resource's main target.
type CustomLocation struct {
	PathPrefix     string `json:"path_prefix"`
	TargetHost     string `json:"target_host"`
	TargetPort     int    `json:"target_port"`
	TargetProtocol string `json:"target_protocol"`
	TargetPath     string `json:"target_path"`
}

// WebAccessResource represents a proxied internal resource
type WebAccessResource struct {
	ID                         int               `json:"id"`
	Name                       string            `json:"name"`
	Subdomain                  string            `json:"subdomain"`
	DomainID                   int               `json:"domain_id"`
	TargetHost                 string            `json:"target_host"`
	TargetPort                 int               `json:"target_port"`
	TargetProtocol             string            `json:"target_protocol"`
	TargetPath                 string            `json:"target_path"`
	Description                string            `json:"description"`
	IsActive                   bool              `json:"is_active"`
	RequireMFA                 bool              `json:"require_mfa"`
	AllowedUserIDs             []string          `json:"allowed_user_ids"`
	AllowedGroupIDs            []string          `json:"allowed_group_ids"` // user_groups.id (UUID)
	HealthStatus               string            `json:"health_status"`
	HealthCheckPath            string            `json:"health_check_path"`
	HealthCheckIntervalSeconds int               `json:"health_check_interval_seconds"`
	CustomHeaders              map[string]string `json:"custom_headers"`
	PreserveHost               bool              `json:"preserve_host"`
	CreatedAt                  time.Time         `json:"created_at"`
	UpdatedAt                  time.Time         `json:"updated_at"`

	// --- Advanced reverse-proxy options (migration 045) ---
	// Routing / path
	PathMode        string           `json:"path_mode"`        // rewrite | redirect | none
	CustomLocations []CustomLocation `json:"custom_locations"` // path-prefix sub-routes
	// Host & request headers
	HostMode       string `json:"host_mode"`       // incoming | target | custom
	CustomHost     string `json:"custom_host"`     // used when host_mode == custom
	ForwardedProto string `json:"forwarded_proto"` // auto | http | https
	// Response rewriting
	RewriteRedirects bool              `json:"rewrite_redirects"`
	RewriteCookies   bool              `json:"rewrite_cookies"`
	RewriteBody      bool              `json:"rewrite_body"`
	ResponseHeaders  map[string]string `json:"response_headers"`
	// TLS to target
	InsecureSkipVerify bool   `json:"insecure_skip_verify"`
	TargetCACert       string `json:"target_ca_cert"`
	TLSServername      string `json:"tls_servername"`
	// WebSocket & streaming
	WebsocketEnabled bool `json:"websocket_enabled"`
	StreamResponses  bool `json:"stream_responses"`
	// Timeouts (seconds; 0 = library default)
	ConnectTimeoutSeconds int `json:"connect_timeout_seconds"`
	ReadTimeoutSeconds    int `json:"read_timeout_seconds"`
	IdleTimeoutSeconds    int `json:"idle_timeout_seconds"`
	// Security
	BlockCommonExploits bool   `json:"block_common_exploits"`
	RateLimitRPM        int    `json:"rate_limit_rpm"` // 0 = unlimited
	BasicAuthUser       string `json:"basic_auth_user"`
	// BasicAuthPasswordEncrypted is the AES-256-GCM ciphertext stored at rest.
	// It is NEVER exposed in JSON (json:"-"); plaintext is accepted on the API
	// request struct via BasicAuthPassword and encrypted before it reaches here.
	BasicAuthPasswordEncrypted string `json:"-"`
	HSTSEnabled                bool   `json:"hsts_enabled"`
	HSTSMaxAge                 int    `json:"hsts_max_age"`
	HSTSSubdomains             bool   `json:"hsts_subdomains"`
	// Caching
	CacheAssets bool `json:"cache_assets"`

	// BasicAuthPassword is write-only plaintext coming from the API form. It is
	// never read from the DB and never serialised back out (json receives it on
	// decode of a create/update request; the API layer encrypts it into
	// BasicAuthPasswordEncrypted then clears it). Empty on update => leave the
	// stored password untouched.
	BasicAuthPassword string `json:"basic_auth_password,omitempty"`

	// Joined field
	BaseDomain string `json:"base_domain,omitempty"`
}

// WebAccessStats holds dashboard counts
type WebAccessStats struct {
	Total     int `json:"total"`
	Active    int `json:"active"`
	Healthy   int `json:"healthy"`
	Unhealthy int `json:"unhealthy"`
}

// WebAccessRepository handles database operations for web access resources
type WebAccessRepository struct {
	db    *sql.DB
	cache map[string]*WebAccessResource // key: "subdomain.domain"
	mu    sync.RWMutex
}

// NewWebAccessRepository creates a new repository instance
func NewWebAccessRepository(db *sql.DB) *WebAccessRepository {
	repo := &WebAccessRepository{
		db:    db,
		cache: make(map[string]*WebAccessResource),
	}
	// Initial cache load
	go repo.RefreshCache()
	return repo
}

// webResourceSelectColumns is the canonical SELECT column list (in Scan order)
// shared by RefreshCache, ListResources and GetResource. The trailing
// dom.base_domain join column is appended by each caller's FROM/JOIN clause and
// scanned by scanResourceRow as the final column.
const webResourceSelectColumns = `res.id, res.name, res.subdomain, res.domain_id, res.target_host, res.target_port,
	       res.target_protocol, COALESCE(res.target_path, '') as target_path, res.description, res.is_active, res.require_mfa,
	       res.allowed_user_ids, res.allowed_group_ids, res.health_status, res.health_check_path, COALESCE(res.health_check_interval_seconds, 30),
	       res.custom_headers, res.preserve_host, res.created_at, res.updated_at,
	       COALESCE(res.path_mode, 'rewrite'), COALESCE(res.custom_locations, '[]'::jsonb),
	       COALESCE(res.host_mode, 'incoming'), COALESCE(res.custom_host, ''), COALESCE(res.forwarded_proto, 'auto'),
	       COALESCE(res.rewrite_redirects, true), COALESCE(res.rewrite_cookies, true), COALESCE(res.rewrite_body, false),
	       COALESCE(res.response_headers, '{}'::jsonb),
	       COALESCE(res.insecure_skip_verify, false), COALESCE(res.target_ca_cert, ''), COALESCE(res.tls_servername, ''),
	       COALESCE(res.websocket_enabled, true), COALESCE(res.stream_responses, false),
	       COALESCE(res.connect_timeout_seconds, 10), COALESCE(res.read_timeout_seconds, 60), COALESCE(res.idle_timeout_seconds, 90),
	       COALESCE(res.block_common_exploits, false), COALESCE(res.rate_limit_rpm, 0),
	       COALESCE(res.basic_auth_user, ''), COALESCE(res.basic_auth_password_encrypted, ''),
	       COALESCE(res.hsts_enabled, false), COALESCE(res.hsts_max_age, 31536000), COALESCE(res.hsts_subdomains, false),
	       COALESCE(res.cache_assets, false),
	       dom.base_domain`

// RefreshCache reloads all active resources into the in-memory cache
func (r *WebAccessRepository) RefreshCache() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := r.db.QueryContext(ctx, `
		SELECT `+webResourceSelectColumns+`
		FROM web_access_resources res
		JOIN web_access_domains dom ON res.domain_id = dom.id
		WHERE res.is_active = true AND dom.is_active = true
	`)
	if err != nil {
		logger.Info("[WebAccess] Failed to refresh cache: %v", err)
		return
	}
	defer rows.Close()

	newCache := make(map[string]*WebAccessResource)
	for rows.Next() {
		res := &WebAccessResource{}
		if err := scanResourceRow(rows, res); err != nil {
			logger.Info("[WebAccess] Failed to scan resource: %v", err)
			continue
		}

		key := res.Subdomain + "." + res.BaseDomain
		newCache[key] = res
	}
	if err := rows.Err(); err != nil {
		logger.Info("[WebAccess] Failed to refresh cache: %v", err)
		return
	}

	r.mu.Lock()
	r.cache = newCache
	r.mu.Unlock()

	logger.Info("[WebAccess] Cache refreshed: %d active resources", len(newCache))
}

// GetResourceByHost looks up a resource from cache by full hostname
func (r *WebAccessRepository) GetResourceByHost(host string) *WebAccessResource {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.cache[host]
}

// GetAllCachedResources returns all cached resources (for health checker)
func (r *WebAccessRepository) GetAllCachedResources() []*WebAccessResource {
	r.mu.RLock()
	defer r.mu.RUnlock()

	resources := make([]*WebAccessResource, 0, len(r.cache))
	for _, res := range r.cache {
		resources = append(resources, res)
	}
	return resources
}

// UpdateHealthStatus updates the health status for a resource in DB and cache
func (r *WebAccessRepository) UpdateHealthStatus(ctx context.Context, id int, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE web_access_resources SET health_status = $1, updated_at = NOW() WHERE id = $2`,
		status, id)
	if err != nil {
		return err
	}

	// Update cache
	r.mu.Lock()
	for _, res := range r.cache {
		if res.ID == id {
			res.HealthStatus = status
			break
		}
	}
	r.mu.Unlock()
	return nil
}

// --- Domain CRUD ---

// ListDomains returns all web access domains
func (r *WebAccessRepository) ListDomains(ctx context.Context) ([]WebAccessDomain, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, base_domain, wildcard_cert_path, wildcard_key_path, cert_expiry,
		       auto_renew, is_active, created_at, updated_at
		FROM web_access_domains
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var domains []WebAccessDomain
	for rows.Next() {
		var d WebAccessDomain
		var certPath, keyPath sql.NullString
		var certExpiry sql.NullTime

		err := rows.Scan(&d.ID, &d.BaseDomain, &certPath, &keyPath, &certExpiry,
			&d.AutoRenew, &d.IsActive, &d.CreatedAt, &d.UpdatedAt)
		if err != nil {
			return nil, err
		}
		if certPath.Valid {
			d.WildcardCertPath = certPath.String
		}
		if keyPath.Valid {
			d.WildcardKeyPath = keyPath.String
		}
		if certExpiry.Valid {
			d.CertExpiry = &certExpiry.Time
		}
		domains = append(domains, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return domains, nil
}

// CreateDomain inserts a new domain
func (r *WebAccessRepository) CreateDomain(ctx context.Context, d *WebAccessDomain) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO web_access_domains (base_domain, auto_renew, is_active)
		VALUES ($1, $2, $3) RETURNING id
	`, d.BaseDomain, d.AutoRenew, true).Scan(&id)
	return id, err
}

// GetDomain returns a single domain by ID
func (r *WebAccessRepository) GetDomain(ctx context.Context, id int) (*WebAccessDomain, error) {
	d := &WebAccessDomain{}
	var certPath, keyPath sql.NullString
	var certExpiry sql.NullTime

	err := r.db.QueryRowContext(ctx, `
		SELECT id, base_domain, wildcard_cert_path, wildcard_key_path, cert_expiry,
		       auto_renew, is_active, created_at, updated_at
		FROM web_access_domains WHERE id = $1
	`, id).Scan(&d.ID, &d.BaseDomain, &certPath, &keyPath, &certExpiry,
		&d.AutoRenew, &d.IsActive, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if certPath.Valid {
		d.WildcardCertPath = certPath.String
	}
	if keyPath.Valid {
		d.WildcardKeyPath = keyPath.String
	}
	if certExpiry.Valid {
		d.CertExpiry = &certExpiry.Time
	}
	return d, nil
}

// UpdateDomain updates domain fields
func (r *WebAccessRepository) UpdateDomain(ctx context.Context, id int, d *WebAccessDomain) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE web_access_domains
		SET base_domain = $1, auto_renew = $2, is_active = $3, updated_at = NOW()
		WHERE id = $4
	`, d.BaseDomain, d.AutoRenew, d.IsActive, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("domain not found")
	}
	return nil
}

// UpdateDomainCert updates certificate paths and expiry
func (r *WebAccessRepository) UpdateDomainCert(ctx context.Context, id int, certPath, keyPath string, expiry time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE web_access_domains
		SET wildcard_cert_path = $1, wildcard_key_path = $2, cert_expiry = $3, updated_at = NOW()
		WHERE id = $4
	`, certPath, keyPath, expiry, id)
	return err
}

// DeleteDomain removes a domain (cascades to resources)
func (r *WebAccessRepository) DeleteDomain(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM web_access_domains WHERE id = $1`, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("domain not found")
	}
	r.RefreshCache()
	return nil
}

// --- Resource CRUD ---

// ListResources returns resources with optional filtering
func (r *WebAccessRepository) ListResources(ctx context.Context, search, status string) ([]WebAccessResource, error) {
	query := `
		SELECT ` + webResourceSelectColumns + `
		FROM web_access_resources res
		JOIN web_access_domains dom ON res.domain_id = dom.id
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if search != "" {
		// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
		query += fmt.Sprintf(` AND (res.name ILIKE $%d OR res.subdomain ILIKE $%d OR res.target_host ILIKE $%d)`, argIdx, argIdx, argIdx)
		args = append(args, "%"+search+"%")
	}

	switch status {
	case "active":
		query += ` AND res.is_active = true`
	case "inactive":
		query += ` AND res.is_active = false`
	case "healthy":
		query += ` AND res.health_status = 'healthy'`
	case "unhealthy":
		query += ` AND res.health_status = 'unhealthy'`
	}

	query += ` ORDER BY res.created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.scanResources(rows)
}

// GetResource returns a single resource by ID
func (r *WebAccessRepository) GetResource(ctx context.Context, id int) (*WebAccessResource, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT `+webResourceSelectColumns+`
		FROM web_access_resources res
		JOIN web_access_domains dom ON res.domain_id = dom.id
		WHERE res.id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resources, err := r.scanResources(rows)
	if err != nil {
		return nil, err
	}
	if len(resources) == 0 {
		return nil, fmt.Errorf("resource not found")
	}
	return &resources[0], nil
}

// CreateResource inserts a new resource
func (r *WebAccessRepository) CreateResource(ctx context.Context, res *WebAccessResource) (int, error) {
	customHeadersJSON, _ := json.Marshal(res.CustomHeaders)
	if res.AllowedUserIDs == nil {
		res.AllowedUserIDs = []string{}
	}
	if res.AllowedGroupIDs == nil {
		res.AllowedGroupIDs = []string{}
	}
	if res.CustomLocations == nil {
		res.CustomLocations = []CustomLocation{}
	}
	if res.ResponseHeaders == nil {
		res.ResponseHeaders = map[string]string{}
	}
	customLocationsJSON, _ := json.Marshal(res.CustomLocations)
	responseHeadersJSON, _ := json.Marshal(res.ResponseHeaders)

	var id int
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO web_access_resources
		(name, subdomain, domain_id, target_host, target_port, target_protocol,
		 target_path, description, is_active, require_mfa, allowed_user_ids, allowed_group_ids,
		 health_check_path, health_check_interval_seconds, custom_headers, preserve_host,
		 path_mode, custom_locations, host_mode, custom_host, forwarded_proto,
		 rewrite_redirects, rewrite_cookies, rewrite_body, response_headers,
		 insecure_skip_verify, target_ca_cert, tls_servername,
		 websocket_enabled, stream_responses,
		 connect_timeout_seconds, read_timeout_seconds, idle_timeout_seconds,
		 block_common_exploits, rate_limit_rpm, basic_auth_user, basic_auth_password_encrypted,
		 hsts_enabled, hsts_max_age, hsts_subdomains, cache_assets)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
		        $17, $18, $19, $20, $21,
		        $22, $23, $24, $25,
		        $26, $27, $28,
		        $29, $30,
		        $31, $32, $33,
		        $34, $35, $36, $37,
		        $38, $39, $40, $41)
		RETURNING id
	`, res.Name, res.Subdomain, res.DomainID, res.TargetHost, res.TargetPort, res.TargetProtocol,
		res.TargetPath, res.Description, res.IsActive, res.RequireMFA,
		pq.Array(res.AllowedUserIDs), pq.Array(res.AllowedGroupIDs),
		res.HealthCheckPath, res.HealthCheckIntervalSeconds, customHeadersJSON, res.PreserveHost,
		res.PathMode, customLocationsJSON, res.HostMode, res.CustomHost, res.ForwardedProto,
		res.RewriteRedirects, res.RewriteCookies, res.RewriteBody, responseHeadersJSON,
		res.InsecureSkipVerify, res.TargetCACert, res.TLSServername,
		res.WebsocketEnabled, res.StreamResponses,
		res.ConnectTimeoutSeconds, res.ReadTimeoutSeconds, res.IdleTimeoutSeconds,
		res.BlockCommonExploits, res.RateLimitRPM, res.BasicAuthUser, res.BasicAuthPasswordEncrypted,
		res.HSTSEnabled, res.HSTSMaxAge, res.HSTSSubdomains, res.CacheAssets,
	).Scan(&id)

	if err == nil {
		r.RefreshCache()
	}
	return id, err
}

// UpdateResource updates an existing resource.
//
// basic_auth_password_encrypted is preserved when the incoming
// BasicAuthPasswordEncrypted is empty: a CASE expression in SQL keeps the
// stored ciphertext untouched so an update that does not re-supply the password
// (the common case -- the plaintext is never read back to the form) does not
// wipe it.
func (r *WebAccessRepository) UpdateResource(ctx context.Context, id int, res *WebAccessResource) error {
	customHeadersJSON, _ := json.Marshal(res.CustomHeaders)
	if res.AllowedUserIDs == nil {
		res.AllowedUserIDs = []string{}
	}
	if res.AllowedGroupIDs == nil {
		res.AllowedGroupIDs = []string{}
	}
	if res.CustomLocations == nil {
		res.CustomLocations = []CustomLocation{}
	}
	if res.ResponseHeaders == nil {
		res.ResponseHeaders = map[string]string{}
	}
	customLocationsJSON, _ := json.Marshal(res.CustomLocations)
	responseHeadersJSON, _ := json.Marshal(res.ResponseHeaders)

	result, err := r.db.ExecContext(ctx, `
		UPDATE web_access_resources
		SET name = $1, subdomain = $2, domain_id = $3, target_host = $4, target_port = $5,
		    target_protocol = $6, target_path = $7, description = $8, is_active = $9, require_mfa = $10,
		    allowed_user_ids = $11, allowed_group_ids = $12, health_check_path = $13,
		    health_check_interval_seconds = $14, custom_headers = $15, preserve_host = $16,
		    path_mode = $17, custom_locations = $18, host_mode = $19, custom_host = $20, forwarded_proto = $21,
		    rewrite_redirects = $22, rewrite_cookies = $23, rewrite_body = $24, response_headers = $25,
		    insecure_skip_verify = $26, target_ca_cert = $27, tls_servername = $28,
		    websocket_enabled = $29, stream_responses = $30,
		    connect_timeout_seconds = $31, read_timeout_seconds = $32, idle_timeout_seconds = $33,
		    block_common_exploits = $34, rate_limit_rpm = $35, basic_auth_user = $36,
		    basic_auth_password_encrypted = CASE WHEN $37 = '' THEN basic_auth_password_encrypted ELSE $37 END,
		    hsts_enabled = $38, hsts_max_age = $39, hsts_subdomains = $40, cache_assets = $41,
		    updated_at = NOW()
		WHERE id = $42
	`, res.Name, res.Subdomain, res.DomainID, res.TargetHost, res.TargetPort,
		res.TargetProtocol, res.TargetPath, res.Description, res.IsActive, res.RequireMFA,
		pq.Array(res.AllowedUserIDs), pq.Array(res.AllowedGroupIDs),
		res.HealthCheckPath, res.HealthCheckIntervalSeconds, customHeadersJSON, res.PreserveHost,
		res.PathMode, customLocationsJSON, res.HostMode, res.CustomHost, res.ForwardedProto,
		res.RewriteRedirects, res.RewriteCookies, res.RewriteBody, responseHeadersJSON,
		res.InsecureSkipVerify, res.TargetCACert, res.TLSServername,
		res.WebsocketEnabled, res.StreamResponses,
		res.ConnectTimeoutSeconds, res.ReadTimeoutSeconds, res.IdleTimeoutSeconds,
		res.BlockCommonExploits, res.RateLimitRPM, res.BasicAuthUser, res.BasicAuthPasswordEncrypted,
		res.HSTSEnabled, res.HSTSMaxAge, res.HSTSSubdomains, res.CacheAssets, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("resource not found")
	}
	r.RefreshCache()
	return nil
}

// DeleteResource removes a resource
func (r *WebAccessRepository) DeleteResource(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM web_access_resources WHERE id = $1`, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("resource not found")
	}
	r.RefreshCache()
	return nil
}

// GetStats returns dashboard statistics
func (r *WebAccessRepository) GetStats(ctx context.Context) (*WebAccessStats, error) {
	stats := &WebAccessStats{}
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE is_active = true) AS active,
			COUNT(*) FILTER (WHERE health_status = 'healthy') AS healthy,
			COUNT(*) FILTER (WHERE health_status = 'unhealthy') AS unhealthy
		FROM web_access_resources
	`).Scan(&stats.Total, &stats.Active, &stats.Healthy, &stats.Unhealthy)
	return stats, err
}

// scanResources is a helper that scans resource rows
func (r *WebAccessRepository) scanResources(rows *sql.Rows) ([]WebAccessResource, error) {
	var resources []WebAccessResource
	for rows.Next() {
		res := WebAccessResource{}
		if err := scanResourceRow(rows, &res); err != nil {
			return nil, err
		}
		resources = append(resources, res)
	}
	return resources, rows.Err()
}

// scanResourceRow scans a single resource row in webResourceSelectColumns order
// (including the trailing base_domain join column) into res, unmarshalling the
// pq arrays and the three jsonb columns. Used by every read path so the column
// order lives in exactly one place.
func scanResourceRow(rows *sql.Rows, res *WebAccessResource) error {
	var customHeadersJSON []byte
	var customLocationsJSON []byte
	var responseHeadersJSON []byte
	var allowedUserIDs pq.StringArray
	var allowedGroupIDs pq.StringArray

	err := rows.Scan(
		&res.ID, &res.Name, &res.Subdomain, &res.DomainID, &res.TargetHost, &res.TargetPort,
		&res.TargetProtocol, &res.TargetPath, &res.Description, &res.IsActive, &res.RequireMFA,
		&allowedUserIDs, &allowedGroupIDs, &res.HealthStatus, &res.HealthCheckPath, &res.HealthCheckIntervalSeconds,
		&customHeadersJSON, &res.PreserveHost, &res.CreatedAt, &res.UpdatedAt,
		&res.PathMode, &customLocationsJSON,
		&res.HostMode, &res.CustomHost, &res.ForwardedProto,
		&res.RewriteRedirects, &res.RewriteCookies, &res.RewriteBody,
		&responseHeadersJSON,
		&res.InsecureSkipVerify, &res.TargetCACert, &res.TLSServername,
		&res.WebsocketEnabled, &res.StreamResponses,
		&res.ConnectTimeoutSeconds, &res.ReadTimeoutSeconds, &res.IdleTimeoutSeconds,
		&res.BlockCommonExploits, &res.RateLimitRPM,
		&res.BasicAuthUser, &res.BasicAuthPasswordEncrypted,
		&res.HSTSEnabled, &res.HSTSMaxAge, &res.HSTSSubdomains,
		&res.CacheAssets,
		&res.BaseDomain,
	)
	if err != nil {
		return err
	}

	res.AllowedUserIDs = []string(allowedUserIDs)
	res.AllowedGroupIDs = []string(allowedGroupIDs)

	if len(customHeadersJSON) > 0 {
		_ = json.Unmarshal(customHeadersJSON, &res.CustomHeaders)
	}
	if res.CustomHeaders == nil {
		res.CustomHeaders = make(map[string]string)
	}

	if len(customLocationsJSON) > 0 {
		_ = json.Unmarshal(customLocationsJSON, &res.CustomLocations)
	}
	if res.CustomLocations == nil {
		res.CustomLocations = []CustomLocation{}
	}

	if len(responseHeadersJSON) > 0 {
		_ = json.Unmarshal(responseHeadersJSON, &res.ResponseHeaders)
	}
	if res.ResponseHeaders == nil {
		res.ResponseHeaders = make(map[string]string)
	}
	return nil
}

// IsUserInAnyGroup reports whether userID is an active member of at least one
// active user group among groupIDs (user_groups.id as text).
func (r *WebAccessRepository) IsUserInAnyGroup(ctx context.Context, userID string, groupIDs []string) (bool, error) {
	if userID == "" || len(groupIDs) == 0 {
		return false, nil
	}
	var ok bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM user_group_members m
			JOIN user_groups g ON g.id = m.user_group_id
			WHERE m.user_id = $1
			  AND COALESCE(m.is_active, true)
			  AND COALESCE(g.is_active, true)
			  AND g.id::text = ANY($2)
		)`, userID, pq.Array(groupIDs)).Scan(&ok)
	return ok, err
}

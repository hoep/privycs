package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"sync"
	"time"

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
	AllowedGroupIDs            []int             `json:"allowed_group_ids"`
	HealthStatus               string            `json:"health_status"`
	HealthCheckPath            string            `json:"health_check_path"`
	HealthCheckIntervalSeconds int               `json:"health_check_interval_seconds"`
	CustomHeaders              map[string]string `json:"custom_headers"`
	PreserveHost               bool              `json:"preserve_host"`
	CreatedAt                  time.Time         `json:"created_at"`
	UpdatedAt                  time.Time         `json:"updated_at"`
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

// RefreshCache reloads all active resources into the in-memory cache
func (r *WebAccessRepository) RefreshCache() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := r.db.QueryContext(ctx, `
		SELECT res.id, res.name, res.subdomain, res.domain_id, res.target_host, res.target_port,
		       res.target_protocol, COALESCE(res.target_path, '') as target_path, res.description, res.is_active, res.require_mfa,
		       res.allowed_user_ids, res.allowed_group_ids, res.health_status, res.health_check_path, COALESCE(res.health_check_interval_seconds, 30),
		       res.custom_headers, res.preserve_host, res.created_at, res.updated_at,
		       dom.base_domain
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
		var customHeadersJSON []byte
		var allowedUserIDs pq.StringArray
		var allowedGroupIDs pq.Int64Array

		err := rows.Scan(
			&res.ID, &res.Name, &res.Subdomain, &res.DomainID, &res.TargetHost, &res.TargetPort,
			&res.TargetProtocol, &res.TargetPath, &res.Description, &res.IsActive, &res.RequireMFA,
			&allowedUserIDs, &allowedGroupIDs, &res.HealthStatus, &res.HealthCheckPath, &res.HealthCheckIntervalSeconds,
			&customHeadersJSON, &res.PreserveHost, &res.CreatedAt, &res.UpdatedAt,
			&res.BaseDomain,
		)
		if err != nil {
			logger.Info("[WebAccess] Failed to scan resource: %v", err)
			continue
		}

		res.AllowedUserIDs = []string(allowedUserIDs)
		res.AllowedGroupIDs = make([]int, len(allowedGroupIDs))
		for i, v := range allowedGroupIDs {
			res.AllowedGroupIDs[i] = int(v)
		}

		if len(customHeadersJSON) > 0 {
			_ = json.Unmarshal(customHeadersJSON, &res.CustomHeaders)
		}
		if res.CustomHeaders == nil {
			res.CustomHeaders = make(map[string]string)
		}

		key := res.Subdomain + "." + res.BaseDomain
		newCache[key] = res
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
		SELECT res.id, res.name, res.subdomain, res.domain_id, res.target_host, res.target_port,
		       res.target_protocol, COALESCE(res.target_path, '') as target_path, res.description, res.is_active, res.require_mfa,
		       res.allowed_user_ids, res.allowed_group_ids, res.health_status, res.health_check_path, COALESCE(res.health_check_interval_seconds, 30),
		       res.custom_headers, res.preserve_host, res.created_at, res.updated_at,
		       dom.base_domain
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
		argIdx++
	}

	if status == "active" {
		query += ` AND res.is_active = true`
	} else if status == "inactive" {
		query += ` AND res.is_active = false`
	} else if status == "healthy" {
		query += ` AND res.health_status = 'healthy'`
	} else if status == "unhealthy" {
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
		SELECT res.id, res.name, res.subdomain, res.domain_id, res.target_host, res.target_port,
		       res.target_protocol, COALESCE(res.target_path, '') as target_path, res.description, res.is_active, res.require_mfa,
		       res.allowed_user_ids, res.allowed_group_ids, res.health_status, res.health_check_path, COALESCE(res.health_check_interval_seconds, 30),
		       res.custom_headers, res.preserve_host, res.created_at, res.updated_at,
		       dom.base_domain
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
		res.AllowedGroupIDs = []int{}
	}

	var id int
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO web_access_resources
		(name, subdomain, domain_id, target_host, target_port, target_protocol,
		 target_path, description, is_active, require_mfa, allowed_user_ids, allowed_group_ids,
		 health_check_path, health_check_interval_seconds, custom_headers, preserve_host)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id
	`, res.Name, res.Subdomain, res.DomainID, res.TargetHost, res.TargetPort, res.TargetProtocol,
		res.TargetPath, res.Description, res.IsActive, res.RequireMFA,
		pq.Array(res.AllowedUserIDs), pq.Array(res.AllowedGroupIDs),
		res.HealthCheckPath, res.HealthCheckIntervalSeconds, customHeadersJSON, res.PreserveHost,
	).Scan(&id)

	if err == nil {
		r.RefreshCache()
	}
	return id, err
}

// UpdateResource updates an existing resource
func (r *WebAccessRepository) UpdateResource(ctx context.Context, id int, res *WebAccessResource) error {
	customHeadersJSON, _ := json.Marshal(res.CustomHeaders)
	if res.AllowedUserIDs == nil {
		res.AllowedUserIDs = []string{}
	}
	if res.AllowedGroupIDs == nil {
		res.AllowedGroupIDs = []int{}
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE web_access_resources
		SET name = $1, subdomain = $2, domain_id = $3, target_host = $4, target_port = $5,
		    target_protocol = $6, target_path = $7, description = $8, is_active = $9, require_mfa = $10,
		    allowed_user_ids = $11, allowed_group_ids = $12, health_check_path = $13,
		    health_check_interval_seconds = $14, custom_headers = $15, preserve_host = $16, updated_at = NOW()
		WHERE id = $17
	`, res.Name, res.Subdomain, res.DomainID, res.TargetHost, res.TargetPort,
		res.TargetProtocol, res.TargetPath, res.Description, res.IsActive, res.RequireMFA,
		pq.Array(res.AllowedUserIDs), pq.Array(res.AllowedGroupIDs),
		res.HealthCheckPath, res.HealthCheckIntervalSeconds, customHeadersJSON, res.PreserveHost, id)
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
		var customHeadersJSON []byte
		var allowedUserIDs pq.StringArray
		var allowedGroupIDs pq.Int64Array

		err := rows.Scan(
			&res.ID, &res.Name, &res.Subdomain, &res.DomainID, &res.TargetHost, &res.TargetPort,
			&res.TargetProtocol, &res.TargetPath, &res.Description, &res.IsActive, &res.RequireMFA,
			&allowedUserIDs, &allowedGroupIDs, &res.HealthStatus, &res.HealthCheckPath, &res.HealthCheckIntervalSeconds,
			&customHeadersJSON, &res.PreserveHost, &res.CreatedAt, &res.UpdatedAt,
			&res.BaseDomain,
		)
		if err != nil {
			return nil, err
		}

		res.AllowedUserIDs = []string(allowedUserIDs)
		res.AllowedGroupIDs = make([]int, len(allowedGroupIDs))
		for i, v := range allowedGroupIDs {
			res.AllowedGroupIDs[i] = int(v)
		}

		if len(customHeadersJSON) > 0 {
			_ = json.Unmarshal(customHeadersJSON, &res.CustomHeaders)
		}
		if res.CustomHeaders == nil {
			res.CustomHeaders = make(map[string]string)
		}
		resources = append(resources, res)
	}
	return resources, nil
}

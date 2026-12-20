// Package services holds the gateway's application/service layer: orchestration
// logic extracted out of the cmd/gateway HTTP handlers so it can be unit-tested
// without an HTTP server or a live database.
//
// Architecture rule (mirrors internal/gateway/repository): this package MUST NOT
// import cmd/gateway -- that would be an import cycle. Services depend only on
// internal packages (repository, domain) and on small consumer-defined
// interfaces for anything they need injected. Handlers in cmd/gateway construct
// a service from the concrete repository and call it; the externally-visible
// HTTP behaviour (routes, JSON shapes, status codes, error messages) is
// preserved byte-for-byte -- only the *location* of the orchestration moves.
package services

import (
	"context"
	"regexp"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// WebAccessResourceStore is the subset of *repository.WebAccessRepository that
// WebAccessService needs. Declaring it here (consumer-defined interface) lets the
// service be exercised against a fake store in unit tests -- no sqlmock, no DB.
type WebAccessResourceStore interface {
	ListResources(ctx context.Context, search, status string) ([]repository.WebAccessResource, error)
	GetResource(ctx context.Context, id int) (*repository.WebAccessResource, error)
	CreateResource(ctx context.Context, res *repository.WebAccessResource) (int, error)
	UpdateResource(ctx context.Context, id int, res *repository.WebAccessResource) error
	DeleteResource(ctx context.Context, id int) error
	GetStats(ctx context.Context) (*repository.WebAccessStats, error)

	ListDomains(ctx context.Context) ([]repository.WebAccessDomain, error)
	GetDomain(ctx context.Context, id int) (*repository.WebAccessDomain, error)
	CreateDomain(ctx context.Context, d *repository.WebAccessDomain) (int, error)
	UpdateDomain(ctx context.Context, id int, d *repository.WebAccessDomain) error
}

// WebAccessService orchestrates web-access resource operations: input
// validation, field defaulting, and the create/update-then-reload sequencing
// that previously lived inline in the HTTP handlers.
type WebAccessService struct {
	resources WebAccessResourceStore
}

// NewWebAccessService constructs the service from a resource store
// (*repository.WebAccessRepository satisfies WebAccessResourceStore).
func NewWebAccessService(resources WebAccessResourceStore) *WebAccessService {
	return &WebAccessService{resources: resources}
}

// ListResources returns resources filtered by free-text search and status.
func (s *WebAccessService) ListResources(ctx context.Context, search, status string) ([]repository.WebAccessResource, error) {
	return s.resources.ListResources(ctx, search, status)
}

// GetResource returns a single resource by id.
func (s *WebAccessService) GetResource(ctx context.Context, id int) (*repository.WebAccessResource, error) {
	return s.resources.GetResource(ctx, id)
}

// CreateResource validates required fields, applies defaults, persists the
// resource and returns the stored row. A missing required field yields a
// *ValidationError. The reload after insert preserves the handler's prior
// behaviour of ignoring a read-back error.
func (s *WebAccessService) CreateResource(ctx context.Context, res *repository.WebAccessResource) (*repository.WebAccessResource, error) {
	if res.Name == "" || res.Subdomain == "" || res.TargetHost == "" || res.DomainID == 0 {
		return nil, &ValidationError{Msg: "name, subdomain, target_host, and domain_id are required"}
	}

	if res.TargetPort == 0 {
		res.TargetPort = 80
	}
	if res.TargetProtocol == "" {
		res.TargetProtocol = "http"
	}
	if res.HealthCheckPath == "" {
		res.HealthCheckPath = "/"
	}

	if err := validateResourceTarget(res); err != nil {
		return nil, err
	}
	if err := applyProxyOptionDefaultsAndValidate(res); err != nil {
		return nil, err
	}

	id, err := s.resources.CreateResource(ctx, res)
	if err != nil {
		return nil, err
	}

	created, _ := s.resources.GetResource(ctx, id)
	return created, nil
}

// UpdateResource updates the resource and returns the stored row. As before, a
// read-back error after a successful update is ignored.
func (s *WebAccessService) UpdateResource(ctx context.Context, id int, res *repository.WebAccessResource) (*repository.WebAccessResource, error) {
	// The update replaces every column, so an empty required field would be
	// stored as empty.
	if res.Name == "" || res.Subdomain == "" || res.TargetHost == "" || res.DomainID == 0 {
		return nil, &ValidationError{Msg: "name, subdomain, target_host, and domain_id are required"}
	}
	if err := validateResourceTarget(res); err != nil {
		return nil, err
	}
	if err := applyProxyOptionDefaultsAndValidate(res); err != nil {
		return nil, err
	}
	if err := s.resources.UpdateResource(ctx, id, res); err != nil {
		return nil, err
	}

	updated, _ := s.resources.GetResource(ctx, id)
	return updated, nil
}

// applyProxyOptionDefaultsAndValidate fills empty enum/timeout fields with their
// DB defaults and rejects out-of-range values with a *ValidationError (mapped to
// HTTP 400 by the handler). It is shared by Create and Update so both paths
// enforce the same contract.
func applyProxyOptionDefaultsAndValidate(res *repository.WebAccessResource) error {
	// Defaults for empty enum strings (mirrors the column defaults).
	if res.PathMode == "" {
		// redirect is the compatible default (redirect once to target_path, then
		// transparent passthrough with real paths preserved). rewrite (sub-path
		// mount) must be chosen explicitly — it only fits apps fully under a path.
		res.PathMode = "redirect"
	}
	if res.HostMode == "" {
		res.HostMode = "incoming"
	}
	if res.ForwardedProto == "" {
		res.ForwardedProto = "auto"
	}

	switch res.PathMode {
	case "rewrite", "redirect", "none":
	default:
		return &ValidationError{Msg: "path_mode must be one of: rewrite, redirect, none"}
	}
	switch res.HostMode {
	case "incoming", "target", "custom":
	default:
		return &ValidationError{Msg: "host_mode must be one of: incoming, target, custom"}
	}
	switch res.ForwardedProto {
	case "auto", "http", "https":
	default:
		return &ValidationError{Msg: "forwarded_proto must be one of: auto, http, https"}
	}

	if res.ConnectTimeoutSeconds < 0 || res.ReadTimeoutSeconds < 0 || res.IdleTimeoutSeconds < 0 {
		return &ValidationError{Msg: "timeout values must be >= 0"}
	}
	if res.RateLimitRPM < 0 {
		return &ValidationError{Msg: "rate_limit_rpm must be >= 0"}
	}
	if res.HSTSMaxAge < 0 {
		return &ValidationError{Msg: "hsts_max_age must be >= 0"}
	}
	return nil
}

// DeleteResource removes a resource by id.
func (s *WebAccessService) DeleteResource(ctx context.Context, id int) error {
	return s.resources.DeleteResource(ctx, id)
}

// GetStats returns the web-access dashboard statistics.
func (s *WebAccessService) GetStats(ctx context.Context) (*repository.WebAccessStats, error) {
	return s.resources.GetStats(ctx)
}

// ListDomains returns all web-access domains.
func (s *WebAccessService) ListDomains(ctx context.Context) ([]repository.WebAccessDomain, error) {
	return s.resources.ListDomains(ctx)
}

// GetDomain returns one domain.
func (s *WebAccessService) GetDomain(ctx context.Context, id int) (*repository.WebAccessDomain, error) {
	return s.resources.GetDomain(ctx, id)
}

// CreateDomain validates that a base domain is present, persists the domain and
// returns the stored row (read-back error ignored, as before).
func (s *WebAccessService) CreateDomain(ctx context.Context, d *repository.WebAccessDomain) (*repository.WebAccessDomain, error) {
	if d.BaseDomain == "" {
		return nil, &ValidationError{Msg: "base_domain is required"}
	}

	id, err := s.resources.CreateDomain(ctx, d)
	if err != nil {
		return nil, err
	}

	created, _ := s.resources.GetDomain(ctx, id)
	return created, nil
}

// UpdateDomain updates the domain and returns the stored row (read-back error
// ignored, as before).
func (s *WebAccessService) UpdateDomain(ctx context.Context, id int, d *repository.WebAccessDomain) (*repository.WebAccessDomain, error) {
	if err := s.resources.UpdateDomain(ctx, id, d); err != nil {
		return nil, err
	}

	updated, _ := s.resources.GetDomain(ctx, id)
	return updated, nil
}

var subdomainLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// validateResourceTarget rejects values the proxy cannot serve: the public
// host is matched as "<subdomain>.<base domain>" in lower case, so an
// upper-case or dotted subdomain was stored but never reachable.
func validateResourceTarget(res *repository.WebAccessResource) error {
	switch {
	case !subdomainLabel.MatchString(res.Subdomain):
		return &ValidationError{Msg: "subdomain must be one lowercase DNS label (a-z, 0-9, hyphen)"}
	case res.TargetProtocol != "http" && res.TargetProtocol != "https":
		return &ValidationError{Msg: "target_protocol must be http or https"}
	case res.TargetPort < 1 || res.TargetPort > 65535:
		return &ValidationError{Msg: "target_port must be between 1 and 65535"}
	case strings.ContainsAny(res.TargetHost, " /\\?#@\t\r\n"):
		return &ValidationError{Msg: "target_host must be a host name or IP address"}
	case res.HealthCheckPath != "" && !strings.HasPrefix(res.HealthCheckPath, "/"):
		return &ValidationError{Msg: "health_check_path must start with /"}
	}
	return nil
}

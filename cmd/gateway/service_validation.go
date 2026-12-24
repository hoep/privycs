package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"unicode"

	"github.com/hoep/privycs/pkg/dnsname"
	"github.com/lib/pq"
)

// serviceInputError is a reason to refuse a service that the admin can act on.
type serviceInputError struct {
	status  int
	message string
}

func (e *serviceInputError) Error() string { return e.message }

func badService(format string, args ...interface{}) error {
	return &serviceInputError{http.StatusBadRequest, fmt.Sprintf(format, args...)}
}

var (
	serviceProtocols   = map[string]bool{"tcp": true, "udp": true, "http": true, "https": true, "grpc": true}
	serviceCheckTypes  = map[string]bool{"none": true, "tcp_port": true, "http_get": true, "https_get": true, "http_head": true, "icmp_ping": true}
	errServiceNotFound = &serviceInputError{http.StatusNotFound, "Service not found"}
)

// behindProxy reports whether the reverse proxy on the gateway serves the
// service. It speaks HTTP only, so anything else is reached directly.
func (s *Service) behindProxy() bool {
	return s.Protocol != "tcp" && s.Protocol != "udp"
}

// normalizeService checks what create and update have in common and fills in
// defaults. Name, DNS name and address end up in the nginx configuration and in
// zone files.
func normalizeService(svc *Service) error {
	svc.ServiceName = strings.TrimSpace(svc.ServiceName)
	if svc.ServiceName == "" || svc.Protocol == "" || svc.InternalIP == "" {
		return badService("service_name, protocol and internal_ip are required")
	}
	if len([]rune(svc.ServiceName)) > 100 || strings.ContainsFunc(svc.ServiceName, unicode.IsControl) {
		return badService("The service name must be a single line of at most 100 characters")
	}
	if !serviceProtocols[svc.Protocol] {
		return badService("Invalid protocol. Must be one of: tcp, udp, http, https, grpc")
	}
	if svc.Port < 1 || svc.Port > 65535 {
		return badService("Port must be between 1 and 65535")
	}
	ip := net.ParseIP(strings.TrimSpace(svc.InternalIP))
	if ip == nil || ip.IsUnspecified() || ip.IsMulticast() {
		return badService("%q is not the IP address of a service", svc.InternalIP)
	}
	svc.InternalIP = ip.String()

	if svc.HealthCheckType == "" {
		svc.HealthCheckType = "none"
	}
	if !serviceCheckTypes[svc.HealthCheckType] {
		return badService("Unknown health check type %q", svc.HealthCheckType)
	}
	if svc.HealthCheckPath = strings.TrimSpace(svc.HealthCheckPath); svc.HealthCheckPath != "" {
		if !strings.HasPrefix(svc.HealthCheckPath, "/") {
			svc.HealthCheckPath = "/" + svc.HealthCheckPath
		}
		if len(svc.HealthCheckPath) > 255 || strings.ContainsFunc(svc.HealthCheckPath, func(r rune) bool {
			return unicode.IsControl(r) || unicode.IsSpace(r)
		}) {
			return badService("The health check path must be at most 255 characters without spaces")
		}
	}
	if svc.HealthCheckIntervalSecs <= 0 {
		svc.HealthCheckIntervalSecs = 30
	}
	if svc.HealthCheckTimeoutSecs <= 0 {
		svc.HealthCheckTimeoutSecs = 5
	}
	if svc.HealthCheckIntervalSecs < 5 || svc.HealthCheckIntervalSecs > 86400 || svc.HealthCheckTimeoutSecs > 60 {
		return badService("The health check interval must be 5 seconds to one day, the timeout at most 60 seconds")
	}

	svc.DNSName = strings.ToLower(strings.Trim(strings.TrimSpace(svc.DNSName), "."))
	if svc.DNSName != "" && !dnsname.Valid(svc.DNSName) {
		return badService("%q is not a valid DNS name (letters, digits, hyphens and dots)", svc.DNSName)
	}
	return nil
}

// checkServiceDNSName checks a name that is new or was changed: it must belong
// to one of the internal domains, or nobody could resolve it, and be free.
func (r *ServiceDiscoveryRepository) checkServiceDNSName(ctx context.Context, id int, name string) error {
	settings, err := GetGlobalDNSSettings(ctx, r.db)
	if err != nil {
		return fmt.Errorf("failed to read the DNS settings: %w", err)
	}
	suffixes := settings.DomainSuffixes
	if len(suffixes) == 0 && settings.DomainSuffix != "" {
		suffixes = []string{settings.DomainSuffix}
	}
	known := len(suffixes) == 0
	for _, suffix := range suffixes {
		known = known || strings.HasSuffix(name, "."+strings.ToLower(suffix))
	}
	if !known {
		return badService("The DNS name must end in one of the internal domains: %s", strings.Join(suffixes, ", "))
	}

	var other string
	err = r.db.QueryRowContext(ctx, `
		SELECT service_name FROM services
		WHERE is_active AND lower(dns_name) = $1 AND id <> $2 LIMIT 1`, name, id).Scan(&other)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to check the DNS name: %w", err)
	}
	return &serviceInputError{http.StatusConflict, fmt.Sprintf("%s is already the DNS name of the service %q", name, other)}
}

// serviceWriteError turns the refusals of the database into a reason.
func serviceWriteError(action string, err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case "23505":
			return &serviceInputError{http.StatusConflict, "This network already has a service with that name"}
		case "23503", "22P02":
			return badService("The selected network does not exist")
		}
	}
	return fmt.Errorf("failed to %s service: %w", action, err)
}

package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// WEB PKI NGINX - Internal Domain TLS Configuration
// ============================================================================
//
// Generates Nginx server blocks for internal domains using certificates signed
// by the Privycs Web CA. Server blocks are driven by registered services from
// /connectivity/services - each service gets its own reverse proxy entry.
//
// All certs and configs are written locally on the gateway server.

var webPKICertDir = privycsConfigDir + "/web-pki"

const (
	nginxSitesAvail = "/etc/nginx/sites-available"
	nginxSitesEnabl = "/etc/nginx/sites-enabled"
	nginxConfigName = "privycs-internal-domains"
)

var webPKINginxLock sync.Mutex

// DeployWebPKINginx generates wildcard certs for all domain suffixes and configures
// Nginx with per-service reverse proxy blocks based on registered services.
// Called after service create/update/delete and after DNS settings save.
func DeployWebPKINginx(ctx context.Context, db *sql.DB) error {
	// Two rebuilds at a time would test and restore each other's file.
	webPKINginxLock.Lock()
	defer webPKINginxLock.Unlock()

	// 1. Get or create Web CA
	ca, err := GetOrCreateWebCA(ctx, db)
	if err != nil {
		return fmt.Errorf("failed to get/create Web CA: %w", err)
	}

	// 2. Get domain suffixes from global DNS settings
	settings, err := GetGlobalDNSSettings(ctx, db)
	if err != nil {
		return fmt.Errorf("failed to get DNS settings: %w", err)
	}

	suffixes := settings.DomainSuffixes
	if len(suffixes) == 0 {
		suffixes = []string{settings.DomainSuffix}
	}

	// From here on certificates and the nginx configuration of the host are
	// written: never from a test.
	if testing.Testing() {
		return errHostCommandInTest
	}

	// 3. Generate wildcard cert for each suffix and write to disk
	// Map suffix -> cert/key paths for Nginx config generation
	suffixCerts := make(map[string][2]string) // suffix -> [certPath, keyPath]
	for _, suffix := range suffixes {
		suffix = strings.TrimSpace(strings.ToLower(suffix))
		if suffix == "" {
			continue
		}

		cert, err := GetOrCreateWebCertForSuffix(ctx, db, ca, suffix)
		if err != nil {
			logger.Error("Failed to generate cert for %s: %v", suffix, err)
			continue
		}

		certDir := filepath.Join(webPKICertDir, suffix)
		if err := mkdirWithSudo(certDir); err != nil {
			logger.Error("Failed to create cert dir %s: %v", certDir, err)
			continue
		}

		certPath := filepath.Join(certDir, "fullchain.pem")
		keyPath := filepath.Join(certDir, "privkey.pem")

		fullchain := cert.CertPEM + ca.CACertPEM
		if err := writeFileWithSudo(certPath, fullchain, 0644); err != nil {
			logger.Error("Failed to write cert for %s: %v", suffix, err)
			continue
		}
		if err := writeFileWithSudo(keyPath, cert.KeyPEM, 0600); err != nil {
			logger.Error("Failed to write key for %s: %v", suffix, err)
			continue
		}

		suffixCerts[suffix] = [2]string{certPath, keyPath}
		logger.Info("Web PKI: deployed cert for *.%s", suffix)
	}

	if len(suffixCerts) == 0 {
		logger.Info("Web PKI: no domain suffixes to configure")
		return nil
	}

	// 4. Get all active services for Nginx proxy configuration
	repo := NewServiceDiscoveryRepository(db)
	services, err := repo.GetAllActiveServicesForNginx(ctx)
	if err != nil {
		return fmt.Errorf("failed to get services for Nginx: %w", err)
	}

	// 5. Resolve access control IPs for all services
	accessMap, err := ResolveAllServiceAccessIPs(ctx, db)
	if err != nil {
		// The configuration in place keeps its rules; one without them would open
		// every restricted service.
		return fmt.Errorf("failed to resolve access control IPs: %w", err)
	}

	// 6. Generate Nginx server blocks
	var serverBlocks []string

	// Per-service server blocks: match service dns_name to suffix, proxy to internal_ip:port
	usedSuffixes := make(map[string]bool)
	for _, svc := range services {
		if svc.DNSName == "" || svc.InternalIP == "" || svc.Port == 0 || !svc.behindProxy() {
			continue
		}

		// Find which suffix this service belongs to
		matchedSuffix := ""
		for suffix := range suffixCerts {
			if strings.HasSuffix(svc.DNSName, "."+suffix) || svc.DNSName == suffix {
				matchedSuffix = suffix
				break
			}
		}
		if matchedSuffix == "" {
			logger.Warning("Web PKI: service %q (dns=%s) does not match any configured domain suffix, skipping",
				svc.ServiceName, svc.DNSName)
			continue
		}

		// Generate access control block for this service
		access, ok := accessMap[svc.ID]
		if !ok { // added in between; the rebuild it triggers knows its rules
			access = &ServiceAccessIPs{ServiceID: svc.ID, HasRules: true}
		}
		accessBlock := GenerateNginxAccessBlock(access)
		if !access.Open {
			logger.Info("Web PKI: NGINX ACL for %s: %d allowed IPs", svc.DNSName, len(access.AllowedIPs))
		}

		certs := suffixCerts[matchedSuffix]
		block := generateServiceServerBlock(svc, certs[0], certs[1], accessBlock)
		serverBlocks = append(serverBlocks, block)
		usedSuffixes[matchedSuffix] = true
		logger.Info("Web PKI: Nginx proxy for %s -> %s:%d", svc.DNSName, svc.InternalIP, svc.Port)
	}

	// 7. Write Nginx config
	nginxConfig := internalDomainsConfig(suffixCerts, serverBlocks)

	if err := installNginxSite(nginxConfigName, nginxConfig); err != nil {
		return err
	}

	logger.Info("Web PKI: Nginx configured and reloaded with %d service(s) across %d domain(s)",
		len(services), len(suffixCerts))
	return nil
}

// internalDomainsConfig puts the blocks together. The console comes first: nginx
// answers a request for a name it does not know, such as the bare address of the
// gateway, with the first block it reads. That used to be the first service, so
// an internal service was open to everyone who reached the gateway.
func internalDomainsConfig(suffixCerts map[string][2]string, serviceBlocks []string) string {
	suffixes := make([]string, 0, len(suffixCerts))
	for suffix := range suffixCerts {
		suffixes = append(suffixes, suffix)
	}
	sort.Strings(suffixes)
	blocks := make([]string, 0, len(suffixes)+len(serviceBlocks))
	for _, suffix := range suffixes {
		blocks = append(blocks, generateDefaultServerBlock(suffix, suffixCerts[suffix][0], suffixCerts[suffix][1]))
	}
	blocks = append(blocks, serviceBlocks...)
	return fmt.Sprintf("# Privycs Internal Domain TLS - Auto-generated\n# Do not edit manually - regenerated on service, DNS settings, or access control changes\n# Services: %d, Suffixes: %d\n\n%s",
		len(serviceBlocks), len(suffixes), strings.Join(blocks, "\n\n"))
}

// installNginxSite writes and enables a site and reloads nginx. If nginx refuses
// it, the version before is put back, or the site is switched off if nginx does
// not accept that one either: a broken file in sites-enabled would make every
// later reload fail and keep nginx, and with it the console, from starting.
func installNginxSite(name, content string) error {
	configPath := filepath.Join(nginxSitesAvail, name)
	enabledPath := filepath.Join(nginxSitesEnabl, name)
	// #nosec G204 -- fixed directory and an internal file name
	previous, readErr := execCommand("sudo", "cat", configPath).Output()

	version, _ := execCommand("sudo", "nginx", "-v").CombinedOutput() // unknown: as for a current one
	if err := writeFileWithSudo(configPath, nginxHTTP2Compat(content, string(version)), 0644); err != nil {
		return fmt.Errorf("failed to write nginx config: %w", err)
	}
	lnArgs := []string{"ln", "-sf", configPath, enabledPath}
	if err := security.ValidateArguments(lnArgs); err != nil {
		return fmt.Errorf("argument validation failed: %w", err)
	}
	if err := execCommand("sudo", lnArgs...).Run(); err != nil { // #nosec G204 -- validated above
		return fmt.Errorf("failed to enable nginx site: %w", err)
	}

	if output, err := testNginxConfig(); err != nil {
		usable := false
		if readErr == nil && len(previous) > 0 {
			if restoreErr := writeFileWithSudo(configPath, string(previous), 0644); restoreErr != nil {
				logger.Error("Web PKI: failed to restore %s: %v", configPath, restoreErr)
			} else {
				again, againErr := testNginxConfig()
				// An error in another file is no reason to switch this site off.
				usable = againErr == nil || !strings.Contains(string(again), name)
			}
		}
		if !usable {
			_ = execCommand("sudo", "rm", "-f", enabledPath).Run() // #nosec G204 -- fixed directory and an internal file name
		}
		return fmt.Errorf("nginx config test failed: %w -- %s", err, string(output))
	}

	// "or-restart": an earlier file may have kept nginx from starting.
	if err := execCommand("sudo", "systemctl", "reload-or-restart", "nginx").Run(); err != nil {
		return fmt.Errorf("failed to reload nginx: %w", err)
	}
	return nil
}

var (
	nginxVersion   = regexp.MustCompile(`nginx/(\d+)\.(\d+)\.(\d+)`)
	nginxHTTP2Line = regexp.MustCompile(`(?m)^[ \t]*http2 on;\n`)
	nginxListenTLS = regexp.MustCompile(`(?m)^([ \t]*listen .*443 ssl);`)
)

// nginxHTTP2Compat replaces "http2 on;", which exists only since nginx 1.25.1, by
// the parameter of the listen line for older versions: Debian 12, Ubuntu 22.04
// and 24.04, RHEL 9. install.sh and update.sh do the same for the console.
func nginxHTTP2Compat(content, version string) string {
	m := nginxVersion.FindStringSubmatch(version)
	if m == nil {
		return content
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch, _ := strconv.Atoi(m[3])
	if major > 1 || major == 1 && (minor > 25 || minor == 25 && patch >= 1) {
		return content
	}
	return nginxListenTLS.ReplaceAllString(nginxHTTP2Line.ReplaceAllString(content, ""), "$1 http2;")
}

// generateServiceServerBlock creates an Nginx server block for a specific service.
// Routes requests for the service's DNS name to its internal_ip:port.
// accessBlock contains optional allow/deny directives from the Access Control Matrix.
func generateServiceServerBlock(svc Service, certPath, keyPath, accessBlock string) string {
	// Determine the upstream scheme based on protocol
	upstreamScheme := "http"
	if svc.Protocol == "https" {
		upstreamScheme = "https"
	}

	// Build the access control section (empty string = no restrictions)
	accessSection := ""
	if accessBlock != "" {
		accessSection = "\n" + accessBlock + "\n"
	}

	upstream := net.JoinHostPort(svc.InternalIP, strconv.Itoa(svc.Port))
	location := fmt.Sprintf(`        proxy_pass %s://%s;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        proxy_buffering off;
        proxy_read_timeout 86400;
        proxy_send_timeout 86400;`, upstreamScheme, upstream)
	if svc.Protocol == "grpc" {
		location = fmt.Sprintf(`        grpc_pass grpcs://%s;
        grpc_set_header Host $host;
        grpc_set_header X-Real-IP $remote_addr;
        grpc_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        grpc_set_header X-Forwarded-Proto $scheme;
        grpc_read_timeout 86400;
        grpc_send_timeout 86400;`, upstream)
	}

	return fmt.Sprintf(`# Service: %s (%s)
server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;
    server_name %s;

    ssl_certificate %s;
    ssl_certificate_key %s;

    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:InternalSSL:10m;
    ssl_session_timeout 10m;

    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains" always;
    add_header X-Content-Type-Options nosniff always;
%s
    location / {
%s
    }
}`, svc.ServiceName, svc.DNSName,
		svc.DNSName,
		certPath, keyPath,
		accessSection,
		location)
}

// generateDefaultServerBlock creates a default catch-all Nginx server block for a domain suffix.
// Serves the Privycs frontend and proxies /api/ and /ws/ to the gateway backend.
// This handles requests to any *.suffix hostname that doesn't match a specific service.
func generateDefaultServerBlock(suffix, certPath, keyPath string) string {
	gwPort := strconv.Itoa(defaultGatewayPort)
	return fmt.Sprintf(`# Default catch-all for *.%s
server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;
    server_name *.%s %s;

    ssl_certificate %s;
    ssl_certificate_key %s;

    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:InternalSSL:10m;
    ssl_session_timeout 10m;

    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains" always;
    add_header X-Frame-Options DENY always;
    add_header X-Content-Type-Options nosniff always;

    # Frontend
    location / {
        root /var/www/html;
        try_files $uri $uri/ /index.html;

        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
            expires 1y;
            add_header Cache-Control "public, immutable";
        }
    }

    # API
    location /api/ {
        proxy_pass http://127.0.0.1:%s;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        proxy_read_timeout 330s;
        proxy_send_timeout 330s;
        proxy_buffering off;
    }

    # WebSocket
    location /ws/ {
        proxy_pass http://127.0.0.1:%s;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 86400;
        proxy_send_timeout 86400;
    }
}`, suffix, suffix, suffix, certPath, keyPath, gwPort, gwPort)
}

// mkdirWithSudo creates a directory with sudo if needed
func mkdirWithSudo(path string) error {
	// #nosec G301 -- general-purpose directory helper; web/PKI paths need 0755 traversal
	if err := os.MkdirAll(path, 0755); err != nil {
		// Try with sudo
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd := execCommand("sudo", "mkdir", "-p", path)
		return cmd.Run()
	}
	return nil
}

// writeFileWithSudo writes a file, falling back to sudo tee if permission denied
func writeFileWithSudo(path, content string, perm os.FileMode) error {
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		// Try with sudo tee
		cmd := execCommand("sudo", "tee", path) // #nosec G204
		cmd.Stdin = strings.NewReader(content)
		cmd.Stdout = nil // suppress tee stdout
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to write %s with sudo: %w", path, err)
		}
		// Set permissions
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		chmodCmd := execCommand("sudo", "chmod", fmt.Sprintf("%o", perm), path)
		_ = chmodCmd.Run() // best effort
	}
	return nil
}

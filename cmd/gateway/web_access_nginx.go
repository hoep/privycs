package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// generateWildcardCertWithGateway generates a wildcard cert using the existing SSL infrastructure.
// Reads Cloudflare credentials from the ssl_configurations DB table (same as /settings/ssl).
func generateWildcardCertWithGateway(g *Gateway, baseDomain string) (certPath, keyPath string, expiry time.Time, err error) {
	// Find the parent domain that has SSL config in the database
	// e.g., for "vpn.privycs.com" try: "vpn.privycs.com", then "privycs.com"
	db := g.connectionPool.GetDB()
	apiToken, email, cfErr := loadCloudflareCredentials(db, baseDomain)
	if cfErr != nil {
		return "", "", time.Time{}, cfErr
	}

	// Write the credentials to the one stable path. certbot records this path in
	// the renewal config and re-reads it at every renewal, so it must not depend
	// on where the binary happens to run from. See cloudflare_credentials.go.
	cloudflareIniPath, writeErr := writeCloudflareCredentials(apiToken)
	if writeErr != nil {
		return "", "", time.Time{}, writeErr
	}

	// Still needed for certbot's own config/work/logs directories below.
	sslConfig := getDefaultSSLConfig()

	logger.Info("[WebAccess] Generating wildcard certificate for *.%s using SSL infrastructure", baseDomain)

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := execCommand("sudo", "certbot", "certonly",
		"--dns-cloudflare",
		"--dns-cloudflare-credentials", cloudflareIniPath,
		// Wildcard: two TXT records land on the same _acme-challenge name and
		// both must be visible. See cloudflare_credentials.go.
		"--dns-cloudflare-propagation-seconds", cloudflareWildcardPropagationSecs,
		"-d", fmt.Sprintf("*.%s", baseDomain),
		"-d", baseDomain,
		"--non-interactive",
		"--agree-tos",
		"--email", email,
		"--config-dir", sslConfig.Certbot.ConfigDir,
		"--work-dir", sslConfig.Certbot.WorkDir,
		"--logs-dir", sslConfig.Certbot.LogsDir,
	)

	output, cmdErr := cmd.CombinedOutput()
	if cmdErr != nil {
		return "", "", time.Time{}, fmt.Errorf("certbot failed: %v\nOutput: %s", cmdErr, string(output))
	}

	logger.Info("[WebAccess] Certbot completed for *.%s", baseDomain)

	certPath = filepath.Join(sslConfig.Certbot.LiveDir, baseDomain, "fullchain.pem")
	keyPath = filepath.Join(sslConfig.Certbot.LiveDir, baseDomain, "privkey.pem")

	if _, statErr := os.Stat(certPath); os.IsNotExist(statErr) {
		return "", "", time.Time{}, fmt.Errorf("certificate file not found at %s", certPath)
	}
	if _, statErr := os.Stat(keyPath); os.IsNotExist(statErr) {
		return "", "", time.Time{}, fmt.Errorf("key file not found at %s", keyPath)
	}

	expiry, err = readCertExpiry(certPath)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("certificate issued, but its expiry could not be read: %w", err)
	}
	return certPath, keyPath, expiry, nil
}

// loadCloudflareCredentials finds Cloudflare API token from ssl_configurations table.
// Tries exact domain match first, then walks up the domain hierarchy.
func loadCloudflareCredentials(db *sql.DB, baseDomain string) (apiToken, email string, err error) {
	// Try domain hierarchy: "vpn.privycs.com" -> "privycs.com"
	parts := strings.Split(baseDomain, ".")
	for i := 0; i < len(parts)-1; i++ {
		candidate := strings.Join(parts[i:], ".")
		var stored string
		var dbEmail string
		queryErr := repository.NewSSLConfigSQL(db).GetCloudflareCredentialsByDomainRow(context.Background(), candidate).Scan(&stored, &dbEmail)

		if queryErr == nil && stored != "" {
			// decodeDNSCredentials accepts both the encrypted value and the
			// legacy plaintext JSON, so a row the backfill has not reached yet
			// still resolves. See dns_credentials.go.
			if creds, derr := decodeDNSCredentials(stored); derr == nil {
				if token := creds["apiToken"]; token != "" {
					logger.Info("[WebAccess] Found Cloudflare credentials from SSL config for domain %s", candidate)
					return token, dbEmail, nil
				}
			} else {
				logger.Warning("[WebAccess] SSL config for %s has unreadable DNS credentials: %v", candidate, derr)
			}
		}
	}

	return "", "", fmt.Errorf("no Cloudflare credentials found in SSL configuration. Configure them under Settings > SSL Configuration first")
}

// readCertExpiry reads the expiry date of a PEM certificate file. Lineages
// under /etc/letsencrypt are root-only, so a file the gateway cannot read is
// read with sudo. Until v0.9.6.33 an unreadable file returned "now + 90
// days", and that invented date was stored and shown.
func readCertExpiry(certPath string) (time.Time, error) {
	// #nosec G304 -- gateway-internal file path, not unsanitized external input
	data, err := os.ReadFile(certPath)
	if err != nil {
		data, err = rootReadFile(certPath)
		if err != nil {
			return time.Time{}, err
		}
	}
	return certNotAfter(data)
}

// generateNginxWebAccessConfig writes an nginx server block for a web access domain
func generateNginxWebAccessConfig(baseDomain, certPath, keyPath string) error {
	// The name goes into a root-written file path and into the config.
	if err := validateWebAccessBaseDomain(baseDomain); err != nil {
		return err
	}
	confName := fmt.Sprintf("web-access-%s.conf", baseDomain)
	confPath := filepath.Join("/etc/nginx/sites-available", confName)
	enabledPath := filepath.Join("/etc/nginx/sites-enabled", confName)

	gatewayPort := os.Getenv("PRIVYCS_GATEWAY_PORT")
	if gatewayPort == "" {
		gatewayPort = strconv.Itoa(defaultGatewayPort)
	}

	config := fmt.Sprintf(`# Web Access reverse proxy for *.%s
# Auto-generated by Privycs - do not edit manually

server {
    listen 443 ssl http2;
    listen [::]:443 ssl http2;
    server_name *.%s;

    ssl_certificate     %s;
    ssl_certificate_key %s;

    ssl_protocols TLSv1.3 TLSv1.2;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;

    # Security headers
    add_header X-Frame-Options SAMEORIGIN always;
    add_header X-Content-Type-Options nosniff always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy strict-origin-when-cross-origin always;
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;

    # CORS for cross-subdomain cookie auth
    add_header Access-Control-Allow-Credentials true always;

    location / {
        proxy_pass http://127.0.0.1:%s;
        proxy_http_version 1.1;

        # WebSocket support. Passes the client's Connection header through;
        # an upgrade map variable would need a map block in nginx.conf, which
        # a standard install does not have, and nginx -t would reject the file.
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $http_connection;

        # Forwarding headers
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # Timeouts
        proxy_connect_timeout 10s;
        proxy_send_timeout 300s;
        proxy_read_timeout 300s;

        # Buffer settings
        proxy_buffering off;
        proxy_request_buffering off;
    }
}
`, baseDomain, baseDomain, certPath, keyPath, gatewayPort)

	// Write config using sudo tee (gateway runs as privycs user, nginx dirs are root-owned)
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	writeCmd := execCommand("sudo", "tee", confPath)
	writeCmd.Stdin = strings.NewReader(config)
	if output, err := writeCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to write nginx config: %v\nOutput: %s", err, string(output))
	}

	// Create symlink in sites-enabled using sudo
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	_ = execCommand("sudo", "rm", "-f", enabledPath).Run()
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	if output, err := execCommand("sudo", "ln", "-s", confPath, enabledPath).CombinedOutput(); err != nil {
		return fmt.Errorf("failed to create symlink: %v\nOutput: %s", err, string(output))
	}

	// Test nginx config using sudo
	testCmd := execCommand("sudo", "nginx", "-t")
	if output, err := testCmd.CombinedOutput(); err != nil {
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		_ = execCommand("sudo", "rm", "-f", enabledPath).Run()
		return fmt.Errorf("nginx config test failed: %v\nOutput: %s", err, string(output))
	}

	// Reload nginx using sudo
	reloadCmd := execCommand("sudo", "systemctl", "reload", "nginx")
	if output, err := reloadCmd.CombinedOutput(); err != nil {
		logger.Info("[WebAccess] Warning: nginx reload failed: %v\nOutput: %s", err, string(output))
	}

	logger.Info("[WebAccess] Nginx config generated and activated for *.%s", baseDomain)
	return nil
}

// removeNginxWebAccessConfig removes the nginx server block for a web access domain
func removeNginxWebAccessConfig(baseDomain string) error {
	// The name goes into root "rm -f" paths.
	if err := validateWebAccessBaseDomain(baseDomain); err != nil {
		return err
	}
	confName := fmt.Sprintf("web-access-%s.conf", baseDomain)
	confPath := filepath.Join("/etc/nginx/sites-available", confName)
	enabledPath := filepath.Join("/etc/nginx/sites-enabled", confName)

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	_ = execCommand("sudo", "rm", "-f", enabledPath).Run()
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	_ = execCommand("sudo", "rm", "-f", confPath).Run()

	// Reload nginx after removing config
	reloadCmd := execCommand("sudo", "systemctl", "reload", "nginx")
	if output, err := reloadCmd.CombinedOutput(); err != nil {
		logger.Info("[WebAccess] Warning: nginx reload after config removal failed: %v\nOutput: %s", err, string(output))
	}

	logger.Info("[WebAccess] Nginx config removed for *.%s", baseDomain)
	return nil
}

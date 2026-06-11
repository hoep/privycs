package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/hoep/privycs/pkg/security"
)

// autoConfigureNginx automatically configures Nginx with SSL termination after certificate generation
func (h *SSLAPIHandler) autoConfigureNginx(domain string) bool {
	logger.Info("Starting automatic Nginx configuration for domain: %s", domain)

	// Load dynamic configuration
	config, err := loadPrivycsConfig()
	if err != nil {
		logger.Info("Failed to load configuration: %v", err)
		return false
	}

	// Step 1: Generate the enhanced Nginx configuration template
	nginxConfig := h.generateNginxConfig(domain, config)

	// Step 2: Write the configuration to sites-available using dynamic path
	configPath := filepath.Join(config.SSL.Nginx.SitesAvailable, domain)
	// Nginx configuration file - owner only, nginx can read via sudo if needed
	if err := os.WriteFile(configPath, []byte(nginxConfig), 0600); err != nil {
		logger.Info("Failed to write Nginx config to %s: %v", configPath, err)
		// Try with sudo
		teeArgs := []string{"tee", configPath}
		if err := security.ValidateArguments(teeArgs); err != nil {
			logger.Info("Argument validation failed: %v", err)
			return false
		}
		cmd := exec.Command("sudo", teeArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
		cmd.Stdin = strings.NewReader(nginxConfig)
		if err := cmd.Run(); err != nil {
			logger.Info("Failed to write Nginx config with sudo: %v", err)
			return false
		}
	}

	// Step 3: Enable the site (create symlink in sites-enabled) using dynamic path
	enabledPath := filepath.Join(config.SSL.Nginx.SitesEnabled, domain)
	lnArgs := []string{"ln", "-sf", configPath, enabledPath}
	if err := security.ValidateArguments(lnArgs); err != nil {
		logger.Info("Argument validation failed: %v", err)
		return false
	}
	cmd := exec.Command("sudo", lnArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	if err := cmd.Run(); err != nil {
		logger.Info("Failed to enable Nginx site: %v", err)
		return false
	}

	// Step 4: Test Nginx configuration
	testArgs := []string{"nginx", "-t"}
	cmd = exec.Command("sudo", testArgs...)
	if err := cmd.Run(); err != nil {
		logger.Info("Nginx configuration test failed: %v", err)
		return false
	}

	// Step 5: Reload Nginx to apply changes
	reloadArgs := []string{"systemctl", "reload", "nginx"}
	cmd = exec.Command("sudo", reloadArgs...)
	if err := cmd.Run(); err != nil {
		logger.Info("Failed to reload Nginx: %v", err)
		return false
	}

	logger.Info("Nginx configuration completed successfully for domain: %s", domain)
	return true
}

// generateNginxConfig creates the enhanced Nginx configuration with subdomain support
func (h *SSLAPIHandler) generateNginxConfig(domain string, config *PrivycsConfig) string {
	appSubdomain := config.SystemConfig.Subdomains.App
	gatewaySubdomain := config.SystemConfig.Subdomains.Gateway

	certPath := filepath.Join(config.SSL.Certbot.LiveDir, domain, "fullchain.pem")
	keyPath := filepath.Join(config.SSL.Certbot.LiveDir, domain, "privkey.pem")

	return fmt.Sprintf(`# %s SSL Termination and Reverse Proxy Configuration
# HTTP to HTTPS redirect
server {
    listen 80;
    server_name %s %s.%s %s.%s *.%s;

    # Always redirect HTTP to HTTPS
    return 301 https://$server_name$request_uri;
}

# HTTPS SSL termination and reverse proxy
# Main Application (%s.%s)
server {
    listen 443 ssl http2;
    server_name %s.%s;

    # SSL Certificate Configuration
    ssl_certificate %s;
    ssl_certificate_key %s;

    # Modern SSL Configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Security Headers
    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains; preload" always;
    add_header X-Frame-Options DENY always;
    add_header X-Content-Type-Options nosniff always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;

    # Frontend Static Files (Vue.js application)
    location / {
        root %s;
        try_files $uri $uri/ /index.html;

        # Cache static assets
        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
            expires 1y;
            add_header Cache-Control "public, immutable";
        }
    }

    # API Reverse Proxy to Gateway
    location /api/ {
        proxy_pass http://%s:%d;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        proxy_buffering off;
    }

    # WebSocket support for real-time features
    location /ws/ {
        proxy_pass http://%s:%d;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 86400;
        proxy_send_timeout 86400;
        proxy_connect_timeout 86400;
    }
}

# Gateway API (%s.%s)
server {
    listen 443 ssl http2;
    server_name %s.%s;

    # SSL Certificate Configuration
    ssl_certificate %s;
    ssl_certificate_key %s;

    # Modern SSL Configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Security Headers for API
    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains; preload" always;
    add_header X-Content-Type-Options nosniff always;
    add_header X-Frame-Options DENY always;

    # CORS Headers for API access
    add_header Access-Control-Allow-Origin https://%s.%s always;
    add_header Access-Control-Allow-Methods "GET, POST, PUT, DELETE, OPTIONS" always;
    add_header Access-Control-Allow-Headers "Authorization, Content-Type, Accept" always;
    add_header Access-Control-Allow-Credentials true always;

    # Handle preflight requests
    location ~ ^/api/ {
        if ($request_method = 'OPTIONS') {
            add_header Access-Control-Allow-Origin https://%s.%s;
            add_header Access-Control-Allow-Methods "GET, POST, PUT, DELETE, OPTIONS";
            add_header Access-Control-Allow-Headers "Authorization, Content-Type, Accept";
            add_header Access-Control-Allow-Credentials true;
            add_header Content-Length 0;
            add_header Content-Type text/plain;
            return 204;
        }

        # Direct API proxy to Gateway
        proxy_pass http://%s:%d;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        proxy_buffering off;
    }

    # WebSocket support for Gateway API
    location /ws/ {
        proxy_pass http://%s:%d;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 86400;
        proxy_send_timeout 86400;
        proxy_connect_timeout 86400;
    }

    # Root redirects to API documentation
    location = / {
        return 301 https://%s.%s/docs;
    }

    # API Documentation
    location /docs {
        return 200 '{"message": "Privycs Gateway API", "version": "v1", "endpoints": "/api/v1/*", "domain": "%s"}';
        add_header Content-Type application/json;
    }
}

# Main Domain (%s) - redirects to app
server {
    listen 443 ssl http2;
    server_name %s;

    # SSL Certificate Configuration
    ssl_certificate %s;
    ssl_certificate_key %s;

    # Modern SSL Configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Redirect to app subdomain
    return 301 https://%s.%s$request_uri;
}

# Fallback for other subdomains
server {
    listen 443 ssl http2;
    server_name *.%s;

    # SSL Certificate Configuration
    ssl_certificate %s;
    ssl_certificate_key %s;

    # Modern SSL Configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Catch-all for undefined subdomains
    location / {
        return 200 '{"error": "Subdomain not configured", "available": ["%s.%s", "%s.%s"], "domain": "%s"}';
        add_header Content-Type application/json;
    }
}`,
		domain, domain, appSubdomain, domain, gatewaySubdomain, domain, domain, // HTTP redirect server_name
		appSubdomain, domain, // app server comment
		appSubdomain, domain, // app server_name
		certPath, keyPath, // app SSL certs
		config.SSL.Frontend.DistPath,                                         // frontend static files path
		config.Services.Proxy.BackendHost, config.Services.Proxy.BackendPort, // API proxy backend
		config.Services.Proxy.BackendHost, config.Services.Proxy.BackendPort, // WebSocket proxy backend
		gatewaySubdomain, domain, // gateway server comment
		gatewaySubdomain, domain, // gateway server_name
		certPath, keyPath, // gateway SSL certs
		appSubdomain, domain, // CORS origin
		appSubdomain, domain, // preflight CORS origin
		config.Services.Proxy.BackendHost, config.Services.Proxy.BackendPort, // gateway API proxy backend
		config.Services.Proxy.BackendHost, config.Services.Proxy.BackendPort, // gateway WebSocket proxy backend
		gatewaySubdomain, domain, // gateway docs redirect
		domain,         // gateway docs domain
		domain, domain, // main domain server
		certPath, keyPath, // main SSL certs
		appSubdomain, domain, // main redirect target
		domain,            // fallback wildcard
		certPath, keyPath, // fallback SSL certs
		appSubdomain, domain, gatewaySubdomain, domain, domain) // fallback content
}

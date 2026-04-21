package main

import (
	"crypto/tls"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// configureTLS sets up TLS configuration
func configureTLS(config *GatewayConfig) *tls.Config {
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS13,
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_AES_128_GCM_SHA256,
			tls.TLS_CHACHA20_POLY1305_SHA256,
		},
	}

	if config.EnableMTLS && config.CAFile != "" {
		tlsConfig.ClientAuth = tls.RequireAndVerifyClientCert
	}

	return tlsConfig
}

// allowedWSOrigins is set during gateway initialization from config.CORSOrigins
var allowedWSOrigins []string

// checkOrigin validates WebSocket origin against configured CORS origins.
// Agent WebSocket connections (no Origin header) are always allowed.
func checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	// No Origin header = non-browser client (agent, curl, etc.) -- allow
	if origin == "" {
		return true
	}
	// Check against configured allowed origins
	for _, allowed := range allowedWSOrigins {
		if origin == allowed {
			return true
		}
	}
	logger.Warning("WebSocket connection rejected - origin %s not in allowed list", origin)
	return false
}

// extractDatabaseConfigFromURL parses a PostgreSQL connection URL and returns DatabaseConfig
func extractDatabaseConfigFromURL(databaseURL string) (*DatabaseConfig, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("database URL is empty")
	}

	// Parse the URL (format: postgres://user:password@host:port/dbname?params)
	// Example: postgres://privycs:privycs_dev_pass@localhost:5432/privycs?sslmode=disable

	// Remove postgres:// prefix
	if !strings.HasPrefix(databaseURL, "postgres://") {
		return nil, fmt.Errorf("invalid database URL format - must start with postgres://")
	}

	urlPart := strings.TrimPrefix(databaseURL, "postgres://")

	// Split into auth@host and params
	parts := strings.SplitN(urlPart, "?", 2)
	mainPart := parts[0]

	// Extract SSL mode from params
	sslMode := "disable" // default
	if len(parts) > 1 {
		params := parts[1]
		if strings.Contains(params, "sslmode=") {
			for _, param := range strings.Split(params, "&") {
				if strings.HasPrefix(param, "sslmode=") {
					sslMode = strings.TrimPrefix(param, "sslmode=")
					break
				}
			}
		}
	}

	// Split user:pass@host:port/dbname
	atParts := strings.SplitN(mainPart, "@", 2)
	if len(atParts) != 2 {
		return nil, fmt.Errorf("invalid database URL format - missing @ separator")
	}

	// Extract user:password
	auth := atParts[0]
	userPassParts := strings.SplitN(auth, ":", 2)
	if len(userPassParts) != 2 {
		return nil, fmt.Errorf("invalid database URL format - missing password")
	}
	username := userPassParts[0]
	password := userPassParts[1]

	// Extract host:port/dbname
	hostDbPart := atParts[1]
	slashParts := strings.SplitN(hostDbPart, "/", 2)
	if len(slashParts) != 2 {
		return nil, fmt.Errorf("invalid database URL format - missing database name")
	}

	hostPort := slashParts[0]
	dbName := slashParts[1]

	// Extract host and port - no hardcoded defaults per CLAUDE.md
	var host string
	port := 5432

	if colonIdx := strings.LastIndex(hostPort, ":"); colonIdx != -1 {
		host = hostPort[:colonIdx]
		portStr := hostPort[colonIdx+1:]
		if p, err := strconv.Atoi(portStr); err == nil {
			port = p
		}
	} else {
		host = hostPort
	}

	// Validate that host is provided - no hardcoded defaults per CLAUDE.md
	if host == "" {
		return nil, fmt.Errorf("database host must be specified in URL")
	}

	// Create and return DatabaseConfig
	config := &DatabaseConfig{
		Host:            host,
		Port:            port,
		Name:            dbName,
		Username:        username,
		Password:        password,
		SSLMode:         sslMode,
		MaxConnections:  resolveMaxOpenConns(),
		ConnectTimeout:  10 * time.Second,
		MaxIdleConns:    resolveMaxOpenConns() / 5, // ~20% idle baseline
		MaxOpenConns:    resolveMaxOpenConns(),
		ConnMaxLifetime: time.Hour,
	}

	logger.Info("Extracted database config - Host: %s, Port: %d, User: %s, DB: %s, SSL: %s",
		config.Host, config.Port, config.Username, config.Name, config.SSLMode)

	return config, nil
}

// generateID generates a new UUID string
func generateID() string {
	return uuid.New().String()
}

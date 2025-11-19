package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// WireGuardConfigGenerator generates WireGuard configuration files for overlay peers
type WireGuardConfigGenerator struct {
	getDB     func() *sql.DB
	configDir string
}

// NewWireGuardConfigGenerator creates a new config generator
func NewWireGuardConfigGenerator(getDB func() *sql.DB) *WireGuardConfigGenerator {
	return &WireGuardConfigGenerator{
		getDB:     getDB,
		configDir: "/etc/wireguard/overlay",
	}
}

// PeerConfig represents a complete peer configuration
type PeerConfig struct {
	PeerID          int
	InterfaceID     int
	InterfaceName   string
	PrivateKey      string
	Address         string
	DNS             string
	MTU             int
	PeerPublicKey   string
	PeerEndpoint    string
	PeerAllowedIPs  string
	PeerKeepalive   int
	CountryCode     string
	Namespace       string
}

// GenerateConfigForPeer generates a WireGuard config file for a specific peer
func (g *WireGuardConfigGenerator) GenerateConfigForPeer(ctx context.Context, peerID int) (string, error) {
	db := g.getDB()

	// Get complete peer configuration from database
	var config PeerConfig
	err := db.QueryRowContext(ctx, `
		SELECT
			p.id,
			p.interface_id,
			i.interface_name,
			i.private_key_encrypted,
			i.address,
			i.dns,
			i.mtu,
			p.public_key,
			p.endpoint,
			p.allowed_ips,
			COALESCE(p.persistent_keepalive, 25),
			COALESCE(p.country_code, ''),
			COALESCE(p.network_namespace, '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
		  AND p.peer_type = 'overlay'
	`, peerID).Scan(
		&config.PeerID,
		&config.InterfaceID,
		&config.InterfaceName,
		&config.PrivateKey,
		&config.Address,
		&config.DNS,
		&config.MTU,
		&config.PeerPublicKey,
		&config.PeerEndpoint,
		&config.PeerAllowedIPs,
		&config.PeerKeepalive,
		&config.CountryCode,
		&config.Namespace,
	)

	if err != nil {
		return "", fmt.Errorf("failed to get peer config: %w", err)
	}

	// Generate config content
	configContent := g.generateConfigContent(&config)

	// Write to file
	configPath, err := g.writeConfigFile(&config, configContent)
	if err != nil {
		return "", fmt.Errorf("failed to write config file: %w", err)
	}

	logger.Info("Generated WireGuard config for peer %d: %s", peerID, configPath)
	return configPath, nil
}

// generateConfigContent creates the WireGuard configuration content
func (g *WireGuardConfigGenerator) generateConfigContent(config *PeerConfig) string {
	var sb strings.Builder

	// [Interface] section
	sb.WriteString("[Interface]\n")
	sb.WriteString(fmt.Sprintf("# Overlay Peer %d (%s)\n", config.PeerID, config.CountryCode))
	sb.WriteString(fmt.Sprintf("# Namespace: %s\n", config.Namespace))
	sb.WriteString(fmt.Sprintf("PrivateKey = %s\n", config.PrivateKey))
	sb.WriteString(fmt.Sprintf("Address = %s\n", config.Address))

	if config.DNS != "" {
		sb.WriteString(fmt.Sprintf("DNS = %s\n", config.DNS))
	}

	if config.MTU > 0 {
		sb.WriteString(fmt.Sprintf("MTU = %d\n", config.MTU))
	}

	sb.WriteString("\n")

	// [Peer] section
	sb.WriteString("[Peer]\n")
	sb.WriteString(fmt.Sprintf("# Endpoint: %s\n", config.PeerEndpoint))
	sb.WriteString(fmt.Sprintf("PublicKey = %s\n", config.PeerPublicKey))

	if config.PeerEndpoint != "" {
		sb.WriteString(fmt.Sprintf("Endpoint = %s\n", config.PeerEndpoint))
	}

	sb.WriteString(fmt.Sprintf("AllowedIPs = %s\n", config.PeerAllowedIPs))

	if config.PeerKeepalive > 0 {
		sb.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", config.PeerKeepalive))
	}

	return sb.String()
}

// writeConfigFile writes the configuration to a file
func (g *WireGuardConfigGenerator) writeConfigFile(config *PeerConfig, content string) (string, error) {
	// Ensure config directory exists
	if err := os.MkdirAll(g.configDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	// Generate filename: overlay-peer{id}.conf
	filename := fmt.Sprintf("overlay-peer%d.conf", config.PeerID)
	configPath := filepath.Join(g.configDir, filename)

	// Write file with restricted permissions
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		return "", fmt.Errorf("failed to write config file: %w", err)
	}

	return configPath, nil
}

// DeleteConfigForPeer removes the config file for a peer
func (g *WireGuardConfigGenerator) DeleteConfigForPeer(peerID int) error {
	filename := fmt.Sprintf("overlay-peer%d.conf", peerID)
	configPath := filepath.Join(g.configDir, filename)

	if err := os.Remove(configPath); err != nil {
		if os.IsNotExist(err) {
			logger.Info("Config file already deleted: %s", configPath)
			return nil
		}
		return fmt.Errorf("failed to delete config file: %w", err)
	}

	logger.Info("Deleted WireGuard config for peer %d", peerID)
	return nil
}

// ListConfigFiles lists all overlay peer config files
func (g *WireGuardConfigGenerator) ListConfigFiles() ([]string, error) {
	if _, err := os.Stat(g.configDir); os.IsNotExist(err) {
		return []string{}, nil
	}

	files, err := os.ReadDir(g.configDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read config directory: %w", err)
	}

	var configs []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".conf") {
			configs = append(configs, filepath.Join(g.configDir, file.Name()))
		}
	}

	return configs, nil
}

// ValidateConfig validates a peer's configuration before generation
func (g *WireGuardConfigGenerator) ValidateConfig(ctx context.Context, peerID int) error {
	db := g.getDB()

	var privateKey, address, publicKey, endpoint string
	err := db.QueryRowContext(ctx, `
		SELECT
			i.private_key_encrypted,
			i.address,
			p.public_key,
			p.endpoint
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID).Scan(&privateKey, &address, &publicKey, &endpoint)

	if err != nil {
		return fmt.Errorf("peer not found: %w", err)
	}

	// Validate required fields
	if privateKey == "" {
		return fmt.Errorf("interface private key is empty")
	}
	if address == "" {
		return fmt.Errorf("interface address is empty")
	}
	if publicKey == "" {
		return fmt.Errorf("peer public key is empty")
	}
	if endpoint == "" {
		return fmt.Errorf("peer endpoint is empty")
	}

	return nil
}

// GenerateAllConfigs generates configs for all overlay peers
func (g *WireGuardConfigGenerator) GenerateAllConfigs(ctx context.Context) ([]string, error) {
	db := g.getDB()

	rows, err := db.QueryContext(ctx, `
		SELECT id FROM wireguard_peers
		WHERE peer_type = 'overlay'
		  AND network_namespace IS NOT NULL
		  AND network_namespace != ''
		ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query peers: %w", err)
	}
	defer rows.Close()

	var configs []string
	var errors []error

	for rows.Next() {
		var peerID int
		if err := rows.Scan(&peerID); err != nil {
			errors = append(errors, fmt.Errorf("peer scan error: %w", err))
			continue
		}

		configPath, err := g.GenerateConfigForPeer(ctx, peerID)
		if err != nil {
			errors = append(errors, fmt.Errorf("peer %d: %w", peerID, err))
			continue
		}

		configs = append(configs, configPath)
	}

	if len(errors) > 0 {
		logger.Error("Generated %d configs with %d errors", len(configs), len(errors))
		for _, err := range errors {
			logger.Error("  - %v", err)
		}
	}

	return configs, nil
}

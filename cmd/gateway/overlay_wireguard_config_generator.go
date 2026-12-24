package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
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
		configDir: "/etc/wireguard", // Store directly in /etc/wireguard for wg-quick compatibility
	}
}

// PeerConfig represents a complete peer configuration
type PeerConfig struct {
	PeerID         int
	InterfaceID    int
	InterfaceName  string
	PrivateKey     string
	Address        string // Interface address (fallback)
	PeerVPNAddress string // Peer's VPN address from provider .conf (preferred)
	DNS            string
	MTU            int
	PeerPublicKey  string
	PeerEndpoint   string
	PeerAllowedIPs string
	PeerKeepalive  int
	CountryCode    string
	Namespace      string
}

// GenerateConfigForPeer generates a WireGuard config file for a specific peer
func (g *WireGuardConfigGenerator) GenerateConfigForPeer(ctx context.Context, peerID int) (string, error) {
	db := g.getDB()

	// Get complete peer configuration from database
	// Uses new interface_role = 'overlay_providers' instead of peer_type
	// IMPORTANT: For VPN provider peers:
	// - Use peer's private_key (from .conf upload) not interface's
	// - Use peer's wg_interface_ip as VPN address (from provider .conf Address field)
	// - AllowedIPs = 0.0.0.0/0 for full tunnel in namespace
	var config PeerConfig
	err := repository.NewOverlayWGConfigSQL(db).GetOverlayPeerConfigRow(ctx, peerID).Scan(
		&config.PeerID,
		&config.InterfaceID,
		&config.InterfaceName,
		&config.PrivateKey,
		&config.PeerVPNAddress,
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

// generateConfigContent creates the WireGuard configuration content. The pure
// text assembly lives in services.BuildOverlayPeerWGConfig; this adapter just
// maps the (DB-loaded) PeerConfig onto the flat service params.
func (g *WireGuardConfigGenerator) generateConfigContent(config *PeerConfig) string {
	return services.BuildOverlayPeerWGConfig(services.OverlayPeerWGParams{
		PeerID:         config.PeerID,
		CountryCode:    config.CountryCode,
		Namespace:      config.Namespace,
		PrivateKey:     config.PrivateKey,
		PeerVPNAddress: config.PeerVPNAddress,
		DNS:            config.DNS,
		MTU:            config.MTU,
		PeerPublicKey:  config.PeerPublicKey,
		PeerEndpoint:   config.PeerEndpoint,
		PeerAllowedIPs: config.PeerAllowedIPs,
		PeerKeepalive:  config.PeerKeepalive,
	})
}

// writeConfigFile writes the configuration to a file
func (g *WireGuardConfigGenerator) writeConfigFile(config *PeerConfig, content string) (string, error) {
	// Ensure config directory exists
	// #nosec G301 -- WireGuard config directory needs 0755 for wg-quick system access
	if err := os.MkdirAll(g.configDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	// Generate filename: ovpeer{id}.conf (no hyphens for wg-quick compatibility)
	filename := fmt.Sprintf("ovpeer%d.conf", config.PeerID)
	configPath := filepath.Join(g.configDir, filename)

	// Write file with restricted permissions
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		return "", fmt.Errorf("failed to write config file: %w", err)
	}

	return configPath, nil
}

// DeleteConfigForPeer removes the config file for a peer
func (g *WireGuardConfigGenerator) DeleteConfigForPeer(peerID int) error {
	filename := fmt.Sprintf("ovpeer%d.conf", peerID)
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
	err := repository.NewOverlayWGConfigSQL(db).GetPeerValidationFieldsRow(ctx, peerID).
		Scan(&privateKey, &address, &publicKey, &endpoint)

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

// GenerateAllConfigs generates configs for all overlay provider peers
func (g *WireGuardConfigGenerator) GenerateAllConfigs(ctx context.Context) ([]string, error) {
	db := g.getDB()

	// Uses new interface_role = 'overlay_providers' instead of peer_type
	rows, err := repository.NewOverlayWGConfigSQL(db).ListOverlayProviderPeerIDsRows(ctx)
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query peers: %w", err)
	}

	if len(errors) > 0 {
		logger.Error("Generated %d configs with %d errors", len(configs), len(errors))
		for _, err := range errors {
			logger.Error("  - %v", err)
		}
	}

	return configs, nil
}

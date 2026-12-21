package config

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// PeerConfigEngine handles peer configuration generation and filesystem persistence
type PeerConfigEngine struct {
	configDir    string
	backupDir    string
	templateDir  string
	mutex        sync.RWMutex
	fileManager  FileManager
	configParser ConfigParser
	validator    *ConfigValidator
}

// WireGuardConfig represents parsed WireGuard configuration
type WireGuardConfig struct {
	Interface WireGuardInterface `json:"interface"`
	Peers     []WireGuardPeer    `json:"peers"`
}

// WireGuardInterface represents WireGuard interface section
type WireGuardInterface struct {
	PrivateKey string   `json:"private_key"`
	Address    []string `json:"address"`
	ListenPort string   `json:"listen_port"`
	DNS        []string `json:"dns"`
	MTU        string   `json:"mtu"`
	Table      string   `json:"table"`
	FwMark     string   `json:"fw_mark,omitempty"`
	PreUp      []string `json:"pre_up"`
	PostUp     []string `json:"post_up"`
	PreDown    []string `json:"pre_down"`
	PostDown   []string `json:"post_down"`

	// AmneziaWG obfuscation. ObfuscationEnabled gates whether the
	// renderer emits AWG fields and (downstream) whether the agent runs
	// awg-quick instead of wg-quick. Obfuscation holds the parameter
	// set; nil for vanilla-WG interfaces.
	ObfuscationEnabled bool                           `json:"obfuscation_enabled,omitempty"`
	Obfuscation        *entities.AWGObfuscationConfig `json:"obfuscation,omitempty"`
}

// WireGuardPeer represents WireGuard peer section
type WireGuardPeer struct {
	PublicKey           string   `json:"public_key"`
	PresharedKey        string   `json:"preshared_key"`
	AllowedIPs          []string `json:"allowed_ips"`
	Endpoint            string   `json:"endpoint"`
	PersistentKeepalive string   `json:"persistent_keepalive"`

	// AmneziaWG per-peer override of Jc/Jmin/Jmax. The peer-config
	// renderer merges this with the interface-wide Obfuscation before
	// emitting the [Interface] block of the peer's downloadable .conf.
	ObfuscationOverrides *entities.AWGPeerObfuscationOverrides `json:"obfuscation_overrides,omitempty"`
}

// OpenVPNConfig represents parsed OpenVPN configuration
type OpenVPNConfig struct {
	Mode         string              `json:"mode"`
	Protocol     string              `json:"protocol"`
	Port         int                 `json:"port"`
	Device       string              `json:"device"`
	CA           string              `json:"ca"`
	Cert         string              `json:"cert"`
	Key          string              `json:"key"`
	DH           string              `json:"dh"`
	Server       string              `json:"server"`
	Routes       []string            `json:"routes"`
	PushRoutes   []string            `json:"push_routes"`
	ClientConfig bool                `json:"client_config"`
	Directives   map[string][]string `json:"directives"`
}

// PeerConfigInfo contains information about a peer configuration
type PeerConfigInfo struct {
	PeerID      string                    `json:"peer_id"`
	InterfaceID string                    `json:"interface_id"`
	ConfigType  entities.VPNInterfaceType `json:"config_type"`
	ConfigPath  string                    `json:"config_path"`
	BackupPath  string                    `json:"backup_path"`
	CreatedAt   time.Time                 `json:"created_at"`
	UpdatedAt   time.Time                 `json:"updated_at"`
	Size        int64                     `json:"size"`
	Checksum    string                    `json:"checksum"`
	QRCode      string                    `json:"qr_code,omitempty"`
}

// NewPeerConfigEngine creates a new peer configuration engine
func NewPeerConfigEngine(configDir, backupDir, templateDir string) *PeerConfigEngine {
	return &PeerConfigEngine{
		configDir:    configDir,
		backupDir:    backupDir,
		templateDir:  templateDir,
		fileManager:  NewDefaultFileManager(),
		configParser: NewDefaultConfigParser(),
		validator:    NewConfigValidator(),
	}
}

// GeneratePeerConfig generates a peer configuration file
func (e *PeerConfigEngine) GeneratePeerConfig(ctx context.Context, iface *entities.VPNInterface, peer *entities.Peer) (*PeerConfigInfo, error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	if err := e.validator.ValidatePeerConfig(peer); err != nil {
		return nil, fmt.Errorf("peer validation failed: %w", err)
	}

	config, err := e.generateConfigByType(iface, peer)
	if err != nil {
		return nil, err
	}

	configInfo := e.createConfigInfo(iface, peer, config)

	if err := e.ensureConfigDirectory(configInfo); err != nil {
		return nil, err
	}

	if err := e.writePeerConfig(configInfo, config); err != nil {
		return nil, fmt.Errorf("failed to write config: %w", err)
	}

	e.addQRCodeIfSupported(iface.Type, config, configInfo)

	return configInfo, nil
}

// generateConfigByType generates configuration based on VPN type
func (e *PeerConfigEngine) generateConfigByType(iface *entities.VPNInterface, peer *entities.Peer) (string, error) {
	switch iface.Type {
	case entities.VPNTypeWireGuard:
		return e.generateWireGuardPeerConfig(iface, peer)
	case entities.VPNTypeOpenVPN:
		return e.generateOpenVPNPeerConfig(iface, peer)
	case entities.VPNTypeIPSec:
		return e.generateIPSecPeerConfig(iface, peer)
	default:
		return "", fmt.Errorf("unsupported VPN type: %s", iface.Type)
	}
}

// createConfigInfo creates the PeerConfigInfo structure
func (e *PeerConfigEngine) createConfigInfo(iface *entities.VPNInterface, peer *entities.Peer, config string) *PeerConfigInfo {
	return &PeerConfigInfo{
		PeerID:      peer.ID,
		InterfaceID: iface.ID,
		ConfigType:  iface.Type,
		ConfigPath:  e.getPeerConfigPath(peer, iface.Type),
		BackupPath:  e.getPeerBackupPath(peer, iface.Type),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Size:        int64(len(config)),
	}
}

// ensureConfigDirectory creates the configuration directory if it doesn't exist
func (e *PeerConfigEngine) ensureConfigDirectory(configInfo *PeerConfigInfo) error {
	configDir := filepath.Dir(configInfo.ConfigPath)
	// G301: Use 0750 (owner+group, no world-read) for security
	if err := e.fileManager.MkdirAll(configDir, 0750); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	return nil
}

// addQRCodeIfSupported generates and adds QR code for supported VPN types
func (e *PeerConfigEngine) addQRCodeIfSupported(vpnType entities.VPNInterfaceType, config string, configInfo *PeerConfigInfo) {
	if vpnType == entities.VPNTypeWireGuard {
		if qrCode, err := e.generateQRCode(config); err == nil {
			configInfo.QRCode = qrCode
		}
	}
}

// UpdatePeerConfig updates an existing peer configuration
func (e *PeerConfigEngine) UpdatePeerConfig(ctx context.Context, iface *entities.VPNInterface, peer *entities.Peer) (*PeerConfigInfo, error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	configPath := e.getPeerConfigPath(peer, iface.Type)
	backupPath := e.getPeerBackupPath(peer, iface.Type)

	// Create backup of existing config
	if e.fileManager.Exists(configPath) {
		if err := e.fileManager.BackupFile(configPath, backupPath); err != nil {
			return nil, fmt.Errorf("failed to backup existing config: %w", err)
		}
	}

	// Generate new configuration
	return e.GeneratePeerConfig(ctx, iface, peer)
}

// DeletePeerConfig removes a peer configuration file
func (e *PeerConfigEngine) DeletePeerConfig(ctx context.Context, peer *entities.Peer, vpnType entities.VPNInterfaceType) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	configPath := e.getPeerConfigPath(peer, vpnType)
	backupPath := e.getPeerBackupPath(peer, vpnType)

	// Create backup before deletion
	if e.fileManager.Exists(configPath) {
		if err := e.fileManager.BackupFile(configPath, backupPath); err != nil {
			return fmt.Errorf("failed to backup config before deletion: %w", err)
		}

		if err := e.fileManager.RemoveFile(configPath); err != nil {
			return fmt.Errorf("failed to remove config file: %w", err)
		}
	}

	return nil
}

// GetPeerConfig retrieves peer configuration information
func (e *PeerConfigEngine) GetPeerConfig(ctx context.Context, peer *entities.Peer, vpnType entities.VPNInterfaceType) (*PeerConfigInfo, error) {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	configPath := e.getPeerConfigPath(peer, vpnType)
	if !e.fileManager.Exists(configPath) {
		return nil, fmt.Errorf("peer config not found: %s", configPath)
	}

	// Read config file to get metadata
	content, err := e.fileManager.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Get file info
	fileInfo, err := os.Stat(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	configInfo := &PeerConfigInfo{
		PeerID:      peer.ID,
		InterfaceID: peer.InterfaceID,
		ConfigType:  vpnType,
		ConfigPath:  configPath,
		BackupPath:  e.getPeerBackupPath(peer, vpnType),
		CreatedAt:   fileInfo.ModTime(),
		UpdatedAt:   fileInfo.ModTime(),
		Size:        fileInfo.Size(),
	}

	// Generate QR code for WireGuard configs
	if vpnType == entities.VPNTypeWireGuard {
		qrCode, err := e.generateQRCode(string(content))
		if err == nil {
			configInfo.QRCode = qrCode
		}
	}

	return configInfo, nil
}

// ListPeerConfigs lists all peer configurations for an interface
func (e *PeerConfigEngine) ListPeerConfigs(ctx context.Context, interfaceID string, vpnType entities.VPNInterfaceType) ([]*PeerConfigInfo, error) {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	configDir := e.getInterfaceConfigDir(interfaceID, vpnType)
	if !e.fileManager.Exists(configDir) {
		return []*PeerConfigInfo{}, nil
	}

	entries, err := os.ReadDir(configDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read config directory: %w", err)
	}

	var configs []*PeerConfigInfo
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".conf") {
			continue
		}

		configPath := filepath.Join(configDir, entry.Name())
		fileInfo, err := entry.Info()
		if err != nil {
			continue
		}

		// Extract peer ID from filename (assumes format: peer-{id}.conf)
		peerID := strings.TrimSuffix(entry.Name(), ".conf")
		peerID = strings.TrimPrefix(peerID, "peer-")

		configInfo := &PeerConfigInfo{
			PeerID:      peerID,
			InterfaceID: interfaceID,
			ConfigType:  vpnType,
			ConfigPath:  configPath,
			BackupPath:  e.getPeerBackupPath(&entities.Peer{ID: peerID, InterfaceID: interfaceID}, vpnType),
			CreatedAt:   fileInfo.ModTime(),
			UpdatedAt:   fileInfo.ModTime(),
			Size:        fileInfo.Size(),
		}

		configs = append(configs, configInfo)
	}

	return configs, nil
}

// Helper methods for configuration generation
func (e *PeerConfigEngine) generateWireGuardPeerConfig(iface *entities.VPNInterface, peer *entities.Peer) (string, error) {
	return e.configParser.GenerateWireGuardPeerConfig(iface, peer)
}

func (e *PeerConfigEngine) generateOpenVPNPeerConfig(iface *entities.VPNInterface, peer *entities.Peer) (string, error) {
	return e.configParser.GenerateOpenVPNPeerConfig(iface, peer)
}

func (e *PeerConfigEngine) generateIPSecPeerConfig(iface *entities.VPNInterface, peer *entities.Peer) (string, error) {
	// IPSec configuration generation would be implemented here
	return "", fmt.Errorf("IPSec peer config generation not yet implemented")
}

// Helper methods for file operations
func (e *PeerConfigEngine) writePeerConfig(configInfo *PeerConfigInfo, config string) error {
	// G306: Use 0600 (owner-only) for security
	return e.fileManager.WriteFile(configInfo.ConfigPath, []byte(config), 0600)
}

func (e *PeerConfigEngine) getPeerConfigPath(peer *entities.Peer, vpnType entities.VPNInterfaceType) string {
	configDir := e.getInterfaceConfigDir(peer.InterfaceID, vpnType)
	filename := fmt.Sprintf("peer-%s.conf", peer.ID)
	return filepath.Join(configDir, filename)
}

func (e *PeerConfigEngine) getPeerBackupPath(peer *entities.Peer, vpnType entities.VPNInterfaceType) string {
	backupDir := e.getInterfaceBackupDir(peer.InterfaceID, vpnType)
	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("peer-%s-%s.conf", peer.ID, timestamp)
	return filepath.Join(backupDir, filename)
}

func (e *PeerConfigEngine) getInterfaceConfigDir(interfaceID string, vpnType entities.VPNInterfaceType) string {
	return filepath.Join(e.configDir, string(vpnType), interfaceID)
}

func (e *PeerConfigEngine) getInterfaceBackupDir(interfaceID string, vpnType entities.VPNInterfaceType) string {
	return filepath.Join(e.backupDir, string(vpnType), interfaceID)
}

func (e *PeerConfigEngine) generateQRCode(config string) (string, error) {
	// QR code generation would be implemented here
	// For now, return a placeholder
	return "qr-code-placeholder", nil
}

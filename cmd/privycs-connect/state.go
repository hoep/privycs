package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// ConnectState holds the persisted enrollment state
type ConnectState struct {
	GatewayURL  string    `json:"gateway_url"`
	AgentID     string    `json:"agent_id"`
	PeerID      int       `json:"peer_id"`
	JWTToken    string    `json:"connect_token"`
	InterfName  string    `json:"interface_name"`
	EnrolledAt  time.Time `json:"enrolled_at"`
	LastConnect time.Time `json:"last_connect,omitempty"`
}

// EnrolledConfig holds the full WireGuard config from enrollment
type EnrolledConfig struct {
	Interface struct {
		PrivateKey string `json:"private_key"`
		Address    string `json:"address"`
		DNS        string `json:"dns"`
		MTU        int    `json:"mtu,omitempty"`
	} `json:"interface"`
	Peer struct {
		PublicKey           string `json:"public_key"`
		PresharedKey        string `json:"preshared_key,omitempty"`
		Endpoint            string `json:"endpoint"`
		AllowedIPs          string `json:"allowed_ips"`
		PersistentKeepalive int    `json:"persistent_keepalive"`
	} `json:"peer"`
	NATTraversal *NATTraversalInfo `json:"nat_traversal,omitempty"`
	Router       *RouterConfig     `json:"router,omitempty"`
}

// stateDir returns the platform-specific state directory.
// On Linux/macOS: uses /etc/privycs/connect/ (system-wide, sudo-safe)
// On Windows: uses %APPDATA%\privycs\ (per-user, admin-safe)
func stateDir() string {
	// Explicit override (ops relocation + hermetic tests). Honored on every platform.
	if d := os.Getenv("PRIVYCS_CONNECT_STATE_DIR"); d != "" {
		return d
	}
	switch runtime.GOOS {
	case "windows":
		appdata := os.Getenv("APPDATA")
		if appdata == "" {
			appdata = filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Roaming")
		}
		return filepath.Join(appdata, "privycs")
	default:
		// Use /etc/privycs/connect/ so enroll (non-root) and up (root/sudo)
		// both access the same state. Falls back to ~/.privycs/ if /etc is not writable.
		sysDir := "/etc/privycs/connect"
		if _, err := os.Stat(sysDir); err == nil {
			return sysDir
		}
		// Try to create it (works if running as root/sudo)
		if err := os.MkdirAll(sysDir, 0700); err == nil {
			return sysDir
		}
		// Fallback: use SUDO_USER's home if running under sudo
		if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
			return filepath.Join("/home", sudoUser, ".privycs")
		}
		home, _ := os.UserHomeDir()
		return filepath.Join(home, ".privycs")
	}
}

// ensureStateDir creates the state directory with appropriate permissions
func ensureStateDir() error {
	dir := stateDir()
	if runtime.GOOS == "windows" {
		return os.MkdirAll(dir, 0700)
	}
	// System dir (/etc/privycs/connect): root-owned, readable by root only
	// Home dir (~/.privycs): user-owned, private
	return os.MkdirAll(dir, 0700)
}

// statePath returns the full path to a file in the state directory
func statePath(filename string) string {
	return filepath.Join(stateDir(), filename)
}

// SaveState writes the enrollment state to disk
func SaveState(s *ConnectState) error {
	if err := ensureStateDir(); err != nil {
		return fmt.Errorf("failed to create state dir: %w", err)
	}
	// #nosec G117 -- the local state file intentionally persists the connect token so the client can reconnect
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(statePath("connect.json"), data, 0600)
}

// LoadState reads the enrollment state from disk
func LoadState() (*ConnectState, error) {
	data, err := os.ReadFile(statePath("connect.json"))
	if err != nil {
		return nil, err
	}
	var s ConnectState
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// SaveEnrolledConfig writes the WireGuard config to disk
func SaveEnrolledConfig(cfg *EnrolledConfig) error {
	if err := ensureStateDir(); err != nil {
		return fmt.Errorf("failed to create state dir: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(statePath("wg-config.json"), data, 0600)
}

// LoadEnrolledConfig reads the WireGuard config from disk
func LoadEnrolledConfig() (*EnrolledConfig, error) {
	data, err := os.ReadFile(statePath("wg-config.json"))
	if err != nil {
		return nil, err
	}
	var cfg EnrolledConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// HasEnrollment returns true if a valid enrollment state exists
func HasEnrollment() bool {
	_, err := os.Stat(statePath("connect.json"))
	return err == nil
}

// ClearState removes all enrollment state
func ClearState() error {
	_ = os.Remove(statePath("connect.json"))
	_ = os.Remove(statePath("wg-config.json"))
	_ = os.Remove(statePath("privycs0.conf"))
	return nil
}

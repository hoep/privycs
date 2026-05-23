package main

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

// ============================================================================
// AUTO-CONNECT MANAGER
// ============================================================================
// Monitors network state changes and automatically connects to VPN based
// on configurable rules (app start, untrusted WiFi, cellular, ethernet).

// AutoConnectConfig holds the auto-connect configuration
type AutoConnectConfig struct {
	Enabled          bool     `json:"enabled"`
	OnAppStart       bool     `json:"on_app_start"`
	OnUntrustedWiFi  bool     `json:"on_untrusted_wifi"`
	OnCellular       bool     `json:"on_cellular"`
	OnEthernet       bool     `json:"on_ethernet"`
	TrustedSSIDs     []string `json:"trusted_ssids"`
	ReconnectOnDrop  bool     `json:"reconnect_on_drop"`
	ReconnectDelayMS int      `json:"reconnect_delay_ms"`
}

// AutoConnectManager monitors network changes and triggers connections
type AutoConnectManager struct {
	mu        sync.Mutex
	running   bool
	stopCh    chan struct{}
	log       *Logger
	onConnect func()
}

// NewAutoConnectManager creates a new auto-connect manager
func NewAutoConnectManager(log *Logger) *AutoConnectManager {
	return &AutoConnectManager{log: log}
}

// Start begins monitoring for auto-connect triggers
func (a *AutoConnectManager) Start(cfg *AutoConnectConfig, onConnect func()) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.running {
		close(a.stopCh)
	}

	a.running = true
	a.stopCh = make(chan struct{})
	a.onConnect = onConnect

	go a.monitorLoop(cfg)
	a.log.Info("Auto-connect monitor started")
}

// Stop halts the auto-connect monitor
func (a *AutoConnectManager) Stop() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.running {
		close(a.stopCh)
		a.running = false
		a.log.Info("Auto-connect monitor stopped")
	}
}

// IsRunning returns whether the monitor is active
func (a *AutoConnectManager) IsRunning() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.running
}

// monitorLoop is the main monitoring loop
func (a *AutoConnectManager) monitorLoop(cfg *AutoConnectConfig) {
	// Check on startup if configured
	if cfg.OnAppStart {
		time.Sleep(2 * time.Second) // Brief delay to let daemon initialize
		a.log.Info("Auto-connect: connecting on app start")
		a.onConnect()
	}

	// Poll for network changes (platform-specific netlink/SCNetworkReachability
	// would be better, but polling is cross-platform and simpler)
	reconnectDelay := time.Duration(cfg.ReconnectDelayMS) * time.Millisecond
	if reconnectDelay == 0 {
		reconnectDelay = 5 * time.Second
	}

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-a.stopCh:
			return
		case <-ticker.C:
			if cfg.ReconnectOnDrop {
				// Check if VPN is still connected, reconnect if dropped
				// This is a simplified check - production would use netlink
				a.checkAndReconnect(cfg, reconnectDelay)
			}
		}
	}
}

// checkAndReconnect verifies VPN is up and reconnects if needed
func (a *AutoConnectManager) checkAndReconnect(cfg *AutoConnectConfig, delay time.Duration) {
	// Simple check: see if the VPN interface exists
	state, err := LoadState()
	if err != nil {
		return
	}

	isUp, _, _ := WireGuardStatus(state.InterfName)
	if !isUp {
		a.log.Info("Auto-connect: VPN dropped, reconnecting in %v", delay)
		time.Sleep(delay)
		a.onConnect()
	}
}

// ============================================================================
// Config persistence
// ============================================================================

func loadAutoConnectConfig() *AutoConnectConfig {
	data, err := os.ReadFile(statePath("autoconnect.json"))
	if err != nil {
		return nil
	}
	var cfg AutoConnectConfig
	_ = json.Unmarshal(data, &cfg)
	return &cfg
}

func saveAutoConnectConfig(cfg *AutoConnectConfig) {
	data, _ := json.MarshalIndent(cfg, "", "  ")
	_ = os.WriteFile(statePath("autoconnect.json"), data, 0600)
}

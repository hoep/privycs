package main

import (
	"log"
	"sync"
)

// AutoConnectManager monitors network changes and auto-connects VPN
type AutoConnectManager struct {
	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
}

// NewAutoConnectManager creates a new auto-connect manager
func NewAutoConnectManager() *AutoConnectManager {
	return &AutoConnectManager{}
}

// IsRunning returns whether auto-connect is active
func (ac *AutoConnectManager) IsRunning() bool {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	return ac.running
}

// Start begins monitoring for auto-connect triggers
func (ac *AutoConnectManager) Start(connectFn func()) {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	if ac.running {
		return
	}

	ac.stopCh = make(chan struct{})
	ac.running = true
	log.Println("Auto-connect monitoring started")

	// TODO: implement platform-specific network monitoring
	// Linux: netlink socket
	// macOS: SCNetworkReachability
	// Windows: NotifyIpInterfaceChange
}

// Stop ends auto-connect monitoring
func (ac *AutoConnectManager) Stop() {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	if !ac.running {
		return
	}

	close(ac.stopCh)
	ac.running = false
	log.Println("Auto-connect monitoring stopped")
}

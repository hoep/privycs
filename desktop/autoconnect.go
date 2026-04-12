package main

import (
	"log"
	"sync"
	"time"
)

// AutoConnectManager handles auto-connect on app start.
// When enabled, it connects to the last active VPN connection after the app starts.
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

// Start begins auto-connect on start: waits briefly then calls connectFn
// if the VPN is not already connected.
func (ac *AutoConnectManager) Start(connectFn func(), isConnectedFn func() bool) {
	ac.mu.Lock()
	defer ac.mu.Unlock()

	if ac.running {
		return
	}

	ac.stopCh = make(chan struct{})
	ac.running = true
	log.Println("Auto-connect: enabled, will connect after startup")

	go func() {
		// Wait for app initialization to complete
		select {
		case <-time.After(3 * time.Second):
		case <-ac.stopCh:
			return
		}

		// Check if already connected (e.g. tunnel survived app restart)
		if isConnectedFn() {
			log.Println("Auto-connect: already connected, skipping")
			return
		}

		log.Println("Auto-connect: triggering connection")
		connectFn()
	}()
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
	log.Println("Auto-connect: stopped")
}

package main

import (
	"log"
	"time"
)

// NewWebSocketAgent creates a new WebSocket agent
func NewWebSocketAgent(config *GatewayClientConfig) *WebSocketAgent {
	agent := &WebSocketAgent{
		config:      config,
		reconnectCh: make(chan bool),
		stopCh:      make(chan bool),
		metricsCh:   make(chan interface{}, 100),
		statusCh:    make(chan interface{}, 10),
		runtimeConfig: &AgentRuntimeConfig{
			// Defaults until Gateway sends actual config
			MetricsCollectionInterval:  2 * time.Second,
			WireguardMonitorInterval:   2 * time.Second,
			CrowdSecReportInterval:     5 * time.Minute,
			FirewallDriftCheckInterval: 30 * time.Second,
		},
	}

	// Initialize whitelist file watcher for bidirectional sync
	agent.whitelistFileWatcher = NewWhitelistFileWatcher(agent)

	// Initialize Enterprise Command & Control handler (Task 6.1)
	agent.commandHandler = NewCommandHandler(agent)
	agent.startTime = time.Now()
	log.Printf("[Agent] Command handler initialized for Enterprise C&C")

	return agent
}

// GetMetricsCollectionInterval returns the configured metrics collection interval
func (w *WebSocketAgent) GetMetricsCollectionInterval() time.Duration {
	w.runtimeConfigMutex.RLock()
	defer w.runtimeConfigMutex.RUnlock()
	if w.runtimeConfig == nil {
		return 2 * time.Second // Fallback
	}
	return w.runtimeConfig.MetricsCollectionInterval
}

// GetWireguardMonitorInterval returns the configured WireGuard monitor interval
func (w *WebSocketAgent) GetWireguardMonitorInterval() time.Duration {
	w.runtimeConfigMutex.RLock()
	defer w.runtimeConfigMutex.RUnlock()
	if w.runtimeConfig == nil {
		return 2 * time.Second // Fallback
	}
	return w.runtimeConfig.WireguardMonitorInterval
}

// GetCrowdSecReportInterval returns the configured CrowdSec reporting interval
func (w *WebSocketAgent) GetCrowdSecReportInterval() time.Duration {
	w.runtimeConfigMutex.RLock()
	defer w.runtimeConfigMutex.RUnlock()
	if w.runtimeConfig == nil {
		return 5 * time.Minute // Fallback
	}
	return w.runtimeConfig.CrowdSecReportInterval
}

// GetFirewallDriftCheckInterval returns the configured firewall drift check interval
func (w *WebSocketAgent) GetFirewallDriftCheckInterval() time.Duration {
	w.runtimeConfigMutex.RLock()
	defer w.runtimeConfigMutex.RUnlock()
	if w.runtimeConfig == nil {
		return 30 * time.Second // Fallback
	}
	return w.runtimeConfig.FirewallDriftCheckInterval
}

// UpdateRuntimeConfig updates the agent's runtime configuration from Gateway
func (w *WebSocketAgent) UpdateRuntimeConfig(metricsInterval, wireguardInterval, crowdsecInterval, firewallInterval time.Duration) {
	w.runtimeConfigMutex.Lock()
	oldCrowdSecInterval := time.Duration(0)
	oldWireguardInterval := time.Duration(0)
	oldMetricsInterval := time.Duration(0)
	if w.runtimeConfig != nil {
		oldCrowdSecInterval = w.runtimeConfig.CrowdSecReportInterval
		oldWireguardInterval = w.runtimeConfig.WireguardMonitorInterval
		oldMetricsInterval = w.runtimeConfig.MetricsCollectionInterval
	}

	if w.runtimeConfig == nil {
		w.runtimeConfig = &AgentRuntimeConfig{}
	}

	w.runtimeConfig.MetricsCollectionInterval = metricsInterval
	w.runtimeConfig.WireguardMonitorInterval = wireguardInterval
	w.runtimeConfig.CrowdSecReportInterval = crowdsecInterval
	w.runtimeConfig.FirewallDriftCheckInterval = firewallInterval
	w.runtimeConfigMutex.Unlock()

	log.Printf("[INFO] Runtime config updated: Metrics=%v, WireGuard=%v, CrowdSec=%v, Firewall=%v",
		metricsInterval, wireguardInterval, crowdsecInterval, firewallInterval)

	// Notify metrics collector if System metrics interval changed
	if w.metricsCollector != nil && metricsInterval != oldMetricsInterval {
		log.Printf("[INFO] Notifying metrics collector of System interval change: %v -> %v", oldMetricsInterval, metricsInterval)
		w.metricsCollector.UpdateSystemInterval(metricsInterval)
	}

	// Notify CrowdSec reporter if interval changed
	log.Printf("[DEBUG] Checking CrowdSec reporter notification: reporter=%v, oldInterval=%v, newInterval=%v", w.crowdsecReporter != nil, oldCrowdSecInterval, crowdsecInterval)
	if w.crowdsecReporter != nil && crowdsecInterval != oldCrowdSecInterval {
		log.Printf("[INFO] Notifying CrowdSec reporter of interval change: %v -> %v", oldCrowdSecInterval, crowdsecInterval)
		w.crowdsecReporter.UpdateInterval(crowdsecInterval)
	} else if w.crowdsecReporter == nil {
		log.Printf("[DEBUG] CrowdSec reporter is nil, cannot notify")
	} else if crowdsecInterval == oldCrowdSecInterval {
		log.Printf("[DEBUG] CrowdSec interval unchanged (%v), no notification needed", crowdsecInterval)
	}

	// Notify metrics collector if WireGuard interval changed
	log.Printf("[DEBUG] Checking metrics collector notification: collector=%v, oldInterval=%v, newInterval=%v", w.metricsCollector != nil, oldWireguardInterval, wireguardInterval)
	if w.metricsCollector != nil && wireguardInterval != oldWireguardInterval {
		log.Printf("[INFO] Notifying metrics collector of WireGuard interval change: %v -> %v", oldWireguardInterval, wireguardInterval)
		w.metricsCollector.UpdateVPNInterval(wireguardInterval)
	} else if w.metricsCollector == nil {
		log.Printf("[DEBUG] Metrics collector is nil, cannot notify")
	} else if wireguardInterval == oldWireguardInterval {
		log.Printf("[DEBUG] WireGuard interval unchanged (%v), no notification needed", wireguardInterval)
	}
}

// Start starts the WebSocket agent
func (w *WebSocketAgent) Start() error {
	// log.Printf("Starting WebSocket agent for gateway connection")

	// Start connection manager
	go w.connectionManager()

	// Start metrics sender
	go w.metricsSender()

	// Start heartbeat
	go w.heartbeatSender()

	// Start firewall drift detection with runtime config interval
	go w.startFirewallMonitoring(w.GetFirewallDriftCheckInterval())

	// Start whitelist file watcher for bidirectional sync
	if w.whitelistFileWatcher != nil {
		if err := w.whitelistFileWatcher.Start(); err != nil {
			log.Printf("[AGENT] Failed to start whitelist file watcher: %v", err)
			// Don't fail agent startup - file watcher is optional
		} else {
			log.Printf("[AGENT] Whitelist file watcher started successfully")
		}
	}

	// Try initial connection, but don't fail if it doesn't work - let reconnect handle it
	if err := w.connect(); err != nil {
		// log.Printf("Initial connection failed: %v - will retry via reconnect mechanism", err)
		go func() {
			w.reconnectCh <- true
		}()
	}

	return nil
}

// Stop stops the WebSocket agent
func (w *WebSocketAgent) Stop() error {
	// log.Println("Stopping WebSocket agent...")

	close(w.stopCh)

	// Stop whitelist file watcher
	if w.whitelistFileWatcher != nil {
		w.whitelistFileWatcher.Stop()
	}

	w.mutex.Lock()
	if w.conn != nil {
		if err := w.conn.Close(); err != nil {
			log.Printf("Failed to close connection: %v", err)
		}
	}
	w.mutex.Unlock()

	return nil
}

package main

// NewWebSocketAgent creates a new WebSocket agent
func NewWebSocketAgent(config *GatewayClientConfig) *WebSocketAgent {
	return &WebSocketAgent{
		config:      config,
		reconnectCh: make(chan bool),
		stopCh:      make(chan bool),
		metricsCh:   make(chan interface{}, 100),
		statusCh:    make(chan interface{}, 10),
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

	// Start firewall drift detection
	go w.startFirewallMonitoring()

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

	w.mutex.Lock()
	if w.conn != nil {
		w.conn.Close()
	}
	w.mutex.Unlock()

	return nil
}

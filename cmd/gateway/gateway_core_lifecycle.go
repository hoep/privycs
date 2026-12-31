package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// flushMetrics writes metrics to database via batcher for efficiency
func (g *Gateway) flushMetrics(agentID string, metrics []GatewayMessage) {
	if len(metrics) == 0 {
		return
	}

	// Skip database writes if database is not available
	if g.dbManager == nil {
		logger.Info("Database not available, skipping metrics storage for agent %s", agentID)
		return
	}

	// Use metrics batcher for efficient batched writes under high load
	if g.metricsBatcher != nil {
		g.metricsBatcher.AddMetrics(agentID, metrics)
		return
	}

	// Fallback to synchronous writes if batcher not available
	// Separate metrics by type
	var networkMetrics, systemMetrics, vpnMetrics, healthMetrics []GatewayMessage
	for _, m := range metrics {
		switch m.Data["metric_type"] {
		case "network":
			networkMetrics = append(networkMetrics, m)
		case "system":
			systemMetrics = append(systemMetrics, m)
		case "health_status":
			healthMetrics = append(healthMetrics, m)
		case "agent_metrics":
			// Consolidated metrics - only send to writers that have relevant data
			if m.Data["system"] != nil {
				systemMetrics = append(systemMetrics, m)
			}
			if m.Data["network"] != nil {
				networkMetrics = append(networkMetrics, m)
			}
			if m.Data["vpn"] != nil {
				vpnMetrics = append(vpnMetrics, m)
			}
		case "vpn", "":
			// Legacy VPN metrics or empty type
			vpnMetrics = append(vpnMetrics, m)
		default:
			// Unknown type - treat as VPN metrics (backward compatibility)
			vpnMetrics = append(vpnMetrics, m)
		}
	}

	// Write to database - each writer handles both legacy and nested formats
	if err := g.dbManager.WriteNetworkMetrics(agentID, networkMetrics); err != nil {
		logger.Info("Failed to write network metrics: %v", err)
	}
	if err := g.dbManager.WriteSystemMetrics(agentID, systemMetrics); err != nil {
		logger.Info("Failed to write system metrics: %v", err)
	}
	if err := g.dbManager.WriteVPNMetrics(agentID, vpnMetrics); err != nil {
		logger.Info("Failed to write VPN metrics: %v", err)
	}
	if err := g.dbManager.WriteHealthStatus(agentID, healthMetrics); err != nil {
		logger.Info("Failed to write health status: %v", err)
	}
}

// Stop gracefully stops the gateway
func (g *Gateway) Stop() error {

	// Stop Round-Robin Rotation Worker
	if g.roundRobinWorker != nil {
		g.roundRobinWorker.Stop()
		logger.Info("Round-Robin rotation worker stopped")
	}

	// Take no new agent connections: agents reconnect as soon as they are
	// closed below, and would otherwise be handled by the stopping process.
	g.agentConns.stopAccepting()

	// Stop the HTTP server alongside: requests waiting for an agent end when
	// the agents are closed, and all of them still need the database.
	httpDone := g.shutdownHTTPServer(10 * time.Second)

	// A change on its way to a site gets its answer and is saved.
	var httpErr error
	httpEnded := false
	select {
	case httpErr = <-httpDone:
		httpEnded = true
	case <-time.After(finishRequestsTimeout):
	}

	// Close all agent connections
	g.agentsMutex.Lock()
	for _, agent := range g.agents {
		metrics := agent.GetAndClearMetrics()
		g.flushMetrics(agent.ID, metrics)
		agent.Close()
	}
	g.agentsMutex.Unlock()
	if left := g.agentConns.wait(agentTeardownTimeout); left > 0 {
		logger.Warning("%d agent connection(s) did not finish their teardown within %v", left, agentTeardownTimeout)
	}

	// Signal shutdown to auth maintenance scheduler
	close(g.shutdownCh)

	// Stop DirectHealthChecker
	if g.directHealthChecker != nil {
		g.directHealthChecker.Stop()
		logger.Info("DirectHealthChecker stopped")
	}

	// Stop ExitRecoveryWorker
	if providerCatalog != nil {
		providerCatalog.Stop()
	}
	if g.exitRecoveryWorker != nil {
		g.exitRecoveryWorker.Stop()
		logger.Info("ExitRecoveryWorker stopped")
	}

	// Stop service discovery health check scheduler
	if g.serviceHealthScheduler != nil {
		g.serviceHealthScheduler.Stop()
		logger.Info("ServiceHealthScheduler stopped")
	}

	// Stop PeerStatusManager
	if g.peerStatusManager != nil {
		g.peerStatusManager.Stop()
		logger.Info("PeerStatusManager stopped")
	}

	// Close the database last: everything above may still write to it.
	if !httpEnded {
		httpErr = <-httpDone
	}
	if g.dbManager != nil {
		_ = g.dbManager.Close()
	}

	return httpErr
}

// finishRequestsTimeout is how long Stop lets running requests finish before it
// closes the agent connections.
const finishRequestsTimeout = 5 * time.Second

// agentTeardownTimeout bounds how long Stop waits for closed agent connections
// to record their disconnect. With the HTTP shutdown running in parallel, Stop
// stays below the 30 s systemd allows.
const agentTeardownTimeout = 10 * time.Second

// shutdownHTTPServer stops the HTTP server in the background and delivers the
// result on the returned channel.
func (g *Gateway) shutdownHTTPServer(timeout time.Duration) <-chan error {
	done := make(chan error, 1)
	if g.httpServer == nil {
		done <- nil
		return done
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		done <- g.httpServer.Shutdown(ctx)
	}()
	return done
}

// startHTTPServer configures and starts the HTTP/HTTPS server
func (g *Gateway) startHTTPServer(handler http.Handler) error {
	// Configure HTTPS server
	g.httpServer = &http.Server{
		Addr:        fmt.Sprintf("%s:%d", g.config.Host, g.config.Port),
		Handler:     handler,
		TLSConfig:   g.tlsConfig,
		ReadTimeout: 30 * time.Second,
		// Handlers wait up to 300 s for a site (certificate generation,
		// overlay activation). At 60 s the server dropped such responses
		// and nginx answered "502 Bad Gateway" although the gateway had an
		// answer. Kept below nginx's /api/ read timeout (330 s) so the
		// gateway's own answer, or its 504, always reaches the client. Only
		// nginx on this host reads from this server, so a slow reader
		// cannot hold it.
		WriteTimeout: gatewayWriteTimeout,
		IdleTimeout:  60 * time.Second,
	}

	// Start SystemMetricsChecker for local Privycs server metrics
	if err := g.systemMetricsChecker.Start(); err != nil {
		logger.Warning("Failed to start SystemMetricsChecker: %v", err)
	}

	// Start LatencyMonitor for network latency monitoring
	if err := g.latencyMonitor.Start(); err != nil {
		logger.Warning("Failed to start LatencyMonitor: %v", err)
	}

	// Start Round-Robin Rotation Worker for automatic exit rotation
	if g.roundRobinWorker != nil {
		g.roundRobinWorker.Start()
		logger.Info("Round-Robin rotation worker started")
	}

	// Start HTTP server
	logger.Info("Starting HTTP server on %s:%d (TLS: %v)", g.config.Host, g.config.Port, g.config.TLSEnabled)

	if g.config.TLSEnabled {
		logger.Info("Starting HTTPS server with cert: %s, key: %s", g.config.CertFile, g.config.KeyFile)
		return g.httpServer.ListenAndServeTLS(g.config.CertFile, g.config.KeyFile)
	} else {
		logger.Info("Starting HTTP server on http://%s:%d", g.config.Host, g.config.Port)
		return g.httpServer.ListenAndServe()
	}
}

// gatewayWriteTimeout is the HTTP server's write budget: above the longest
// handler wait for a site (300 s), below nginx's /api/ read timeout (330 s).
const gatewayWriteTimeout = 320 * time.Second

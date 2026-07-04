package main

import (
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// PeerTrafficData holds peer traffic metrics parameters
type PeerTrafficData struct {
	AgentID       string
	InterfaceName string
	PeerPublicKey string
	RxBytes       int64
	TxBytes       int64
	ConnectedIP   string
	LastHandshake *time.Time
	IsConnected   bool
	Timestamp     time.Time
}

// MetricsBatch represents a batch of metrics for efficient DB writes
type MetricsBatch struct {
	AgentID            string
	NetworkMetrics     []GatewayMessage
	SystemMetrics      []GatewayMessage
	VPNMetrics         []GatewayMessage
	HealthMetrics      []GatewayMessage
	PeerTrafficMetrics []PeerTrafficData
	Timestamp          time.Time
}

// MetricsBatcher batches all metrics types to reduce database contention
type MetricsBatcher struct {
	gateway       *Gateway
	metricsQueue  chan *MetricsBatch
	batchSize     int
	flushInterval time.Duration
	shutdownCh    chan struct{}
	wg            sync.WaitGroup
}

// NewMetricsBatcher creates a new metrics batcher
func NewMetricsBatcher(gateway *Gateway, batchSize int, flushInterval time.Duration) *MetricsBatcher {
	return &MetricsBatcher{
		gateway:       gateway,
		metricsQueue:  make(chan *MetricsBatch, 50000), // Large buffer for high-load bursts (each entry is small; ~ a few MB)
		batchSize:     batchSize,
		flushInterval: flushInterval,
		shutdownCh:    make(chan struct{}),
	}
}

// Start starts the batch processor
func (b *MetricsBatcher) Start() {
	b.wg.Add(1)
	go b.processBatches()
	logger.Info("MetricsBatcher started (batch_size=%d, flush_interval=%v)", b.batchSize, b.flushInterval)
}

// Stop stops the batch processor and flushes remaining metrics
func (b *MetricsBatcher) Stop() {
	close(b.shutdownCh)
	b.wg.Wait()
	logger.Info("MetricsBatcher stopped")
}

// AddMetrics adds metrics to the batch queue
func (b *MetricsBatcher) AddMetrics(agentID string, metrics []GatewayMessage) {
	if len(metrics) == 0 {
		return
	}

	// Separate metrics by type
	batch := &MetricsBatch{
		AgentID:        agentID,
		NetworkMetrics: make([]GatewayMessage, 0),
		SystemMetrics:  make([]GatewayMessage, 0),
		VPNMetrics:     make([]GatewayMessage, 0),
		HealthMetrics:  make([]GatewayMessage, 0),
		Timestamp:      time.Now(),
	}

	for _, m := range metrics {
		switch m.Data["metric_type"] {
		case "network":
			batch.NetworkMetrics = append(batch.NetworkMetrics, m)
		case "system":
			batch.SystemMetrics = append(batch.SystemMetrics, m)
		case "health_status":
			batch.HealthMetrics = append(batch.HealthMetrics, m)
		case "agent_metrics":
			// Consolidated metrics - only send to writers that have relevant data
			if m.Data["system"] != nil {
				batch.SystemMetrics = append(batch.SystemMetrics, m)
			}
			if m.Data["network"] != nil {
				batch.NetworkMetrics = append(batch.NetworkMetrics, m)
			}
			if m.Data["vpn"] != nil {
				batch.VPNMetrics = append(batch.VPNMetrics, m)
			}
		case "vpn", "":
			batch.VPNMetrics = append(batch.VPNMetrics, m)
		default:
			batch.VPNMetrics = append(batch.VPNMetrics, m)
		}
	}

	select {
	case b.metricsQueue <- batch:
		// Batch enqueued successfully
	default:
		// Queue full - log warning
		logger.Warning("MetricsBatcher queue full (buffer: 10000), dropping %d metrics for agent %s",
			len(metrics), agentID)
	}
}

// AddPeerTraffic adds peer traffic metrics to the batch queue
func (b *MetricsBatcher) AddPeerTraffic(trafficData *PeerTrafficData) {
	if trafficData == nil {
		return
	}

	// Create batch with single peer traffic metric
	batch := &MetricsBatch{
		AgentID:            trafficData.AgentID,
		NetworkMetrics:     make([]GatewayMessage, 0),
		SystemMetrics:      make([]GatewayMessage, 0),
		VPNMetrics:         make([]GatewayMessage, 0),
		HealthMetrics:      make([]GatewayMessage, 0),
		PeerTrafficMetrics: []PeerTrafficData{*trafficData},
		Timestamp:          time.Now(),
	}

	select {
	case b.metricsQueue <- batch:
		// Batch enqueued successfully
	default:
		// Queue full - log warning
		logger.Warning("MetricsBatcher queue full (buffer: 10000), dropping peer traffic for agent %s, peer %s",
			trafficData.AgentID, trafficData.PeerPublicKey)
	}
}

// processBatches processes metrics in batches
func (b *MetricsBatcher) processBatches() {
	defer b.wg.Done()

	ticker := time.NewTicker(b.flushInterval)
	defer ticker.Stop()

	// Accumulator for batching multiple agent metrics together
	networkBatches := make(map[string][]GatewayMessage)
	systemBatches := make(map[string][]GatewayMessage)
	vpnBatches := make(map[string][]GatewayMessage)
	healthBatches := make(map[string][]GatewayMessage)
	peerTrafficBatches := make(map[string][]PeerTrafficData)
	batchCount := 0

	for {
		select {
		case batch := <-b.metricsQueue:
			// Accumulate metrics by agent
			if len(batch.NetworkMetrics) > 0 {
				networkBatches[batch.AgentID] = append(networkBatches[batch.AgentID], batch.NetworkMetrics...)
			}
			if len(batch.SystemMetrics) > 0 {
				systemBatches[batch.AgentID] = append(systemBatches[batch.AgentID], batch.SystemMetrics...)
			}
			if len(batch.VPNMetrics) > 0 {
				vpnBatches[batch.AgentID] = append(vpnBatches[batch.AgentID], batch.VPNMetrics...)
			}
			if len(batch.HealthMetrics) > 0 {
				healthBatches[batch.AgentID] = append(healthBatches[batch.AgentID], batch.HealthMetrics...)
			}
			if len(batch.PeerTrafficMetrics) > 0 {
				peerTrafficBatches[batch.AgentID] = append(peerTrafficBatches[batch.AgentID], batch.PeerTrafficMetrics...)
			}
			batchCount++

			// Flush if we've accumulated enough batches
			if batchCount >= b.batchSize {
				b.flushAccumulatedBatches(networkBatches, systemBatches, vpnBatches, healthBatches, peerTrafficBatches)
				// Clear accumulators
				networkBatches = make(map[string][]GatewayMessage)
				systemBatches = make(map[string][]GatewayMessage)
				vpnBatches = make(map[string][]GatewayMessage)
				healthBatches = make(map[string][]GatewayMessage)
				peerTrafficBatches = make(map[string][]PeerTrafficData)
				batchCount = 0
			}

		case <-ticker.C:
			// Periodic flush
			if batchCount > 0 {
				b.flushAccumulatedBatches(networkBatches, systemBatches, vpnBatches, healthBatches, peerTrafficBatches)
				// Clear accumulators
				networkBatches = make(map[string][]GatewayMessage)
				systemBatches = make(map[string][]GatewayMessage)
				vpnBatches = make(map[string][]GatewayMessage)
				healthBatches = make(map[string][]GatewayMessage)
				peerTrafficBatches = make(map[string][]PeerTrafficData)
				batchCount = 0
			}

		case <-b.shutdownCh:
			// Shutdown - flush remaining metrics
			if batchCount > 0 {
				b.flushAccumulatedBatches(networkBatches, systemBatches, vpnBatches, healthBatches, peerTrafficBatches)
			}
			// Drain remaining queue
			for {
				select {
				case batch := <-b.metricsQueue:
					// Quick flush remaining
					if len(batch.NetworkMetrics) > 0 {
						_ = b.gateway.dbManager.WriteNetworkMetrics(batch.AgentID, batch.NetworkMetrics)
					}
					if len(batch.SystemMetrics) > 0 {
						_ = b.gateway.dbManager.WriteSystemMetrics(batch.AgentID, batch.SystemMetrics)
					}
					if len(batch.VPNMetrics) > 0 {
						_ = b.gateway.dbManager.WriteVPNMetrics(batch.AgentID, batch.VPNMetrics)
					}
					if len(batch.HealthMetrics) > 0 {
						_ = b.gateway.dbManager.WriteHealthStatus(batch.AgentID, batch.HealthMetrics)
					}
					if len(batch.PeerTrafficMetrics) > 0 {
						// Write peer traffic metrics individually during shutdown
						for _, traffic := range batch.PeerTrafficMetrics {
							_ = b.gateway.dbManager.StorePeerTrafficMetrics(
								traffic.AgentID,
								traffic.InterfaceName,
								traffic.PeerPublicKey,
								traffic.RxBytes,
								traffic.TxBytes,
								traffic.ConnectedIP,
								traffic.LastHandshake,
								traffic.IsConnected,
								traffic.Timestamp,
							)
						}
					}
				default:
					return
				}
			}
		}
	}
}

// flushAccumulatedBatches writes all accumulated metrics to database
func (b *MetricsBatcher) flushAccumulatedBatches(
	networkBatches map[string][]GatewayMessage,
	systemBatches map[string][]GatewayMessage,
	vpnBatches map[string][]GatewayMessage,
	healthBatches map[string][]GatewayMessage,
	peerTrafficBatches map[string][]PeerTrafficData,
) {
	if b.gateway.dbManager == nil {
		return
	}

	startTime := time.Now()
	totalMetrics := 0
	errorCount := 0

	// Write network metrics for all agents
	for agentID, metrics := range networkBatches {
		if err := b.gateway.dbManager.WriteNetworkMetrics(agentID, metrics); err != nil {
			logger.Error("MetricsBatcher: Failed to write network metrics for %s: %v", agentID, err)
			errorCount++
		} else {
			totalMetrics += len(metrics)
		}
	}

	// Write system metrics for all agents
	for agentID, metrics := range systemBatches {
		if err := b.gateway.dbManager.WriteSystemMetrics(agentID, metrics); err != nil {
			logger.Error("MetricsBatcher: Failed to write system metrics for %s: %v", agentID, err)
			errorCount++
		} else {
			totalMetrics += len(metrics)
		}
	}

	// Write VPN metrics for all agents
	for agentID, metrics := range vpnBatches {
		if err := b.gateway.dbManager.WriteVPNMetrics(agentID, metrics); err != nil {
			logger.Error("MetricsBatcher: Failed to write VPN metrics for %s: %v", agentID, err)
			errorCount++
		} else {
			totalMetrics += len(metrics)
		}
	}

	// Write health metrics for all agents
	for agentID, metrics := range healthBatches {
		if err := b.gateway.dbManager.WriteHealthStatus(agentID, metrics); err != nil {
			logger.Error("MetricsBatcher: Failed to write health status for %s: %v", agentID, err)
			errorCount++
		} else {
			totalMetrics += len(metrics)
		}
	}

	// Write peer traffic metrics for all agents
	for agentID, trafficData := range peerTrafficBatches {
		for _, traffic := range trafficData {
			if err := b.gateway.dbManager.StorePeerTrafficMetrics(
				traffic.AgentID,
				traffic.InterfaceName,
				traffic.PeerPublicKey,
				traffic.RxBytes,
				traffic.TxBytes,
				traffic.ConnectedIP,
				traffic.LastHandshake,
				traffic.IsConnected,
				traffic.Timestamp,
			); err != nil {
				logger.Error("MetricsBatcher: Failed to write peer traffic for %s: %v", agentID, err)
				errorCount++
			} else {
				totalMetrics++
			}
		}
	}

	duration := time.Since(startTime)
	agentCount := len(networkBatches) + len(systemBatches) + len(vpnBatches) + len(healthBatches) + len(peerTrafficBatches)

	if totalMetrics > 0 {
		logger.Info("MetricsBatcher: Flushed %d metrics from %d agents in %v (%.0f metrics/sec, %d errors)",
			totalMetrics, agentCount, duration, float64(totalMetrics)/duration.Seconds(), errorCount)
	}
}

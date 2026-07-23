package main

import (
	"sync"
	"sync/atomic"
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

// flushSnapshot is one accumulated set of per-agent batches handed from the consumer
// (processBatches) to the flush worker. Ownership of the maps transfers with the send:
// the consumer starts fresh accumulators, so no map is ever shared between goroutines.
type flushSnapshot struct {
	network     map[string][]GatewayMessage
	system      map[string][]GatewayMessage
	vpn         map[string][]GatewayMessage
	health      map[string][]GatewayMessage
	peerTraffic map[string][]PeerTrafficData
}

// MetricsBatcher batches all metrics types to reduce database contention
type MetricsBatcher struct {
	gateway       *Gateway
	metricsQueue  chan *MetricsBatch
	flushCh       chan flushSnapshot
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
		flushCh:       make(chan flushSnapshot, 8),     // Decouples DB flush from the queue consumer; bounded backpressure.
		batchSize:     batchSize,
		flushInterval: flushInterval,
		shutdownCh:    make(chan struct{}),
	}
}

// Start starts the batch processor and the flush worker.
func (b *MetricsBatcher) Start() {
	b.wg.Add(2)
	go b.processBatches()
	go b.flushWorker()
	logger.Info("MetricsBatcher started (batch_size=%d, flush_interval=%v)", b.batchSize, b.flushInterval)
}

// flushWorker performs the actual DB writes off the consumer's hot path, so reading
// the inbound queue never blocks on database I/O. Snapshots arrive already isolated
// (their maps are no longer touched by the consumer), so flushAccumulatedBatches can
// run its own bounded write fan-out without further synchronization.
func (b *MetricsBatcher) flushWorker() {
	defer b.wg.Done()
	for snap := range b.flushCh {
		b.flushAccumulatedBatches(snap.network, snap.system, snap.vpn, snap.health, snap.peerTraffic)
	}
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
		atomic.AddUint64(&metricsBatcherDropped, 1)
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
		atomic.AddUint64(&metricsBatcherDropped, 1)
		logger.Warning("MetricsBatcher queue full (buffer: 10000), dropping peer traffic for agent %s, peer %s",
			trafficData.AgentID, trafficData.PeerPublicKey)
	}
}

// processBatches consumes the inbound queue, accumulates per-agent batches, and hands
// completed snapshots to the flush worker. It never performs DB writes itself, so a slow
// database can only ever apply bounded backpressure (via the flushCh buffer), not stall
// the consumer mid-write the way the old inline flush did.
func (b *MetricsBatcher) processBatches() {
	defer b.wg.Done()

	ticker := time.NewTicker(b.flushInterval)
	defer ticker.Stop()

	// Accumulator for batching multiple agent metrics together.
	networkBatches := make(map[string][]GatewayMessage)
	systemBatches := make(map[string][]GatewayMessage)
	vpnBatches := make(map[string][]GatewayMessage)
	healthBatches := make(map[string][]GatewayMessage)
	peerTrafficBatches := make(map[string][]PeerTrafficData)
	batchCount := 0

	accumulate := func(batch *MetricsBatch) {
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
	}

	// flush hands the accumulated maps to the flush worker and starts fresh accumulators.
	// The send blocks only as bounded backpressure when the worker is cap(flushCh) behind.
	flush := func() {
		if batchCount == 0 {
			return
		}
		b.flushCh <- flushSnapshot{
			network: networkBatches, system: systemBatches, vpn: vpnBatches,
			health: healthBatches, peerTraffic: peerTrafficBatches,
		}
		networkBatches = make(map[string][]GatewayMessage)
		systemBatches = make(map[string][]GatewayMessage)
		vpnBatches = make(map[string][]GatewayMessage)
		healthBatches = make(map[string][]GatewayMessage)
		peerTrafficBatches = make(map[string][]PeerTrafficData)
		batchCount = 0
	}

	for {
		select {
		case batch := <-b.metricsQueue:
			accumulate(batch)
			if batchCount >= b.batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		case <-b.shutdownCh:
			// Flush what we have, drain anything still queued into a final snapshot,
			// then close flushCh so the worker finishes the remaining snapshots and exits.
			flush()
			for {
				select {
				case batch := <-b.metricsQueue:
					accumulate(batch)
				default:
					flush()
					close(b.flushCh)
					return
				}
			}
		}
	}
}

// defaultFlushConcurrency bounds how many per-agent metric writes the flush runs in
// parallel. It is a ceiling: the effective limit is min(this, pool MaxOpenConnections)
// so the flush never queues on connections that do not exist, and it stays well under
// the default 50-connection pool to leave headroom for other query paths.
const defaultFlushConcurrency = 16

// flushAccumulatedBatches writes all accumulated metrics to database.
//
// The per-agent writes are fanned out across the connection pool rather than run one
// agent at a time. This is safe: each Write* method guards its own shared mutable state
// (previousMetrics via metricsMutex, PeerStatusManager via peerStatesMu, the overlay
// caches via their own mutexes) and *sql.DB is safe for concurrent use. The previous
// serial version used ~1 pool connection regardless of pool size and fell behind at
// ~300 agents, silently dropping metrics once the 50000-deep queue filled
// (see docs/load_test_plan.md). Fanning out lets the pool actually be used.
func (b *MetricsBatcher) flushAccumulatedBatches(
	networkBatches map[string][]GatewayMessage,
	systemBatches map[string][]GatewayMessage,
	vpnBatches map[string][]GatewayMessage,
	healthBatches map[string][]GatewayMessage,
	peerTrafficBatches map[string][]PeerTrafficData,
) {
	dm := b.gateway.dbManager
	if dm == nil {
		return
	}

	startTime := time.Now()
	var totalMetrics, errorCount int64

	// Bound parallelism to the pool so writers never queue on absent connections.
	limit := defaultFlushConcurrency
	if db := dm.GetDB(); db != nil {
		if m := db.Stats().MaxOpenConnections; m > 0 && m < limit {
			limit = m
		}
	}
	if limit < 1 {
		limit = 1
	}

	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

	// dispatch runs one write job under the concurrency bound and accounts its result.
	// kind/agentID are used only for the error log line. fn returns the metric count it
	// wrote plus any error; the count is ignored on error.
	dispatch := func(kind, agentID string, fn func() (int, error)) {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			n, err := fn()
			if err != nil {
				logger.Error("MetricsBatcher: Failed to write %s for %s: %v", kind, agentID, err)
				atomic.AddInt64(&errorCount, 1)
				return
			}
			atomic.AddInt64(&totalMetrics, int64(n))
		}()
	}

	for agentID, metrics := range networkBatches {
		dispatch("network metrics", agentID, func() (int, error) {
			return len(metrics), dm.WriteNetworkMetrics(agentID, metrics)
		})
	}
	for agentID, metrics := range systemBatches {
		dispatch("system metrics", agentID, func() (int, error) {
			return len(metrics), dm.WriteSystemMetrics(agentID, metrics)
		})
	}
	for agentID, metrics := range vpnBatches {
		dispatch("VPN metrics", agentID, func() (int, error) {
			return len(metrics), dm.WriteVPNMetrics(agentID, metrics)
		})
	}
	for agentID, metrics := range healthBatches {
		dispatch("health status", agentID, func() (int, error) {
			return len(metrics), dm.WriteHealthStatus(agentID, metrics)
		})
	}
	for agentID, trafficData := range peerTrafficBatches {
		dispatch("peer traffic", agentID, func() (int, error) {
			return len(trafficData), dm.StorePeerTrafficMetricsBatch(agentID, trafficData)
		})
	}

	wg.Wait()

	duration := time.Since(startTime)
	agentCount := len(networkBatches) + len(systemBatches) + len(vpnBatches) + len(healthBatches) + len(peerTrafficBatches)

	if totalMetrics > 0 {
		logger.Info("MetricsBatcher: Flushed %d metrics from %d agents in %v (%.0f metrics/sec, %d errors)",
			totalMetrics, agentCount, duration, float64(totalMetrics)/duration.Seconds(), errorCount)
	}
}

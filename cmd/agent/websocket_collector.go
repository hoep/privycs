package main

import (
	"context"
	"log"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

// WSMetricsCollector collects metrics and sends them via WebSocket
type WSMetricsCollector struct {
	agentID       string
	location      string
	wsAgent       *WebSocketAgent
	collectTicker *time.Ticker
	stopCh        chan bool
}

// NewWSMetricsCollector creates a new WebSocket metrics collector
func NewWSMetricsCollector(agentID, location string, wsAgent *WebSocketAgent) *WSMetricsCollector {
	return &WSMetricsCollector{
		agentID:  agentID,
		location: location,
		wsAgent:  wsAgent,
		stopCh:   make(chan bool),
	}
}

// Start starts the metrics collection
func (c *WSMetricsCollector) Start() {
	log.Printf("Starting WebSocket metrics collector for agent %s", c.agentID)
	
	c.collectTicker = time.NewTicker(5 * time.Second)
	
	go func() {
		for {
			select {
			case <-c.collectTicker.C:
				c.collectAndSend()
			case <-c.stopCh:
				return
			}
		}
	}()
}

// Stop stops the metrics collection
func (c *WSMetricsCollector) Stop() {
	log.Println("Stopping WebSocket metrics collector")
	close(c.stopCh)
	if c.collectTicker != nil {
		c.collectTicker.Stop()
	}
}

// collectAndSend collects system metrics and sends them to gateway
func (c *WSMetricsCollector) collectAndSend() {
	ctx := context.Background()
	
	// Collect system metrics
	systemMetrics := c.collectSystemMetrics(ctx)
	networkMetrics := c.collectNetworkMetrics(ctx)
	
	// Send system metrics
	if systemMetrics != nil {
		systemData := map[string]interface{}{
			"metric_type": "system",
			"timestamp":   time.Now(),
			"agent_id":    c.agentID,
			"location":    c.location,
			"cpu_usage":   systemMetrics.CPUUsage,
			"memory_usage": systemMetrics.MemoryUsage,
			"memory_total": systemMetrics.MemoryTotal,
			"disk_usage":   systemMetrics.DiskUsage,
			"disk_total":   systemMetrics.DiskTotal,
			"load_average": systemMetrics.LoadAverage,
			"process_count": systemMetrics.ProcessCount,
			"uptime_seconds": systemMetrics.UptimeSeconds,
		}
		
		c.wsAgent.SendMetrics(systemData)
	}
	
	// Send network metrics
	for _, netMetric := range networkMetrics {
		netData := map[string]interface{}{
			"metric_type":      "network",
			"timestamp":        time.Now(),
			"agent_id":         c.agentID,
			"location":         c.location,
			"interface_name":   netMetric.InterfaceName,
			"bytes_received":   netMetric.BytesReceived,
			"bytes_sent":       netMetric.BytesSent,
			"packets_received": netMetric.PacketsReceived,
			"packets_sent":     netMetric.PacketsSent,
			"errors_in":        netMetric.ErrorsIn,
			"errors_out":       netMetric.ErrorsOut,
			"drop_in":          netMetric.DropIn,
			"drop_out":         netMetric.DropOut,
		}
		
		c.wsAgent.SendMetrics(netData)
	}
}

// SystemMetrics represents collected system metrics
type SystemMetrics struct {
	CPUUsage      float64
	MemoryUsage   float64
	MemoryTotal   int64
	DiskUsage     float64
	DiskTotal     int64
	LoadAverage   float64
	ProcessCount  int
	UptimeSeconds int64
}

// NetworkMetric represents network interface metrics
type NetworkMetric struct {
	InterfaceName   string
	BytesReceived   uint64
	BytesSent       uint64
	PacketsReceived uint64
	PacketsSent     uint64
	ErrorsIn        uint64
	ErrorsOut       uint64
	DropIn          uint64
	DropOut         uint64
}

// collectSystemMetrics collects system-level metrics
func (c *WSMetricsCollector) collectSystemMetrics(ctx context.Context) *SystemMetrics {
	metrics := &SystemMetrics{}
	
	// CPU usage
	cpuPercent, err := cpu.PercentWithContext(ctx, time.Second, false)
	if err == nil && len(cpuPercent) > 0 {
		metrics.CPUUsage = cpuPercent[0]
	}
	
	// Memory usage
	memInfo, err := mem.VirtualMemoryWithContext(ctx)
	if err == nil {
		metrics.MemoryUsage = memInfo.UsedPercent
		metrics.MemoryTotal = int64(memInfo.Total)
	}
	
	// Disk usage
	diskInfo, err := disk.UsageWithContext(ctx, "/")
	if err == nil {
		metrics.DiskUsage = diskInfo.UsedPercent
		metrics.DiskTotal = int64(diskInfo.Total)
	}
	
	// Load average
	loadInfo, err := load.AvgWithContext(ctx)
	if err == nil {
		metrics.LoadAverage = loadInfo.Load1
	}
	
	// Process count
	processes, err := process.ProcessesWithContext(ctx)
	if err == nil {
		metrics.ProcessCount = len(processes)
	}
	
	// System uptime
	hostInfo, err := host.InfoWithContext(ctx)
	if err == nil {
		metrics.UptimeSeconds = int64(hostInfo.Uptime)
	}
	
	return metrics
}

// collectNetworkMetrics collects network interface metrics
func (c *WSMetricsCollector) collectNetworkMetrics(ctx context.Context) []*NetworkMetric {
	var metrics []*NetworkMetric
	
	// Get network interfaces
	interfaces, err := net.InterfacesWithContext(ctx)
	if err != nil {
		log.Printf("Failed to get network interfaces: %v", err)
		return metrics
	}
	
	// Get network I/O counters
	ioCounters, err := net.IOCountersWithContext(ctx, true)
	if err != nil {
		log.Printf("Failed to get network I/O counters: %v", err)
		return metrics
	}
	
	// Create map for quick lookup
	counterMap := make(map[string]net.IOCountersStat)
	for _, counter := range ioCounters {
		counterMap[counter.Name] = counter
	}
	
	// Process each interface
	for _, iface := range interfaces {
		// Skip loopback and down interfaces
		flags := iface.Flags
		if len(flags) == 0 {
			continue
		}
		
		// Check if interface is up and not loopback
		isUp := false
		isLoopback := false
		
		for _, flag := range flags {
			if flag == "up" {
				isUp = true
			}
			if flag == "loopback" {
				isLoopback = true
			}
		}
		
		if !isUp || isLoopback {
			continue
		}
		
		counter, exists := counterMap[iface.Name]
		if !exists {
			continue
		}
		
		metric := &NetworkMetric{
			InterfaceName:   iface.Name,
			BytesReceived:   counter.BytesRecv,
			BytesSent:       counter.BytesSent,
			PacketsReceived: counter.PacketsRecv,
			PacketsSent:     counter.PacketsSent,
			ErrorsIn:        counter.Errin,
			ErrorsOut:       counter.Errout,
			DropIn:          counter.Dropin,
			DropOut:         counter.Dropout,
		}
		
		metrics = append(metrics, metric)
	}
	
	return metrics
}

// SendStatusUpdate sends a status update to the gateway
func (c *WSMetricsCollector) SendStatusUpdate() {
	status := map[string]interface{}{
		"agent_id":       c.agentID,
		"location":       c.location,
		"timestamp":      time.Now(),
		"status":         "operational",
		"go_version":     runtime.Version(),
		"num_cpu":        runtime.NumCPU(),
		"num_goroutines": runtime.NumGoroutine(),
	}
	
	if err := c.wsAgent.SendStatus(status); err != nil {
		log.Printf("Failed to send status update: %v", err)
	}
}
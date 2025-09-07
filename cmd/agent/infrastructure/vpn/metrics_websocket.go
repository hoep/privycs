package vpn

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// MetricsWebSocketService provides real-time metrics via WebSocket
type MetricsWebSocketService struct {
	agentVPN     *AgentVPNManager
	upgrader     websocket.Upgrader
	clients      map[*websocket.Conn]*MetricsClient
	broadcast    chan []byte
	register     chan *MetricsClient
	unregister   chan *MetricsClient
	mutex        sync.RWMutex
	ctx          context.Context
	cancel       context.CancelFunc
	metricsTimer *time.Ticker
}

// MetricsClient represents a connected WebSocket client
type MetricsClient struct {
	conn   *websocket.Conn
	send   chan []byte
	hub    *MetricsWebSocketService
	userID string
}

// MetricsMessage represents a real-time metrics message
type MetricsMessage struct {
	Type      string                 `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	AgentID   string                 `json:"agent_id"`
	Location  string                 `json:"location"`
	Data      map[string]interface{} `json:"data"`
}

// SystemMetrics represents system performance metrics
type SystemMetrics struct {
	CPU       CPUMetrics     `json:"cpu"`
	Memory    MemoryMetrics  `json:"memory"`
	Network   NetworkMetrics `json:"network"`
	Disk      DiskMetrics    `json:"disk"`
	VPN       VPNMetrics     `json:"vpn"`
	Processes int            `json:"processes"`
	Uptime    string         `json:"uptime"`
	LoadAvg   []float64      `json:"load_avg"`
	Timestamp time.Time      `json:"timestamp"`
}

// CPUMetrics represents CPU usage metrics
type CPUMetrics struct {
	Usage   float64 `json:"usage_percent"`
	User    float64 `json:"user_percent"`
	System  float64 `json:"system_percent"`
	Idle    float64 `json:"idle_percent"`
	Cores   int     `json:"cores"`
	Threads int     `json:"threads"`
}

// MemoryMetrics represents memory usage metrics
type MemoryMetrics struct {
	Total       uint64  `json:"total_bytes"`
	Available   uint64  `json:"available_bytes"`
	Used        uint64  `json:"used_bytes"`
	UsedPercent float64 `json:"used_percent"`
	Free        uint64  `json:"free_bytes"`
	Cached      uint64  `json:"cached_bytes"`
	Buffers     uint64  `json:"buffers_bytes"`
}

// NetworkMetrics represents network interface metrics
type NetworkMetrics struct {
	Interfaces   []NetworkInterface `json:"interfaces"`
	TotalRxBytes uint64             `json:"total_rx_bytes"`
	TotalTxBytes uint64             `json:"total_tx_bytes"`
	TotalPackets uint64             `json:"total_packets"`
	Connections  int                `json:"active_connections"`
}

// NetworkInterface represents individual network interface metrics
type NetworkInterface struct {
	Name      string `json:"name"`
	RxBytes   uint64 `json:"rx_bytes"`
	TxBytes   uint64 `json:"tx_bytes"`
	RxPackets uint64 `json:"rx_packets"`
	TxPackets uint64 `json:"tx_packets"`
	Speed     uint64 `json:"speed_mbps"`
	Status    string `json:"status"`
}

// DiskMetrics represents disk usage metrics
type DiskMetrics struct {
	Filesystems []DiskFilesystem `json:"filesystems"`
	TotalSize   uint64           `json:"total_size_bytes"`
	TotalUsed   uint64           `json:"total_used_bytes"`
	TotalFree   uint64           `json:"total_free_bytes"`
	IOReads     uint64           `json:"io_reads"`
	IOWrites    uint64           `json:"io_writes"`
}

// DiskFilesystem represents individual filesystem metrics
type DiskFilesystem struct {
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	Type        string  `json:"type"`
	Size        uint64  `json:"size_bytes"`
	Used        uint64  `json:"used_bytes"`
	Available   uint64  `json:"available_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

// VPNMetrics represents VPN-specific metrics
type VPNMetrics struct {
	ActiveConnections int                    `json:"active_connections"`
	TotalPeers        int                    `json:"total_peers"`
	Interfaces        []VPNInterfaceMetrics  `json:"interfaces"`
	Traffic           VPNTrafficMetrics      `json:"traffic"`
	Performance       VPNPerformanceMetrics  `json:"performance"`
	Health            map[string]interface{} `json:"health"`
}

// VPNInterfaceMetrics represents VPN interface metrics
type VPNInterfaceMetrics struct {
	Name           string    `json:"name"`
	Type           string    `json:"type"`
	Status         string    `json:"status"`
	ConnectedPeers int       `json:"connected_peers"`
	LastHandshake  time.Time `json:"last_handshake"`
	RxBytes        uint64    `json:"rx_bytes"`
	TxBytes        uint64    `json:"tx_bytes"`
}

// VPNTrafficMetrics represents VPN traffic metrics
type VPNTrafficMetrics struct {
	TotalRxBytes  uint64  `json:"total_rx_bytes"`
	TotalTxBytes  uint64  `json:"total_tx_bytes"`
	RxBytesPerSec float64 `json:"rx_bytes_per_sec"`
	TxBytesPerSec float64 `json:"tx_bytes_per_sec"`
	Throughput    float64 `json:"throughput_mbps"`
}

// VPNPerformanceMetrics represents VPN performance metrics
type VPNPerformanceMetrics struct {
	Latency      float64 `json:"latency_ms"`
	PacketLoss   float64 `json:"packet_loss_percent"`
	Jitter       float64 `json:"jitter_ms"`
	Availability float64 `json:"availability_percent"`
}

// NewMetricsWebSocketService creates a new WebSocket metrics service
func NewMetricsWebSocketService(agentVPN *AgentVPNManager) *MetricsWebSocketService {
	ctx, cancel := context.WithCancel(context.Background())

	return &MetricsWebSocketService{
		agentVPN: agentVPN,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				// Allow connections from any origin in development
				// TODO: Implement proper origin validation for production
				return true
			},
		},
		clients:    make(map[*websocket.Conn]*MetricsClient),
		broadcast:  make(chan []byte),
		register:   make(chan *MetricsClient),
		unregister: make(chan *MetricsClient),
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Start starts the WebSocket metrics service
func (ws *MetricsWebSocketService) Start(port int) error {
	// Start the hub
	go ws.run()

	// Start metrics collection
	ws.metricsTimer = time.NewTicker(2 * time.Second) // Collect metrics every 2 seconds
	go ws.collectAndBroadcastMetrics()

	// Setup HTTP endpoints
	http.HandleFunc("/ws/metrics", ws.handleWebSocket)
	http.HandleFunc("/api/metrics/current", ws.handleCurrentMetrics)

	server := &http.Server{
		Addr: fmt.Sprintf(":%d", port),
	}

	log.Printf("Starting WebSocket Metrics Service on port %d", port)
	return server.ListenAndServe()
}

// Stop stops the WebSocket metrics service
func (ws *MetricsWebSocketService) Stop() {
	ws.cancel()
	if ws.metricsTimer != nil {
		ws.metricsTimer.Stop()
	}

	// Close all client connections
	ws.mutex.Lock()
	for conn := range ws.clients {
		conn.Close()
	}
	ws.mutex.Unlock()
}

// handleWebSocket handles WebSocket connection upgrades
func (ws *MetricsWebSocketService) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := &MetricsClient{
		conn:   conn,
		send:   make(chan []byte, 256),
		hub:    ws,
		userID: r.URL.Query().Get("user_id"), // Optional user identification
	}

	ws.register <- client

	// Start client goroutines
	go client.writePump()
	go client.readPump()
}

// handleCurrentMetrics provides HTTP endpoint for current metrics
func (ws *MetricsWebSocketService) handleCurrentMetrics(w http.ResponseWriter, r *http.Request) {
	metrics := ws.collectSystemMetrics()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if err := json.NewEncoder(w).Encode(metrics); err != nil {
		http.Error(w, "Failed to encode metrics", http.StatusInternalServerError)
		return
	}
}

// run manages the WebSocket hub
func (ws *MetricsWebSocketService) run() {
	for {
		select {
		case client := <-ws.register:
			ws.mutex.Lock()
			ws.clients[client.conn] = client
			ws.mutex.Unlock()
			log.Printf("Client connected: %s", client.userID)

		case client := <-ws.unregister:
			ws.mutex.Lock()
			if _, ok := ws.clients[client.conn]; ok {
				delete(ws.clients, client.conn)
				close(client.send)
			}
			ws.mutex.Unlock()
			log.Printf("Client disconnected: %s", client.userID)

		case message := <-ws.broadcast:
			ws.mutex.RLock()
			for _, client := range ws.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(ws.clients, client.conn)
				}
			}
			ws.mutex.RUnlock()

		case <-ws.ctx.Done():
			return
		}
	}
}

// collectAndBroadcastMetrics collects and broadcasts metrics periodically
func (ws *MetricsWebSocketService) collectAndBroadcastMetrics() {
	for {
		select {
		case <-ws.metricsTimer.C:
			metrics := ws.collectSystemMetrics()
			message := MetricsMessage{
				Type:      "system_metrics",
				Timestamp: time.Now(),
				AgentID:   ws.agentVPN.serverID,
				Location:  ws.agentVPN.location,
				Data: map[string]interface{}{
					"system": metrics,
				},
			}

			if data, err := json.Marshal(message); err == nil {
				select {
				case ws.broadcast <- data:
				default:
					// Broadcast channel is full, skip this update
				}
			}

		case <-ws.ctx.Done():
			return
		}
	}
}

// collectSystemMetrics collects comprehensive system metrics
func (ws *MetricsWebSocketService) collectSystemMetrics() SystemMetrics {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return SystemMetrics{
		CPU: CPUMetrics{
			Usage:   ws.getCPUUsage(),
			User:    0.0, // TODO: Implement detailed CPU metrics
			System:  0.0,
			Idle:    0.0,
			Cores:   runtime.NumCPU(),
			Threads: runtime.GOMAXPROCS(0),
		},
		Memory: MemoryMetrics{
			Total:       ws.getTotalMemory(),
			Available:   ws.getAvailableMemory(),
			Used:        m.Sys,
			UsedPercent: ws.getMemoryUsagePercent(),
			Free:        ws.getFreeMemory(),
			Cached:      0, // TODO: Implement cached memory detection
			Buffers:     0, // TODO: Implement buffer memory detection
		},
		Network: NetworkMetrics{
			Interfaces:   ws.getNetworkInterfaces(),
			TotalRxBytes: ws.getTotalNetworkRx(),
			TotalTxBytes: ws.getTotalNetworkTx(),
			TotalPackets: 0,
			Connections:  ws.getActiveConnections(),
		},
		Disk: DiskMetrics{
			Filesystems: ws.getDiskFilesystems(),
			TotalSize:   ws.getTotalDiskSize(),
			TotalUsed:   ws.getTotalDiskUsed(),
			TotalFree:   ws.getTotalDiskFree(),
			IOReads:     0, // TODO: Implement disk I/O metrics
			IOWrites:    0,
		},
		VPN: VPNMetrics{
			ActiveConnections: ws.getVPNActiveConnections(),
			TotalPeers:        ws.getVPNTotalPeers(),
			Interfaces:        ws.getVPNInterfaceMetrics(),
			Traffic:           ws.getVPNTrafficMetrics(),
			Performance:       ws.getVPNPerformanceMetrics(),
			Health:            ws.getVPNHealthMetrics(),
		},
		Processes: ws.getProcessCount(),
		Uptime:    ws.getSystemUptime(),
		LoadAvg:   ws.getLoadAverage(),
		Timestamp: time.Now(),
	}
}

// Client read pump
func (c *MetricsClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(512)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
	}
}

// Client write pump
func (c *MetricsClient) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Helper methods for metrics collection (simplified implementations)
// In production, these would use proper system calls and libraries

func (ws *MetricsWebSocketService) getCPUUsage() float64 {
	// TODO: Implement proper CPU usage calculation
	return 45.2 + float64(time.Now().Unix()%10)*2.5 // Simulated dynamic CPU usage
}

func (ws *MetricsWebSocketService) getTotalMemory() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.Sys * 8 // Estimate total system memory
}

func (ws *MetricsWebSocketService) getAvailableMemory() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.Sys * 6 // Estimate available memory
}

func (ws *MetricsWebSocketService) getMemoryUsagePercent() float64 {
	return 62.8 + float64(time.Now().Unix()%8)*1.2 // Simulated dynamic memory usage
}

func (ws *MetricsWebSocketService) getFreeMemory() uint64 {
	return ws.getAvailableMemory() // Simplified
}

func (ws *MetricsWebSocketService) getNetworkInterfaces() []NetworkInterface {
	// Simulated network interfaces with dynamic data
	timestamp := time.Now().Unix()
	return []NetworkInterface{
		{
			Name:      "eth0",
			RxBytes:   uint64(timestamp * 1024 * 1024), // Dynamic RX bytes
			TxBytes:   uint64(timestamp * 512 * 1024),  // Dynamic TX bytes
			RxPackets: uint64(timestamp * 1000),
			TxPackets: uint64(timestamp * 800),
			Speed:     1000, // 1 Gbps
			Status:    "up",
		},
		{
			Name:      "wg0",
			RxBytes:   uint64(timestamp * 256 * 1024),
			TxBytes:   uint64(timestamp * 128 * 1024),
			RxPackets: uint64(timestamp * 200),
			TxPackets: uint64(timestamp * 150),
			Speed:     100, // 100 Mbps
			Status:    "up",
		},
	}
}

func (ws *MetricsWebSocketService) getTotalNetworkRx() uint64 {
	interfaces := ws.getNetworkInterfaces()
	var total uint64
	for _, iface := range interfaces {
		total += iface.RxBytes
	}
	return total
}

func (ws *MetricsWebSocketService) getTotalNetworkTx() uint64 {
	interfaces := ws.getNetworkInterfaces()
	var total uint64
	for _, iface := range interfaces {
		total += iface.TxBytes
	}
	return total
}

func (ws *MetricsWebSocketService) getActiveConnections() int {
	return 127 + int(time.Now().Unix()%20) // Simulated active connections
}

func (ws *MetricsWebSocketService) getDiskFilesystems() []DiskFilesystem {
	return []DiskFilesystem{
		{
			Device:      "/dev/sda1",
			Mountpoint:  "/",
			Type:        "ext4",
			Size:        100 * 1024 * 1024 * 1024, // 100GB
			Used:        45 * 1024 * 1024 * 1024,  // 45GB used
			Available:   55 * 1024 * 1024 * 1024,  // 55GB available
			UsedPercent: 45.0,
		},
	}
}

func (ws *MetricsWebSocketService) getTotalDiskSize() uint64 {
	filesystems := ws.getDiskFilesystems()
	var total uint64
	for _, fs := range filesystems {
		total += fs.Size
	}
	return total
}

func (ws *MetricsWebSocketService) getTotalDiskUsed() uint64 {
	filesystems := ws.getDiskFilesystems()
	var total uint64
	for _, fs := range filesystems {
		total += fs.Used
	}
	return total
}

func (ws *MetricsWebSocketService) getTotalDiskFree() uint64 {
	filesystems := ws.getDiskFilesystems()
	var total uint64
	for _, fs := range filesystems {
		total += fs.Available
	}
	return total
}

func (ws *MetricsWebSocketService) getVPNActiveConnections() int {
	// Get from agent VPN manager
	status := ws.agentVPN.GetStatus()
	activeCount := 0
	if status.WireGuard.Running {
		activeCount += 10 // Simulated active connections
	}
	if status.OpenVPN.Running {
		activeCount += 5
	}
	return activeCount
}

func (ws *MetricsWebSocketService) getVPNTotalPeers() int {
	return 25 + int(time.Now().Unix()%10) // Simulated total peers
}

func (ws *MetricsWebSocketService) getVPNInterfaceMetrics() []VPNInterfaceMetrics {
	return []VPNInterfaceMetrics{
		{
			Name:           "wg0",
			Type:           "wireguard",
			Status:         "active",
			ConnectedPeers: ws.getVPNActiveConnections(),
			LastHandshake:  time.Now().Add(-30 * time.Second),
			RxBytes:        uint64(time.Now().Unix() * 1024 * 100),
			TxBytes:        uint64(time.Now().Unix() * 1024 * 80),
		},
	}
}

func (ws *MetricsWebSocketService) getVPNTrafficMetrics() VPNTrafficMetrics {
	timestamp := time.Now().Unix()
	return VPNTrafficMetrics{
		TotalRxBytes:  uint64(timestamp * 1024 * 512),
		TotalTxBytes:  uint64(timestamp * 1024 * 256),
		RxBytesPerSec: float64(timestamp%1000) * 1.5,
		TxBytesPerSec: float64(timestamp%800) * 1.2,
		Throughput:    85.4 + float64(timestamp%20)*2.1,
	}
}

func (ws *MetricsWebSocketService) getVPNPerformanceMetrics() VPNPerformanceMetrics {
	return VPNPerformanceMetrics{
		Latency:      12.5 + float64(time.Now().Unix()%10)*0.8,
		PacketLoss:   0.02 + float64(time.Now().Unix()%5)*0.01,
		Jitter:       2.1 + float64(time.Now().Unix()%3)*0.5,
		Availability: 99.89 + float64(time.Now().Unix()%2)*0.05,
	}
}

func (ws *MetricsWebSocketService) getVPNHealthMetrics() map[string]interface{} {
	healthStatus := ws.agentVPN.GetHealthStatus()

	// Convert HealthResult map to interface{} map
	result := make(map[string]interface{})
	for key, healthResult := range healthStatus {
		result[key] = map[string]interface{}{
			"service":       healthResult.Service,
			"timestamp":     healthResult.Timestamp,
			"healthy":       healthResult.Healthy,
			"response_time": healthResult.ResponseTime,
			"error":         healthResult.Error,
			"metrics":       healthResult.Metrics,
		}
	}

	return result
}

func (ws *MetricsWebSocketService) getProcessCount() int {
	return 156 + int(time.Now().Unix()%50) // Simulated process count
}

func (ws *MetricsWebSocketService) getSystemUptime() string {
	// Simulated uptime calculation
	uptime := time.Since(time.Now().Add(-72 * time.Hour)) // 3 days uptime
	days := int(uptime.Hours() / 24)
	hours := int(uptime.Hours()) % 24
	minutes := int(uptime.Minutes()) % 60
	return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
}

func (ws *MetricsWebSocketService) getLoadAverage() []float64 {
	timestamp := float64(time.Now().Unix())
	return []float64{
		1.2 + (timestamp / 100),  // 1 minute
		1.1 + (timestamp / 200),  // 5 minutes
		1.05 + (timestamp / 400), // 15 minutes
	}
}

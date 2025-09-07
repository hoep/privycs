package vpn

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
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

	// Get bind address from environment or use hostname
	bindAddr := os.Getenv("PRIVYCS_BIND_ADDRESS")
	if bindAddr == "" {
		if hostname, err := os.Hostname(); err == nil {
			bindAddr = hostname
		} else {
			bindAddr = "0.0.0.0" // Fallback to listen on all interfaces
		}
	}

	server := &http.Server{
		Addr: fmt.Sprintf("%s:%d", bindAddr, port),
	}

	log.Printf("Starting WebSocket Metrics Service on %s:%d", bindAddr, port)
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

// CPU tracking variables
var wsCpuMutex sync.Mutex
var wsLastCPUStat *CPUStat

type CPUStat struct {
	user      int64
	nice      int64
	system    int64
	idle      int64
	iowait    int64
	irq       int64
	softirq   int64
	steal     int64
	guest     int64
	guestNice int64
}

func (ws *MetricsWebSocketService) getCPUUsage() float64 {
	// Use sar command for decimal precision: sar -u 1 1 | tail -1 | awk '{print 100-$NF}'
	cmd := exec.Command("bash", "-c", "sar -u 1 1 | tail -1 | awk '{print 100-$NF}' | head -1")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	usage, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		return 0
	}

	return math.Max(0, math.Min(100, usage))
}

func (ws *MetricsWebSocketService) getCurrentCPUStat() *CPUStat {
	cmd := exec.Command("sh", "-c", "head -1 /proc/stat")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	line := strings.TrimSpace(string(output))
	fields := strings.Fields(line)

	if len(fields) < 8 {
		return nil
	}

	stat := &CPUStat{}

	// Parse CPU time fields
	if user, err := strconv.ParseInt(fields[1], 10, 64); err == nil {
		stat.user = user
	}
	if nice, err := strconv.ParseInt(fields[2], 10, 64); err == nil {
		stat.nice = nice
	}
	if system, err := strconv.ParseInt(fields[3], 10, 64); err == nil {
		stat.system = system
	}
	if idle, err := strconv.ParseInt(fields[4], 10, 64); err == nil {
		stat.idle = idle
	}
	if iowait, err := strconv.ParseInt(fields[5], 10, 64); err == nil {
		stat.iowait = iowait
	}
	if irq, err := strconv.ParseInt(fields[6], 10, 64); err == nil {
		stat.irq = irq
	}
	if softirq, err := strconv.ParseInt(fields[7], 10, 64); err == nil {
		stat.softirq = softirq
	}
	if len(fields) > 8 {
		if steal, err := strconv.ParseInt(fields[8], 10, 64); err == nil {
			stat.steal = steal
		}
	}
	if len(fields) > 9 {
		if guest, err := strconv.ParseInt(fields[9], 10, 64); err == nil {
			stat.guest = guest
		}
	}
	if len(fields) > 10 {
		if guestNice, err := strconv.ParseInt(fields[10], 10, 64); err == nil {
			stat.guestNice = guestNice
		}
	}

	return stat
}

func (ws *MetricsWebSocketService) getTotalMemory() uint64 {
	// Read total memory from /proc/meminfo
	cmd := exec.Command("sh", "-c", "grep '^MemTotal:' /proc/meminfo | awk '{print $2}'")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	memKB, err := strconv.ParseUint(strings.TrimSpace(string(output)), 10, 64)
	if err != nil {
		return 0
	}

	return memKB * 1024 // Convert KB to bytes
}

func (ws *MetricsWebSocketService) getAvailableMemory() uint64 {
	// Read available memory from /proc/meminfo
	cmd := exec.Command("sh", "-c", "grep '^MemAvailable:' /proc/meminfo | awk '{print $2}'")
	output, err := cmd.Output()
	if err != nil {
		// Fallback: calculate from MemFree + Buffers + Cached
		cmd = exec.Command("sh", "-c", "grep -E '^(MemFree|Buffers|Cached):' /proc/meminfo | awk '{sum+=$2} END {print sum}'")
		output, err = cmd.Output()
		if err != nil {
			return 0
		}
	}

	memKB, err := strconv.ParseUint(strings.TrimSpace(string(output)), 10, 64)
	if err != nil {
		return 0
	}

	return memKB * 1024 // Convert KB to bytes
}

func (ws *MetricsWebSocketService) getMemoryUsagePercent() float64 {
	total := ws.getTotalMemory()
	available := ws.getAvailableMemory()

	if total == 0 {
		return 0.0
	}

	used := total - available
	usagePercent := (float64(used) / float64(total)) * 100.0

	return math.Round(usagePercent*10) / 10 // Round to 1 decimal place
}

func (ws *MetricsWebSocketService) getFreeMemory() uint64 {
	return ws.getAvailableMemory() // Simplified
}

func (ws *MetricsWebSocketService) getNetworkInterfaces() []NetworkInterface {
	// Read real network interfaces from /proc/net/dev
	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | tail -n +3")
	output, err := cmd.Output()
	if err != nil {
		return []NetworkInterface{}
	}

	var interfaces []NetworkInterface
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 17 {
			continue
		}

		name := strings.TrimSuffix(fields[0], ":")
		// Skip loopback interface
		if name == "lo" {
			continue
		}

		rxBytes, _ := strconv.ParseUint(fields[1], 10, 64)
		rxPackets, _ := strconv.ParseUint(fields[2], 10, 64)
		txBytes, _ := strconv.ParseUint(fields[9], 10, 64)
		txPackets, _ := strconv.ParseUint(fields[10], 10, 64)

		// Check interface status
		status := "down"
		statusCmd := exec.Command("sh", "-c", fmt.Sprintf("cat /sys/class/net/%s/operstate 2>/dev/null || echo unknown", name))
		if statusOut, err := statusCmd.Output(); err == nil {
			if strings.TrimSpace(string(statusOut)) == "up" {
				status = "up"
			}
		}

		// Get interface speed (default to 1000 for unknown)
		speed := uint64(1000)
		speedCmd := exec.Command("sh", "-c", fmt.Sprintf("cat /sys/class/net/%s/speed 2>/dev/null || echo 1000", name))
		if speedOut, err := speedCmd.Output(); err == nil {
			if s, err := strconv.ParseUint(strings.TrimSpace(string(speedOut)), 10, 64); err == nil {
				speed = s
			}
		}

		interfaces = append(interfaces, NetworkInterface{
			Name:      name,
			RxBytes:   rxBytes,
			TxBytes:   txBytes,
			RxPackets: rxPackets,
			TxPackets: txPackets,
			Speed:     speed,
			Status:    status,
		})
	}

	return interfaces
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
	// Count active TCP connections
	cmd := exec.Command("sh", "-c", "netstat -ant | grep ESTABLISHED | wc -l")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	connections, err := strconv.Atoi(strings.TrimSpace(string(output)))
	if err != nil {
		return 0
	}

	return connections
}

func (ws *MetricsWebSocketService) getDiskFilesystems() []DiskFilesystem {
	filesystems := []DiskFilesystem{}

	// Get real filesystem data from df command
	cmd := exec.Command("df", "-T", "-B1") // -T for type, -B1 for bytes
	output, err := cmd.Output()
	if err != nil {
		return filesystems
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for i, line := range lines {
		if i == 0 { // Skip header line
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}

		// Skip virtual filesystems
		if strings.HasPrefix(fields[0], "tmpfs") ||
			strings.HasPrefix(fields[0], "udev") ||
			strings.HasPrefix(fields[0], "devpts") ||
			strings.HasPrefix(fields[0], "sysfs") ||
			strings.HasPrefix(fields[0], "proc") {
			continue
		}

		device := fields[0]
		fstype := fields[1]
		sizeBytes, _ := strconv.ParseUint(fields[2], 10, 64)
		usedBytes, _ := strconv.ParseUint(fields[3], 10, 64)
		availBytes, _ := strconv.ParseUint(fields[4], 10, 64)
		mountpoint := fields[6]

		usedPercent := 0.0
		if sizeBytes > 0 {
			usedPercent = (float64(usedBytes) / float64(sizeBytes)) * 100.0
		}

		filesystems = append(filesystems, DiskFilesystem{
			Device:      device,
			Mountpoint:  mountpoint,
			Type:        fstype,
			Size:        sizeBytes,
			Used:        usedBytes,
			Available:   availBytes,
			UsedPercent: math.Round(usedPercent*10) / 10,
		})
	}

	return filesystems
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
	// Count real WireGuard connections if interface exists
	cmd := exec.Command("sh", "-c", "wg show all | grep peer | wc -l 2>/dev/null || echo 0")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	connections, err := strconv.Atoi(strings.TrimSpace(string(output)))
	if err != nil {
		return 0
	}

	return connections
}

func (ws *MetricsWebSocketService) getVPNTotalPeers() int {
	// Count actual WireGuard peers from all interfaces
	cmd := exec.Command("sh", "-c", "wg show all | grep '^peer' | wc -l 2>/dev/null || echo 0")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	peers, err := strconv.Atoi(strings.TrimSpace(string(output)))
	if err != nil {
		return 0
	}

	return peers
}

func (ws *MetricsWebSocketService) getVPNInterfaceMetrics() []VPNInterfaceMetrics {
	interfaces := []VPNInterfaceMetrics{}

	// Get real WireGuard interfaces
	cmd := exec.Command("wg", "show", "all")
	output, err := cmd.Output()
	if err != nil {
		// No WireGuard interfaces found
		return interfaces
	}

	outputStr := string(output)
	lines := strings.Split(outputStr, "\n")

	var currentInterface string
	var peerCount int
	var lastHandshake time.Time
	var rxBytes, txBytes uint64

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "interface: ") {
			// Save previous interface if exists
			if currentInterface != "" {
				interfaces = append(interfaces, VPNInterfaceMetrics{
					Name:           currentInterface,
					Type:           "wireguard",
					Status:         "active",
					ConnectedPeers: peerCount,
					LastHandshake:  lastHandshake,
					RxBytes:        rxBytes,
					TxBytes:        txBytes,
				})
			}

			// Start new interface
			currentInterface = strings.TrimPrefix(line, "interface: ")
			peerCount = 0
			lastHandshake = time.Time{}
			rxBytes = 0
			txBytes = 0
		} else if strings.HasPrefix(line, "peer: ") {
			peerCount++
		} else if strings.HasPrefix(line, "latest handshake: ") {
			handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
			if handshakeStr != "never" {
				if t, err := time.Parse("2006-01-02 15:04:05", handshakeStr); err == nil {
					lastHandshake = t
				}
			}
		} else if strings.HasPrefix(line, "transfer: ") {
			transferStr := strings.TrimPrefix(line, "transfer: ")
			parts := strings.Split(transferStr, " received, ")
			if len(parts) == 2 {
				// Parse received bytes
				rxStr := strings.TrimSuffix(parts[0], " KiB")
				rxStr = strings.TrimSuffix(rxStr, " MiB")
				rxStr = strings.TrimSuffix(rxStr, " GiB")
				if rx, err := strconv.ParseUint(rxStr, 10, 64); err == nil {
					rxBytes = rx * 1024 // Convert to bytes
				}

				// Parse transmitted bytes
				txStr := strings.TrimSuffix(parts[1], " sent")
				txStr = strings.TrimSuffix(txStr, " KiB")
				txStr = strings.TrimSuffix(txStr, " MiB")
				txStr = strings.TrimSuffix(txStr, " GiB")
				if tx, err := strconv.ParseUint(txStr, 10, 64); err == nil {
					txBytes = tx * 1024 // Convert to bytes
				}
			}
		}
	}

	// Add last interface
	if currentInterface != "" {
		interfaces = append(interfaces, VPNInterfaceMetrics{
			Name:           currentInterface,
			Type:           "wireguard",
			Status:         "active",
			ConnectedPeers: peerCount,
			LastHandshake:  lastHandshake,
			RxBytes:        rxBytes,
			TxBytes:        txBytes,
		})
	}

	return interfaces
}

func (ws *MetricsWebSocketService) getVPNTrafficMetrics() VPNTrafficMetrics {
	// Get real VPN interface traffic from all WireGuard interfaces
	var totalRx, totalTx uint64

	// Get all WireGuard interfaces from /proc/net/dev
	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | grep -E 'wg[0-9]+:' | awk '{rx+=$2; tx+=$10} END {print rx, tx}' 2>/dev/null || echo '0 0'")
	output, err := cmd.Output()
	if err == nil {
		fields := strings.Fields(strings.TrimSpace(string(output)))
		if len(fields) >= 2 && fields[0] != "0" && fields[1] != "0" {
			totalRx, _ = strconv.ParseUint(fields[0], 10, 64)
			totalTx, _ = strconv.ParseUint(fields[1], 10, 64)
		}
	}

	// If no WireGuard interfaces, return zero metrics
	if totalRx == 0 && totalTx == 0 {
		return VPNTrafficMetrics{
			TotalRxBytes:  0,
			TotalTxBytes:  0,
			RxBytesPerSec: 0,
			TxBytesPerSec: 0,
			Throughput:    0,
		}
	}

	// Calculate throughput in Mbps (this is cumulative traffic, not real-time throughput)
	totalTrafficMB := float64(totalRx+totalTx) / (1024 * 1024) // Convert to MB
	throughputMbps := totalTrafficMB / 8                       // Rough estimate for display purposes

	return VPNTrafficMetrics{
		TotalRxBytes:  totalRx,
		TotalTxBytes:  totalTx,
		RxBytesPerSec: 0,                                  // Would need historical data to calculate
		TxBytesPerSec: 0,                                  // Would need historical data to calculate
		Throughput:    math.Round(throughputMbps*10) / 10, // Round to 1 decimal
	}
}

func (ws *MetricsWebSocketService) getVPNPerformanceMetrics() VPNPerformanceMetrics {
	// Basic VPN performance metrics
	latency := 0.0
	availability := 100.0

	// Check if any VPN interfaces are up
	cmd := exec.Command("sh", "-c", "ip link show | grep -c 'wg[0-9].*state UP' 2>/dev/null || echo 0")
	output, err := cmd.Output()
	if err == nil {
		if interfaces, err := strconv.Atoi(strings.TrimSpace(string(output))); err == nil && interfaces > 0 {
			// Interface is up - measure basic latency to localhost (simulating VPN endpoint)
			latencyCmd := exec.Command("sh", "-c", "ping -c 1 -W 1 127.0.0.1 2>/dev/null | grep 'time=' | awk -F'time=' '{print $2}' | awk '{print $1}' | sed 's/ms//' || echo 0")
			if latencyOut, err := latencyCmd.Output(); err == nil {
				if l, err := strconv.ParseFloat(strings.TrimSpace(string(latencyOut)), 64); err == nil {
					latency = l
				}
			}
			availability = 100.0
		} else {
			availability = 0.0
		}
	}

	return VPNPerformanceMetrics{
		Latency:      math.Round(latency*10) / 10,
		PacketLoss:   0.0, // Would need ping statistics to calculate
		Jitter:       0.0, // Would need multiple ping measurements
		Availability: availability,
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
	// Get real process count from /proc/stat
	cmd := exec.Command("sh", "-c", "grep '^processes' /proc/stat | awk '{print $2}'")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	processes, err := strconv.Atoi(strings.TrimSpace(string(output)))
	if err != nil {
		return 0
	}

	return processes
}

func (ws *MetricsWebSocketService) getSystemUptime() string {
	// Get real system uptime from /proc/uptime
	cmd := exec.Command("sh", "-c", "awk '{print $1}' /proc/uptime")
	output, err := cmd.Output()
	if err != nil {
		return "0d 0h 0m"
	}

	uptimeSeconds, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		return "0d 0h 0m"
	}

	days := int(uptimeSeconds / 86400)
	hours := int((uptimeSeconds - float64(days*86400)) / 3600)
	minutes := int((uptimeSeconds - float64(days*86400) - float64(hours*3600)) / 60)

	return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
}

func (ws *MetricsWebSocketService) getLoadAverage() []float64 {
	// Get real load average from /proc/loadavg
	cmd := exec.Command("sh", "-c", "awk '{print $1, $2, $3}' /proc/loadavg")
	output, err := cmd.Output()
	if err != nil {
		return []float64{0.0, 0.0, 0.0}
	}

	fields := strings.Fields(strings.TrimSpace(string(output)))
	if len(fields) < 3 {
		return []float64{0.0, 0.0, 0.0}
	}

	load1, _ := strconv.ParseFloat(fields[0], 64)
	load5, _ := strconv.ParseFloat(fields[1], 64)
	load15, _ := strconv.ParseFloat(fields[2], 64)

	return []float64{load1, load5, load15}
}

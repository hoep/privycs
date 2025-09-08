package vpn

import (
	"context"
	"database/sql"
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
	_ "github.com/lib/pq"
)

// Global variables for simple VPN throughput calculation
var (
	lastVPNTotal     uint64
	lastVPNTimestamp time.Time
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
	db           *sql.DB
	agentID      string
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
	TotalRxBytes   uint64  `json:"total_rx_bytes"`
	TotalTxBytes   uint64  `json:"total_tx_bytes"`
	RxBytesPerSec  float64 `json:"rx_bytes_per_sec"`
	TxBytesPerSec  float64 `json:"tx_bytes_per_sec"`
	Throughput     float64 `json:"throughput_value"`
	ThroughputUnit string  `json:"throughput_unit"`
	ThroughputMbps float64 `json:"throughput_mbps"` // Backwards compatibility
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

	// Connect to database for WireGuard metrics
	dbConnString := os.Getenv("DATABASE_URL")
	if dbConnString == "" {
		dbConnString = "postgres://privycs_user:securepw@localhost:5432/privycs_db?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbConnString)
	if err != nil {
		log.Printf("Warning: Failed to connect to database for WebSocket metrics: %v", err)
	}

	agentID := os.Getenv("PRIVYCS_SERVER_ID")
	if agentID == "" {
		agentID = "agent-001"
	}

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
		db:         db,
		agentID:    agentID,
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
	log.Printf("DEBUG: collectSystemMetrics() called")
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
	if ws.db == nil {
		// Fallback to command-line if no database
		cmd := exec.Command("sudo", "wg", "show", "all", "dump")
		output, err := cmd.Output()
		if err != nil {
			return 0
		}
		// Count peers with recent handshakes (within 3 minutes)
		lines := strings.Split(string(output), "\n")
		count := 0
		for i, line := range lines {
			if i == 0 || line == "" {
				continue // Skip interface line
			}
			fields := strings.Split(line, "\t")
			if len(fields) >= 5 && fields[4] != "0" {
				if handshake, err := strconv.ParseInt(fields[4], 10, 64); err == nil {
					if time.Since(time.Unix(handshake, 0)) < 3*time.Minute {
						count++
					}
				}
			}
		}
		return count
	}

	// Query database for connected peers
	var count int
	err := ws.db.QueryRow(`
		SELECT COUNT(*) FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1 AND p.is_connected = true`,
		ws.agentID,
	).Scan(&count)
	if err != nil {
		log.Printf("Error querying connected peers: %v", err)
		return 0
	}
	return count
}

func (ws *MetricsWebSocketService) getVPNTotalPeers() int {
	if ws.db == nil {
		// Fallback to command-line if no database
		cmd := exec.Command("sh", "-c", "sudo wg show all | grep '^peer' | wc -l 2>/dev/null || echo 0")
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

	// Query database for total peers
	var count int
	err := ws.db.QueryRow(`
		SELECT COUNT(*) FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1`,
		ws.agentID,
	).Scan(&count)
	if err != nil {
		log.Printf("Error querying total peers: %v", err)
		return 0
	}
	return count
}

func (ws *MetricsWebSocketService) getVPNInterfaceMetrics() []VPNInterfaceMetrics {
	if ws.db == nil {
		return ws.getVPNInterfaceMetricsFromCommand()
	}

	return ws.getVPNInterfaceMetricsFromDB()
}

// getVPNInterfaceMetricsFromCommand gets metrics using command-line fallback
func (ws *MetricsWebSocketService) getVPNInterfaceMetricsFromCommand() []VPNInterfaceMetrics {
	interfaces := []VPNInterfaceMetrics{}

	cmd := exec.Command("sudo", "wg", "show", "all")
	output, err := cmd.Output()
	if err != nil {
		return interfaces
	}

	lines := strings.Split(string(output), "\n")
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
			if currentInterface != "" {
				interfaces = append(interfaces, ws.createInterfaceMetrics(
					currentInterface, peerCount, lastHandshake, rxBytes, txBytes))
			}
			currentInterface, peerCount, lastHandshake, rxBytes, txBytes = ws.resetInterfaceCounters(line)
		} else if strings.HasPrefix(line, "peer: ") {
			peerCount++
		} else if strings.HasPrefix(line, "latest handshake: ") {
			lastHandshake = ws.parseHandshakeTime(line)
		} else if strings.HasPrefix(line, "transfer: ") {
			rxBytes, txBytes = ws.parseTransferBytes(line)
		}
	}

	if currentInterface != "" {
		interfaces = append(interfaces, ws.createInterfaceMetrics(
			currentInterface, peerCount, lastHandshake, rxBytes, txBytes))
	}
	return interfaces
}

// getVPNInterfaceMetricsFromDB gets metrics from database
func (ws *MetricsWebSocketService) getVPNInterfaceMetricsFromDB() []VPNInterfaceMetrics {
	interfaces := []VPNInterfaceMetrics{}

	rows, err := ws.db.Query(`
		SELECT 
			i.interface_name,
			i.interface_type,
			i.status,
			COUNT(CASE WHEN p.is_connected THEN 1 END) as connected_peers,
			MAX(p.last_handshake) as last_handshake,
			COALESCE(SUM(p.rx_bytes), 0) as rx_bytes,
			COALESCE(SUM(p.tx_bytes), 0) as tx_bytes
		FROM wireguard_interfaces i
		LEFT JOIN wireguard_peers p ON i.id = p.interface_id
		WHERE i.agent_id = $1
		GROUP BY i.interface_name, i.interface_type, i.status`,
		ws.agentID,
	)
	if err != nil {
		log.Printf("Error querying interface metrics: %v", err)
		return interfaces
	}
	defer rows.Close()

	for rows.Next() {
		var iface VPNInterfaceMetrics
		var lastHandshake sql.NullTime
		err := rows.Scan(
			&iface.Name,
			&iface.Type,
			&iface.Status,
			&iface.ConnectedPeers,
			&lastHandshake,
			&iface.RxBytes,
			&iface.TxBytes,
		)
		if err != nil {
			log.Printf("Error scanning interface metrics: %v", err)
			continue
		}
		if lastHandshake.Valid {
			iface.LastHandshake = lastHandshake.Time
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

// createInterfaceMetrics creates a VPNInterfaceMetrics instance
func (ws *MetricsWebSocketService) createInterfaceMetrics(name string, peerCount int,
	lastHandshake time.Time, rxBytes, txBytes uint64) VPNInterfaceMetrics {
	return VPNInterfaceMetrics{
		Name:           name,
		Type:           "wireguard",
		Status:         "active",
		ConnectedPeers: peerCount,
		LastHandshake:  lastHandshake,
		RxBytes:        rxBytes,
		TxBytes:        txBytes,
	}
}

// resetInterfaceCounters resets counters for a new interface
func (ws *MetricsWebSocketService) resetInterfaceCounters(line string) (string, int, time.Time, uint64, uint64) {
	return strings.TrimPrefix(line, "interface: "), 0, time.Time{}, 0, 0
}

// parseHandshakeTime parses handshake timestamp from line
func (ws *MetricsWebSocketService) parseHandshakeTime(line string) time.Time {
	handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
	if handshakeStr != "never" {
		if t, err := time.Parse("2006-01-02 15:04:05", handshakeStr); err == nil {
			return t
		}
	}
	return time.Time{}
}

// parseTransferBytes parses rx/tx bytes from transfer line
func (ws *MetricsWebSocketService) parseTransferBytes(line string) (uint64, uint64) {
	transferStr := strings.TrimPrefix(line, "transfer: ")
	parts := strings.Split(transferStr, " received, ")
	if len(parts) != 2 {
		return 0, 0
	}

	rxBytes := ws.parseByteValue(parts[0])
	txBytes := ws.parseByteValue(strings.TrimSuffix(parts[1], " sent"))
	return rxBytes, txBytes
}

// parseByteValue parses byte value with unit suffix
func (ws *MetricsWebSocketService) parseByteValue(input string) uint64 {
	cleanInput := strings.TrimSuffix(input, " KiB")
	cleanInput = strings.TrimSuffix(cleanInput, " MiB")
	cleanInput = strings.TrimSuffix(cleanInput, " GiB")

	if value, err := strconv.ParseUint(cleanInput, 10, 64); err == nil {
		return value * 1024 // Convert to bytes
	}
	return 0
}

func (ws *MetricsWebSocketService) getVPNTrafficMetrics() VPNTrafficMetrics {
	log.Printf("DEBUG: getVPNTrafficMetrics() called, ws.db == nil? %v", ws.db == nil)
	if ws.db == nil {
		log.Printf("DEBUG: Using fallback /proc/net/dev path (no database)")
		// Fallback to /proc/net/dev for interfaces starting with 'wg'
		var totalRx, totalTx uint64
		cmd := exec.Command("sh", "-c", "cat /proc/net/dev | grep 'wg' | awk '{rx+=$2; tx+=$10} END {print rx, tx}' 2>/dev/null || echo '0 0'")
		output, err := cmd.Output()
		if err == nil {
			fields := strings.Fields(strings.TrimSpace(string(output)))
			if len(fields) >= 2 {
				totalRx, _ = strconv.ParseUint(fields[0], 10, 64)
				totalTx, _ = strconv.ParseUint(fields[1], 10, 64)
			}
		}
		totalTrafficMB := float64(totalRx+totalTx) / (1024 * 1024)
		throughputMbps := totalTrafficMB / 8

		var throughputValue float64
		var throughputUnit string
		if throughputMbps < 0.1 {
			throughputKbps := throughputMbps * 1024 // Convert MB/s to kB/s
			throughputValue = math.Round(throughputKbps*10) / 10
			throughputUnit = "kB/s"
		} else {
			throughputValue = math.Round(throughputMbps*10) / 10
			throughputUnit = "MB/s"
		}

		return VPNTrafficMetrics{
			TotalRxBytes:   totalRx,
			TotalTxBytes:   totalTx,
			RxBytesPerSec:  0,
			TxBytesPerSec:  0,
			Throughput:     throughputValue,
			ThroughputUnit: throughputUnit,
			ThroughputMbps: math.Round(throughputMbps*10) / 10, // Backwards compatibility
		}
	}

	log.Printf("DEBUG: Using database-enabled path")
	// Simple approach: Get current VPN interface totals DIRECTLY from /proc/net/dev and compare with last measurement
	var currentRx, currentTx uint64

	// Read LIVE data directly from /proc/net/dev for all wg* interfaces
	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | grep 'wg' | awk '{rx+=$2; tx+=$10} END {print rx, tx}' 2>/dev/null || echo '0 0'")
	output, err := cmd.Output()
	if err == nil {
		fields := strings.Fields(strings.TrimSpace(string(output)))
		if len(fields) >= 2 {
			currentRx, _ = strconv.ParseUint(fields[0], 10, 64)
			currentTx, _ = strconv.ParseUint(fields[1], 10, 64)
		}
	}

	currentTotal := currentRx + currentTx
	currentTime := time.Now()

	// DEBUG: Always log the current values
	log.Printf("DEBUG: currentRx=%d, currentTx=%d, currentTotal=%d", currentRx, currentTx, currentTotal)

	var throughputMbps float64
	var throughputValue float64
	var throughputUnit string = "MB/s"
	var rxBytesPerSec, txBytesPerSec float64

	// Global variables for simple comparison (defined at package level)
	if lastVPNTotal > 0 && !lastVPNTimestamp.IsZero() {
		timeDelta := currentTime.Sub(lastVPNTimestamp).Seconds()
		if timeDelta > 0 && currentTotal >= lastVPNTotal {
			bytesDelta := float64(currentTotal - lastVPNTotal)
			bytesPerSec := bytesDelta / timeDelta
			throughputMbps = (bytesPerSec * 8) / (1024 * 1024) // Convert to Mbps

			// Dynamic unit selection: kB/s for < 0.1 MB/s, MB/s for >= 0.1 MB/s
			if throughputMbps < 0.1 {
				// Show as kB/s if less than 0.1 MB/s
				throughputKbps := (bytesPerSec * 8) / (1024) // Convert to kbps
				throughputValue = math.Round(throughputKbps*10) / 10
				throughputUnit = "kB/s"
				log.Printf("VPN throughput calc: current=%d, last=%d, delta=%.0f bytes, time=%.1fs, rate=%.1f kB/s",
					currentTotal, lastVPNTotal, bytesDelta, timeDelta, throughputValue)
			} else {
				// Show as MB/s for larger values
				throughputValue = math.Round(throughputMbps*100) / 100
				throughputUnit = "MB/s"
				log.Printf("VPN throughput calc: current=%d, last=%d, delta=%.0f bytes, time=%.1fs, rate=%.2f MB/s",
					currentTotal, lastVPNTotal, bytesDelta, timeDelta, throughputValue)
			}

			// Split roughly into RX/TX rates (estimate)
			rxBytesPerSec = bytesPerSec * 0.3
			txBytesPerSec = bytesPerSec * 0.7
		} else if currentTotal < lastVPNTotal {
			// Handle counter reset (interface restart)
			log.Printf("VPN counter reset detected: current=%d < last=%d", currentTotal, lastVPNTotal)
		}
	}

	// Update for next measurement
	lastVPNTotal = currentTotal
	lastVPNTimestamp = currentTime

	return VPNTrafficMetrics{
		TotalRxBytes:   currentRx,
		TotalTxBytes:   currentTx,
		RxBytesPerSec:  rxBytesPerSec,
		TxBytesPerSec:  txBytesPerSec,
		Throughput:     throughputValue,
		ThroughputUnit: throughputUnit,
		ThroughputMbps: math.Round(throughputMbps*100) / 100, // Backwards compatibility
	}
}

func (ws *MetricsWebSocketService) getVPNPerformanceMetrics() VPNPerformanceMetrics {
	log.Printf("DEBUG: getVPNPerformanceMetrics() ENTRY - function called")
	// Use real interface error rates instead of simulated ping data
	realPacketLoss := ws.calculateRealPacketLoss()
	log.Printf("DEBUG: calculateRealPacketLoss() returned: %.2f%%", realPacketLoss)
	log.Printf("DEBUG: getVPNPerformanceMetrics() ws.db == nil? %v", ws.db == nil)

	if ws.db == nil {
		log.Printf("DEBUG: Taking NON-DATABASE fallback path")
		// Fallback to basic metrics with real packet loss
		result := VPNPerformanceMetrics{
			Latency:      23.6, // Keep simulated latency for now
			PacketLoss:   realPacketLoss,
			Jitter:       0.0,
			Availability: 100.0 - realPacketLoss, // Availability based on packet success
		}
		log.Printf("DEBUG: NON-DB RETURNING: Latency=%.1f, PacketLoss=%.2f%%, Availability=%.1f%%",
			result.Latency, result.PacketLoss, result.Availability)
		return result
	}
	log.Printf("DEBUG: Taking DATABASE path")

	// Get active peers with endpoints for ping testing
	rows, err := ws.db.Query(`
		SELECT p.endpoint, p.allowed_ips
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1 AND p.is_connected = true 
		  AND (p.endpoint IS NOT NULL OR p.allowed_ips IS NOT NULL)`,
		ws.agentID,
	)
	if err != nil {
		log.Printf("Error querying active peers: %v", err)
		return VPNPerformanceMetrics{Latency: 0, PacketLoss: 0, Jitter: 0, Availability: 0}
	}
	defer rows.Close()

	var latencies []float64
	// DISABLED: ping-based packet loss calculation replaced with real interface errors

	for rows.Next() {
		var endpoint sql.NullString
		var allowedIPs sql.NullString
		if err := rows.Scan(&endpoint, &allowedIPs); err != nil {
			continue
		}

		// Only collect latency for responsive peers, skip packet loss simulation
		var pingTarget string
		if endpoint.Valid && endpoint.String != "(none)" && endpoint.String != "" {
			parts := strings.Split(endpoint.String, ":")
			if len(parts) > 0 {
				pingTarget = strings.Trim(parts[0], "[]")
			}
		} else if allowedIPs.Valid {
			ips := strings.Split(allowedIPs.String, ",")
			if len(ips) > 0 {
				firstIP := strings.TrimSpace(ips[0])
				if strings.Contains(firstIP, "/") {
					parts := strings.Split(firstIP, "/")
					if len(parts) > 0 {
						pingTarget = parts[0]
					}
				} else {
					pingTarget = firstIP
				}
			}
		}

		// Only ping for latency measurement, don't count failures as packet loss
		if pingTarget != "" {
			latency := ws.pingHost(pingTarget)
			if latency > 0 {
				latencies = append(latencies, latency)
			}
			// Note: We don't increment packetLossCount here anymore
		}
	}

	// Calculate metrics
	avgLatency := 0.0
	if len(latencies) > 0 {
		var sum float64
		for _, lat := range latencies {
			sum += lat
		}
		avgLatency = sum / float64(len(latencies))
	}

	// Note: Now using realPacketLoss from interface errors instead of ping simulation

	result := VPNPerformanceMetrics{
		Latency:      math.Round(avgLatency*10) / 10,
		PacketLoss:   realPacketLoss,                             // Use real packet loss instead of ping simulation
		Jitter:       0.0,                                        // Would need multiple ping measurements for jitter calculation
		Availability: math.Round((100.0-realPacketLoss)*10) / 10, // Based on real packet success
	}
	log.Printf("DEBUG: getVPNPerformanceMetrics() RETURNING: Latency=%.1f, PacketLoss=%.2f%%, Availability=%.1f%%",
		result.Latency, result.PacketLoss, result.Availability)
	return result
}

// pingHost pings a host and returns latency in milliseconds (WebSocket version)
func (ws *MetricsWebSocketService) pingHost(host string) float64 {
	// Use a single quick ping with 1 second timeout
	cmd := exec.Command("ping", "-c", "1", "-W", "1", host)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	// Parse latency from ping output
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "time=") {
			// Extract time=X.Y ms
			parts := strings.Split(line, "time=")
			if len(parts) >= 2 {
				timePart := strings.Split(parts[1], " ")
				if len(timePart) >= 1 {
					if latency, err := strconv.ParseFloat(timePart[0], 64); err == nil {
						return latency
					}
				}
			}
		}
	}

	return 0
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

// calculateRealPacketLoss calculates packet loss based on real interface error rates
func (ws *MetricsWebSocketService) calculateRealPacketLoss() float64 {
	// Read VPN interface error rates from /proc/net/dev
	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | grep 'wg' | awk '{errors+=$3+$11; packets+=$2+$10} END {if(packets>0) print (errors/packets)*100; else print 0}'")
	output, err := cmd.Output()
	if err != nil {
		log.Printf("DEBUG: calculateRealPacketLoss() command error: %v", err)
		return 0.0
	}

	packetLossStr := strings.TrimSpace(string(output))
	if packetLossStr == "" {
		log.Printf("DEBUG: calculateRealPacketLoss() empty output")
		return 0.0
	}

	packetLoss, err := strconv.ParseFloat(packetLossStr, 64)
	if err != nil {
		log.Printf("DEBUG: calculateRealPacketLoss() parse error: %v, raw output: '%s'", err, packetLossStr)
		return 0.0
	}

	result := math.Max(0, math.Min(100, math.Round(packetLoss*10)/10))
	log.Printf("DEBUG: calculateRealPacketLoss() raw: %f, rounded: %f", packetLoss, result)
	return result
}

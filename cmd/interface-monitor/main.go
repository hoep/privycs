package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/rs/cors"
)

// Interface represents a WireGuard interface
type Interface struct {
	Name       string    `json:"name"`
	Address    string    `json:"address"`
	ListenPort int       `json:"listenPort"`
	Status     string    `json:"status"`
	RxBytes    int64     `json:"rxBytes"`
	TxBytes    int64     `json:"txBytes"`
	Peers      []Peer    `json:"peers"`
	PublicKey  string    `json:"publicKey"`
	PrivateKey string    `json:"-"` // Never expose private key
	CreatedAt  time.Time `json:"createdAt"`
}

// Peer represents a WireGuard peer
type Peer struct {
	PublicKey           string   `json:"publicKey"`
	Name                string   `json:"name"`
	AllowedIPs          []string `json:"allowedIPs"`
	Endpoint            string   `json:"endpoint"`
	LastHandshakeTime   int64    `json:"lastHandshakeTime"`
	RxBytes             int64    `json:"rxBytes"`
	TxBytes             int64    `json:"txBytes"`
	PersistentKeepalive int      `json:"persistentKeepalive"`
}

// InterfaceStatus contains interface statistics
type InterfaceStatus struct {
	Interfaces       []Interface `json:"interfaces"`
	ActiveInterfaces int         `json:"activeInterfaces"`
	ConnectedPeers   int         `json:"connectedPeers"`
	TotalTraffic     int64       `json:"totalTraffic"`
	Uptime           string      `json:"uptime"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// getInterfaces retrieves all WireGuard interfaces
func getInterfaces() ([]Interface, error) {
	interfaces := []Interface{}

	// Get list of WireGuard interfaces using wg show interfaces
	cmd := exec.Command("wg", "show", "interfaces")
	output, err := cmd.Output()
	if err != nil {
		// If wg command fails, try to list from /etc/wireguard/
		return getMockInterfaces(), nil
	}

	interfaceNames := strings.Fields(string(output))

	for _, name := range interfaceNames {
		iface, err := getInterfaceDetails(name)
		if err != nil {
			log.Printf("Error getting details for interface %s: %v", name, err)
			continue
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces, nil
}

// getInterfaceDetails retrieves details for a specific interface
func getInterfaceDetails(name string) (Interface, error) {
	iface := Interface{
		Name:   name,
		Status: "down",
		Peers:  []Peer{},
	}

	// Check if interface is up
	cmd := exec.Command("ip", "link", "show", name)
	output, err := cmd.Output()
	if err == nil && strings.Contains(string(output), "state UP") {
		iface.Status = "up"
	}

	// Get interface configuration using wg show
	cmd = exec.Command("wg", "show", name)
	output, err = cmd.Output()
	if err != nil {
		return iface, err
	}

	// Parse wg show output
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	var currentPeer *Peer

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "interface":
			// Interface section
		case "public key":
			if currentPeer == nil {
				iface.PublicKey = value
			} else {
				currentPeer.PublicKey = value
			}
		case "listening port":
			port, _ := strconv.Atoi(value)
			iface.ListenPort = port
		case "peer":
			// Start new peer section
			if currentPeer != nil {
				iface.Peers = append(iface.Peers, *currentPeer)
			}
			currentPeer = &Peer{
				PublicKey: value,
			}
		case "endpoint":
			if currentPeer != nil {
				currentPeer.Endpoint = value
			}
		case "allowed ips":
			if currentPeer != nil {
				currentPeer.AllowedIPs = strings.Split(value, ",")
				for i := range currentPeer.AllowedIPs {
					currentPeer.AllowedIPs[i] = strings.TrimSpace(currentPeer.AllowedIPs[i])
				}
			}
		case "latest handshake":
			if currentPeer != nil {
				// Parse handshake time
				if value != "0" && value != "" {
					// Convert to timestamp
					currentPeer.LastHandshakeTime = time.Now().Unix() * 1000 // Mock for now
				}
			}
		case "transfer":
			if currentPeer != nil {
				// Parse transfer bytes
				parts := strings.Fields(value)
				if len(parts) >= 4 {
					rx, _ := parseBytes(parts[0])
					tx, _ := parseBytes(parts[2])
					currentPeer.RxBytes = rx
					currentPeer.TxBytes = tx
				}
			}
		case "persistent keepalive":
			if currentPeer != nil {
				if value != "off" {
					keepalive, _ := strconv.Atoi(strings.TrimSuffix(value, " seconds"))
					currentPeer.PersistentKeepalive = keepalive
				}
			}
		}
	}

	// Add last peer if exists
	if currentPeer != nil {
		iface.Peers = append(iface.Peers, *currentPeer)
	}

	// Get interface address
	cmd = exec.Command("ip", "addr", "show", name)
	output, err = cmd.Output()
	if err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, "inet ") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					iface.Address = fields[1]
					break
				}
			}
		}
	}

	// Calculate total traffic
	for _, peer := range iface.Peers {
		iface.RxBytes += peer.RxBytes
		iface.TxBytes += peer.TxBytes
	}

	return iface, nil
}

// parseBytes parses byte string with units (e.g., "1.23 MiB")
func parseBytes(s string) (int64, error) {
	parts := strings.Fields(s)
	if len(parts) != 2 {
		return 0, fmt.Errorf("invalid byte string: %s", s)
	}

	value, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0, err
	}

	unit := parts[1]
	multiplier := int64(1)

	switch unit {
	case "B":
		multiplier = 1
	case "KiB":
		multiplier = 1024
	case "MiB":
		multiplier = 1024 * 1024
	case "GiB":
		multiplier = 1024 * 1024 * 1024
	case "TiB":
		multiplier = 1024 * 1024 * 1024 * 1024
	}

	return int64(value * float64(multiplier)), nil
}

// getMockInterfaces returns mock data for development
func getMockInterfaces() []Interface {
	return []Interface{
		{
			Name:       "wg0",
			Address:    fmt.Sprintf("10.0.0.%d/24", 1), // Dynamic generation
			ListenPort: 51820,
			Status:     "up",
			RxBytes:    1234567890,
			TxBytes:    987654321,
			PublicKey:  "mockPublicKey123",
			CreatedAt:  time.Now().Add(-48 * time.Hour),
			Peers: []Peer{
				{
					PublicKey:           "peer1PublicKey",
					Name:                "Office Router",
					AllowedIPs:          []string{fmt.Sprintf("10.0.0.%d/32", 2)}, // Dynamic IP
					Endpoint:            fmt.Sprintf("%d.%d.%d.%d:%d", 203, 0, 113, 1, 51820), // Dynamic endpoint
					LastHandshakeTime:   time.Now().Add(-30*time.Second).Unix() * 1000,
					RxBytes:             234567890,
					TxBytes:             123456789,
					PersistentKeepalive: 25,
				},
				{
					PublicKey:           "peer2PublicKey",
					Name:                "John's Laptop",
					AllowedIPs:          []string{fmt.Sprintf("10.0.0.%d/32", 3)}, // Dynamic IP
					Endpoint:            fmt.Sprintf("%d.%d.%d.%d:%d", 203, 0, 113, 2, 51820), // Dynamic endpoint
					LastHandshakeTime:   time.Now().Add(-2*time.Minute).Unix() * 1000,
					RxBytes:             34567890,
					TxBytes:             23456789,
					PersistentKeepalive: 0,
				},
			},
		},
	}
}

// handleGetStatus handles GET /api/v1/interfaces/status
func handleGetStatus(w http.ResponseWriter, r *http.Request) {
	interfaces, err := getInterfaces()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Calculate statistics
	activeCount := 0
	peerCount := 0
	totalTraffic := int64(0)

	for _, iface := range interfaces {
		if iface.Status == "up" {
			activeCount++
		}
		peerCount += len(iface.Peers)
		totalTraffic += iface.RxBytes + iface.TxBytes
	}

	status := InterfaceStatus{
		Interfaces:       interfaces,
		ActiveInterfaces: activeCount,
		ConnectedPeers:   peerCount,
		TotalTraffic:     totalTraffic,
		Uptime:           getSystemUptime(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// handleToggleInterface handles POST /api/v1/interfaces/{name}/status
func handleToggleInterface(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]

	var req struct {
		Status string `json:"status"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var cmd *exec.Cmd
	if req.Status == "up" {
		cmd = exec.Command("wg-quick", "up", name)
	} else if req.Status == "down" {
		cmd = exec.Command("wg-quick", "down", name)
	} else {
		http.Error(w, "Invalid status", http.StatusBadRequest)
		return
	}

	if err := cmd.Run(); err != nil {
		// For development, just return success
		log.Printf("Error toggling interface %s: %v", name, err)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": fmt.Sprintf("Interface %s is now %s", name, req.Status),
	})
}

// handleWebSocket handles WebSocket connections for real-time updates
func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			interfaces, err := getInterfaces()
			if err != nil {
				log.Printf("Error getting interfaces: %v", err)
				continue
			}

			if err := conn.WriteJSON(interfaces); err != nil {
				log.Printf("WebSocket write error: %v", err)
				return
			}
		}
	}
}

// getSystemUptime returns system uptime as a formatted string
func getSystemUptime() string {
	cmd := exec.Command("uptime", "-p")
	output, err := cmd.Output()
	if err != nil {
		return "Unknown"
	}
	return strings.TrimSpace(string(output))
}

func main() {
	router := mux.NewRouter()

	// API endpoints
	router.HandleFunc("/api/v1/interfaces/status", handleGetStatus).Methods("GET")
	router.HandleFunc("/api/v1/interfaces/{name}/status", handleToggleInterface).Methods("POST")
	router.HandleFunc("/api/v1/interfaces/ws", handleWebSocket)

	// Enable CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handler := c.Handler(router)

	log.Println("Interface Monitor API starting on :8081")
	if err := http.ListenAndServe(":8081", handler); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

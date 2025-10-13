package openvpn

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

// updateServerStatus updates the runtime status of a server instance
func (sm *ServerManager) updateServerStatus(instance *ServerInstance) {
	// Check if process is running via PID
	if instance.PID > 0 {
		if sm.isProcessRunning(instance.PID) {
			instance.IsRunning = true
			instance.Status = "running"
		} else {
			instance.IsRunning = false
			instance.PID = 0
			instance.Status = "stopped"
		}
	} else {
		// Try to find PID from PID file
		sm.updateServerPID(instance.Name)
	}

	// Update client information from status file
	sm.updateServerClients(instance)

	// Update statistics
	instance.Statistics = map[string]interface{}{
		"uptime_seconds": time.Since(instance.StartTime).Seconds(),
		"client_count":   instance.ClientCount,
		"bytes_received": instance.BytesReceived,
		"bytes_sent":     instance.BytesSent,
		"last_updated":   time.Now().Format(time.RFC3339),
	}
}

// updateServerPID updates the PID for a server instance
func (sm *ServerManager) updateServerPID(serverName string) {
	instance := sm.servers[serverName]
	if instance == nil {
		return
	}

	// Try to read PID from PID file
	if pidData, err := os.ReadFile(instance.PidPath); err == nil { // #nosec G304 -- PidPath is constructed from trusted pidDir in CreateServer
		if pid, err := strconv.Atoi(strings.TrimSpace(string(pidData))); err == nil {
			if sm.isProcessRunning(pid) {
				instance.PID = pid
				instance.IsRunning = true
				instance.Status = "running"
			}
		}
	}
}

// updateServerClients updates client information from status file
func (sm *ServerManager) updateServerClients(instance *ServerInstance) {
	if instance.StatusPath == "" {
		return
	}

	file, err := os.Open(instance.StatusPath) // #nosec G304 -- StatusPath is constructed from trusted logDir in CreateServer
	if err != nil {
		return
	}
	defer file.Close()

	var clients []*ConnectedClient
	var bytesReceived, bytesSent int64

	scanner := bufio.NewScanner(file)
	inClientList := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.HasPrefix(line, "OpenVPN CLIENT LIST") {
			inClientList = true
			continue
		}

		if strings.HasPrefix(line, "ROUTING TABLE") {
			inClientList = false
			continue
		}

		if inClientList && strings.Contains(line, ",") {
			parts := strings.Split(line, ",")
			if len(parts) >= 5 {
				client := &ConnectedClient{
					CommonName:     parts[0],
					RealAddress:    parts[1],
					VirtualAddress: parts[2],
				}

				if recv, err := strconv.ParseInt(parts[3], 10, 64); err == nil {
					client.BytesReceived = recv
					bytesReceived += recv
				}

				if sent, err := strconv.ParseInt(parts[4], 10, 64); err == nil {
					client.BytesSent = sent
					bytesSent += sent
				}

				if len(parts) >= 6 {
					if connTime, err := time.Parse("Mon Jan 2 15:04:05 2006", parts[5]); err == nil {
						client.ConnectedSince = connTime
					}
				}

				clients = append(clients, client)
			}
		}
	}

	instance.Clients = clients
	instance.ClientCount = len(clients)
	instance.BytesReceived = bytesReceived
	instance.BytesSent = bytesSent
}

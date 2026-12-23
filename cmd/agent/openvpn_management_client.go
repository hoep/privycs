package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OPENVPN MANAGEMENT INTERFACE CLIENT - PHASE 4.5
// ============================================================================
//
// This file implements a client for OpenVPN's management interface.
// The management interface allows querying status, killing clients,
// and getting load statistics.
//
// Protocol: Line-based text protocol over TCP
// Default Port: 7505 (configurable)
//
// Compliance:
// - Thread-safe operations with mutex
// - Proper connection management
// - Clean error handling

// OpenVPNManagementClient represents a connection to OpenVPN management interface
type OpenVPNManagementClient struct {
	address  string
	port     int
	password string
	conn     net.Conn
	reader   *bufio.Reader
	mutex    sync.Mutex
}

// OpenVPNStatus represents parsed status from management interface
type OpenVPNStatus struct {
	Clients []OpenVPNClientStatus
	Routes  []OpenVPNRoute
}

// OpenVPNClientStatus represents a connected client
type OpenVPNClientStatus struct {
	CommonName     string
	RealAddress    string
	VirtualAddress string
	BytesReceived  int64
	BytesSent      int64
	ConnectedSince int64
	LatencyMs      float64
}

// OpenVPNRoute represents a routing table entry
type OpenVPNRoute struct {
	VirtualAddress string
	CommonName     string
	RealAddress    string
	LastRef        int64
}

// LoadStats represents OpenVPN load statistics
type LoadStats struct {
	NumClients int
	BytesIn    int64
	BytesOut   int64
}

// NewOpenVPNManagementClient creates a new management client
func NewOpenVPNManagementClient(address string, port int, password string) *OpenVPNManagementClient {
	return &OpenVPNManagementClient{
		address:  address,
		port:     port,
		password: password,
	}
}

// ============================================================================
// TODO-4.5.2: Connect
// ============================================================================

// Connect establishes connection to management interface
func (c *OpenVPNManagementClient) Connect() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Connect to management interface
	addr := net.JoinHostPort(c.address, fmt.Sprintf("%d", c.port))
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %v", addr, err)
	}

	c.conn = conn
	c.reader = bufio.NewReader(conn)

	// Read welcome banner
	banner, err := c.reader.ReadString('\n')
	if err != nil {
		_ = c.conn.Close()
		return fmt.Errorf("failed to read banner: %v", err)
	}

	logger.Debug("Management interface connected: %s", strings.TrimSpace(banner))

	// Authenticate if password is set
	if c.password != "" {
		if _, err := c.conn.Write([]byte(c.password + "\n")); err != nil {
			_ = c.conn.Close()
			return fmt.Errorf("failed to send password: %v", err)
		}

		// Read auth response
		response, err := c.reader.ReadString('\n')
		if err != nil {
			_ = c.conn.Close()
			return fmt.Errorf("failed to read auth response: %v", err)
		}

		if !strings.Contains(response, "SUCCESS") {
			_ = c.conn.Close()
			return fmt.Errorf("authentication failed: %s", response)
		}
	}

	return nil
}

// ============================================================================
// TODO-4.5.3: Close
// ============================================================================

// Close closes the connection
func (c *OpenVPNManagementClient) Close() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.conn != nil {
		// Send quit command
		_, _ = c.conn.Write([]byte("quit\n"))
		return c.conn.Close()
	}

	return nil
}

// ============================================================================
// TODO-4.5.4: SendCommand
// ============================================================================

// managementCommandTimeout bounds one command, so an unresponsive server
// cannot block the caller forever.
const managementCommandTimeout = 10 * time.Second

// SendCommand sends a command and returns the response body, without the
// line that ended it.
func (c *OpenVPNManagementClient) SendCommand(cmd string) (string, error) {
	body, _, err := c.sendCommandWithStatus(cmd)
	return body, err
}

// sendCommandWithStatus sends a command and returns the response body and the
// line that ended it ("END", "SUCCESS: ..." or "ERROR: ..."). Single-line
// commands such as kill answer with nothing but that last line.
func (c *OpenVPNManagementClient) sendCommandWithStatus(cmd string) (body, status string, err error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.conn == nil {
		return "", "", fmt.Errorf("not connected")
	}

	_ = c.conn.SetDeadline(time.Now().Add(managementCommandTimeout))
	defer func() { _ = c.conn.SetDeadline(time.Time{}) }()

	// Send command
	if _, err := c.conn.Write([]byte(cmd + "\n")); err != nil {
		return "", "", fmt.Errorf("failed to send command: %v", err)
	}

	// Read response until END marker
	var response strings.Builder
	for {
		line, err := c.reader.ReadString('\n')
		if err != nil {
			return "", "", fmt.Errorf("failed to read response: %v", err)
		}

		line = strings.TrimSpace(line)

		// Check for end markers
		if line == "END" || strings.HasPrefix(line, "SUCCESS") || strings.HasPrefix(line, "ERROR") {
			return response.String(), line, nil
		}

		response.WriteString(line + "\n")
	}
}

// ============================================================================
// TODO-4.5.5: GetStatus
// ============================================================================

// GetStatus retrieves current OpenVPN status
func (c *OpenVPNManagementClient) GetStatus() (*OpenVPNStatus, error) {
	// Send status 2 command (machine-readable format)
	response, err := c.SendCommand("status 2")
	if err != nil {
		return nil, err
	}

	// Parse response
	status := &OpenVPNStatus{
		Clients: []OpenVPNClientStatus{},
		Routes:  []OpenVPNRoute{},
	}

	lines := strings.Split(response, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.Split(line, ",")
		if len(parts) < 2 {
			continue
		}

		switch parts[0] {
		case "CLIENT_LIST":
			// OpenVPN 2.7+ format:
			// CLIENT_LIST,<CN>,<Real Address>,<Virtual Address>,<Virtual IPv6 Address>,
			//   <Bytes Received>,<Bytes Sent>,<Connected Since>,<Connected Since (time_t)>,...
			// Fields: 0=CLIENT_LIST, 1=CN, 2=RealAddr, 3=VirtAddr, 4=VirtIPv6, 5=BytesRx, 6=BytesTx, 7=ConnSince, 8=ConnSince_t
			if len(parts) >= 9 {
				client := OpenVPNClientStatus{
					CommonName:     parts[1],
					RealAddress:    parts[2],
					VirtualAddress: parts[3],
				}
				// Parse numeric fields - note: parts[4] is Virtual IPv6 (often empty)
				_, _ = fmt.Sscanf(parts[5], "%d", &client.BytesReceived)
				_, _ = fmt.Sscanf(parts[6], "%d", &client.BytesSent)
				_, _ = fmt.Sscanf(parts[8], "%d", &client.ConnectedSince) // Use time_t format

				status.Clients = append(status.Clients, client)
			}

		case "ROUTING_TABLE":
			// OpenVPN 2.7+ format:
			// ROUTING_TABLE,<Virtual Address>,<CN>,<Real Address>,<Last Ref>,<Last Ref (time_t)>
			if len(parts) >= 6 {
				route := OpenVPNRoute{
					VirtualAddress: parts[1],
					CommonName:     parts[2],
					RealAddress:    parts[3],
				}
				_, _ = fmt.Sscanf(parts[5], "%d", &route.LastRef) // Use time_t format

				status.Routes = append(status.Routes, route)
			}
		}
	}

	return status, nil
}

// ============================================================================
// TODO-4.5.6: KillClient
// ============================================================================

// KillClient disconnects a client by common name
func (c *OpenVPNManagementClient) KillClient(cn string) error {
	response, status, err := c.sendCommandWithStatus(fmt.Sprintf("kill %s", cn))
	if err != nil {
		return err
	}

	if !strings.HasPrefix(status, "SUCCESS") && !strings.Contains(response, "killed") {
		return fmt.Errorf("failed to kill client: %s", strings.TrimSpace(response+status))
	}

	logger.Info("Client killed via management interface: %s", cn)
	return nil
}

// ============================================================================
// TODO-4.5.7: GetLoadStats
// ============================================================================

// GetLoadStats retrieves load statistics
// Note: load-stats returns "SUCCESS: nclients=X,bytesin=Y,bytesout=Z" on a single line
func (c *OpenVPNManagementClient) GetLoadStats() (*LoadStats, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.conn == nil {
		return nil, fmt.Errorf("not connected")
	}

	// Send command
	if _, err := c.conn.Write([]byte("load-stats\n")); err != nil {
		return nil, fmt.Errorf("failed to send load-stats: %v", err)
	}

	// Read response - expect "SUCCESS: nclients=X,bytesin=Y,bytesout=Z"
	line, err := c.reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read load-stats response: %v", err)
	}

	line = strings.TrimSpace(line)
	stats := &LoadStats{}

	// Parse format: "SUCCESS: nclients=1,bytesin=123456,bytesout=654321"
	if strings.HasPrefix(line, "SUCCESS:") {
		data := strings.TrimPrefix(line, "SUCCESS:")
		data = strings.TrimSpace(data)

		// Parse comma-separated key=value pairs
		parts := strings.Split(data, ",")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			switch {
			case strings.HasPrefix(part, "nclients="):
				_, _ = fmt.Sscanf(part, "nclients=%d", &stats.NumClients)
			case strings.HasPrefix(part, "bytesin="):
				_, _ = fmt.Sscanf(part, "bytesin=%d", &stats.BytesIn)
			case strings.HasPrefix(part, "bytesout="):
				_, _ = fmt.Sscanf(part, "bytesout=%d", &stats.BytesOut)
			}
		}
	}

	return stats, nil
}

// ============================================================================
// TODO-4.5.8: GetVersion
// ============================================================================

// GetVersion retrieves OpenVPN version
func (c *OpenVPNManagementClient) GetVersion() (string, error) {
	response, err := c.SendCommand("version")
	if err != nil {
		return "", err
	}

	lines := strings.Split(response, "\n")
	if len(lines) > 0 {
		return strings.TrimSpace(lines[0]), nil
	}

	return "", fmt.Errorf("no version information returned")
}

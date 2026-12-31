package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// TrafficFlowCollector collects network traffic flow data from conntrack/ss
type TrafficFlowCollector struct {
	agentID  string
	wsAgent  *WebSocketAgent
	interval time.Duration
	stopCh   chan bool
	stopped  bool
	mu       sync.Mutex
	// lastCounters holds each connection's cumulative byte counters from the
	// previous cycle (see toByteDeltas).
	lastCounters map[connectionKey][2]int64
}

// connectionKey identifies one conntrack connection across cycles.
type connectionKey struct {
	Protocol string
	SrcIP    string
	SrcPort  int
	DstIP    string
	DstPort  int
}

// toByteDeltas turns conntrack's cumulative per-connection counters into the
// bytes moved since the previous cycle. The gateway stores every report and
// sums them, so a 10 MB download that stayed open for 30 minutes counted as
// about 300 MB. A connection seen for the first time, or whose counter went
// down (a new connection with the same tuple), counts with its full value.
func (c *TrafficFlowCollector) toByteDeltas(flows []TrafficFlow) []TrafficFlow {
	current := make(map[connectionKey][2]int64, len(flows))
	out := make([]TrafficFlow, 0, len(flows))
	for _, f := range flows {
		key := connectionKey{f.Protocol, f.SrcIP, f.SrcPort, f.DstIP, f.DstPort}
		current[key] = [2]int64{f.RxBytes, f.TxBytes}
		if prev, ok := c.lastCounters[key]; ok && f.RxBytes >= prev[0] && f.TxBytes >= prev[1] {
			f.RxBytes -= prev[0]
			f.TxBytes -= prev[1]
		}
		out = append(out, f)
	}
	c.lastCounters = current
	return out
}

// TrafficFlow represents a single network flow
type TrafficFlow struct {
	Protocol        string `json:"protocol"`
	SrcIP           string `json:"src_ip"`
	DstIP           string `json:"dst_ip"`
	DstPort         int    `json:"dst_port"`
	SrcPort         int    `json:"-"` // only to tell connections apart (toByteDeltas)
	InterfaceName   string `json:"interface_name"`
	State           string `json:"state"`
	ProcessName     string `json:"process_name"`
	RxBytes         int64  `json:"rx_bytes"`
	TxBytes         int64  `json:"tx_bytes"`
	ConnectionCount int    `json:"connection_count"`
}

// NewTrafficFlowCollector creates a new traffic flow collector
func NewTrafficFlowCollector(agentID string, wsAgent *WebSocketAgent) *TrafficFlowCollector {
	return &TrafficFlowCollector{
		agentID:  agentID,
		wsAgent:  wsAgent,
		interval: 60 * time.Second,
		stopCh:   make(chan bool, 1),
	}
}

// Start begins periodic traffic flow collection
func (c *TrafficFlowCollector) Start(ctx context.Context) {
	logger.Info("TrafficFlowCollector started (interval: %v)", c.interval)

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	// Collect immediately on startup
	c.collectAndSend()

	for {
		select {
		case <-ticker.C:
			c.collectAndSend()
		case <-c.stopCh:
			logger.Info("TrafficFlowCollector stopped")
			return
		case <-ctx.Done():
			logger.Info("TrafficFlowCollector context cancelled")
			return
		}
	}
}

// Stop stops the traffic flow collector
func (c *TrafficFlowCollector) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped {
		return
	}
	c.stopped = true
	close(c.stopCh)
}

// UpdateInterval updates the collection interval
func (c *TrafficFlowCollector) UpdateInterval(intervalSec int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.interval = time.Duration(intervalSec) * time.Second
	logger.Info("TrafficFlowCollector interval updated to %ds", intervalSec)
}

func (c *TrafficFlowCollector) collectAndSend() {
	flows := c.collectFlows()
	if len(flows) == 0 {
		logger.Debug("No VPN traffic flows detected")
		return
	}

	// Bytes since the last cycle, then aggregate by (protocol, src_ip, dst_ip,
	// dst_port) to reduce message size
	aggregated := c.aggregateFlows(c.toByteDeltas(flows))

	// Convert to serializable slice
	flowData := make([]map[string]interface{}, 0, len(aggregated))
	for _, f := range aggregated {
		flowData = append(flowData, map[string]interface{}{
			"protocol":         f.Protocol,
			"src_ip":           f.SrcIP,
			"dst_ip":           f.DstIP,
			"dst_port":         f.DstPort,
			"interface_name":   f.InterfaceName,
			"state":            f.State,
			"process_name":     f.ProcessName,
			"rx_bytes":         f.RxBytes,
			"tx_bytes":         f.TxBytes,
			"connection_count": f.ConnectionCount,
		})
	}

	msg := GatewayMessage{
		Type:      "traffic_flow_report",
		AgentID:   c.agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"flows":      flowData,
			"flow_count": len(flowData),
		},
	}

	if err := c.wsAgent.SendMessage(msg); err != nil {
		logNotSent(logger.Warning, "Failed to send traffic flow report: %v", err)
	} else {
		logger.Debug("Traffic flow report sent: %d aggregated flows", len(flowData))
	}
}

func (c *TrafficFlowCollector) collectFlows() []TrafficFlow {
	// Ensure conntrack accounting is enabled (required for byte counters)
	c.ensureConntrackAccounting()

	// Primary: conntrack -L command (works on all modern kernels)
	flows := c.readConntrack()
	if len(flows) > 0 {
		return flows
	}

	// Fallback: ss -tnpH (no byte counters but still connection tracking)
	return c.readSS()
}

// ensureConntrackAccounting enables conntrack byte/packet counters in the kernel
func (c *TrafficFlowCollector) ensureConntrackAccounting() {
	cmd := execCommand("sysctl", "-w", "net.netfilter.nf_conntrack_acct=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		logger.Debug("Failed to enable conntrack accounting: %v (%s)", err, string(out))
	}
}

func (c *TrafficFlowCollector) readConntrack() []TrafficFlow {
	// Use conntrack CLI tool (works when /proc/net/nf_conntrack doesn't exist)
	cmd := execCommand("conntrack", "-L", "-o", "extended")
	out, err := cmd.Output()
	if err != nil {
		// Fallback: try /proc/net/nf_conntrack
		f, ferr := os.Open("/proc/net/nf_conntrack")
		if ferr != nil {
			logger.Debug("conntrack not available: %v", err)
			return nil
		}
		defer f.Close()
		out, _ = io.ReadAll(f)
	}

	var flows []TrafficFlow
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := scanner.Text()
		flow := c.parseConntrackLine(line)
		if flow != nil && c.isVPNRelevant(flow.SrcIP, flow.DstIP) {
			flows = append(flows, *flow)
		}
	}
	return flows
}

func (c *TrafficFlowCollector) parseConntrackLine(line string) *TrafficFlow {
	fields := strings.Fields(line)
	if len(fields) < 6 {
		return nil
	}

	flow := &TrafficFlow{
		ConnectionCount: 1,
	}

	// Field 0: ipvX (e.g., "ipv4")
	// Field 1: protocol number
	// Field 2: protocol name (e.g., "tcp", "udp")
	if len(fields) > 2 {
		// nf_conntrack format: "ipv4     2 tcp      6 431995 ESTABLISHED ..."
		proto := fields[2]
		switch {
		case proto == "6" || strings.EqualFold(fields[2], "tcp"):
			flow.Protocol = "tcp"
		case proto == "17" || strings.EqualFold(fields[2], "udp"):
			flow.Protocol = "udp"
		default:
			flow.Protocol = proto
		}
	}

	// Parse key=value pairs
	for _, field := range fields {
		switch {
		case strings.HasPrefix(field, "src="):
			if flow.SrcIP == "" {
				flow.SrcIP = normalizeIP(strings.TrimPrefix(field, "src="))
			}
		case strings.HasPrefix(field, "dst="):
			if flow.DstIP == "" {
				flow.DstIP = normalizeIP(strings.TrimPrefix(field, "dst="))
			}
		case strings.HasPrefix(field, "sport="):
			if flow.SrcPort == 0 {
				port, _ := strconv.Atoi(strings.TrimPrefix(field, "sport="))
				flow.SrcPort = port
			}
		case strings.HasPrefix(field, "dport="):
			if flow.DstPort == 0 {
				port, _ := strconv.Atoi(strings.TrimPrefix(field, "dport="))
				flow.DstPort = port
			}
		case strings.HasPrefix(field, "bytes="):
			bytes, _ := strconv.ParseInt(strings.TrimPrefix(field, "bytes="), 10, 64)
			if flow.TxBytes == 0 {
				flow.TxBytes = bytes
			} else {
				flow.RxBytes = bytes
			}
		}
		// State detection
		if field == "ESTABLISHED" || field == "SYN_SENT" || field == "TIME_WAIT" ||
			field == "CLOSE_WAIT" || field == "FIN_WAIT" || field == "ASSURED" {
			flow.State = field
		}
	}

	if flow.SrcIP == "" || flow.DstIP == "" {
		return nil
	}

	return flow
}

func (c *TrafficFlowCollector) readSS() []TrafficFlow {
	// Fallback: ss -tnpH (no header, tcp, numeric, process)
	cmd := execCommand("ss", "-tnpH")
	out, err := cmd.Output()
	if err != nil {
		logger.Debug("ss command failed: %v", err)
		return nil
	}

	var flows []TrafficFlow
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := scanner.Text()
		flow := c.parseSSLine(line)
		if flow != nil && c.isVPNRelevant(flow.SrcIP, flow.DstIP) {
			flows = append(flows, *flow)
		}
	}
	return flows
}

func (c *TrafficFlowCollector) parseSSLine(line string) *TrafficFlow {
	fields := strings.Fields(line)
	if len(fields) < 5 {
		return nil
	}

	flow := &TrafficFlow{
		Protocol:        "tcp",
		State:           fields[0],
		ConnectionCount: 1,
	}

	// Parse local address (field 3) and remote address (field 4)
	// Format: ip:port or [ipv6]:port
	srcHost, _, _ := parseSSAddress(fields[3])
	dstHost, dstPort, _ := parseSSAddress(fields[4])

	flow.SrcIP = srcHost
	flow.DstIP = dstHost
	flow.DstPort = dstPort

	// Parse process name from field 5+ (format: users:(("process",pid=123,fd=4)))
	if len(fields) > 5 {
		procField := strings.Join(fields[5:], " ")
		if idx := strings.Index(procField, "((\""); idx >= 0 {
			end := strings.Index(procField[idx+3:], "\"")
			if end >= 0 {
				flow.ProcessName = procField[idx+3 : idx+3+end]
			}
		}
	}

	return flow
}

func parseSSAddress(addr string) (string, int, error) {
	// Handle IPv6 [::1]:port
	if strings.HasPrefix(addr, "[") {
		closeBracket := strings.LastIndex(addr, "]")
		if closeBracket < 0 {
			return addr, 0, fmt.Errorf("invalid IPv6 address")
		}
		host := addr[1:closeBracket]
		portStr := ""
		if closeBracket+2 < len(addr) {
			portStr = addr[closeBracket+2:]
		}
		port, _ := strconv.Atoi(portStr)
		return host, port, nil
	}

	// Handle IPv4 ip:port
	lastColon := strings.LastIndex(addr, ":")
	if lastColon < 0 {
		return addr, 0, nil
	}
	host := addr[:lastColon]
	port, _ := strconv.Atoi(addr[lastColon+1:])
	return host, port, nil
}

// normalizeIP strips IPv4-mapped IPv6 prefix (::ffff:10.100.10.5 -> 10.100.10.5)
func normalizeIP(ip string) string {
	if strings.HasPrefix(ip, "::ffff:") {
		return strings.TrimPrefix(ip, "::ffff:")
	}
	return ip
}

// isVPNRelevant filters to VPN-relevant subnets (10.x.x.x private ranges)
func (c *TrafficFlowCollector) isVPNRelevant(srcIP, dstIP string) bool {
	return isVPNPrivateIP(srcIP) || isVPNPrivateIP(dstIP)
}

func isVPNPrivateIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}
	// 10.0.0.0/8
	if ip4 := ip.To4(); ip4 != nil && ip4[0] == 10 {
		return true
	}
	// 172.16.0.0/12
	if ip4 := ip.To4(); ip4 != nil && ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31 {
		return true
	}
	// 192.168.0.0/16
	if ip4 := ip.To4(); ip4 != nil && ip4[0] == 192 && ip4[1] == 168 {
		return true
	}
	return false
}

func (c *TrafficFlowCollector) aggregateFlows(flows []TrafficFlow) []TrafficFlow {
	type flowKey struct {
		Protocol string
		SrcIP    string
		DstIP    string
		DstPort  int
	}

	agg := make(map[flowKey]*TrafficFlow)
	for _, f := range flows {
		key := flowKey{f.Protocol, f.SrcIP, f.DstIP, f.DstPort}
		if existing, ok := agg[key]; ok {
			existing.RxBytes += f.RxBytes
			existing.TxBytes += f.TxBytes
			existing.ConnectionCount++
			if existing.State == "" {
				existing.State = f.State
			}
			if existing.ProcessName == "" {
				existing.ProcessName = f.ProcessName
			}
			if existing.InterfaceName == "" {
				existing.InterfaceName = f.InterfaceName
			}
		} else {
			copy := f
			agg[key] = &copy
		}
	}

	result := make([]TrafficFlow, 0, len(agg))
	for _, v := range agg {
		result = append(result, *v)
	}
	return result
}

// handleTrafficFlowConfig handles gateway config update for traffic flow collection
func (w *WebSocketAgent) handleTrafficFlowConfig(msg GatewayMessage) {
	logger.Info("Received traffic_flow_config from gateway")
	if intervalSec, ok := msg.Data["interval_seconds"].(float64); ok && w.trafficFlowCollector != nil {
		w.trafficFlowCollector.UpdateInterval(int(intervalSec))
	}
}

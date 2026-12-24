package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// PeerMetricsResponse represents the complete peer analytics response
type PeerMetricsResponse struct {
	Metrics           *PeerMetrics          `json:"metrics"`
	Traffic           []TrafficDataPoint    `json:"traffic"`
	Peers             []PeerStatistics      `json:"peers"`
	ConnectionHistory []PeerConnectionPoint `json:"connection_history"`
	DataSource        DataSourceInfo        `json:"data_source"`
}

// PeerConnectionPoint represents a peer's connection status at a specific time
type PeerConnectionPoint struct {
	Timestamp   time.Time `json:"timestamp"`
	PeerName    string    `json:"peer_name"`
	PeerID      int       `json:"peer_id"`
	IsConnected bool      `json:"is_connected"`
}

// DataSourceInfo provides information about the data source used
type DataSourceInfo struct {
	TableName    string `json:"table_name"`
	Type         string `json:"type"`       // "raw", "hourly", "daily"
	TimeRange    string `json:"time_range"` // "1h", "1d", "1w", "1m", "1y"
	DataPoints   int    `json:"data_points"`
	IsAggregated bool   `json:"is_aggregated"`
}

// PeerMetrics represents aggregated peer metrics
type PeerMetrics struct {
	TotalTrafficBytes      int64   `json:"total_traffic_bytes"`
	ActiveConnections      int     `json:"active_connections"`
	AvgHandshakeAgeSeconds float64 `json:"avg_handshake_age_seconds"`
	ConnectionStability    float64 `json:"connection_stability"`
	TotalRxBytes           int64   `json:"total_rx_bytes"`
	TotalTxBytes           int64   `json:"total_tx_bytes"`
}

// TrafficDataPoint represents a traffic data point over time
type TrafficDataPoint struct {
	Timestamp time.Time `json:"timestamp"`
	RxBytes   int64     `json:"rx_bytes"`
	TxBytes   int64     `json:"tx_bytes"`
}

// PeerStatistics represents individual peer statistics
type PeerStatistics struct {
	ID            int        `json:"id"`
	PeerName      string     `json:"peer_name"`
	InterfaceName string     `json:"interface_name"`
	AgentID       string     `json:"agent_id"`
	IsConnected   bool       `json:"is_connected"`
	TransferRx    int64      `json:"transfer_rx"`
	TransferTx    int64      `json:"transfer_tx"`
	LastHandshake *time.Time `json:"last_handshake"`
}

// HandleGetPeerAnalytics retrieves peer analytics data with adaptive table selection
// GET /api/v1/analytics/peer-metrics?time_range=1h&peer_id=123
func (g *Gateway) HandleGetPeerAnalytics(w http.ResponseWriter, r *http.Request) {
	logger.Info("[PEER-ANALYTICS] Handler called: %s %s", r.Method, r.URL.String())

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	q := r.URL.Query()
	timeRange := q.Get("time_range")
	if timeRange == "" {
		timeRange = "1h"
	}
	tableName := services.SelectAdaptiveTable(timeRange)
	filter := repository.VPNPeerFilter{
		Tier: strings.TrimPrefix(tableName, "peer_traffic_metrics_"), Since: services.CalculateStartTime(timeRange),
		AgentID: q.Get("agent_id"), InterfaceName: q.Get("interface_name"),
	}
	if text := q.Get("peer_id"); text != "" && text != "all" {
		id, err := strconv.Atoi(text)
		if err != nil || id == 0 {
			respondWithError(w, http.StatusBadRequest, "Invalid peer_id", err)
			return
		}
		filter.PeerID = id
	}

	metrics, traffic, peers, connectionHistory, err := loadPeerAnalytics(ctx, repository.NewVPNAnalyticsRepository(g.dbManager.GetDB), filter)
	if err != nil {
		logger.Error("Failed to load the peer analytics: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the peer analytics", err)
		return
	}

	// Determine data source type
	dataType := "raw"
	isAggregated := false
	switch tableName {
	case "peer_traffic_metrics_1min":
		dataType = "1min"
		isAggregated = true
	case "peer_traffic_metrics_hourly":
		dataType = "hourly"
		isAggregated = true
	case "peer_traffic_metrics_daily":
		dataType = "daily"
		isAggregated = true
	}

	// Return combined response
	response := PeerMetricsResponse{
		Metrics:           metrics,
		Traffic:           traffic,
		Peers:             peers,
		ConnectionHistory: connectionHistory,
		DataSource: DataSourceInfo{
			TableName:    tableName,
			Type:         dataType,
			TimeRange:    timeRange,
			DataPoints:   len(traffic),
			IsAggregated: isAggregated,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// loadPeerAnalytics reads the four parts of the page. A failed part fails the
// request: empty charts would look like "no traffic".
func loadPeerAnalytics(ctx context.Context, repo *repository.VPNAnalyticsRepository, f repository.VPNPeerFilter) (
	metrics *PeerMetrics, traffic []TrafficDataPoint, peers []PeerStatistics, history []PeerConnectionPoint, err error) {
	totals, err := repo.GetPeerTotals(ctx, f)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	metrics = &PeerMetrics{
		TotalTrafficBytes: totals.RxBytes + totals.TxBytes, TotalRxBytes: totals.RxBytes, TotalTxBytes: totals.TxBytes,
		ActiveConnections: totals.Connected, AvgHandshakeAgeSeconds: totals.HandshakeAge, ConnectionStability: totals.ConnectedTimeShare,
	}
	buckets, err := repo.ListPeerTraffic(ctx, f)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	for _, b := range buckets {
		traffic = append(traffic, TrafficDataPoint{Timestamp: b.Time, RxBytes: b.RxBytes, TxBytes: b.TxBytes})
	}
	states, err := repo.ListPeerStates(ctx, f)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	for _, p := range states {
		peers = append(peers, PeerStatistics{
			ID: p.ID, PeerName: p.Name, InterfaceName: p.InterfaceName, AgentID: p.AgentID, IsConnected: p.Connected,
			TransferRx: p.RxBytes, TransferTx: p.TxBytes, LastHandshake: p.LastSeen,
		})
	}
	connections, err := repo.ListPeerConnections(ctx, f)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	for _, c := range connections {
		history = append(history, PeerConnectionPoint{Timestamp: c.Time, PeerName: c.Name, PeerID: c.PeerID, IsConnected: c.Connected})
	}
	return metrics, traffic, peers, history, nil
}

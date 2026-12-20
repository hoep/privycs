package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// The posture and traffic flow collection intervals are set on the
// Compliance page. Agents keep them in memory only, so the gateway stores
// them and sends them to every agent when it connects. Until v0.9.6.35 the
// value was only broadcast once: an agent restart (every release) or a new
// agent fell back to the default, and the page could not show the real value.

const (
	postureIntervalKey     = "posture.interval_seconds"
	trafficFlowIntervalKey = "traffic_flow.interval_seconds"

	// The agents' own defaults (posture_collector.go, traffic_flow_collector.go).
	defaultPostureIntervalSeconds     = 300
	defaultTrafficFlowIntervalSeconds = 60
)

// collectorInterval returns the stored interval for key, or def when none is
// stored or the database is unavailable.
func (g *Gateway) collectorInterval(ctx context.Context, key string, def int) int {
	db := g.collectorIntervalDB()
	if db == nil {
		return def
	}
	var raw string
	if err := repository.NewSystemConfigKVSQL(db).GetValueRow(ctx, key).Scan(&raw); err != nil {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return def
	}
	return v
}

func (g *Gateway) saveCollectorInterval(ctx context.Context, key string, seconds int) error {
	db := g.collectorIntervalDB()
	if db == nil {
		return errDatabaseUnavailable
	}
	return repository.NewSystemConfigKVSQL(db).UpsertValue(ctx, key, strconv.Itoa(seconds))
}

func (g *Gateway) collectorIntervalDB() *sql.DB {
	if g.dbManager != nil {
		if db := g.dbManager.GetDB(); db != nil {
			return db
		}
	}
	if g.connectionPool != nil {
		return g.connectionPool.GetDB()
	}
	return nil
}

var errDatabaseUnavailable = errors.New("database not available")

// SyncCollectorIntervalsOnAgentConnect sends the stored intervals to an agent
// that has just connected.
func (g *Gateway) SyncCollectorIntervalsOnAgentConnect(agentID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	g.agentsMutex.RLock()
	agent := g.agents[agentID]
	g.agentsMutex.RUnlock()
	if agent == nil || agent.isVirtualSystemAgent() {
		return
	}
	for _, m := range []struct {
		msgType string
		seconds int
	}{
		{"posture_config", g.collectorInterval(ctx, postureIntervalKey, defaultPostureIntervalSeconds)},
		{"traffic_flow_config", g.collectorInterval(ctx, trafficFlowIntervalKey, defaultTrafficFlowIntervalSeconds)},
	} {
		msg := GatewayMessage{
			Type:      m.msgType,
			AgentID:   agentID,
			Timestamp: time.Now(),
			Data:      map[string]interface{}{"interval_seconds": m.seconds},
		}
		if err := agent.SendMessage(msg); err != nil {
			logger.Warning("Failed to send %s to agent %s: %v", m.msgType, agentID, err)
		}
	}
}

// handleGetPostureInterval returns the stored posture interval.
func (h *PosturePolicyAPIHandler) handleGetPostureInterval(w http.ResponseWriter, r *http.Request) {
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"interval": h.gateway.collectorInterval(r.Context(), postureIntervalKey, defaultPostureIntervalSeconds),
	})
}

// handleGetTrafficFlowInterval returns the stored traffic flow interval.
func (h *TrafficFlowAPIHandler) handleGetTrafficFlowInterval(w http.ResponseWriter, r *http.Request) {
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"interval": h.gateway.collectorInterval(r.Context(), trafficFlowIntervalKey, defaultTrafficFlowIntervalSeconds),
	})
}

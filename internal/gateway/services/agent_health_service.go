package services

import "time"

// Agent metrics-flow health classification, extracted from cmd/gateway's
// AgentMetricsAPIHandler.checkMetricsFlow. Pure functions over primitives so the
// state machine (active / degraded / disconnected) is unit-testable without the
// live agent map or a DB. The handler keeps the impure parts: reading the agent
// heartbeats and the lazy GetLastVPNMetricTime DB call (only when healthy).

// MetricsFlowState is the pure health classification of the VPN metrics flow.
// It mirrors cmd/gateway's MetricsFlow response shape field-for-field; the
// handler maps this onto MetricsFlow for the JSON response.
type MetricsFlowState struct {
	Status             string
	LastUpdateTime     time.Time
	SecondsSinceUpdate int
	Healthy            bool
}

// ClassifyMetricsFlowByHeartbeat classifies metrics-flow health from the most
// recent agent heartbeat:
//   - no connected agents, or no heartbeat seen yet -> "disconnected", unhealthy
//   - heartbeat within 30s -> "active", healthy
//   - heartbeat older than 30s -> "disconnected", unhealthy
//
// mostRecentHeartbeat is the max GetLastHeartbeat() across connected agents
// (the handler computes it under the agents lock). When agentCount is 0 the
// heartbeat is expected to be the zero time.
func ClassifyMetricsFlowByHeartbeat(now time.Time, agentCount int, mostRecentHeartbeat time.Time) MetricsFlowState {
	if agentCount == 0 || mostRecentHeartbeat.IsZero() {
		return MetricsFlowState{
			Status:             "disconnected",
			LastUpdateTime:     time.Time{},
			SecondsSinceUpdate: 0,
			Healthy:            false,
		}
	}

	secondsSinceHeartbeat := int(now.Sub(mostRecentHeartbeat).Seconds())
	healthy := secondsSinceHeartbeat <= 30
	status := "active"
	if !healthy {
		status = "disconnected"
	}

	return MetricsFlowState{
		Status:             status,
		LastUpdateTime:     mostRecentHeartbeat,
		SecondsSinceUpdate: secondsSinceHeartbeat,
		Healthy:            healthy,
	}
}

// ApplyMetricLagDegradation downgrades a healthy flow to "degraded" when the
// last metric write lags the heartbeat by more than 10s (agent connected but
// not sending metrics). It is a no-op for an already-unhealthy flow. The
// handler calls this only when the (lazy) GetLastVPNMetricTime lookup succeeds,
// preserving the original "fetch metric time only when healthy" behaviour.
func ApplyMetricLagDegradation(flow MetricsFlowState, now, lastMetricTime time.Time) MetricsFlowState {
	if !flow.Healthy {
		return flow
	}
	secondsSinceMetric := int(now.Sub(lastMetricTime).Seconds())
	if secondsSinceMetric > flow.SecondsSinceUpdate+10 {
		flow.Status = "degraded"
		flow.Healthy = false
	}
	return flow
}

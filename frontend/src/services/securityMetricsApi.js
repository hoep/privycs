// Security Metrics API Service
// Handles communication with Gateway security metrics endpoints

import { apiRequest } from '@/config/api'

// Get latest security metrics for an agent
export async function getLatestMetrics(agentId, source = null) {
  const params = source ? { source } : {}
  return await apiRequest(`/api/v1/security-metrics/latest/${agentId}`, { params })
}

// Get security metrics history for an agent
export async function getMetricsHistory(agentId, from, to, source = null) {
  const params = {
    from: from.toISOString(),
    to: to.toISOString()
  }
  if (source) {
    params.source = source
  }

  return await apiRequest(`/api/v1/security-metrics/history/${agentId}`, { params })
}

// Get source-specific metrics (full JSONB data)
export async function getSourceSpecificMetrics(agentId, source, from, to) {
  const params = {
    from: from.toISOString(),
    to: to.toISOString()
  }

  return await apiRequest(`/api/v1/security-metrics/source-specific/${agentId}/${source}`, { params })
}

// Get metrics for all agents (aggregated)
export async function getAllAgentsMetrics(source = null) {
  // This will fetch from multiple agents - in a real scenario
  // you'd have an endpoint that aggregates all agents
  // For now, we'll implement it client-side

  // TODO: Implement proper multi-agent aggregation
  // This is a placeholder that should be replaced with actual agent list
  const mockAgents = []

  const promises = mockAgents.map(agent =>
    getLatestMetrics(agent.id, source).catch(() => null)
  )

  const results = await Promise.all(promises)
  return results.filter(r => r !== null)
}

// Get ban statistics from actual ban tables (crowdsec_decisions + suricata_auto_bans)
export async function getBanStatistics(agentId, from, to, interval) {
  const params = {
    from: from.toISOString(),
    to: to.toISOString(),
    interval: interval // "minute", "hour", or "day"
  }

  return await apiRequest(`/api/v1/security-metrics/ban-statistics/${agentId}`, { params })
}

// Get ban release statistics from actual ban tables (based on expires_at)
export async function getBanReleaseStatistics(agentId, from, to, interval) {
  const params = {
    from: from.toISOString(),
    to: to.toISOString(),
    interval: interval // "minute", "hour", or "day"
  }

  return await apiRequest(`/api/v1/security-metrics/ban-release-statistics/${agentId}`, { params })
}

export default {
  getLatestMetrics,
  getMetricsHistory,
  getSourceSpecificMetrics,
  getAllAgentsMetrics,
  getBanStatistics,
  getBanReleaseStatistics
}

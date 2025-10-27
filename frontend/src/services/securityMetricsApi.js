// Security Metrics API Service
// Handles communication with Gateway security metrics endpoints

import axios from 'axios'

const API_BASE_URL = '' // Use relative path - nginx will proxy to gateway

// Get latest security metrics for an agent
export async function getLatestMetrics(agentId, source = null) {
  const params = source ? { source } : {}
  const response = await axios.get(
    `${API_BASE_URL}/api/v1/security-metrics/latest/${agentId}`,
    { params }
  )
  return response.data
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

  const response = await axios.get(
    `${API_BASE_URL}/api/v1/security-metrics/history/${agentId}`,
    { params }
  )
  return response.data
}

// Get source-specific metrics (full JSONB data)
export async function getSourceSpecificMetrics(agentId, source, from, to) {
  const params = {
    from: from.toISOString(),
    to: to.toISOString()
  }

  const response = await axios.get(
    `${API_BASE_URL}/api/v1/security-metrics/source-specific/${agentId}/${source}`,
    { params }
  )
  return response.data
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

export default {
  getLatestMetrics,
  getMetricsHistory,
  getSourceSpecificMetrics,
  getAllAgentsMetrics
}

import { apiRequest } from '../config/api'

// Response cache
const cache = new Map()
const CACHE_DURATION = 30000 // 30 seconds

function getCacheKey(endpoint, params) {
  return `${endpoint}:${JSON.stringify(params)}`
}

function getFromCache(key) {
  const cached = cache.get(key)
  if (!cached) return null

  const isExpired = Date.now() - cached.timestamp > CACHE_DURATION
  if (isExpired) {
    cache.delete(key)
    return null
  }

  return cached.data
}

function setCache(key, data) {
  cache.set(key, {
    data,
    timestamp: Date.now()
  })
}

export function clearAnalyticsCache() {
  cache.clear()
}

/**
 * Convert time range to RFC3339 timestamps
 * @param {string} range - Time range (1h, 6h, 1d, 1w, 1m, 1y)
 * @returns {object} { from, to } in RFC3339 format
 */
function getTimeRange(range) {
  const to = new Date()
  const from = new Date()

  const rangeMap = {
    '1h': 1 * 60 * 60 * 1000,
    '6h': 6 * 60 * 60 * 1000,
    '1d': 24 * 60 * 60 * 1000,
    '1w': 7 * 24 * 60 * 60 * 1000,
    '1m': 30 * 24 * 60 * 60 * 1000,
    '1y': 365 * 24 * 60 * 60 * 1000
  }

  from.setTime(to.getTime() - (rangeMap[range] || rangeMap['1h']))

  return {
    from: from.toISOString(),
    to: to.toISOString()
  }
}

// ============================================================================
// NETWORK ANALYTICS ENDPOINTS
// ============================================================================

/**
 * Get aggregated network metrics
 * @param {string} agentId - Agent ID
 * @param {string} timeRange - Time range (1h, 6h, 1d, 1w, 1m, 1y)
 * @param {boolean} useCache - Use cached data if available
 * @returns {Promise<object>} Network metrics summary
 */
export async function getNetworkMetrics(agentId, timeRange, useCache = true) {
  const { from, to } = getTimeRange(timeRange)
  // Cache key is stable on (agent, range). from/to are derived from Date.now()
  // on every call, so keying on them made every key unique and defeated the
  // 30s cache (and made the cache test flaky under CI timing). The request URL
  // below still uses the live from/to.
  const params = { agent_id: agentId, range: timeRange }
  const cacheKey = getCacheKey('network/metrics', params)

  if (useCache) {
    const cached = getFromCache(cacheKey)
    if (cached) return cached
  }

  const url = `/api/v1/analytics/network/metrics?agent_id=${agentId}&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`
  const data = await apiRequest(url)
  setCache(cacheKey, data)
  return data
}

/**
 * Get network traffic time-series data
 * @param {string} agentId - Agent ID
 * @param {string} timeRange - Time range
 * @param {boolean} useCache - Use cached data if available
 * @returns {Promise<Array>} Traffic data points
 */
export async function getNetworkTraffic(agentId, timeRange, useCache = true) {
  const { from, to } = getTimeRange(timeRange)
  // Cache key is stable on (agent, range). from/to are derived from Date.now()
  // on every call, so keying on them made every key unique and defeated the
  // 30s cache (and made the cache test flaky under CI timing). The request URL
  // below still uses the live from/to.
  const params = { agent_id: agentId, range: timeRange }
  const cacheKey = getCacheKey('network/traffic', params)

  if (useCache) {
    const cached = getFromCache(cacheKey)
    if (cached) return cached
  }

  const url = `/api/v1/analytics/network/traffic?agent_id=${agentId}&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`
  const data = await apiRequest(url)
  setCache(cacheKey, data)
  return data
}

/**
 * Get per-interface statistics
 * @param {string} agentId - Agent ID
 * @param {string} timeRange - Time range
 * @param {boolean} useCache - Use cached data if available
 * @returns {Promise<Array>} Interface statistics
 */
export async function getNetworkInterfaces(agentId, timeRange, useCache = true) {
  const { from, to } = getTimeRange(timeRange)
  // Cache key is stable on (agent, range). from/to are derived from Date.now()
  // on every call, so keying on them made every key unique and defeated the
  // 30s cache (and made the cache test flaky under CI timing). The request URL
  // below still uses the live from/to.
  const params = { agent_id: agentId, range: timeRange }
  const cacheKey = getCacheKey('network/interfaces', params)

  if (useCache) {
    const cached = getFromCache(cacheKey)
    if (cached) return cached
  }

  const url = `/api/v1/analytics/network/interfaces?agent_id=${agentId}&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`
  const data = await apiRequest(url)
  setCache(cacheKey, data)
  return data
}

// ============================================================================
// VPN ANALYTICS ENDPOINTS
// ============================================================================

/**
 * Get aggregated VPN metrics
 * @param {string} agentId - Agent ID
 * @param {string} timeRange - Time range
 * @param {boolean} useCache - Use cached data if available
 * @returns {Promise<object>} VPN metrics summary
 */
export async function getVpnMetrics(agentId, timeRange, useCache = true) {
  const { from, to } = getTimeRange(timeRange)
  // Cache key is stable on (agent, range). from/to are derived from Date.now()
  // on every call, so keying on them made every key unique and defeated the
  // 30s cache (and made the cache test flaky under CI timing). The request URL
  // below still uses the live from/to.
  const params = { agent_id: agentId, range: timeRange }
  const cacheKey = getCacheKey('vpn/metrics', params)

  if (useCache) {
    const cached = getFromCache(cacheKey)
    if (cached) return cached
  }

  const url = `/api/v1/analytics/vpn/metrics?agent_id=${agentId}&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`
  const data = await apiRequest(url)
  setCache(cacheKey, data)
  return data
}

/**
 * Get VPN traffic time-series data
 * @param {string} agentId - Agent ID
 * @param {string} timeRange - Time range
 * @param {boolean} useCache - Use cached data if available
 * @returns {Promise<Array>} VPN traffic data points
 */
export async function getVpnTraffic(agentId, timeRange, useCache = true) {
  const { from, to } = getTimeRange(timeRange)
  // Cache key is stable on (agent, range). from/to are derived from Date.now()
  // on every call, so keying on them made every key unique and defeated the
  // 30s cache (and made the cache test flaky under CI timing). The request URL
  // below still uses the live from/to.
  const params = { agent_id: agentId, range: timeRange }
  const cacheKey = getCacheKey('vpn/traffic', params)

  if (useCache) {
    const cached = getFromCache(cacheKey)
    if (cached) return cached
  }

  const url = `/api/v1/analytics/vpn/traffic?agent_id=${agentId}&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`
  const data = await apiRequest(url)
  setCache(cacheKey, data)
  return data
}

/**
 * Get per-peer statistics
 * @param {string} agentId - Agent ID
 * @param {string} timeRange - Time range
 * @param {boolean} useCache - Use cached data if available
 * @returns {Promise<Array>} Peer statistics
 */
export async function getVpnPeers(agentId, timeRange, useCache = true) {
  const { from, to } = getTimeRange(timeRange)
  // Cache key is stable on (agent, range). from/to are derived from Date.now()
  // on every call, so keying on them made every key unique and defeated the
  // 30s cache (and made the cache test flaky under CI timing). The request URL
  // below still uses the live from/to.
  const params = { agent_id: agentId, range: timeRange }
  const cacheKey = getCacheKey('vpn/peers', params)

  if (useCache) {
    const cached = getFromCache(cacheKey)
    if (cached) return cached
  }

  const url = `/api/v1/analytics/vpn/peers?agent_id=${agentId}&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`
  const data = await apiRequest(url)
  setCache(cacheKey, data)
  return data
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

/**
 * Format bytes to human-readable format
 * @param {number} bytes - Bytes value
 * @param {number} decimals - Decimal places
 * @returns {string} Formatted string
 */
export function formatBytes(bytes, decimals = 2) {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return (bytes / Math.pow(k, i)).toFixed(decimals) + ' ' + sizes[i]
}

/**
 * Format bandwidth (Mbps)
 * @param {number} mbps - Bandwidth in Mbps
 * @returns {string} Formatted string
 */
export function formatBandwidth(mbps) {
  if (mbps >= 1000) {
    return (mbps / 1000).toFixed(2) + ' Gbps'
  }
  return mbps.toFixed(2) + ' Mbps'
}

/**
 * Format duration
 * @param {number} ms - Duration in milliseconds
 * @returns {string} Formatted string
 */
export function formatDuration(ms) {
  if (ms < 1000) return ms.toFixed(1) + 'ms'
  if (ms < 60000) return (ms / 1000).toFixed(1) + 's'
  if (ms < 3600000) return (ms / 60000).toFixed(1) + 'm'
  return (ms / 3600000).toFixed(1) + 'h'
}

/**
 * Get expected table name for time range
 * @param {string} range - Time range
 * @param {string} metricType - Metric type (network_metrics, wireguard_metrics, etc.)
 * @returns {string} Expected table name
 */
export function getExpectedTable(range, metricType = 'network_metrics') {
  const tableMap = {
    '1h': `${metricType}_1min`,
    '6h': `${metricType}_5min`,
    '1d': `${metricType}_5min`,
    '1w': `${metricType}_hourly`,
    '1m': `${metricType}_hourly`,
    '1y': `${metricType}_daily`
  }
  return tableMap[range] || `${metricType}_1min`
}

export default {
  getNetworkMetrics,
  getNetworkTraffic,
  getNetworkInterfaces,
  getVpnMetrics,
  getVpnTraffic,
  getVpnPeers,
  clearAnalyticsCache,
  formatBytes,
  formatBandwidth,
  formatDuration,
  getExpectedTable
}

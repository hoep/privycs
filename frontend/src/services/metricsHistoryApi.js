/**
 * Metrics History API Service
 * Handles fetching historical metrics data for Dashboard charts
 * Implements hybrid smart merge approach: historical DB data + live WebSocket updates
 */

import { apiRequest } from '../config/api'

/**
 * Fetch historical server metrics (CPU, Memory)
 * @param {number} limit - Number of data points to fetch (default: 30)
 * @returns {Promise<Object>} Historical server metrics
 */
export async function fetchServerMetricsHistory(limit = 30) {
  try {
    const response = await apiRequest(`/api/v1/dashboard/server/history?limit=${limit}`)

    if (!response || !response.data) {
      console.warn('[MetricsHistory] No server metrics data received')
      return { data: [], count: 0, interval_seconds: 2 }
    }

    return response
  } catch (error) {
    console.error('[MetricsHistory] Failed to fetch server metrics history:', error)
    return { data: [], count: 0, interval_seconds: 2 }
  }
}

/**
 * Fetch historical VPN metrics (Latency, Bandwidth)
 * @param {number} limit - Number of data points to fetch (default: 30)
 * @returns {Promise<Object>} Historical VPN metrics
 */
export async function fetchVPNMetricsHistory(limit = 30) {
  try {
    const response = await apiRequest(`/api/v1/dashboard/vpn/history?limit=${limit}`)

    if (!response || !response.data) {
      console.warn('[MetricsHistory] No VPN metrics data received')
      return { data: [], count: 0, interval_seconds: 2 }
    }

    return response
  } catch (error) {
    console.error('[MetricsHistory] Failed to fetch VPN metrics history:', error)
    return { data: [], count: 0, interval_seconds: 2 }
  }
}

/**
 * Initialize chart data with historical metrics
 * Implements smart merge to avoid duplicates
 * @param {Array} historicalData - Historical data from API
 * @param {Array} liveData - Current live data array
 * @param {string} valueKey - Key to extract value from historical data
 * @returns {Array} Merged data array
 */
export function mergeHistoricalAndLiveData(historicalData, liveData, valueKey) {
  // Start with historical data (oldest first from API)
  const merged = historicalData.map(point => point[valueKey] || 0)

  // Add live data that's newer than the last historical point
  if (historicalData.length > 0) {
    const lastHistoricalTimestamp = new Date(historicalData[historicalData.length - 1].timestamp)

    // Only add live data points that are newer (avoid duplicates)
    // Since we don't have timestamps on live data, we assume all current live data is newer
    // This works because historical data is fetched before live streaming starts
    liveData.forEach(value => {
      merged.push(value)
    })
  } else {
    // No historical data, just use live data
    merged.push(...liveData)
  }

  return merged
}

/**
 * Deduplicate chart data based on time proximity
 * Removes points that are too close together (within interval threshold)
 * @param {Array} data - Data array with objects containing timestamp
 * @param {number} intervalSeconds - Minimum interval between points
 * @returns {Array} Deduplicated data
 */
export function deduplicateByTime(data, intervalSeconds = 2) {
  if (!data || data.length === 0) return []

  const deduplicated = [data[0]] // Always keep first point
  let lastTimestamp = new Date(data[0].timestamp)

  for (let i = 1; i < data.length; i++) {
    const currentTimestamp = new Date(data[i].timestamp)
    const diffSeconds = (currentTimestamp - lastTimestamp) / 1000

    // Only add if enough time has passed
    if (diffSeconds >= intervalSeconds) {
      deduplicated.push(data[i])
      lastTimestamp = currentTimestamp
    }
  }

  return deduplicated
}

export default {
  fetchServerMetricsHistory,
  fetchVPNMetricsHistory,
  mergeHistoricalAndLiveData,
  deduplicateByTime
}

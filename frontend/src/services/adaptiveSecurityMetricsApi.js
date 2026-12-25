// Adaptive Security Metrics API Service
// Handles communication with Gateway v1 endpoints that support adaptive table selection via ?adaptive=true
// Automatically selects optimal table (raw, 1min, 5min, hourly) based on time range and retention config

import { tr } from '@/i18n'
import { apiRequest } from '@/config/api'

/**
 * Get security metrics history with adaptive table selection
 *
 * @param {string} agentId - Agent ID (or 'all' for all agents)
 * @param {Date} startTime - Start of time range
 * @param {Date} endTime - End of time range
 * @param {string|null} source - Optional source filter (crowdsec, suricata)
 * @returns {Promise<{metrics: Array, metadata: Object, time_range: Object}>}
 *
 * Response includes:
 * - metrics: Array of metrics results
 * - metadata: Table selection info (table_name, table_type, granularity, available, reason)
 * - time_range: Time range info (start, end, duration)
 */
export async function getAdaptiveSecurityMetricsHistory(agentId, startTime, endTime, source = null) {
  const params = {
    from: startTime.toISOString(),
    to: endTime.toISOString(),
    adaptive: 'true'
  }

  if (source) {
    params.source = source
  }

  return await apiRequest(`/api/v1/security-metrics/history/${agentId}`, { params })
}

/**
 * Get standard (non-adaptive) security metrics history
 *
 * This always uses raw tables and is backward compatible.
 *
 * @param {string} agentId - Agent ID
 * @param {Date} startTime - Start of time range
 * @param {Date} endTime - End of time range
 * @param {string|null} source - Optional source filter
 * @returns {Promise<{metrics: Array}>}
 */
export async function getSecurityMetricsHistory(agentId, startTime, endTime, source = null) {
  const params = {
    from: startTime.toISOString(),
    to: endTime.toISOString()
  }

  if (source) {
    params.source = source
  }

  return await apiRequest(`/api/v1/security-metrics/history/${agentId}`, { params })
}

/**
 * Calculate optimal query strategy based on time range
 *
 * This is a client-side helper that mimics backend logic to provide
 * UI feedback before making the API call.
 *
 * @param {Date} startTime - Start of time range
 * @param {Date} endTime - End of time range
 * @param {Object} availability - Table availability from getTableAvailability()
 * @returns {Object} Recommended table type and UI hints
 */
export function calculateQueryStrategy(startTime, endTime, availability) {
  const now = new Date()
  const dataAge = now - startTime
  const timeRange = endTime - startTime

  // Convert availability strings to milliseconds
  const parseRetention = (retentionStr) => {
    if (!retentionStr) return 0
    // Parse duration string like "6h0m0s" or "24h0m0s"
    const hours = retentionStr.match(/(\d+)h/)?.[1] || 0
    const minutes = retentionStr.match(/(\d+)m/)?.[1] || 0
    const seconds = retentionStr.match(/(\d+)s/)?.[1] || 0
    return (parseInt(hours) * 3600 + parseInt(minutes) * 60 + parseInt(seconds)) * 1000
  }

  const retentions = {
    raw: parseRetention(availability?.common?.raw),
    min1: parseRetention(availability?.common?.['1min']),
    min5: parseRetention(availability?.common?.['5min']),
    hourly: parseRetention(availability?.common?.hourly)
  }

  // Determine availability
  let availableTable = null
  let unavailable = false

  if (dataAge <= retentions.raw) {
    availableTable = 'raw'
  } else if (dataAge <= retentions.min1) {
    availableTable = '1min'
  } else if (dataAge <= retentions.min5) {
    availableTable = '5min'
  } else if (dataAge <= retentions.hourly) {
    availableTable = 'hourly'
  } else {
    unavailable = true
  }

  // Determine optimal table based on time range
  let optimalTable = availableTable
  if (!unavailable) {
    const ONE_DAY = 24 * 60 * 60 * 1000
    const ONE_WEEK = 7 * ONE_DAY

    if (timeRange > ONE_WEEK && dataAge <= retentions.hourly) {
      optimalTable = 'hourly'
    } else if (timeRange > ONE_DAY && dataAge <= retentions.min5) {
      optimalTable = '5min'
    }
  }

  return {
    availableTable,
    optimalTable,
    unavailable,
    warning: unavailable ? tr('Data unavailable - exceeds all retention periods') : null,
    info: unavailable
      ? null
      : optimalTable !== 'raw'
        ? tr('Using {0} aggregated data for optimal performance', [optimalTable])
        : tr('Using raw (unaggregated) data'),
    granularity: {
      raw: tr('Raw (unaggregated)'),
      '1min': tr('1-minute aggregation'),
      '5min': tr('5-minute aggregation'),
      hourly: tr('Hourly aggregation')
    }[optimalTable]
  }
}

/**
 * Format table metadata for display in UI
 *
 * @param {Object} metadata - Metadata from API response
 * @returns {Object} Formatted metadata with UI-friendly properties
 */
export function formatTableMetadata(metadata) {
  if (!metadata) return null

  const granularityLabels = {
    raw: tr('Raw (unaggregated)'),
    '1min': tr('1-minute intervals'),
    '5min': tr('5-minute intervals'),
    hourly: tr('Hourly intervals')
  }

  const typeLabels = {
    raw: tr('Raw Data'),
    '1min': tr('1-Minute Aggregation'),
    '5min': tr('5-Minute Aggregation'),
    hourly: tr('Hourly Aggregation')
  }

  return {
    tableName: metadata.table_name,
    tableType: metadata.table_type,
    granularity: granularityLabels[metadata.table_type] || metadata.granularity,
    typeLabel: typeLabels[metadata.table_type] || metadata.table_type,
    available: metadata.available,
    reason: metadata.reason,
    // UI hints
    badgeColor: {
      raw: 'blue',
      '1min': 'green',
      '5min': 'yellow',
      hourly: 'orange'
    }[metadata.table_type] || 'gray',
    icon: metadata.available ? 'CheckCircleIcon' : 'ExclamationTriangleIcon'
  }
}

export default {
  getAdaptiveSecurityMetricsHistory,
  getSecurityMetricsHistory,
  calculateQueryStrategy,
  formatTableMetadata
}

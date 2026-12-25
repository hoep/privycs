import { tr } from '@/i18n'
import { apiRequest } from '@/config/api'

/**
 * Data Retention API Service
 *
 * Provides interface to backend data retention system for:
 * - Storage metrics and monitoring
 * - Retention policy configuration
 * - Job execution and history
 * - Preset management
 */

const DATA_RETENTION_BASE = '/api/v1/data-retention'

/**
 * Get list of available retention policy presets
 * @returns {Promise<Array>} List of preset configurations
 */
export async function getPresets() {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/presets`, {
      method: 'GET'
    })
  } catch (error) {
    console.error('Failed to fetch retention presets:', error)
    throw error
  }
}

/**
 * Apply a retention policy preset
 * @param {Object} request - Apply preset request
 * @param {string} request.preset - Preset name (minimal_storage, balanced, compliance_365, extended_730)
 * @param {string} request.updated_by - User applying the preset
 * @param {string} request.change_reason - Reason for applying preset
 * @returns {Promise<Object>} Applied configuration with impact metrics
 */
export async function applyPreset(request) {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/presets/apply`, {
      method: 'POST',
      data: request
    })
  } catch (error) {
    console.error('Failed to apply retention preset:', error)
    throw error
  }
}

/**
 * Get currently active retention configuration
 * @returns {Promise<Object>} Active retention configuration
 */
export async function getActiveConfig() {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/config`, {
      method: 'GET'
    })
  } catch (error) {
    console.error('Failed to fetch active retention config:', error)
    throw error
  }
}

/**
 * Update retention configuration with custom values
 * @param {Object} config - Custom retention configuration
 * @param {number} config.raw_retention_hours - Raw data retention (6-48 hours)
 * @param {number} config.one_min_retention_days - 1-minute aggregation retention (3-14 days)
 * @param {number} config.five_min_retention_days - 5-minute aggregation retention (7-90 days)
 * @param {number} config.hourly_retention_days - Hourly aggregation retention (0-730 days)
 * @param {string} config.updated_by - User updating configuration
 * @param {string} config.change_reason - Reason for configuration change
 * @returns {Promise<Object>} Updated configuration with impact metrics
 */
export async function updateConfig(config) {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/config`, {
      method: 'PUT',
      data: config
    })
  } catch (error) {
    console.error('Failed to update retention config:', error)
    throw error
  }
}

/**
 * Get real-time storage status and metrics
 * @returns {Promise<Object>} Storage status with savings metrics and per-table breakdown
 */
export async function getStorageStatus() {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/storage/status`, {
      method: 'GET'
    })
  } catch (error) {
    console.error('Failed to fetch storage status:', error)
    throw error
  }
}

/**
 * Get current snapshot interval configuration
 * @returns {Promise<Object>} Current snapshot configuration
 */
export async function getSnapshotConfig() {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/storage/snapshot-config`, {
      method: 'GET'
    })
  } catch (error) {
    console.error('Failed to fetch snapshot config:', error)
    throw error
  }
}

/**
 * Update snapshot interval configuration
 * @param {Object} config - Snapshot configuration
 * @param {number} config.interval_minutes - Snapshot interval in minutes (5-1440)
 * @param {string} config.updated_by - User updating configuration
 * @param {string} config.change_reason - Reason for configuration change
 * @returns {Promise<Object>} Update result with old and new intervals
 */
export async function updateSnapshotConfig(config) {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/storage/snapshot-config`, {
      method: 'PUT',
      data: config
    })
  } catch (error) {
    console.error('Failed to update snapshot config:', error)
    throw error
  }
}

/**
 * Trigger manual data aggregation
 * @param {Object} request - Aggregation trigger request
 * @param {string} request.tier - Aggregation tier (raw, 1min, 5min, hourly, all)
 * @param {string} request.triggered_by_user - User triggering aggregation
 * @param {boolean} [request.dry_run=false] - Dry run mode (no actual aggregation)
 * @returns {Promise<Object>} Job execution result with metrics
 */
export async function triggerAggregation(request) {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/aggregate`, {
      method: 'POST',
      data: request
    })
  } catch (error) {
    console.error('Failed to trigger aggregation:', error)
    throw error
  }
}

/**
 * Get storage history with trend analysis
 * @returns {Promise<Object>} Storage history snapshots and trend data
 */
export async function getStorageHistory() {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/storage/history`, {
      method: 'GET'
    })
  } catch (error) {
    console.error('Failed to fetch storage history:', error)
    throw error
  }
}

/**
 * Record a new storage snapshot
 * @returns {Promise<Object>} Created snapshot with current storage metrics
 */
export async function recordStorageSnapshot() {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/storage/snapshot`, {
      method: 'POST'
    })
  } catch (error) {
    console.error('Failed to record storage snapshot:', error)
    throw error
  }
}

/**
 * Get job execution history
 * @param {Object} filters - Optional filters
 * @param {string} [filters.job_type] - Filter by job type (aggregation, cleanup)
 * @param {string} [filters.status] - Filter by status (running, succeeded, failed)
 * @param {number} [filters.limit=50] - Maximum number of jobs to return
 * @returns {Promise<Array>} List of job execution logs
 */
export async function getJobHistory(filters = {}) {
  try {
    const params = new URLSearchParams()
    if (filters.job_type) params.append('job_type', filters.job_type)
    if (filters.status) params.append('status', filters.status)
    if (filters.limit) params.append('limit', filters.limit)

    const url = `${DATA_RETENTION_BASE}/jobs${params.toString() ? '?' + params.toString() : ''}`
    return await apiRequest(url, { method: 'GET' })
  } catch (error) {
    console.error('Failed to fetch job history:', error)
    throw error
  }
}

/**
 * Get aggregation worker configuration
 * @returns {Promise<Object>} Aggregation configuration with enabled status and intervals
 */
export async function getAggregationConfig() {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/aggregation-config`, {
      method: 'GET'
    })
  } catch (error) {
    console.error('Failed to fetch aggregation config:', error)
    throw error
  }
}

/**
 * Update aggregation worker configuration
 * @param {Object} config - Aggregation configuration
 * @param {boolean} config.enabled - Enable or disable aggregation worker
 * @param {number} [config.timeseries_1min_interval_minutes] - Interval for raw→1min (default: 2)
 * @param {number} [config.one_min_5min_interval_minutes] - Interval for 1min→5min (default: 5)
 * @param {number} [config.five_min_hourly_interval_minutes] - Interval for 5min→hourly (default: 60)
 * @returns {Promise<Object>} Updated configuration
 */
export async function updateAggregationConfig(config) {
  try {
    return await apiRequest(`${DATA_RETENTION_BASE}/aggregation-config`, {
      method: 'PUT',
      data: config
    })
  } catch (error) {
    console.error('Failed to update aggregation config:', error)
    throw error
  }
}

/**
 * Format bytes to human-readable size
 * @param {number} bytes - Size in bytes
 * @param {number} [decimals=2] - Number of decimal places
 * @returns {string} Formatted size (e.g., "1.5 GB")
 */
export function formatBytes(bytes, decimals = 2) {
  if (bytes === 0) return tr('0 Bytes')

  const k = 1024
  const dm = decimals < 0 ? 0 : decimals
  const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB']

  const i = Math.floor(Math.log(bytes) / Math.log(k))

  return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i]
}

/**
 * Format duration in milliseconds to human-readable string
 * @param {number} ms - Duration in milliseconds
 * @returns {string} Formatted duration (e.g., "2.5s", "1m 30s")
 */
export function formatDuration(ms) {
  if (ms < 1000) return `${ms}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`

  const minutes = Math.floor(ms / 60000)
  const seconds = Math.floor((ms % 60000) / 1000)

  return `${minutes}m ${seconds}s`
}

/**
 * Get preset display information
 * @param {string} presetName - Preset identifier
 * @returns {Object} Display information (label, description, color)
 */
export function getPresetInfo(presetName) {
  const presets = {
    minimal_storage: {
      label: tr('Minimal Storage'),
      description: tr('Cost-optimized with minimal retention'),
      color: 'blue',
      icon: 'ServerIcon'
    },
    balanced: {
      label: tr('Balanced'),
      description: tr('Standard production configuration'),
      color: 'green',
      icon: 'ScaleIcon'
    },
    compliance_365: {
      label: tr('Compliance 365'),
      description: tr('1-year retention for compliance'),
      color: 'yellow',
      icon: 'ShieldCheckIcon'
    },
    extended_730: {
      label: tr('Extended 730'),
      description: tr('2-year retention for forensics'),
      color: 'purple',
      icon: 'ArchiveBoxIcon'
    },
    custom: {
      label: tr('Custom'),
      description: tr('Custom retention configuration'),
      color: 'gray',
      icon: 'CogIcon'
    }
  }

  return presets[presetName] || presets.custom
}

/**
 * Get all per-table retention policies
 * @returns {Promise<Array>} List of retention policies
 */
export async function getRetentionPolicies() {
  try {
    return await apiRequest('/api/v1/retention/policies', { method: 'GET' })
  } catch (error) {
    console.error('Failed to fetch retention policies:', error)
    throw error
  }
}

/**
 * Update a per-table retention policy
 * @param {Object} policy - Policy update
 * @param {string} policy.table_name - Table name (e.g. 'agent_logs')
 * @param {number} policy.retention_days - Retention in days
 * @param {string} policy.aggregation_tier - Tier (e.g. 'raw')
 * @param {boolean} policy.enabled - Whether policy is active
 * @param {string} policy.description - Policy description
 * @returns {Promise<Object>} Updated policy
 */
export async function updateRetentionPolicy(policy) {
  try {
    return await apiRequest('/api/v1/retention/policies', {
      method: 'PUT',
      data: policy
    })
  } catch (error) {
    console.error('Failed to update retention policy:', error)
    throw error
  }
}

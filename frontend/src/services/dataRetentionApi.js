import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'
const DATA_RETENTION_BASE = `${API_BASE_URL}/api/v1/data-retention`

/**
 * Data Retention API Service
 *
 * Provides interface to backend data retention system for:
 * - Storage metrics and monitoring
 * - Retention policy configuration
 * - Job execution and history
 * - Preset management
 */

/**
 * Get list of available retention policy presets
 * @returns {Promise<Array>} List of preset configurations
 */
export async function getPresets() {
  try {
    const response = await axios.get(`${DATA_RETENTION_BASE}/presets`)
    return response.data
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
    const response = await axios.post(`${DATA_RETENTION_BASE}/presets/apply`, request)
    return response.data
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
    const response = await axios.get(`${DATA_RETENTION_BASE}/config`)
    return response.data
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
    const response = await axios.put(`${DATA_RETENTION_BASE}/config`, config)
    return response.data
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
    const response = await axios.get(`${DATA_RETENTION_BASE}/storage/status`)
    return response.data
  } catch (error) {
    console.error('Failed to fetch storage status:', error)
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
    const response = await axios.post(`${DATA_RETENTION_BASE}/aggregate`, request)
    return response.data
  } catch (error) {
    console.error('Failed to trigger aggregation:', error)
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

    const response = await axios.get(`${DATA_RETENTION_BASE}/aggregate/jobs?${params.toString()}`)
    return response.data
  } catch (error) {
    console.error('Failed to fetch job history:', error)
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
  if (bytes === 0) return '0 Bytes'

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
      label: 'Minimal Storage',
      description: 'Cost-optimized with minimal retention',
      color: 'blue',
      icon: 'ServerIcon'
    },
    balanced: {
      label: 'Balanced',
      description: 'Standard production configuration',
      color: 'green',
      icon: 'ScaleIcon'
    },
    compliance_365: {
      label: 'Compliance 365',
      description: '1-year retention for compliance',
      color: 'yellow',
      icon: 'ShieldCheckIcon'
    },
    extended_730: {
      label: 'Extended 730',
      description: '2-year retention for forensics',
      color: 'purple',
      icon: 'ArchiveBoxIcon'
    }
  }

  return presets[presetName] || {
    label: presetName,
    description: 'Custom configuration',
    color: 'gray',
    icon: 'CogIcon'
  }
}

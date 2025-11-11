import { apiRequest } from '@/config/api'

/**
 * Get worker status including tier health and configuration
 * @returns {Promise<Object>} Worker status object
 */
export const getWorkerStatus = async () => {
  try {
    const response = await apiRequest('/api/v1/maintenance/workers/status', {
      method: 'GET'
    })
    return response
  } catch (error) {
    console.error('Error fetching worker status:', error)
    throw error
  }
}

/**
 * Get aggregation completeness analysis for all tables
 * @returns {Promise<Object>} Completeness analysis object
 */
export const getAggregationCompleteness = async () => {
  try {
    const response = await apiRequest('/api/v1/maintenance/aggregations/completeness', {
      method: 'GET'
    })
    return response
  } catch (error) {
    console.error('Error fetching aggregation completeness:', error)
    throw error
  }
}

/**
 * Trigger a backfill operation for a specific table
 * @param {string} tableName - Name of the table to backfill
 * @param {Date} startDate - Optional start date for backfill
 * @param {Date} endDate - Optional end date for backfill
 * @param {boolean} force - Force re-aggregation of existing data
 * @returns {Promise<Object>} Backfill result object
 */
export const triggerBackfill = async (tableName, startDate = null, endDate = null, force = false) => {
  try {
    const payload = {
      table_name: tableName,
      force: force
    }

    if (startDate) {
      payload.start_date = startDate.toISOString()
    }
    if (endDate) {
      payload.end_date = endDate.toISOString()
    }

    const response = await apiRequest('/api/v1/maintenance/aggregations/backfill', {
      method: 'POST',
      data: payload
    })
    return response
  } catch (error) {
    console.error('Error triggering backfill:', error)
    throw error
  }
}

/**
 * Trigger a gap-specific backfill operation for a specific time range
 * @param {string} tableName - Name of the table to backfill
 * @param {string} startTime - ISO 8601 timestamp for gap start
 * @param {string} endTime - ISO 8601 timestamp for gap end
 * @returns {Promise<Object>} Backfill result object
 */
export const triggerGapBackfill = async (tableName, startTime, endTime) => {
  try {
    const payload = {
      table_name: tableName,
      start_time: startTime,
      end_time: endTime
    }

    const response = await apiRequest('/api/v1/maintenance/aggregations/gaps/backfill', {
      method: 'POST',
      data: payload
    })
    return response
  } catch (error) {
    console.error('Error triggering gap backfill:', error)
    throw error
  }
}

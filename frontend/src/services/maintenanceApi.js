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

// ============================================================================
// DATABASE MAINTENANCE API FUNCTIONS
// ============================================================================

/**
 * Get database health overview including table statistics, bloat, and dead tuples
 * @returns {Promise<Object>} Database health overview
 */
export const getDBHealth = async () => {
  try {
    const response = await apiRequest('/api/v1/maintenance/db/health', {
      method: 'GET'
    })
    return response
  } catch (error) {
    console.error('Error fetching DB health:', error)
    throw error
  }
}

/**
 * Get autovacuum configuration settings
 * @returns {Promise<Object>} Autovacuum configuration
 */
export const getAutovacuumConfig = async () => {
  try {
    const response = await apiRequest('/api/v1/maintenance/db/autovacuum', {
      method: 'GET'
    })
    return response
  } catch (error) {
    console.error('Error fetching autovacuum config:', error)
    throw error
  }
}

/**
 * Update autovacuum configuration. The gateway applies the tunable parameters via
 * ALTER SYSTEM + pg_reload_conf (the privycs role has a least-privilege grant for them).
 * @param {Object} config - autovacuum_vacuum_threshold, autovacuum_analyze_threshold,
 *   autovacuum_vacuum_scale_factor, autovacuum_analyze_scale_factor, autovacuum_naptime
 * @returns {Promise<Object>}
 */
export const updateAutovacuumConfig = async (config) => {
  try {
    return await apiRequest('/api/v1/maintenance/db/autovacuum', {
      method: 'POST',
      data: config
    })
  } catch (error) {
    console.error('Error updating autovacuum config:', error)
    throw error
  }
}

/**
 * Run VACUUM operation on database
 * @param {Object} options - Vacuum options
 * @param {string} options.tableName - Optional table name (empty = all tables)
 * @param {boolean} options.full - Run VACUUM FULL (requires exclusive lock)
 * @param {boolean} options.analyze - Also run ANALYZE to update statistics
 * @param {boolean} options.verbose - Enable verbose output
 * @returns {Promise<Object>} Operation result
 */
export const runVacuum = async (options = {}) => {
  try {
    const payload = {
      table_name: options.tableName || '',
      full: options.full || false,
      analyze: options.analyze || false,
      verbose: options.verbose || false
    }

    const response = await apiRequest('/api/v1/maintenance/db/vacuum', {
      method: 'POST',
      data: payload
    })
    return response
  } catch (error) {
    console.error('Error running vacuum:', error)
    throw error
  }
}

/**
 * Run pg_repack to reorganize tables without locks
 * @param {Object} options - Repack options
 * @param {string} options.tableName - Optional table name (empty = all tables)
 * @param {boolean} options.indexOnly - Only reorganize indexes
 * @returns {Promise<Object>} Operation result
 */
export const runRepack = async (options = {}) => {
  try {
    const payload = {
      table_name: options.tableName || '',
      index_only: options.indexOnly || false
    }

    const response = await apiRequest('/api/v1/maintenance/db/repack', {
      method: 'POST',
      data: payload
    })
    return response
  } catch (error) {
    console.error('Error running pg_repack:', error)
    throw error
  }
}

/**
 * Run REINDEX CONCURRENTLY on database or table
 * @param {string} tableName - Optional table name (empty = entire database)
 * @returns {Promise<Object>} Operation result
 */
export const runReindex = async (tableName = '') => {
  try {
    const url = tableName
      ? `/api/v1/maintenance/db/reindex?table=${encodeURIComponent(tableName)}`
      : '/api/v1/maintenance/db/reindex'

    const response = await apiRequest(url, {
      method: 'POST'
    })
    return response
  } catch (error) {
    console.error('Error running reindex:', error)
    throw error
  }
}

/**
 * Run ANALYZE to update table statistics
 * @param {string} tableName - Optional table name (empty = all tables)
 * @returns {Promise<Object>} Operation result
 */
export const runAnalyze = async (tableName = '') => {
  try {
    const url = tableName
      ? `/api/v1/maintenance/db/analyze?table=${encodeURIComponent(tableName)}`
      : '/api/v1/maintenance/db/analyze'

    const response = await apiRequest(url, {
      method: 'POST'
    })
    return response
  } catch (error) {
    console.error('Error running analyze:', error)
    throw error
  }
}

/**
 * Get pg_repack installation status
 * @returns {Promise<Object>} pg_repack status including installation command
 */
export const getPgRepackStatus = async () => {
  try {
    const response = await apiRequest('/api/v1/maintenance/db/pg-repack/status', {
      method: 'GET'
    })
    return response
  } catch (error) {
    console.error('Error fetching pg_repack status:', error)
    throw error
  }
}

/**
 * Install/create pg_repack extension in database
 * @returns {Promise<Object>} Installation result
 */
export const installPgRepack = async () => {
  try {
    const response = await apiRequest('/api/v1/maintenance/db/pg-repack/install', {
      method: 'POST'
    })
    return response
  } catch (error) {
    console.error('Error installing pg_repack:', error)
    throw error
  }
}

/**
 * Get status of running maintenance operations (for long-running async operations like pg_repack)
 * @returns {Promise<Object>} Operations status including running, completed, and failed operations
 */
export const getMaintenanceOperations = async () => {
  try {
    const response = await apiRequest('/api/v1/maintenance/db/operations', {
      method: 'GET'
    })
    return response
  } catch (error) {
    console.error('Error fetching maintenance operations:', error)
    throw error
  }
}

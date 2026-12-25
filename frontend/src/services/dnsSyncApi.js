import { tr } from '@/i18n'
import { apiRequest } from '../config/api'

/**
 * DNS Custom Sync Sources API
 *
 * Manages external DNS sync sources (AdGuard Home, Pi-hole) per agent.
 * The gateway pulls blocklist / allowlist rules from the configured sources
 * on the defined interval and merges them into the agent's local resolver.
 *
 * Architecture: Frontend -> Gateway (REST) -> periodic pull worker -> agent (WebSocket push)
 */

// ============================================================================
// Sync Sources
// ============================================================================

/**
 * List all configured sync sources for an agent.
 *
 * @param {string} agentId
 * @returns {Promise<Array<{
 *   id: number,
 *   type: 'adguard'|'pihole',
 *   url: string,
 *   username: string,
 *   has_credentials: boolean,
 *   priority: number,
 *   enabled: boolean,
 *   sync_interval_seconds: number,
 *   last_sync_at: string|null,
 *   last_sync_status: string|null,
 *   last_error: string|null
 * }>>}
 */
export const listSyncSources = async (agentId) => {
  if (!agentId) throw new Error(tr('agentId is required'))
  return await apiRequest(`/api/v1/agents/${agentId}/dns/sync-sources`, {
    method: 'GET'
  })
}

/**
 * Create a new sync source for an agent.
 *
 * @param {string} agentId
 * @param {Object} data
 * @param {'adguard'|'pihole'} data.type
 * @param {string} data.url                   - Base URL of the AdGuard/Pi-hole instance
 * @param {string} [data.username]
 * @param {string} [data.password]
 * @param {number} [data.priority=10]         - Lower = higher priority; wins on domain conflict
 * @param {boolean} [data.enabled=true]
 * @param {number} [data.sync_interval_seconds=3600]
 * @returns {Promise<Object>} Created source (without password)
 */
export const createSyncSource = async (agentId, data) => {
  if (!agentId) throw new Error(tr('agentId is required'))
  return await apiRequest(`/api/v1/agents/${agentId}/dns/sync-sources`, {
    method: 'POST',
    data
  })
}

/**
 * Update an existing sync source.
 * Pass password only to change it; omit or send empty string to keep the current value.
 *
 * @param {string} agentId
 * @param {number} sourceId
 * @param {Object} data  - Same shape as createSyncSource; password optional
 * @returns {Promise<Object>} Updated source (without password)
 */
export const updateSyncSource = async (agentId, sourceId, data) => {
  if (!agentId) throw new Error(tr('agentId is required'))
  if (!sourceId) throw new Error(tr('sourceId is required'))
  return await apiRequest(`/api/v1/agents/${agentId}/dns/sync-sources/${sourceId}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete a sync source.
 *
 * @param {string} agentId
 * @param {number} sourceId
 * @returns {Promise<null>}
 */
export const deleteSyncSource = async (agentId, sourceId) => {
  if (!agentId) throw new Error(tr('agentId is required'))
  if (!sourceId) throw new Error(tr('sourceId is required'))
  return await apiRequest(`/api/v1/agents/${agentId}/dns/sync-sources/${sourceId}`, {
    method: 'DELETE'
  })
}

/**
 * Trigger an immediate sync for one source.
 *
 * @param {string} agentId
 * @param {number} sourceId
 * @returns {Promise<{ fetched: number, error: string|null }>}
 */
export const syncSourceNow = async (agentId, sourceId) => {
  if (!agentId) throw new Error(tr('agentId is required'))
  if (!sourceId) throw new Error(tr('sourceId is required'))
  return await apiRequest(`/api/v1/agents/${agentId}/dns/sync-sources/${sourceId}/sync-now`, {
    method: 'POST'
  })
}

// ============================================================================
// Synced Records (read-only merged view)
// ============================================================================

/**
 * Get the merged set of DNS records currently synced from all enabled sources.
 * The highest-priority (lowest number) source wins on domain conflicts.
 * Domain-routing rules take precedence over synced records.
 *
 * @param {string} agentId
 * @returns {Promise<Array<{
 *   domain: string,
 *   record_type: string,
 *   value: string,
 *   is_wildcard: boolean,
 *   source_id: number
 * }>>}
 */
export const getSyncedRecords = async (agentId) => {
  if (!agentId) throw new Error(tr('agentId is required'))
  return await apiRequest(`/api/v1/agents/${agentId}/dns/synced-records`, {
    method: 'GET'
  })
}

export default {
  listSyncSources,
  createSyncSource,
  updateSyncSource,
  deleteSyncSource,
  syncSourceNow,
  getSyncedRecords
}

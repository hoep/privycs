import { apiRequest } from '../config/api'

/**
 * Kill Switch API Service
 * Provides API calls for kill switch management
 */

/**
 * Create kill switch configuration for an interface
 * @param {Object} data - Kill switch configuration
 * @param {string} data.interface_id - Interface ID
 * @param {string} data.mode - Mode: strict, relaxed, custom
 * @param {boolean} data.enabled - Initial enabled state
 * @param {boolean} data.allow_lan - Allow LAN traffic
 * @param {boolean} data.allow_loopback - Allow loopback traffic
 * @param {string[]} data.allowed_subnets - Allowed subnet CIDRs
 * @param {string[]} data.blocked_subnets - Blocked subnet CIDRs
 * @param {number[]} data.allowed_ports - Allowed ports
 * @param {number[]} data.blocked_ports - Blocked ports
 * @param {string[]} data.dns_servers - Custom DNS servers
 * @param {boolean} data.leak_protection - Enable leak protection
 * @param {boolean} data.ipv6_protection - Enable IPv6 protection
 * @param {boolean} data.dns_leak_protection - Enable DNS leak protection
 * @param {boolean} data.webrtc_protection - Enable WebRTC leak protection
 * @param {boolean} data.auto_reconnect - Auto reconnect on disconnect
 * @param {number} data.reconnect_interval - Reconnect interval in seconds
 * @returns {Promise} Creation result
 */
export const createKillSwitch = async (data) => {
  return await apiRequest('/api/v1/kill-switch', {
    method: 'POST',
    data
  })
}

/**
 * Get kill switch configuration by ID
 * @param {string} id - Kill switch configuration ID
 * @returns {Promise} Kill switch configuration
 */
export const getKillSwitch = async (id) => {
  return await apiRequest(`/api/v1/kill-switch/${id}`, { method: 'GET' })
}

/**
 * Get kill switch configuration by interface ID
 * @param {string} interfaceId - Interface ID
 * @returns {Promise} Kill switch configuration
 */
export const getKillSwitchByInterface = async (interfaceId) => {
  return await apiRequest(`/api/v1/kill-switch/interface/${interfaceId}`, { method: 'GET' })
}

/**
 * List all kill switch configurations
 * @param {Object} params - Query parameters
 * @param {string} params.interface_id - Filter by interface ID
 * @param {boolean} params.enabled - Filter by enabled state
 * @returns {Promise} List of kill switch configurations
 */
export const listKillSwitches = async (params = {}) => {
  return await apiRequest('/api/v1/kill-switch', { method: 'GET', params })
}

/**
 * Update kill switch configuration
 * @param {string} id - Kill switch configuration ID
 * @param {Object} data - Updated configuration
 * @returns {Promise} Update result
 */
export const updateKillSwitch = async (id, data) => {
  return await apiRequest(`/api/v1/kill-switch/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete kill switch configuration
 * @param {string} id - Kill switch configuration ID
 * @returns {Promise} Deletion result
 */
export const deleteKillSwitch = async (id) => {
  return await apiRequest(`/api/v1/kill-switch/${id}`, { method: 'DELETE' })
}

/**
 * Enable kill switch (activate on agent)
 * @param {string} id - Kill switch configuration ID
 * @returns {Promise} Enable result with command tracking
 */
export const enableKillSwitch = async (id) => {
  return await apiRequest(`/api/v1/kill-switch/${id}/enable`, { method: 'POST' })
}

/**
 * Disable kill switch (deactivate on agent)
 * @param {string} id - Kill switch configuration ID
 * @returns {Promise} Disable result with command tracking
 */
export const disableKillSwitch = async (id) => {
  return await apiRequest(`/api/v1/kill-switch/${id}/disable`, { method: 'POST' })
}

/**
 * Add subnet to whitelist
 * @param {string} id - Kill switch configuration ID
 * @param {Object} data - Subnet data
 * @param {string} data.subnet - CIDR subnet (e.g., 192.168.1.0/24)
 * @returns {Promise} Update result
 */
export const addWhitelistSubnet = async (id, data) => {
  return await apiRequest(`/api/v1/kill-switch/${id}/whitelist/subnet`, {
    method: 'POST',
    data
  })
}

/**
 * Remove subnet from whitelist
 * @param {string} id - Kill switch configuration ID
 * @param {Object} data - Subnet data
 * @param {string} data.subnet - CIDR subnet to remove
 * @returns {Promise} Update result
 */
export const removeWhitelistSubnet = async (id, data) => {
  return await apiRequest(`/api/v1/kill-switch/${id}/whitelist/subnet`, {
    method: 'DELETE',
    data
  })
}

/**
 * Add subnet to blacklist
 * @param {string} id - Kill switch configuration ID
 * @param {Object} data - Subnet data
 * @param {string} data.subnet - CIDR subnet (e.g., 10.0.0.0/8)
 * @returns {Promise} Update result
 */
export const addBlacklistSubnet = async (id, data) => {
  return await apiRequest(`/api/v1/kill-switch/${id}/blacklist/subnet`, {
    method: 'POST',
    data
  })
}

/**
 * Remove subnet from blacklist
 * @param {string} id - Kill switch configuration ID
 * @param {Object} data - Subnet data
 * @param {string} data.subnet - CIDR subnet to remove
 * @returns {Promise} Update result
 */
export const removeBlacklistSubnet = async (id, data) => {
  return await apiRequest(`/api/v1/kill-switch/${id}/blacklist/subnet`, {
    method: 'DELETE',
    data
  })
}

export default {
  createKillSwitch,
  getKillSwitch,
  getKillSwitchByInterface,
  listKillSwitches,
  updateKillSwitch,
  deleteKillSwitch,
  enableKillSwitch,
  disableKillSwitch,
  addWhitelistSubnet,
  removeWhitelistSubnet,
  addBlacklistSubnet,
  removeBlacklistSubnet
}

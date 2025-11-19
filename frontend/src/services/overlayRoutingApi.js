import { apiRequest } from '../config/api'

/**
 * List all routing interfaces from global provider pool
 * @returns {Promise} Routing interfaces with health status
 */
export const listRoutingInterfaces = async () => {
  return await apiRequest('/api/v1/overlay/routing-interfaces', {
    method: 'GET'
  })
}

/**
 * Link routing interfaces to a server interface
 * @param {number} interfaceId - Server interface ID
 * @param {Object} data - Link configuration
 * @param {Array<string>} data.routing_interface_ids - Array of provider UUIDs
 * @param {string} data.routing_strategy - Strategy: round-robin, failover, geo-based, manual
 * @param {string} data.current_provider_id - Optional: initial active provider
 * @param {string} data.linked_by - Optional: user who created link
 * @returns {Promise} Link operation result
 */
export const linkRoutingInterfaces = async (interfaceId, data) => {
  return await apiRequest(`/api/v1/interfaces/${interfaceId}/overlay/links`, {
    method: 'POST',
    data
  })
}

/**
 * Unlink routing interface from server interface
 * @param {number} interfaceId - Server interface ID
 * @param {string} providerId - Provider UUID to unlink
 * @returns {Promise} Unlink operation result
 */
export const unlinkRoutingInterface = async (interfaceId, providerId) => {
  return await apiRequest(`/api/v1/interfaces/${interfaceId}/overlay/links/${providerId}`, {
    method: 'DELETE'
  })
}

/**
 * Configure geo-based routing rules
 * @param {number} interfaceId - Server interface ID
 * @param {Object} data - Geo rules configuration
 * @param {Array<Object>} data.rules - Array of geo rules
 * @param {string} data.rules[].country_code - Country code (ISO 3166-1 alpha-2)
 * @param {string} data.rules[].routing_interface_id - Provider UUID
 * @param {number} data.rules[].priority - Rule priority
 * @param {boolean} data.replace_existing - Replace all existing rules
 * @param {string} data.created_by - Optional: user who created rules
 * @returns {Promise} Configuration result
 */
export const configureGeoRules = async (interfaceId, data) => {
  return await apiRequest(`/api/v1/interfaces/${interfaceId}/overlay/geo-rules`, {
    method: 'POST',
    data
  })
}

/**
 * List geo-based routing rules for an interface
 * @param {number} interfaceId - Server interface ID
 * @returns {Promise} Geo rules with total count
 */
export const listGeoRules = async (interfaceId) => {
  return await apiRequest(`/api/v1/interfaces/${interfaceId}/overlay/geo-rules`, {
    method: 'GET'
  })
}

import { apiRequest } from '../config/api'

/**
 * Get all peer templates
 * @returns {Promise} Template list with counts
 */
export const listPeerTemplates = async () => {
  return await apiRequest('/api/v1/vpn/peer-templates', { method: 'GET' })
}

/**
 * Get templates for a specific interface
 * @param {number} interfaceId - Interface ID
 * @returns {Promise} Template list filtered by interface
 */
export const listTemplatesByInterface = async (interfaceId) => {
  return await apiRequest(`/api/v1/vpn/interfaces/${interfaceId}/templates`, { method: 'GET' })
}

/**
 * Get single template by ID
 * @param {number} id - Template ID
 * @returns {Promise} Template details
 */
export const getPeerTemplate = async (id) => {
  return await apiRequest(`/api/v1/vpn/peer-templates/${id}`, { method: 'GET' })
}

/**
 * Create new peer template
 * @param {Object} data - Template configuration
 * @param {string} data.template_name - Template name (required, max 100 chars)
 * @param {number} data.interface_id - Interface ID (required)
 * @param {string} data.tunnel_type - Tunnel type: 'full' or 'split' (required)
 * @param {string[]} data.server_networks - Networks behind server (CIDR format)
 * @param {string[]} data.peer_networks - Networks behind peer (CIDR format)
 * @param {number} data.persistent_keepalive - Keepalive interval (0-300 seconds)
 * @param {string} data.peer_type - Peer type: 'client', 'server', or 'other'
 * @param {string} data.description - Template description
 * @returns {Promise} Creation result
 */
export const createPeerTemplate = async (data) => {
  return await apiRequest('/api/v1/vpn/peer-templates', {
    method: 'POST',
    data
  })
}

/**
 * Update existing peer template
 * @param {number} id - Template ID
 * @param {Object} data - Updated template configuration (all fields optional)
 * @param {string} data.template_name - Template name
 * @param {string} data.tunnel_type - Tunnel type: 'full' or 'split'
 * @param {string[]} data.server_networks - Networks behind server
 * @param {string[]} data.peer_networks - Networks behind peer
 * @param {number} data.persistent_keepalive - Keepalive interval (0-300 seconds)
 * @param {string} data.peer_type - Peer type: 'client', 'server', or 'other'
 * @param {string} data.description - Template description
 * @returns {Promise} Update result
 */
export const updatePeerTemplate = async (id, data) => {
  return await apiRequest(`/api/v1/vpn/peer-templates/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete peer template
 * @param {number} id - Template ID
 * @returns {Promise} Deletion result
 */
export const deletePeerTemplate = async (id) => {
  return await apiRequest(`/api/v1/vpn/peer-templates/${id}`, { method: 'DELETE' })
}

export default {
  listPeerTemplates,
  listTemplatesByInterface,
  getPeerTemplate,
  createPeerTemplate,
  updatePeerTemplate,
  deletePeerTemplate
}

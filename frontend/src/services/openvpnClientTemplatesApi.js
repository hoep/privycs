import { apiRequest } from '../config/api'

/**
 * Get all OpenVPN client templates
 * @returns {Promise} Template list with counts
 */
export const listClientTemplates = async () => {
  return await apiRequest('/api/v1/openvpn/client-templates', { method: 'GET' })
}

/**
 * Get templates for a specific OpenVPN interface
 * @param {number} interfaceId - Interface ID
 * @returns {Promise} Template list filtered by interface
 */
export const listTemplatesByInterface = async (interfaceId) => {
  return await apiRequest(`/api/v1/openvpn/interfaces/${interfaceId}/templates`, { method: 'GET' })
}

/**
 * Get single template by ID
 * @param {number} id - Template ID
 * @returns {Promise} Template details
 */
export const getClientTemplate = async (id) => {
  return await apiRequest(`/api/v1/openvpn/client-templates/${id}`, { method: 'GET' })
}

/**
 * Create new OpenVPN client template
 * @param {Object} data - Template configuration
 * @param {string} data.template_name - Template name (required, max 100 chars)
 * @param {number} data.interface_id - Interface ID (required)
 * @param {string} data.tunnel_type - Tunnel type: 'full' or 'split' (required)
 * @param {boolean} data.redirect_gateway - Push redirect-gateway to client
 * @param {string[]} data.push_routes - Networks TO push to client (CIDR format)
 * @param {string[]} data.iroute - Networks FROM client (CIDR format)
 * @param {string[]} data.push_dns - DNS servers to push
 * @param {string[]} data.push_options - Additional push options
 * @param {string} data.client_type - Client type: 'standard', 'site-to-site', 'mobile', 'server', 'router'
 * @param {number} data.keepalive_ping - Ping interval (0-300 seconds)
 * @param {number} data.keepalive_timeout - Timeout (0-3600 seconds)
 * @param {boolean} data.push_reset - Reset server push options
 * @param {string} data.description - Template description
 * @returns {Promise} Creation result
 */
export const createClientTemplate = async (data) => {
  return await apiRequest('/api/v1/openvpn/client-templates', {
    method: 'POST',
    data
  })
}

/**
 * Update existing OpenVPN client template
 * @param {number} id - Template ID
 * @param {Object} data - Updated template configuration (all fields optional)
 * @returns {Promise} Update result
 */
export const updateClientTemplate = async (id, data) => {
  return await apiRequest(`/api/v1/openvpn/client-templates/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete OpenVPN client template
 * @param {number} id - Template ID
 * @returns {Promise} Deletion result
 */
export const deleteClientTemplate = async (id) => {
  return await apiRequest(`/api/v1/openvpn/client-templates/${id}`, { method: 'DELETE' })
}

/**
 * Generate CCD configuration from template
 * @param {number} id - Template ID
 * @returns {Promise} CCD configuration string
 */
export const generateCCDFromTemplate = async (id) => {
  return await apiRequest(`/api/v1/openvpn/client-templates/${id}/ccd`, { method: 'GET' })
}

export default {
  listClientTemplates,
  listTemplatesByInterface,
  getClientTemplate,
  createClientTemplate,
  updateClientTemplate,
  deleteClientTemplate,
  generateCCDFromTemplate
}

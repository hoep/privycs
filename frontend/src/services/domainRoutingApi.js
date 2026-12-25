import { tr } from '@/i18n'
import { apiRequest } from '../config/api'

/**
 * Domain Routing API
 * Manages domain-based VPN routing groups, rules, and service templates.
 * Uses dnsmasq + ipset on the agent to route traffic for specific domains through
 * designated VPN exit points or the system default gateway.
 *
 * Architecture: Frontend -> Gateway (REST API) -> Agent (WebSocket -> dnsmasq/ipset/iptables)
 */

// ============================================================================
// Domain Routing Groups
// ============================================================================

/**
 * List all domain routing groups for an agent
 * @param {string} agentId - Agent ID (required)
 * @returns {Promise} List of groups with rules
 */
export const listGroups = async (agentId) => {
  if (!agentId) {
    throw new Error(tr('agent_id is required'))
  }
  return await apiRequest(`/api/v1/domain-routing/agents/${agentId}/groups`, {
    method: 'GET'
  })
}

/**
 * List all domain routing groups across all agents
 * @returns {Promise} List of all groups with rules
 */
export const listAllGroups = async () => {
  return await apiRequest('/api/v1/domain-routing/groups', {
    method: 'GET'
  })
}

/**
 * Get single domain routing group with rules
 * @param {number} groupId - Group ID
 * @returns {Promise} Group details with domain rules
 */
export const getGroup = async (groupId) => {
  return await apiRequest(`/api/v1/domain-routing/groups/${groupId}`, {
    method: 'GET'
  })
}

/**
 * Create new domain routing group
 * @param {string} agentId - Agent ID (required)
 * @param {Object} data - Group data
 * @param {string} data.group_name - Group name
 * @param {string} data.description - Description
 * @param {string} data.exit_protocol - wireguard, openvpn, ipsec, or default
 * @param {number} data.exit_id - Exit point ID (0 for default gateway)
 * @param {boolean} data.enabled - Whether group is enabled
 * @returns {Promise} Created group
 */
export const createGroup = async (agentId, data) => {
  if (!agentId) {
    throw new Error(tr('agent_id is required'))
  }
  return await apiRequest(`/api/v1/domain-routing/agents/${agentId}/groups`, {
    method: 'POST',
    data
  })
}

/**
 * Update domain routing group
 * @param {number} groupId - Group ID
 * @param {Object} data - Update data (group_name, description, exit_protocol, exit_id, enabled)
 * @returns {Promise} Update result
 */
export const updateGroup = async (groupId, data) => {
  return await apiRequest(`/api/v1/domain-routing/groups/${groupId}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete domain routing group
 * @param {number} groupId - Group ID
 * @returns {Promise} Deletion result
 */
export const deleteGroup = async (groupId) => {
  return await apiRequest(`/api/v1/domain-routing/groups/${groupId}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// Domain Routing Rules
// ============================================================================

/**
 * Add a domain rule to a group
 * @param {number} groupId - Group ID
 * @param {string} domainPattern - Domain pattern (e.g., 'netflix.com')
 * @param {string} ruleType - Rule type ('domain' or 'ip_range')
 * @returns {Promise} Created rule
 */
export const addRule = async (groupId, domainPattern, ruleType = 'domain') => {
  return await apiRequest(`/api/v1/domain-routing/groups/${groupId}/rules`, {
    method: 'POST',
    data: { domain_pattern: domainPattern, rule_type: ruleType }
  })
}

/**
 * Remove a domain rule
 * @param {number} ruleId - Rule ID
 * @returns {Promise} Removal result
 */
export const removeRule = async (ruleId) => {
  return await apiRequest(`/api/v1/domain-routing/rules/${ruleId}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// Sync & Presets
// ============================================================================

/**
 * Force sync domain routing config to agent
 * @param {number} groupId - Group ID
 * @returns {Promise} Sync result
 */
export const syncGroup = async (groupId) => {
  return await apiRequest(`/api/v1/domain-routing/groups/${groupId}/sync`, {
    method: 'POST'
  })
}

/**
 * Test domain routing group on the agent
 * Runs 5 diagnostic checks: routing table, ip rules, DNS resolution, exit reachability, ipset
 * @param {number} groupId - Group ID
 * @returns {Promise} Test results with checks array
 */
export const testGroup = async (groupId) => {
  return await apiRequest(`/api/v1/domain-routing/groups/${groupId}/test`, {
    method: 'POST'
  })
}

/**
 * Copy an existing domain routing group (with all its rules) onto another agent,
 * remapping the exit point to one that is valid on the target agent.
 * @param {number} groupId - Source group ID
 * @param {Object} data - Copy data
 * @param {string} data.target_agent_id - Target agent ID (required)
 * @param {string} data.exit_protocol - wireguard, openvpn, ipsec, or default
 * @param {number} data.exit_id - Exit point ID on the target agent (0 for default gateway)
 * @param {boolean} [data.keep_synced] - Keep the copied group's learned IPs in sync with the source group
 * @returns {Promise} Created group on the target agent
 */
export const copyGroupToAgent = async (groupId, data) => {
  return await apiRequest(`/api/v1/domain-routing/groups/${groupId}/copy-to-agent`, {
    method: 'POST',
    data
  })
}

/**
 * Manually sync learned IPs from a group's source into it.
 * Only meaningful for groups that were copied with keep_synced=true (i.e. that
 * carry a source_group_id). Merges any IPs the source has learned since the
 * last sync into this group's ipset/config.
 * @param {number} groupId - Group ID (the synced copy, NOT the source)
 * @returns {Promise} Result including the number of merged IPs
 */
export const syncLearnedIPs = async (groupId) => {
  return await apiRequest(`/api/v1/domain-routing/groups/${groupId}/sync-learned`, {
    method: 'POST'
  })
}

/**
 * Get available streaming service presets
 * @returns {Promise} List of presets with domain lists
 */
export const getPresets = async () => {
  return await apiRequest('/api/v1/domain-routing/presets', {
    method: 'GET'
  })
}

/**
 * Create a domain routing group from a preset or template
 * @param {string} agentId - Agent ID (required)
 * @param {Object} data - Preset data
 * @param {string} data.preset - Preset name (for legacy presets)
 * @param {number} data.template_id - Template ID (for DB templates)
 * @param {string} data.exit_protocol - wireguard, openvpn, ipsec, or default
 * @param {number} data.exit_id - Exit point ID (0 for default gateway)
 * @returns {Promise} Created group
 */
export const createFromPreset = async (agentId, data) => {
  if (!agentId) {
    throw new Error(tr('agent_id is required'))
  }
  return await apiRequest(`/api/v1/domain-routing/agents/${agentId}/from-preset`, {
    method: 'POST',
    data
  })
}

// ============================================================================
// Service Templates (DB-backed domain pools)
// ============================================================================

/**
 * List all service templates with domains
 * @returns {Promise} List of templates
 */
export const listTemplates = async () => {
  return await apiRequest('/api/v1/domain-routing/templates', {
    method: 'GET'
  })
}

/**
 * Get a single service template with domains
 * @param {number} templateId - Template ID
 * @returns {Promise} Template with domains
 */
export const getTemplate = async (templateId) => {
  return await apiRequest(`/api/v1/domain-routing/templates/${templateId}`, {
    method: 'GET'
  })
}

/**
 * Create a custom service template
 * @param {Object} data - Template data
 * @param {string} data.name - Unique name (will be lowercased/underscored)
 * @param {string} data.display_name - Display name
 * @param {string} data.description - Description
 * @param {string} data.icon - Icon name (globe, film, play, musical-note)
 * @param {string} data.category - Category (streaming, custom, etc.)
 * @returns {Promise} Created template
 */
export const createTemplate = async (data) => {
  return await apiRequest('/api/v1/domain-routing/templates', {
    method: 'POST',
    data
  })
}

/**
 * Update a service template
 * @param {number} templateId - Template ID
 * @param {Object} data - Update data (display_name, description, icon, category)
 * @returns {Promise} Update result
 */
export const updateTemplate = async (templateId, data) => {
  return await apiRequest(`/api/v1/domain-routing/templates/${templateId}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete a non-builtin service template
 * @param {number} templateId - Template ID
 * @returns {Promise} Deletion result
 */
export const deleteTemplate = async (templateId) => {
  return await apiRequest(`/api/v1/domain-routing/templates/${templateId}`, {
    method: 'DELETE'
  })
}

/**
 * Add a domain to a service template
 * @param {number} templateId - Template ID
 * @param {string} domainPattern - Domain pattern
 * @returns {Promise} Created domain entry
 */
export const addTemplateDomain = async (templateId, domainPattern) => {
  return await apiRequest(`/api/v1/domain-routing/templates/${templateId}/domains`, {
    method: 'POST',
    data: { domain_pattern: domainPattern }
  })
}

/**
 * Remove a domain from a service template
 * @param {number} domainId - Domain record ID
 * @returns {Promise} Removal result
 */
export const removeTemplateDomain = async (domainId) => {
  return await apiRequest(`/api/v1/domain-routing/template-domains/${domainId}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// DoH Providers (DNS-over-HTTPS blocking configuration)
// ============================================================================

/**
 * List all DoH providers
 * @returns {Promise} List of DoH providers with enable/disable status
 */
export const listDohProviders = async () => {
  return await apiRequest('/api/v1/domain-routing/doh-providers', {
    method: 'GET'
  })
}

/**
 * Create a custom DoH provider
 * @param {Object} data - Provider data
 * @param {string} data.provider_name - Provider name
 * @param {string} data.ip_or_cidr - IP address or CIDR range
 * @param {string} data.category - Category (custom, etc.)
 * @param {string} data.description - Description
 * @param {boolean} data.enabled - Whether enabled
 * @returns {Promise} Created provider
 */
export const createDohProvider = async (data) => {
  return await apiRequest('/api/v1/domain-routing/doh-providers', {
    method: 'POST',
    data
  })
}

/**
 * Update a DoH provider (enable/disable, edit fields)
 * @param {number} id - Provider ID
 * @param {Object} data - Updated provider data
 * @returns {Promise} Updated provider
 */
export const updateDohProvider = async (id, data) => {
  return await apiRequest(`/api/v1/domain-routing/doh-providers/${id}`, {
    method: 'PUT',
    data
  })
}

/**
 * Delete a custom (non-builtin) DoH provider
 * @param {number} id - Provider ID
 * @returns {Promise} Deletion result
 */
export const deleteDohProvider = async (id) => {
  return await apiRequest(`/api/v1/domain-routing/doh-providers/${id}`, {
    method: 'DELETE'
  })
}

/**
 * Reset DoH providers to defaults (remove custom, re-enable all builtins)
 * @returns {Promise} Reset result
 */
export const resetDohProviders = async () => {
  return await apiRequest('/api/v1/domain-routing/doh-providers/reset', {
    method: 'POST'
  })
}

export default {
  listGroups,
  listAllGroups,
  getGroup,
  createGroup,
  updateGroup,
  deleteGroup,
  addRule,
  removeRule,
  syncGroup,
  testGroup,
  copyGroupToAgent,
  syncLearnedIPs,
  getPresets,
  createFromPreset,
  listTemplates,
  getTemplate,
  createTemplate,
  updateTemplate,
  deleteTemplate,
  addTemplateDomain,
  removeTemplateDomain,
  listDohProviders,
  createDohProvider,
  updateDohProvider,
  deleteDohProvider,
  resetDohProviders
}

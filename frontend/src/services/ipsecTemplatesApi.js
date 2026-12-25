/**
 * IPSec Connection Templates API Service
 * Provides CRUD operations for IPSec connection templates
 */

import { tr } from '@/i18n'
import { apiRequest } from '@/config/api'

const BASE_URL = '/api/v1/ipsec/templates'

/**
 * List all IPSec connection templates
 * @returns {Promise<{templates: Array, count: number}>}
 */
export async function listIPSecTemplates() {
  const response = await apiRequest(BASE_URL)
  return response
}

/**
 * Get a single IPSec template by ID
 * @param {number} id - Template ID
 * @returns {Promise<Object>}
 */
export async function getIPSecTemplate(id) {
  const response = await apiRequest(`${BASE_URL}/${id}`)
  return response
}

/**
 * Create a new IPSec connection template
 * @param {Object} data - Template data
 * @returns {Promise<Object>}
 */
export async function createIPSecTemplate(data) {
  const response = await apiRequest(BASE_URL, {
    method: 'POST',
    body: JSON.stringify(data)
  })
  return response
}

/**
 * Update an existing IPSec template
 * @param {number} id - Template ID
 * @param {Object} data - Fields to update
 * @returns {Promise<Object>}
 */
export async function updateIPSecTemplate(id, data) {
  const response = await apiRequest(`${BASE_URL}/${id}`, {
    method: 'PUT',
    body: JSON.stringify(data)
  })
  return response
}

/**
 * Delete an IPSec template
 * @param {number} id - Template ID
 * @returns {Promise<Object>}
 */
export async function deleteIPSecTemplate(id) {
  const response = await apiRequest(`${BASE_URL}/${id}`, {
    method: 'DELETE'
  })
  return response
}

/**
 * List templates for a specific interface (including global templates)
 * @param {number} interfaceId - Interface ID
 * @returns {Promise<{templates: Array, count: number}>}
 */
export async function listTemplatesByInterface(interfaceId) {
  const response = await apiRequest(`/api/v1/ipsec/interfaces/${interfaceId}/templates`)
  return response
}

/**
 * Template type options with descriptions
 */
export const TEMPLATE_TYPES = [
  { value: 'site-to-site', label: tr('Site-to-Site'), description: tr('Connect two networks securely') },
  { value: 'roadwarrior', label: tr('Road Warrior'), description: tr('Mobile/remote client connections') },
  { value: 'hub-spoke', label: tr('Hub & Spoke'), description: tr('Central hub with multiple spoke sites') },
  { value: 'mesh', label: tr('Mesh'), description: tr('Full mesh connectivity between sites') },
  { value: 'custom', label: tr('Custom'), description: tr('Custom configuration') }
]

/**
 * Authentication method options
 */
export const AUTH_METHODS = [
  { value: 'psk', label: tr('Pre-Shared Key (PSK)'), description: tr('Simple shared secret') },
  { value: 'pubkey', label: tr('Public Key (Certificate)'), description: tr('X.509 certificates') },
  { value: 'eap-mschapv2', label: tr('EAP-MSCHAPv2'), description: tr('Username/password for Windows') },
  { value: 'eap-tls', label: tr('EAP-TLS'), description: tr('Certificate-based EAP') },
  { value: 'eap-radius', label: tr('EAP-RADIUS'), description: tr('RADIUS server authentication') }
]

/**
 * DPD action options
 */
export const DPD_ACTIONS = [
  { value: 'none', label: tr('None'), description: tr('No action on DPD timeout') },
  { value: 'clear', label: tr('Clear'), description: tr('Clear connection on timeout') },
  { value: 'restart', label: tr('Restart'), description: tr('Restart connection on timeout') }
]

/**
 * Start/Close action options
 */
export const CONNECTION_ACTIONS = [
  { value: 'none', label: tr('None'), description: tr('No automatic action') },
  { value: 'trap', label: tr('Trap (On-Demand)'), description: tr('Connect when traffic detected') },
  { value: 'start', label: tr('Start'), description: tr('Connect immediately on startup') },
  { value: 'restart', label: tr('Restart'), description: tr('Reconnect automatically') }
]

/**
 * Common IKE proposals
 */
export const IKE_PROPOSALS = [
  'aes256-sha256-modp2048',
  'aes256-sha384-modp3072',
  'aes256gcm16-sha256-modp2048',
  'aes256gcm16-sha384-modp3072',
  'aes256gcm16-sha512-modp4096',
  'aes128-sha256-modp2048',
  'aes128gcm16-sha256-modp2048'
]

/**
 * Common ESP proposals
 */
export const ESP_PROPOSALS = [
  'aes256-sha256',
  'aes256-sha384',
  'aes256gcm16',
  'aes256gcm16-sha256',
  'aes256gcm16-sha384',
  'aes128-sha256',
  'aes128gcm16'
]

/**
 * Default template values
 */
export const DEFAULT_TEMPLATE = {
  template_name: '',
  interface_id: null,
  description: '',
  template_type: 'custom',
  local_ts: [],
  remote_ts: [],
  auth_method: 'psk',
  ike_version: 2,
  ike_proposals: ['aes256-sha256-modp2048'],
  ike_lifetime: '4h',
  esp_proposals: ['aes256-sha256'],
  child_lifetime: '1h',
  dpd_delay: '30s',
  dpd_timeout: '120s',
  dpd_action: 'restart',
  start_action: 'none',
  close_action: 'none',
  mode: 'tunnel',
  rekey_time: '3h',
  reauth_time: '0s',
  fragmentation: 'yes'
}

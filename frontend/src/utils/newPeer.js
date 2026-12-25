import { tr } from '@/i18n'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'
import { addPeerBypassNetworksBatch, addPeerExcludedNetworksBatch } from '@/services/overlayClientRoutingApi.js'

// Shared by the simple and the extended "add peer" dialog.

export const splitNetworks = (value) =>
  String(value || '').split(/[\n,]/).map(n => n.trim()).filter(Boolean)

/** The next free addresses of an interface, as the gateway sees them. */
export async function nextFreeAddresses(interfaceId) {
  const free = await apiRequest(`/api/v1/interfaces/${interfaceId}/next-free-ip`)
  return { ipv4: free?.ipv4 || '', ipv6: free?.ipv6 || '' }
}

/**
 * The networks the client is to route through the tunnel, from the Allowed IPs
 * field. Empty means everything. The peer's own addresses do not count.
 */
export function clientNetworks(allowedIps, ownAddresses = []) {
  const own = ownAddresses.flatMap(splitNetworks).map(a => a.split('/')[0])
  const networks = splitNetworks(allowedIps).filter(n => !own.includes(n.split('/')[0]))
  return networks.every(n => n === '0.0.0.0/0' || n === '::/0') ? '' : networks.join(', ')
}

const joined = (list) => (list || []).join(', ')

/** The form values a peer template stands for, including the ones it leaves empty. */
export function peerTemplateFields(template) {
  const split = template.tunnel_type === 'split'
  const fields = {
    tunnel_type: split ? 'split' : 'full',
    allowed_ips: split ? joined(template.server_networks) : '0.0.0.0/0, ::/0',
    server_networks: joined(template.server_networks),
    peer_networks: joined(template.peer_networks),
    bypass_networks: joined(template.bypass_networks),
    excluded_networks: joined(template.excluded_networks)
  }
  if (template.peer_type) fields.peer_type = template.peer_type
  if (template.interface_id) fields.interface_id = String(template.interface_id)
  if (template.persistent_keepalive != null) fields.persistent_keepalive = template.persistent_keepalive
  return fields
}

/**
 * The exit selection a template gives a new shield client. A fixed exit is
 * chosen per client, so "manual" only leads to a hint after creation.
 */
export function templateRouting(template) {
  const policy = template?.routing_policy
  if (!policy || policy === 'manual') return {}
  if (policy !== 'round_robin') return { routing_policy: policy }
  return {
    routing_policy: policy,
    round_robin_region: template.round_robin_region || 'all',
    round_robin_interval: template.round_robin_interval || 300
  }
}

export function hintFixedExit(template) {
  if (template?.routing_policy !== 'manual') return
  useToast().showToast(tr('The template asks for a fixed exit: choose it under "Manage routing" of the new client'), 'info')
}

/** Stores the bypass and excluded networks of a new client; a failure is shown. */
export async function saveNewPeerNetworks(peerId, bypass, excluded, protocol = 'wireguard') {
  const save = async (label, add, value) => {
    const networks = splitNetworks(value)
    if (!peerId || !networks.length) return
    let reason = ''
    try {
      // One request for the whole set: each request pushes the peer's complete
      // set to the site.
      const result = await add(peerId, protocol, networks)
      if (result?.success !== false) return
      reason = result.message
    } catch (error) {
      reason = error.message
    }
    useToast().showToast(tr('The {0} was created, but its {1} networks were not fully applied: {2}', [protocol === 'wireguard' ? tr('peer') : tr('client'), label, reason || tr('unknown error')]), 'warning')
  }
  await save('bypass', addPeerBypassNetworksBatch, bypass)
  await save('excluded', addPeerExcludedNetworksBatch, excluded)
}

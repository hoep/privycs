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

/** Stores the bypass and excluded networks of a new peer; a failure is shown. */
export async function saveNewPeerNetworks(peerId, bypass, excluded) {
  const save = async (label, add, value) => {
    const networks = splitNetworks(value)
    if (!peerId || !networks.length) return
    let reason = ''
    try {
      // One request for the whole set: each request pushes the peer's complete
      // set to the site.
      const result = await add(peerId, 'wireguard', networks)
      if (result?.success !== false) return
      reason = result.message
    } catch (error) {
      reason = error.message
    }
    useToast().showToast(`The peer was created, but its ${label} networks were not fully applied: ${reason || 'unknown error'}`, 'warning')
  }
  await save('bypass', addPeerBypassNetworksBatch, bypass)
  await save('excluded', addPeerExcludedNetworksBatch, excluded)
}

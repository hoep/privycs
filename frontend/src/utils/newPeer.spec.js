import { describe, it, expect, vi } from 'vitest'

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))
vi.mock('@/config/api.js', () => ({ apiRequest: vi.fn().mockResolvedValue({ ipv4: '10.0.4.7/32', ipv6: '' }) }))
const addBypass = vi.fn()
const addExcluded = vi.fn()
vi.mock('@/services/overlayClientRoutingApi.js', () => ({
  addPeerBypassNetworksBatch: (...a) => addBypass(...a),
  addPeerExcludedNetworksBatch: (...a) => addExcluded(...a),
}))

import { clientNetworks, nextFreeAddresses, peerTemplateFields, saveNewPeerNetworks, templateRouting } from './newPeer.js'

describe('newPeer', () => {
  it('treats catch-all and own addresses as "everything"', () => {
    expect(clientNetworks('')).toBe('')
    expect(clientNetworks('0.0.0.0/0, ::/0')).toBe('')
    expect(clientNetworks('10.0.0.5/32', ['10.0.0.5/32'])).toBe('')
    expect(clientNetworks('10.0.0.5/32, 10.1.0.0/16', ['10.0.0.5/32'])).toBe('10.1.0.0/16')
  })

  it('takes the free addresses from the gateway', async () => {
    expect(await nextFreeAddresses(3)).toEqual({ ipv4: '10.0.4.7/32', ipv6: '' })
  })

  it('shows networks that were not applied', async () => {
    addBypass.mockResolvedValue({ success: false, message: 'site offline' })
    addExcluded.mockRejectedValue(new Error('invalid network'))
    await saveNewPeerNetworks(5, '10.1.0.0/16', '10.2.0.0/16')
    expect(showToast.mock.calls.map(c => c[0]).join()).toMatch(/bypass.*site offline.*excluded.*invalid network/)
  })

  it('takes every setting from a template and clears the rest', () => {
    expect(peerTemplateFields({
      tunnel_type: 'split', interface_id: 4, server_networks: ['10.1.0.0/16', '10.2.0.0/16'], persistent_keepalive: 0,
      bypass_networks: null, excluded_networks: ['192.168.0.0/16']
    })).toEqual({
      tunnel_type: 'split', interface_id: '4', allowed_ips: '10.1.0.0/16, 10.2.0.0/16', server_networks: '10.1.0.0/16, 10.2.0.0/16',
      peer_networks: '', bypass_networks: '', excluded_networks: '192.168.0.0/16', persistent_keepalive: 0
    })
    expect(peerTemplateFields({ tunnel_type: 'full' }).allowed_ips).toBe('0.0.0.0/0, ::/0')
  })

  it('takes the exit selection from a template, but no fixed exit', () => {
    expect(templateRouting(null)).toEqual({})
    expect(templateRouting({ routing_policy: 'manual' })).toEqual({})
    expect(templateRouting({ routing_policy: 'geo_nearest', round_robin_region: 'asia' })).toEqual({ routing_policy: 'geo_nearest' })
    expect(templateRouting({ routing_policy: 'round_robin', round_robin_region: 'asia', round_robin_interval: 600 }))
      .toEqual({ routing_policy: 'round_robin', round_robin_region: 'asia', round_robin_interval: 600 })
  })
})

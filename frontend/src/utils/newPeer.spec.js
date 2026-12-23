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

import { clientNetworks, nextFreeAddresses, saveNewPeerNetworks } from './newPeer.js'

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
})

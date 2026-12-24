// @vitest-environment jsdom
/* eslint-disable vue/one-component-per-file */
// SecurityView — banning and unbanning an address by hand.
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref } from 'vue'
import { flushPromises, shallowMount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiRequest = vi.fn()
const showToast = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...args) => apiRequest(...args) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))
vi.mock('@/composables/useWebSocket', () => ({ useWebSocket: () => ({ on: () => () => {} }) }))
vi.mock('@/composables/useAlertLoader', () => ({
  useAlertLoader: () => ({ isLoading: ref(false), suricataAlerts: ref([]), loadSuricataAlertsForAgents: vi.fn() })
}))
vi.mock('@/composables/useThreatIntel', () => ({ useThreatIntel: () => new Proxy({}, { get: () => vi.fn() }) }))
vi.mock('@/composables/useGeolocation', () => ({
  useGeolocation: () => ({ geolocationAvailable: ref(false), checkGeolocationStatus: vi.fn(), batchLookupIPs: vi.fn() })
}))
vi.mock('vue-router', () => ({
  useRoute: () => ({ path: '/security/bans', query: {}, params: {} }),
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() })
}))

import SecurityView from './SecurityView.vue'

const network = {
  id: 5, agent_id: 'site-a', ip_address: '203.0.113.0', cidr_range: '203.0.113.0/24',
  origin: 'manual', is_active: true, expires_at: null, reason: 'scanner'
}
let blockAnswer, wrapper

beforeEach(async () => {
  setActivePinia(createPinia())
  apiRequest.mockReset()
  showToast.mockReset()
  blockAnswer = { success: true, message: '198.51.100.7 is banned', offline_agents: ['site-b'] }
  apiRequest.mockImplementation(async (url) => {
    if (url.includes('/crowdsec/block')) {
      if (blockAnswer instanceof Error) throw blockAnswer
      return blockAnswer
    }
    if (url.includes('/crowdsec/unblock')) return { success: true, message: '203.0.113.0/24 is no longer banned' }
    if (url.includes('/crowdsec/decisions')) return { success: true, decisions: [network] }
    return {}
  })
  wrapper = shallowMount(SecurityView, { global: { stubs: { Dialog: true, TransitionRoot: true } } })
  await flushPromises()
  wrapper.vm.agents = [{ id: 'site-a' }]
})
afterEach(() => wrapper.unmount())

const calls = (part) => apiRequest.mock.calls.filter(([url]) => url.includes(part))

describe('SecurityView manual bans', () => {
  it('sends the ban and reports what the sites answered', async () => {
    wrapper.vm.openAddBanModal()
    wrapper.vm.manualBan.ipAddress = ' 198.51.100.7 '
    await wrapper.vm.addManualBan()
    expect(calls('/crowdsec/block')).toEqual([['/api/v1/admin/agent/site-a/crowdsec/block', {
      method: 'POST',
      data: { ip_address: '198.51.100.7', duration: '24h', reason: '', decision_type: 'ban' }
    }]])
    expect(showToast).toHaveBeenCalledWith('IP Banned', expect.stringContaining('site-b'), 'success')
    expect(wrapper.vm.showAddBanModal).toBe(false)
  })

  it('keeps the dialog open and shows the reason of a refusal', async () => {
    blockAnswer = new Error('HTTP 409: 198.51.100.7 is your own address')
    wrapper.vm.openAddBanModal()
    wrapper.vm.manualBan.ipAddress = '198.51.100.7'
    await wrapper.vm.addManualBan()
    expect(showToast).toHaveBeenCalledWith('Ban Failed', '198.51.100.7 is your own address', 'error')
    expect(wrapper.vm.showAddBanModal).toBe(true)
  })

  it('does not send an invalid address', async () => {
    wrapper.vm.openAddBanModal()
    wrapper.vm.manualBan.ipAddress = '0.0.0.0/0'
    await wrapper.vm.addManualBan()
    expect(calls('/crowdsec/block')).toHaveLength(0)
    expect(wrapper.vm.ipValidationError).toContain('/8')
  })

  it('opens empty after a cancelled ban', () => {
    wrapper.vm.manualBan.ipAddress = '1.2.3.4'
    wrapper.vm.openAddBanModal()
    expect(wrapper.vm.manualBan.ipAddress).toBe('')
  })

  it('removes the whole network', async () => {
    wrapper.vm.deleteManualBan(network)
    await wrapper.vm.confirmDeleteBan()
    expect(calls('/crowdsec/unblock')[0][1].data).toEqual({ ip_address: '203.0.113.0/24' })
    expect(wrapper.vm.bannedPrefix(network)).toBe('/24')
    expect(wrapper.vm.bannedPrefix({ ip_address: '1.2.3.4', cidr_range: '1.2.3.4/32' })).toBe('')
  })

  it('an automatic ban does not stop a ban by hand', async () => {
    vi.useFakeTimers()
    wrapper.vm.decisions = [{ ip_address: '198.51.100.9', origin: 'suricata', is_active: true }]
    wrapper.vm.handleBanFromAlert({ src_ip: '198.51.100.9', agent_id: 'site-a', signature: 'scan' })
    vi.advanceTimersByTime(300)
    vi.useRealTimers()
    expect(wrapper.vm.showAddBanModal).toBe(true)
    expect(wrapper.vm.manualBan).toMatchObject({ ipAddress: '198.51.100.9', agentId: 'site-a' })
  })
})

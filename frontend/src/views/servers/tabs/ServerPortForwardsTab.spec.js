// @vitest-environment jsdom
/**
 * ServerPortForwardsTab -- the list must show what the gateway returns.
 * The gateway answers GET .../port-forwards with { success, data: [...], count };
 * the tab used to look for a "forwards" key and always showed an empty list.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const listPortForwards = vi.fn()
vi.mock('@/services/portForwardApi', () => ({
  listPortForwards: (...a) => listPortForwards(...a),
  createPortForward: vi.fn(),
  updatePortForward: vi.fn(),
  setPortForwardEnabled: vi.fn(),
  deletePortForward: vi.fn(),
  protocolOptions: [],
  listenFamilyOptions: [],
  getListenFamilyName: (f) => f,
}))
vi.mock('@/composables/useDialog', () => ({ useDialog: () => ({ showConfirm: vi.fn() }) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: vi.fn() }) }))

import ServerPortForwardsTab from './ServerPortForwardsTab.vue'

const fwd = {
  id: 2, protocol: 'tcp', listen_port: 8080, listen_family: 'v4', dest_ip: '10.8.0.3',
  dest_port: 8080, wg_interface: 'wg0', preserve_source: false, enabled: true,
}

async function mountTab() {
  const w = mount(ServerPortForwardsTab, { props: { serverId: 'agent-a' }, global: { stubs: { AppSwitch: true } } })
  await flushPromises()
  return w
}

describe('ServerPortForwardsTab list', () => {
  it('shows forwards from the gateway { data: [...] } envelope', async () => {
    listPortForwards.mockResolvedValueOnce({ success: true, data: [fwd], count: 1 })
    const w = await mountTab()
    expect(listPortForwards).toHaveBeenCalledWith('agent-a')
    expect(w.text()).toContain('10.8.0.3:8080')
    expect(w.text()).not.toContain('No published services')
  })

  it('accepts a raw array', async () => {
    listPortForwards.mockResolvedValueOnce([fwd])
    const w = await mountTab()
    expect(w.text()).toContain('10.8.0.3:8080')
  })

  it('shows the empty state for an empty list', async () => {
    listPortForwards.mockResolvedValueOnce({ success: true, data: [], count: 0 })
    const w = await mountTab()
    expect(w.text()).toContain('No published services')
  })
})

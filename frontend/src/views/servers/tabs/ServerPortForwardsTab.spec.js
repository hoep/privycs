// @vitest-environment jsdom
/**
 * ServerPortForwardsTab -- the list must show what the gateway returns.
 * The gateway answers GET .../port-forwards with { success, data: [...], count };
 * the tab used to look for a "forwards" key and always showed an empty list.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const listPortForwards = vi.fn()
const deletePortForward = vi.fn()
const showToast = vi.fn()
vi.mock('@/services/portForwardApi', () => ({
  listPortForwards: (...a) => listPortForwards(...a),
  createPortForward: vi.fn(),
  updatePortForward: vi.fn(),
  setPortForwardEnabled: vi.fn(),
  deletePortForward: (...a) => deletePortForward(...a),
  protocolOptions: [],
  listenFamilyOptions: [],
  getListenFamilyName: (f) => f,
}))
vi.mock('@/composables/useDialog', () => ({ useDialog: () => ({ showConfirm: vi.fn().mockResolvedValue(true) }) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: (...a) => showToast(...a) }) }))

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

  it('shows what the site made of each service', async () => {
    listPortForwards.mockResolvedValueOnce({ data: [
      { ...fwd, id: 1, apply_state: { success: true } },
      { ...fwd, id: 2, apply_state: { success: false, error: 'port 22 is the SSH port of this host' } },
      { ...fwd, id: 3, apply_state: { success: true, note: 'this site has no route to 10.8.0.3' } },
      { ...fwd, id: 4, apply_state: null },
      { ...fwd, id: 5, enabled: false },
    ] })
    const w = await mountTab()
    const rows = w.findAll('tbody tr').map((r) => r.text())
    expect(rows[0]).toContain('Published')
    expect(rows[1]).toContain('Not published')
    expect(rows[1]).toContain('port 22 is the SSH port of this host')
    expect(rows[2]).toContain('no route to 10.8.0.3')
    expect(rows[3]).toContain('Waiting for the site')
    expect(rows[4]).toContain('Off')
  })

  it('says when a removal has to wait for an offline site', async () => {
    listPortForwards.mockResolvedValue({ data: [fwd] })
    deletePortForward.mockResolvedValueOnce({ success: true, site_offline: true })
    const w = await mountTab()
    await w.find('[title="Remove published service"]').trigger('click')
    await flushPromises()
    expect(showToast).toHaveBeenCalledWith(expect.stringContaining('takes effect when it reconnects'), 'warning')
  })
})

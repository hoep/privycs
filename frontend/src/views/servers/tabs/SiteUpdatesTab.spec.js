// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { shallowMount, flushPromises } from '@vue/test-utils'

const { showToast } = vi.hoisted(() => ({ showToast: vi.fn() }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))
vi.mock('@/config/api', () => ({ apiRequest: vi.fn().mockResolvedValue({}) }))
import SiteUpdatesTab from './SiteUpdatesTab.vue'

const sockets = []
class FakeSocket {
  constructor() { sockets.push(this) }
  close() { this.onclose?.({}) }
  say(data) { this.onmessage({ data: JSON.stringify(data) }) }
}

describe('SiteUpdatesTab', () => {
  let wrapper
  beforeEach(() => {
    vi.useFakeTimers()
    vi.stubGlobal('WebSocket', FakeSocket)
    sockets.length = 0
    showToast.mockReset()
    localStorage.clear()
    wrapper = shallowMount(SiteUpdatesTab, { props: { serverId: 's1', serverData: {} } })
  })
  afterEach(() => {
    wrapper.unmount()
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('reconnects during an upgrade and takes over its result', async () => {
    await wrapper.vm.upgradeAll()
    sockets[0].close()
    vi.advanceTimersByTime(5000)
    expect(sockets).toHaveLength(2)
    sockets[1].say({ type: 'upgrade_state', running: true, finished: false })
    expect(wrapper.vm.isUpgrading).toBe(true)
    sockets[1].say({ type: 'upgrade_state', running: false, finished: true, success: false, error: 'dpkg failed' })
    expect(wrapper.vm.isUpgrading).toBe(false)
    expect(showToast).toHaveBeenCalledWith('dpkg failed', 'error')
  })

  it('says so when the result of an upgrade is unknown', async () => {
    await wrapper.vm.upgradeAll()
    sockets[0].say({ type: 'upgrade_state', running: false, finished: false })
    expect(wrapper.vm.isUpgrading).toBe(false)
    expect(showToast.mock.calls[0][0]).toMatch(/not known/)
  })

  it('ends a check that failed, warned or was never answered', async () => {
    await wrapper.vm.checkForUpdates()
    sockets[0].say({ type: 'update_check_error', error: 'no apt' })
    expect(wrapper.vm.isCheckingUpdates).toBe(false)
    expect(showToast).toHaveBeenLastCalledWith('no apt', 'error')

    await wrapper.vm.checkForUpdates()
    sockets[0].say({ type: 'update_check_result', packages: [], warning: 'old lists' })
    expect(showToast).toHaveBeenLastCalledWith('old lists', 'warning')

    await wrapper.vm.checkForUpdates()
    await flushPromises()
    vi.advanceTimersByTime(5 * 60 * 1000)
    expect(wrapper.vm.isCheckingUpdates).toBe(false)
    expect(showToast.mock.lastCall[1]).toBe('error')
  })

  it('does not reconnect after the page was left', () => {
    wrapper.unmount()
    vi.advanceTimersByTime(20000)
    expect(sockets).toHaveLength(1)
  })
})

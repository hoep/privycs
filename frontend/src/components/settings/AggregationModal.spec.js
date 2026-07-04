// @vitest-environment jsdom
/**
 * AggregationModal — unit tests
 *
 * Trigger-aggregation dialog. Logic under test (script-side):
 *   - the success/error/loading flags drive which note box and which footer
 *     button label render (Cancel vs Close, Trigger button hidden on success)
 *   - the warning list hides "permanently aggregate" when dryRun is on
 *   - triggerAggregation() builds the payload from selectedTier + dryRun, sets
 *     success + jobResult on resolve and schedules a delayed 'triggered' emit,
 *     or surfaces err.response.data.error / err.message on reject
 *
 * The `../../services/dataRetentionApi` module is APP-LOCAL → vi.mock'd
 * (triggerAggregation + formatDuration) and reset per-test.
 *
 * The modal uses Headless-UI's <Dialog> (the ".dlg" modal shell), which
 * TELEPORTS its panel to document.body (not inside the @vue/test-utils
 * wrapper) and needs ResizeObserver (absent in jsdom). Nothing is stubbed
 * here — the real Dialog/TransitionRoot/TransitionChild render, so DOM
 * assertions query document.body instead of the wrapper, and mounts use
 * attachTo: document.body so the teleport target exists.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import AggregationModal from './AggregationModal.vue'

// Headless-UI Dialog (the .dlg modal shell) needs ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

const triggerAggregation = vi.fn()
const formatDuration = vi.fn((ms) => `${ms}ms`)

vi.mock('../../services/dataRetentionApi', () => ({
  triggerAggregation: (...a) => triggerAggregation(...a),
  formatDuration: (...a) => formatDuration(...a),
}))

// Auth store: the modal stamps the current user's email onto the payload.
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ user: { email: 'admin@example.com' } }),
}))

function mountModal() {
  // attachTo body so Headless-UI's Dialog can teleport its panel into a real
  // DOM node (the .dlg panel renders in document.body, not inside the wrapper).
  return mount(AggregationModal, {
    attachTo: document.body,
  })
}

beforeEach(() => {
  triggerAggregation.mockReset().mockResolvedValue({ job_log: { id: 7 }, duration_ms: 1500 })
  formatDuration.mockClear()
})

afterEach(() => {
  vi.restoreAllMocks()
  // Remove any teleported Headless-UI dialog nodes left in body between tests.
  document.body.innerHTML = ''
})

describe('AggregationModal', () => {
  it('defaults the selected tier to "all" and enables the trigger button', async () => {
    mountModal()
    await flushPromises()
    const selectedCard = document.body.querySelector('.ocard.sel')
    expect(selectedCard?.textContent).toContain('All Tiers')
    const trigger = [...document.body.querySelectorAll('button')].find((b) => b.textContent.includes('Start Aggregation'))
    expect(trigger).toBeTruthy()
    expect(trigger.hasAttribute('disabled')).toBe(false)
  })

  it('warns about permanent aggregation unless dry-run is enabled', async () => {
    mountModal()
    await flushPromises()
    expect(document.body.textContent).toContain('permanently aggregate raw data')
    const toggle = document.body.querySelector('button.tg')
    expect(toggle).toBeTruthy()
    toggle.click() // toggle dryRun → true
    await flushPromises()
    expect(document.body.textContent).not.toContain('permanently aggregate raw data')
  })

  it('triggerAggregation sends the tier + dryRun payload and emits triggered after the delay', async () => {
    vi.useFakeTimers()
    try {
      const wrapper = mountModal()
      wrapper.vm.dryRun = true
      await wrapper.vm.triggerAggregation()
      expect(triggerAggregation).toHaveBeenCalledTimes(1)
      const payload = triggerAggregation.mock.calls[0][0]
      expect(payload.tier).toBe('all')
      expect(payload.dry_run).toBe(true)
      expect(wrapper.vm.success).toBe(true)
      // 'triggered' only fires after the 2s timer.
      expect(wrapper.emitted('triggered')).toBeFalsy()
      vi.advanceTimersByTime(2000)
      expect(wrapper.emitted('triggered')).toBeTruthy()
    } finally {
      vi.useRealTimers()
    }
  })

  it('shows the success box with the job id after a successful trigger', async () => {
    const wrapper = mountModal()
    await wrapper.vm.triggerAggregation()
    await flushPromises()
    expect(document.body.textContent).toContain('Aggregation Started')
    expect(document.body.textContent).toContain('Job ID: 7')
  })

  it('swaps the footer to a single Close button after success (no trigger button)', async () => {
    const wrapper = mountModal()
    await wrapper.vm.triggerAggregation()
    await flushPromises()
    const buttons = [...document.body.querySelectorAll('button')]
    expect(buttons.some((b) => b.textContent.includes('Start Aggregation'))).toBe(false)
    expect(buttons.some((b) => b.textContent.trim() === 'Close')).toBe(true)
  })

  it('prefers err.response.data.error for the error message on failure', async () => {
    triggerAggregation.mockRejectedValueOnce({ response: { data: { error: 'tier busy' } } })
    const wrapper = mountModal()
    await wrapper.vm.triggerAggregation()
    await flushPromises()
    expect(document.body.textContent).toContain('tier busy')
    expect(wrapper.vm.success).toBe(false)
  })

  it('falls back to err.message when no structured response error exists', async () => {
    triggerAggregation.mockRejectedValueOnce(new Error('network down'))
    const wrapper = mountModal()
    await wrapper.vm.triggerAggregation()
    await flushPromises()
    expect(document.body.textContent).toContain('network down')
  })

  it('emits close when Cancel is clicked', async () => {
    const wrapper = mountModal()
    await flushPromises()
    const cancel = [...document.body.querySelectorAll('button')].find((b) => b.textContent.trim() === 'Cancel')
    expect(cancel).toBeTruthy()
    cancel.click()
    await flushPromises()
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})

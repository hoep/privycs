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
 * (triggerAggregation + formatDuration) and reset per-test. Headless
 * Dialog/Transition and the AppSwitch/AppRadioGroup children are pass-through
 * stubs via global.stubs. Fake timers cover the setTimeout('triggered') path.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import AggregationModal from './AggregationModal.vue'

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

const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

// AppRadioGroup / AppSwitch v-model stubs we can drive from tests.
const RadioGroupStub = {
  name: 'AppRadioGroup',
  props: ['modelValue', 'options', 'label'],
  emits: ['update:modelValue'],
  render() {
    return h('div', { class: 'rg-stub' }, this.modelValue)
  },
}
const SwitchStub = {
  name: 'AppSwitch',
  props: ['modelValue'],
  emits: ['update:modelValue'],
  render() {
    return h('button', {
      class: 'sw-stub',
      onClick: () => this.$emit('update:modelValue', !this.modelValue),
    })
  },
}

function mountModal() {
  return mount(AggregationModal, {
    global: {
      stubs: {
        TransitionRoot: passthrough('TransitionRoot'),
        TransitionChild: passthrough('TransitionChild'),
        Dialog: passthrough('Dialog'),
        DialogPanel: passthrough('DialogPanel'),
        DialogTitle: passthrough('DialogTitle'),
        AppRadioGroup: RadioGroupStub,
        AppSwitch: SwitchStub,
      },
    },
  })
}

beforeEach(() => {
  triggerAggregation.mockReset().mockResolvedValue({ job_log: { id: 7 }, duration_ms: 1500 })
  formatDuration.mockClear()
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('AggregationModal', () => {
  it('defaults the selected tier to "all" and enables the trigger button', () => {
    const wrapper = mountModal()
    expect(wrapper.find('.rg-stub').text()).toBe('all')
    const trigger = wrapper.findAll('button').find((b) => b.text().includes('Start Aggregation'))
    expect(trigger.attributes('disabled')).toBeUndefined()
  })

  it('warns about permanent aggregation unless dry-run is enabled', async () => {
    const wrapper = mountModal()
    expect(wrapper.text()).toContain('permanently aggregate raw data')
    await wrapper.find('.sw-stub').trigger('click') // toggle dryRun → true
    expect(wrapper.text()).not.toContain('permanently aggregate raw data')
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
    expect(wrapper.text()).toContain('Aggregation Started')
    expect(wrapper.text()).toContain('Job ID: 7')
  })

  it('swaps the footer to a single Close button after success (no trigger button)', async () => {
    const wrapper = mountModal()
    await wrapper.vm.triggerAggregation()
    await flushPromises()
    expect(wrapper.findAll('button').some((b) => b.text().includes('Start Aggregation'))).toBe(false)
    expect(wrapper.findAll('button').some((b) => b.text().trim() === 'Close')).toBe(true)
  })

  it('prefers err.response.data.error for the error message on failure', async () => {
    triggerAggregation.mockRejectedValueOnce({ response: { data: { error: 'tier busy' } } })
    const wrapper = mountModal()
    await wrapper.vm.triggerAggregation()
    await flushPromises()
    expect(wrapper.text()).toContain('tier busy')
    expect(wrapper.vm.success).toBe(false)
  })

  it('falls back to err.message when no structured response error exists', async () => {
    triggerAggregation.mockRejectedValueOnce(new Error('network down'))
    const wrapper = mountModal()
    await wrapper.vm.triggerAggregation()
    await flushPromises()
    expect(wrapper.text()).toContain('network down')
  })

  it('emits close when Cancel is clicked', async () => {
    const wrapper = mountModal()
    await wrapper.findAll('button').find((b) => b.text().trim() === 'Cancel').trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })
})

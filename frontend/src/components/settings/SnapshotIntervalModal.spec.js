// @vitest-environment jsdom
/**
 * SnapshotIntervalModal — unit tests
 *
 * Focus on the component's own logic: the `validationError` computed across the
 * 5..1440 range, the `formatIntervalDescription` human-readable branches, the
 * quick-preset buttons (set value + active class), and that an invalid value
 * disables the apply button.
 *
 * The shared @headlessui/vue + @heroicons components are replaced with
 * mount-scoped pass-through stubs (NEVER vi.mock, which would leak a partial
 * mock across files). dataRetentionApi is APP-LOCAL, so it is the only vi.mock,
 * reset in afterEach. NumberInput is a real app child component (kept real so
 * v-model + the numeric coercion behave as in production).
 */
import { describe, it, expect, afterEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'

// App-local API module — safe to vi.mock (reset below).
vi.mock('../../services/dataRetentionApi', () => ({
  updateSnapshotConfig: vi.fn().mockResolvedValue({ ok: true }),
}))

import SnapshotIntervalModal from './SnapshotIntervalModal.vue'

// Pass-through stubs for shared libs so slot content renders unwrapped.
const passthrough = (name) => ({ name, template: '<div><slot /></div>' })
const iconStub = (name) => ({ name, template: '<span />' })

function mountModal(props = {}) {
  return mount(SnapshotIntervalModal, {
    props: { currentInterval: 30, ...props },
    global: {
      stubs: {
        TransitionRoot: passthrough('TransitionRoot'),
        TransitionChild: passthrough('TransitionChild'),
        Dialog: passthrough('Dialog'),
        DialogPanel: passthrough('DialogPanel'),
        DialogTitle: passthrough('DialogTitle'),
        ClockIcon: iconStub('ClockIcon'),
        ArrowPathIcon: iconStub('ArrowPathIcon'),
      },
    },
  })
}

describe('SnapshotIntervalModal', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('seeds the interval from the currentInterval prop and renders its description', () => {
    const wrapper = mountModal({ currentInterval: 30 })
    expect(wrapper.text()).toContain('Snapshot recorded every 30 minutes')
  })

  it('shows the "required" validation error when the interval is cleared to 0', async () => {
    const wrapper = mountModal({ currentInterval: 0 })
    await nextTick()
    expect(wrapper.text()).toContain('Interval is required')
  })

  it('shows the minimum-interval error below 5 minutes', async () => {
    const wrapper = mountModal({ currentInterval: 3 })
    await nextTick()
    expect(wrapper.text()).toContain('Minimum interval is 5 minutes')
  })

  it('shows the maximum-interval error above 1440 minutes', async () => {
    const wrapper = mountModal({ currentInterval: 2000 })
    await nextTick()
    expect(wrapper.text()).toContain('Maximum interval is 1440 minutes')
  })

  it('formats a whole-hour interval without leftover minutes', () => {
    const wrapper = mountModal({ currentInterval: 120 })
    expect(wrapper.text()).toContain('Snapshot recorded every 2 hours')
  })

  it('formats the once-per-day boundary at 1440 minutes', () => {
    const wrapper = mountModal({ currentInterval: 1440 })
    expect(wrapper.text()).toContain('Snapshot recorded once per day')
  })

  it('applies a quick preset value when its button is clicked', async () => {
    const wrapper = mountModal({ currentInterval: 30 })
    const presetButtons = wrapper.findAll('.si-preset')
    // Presets: 5,15,30,60,120,360 -> the "1 hour" button is index 3.
    await presetButtons[3].trigger('click')
    await nextTick()
    expect(wrapper.text()).toContain('Snapshot recorded every hour')
    expect(presetButtons[3].classes()).toContain('on')
  })

  it('disables the apply button while the interval is invalid', async () => {
    const wrapper = mountModal({ currentInterval: 3 })
    await nextTick()
    const applyBtn = wrapper.findAll('button').find((b) => b.text().includes('Apply'))
    expect(applyBtn.attributes('disabled')).toBeDefined()
  })
})

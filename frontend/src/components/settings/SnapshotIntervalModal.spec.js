// @vitest-environment jsdom
/**
 * SnapshotIntervalModal — unit tests
 *
 * Focus on the component's own logic: the `validationError` computed across the
 * 5..1440 range, the `formatIntervalDescription` human-readable branches, the
 * quick-preset buttons (set value + active visual state), and that an invalid
 * value disables the apply button.
 *
 * The component is built on the Headless-UI ".dlg" design system: <Dialog>
 * teleports its <DialogPanel> to document.body, which needs ResizeObserver
 * (absent in jsdom). Only app-local modules are mocked (dataRetentionApi,
 * reset in afterEach) — @headlessui/vue, @heroicons/vue and NumberInput are
 * real, exactly as in the enrollment/CreateTokenModal.spec.js reference.
 */
import { describe, it, expect, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// Headless-UI Dialog (the .dlg modal shell) needs ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

// App-local API module — safe to vi.mock (reset below).
vi.mock('../../services/dataRetentionApi', () => ({
  updateSnapshotConfig: vi.fn().mockResolvedValue({ ok: true }),
}))

import SnapshotIntervalModal from './SnapshotIntervalModal.vue'

function mountModal(props = {}) {
  // attachTo body so Headless-UI's Dialog can teleport its panel into a real
  // DOM node (the .dlg panel renders in document.body, not inside the wrapper).
  return mount(SnapshotIntervalModal, {
    props: { currentInterval: 30, ...props },
    attachTo: document.body,
  })
}

describe('SnapshotIntervalModal', () => {
  afterEach(() => {
    vi.restoreAllMocks()
    // Remove any teleported Headless-UI dialog nodes left in body between tests.
    document.body.innerHTML = ''
  })

  it('seeds the interval from the currentInterval prop and renders its description', async () => {
    mountModal({ currentInterval: 30 })
    await flushPromises()
    expect(document.body.textContent).toContain('Snapshot recorded every 30 minutes')
  })

  it('shows the "required" validation error when the interval is cleared to 0', async () => {
    mountModal({ currentInterval: 0 })
    await flushPromises()
    expect(document.body.textContent).toContain('Interval is required')
  })

  it('shows the minimum-interval error below 5 minutes', async () => {
    mountModal({ currentInterval: 3 })
    await flushPromises()
    expect(document.body.textContent).toContain('Minimum interval is 5 minutes')
  })

  it('shows the maximum-interval error above 1440 minutes', async () => {
    mountModal({ currentInterval: 2000 })
    await flushPromises()
    expect(document.body.textContent).toContain('Maximum interval is 1440 minutes')
  })

  it('formats a whole-hour interval without leftover minutes', async () => {
    mountModal({ currentInterval: 120 })
    await flushPromises()
    expect(document.body.textContent).toContain('Snapshot recorded every 2 hours')
  })

  it('formats the once-per-day boundary at 1440 minutes', async () => {
    mountModal({ currentInterval: 1440 })
    await flushPromises()
    expect(document.body.textContent).toContain('Snapshot recorded once per day')
  })

  it('applies a quick preset value when its button is clicked', async () => {
    mountModal({ currentInterval: 30 })
    await flushPromises()
    // Presets: 5,15,30,60,120,360 -> the "1 hour" button is index 3.
    const presetLabels = ['5 min', '15 min', '30 min', '1 hour', '2 hours', '6 hours']
    const presetButtons = presetLabels.map((label) =>
      [...document.body.querySelectorAll('button')].find((b) => b.textContent.trim() === label)
    )
    expect(presetButtons.every(Boolean)).toBe(true)

    const hourBtn = presetButtons[3]
    hourBtn.click()
    await flushPromises()

    expect(document.body.textContent).toContain('Snapshot recorded every hour')
    // The active preset is visually marked with the teal accent (no CSS class
    // is used here, the component drives the pill color via inline style).
    expect(hourBtn.getAttribute('style')).toContain('var(--teal)')
  })

  it('disables the apply button while the interval is invalid', async () => {
    mountModal({ currentInterval: 3 })
    await flushPromises()
    const applyBtn = [...document.body.querySelectorAll('button')].find((b) => b.textContent.includes('Apply'))
    expect(applyBtn).toBeTruthy()
    expect(applyBtn.hasAttribute('disabled')).toBe(true)
  })
})

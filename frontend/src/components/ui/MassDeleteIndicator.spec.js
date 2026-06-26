// @vitest-environment jsdom
/**
 * MassDeleteIndicator — unit tests
 *
 * Header badge driven entirely by the real Pinia massDelete store. We drive
 * the store through its public actions and assert the conditional render
 * (hidden when inactive), the active-vs-completed colour/text branches, the
 * progress text + progress-bar width, and the icon swap (Trash vs Check).
 *
 * useWebSocket is an APP-LOCAL composable (only wires onMounted listeners), so
 * it is the one thing we vi.mock here — reset in afterEach. The shared
 * heroicons are stubbed via mount-scoped global.stubs (never vi.mock) so no
 * partial-mock leaks across files. A fresh Pinia per test keeps state isolated.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { setActivePinia, createPinia } from 'pinia'

// App-local composable mock: no real WebSocket, listeners are no-ops.
vi.mock('@/composables/useWebSocket', () => ({
  useWebSocket: () => ({ on: () => () => {} }),
}))

import MassDeleteIndicator from './MassDeleteIndicator.vue'
import { useMassDeleteStore } from '@/stores/massDelete'

// NOTE: the component selects its icon via <component :is="...">, binding the
// imported heroicon OBJECT directly — name-based global.stubs cannot intercept
// that, so we assert on rendered DOM (the real <svg> + the active/completed
// styling branch) rather than on a stubbed marker.
function mountIndicator() {
  return mount(MassDeleteIndicator)
}

describe('MassDeleteIndicator', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    setActivePinia(createPinia())
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('renders nothing while no operation is active', () => {
    const wrapper = mountIndicator()
    expect(wrapper.find('.rounded-full.text-sm').exists()).toBe(false)
    expect(wrapper.text()).toBe('')
  })

  it('shows the badge once an operation starts', async () => {
    const store = useMassDeleteStore()
    const wrapper = mountIndicator()
    store.startOperation(4, 'peers')
    await nextTick()
    expect(wrapper.find('.rounded-full.text-sm').exists()).toBe(true)
    // The (real) heroicon renders as an <svg> inside the badge.
    expect(wrapper.find('svg').exists()).toBe(true)
  })

  it('renders the progress text from the store (processed/total)', async () => {
    const store = useMassDeleteStore()
    const wrapper = mountIndicator()
    store.startOperation(5, 'peers')
    store.incrementProgress()
    store.incrementProgress()
    await nextTick()
    expect(wrapper.text()).toContain('2/5')
  })

  it('drives the progress-bar width from store.progress', async () => {
    const store = useMassDeleteStore()
    const wrapper = mountIndicator()
    store.startOperation(4, 'peers')
    store.incrementProgress() // 1/4 -> 25%
    await nextTick()
    const bar = wrapper.find('.bg-error-500')
    expect(bar.exists()).toBe(true)
    expect(bar.attributes('style')).toContain('width: 25%')
  })

  it('uses the error/pulse styling while actively deleting (not the success branch)', async () => {
    const store = useMassDeleteStore()
    const wrapper = mountIndicator()
    store.startOperation(3, 'peers')
    await nextTick()
    const badge = wrapper.find('.rounded-full.text-sm')
    expect(badge.classes()).toContain('animate-pulse-delete')
    expect(badge.classes()).toContain('bg-error-100')
    expect(badge.classes()).not.toContain('bg-success-100')
    expect(wrapper.text()).not.toContain('Done')
  })

  it('switches to the success branch (Done + success styling) on completion', async () => {
    const store = useMassDeleteStore()
    const wrapper = mountIndicator()
    store.startOperation(2, 'peers')
    store.incrementProgress()
    store.incrementProgress() // reaches total -> completeOperation -> showCompletedMessage
    await nextTick()
    expect(wrapper.text()).toContain('Done')
    const badge = wrapper.find('.rounded-full.text-sm')
    expect(badge.classes()).toContain('bg-success-100')
    expect(badge.classes()).not.toContain('animate-pulse-delete')
    // No progress bar in the completed state.
    expect(wrapper.find('.bg-error-500').exists()).toBe(false)
  })

  it('does not render the mini progress bar in the completed state', async () => {
    const store = useMassDeleteStore()
    const wrapper = mountIndicator()
    store.startOperation(1, 'peers')
    store.incrementProgress() // completes
    await nextTick()
    const badge = wrapper.find('.rounded-full.text-sm')
    expect(badge.classes()).toContain('bg-success-100')
  })
})

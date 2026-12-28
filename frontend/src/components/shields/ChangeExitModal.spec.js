// @vitest-environment jsdom
/**
 * ChangeExitModal — unit tests
 *
 * Targets the component's pure decision logic, all reachable without driving
 * the headless dialog UI:
 *   - topExitPoints: the country-aware ranking algorithm (same-country first,
 *     latency-sorted, padded from other countries to <=6, current pinned)
 *   - normalizeCity: the German->English city map + passthrough
 *   - getInitials: hyphen-split vs. raw substring
 *   - getLatencyClass: the latency->class ladder (asserted by non-palette token)
 *   - loadExitPoints wiring on open via the mocked shieldApi
 *
 * App-local mocks only: `@/services/shieldApi` and `@/composables/useToast`.
 * Shared libs (@headlessui/vue, @heroicons/*) and the FlagIcon child are
 * stubbed via mount-scoped global.stubs.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const getExitPoints = vi.fn()
const changeExitPoint = vi.fn()
vi.mock('@/services/shieldApi', () => ({
  getExitPoints: (...a) => getExitPoints(...a),
  changeExitPoint: (...a) => changeExitPoint(...a),
}))

const addToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ addToast }),
}))

import ChangeExitModal from './ChangeExitModal.vue'

const stub = (name) => ({ name, template: '<div><slot /></div>' })

function mountModal(props = {}) {
  return mount(ChangeExitModal, {
    props: { open: false, connection: null, ...props },
    global: {
      stubs: {
        Dialog: stub('Dialog'),
        DialogPanel: stub('DialogPanel'),
        DialogTitle: stub('DialogTitle'),
        RadioGroup: stub('RadioGroup'),
        RadioGroupLabel: stub('RadioGroupLabel'),
        RadioGroupDescription: stub('RadioGroupDescription'),
        RadioGroupOption: stub('RadioGroupOption'),
        TransitionRoot: stub('TransitionRoot'),
        TransitionChild: stub('TransitionChild'),
        FlagIcon: stub('FlagIcon'),
        ArrowPathRoundedSquareIcon: stub('ArrowPathRoundedSquareIcon'),
        XMarkIcon: stub('XMarkIcon'),
        GlobeAltIcon: stub('GlobeAltIcon'),
        MapPinIcon: stub('MapPinIcon'),
        CheckCircleIcon: stub('CheckCircleIcon'),
        ExclamationTriangleIcon: stub('ExclamationTriangleIcon'),
      },
    },
  })
}

describe('ChangeExitModal', () => {
  beforeEach(() => {
    getExitPoints.mockResolvedValue({ exit_points: [] })
    changeExitPoint.mockResolvedValue({})
  })

  afterEach(() => {
    vi.restoreAllMocks()
    getExitPoints.mockReset()
    changeExitPoint.mockReset()
    addToast.mockReset()
  })

  it('does not fetch exit points while closed', async () => {
    mountModal({ open: false })
    await flushPromises()
    expect(getExitPoints).not.toHaveBeenCalled()
  })

  it('loads exit points (passing peer_id) when opened', async () => {
    const wrapper = mountModal({ open: false, connection: { peer_id: 'p7' } })
    await wrapper.setProps({ open: true })
    await flushPromises()
    expect(getExitPoints).toHaveBeenCalledWith('p7', undefined)
  })

  it('normalizeCity maps German names and passes unknown ones through', () => {
    const wrapper = mountModal()
    expect(wrapper.vm.normalizeCity('Wien')).toBe('Vienna')
    expect(wrapper.vm.normalizeCity('München')).toBe('Munich')
    expect(wrapper.vm.normalizeCity('Paris')).toBe('Paris')
    expect(wrapper.vm.normalizeCity('')).toBe('')
  })

  it('getInitials splits on hyphen, else takes the first two chars', () => {
    const wrapper = mountModal()
    expect(wrapper.vm.getInitials('exit-vienna')).toBe('EX')
    expect(wrapper.vm.getInitials('berlin')).toBe('BE')
    expect(wrapper.vm.getInitials('')).toBe('??')
  })

  it('getLatencyClass returns the success token for sub-50ms latency', () => {
    const wrapper = mountModal()
    // Use the same class string the component emits; assert the fast bucket
    // differs from the slow bucket rather than matching palette literals.
    const fast = wrapper.vm.getLatencyClass(20)
    const slow = wrapper.vm.getLatencyClass(500)
    expect(fast).toContain('success')
    expect(slow).toContain('error')
    expect(fast).not.toBe(slow)
  })

  it('topExitPoints prefers same-country exits sorted by latency', async () => {
    getExitPoints.mockResolvedValue({
      exit_points: [
        { id: 'a', country_code: 'AT', avg_latency_ms: 80 },
        { id: 'b', country_code: 'AT', avg_latency_ms: 20 },
        { id: 'c', country_code: 'DE', avg_latency_ms: 5 },
      ],
    })
    const wrapper = mountModal({
      open: false,
      connection: { peer_id: 'p1', exit_peer_id: 'a' }, // current is AT
    })
    await wrapper.setProps({ open: true })
    await flushPromises()
    const top = wrapper.vm.topExitPoints
    // Only the two AT exits, fewer than 6 -> padded with best other-country (DE 'c').
    // Current ('a') pinned first; then latency order.
    expect(top[0].id).toBe('a')
    expect(top.map((e) => e.id)).toContain('b')
    expect(top.map((e) => e.id)).toContain('c')
  })

  it('topExitPoints falls back to top-6 by latency when no current country', async () => {
    const eps = Array.from({ length: 8 }, (_, i) => ({
      id: `e${i}`,
      country_code: undefined,
      avg_latency_ms: (8 - i) * 10,
    }))
    getExitPoints.mockResolvedValue({ exit_points: eps })
    const wrapper = mountModal({ open: false, connection: { peer_id: 'p1' } })
    await wrapper.setProps({ open: true })
    await flushPromises()
    const top = wrapper.vm.topExitPoints
    expect(top).toHaveLength(6)
    // Sorted ascending by latency -> lowest first.
    expect(top[0].avg_latency_ms).toBeLessThan(top[5].avg_latency_ms)
  })

  it('clears selection and surfaces an error toast when loading fails', async () => {
    getExitPoints.mockRejectedValueOnce(new Error('boom'))
    const wrapper = mountModal({ open: false, connection: { peer_id: 'p1' } })
    await wrapper.setProps({ open: true })
    await flushPromises()
    expect(addToast).toHaveBeenCalledWith('Failed to load exit points', 'error')
    expect(wrapper.vm.availableExitPoints).toEqual([])
  })
})

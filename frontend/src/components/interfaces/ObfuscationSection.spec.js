// @vitest-environment jsdom
/**
 * ObfuscationSection — unit tests
 *
 * AmneziaWG DPI-bypass form section with two-way v-model. Real logic:
 *  - the Switch is disabled when the agent is not awg-capable.
 *  - jmaxLessThanJmin validation only flags when both are >0 and jmax<jmin.
 *  - previewText emits only non-zero/non-empty fields in backend order, and is
 *    empty when the toggle is off.
 *  - emit on change sends obfuscation_config only while enabled (null when off)
 *    and short-circuits identical payloads.
 *  - loadRecommended pulls from the app-local service and merges over defaults.
 *
 * Only the app-local interfacesApi service is mocked (reset in afterEach).
 * Headless Switch/Disclosure and the child icon/tooltip components are stubbed
 * via mount-scoped global.stubs — never a vi.mock of a shared lib.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const getRecommendedObfuscation = vi.fn()
vi.mock('@/services/interfacesApi', () => ({
  getRecommendedObfuscation: (...args) => getRecommendedObfuscation(...args),
}))

import ObfuscationSection from './ObfuscationSection.vue'

const passthrough = { template: '<div><slot /></div>' }
const switchStub = {
  name: 'Switch',
  props: ['modelValue', 'disabled'],
  emits: ['update:modelValue'],
  template: '<button class="switch-stub" :disabled="disabled" @click="$emit(\'update:modelValue\', !modelValue)"><slot /></button>',
}

function mountSection(props = {}) {
  return mount(ObfuscationSection, {
    props: { awgCapable: true, ...props },
    global: {
      stubs: {
        Switch: switchStub,
        Disclosure: passthrough,
        DisclosureButton: passthrough,
        DisclosurePanel: passthrough,
        AppTooltip: passthrough,
        AmneziaWGIcon: { template: '<i />' },
        SparklesIcon: { template: '<i />' },
        ChevronUpIcon: { template: '<i />' },
      },
    },
  })
}

beforeEach(() => {
  getRecommendedObfuscation.mockReset()
})

afterEach(() => {
  vi.clearAllMocks()
})

describe('ObfuscationSection', () => {
  it('disables the toggle when the agent is not awg-capable', () => {
    const wrapper = mountSection({ awgCapable: false })
    expect(wrapper.find('.switch-stub').attributes('disabled')).toBeDefined()
    expect(wrapper.text()).toContain('AmneziaWG kernel module not available')
  })

  it('hides the advanced panel until the toggle is enabled', async () => {
    const wrapper = mountSection({
      modelValue: { obfuscation_enabled: false, obfuscation_config: null },
    })
    expect(wrapper.text()).not.toContain('Obfuscation Parameters')
    await wrapper.find('.switch-stub').trigger('click')
    expect(wrapper.text()).toContain('Obfuscation Parameters')
  })

  it('flags jmax<jmin only when both are positive', async () => {
    const wrapper = mountSection({
      modelValue: {
        obfuscation_enabled: true,
        obfuscation_config: { jmin: 80, jmax: 40 },
      },
    })
    expect(wrapper.vm.jmaxLessThanJmin).toBe(true)
    expect(wrapper.text()).toContain('Jmax must be ≥ Jmin')

    wrapper.vm.cfg.jmin = 0
    await flushPromises()
    expect(wrapper.vm.jmaxLessThanJmin).toBe(false)
  })

  it('builds previewText from non-zero fields in backend order', () => {
    const wrapper = mountSection({
      modelValue: {
        obfuscation_enabled: true,
        obfuscation_config: { jc: 7, jmin: 16, jmax: 80, s1: 0, h1: 5, i1: 'deadbeef', i3: '' },
      },
    })
    expect(wrapper.vm.previewText).toBe('Jc = 7\nJmin = 16\nJmax = 80\nH1 = 5\nI1 = deadbeef')
  })

  it('returns an empty previewText while disabled', () => {
    const wrapper = mountSection({
      modelValue: { obfuscation_enabled: false, obfuscation_config: { jc: 7 } },
    })
    expect(wrapper.vm.previewText).toBe('')
  })

  it('emits config only while enabled and null when toggled off', async () => {
    const wrapper = mountSection({
      modelValue: { obfuscation_enabled: false, obfuscation_config: null },
    })
    // Toggle on -> latest emit carries enabled:true with a config object.
    await wrapper.find('.switch-stub').trigger('click')
    await flushPromises()
    const onEmits = wrapper.emitted('update:modelValue')
    const lastOn = onEmits[onEmits.length - 1][0]
    expect(lastOn.obfuscation_enabled).toBe(true)
    expect(lastOn.obfuscation_config).not.toBeNull()

    // Toggle off -> config becomes null.
    await wrapper.find('.switch-stub').trigger('click')
    await flushPromises()
    const all = wrapper.emitted('update:modelValue')
    const last = all[all.length - 1][0]
    expect(last.obfuscation_enabled).toBe(false)
    expect(last.obfuscation_config).toBeNull()
  })

  it('merges recommended values over defaults via the service', async () => {
    getRecommendedObfuscation.mockResolvedValue({
      obfuscation_config: { jc: 7, jmin: 16, jmax: 80 },
    })
    const wrapper = mountSection({
      modelValue: { obfuscation_enabled: true, obfuscation_config: { jc: 1, s1: 9 } },
    })
    await wrapper.vm.loadRecommended('default')
    await flushPromises()

    expect(getRecommendedObfuscation).toHaveBeenCalledWith('default')
    expect(wrapper.vm.cfg.jc).toBe(7)
    expect(wrapper.vm.cfg.jmax).toBe(80)
    // Field not present in the response is reset to the zeroed default.
    expect(wrapper.vm.cfg.s1).toBe(0)
    expect(wrapper.vm.loadingRecommended).toBe(false)
  })

  it('keeps existing config when the service call rejects', async () => {
    getRecommendedObfuscation.mockRejectedValue(new Error('offline'))
    const wrapper = mountSection({
      modelValue: { obfuscation_enabled: true, obfuscation_config: { jc: 3 } },
    })
    await wrapper.vm.loadRecommended('aggressive')
    await flushPromises()

    expect(wrapper.vm.cfg.jc).toBe(3)
    expect(wrapper.vm.loadingRecommended).toBe(false)
  })
})

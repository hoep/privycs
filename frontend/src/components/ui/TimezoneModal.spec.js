// @vitest-environment jsdom
/**
 * TimezoneModal — unit tests
 *
 * A region/timezone picker dialog. Logic under test (all in the script):
 *   - geographicAreaOptions: maps the geographic-area list to {value,label}
 *     with underscores replaced by spaces (formatAreaName)
 *   - timezoneSelectOptions / availableTimezones: the list for the chosen area,
 *     empty when no area / unknown area is selected
 *   - currentTimeInTimezone: Intl-formatted time, '' when none, 'Invalid
 *     timezone' on a bad tz
 *   - onAreaChange clears the selected timezone
 *   - the currentTimezone prop / isOpen watcher auto-selects the matching area
 *   - confirmSelection emits select+close only when a tz is set; closeModal emits close
 *
 * No app-local module is mocked. Headless Dialog/Transition and the ThemedSelect
 * child are pass-through stubs via mount-scoped global.stubs so they cannot leak.
 */
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import TimezoneModal from './TimezoneModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (name) => ({
  name,
  render() {
    return h('div', this.$slots.default ? this.$slots.default({}) : [])
  },
})

const ThemedSelectStub = {
  name: 'ThemedSelect',
  props: ['modelValue', 'options', 'placeholder'],
  emits: ['update:modelValue', 'change'],
  render() {
    return h('div', { class: 'themed-select-stub' })
  },
}

function mountModal(props = {}) {
  return mount(TimezoneModal, {
    props: { isOpen: true, ...props },
    global: {
      stubs: {
        TransitionRoot: passthrough('TransitionRoot'),
        TransitionChild: passthrough('TransitionChild'),
        Dialog: passthrough('Dialog'),
        DialogPanel: passthrough('DialogPanel'),
        DialogTitle: passthrough('DialogTitle'),
        GlobeAltIcon: { name: 'GlobeAltIcon', render: () => h('span') },
        ThemedSelect: ThemedSelectStub,
      },
    },
  })
}

describe('TimezoneModal', () => {
  it('geographicAreaOptions formats underscores to spaces', () => {
    const wrapper = mountModal({ currentTimezone: 'UTC' })
    const opts = wrapper.vm.geographicAreaOptions
    // Every area maps to {value,label}; no label should contain an underscore
    expect(opts.find(o => o.value === 'Europe')).toEqual({ value: 'Europe', label: 'Europe' })
    expect(opts.every(o => !o.label.includes('_'))).toBe(true)
    expect(opts.map(o => o.value)).toContain('America')
  })

  it('timezoneSelectOptions is empty for no/unknown area, populated for a known one', async () => {
    const wrapper = mountModal({ currentTimezone: 'UTC' })
    wrapper.vm.selectedArea = ''
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.timezoneSelectOptions).toEqual([])

    wrapper.vm.selectedArea = 'Europe'
    await wrapper.vm.$nextTick()
    const labels = wrapper.vm.timezoneSelectOptions.map(o => o.value)
    expect(labels).toContain('Europe/London')
    expect(wrapper.vm.availableTimezones.length).toBe(wrapper.vm.timezoneSelectOptions.length)
  })

  it('auto-selects the matching area from the currentTimezone prop (immediate watch)', () => {
    const wrapper = mountModal({ currentTimezone: 'Asia/Tokyo' })
    expect(wrapper.vm.selectedTimezone).toBe('Asia/Tokyo')
    expect(wrapper.vm.selectedArea).toBe('Asia')
  })

  it('currentTimeInTimezone is empty without a tz and Invalid for a bad tz', async () => {
    const wrapper = mountModal({ currentTimezone: 'UTC' })
    wrapper.vm.selectedTimezone = ''
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.currentTimeInTimezone).toBe('')

    wrapper.vm.selectedTimezone = 'Not/AZone'
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.currentTimeInTimezone).toBe('Invalid timezone')

    wrapper.vm.selectedTimezone = 'UTC'
    await wrapper.vm.$nextTick()
    // HH:MM:SS 24h format
    expect(wrapper.vm.currentTimeInTimezone).toMatch(/^\d{2}:\d{2}:\d{2}$/)
  })

  it('onAreaChange clears the selected timezone', async () => {
    const wrapper = mountModal({ currentTimezone: 'Europe/London' })
    expect(wrapper.vm.selectedTimezone).toBe('Europe/London')
    wrapper.vm.onAreaChange()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.selectedTimezone).toBe('')
  })

  it('confirmSelection emits select + close only when a timezone is chosen', async () => {
    const wrapper = mountModal({ currentTimezone: 'Europe/Berlin' })
    wrapper.vm.confirmSelection()
    expect(wrapper.emitted('select')[0]).toEqual(['Europe/Berlin'])
    expect(wrapper.emitted('close')).toBeTruthy()

    const empty = mountModal({ currentTimezone: 'UTC' })
    empty.vm.selectedTimezone = ''
    await empty.vm.$nextTick()
    empty.vm.confirmSelection()
    expect(empty.emitted('select')).toBeUndefined()
  })

  it('closeModal emits close', () => {
    const wrapper = mountModal({ currentTimezone: 'UTC' })
    wrapper.vm.closeModal()
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('reacts to the isOpen watcher by resetting to currentTimezone', async () => {
    const wrapper = mountModal({ isOpen: false, currentTimezone: 'America/New_York' })
    await wrapper.setProps({ isOpen: true })
    expect(wrapper.vm.selectedTimezone).toBe('America/New_York')
    expect(wrapper.vm.selectedArea).toBe('America')
  })
})

// @vitest-environment jsdom
/**
 * GeolocationTooltip — unit tests
 *
 * A floating geo-info card with an optional Leaflet mini-map. We exercise only
 * the pure, synchronous logic — the map is never initialised because we mount
 * with isVisible:false (the watcher that calls initMap only fires on
 * visible+geoData). Real logic under test:
 *  - the card renders only when isVisible && geoData.
 *  - hasCoordinates gates the map column and widens the card.
 *  - getTextClass picks text-xs vs text-sm by length threshold (exposed via the
 *    *Class computeds).
 *  - tooltipPosition centers under the target rect and clamps to the viewport.
 *  - the card content reflects country / city / coordinates from geoData.
 *
 * FlagIcon is stubbed via mount-scoped global.stubs (its own asset/computeds
 * are out of scope). No shared lib is mocked.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import GeolocationTooltip from './GeolocationTooltip.vue'

const flagStub = { name: 'FlagIcon', props: ['countryCode', 'size'], template: '<i class="flag" />' }

const baseGeo = {
  ip: '203.0.113.7',
  country: 'Testland',
  country_code: 'TL',
  city: 'Test City',
  region: 'Test Region',
  organization: 'Test ISP',
  latitude: 12.34567,
  longitude: 76.54321,
}

function mountTip(props = {}) {
  return mount(GeolocationTooltip, {
    props: { isVisible: false, geoData: null, targetElement: null, ...props },
    global: { stubs: { FlagIcon: flagStub } },
  })
}

describe('GeolocationTooltip', () => {
  it('renders nothing while not visible', () => {
    const wrapper = mountTip({ isVisible: false, geoData: baseGeo })
    expect(wrapper.find('.card').exists()).toBe(false)
  })

  it('renders nothing when visible but geoData is null', () => {
    const wrapper = mountTip({ isVisible: true, geoData: null })
    expect(wrapper.find('.card').exists()).toBe(false)
  })

  it('reports hasCoordinates only when both lat and lon are present', () => {
    const withCoords = mountTip({ geoData: baseGeo })
    expect(withCoords.vm.hasCoordinates).toBe(true)

    const noCoords = mountTip({ geoData: { ...baseGeo, latitude: null, longitude: null } })
    expect(noCoords.vm.hasCoordinates).toBe(false)
  })

  it('renders the country and city when visible with geoData', () => {
    const wrapper = mountTip({ isVisible: true, geoData: { ...baseGeo, latitude: null, longitude: null } })
    expect(wrapper.find('.card').exists()).toBe(true)
    expect(wrapper.text()).toContain('Testland')
    expect(wrapper.text()).toContain('Test City')
  })

  it('shows "Unknown" for a missing city', () => {
    const wrapper = mountTip({
      isVisible: true,
      geoData: { ...baseGeo, city: '', latitude: null, longitude: null },
    })
    expect(wrapper.text()).toContain('Unknown')
  })

  it('picks text-xs for long fields and text-sm for short ones', () => {
    const wrapper = mountTip({
      geoData: {
        ...baseGeo,
        ip: '1.2.3.4',
        organization: 'A very long organization name exceeding the threshold limit',
      },
    })
    // ip is short (<20) -> text-sm; organization is long (>35) -> text-xs.
    expect(wrapper.vm.ipClass).toBe('text-sm')
    expect(wrapper.vm.organizationClass).toBe('text-xs')
    // coordinates class is always text-sm.
    expect(wrapper.vm.coordinatesClass).toBe('text-sm')
  })

  it('centers the tooltip under the target rect when one is supplied', () => {
    const target = {
      getBoundingClientRect: () => ({ left: 600, right: 700, width: 100, top: 200, bottom: 230 }),
    }
    const wrapper = mountTip({ geoData: baseGeo, targetElement: target })
    const pos = wrapper.vm.tooltipPosition
    // hasCoordinates -> tooltipWidth 480; left = 600 + 50 - 240 = 410.
    expect(pos.left).toBe('410px')
    expect(pos.top).toBe('240px')
  })

  it('falls back to a centered fixed position when there is no target element', () => {
    const wrapper = mountTip({ geoData: baseGeo, targetElement: null })
    expect(wrapper.vm.tooltipPosition).toEqual({
      top: '50%',
      left: '50%',
      transform: 'translate(-50%, -50%)',
    })
  })
})

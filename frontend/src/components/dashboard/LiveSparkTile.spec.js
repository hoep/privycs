// @vitest-environment jsdom
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import LiveSparkTile from './LiveSparkTile.vue'

describe('LiveSparkTile', () => {
  it('renders label, value, unit and sub line', () => {
    const w = mount(LiveSparkTile, { props: { label: 'Clients → exits', value: '3.79', unit: 'Mbit/s', sub: 'peak 29.7', points: [1, 2] } })
    expect(w.text()).toContain('Clients → exits')
    expect(w.find('.lst-v').text()).toContain('3.79')
    expect(w.find('.lst-u').text()).toBe('Mbit/s')
    expect(w.find('.lst-sub').text()).toBe('peak 29.7')
  })

  it('draws a sparkline ending at the last point', () => {
    const w = mount(LiveSparkTile, { props: { label: 'x', value: 1, points: [0, 5, 10] } })
    const d = w.find('.lst-l').attributes('d')
    expect(d.startsWith('M2.0,27.0')).toBe(true) // zero at the bottom
    expect(d.endsWith('L118.0,4.0')).toBe(true) // max at the top right
    expect(w.find('circle').attributes('cx')).toBe('118')
  })

  it('shows a collecting hint until two points exist', () => {
    const w = mount(LiveSparkTile, { props: { label: 'x', value: 0, points: [3] } })
    expect(w.find('svg').exists()).toBe(false)
    expect(w.text()).toContain('collecting')
  })

  it('applies the colour class', () => {
    const w = mount(LiveSparkTile, { props: { label: 'x', value: 2, color: 'danger', points: [1, 2] } })
    expect(w.find('.lst-v').classes()).toContain('c-danger')
    expect(w.find('.lst-l').classes()).toContain('s-danger')
  })
})

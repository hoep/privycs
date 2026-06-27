// @vitest-environment jsdom
/**
 * SuricataAlertCard — unit tests
 *
 * Logic worth covering:
 *   - severityInfo: maps severity -> { label, cls, icon }; unknown -> 'medium'.
 *   - isIpBanned: two matching strategies
 *       1) crowdsec_decision_id -> match by decision id, honour is_active
 *       2) fallback by src_ip against value/ip_address with is_active===true
 *   - formatTime: 'Just now' / 'Nm ago' / 'Nh ago' / locale string buckets.
 *   - emits 'click' (row), 'ban' and 'details' (action buttons, .stop).
 *   - tooltip callbacks invoke onTooltipShow/onTooltipHide when provided.
 *
 * Child components (ThreatCategoryBadge, FlagIcon, AppTooltip) and heroicons
 * are stubbed via mount-scoped global.stubs so nothing leaks. The real
 * suricataApi.formatCategory is used (app code, separately tested).
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import SuricataAlertCard from './SuricataAlertCard.vue'

const childStubs = {
  ThreatCategoryBadge: { name: 'ThreatCategoryBadge', template: '<span class="tcb" />' },
  FlagIcon: { name: 'FlagIcon', template: '<i class="flag" />' },
  AppTooltip: { name: 'AppTooltip', template: '<span><slot /></span>' },
}

const baseAlert = {
  signature: 'ET SCAN suspicious',
  src_ip: '203.0.113.7',
  src_port: 4444,
  dest_ip: '198.51.100.2',
  dest_port: 22,
  proto: 'TCP',
  signature_id: 2001,
  severity: 'high',
  timestamp: new Date().toISOString(),
}

function mountCard(props = {}) {
  return mount(SuricataAlertCard, {
    props: { alert: baseAlert, ...props },
    global: { stubs: childStubs },
  })
}

afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

describe('SuricataAlertCard', () => {
  it('renders the signature, ips/ports and SID', () => {
    const wrapper = mountCard()
    expect(wrapper.text()).toContain('ET SCAN suspicious')
    expect(wrapper.text()).toContain('203.0.113.7')
    expect(wrapper.text()).toContain(':4444')
    expect(wrapper.text()).toContain('SID: 2001')
  })

  it('shows the severity label and unknown severity falls back to Medium', () => {
    expect(mountCard({ alert: { ...baseAlert, severity: 'critical' } }).text()).toContain('Critical')
    expect(mountCard({ alert: { ...baseAlert, severity: 'bogus' } }).text()).toContain('Medium')
  })

  it('emits click with the alert when the row is clicked', async () => {
    const wrapper = mountCard()
    await wrapper.get('.alert-row').trigger('click')
    expect(wrapper.emitted('click')[0][0]).toEqual(baseAlert)
  })

  it('emits ban and details from the action buttons', async () => {
    const wrapper = mountCard()
    const buttons = wrapper.findAll('.alert-act button')
    await buttons[0].trigger('click')
    await buttons[1].trigger('click')
    expect(wrapper.emitted('ban')).toBeTruthy()
    expect(wrapper.emitted('details')).toBeTruthy()
    // action clicks are .stop -> the row click must NOT also fire
    expect(wrapper.emitted('click')).toBeFalsy()
  })

  it('marks the source IP banned via the crowdsec decision id strategy', () => {
    const alert = { ...baseAlert, crowdsec_decision_id: 99 }
    const banned = mountCard({ alert, bannedIps: [{ id: 99, is_active: true }] })
    expect(banned.text()).toContain('Banned')

    const inactive = mountCard({ alert, bannedIps: [{ id: 99, is_active: false }] })
    expect(inactive.text()).not.toContain('Banned')
  })

  it('marks the source IP banned via the ip fallback (value or ip_address)', () => {
    const byValue = mountCard({ bannedIps: [{ value: '203.0.113.7', is_active: true }] })
    expect(byValue.text()).toContain('Banned')

    const byIpAddress = mountCard({ bannedIps: [{ ip_address: '203.0.113.7', is_active: true }] })
    expect(byIpAddress.text()).toContain('Banned')

    const notActive = mountCard({ bannedIps: [{ value: '203.0.113.7', is_active: false }] })
    expect(notActive.text()).not.toContain('Banned')
  })

  it('renders relative time buckets for the timestamp', () => {
    const now = new Date('2026-06-27T12:00:00Z')
    vi.useFakeTimers()
    vi.setSystemTime(now)

    const justNow = mountCard({ alert: { ...baseAlert, timestamp: new Date(now.getTime() - 30 * 1000).toISOString() } })
    expect(justNow.text()).toContain('Just now')

    const minutes = mountCard({ alert: { ...baseAlert, timestamp: new Date(now.getTime() - 5 * 60 * 1000).toISOString() } })
    expect(minutes.text()).toContain('5m ago')

    const hours = mountCard({ alert: { ...baseAlert, timestamp: new Date(now.getTime() - 3 * 60 * 60 * 1000).toISOString() } })
    expect(hours.text()).toContain('3h ago')
  })

  it('invokes the tooltip callbacks on mouseenter/leave of the source ip', async () => {
    const onTooltipShow = vi.fn()
    const onTooltipHide = vi.fn()
    const wrapper = mountCard({ onTooltipShow, onTooltipHide })
    const ip = wrapper.get('.ipgeo')
    await ip.trigger('mouseenter')
    await ip.trigger('mouseleave')
    expect(onTooltipShow).toHaveBeenCalledWith(expect.anything(), '203.0.113.7')
    expect(onTooltipHide).toHaveBeenCalled()
  })
})

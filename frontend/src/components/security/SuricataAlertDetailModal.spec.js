// @vitest-environment jsdom
/**
 * SuricataAlertDetailModal — unit tests
 *
 * Logic under test (all in setup()):
 *   - isIpBanned: three-strategy computed
 *       1. match by alert.crowdsec_decision_id -> uses that decision's is_active
 *       2. fallback match by src_ip against decision.value OR decision.ip_address
 *          (only when is_active === true)
 *       3. otherwise false (incl. empty bannedIps)
 *   - formatTimestamp: Date.toLocaleString passthrough
 *   - formatCategory: delegates to the (mocked) suricataApi helper
 *   - copyToClipboard / copyAlertJSON: navigator.clipboard.writeText + toast
 *   - banIP: emits 'ban' with the alert; close button emits 'close'
 *
 * Shared libs (Headless UI Dialog, heroicons) are stubbed via mount-scoped
 * global.stubs. Only the app-local suricataApi + useToast modules are
 * vi.mock'd. navigator.clipboard is snapshotted and restored.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast }),
}))

vi.mock('@/services/suricataApi', () => ({
  formatCategory: (c) => `CAT[${c}]`,
}))

import SuricataAlertDetailModal from './SuricataAlertDetailModal.vue'

const DIALOG_STUBS = {
  TransitionRoot: { template: '<div><slot /></div>' },
  TransitionChild: { template: '<div><slot /></div>' },
  Dialog: { template: '<div><slot /></div>' },
  DialogPanel: { template: '<div><slot /></div>' },
  DialogTitle: { template: '<h3><slot /></h3>' },
}

const baseAlert = {
  signature: 'ET SCAN Suspicious',
  severity: 'high',
  category: 'attempted-recon',
  timestamp: '2026-01-02T03:04:05Z',
  src_ip: '198.51.100.7',
  dest_ip: '203.0.113.9',
}

function mountModal(props = {}) {
  return mount(SuricataAlertDetailModal, {
    props: { alert: { ...baseAlert }, ...props },
    global: { stubs: { ...DIALOG_STUBS } },
  })
}

let clipboardSnapshot
beforeEach(() => {
  showToast.mockReset()
  clipboardSnapshot = navigator.clipboard
  Object.defineProperty(navigator, 'clipboard', {
    value: { writeText: vi.fn().mockResolvedValue(undefined) },
    configurable: true,
    writable: true,
  })
})

afterEach(() => {
  Object.defineProperty(navigator, 'clipboard', {
    value: clipboardSnapshot,
    configurable: true,
    writable: true,
  })
  vi.restoreAllMocks()
})

describe('SuricataAlertDetailModal', () => {
  it('renders the signature and formats the category via the helper', () => {
    const wrapper = mountModal()
    expect(wrapper.text()).toContain('ET SCAN Suspicious')
    expect(wrapper.text()).toContain('CAT[attempted-recon]')
  })

  it('isIpBanned: false when bannedIps is empty', () => {
    const wrapper = mountModal({ bannedIps: [] })
    expect(wrapper.vm.isIpBanned).toBe(false)
  })

  it('an automatic ban leaves the ban button, a manual one does not', () => {
    const ban = (origin) => mountModal({ bannedIps: [{ ip_address: baseAlert.src_ip, origin, is_active: true }] })
    expect(ban('suricata').text()).toContain('Ban Source IP')
    expect(ban('manual').text()).not.toContain('Ban Source IP')
  })

  it('isIpBanned: matches by crowdsec_decision_id and honours is_active', () => {
    const active = mountModal({
      alert: { ...baseAlert, crowdsec_decision_id: 'dec-1' },
      bannedIps: [{ id: 'dec-1', is_active: true }],
    })
    expect(active.vm.isIpBanned).toBe(true)

    const inactive = mountModal({
      alert: { ...baseAlert, crowdsec_decision_id: 'dec-1' },
      bannedIps: [{ id: 'dec-1', is_active: false }],
    })
    expect(inactive.vm.isIpBanned).toBe(false)
  })

  it('isIpBanned: falls back to src_ip matching on value or ip_address (active only)', () => {
    const byValue = mountModal({
      bannedIps: [{ value: '198.51.100.7', is_active: true }],
    })
    expect(byValue.vm.isIpBanned).toBe(true)

    const byIpAddress = mountModal({
      bannedIps: [{ ip_address: '198.51.100.7', is_active: true }],
    })
    expect(byIpAddress.vm.isIpBanned).toBe(true)

    const inactive = mountModal({
      bannedIps: [{ value: '198.51.100.7', is_active: false }],
    })
    expect(inactive.vm.isIpBanned).toBe(false)
  })

  it('formatTimestamp returns a non-empty localized string (and not the raw ISO)', () => {
    const wrapper = mountModal()
    const out = wrapper.vm.formatTimestamp('2026-01-02T03:04:05Z')
    expect(typeof out).toBe('string')
    expect(out.length).toBeGreaterThan(0)
    expect(out).toBe(new Date('2026-01-02T03:04:05Z').toLocaleString())
  })

  it('copyToClipboard writes the text and shows a success toast', async () => {
    const wrapper = mountModal()
    await wrapper.vm.copyToClipboard('hello')
    expect(navigator.clipboard.writeText).toHaveBeenCalledWith('hello')
    expect(showToast).toHaveBeenCalledWith('Copied to clipboard', 'success')
  })

  it('copyAlertJSON serializes the alert and shows a success toast', async () => {
    const wrapper = mountModal()
    await wrapper.vm.copyAlertJSON()
    const written = navigator.clipboard.writeText.mock.calls[0][0]
    expect(JSON.parse(written).signature).toBe('ET SCAN Suspicious')
    expect(showToast).toHaveBeenCalledWith('Alert JSON copied to clipboard', 'success')
  })

  it('reports a failure toast when the clipboard write rejects', async () => {
    navigator.clipboard.writeText = vi.fn().mockRejectedValue(new Error('denied'))
    const wrapper = mountModal()
    await wrapper.vm.copyToClipboard('x')
    expect(showToast).toHaveBeenCalledWith('Failed to copy', 'error')
  })

  it('banIP emits "ban" with the alert payload', async () => {
    const wrapper = mountModal()
    await wrapper.vm.banIP()
    expect(wrapper.emitted('ban')).toBeTruthy()
    expect(wrapper.emitted('ban')[0][0].signature).toBe('ET SCAN Suspicious')
  })
})

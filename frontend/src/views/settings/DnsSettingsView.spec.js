// @vitest-environment jsdom
/**
 * DnsSettingsView — unit tests
 *
 * Logic under test (read from source, src/views/settings/DnsSettingsView.vue):
 *   - onMounted loadSettings() + loadWebCAStatus() hydrate config and webCAStatus
 *   - isValidIPv4 / isValidIPv6 / isValidIP gate the IP inputs
 *   - detectRecordType returns AAAA for v6, A otherwise; onIpInput sets record.type
 *   - getBindModeLabel resolves a bind mode value to its human label
 *   - addSuffix lower-cases + dedupes; removeSuffix keeps at least one; moveSuffix reorders
 *   - adjustPort clamps to 1..65535
 *   - addRecord/removeRecord/moveRecord manage the internal DNS record list
 *   - saveSettings refuses to PUT when a record holds an invalid IP
 *   - formatDate renders a friendly date (and N/A for empty)
 *
 * Only the app-local @/config/api module is mocked (never a shared lib). A REAL memory
 * vue-router is installed. Headless Menu/Listbox children are shallow-stubbed.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import DnsSettingsView from './DnsSettingsView.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [{ path: '/', name: 'home', component: { template: '<div />' } }]
})

const stubs = {
  Menu: true, MenuButton: true, MenuItem: true, MenuItems: true,
  Listbox: true, ListboxButton: true, ListboxOption: true, ListboxOptions: true,
  AppTooltip: true, AppSwitch: true
}

// loadSettings() hits /settings/dns; loadWebCAStatus() hits /settings/dns/web-ca/status.
function setupApi(settings = {}) {
  apiRequest.mockImplementation((url) => {
    if (url === '/api/v1/settings/dns') {
      return Promise.resolve({ settings: { domain_suffix: 'privycs.internal', ...settings } })
    }
    if (url.endsWith('/web-ca/status')) {
      return Promise.resolve({ success: true, ca_exists: true, ca: { subject: 'Privycs Web CA' } })
    }
    return Promise.resolve({})
  })
}

async function mountView() {
  const wrapper = mount(DnsSettingsView, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

describe('DnsSettingsView.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    setupApi()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('loads DNS settings and Web CA status on mount', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/dns')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/settings/dns/web-ca/status')
    expect(wrapper.vm.config.domain_suffix).toBe('privycs.internal')
    expect(wrapper.vm.webCAStatus).toEqual({ subject: 'Privycs Web CA' })
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('validates IPv4, IPv6 and the combined isValidIP', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.isValidIPv4('10.0.0.1')).toBe(true)
    expect(wrapper.vm.isValidIPv4('999.1.1.1')).toBe(false)
    expect(wrapper.vm.isValidIPv4('::1')).toBe(false)
    expect(wrapper.vm.isValidIPv6('::1')).toBe(true)
    expect(wrapper.vm.isValidIPv6('fe80::1')).toBe(true)
    expect(wrapper.vm.isValidIP('10.0.0.1')).toBe(true)
    expect(wrapper.vm.isValidIP('fe80::1')).toBe(true)
    expect(wrapper.vm.isValidIP('not-an-ip')).toBe(false)
  })

  it('detectRecordType + onIpInput pick A vs AAAA', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.detectRecordType('10.0.0.1')).toBe('A')
    expect(wrapper.vm.detectRecordType('fe80::1')).toBe('AAAA')
    const record = { hostname: 'x', ip: 'fe80::5', type: 'A', domain: 'd' }
    wrapper.vm.onIpInput(record)
    expect(record.type).toBe('AAAA')
  })

  it('getBindModeLabel resolves a known value and falls back to raw', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.getBindModeLabel('internal')).toBe('Internal IPs Only')
    expect(wrapper.vm.getBindModeLabel('all')).toBe('All Interfaces')
    expect(wrapper.vm.getBindModeLabel('mystery')).toBe('mystery')
  })

  it('addSuffix lower-cases + dedupes; removeSuffix keeps at least one; moveSuffix reorders', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.domain_suffixes = ['privycs.internal']
    wrapper.vm.newSuffix = 'CORP.LAN'
    wrapper.vm.addSuffix()
    expect(wrapper.vm.config.domain_suffixes).toEqual(['privycs.internal', 'corp.lan'])
    // duplicate is ignored
    wrapper.vm.newSuffix = 'corp.lan'
    wrapper.vm.addSuffix()
    expect(wrapper.vm.config.domain_suffixes).toHaveLength(2)
    // reorder
    wrapper.vm.moveSuffix(1, -1)
    expect(wrapper.vm.config.domain_suffixes).toEqual(['corp.lan', 'privycs.internal'])
    // remove down to one
    wrapper.vm.removeSuffix(0)
    expect(wrapper.vm.config.domain_suffixes).toEqual(['privycs.internal'])
    wrapper.vm.removeSuffix(0) // refuses to drop the last
    expect(wrapper.vm.config.domain_suffixes).toEqual(['privycs.internal'])
  })

  it('adjustPort clamps within 1..65535 and addRecord/moveRecord/removeRecord work', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.coredns_port = 53
    wrapper.vm.adjustPort(1)
    expect(wrapper.vm.config.coredns_port).toBe(54)
    wrapper.vm.config.coredns_port = 1
    wrapper.vm.adjustPort(-1) // would underflow -> ignored
    expect(wrapper.vm.config.coredns_port).toBe(1)

    wrapper.vm.config.internal_dns_records = []
    wrapper.vm.addRecord()
    wrapper.vm.addRecord()
    wrapper.vm.config.internal_dns_records[0].hostname = 'first'
    wrapper.vm.config.internal_dns_records[1].hostname = 'second'
    wrapper.vm.moveRecord(0, 1)
    expect(wrapper.vm.config.internal_dns_records[0].hostname).toBe('second')
    wrapper.vm.removeRecord(0)
    expect(wrapper.vm.config.internal_dns_records).toHaveLength(1)
  })

  it('saveSettings refuses to PUT when a record has an invalid IP', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.internal_dns_records = [{ hostname: 'bad', ip: '999.999.0.0', type: 'A', domain: 'd' }]
    apiRequest.mockClear()
    await wrapper.vm.saveSettings()
    await flushPromises()
    // no PUT issued
    expect(apiRequest).not.toHaveBeenCalledWith('/api/v1/settings/dns', expect.objectContaining({ method: 'PUT' }))
    expect(wrapper.vm.isSaving).toBe(false)
  })

  it('saveSettings PUTs filtered forwarders when records are valid', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.internal_dns_records = [{ hostname: 'ok', ip: '10.0.0.5', type: 'A', domain: 'd' }]
    wrapper.vm.config.upstream_forward_servers = ['1.1.1.1', '']
    apiRequest.mockClear()
    apiRequest.mockResolvedValue({ success: true })
    await wrapper.vm.saveSettings()
    await flushPromises()
    const putCall = apiRequest.mock.calls.find(c => c[0] === '/api/v1/settings/dns' && c[1]?.method === 'PUT')
    expect(putCall).toBeTruthy()
    const body = JSON.parse(putCall[1].body)
    expect(body.upstream_forward_servers).toEqual(['1.1.1.1'])
  })

  it('saveSettings shows the server validation error from a rejected PUT', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.internal_dns_records = []
    apiRequest.mockClear()
    apiRequest.mockRejectedValueOnce(new Error('domain suffix "a/b" is not a valid DNS name'))
    await wrapper.vm.saveSettings()
    await flushPromises()
    expect(wrapper.vm.message).toBe('domain suffix "a/b" is not a valid DNS name')
    expect(wrapper.vm.messageType).toBe('error')
  })

  it('saveSettings reports a save that was not applied to the sites', async () => {
    const wrapper = await mountView()
    wrapper.vm.config.internal_dns_records = []
    apiRequest.mockClear()
    apiRequest.mockResolvedValueOnce({ success: true, applied: false, message: 'saved, but not applied' })
    await wrapper.vm.saveSettings()
    await flushPromises()
    expect(wrapper.vm.message).toBe('saved, but not applied')
    expect(wrapper.vm.messageType).toBe('error')
  })

  it('formatDate renders a friendly date and N/A for empty', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatDate('')).toBe('N/A')
    expect(wrapper.vm.formatDate('2026-03-15T00:00:00.000Z')).toMatch(/2026/)
  })
})

// @vitest-environment jsdom
/**
 * DnsConfig — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted fans out: loadConfig GETs /sites/:id/dns and merges response.config
 *   - getSyncStatusLabel maps each status; formatInterval/formatRelativeTime format
 *   - selectedBlocklistSources get/set is backed by the comma-separated string;
 *     toggleBlocklistSource adds/removes a key
 *   - saveBlocklist warns (no API) when enabled with no sources selected
 *   - validateSourceForm rejects empty + malformed URLs, accepts valid ones
 *   - selectedBindModeDescription resolves from the bind_mode option table
 *   - sourceLabel falls back to a placeholder for an unknown source id
 *   - addUpstreamServer / removeUpstreamServer mutate the list
 *
 * Real memory router (serverId param pushed before mount). App-local modules
 * (config/api, useToast, agentDnsApi, dnsSyncApi) are mocked; heavy UI children
 * are mount-scoped stubs. Shared libs stay real.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args),
}))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast }),
}))

vi.mock('@/services/agentDnsApi', () => ({
  deployDnsStack: vi.fn(),
}))

vi.mock('@/services/dnsSyncApi', () => ({
  listSyncSources: vi.fn().mockResolvedValue([]),
  createSyncSource: vi.fn(),
  updateSyncSource: vi.fn(),
  deleteSyncSource: vi.fn(),
  syncSourceNow: vi.fn(),
  getSyncedRecords: vi.fn().mockResolvedValue([]),
}))

import DnsConfig from './DnsConfig.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const routes = [
  { path: '/sites/:serverId/config/dns', name: 'dns', component: DnsConfig },
]

const childStubs = {
  AppSwitch: { template: '<button />' },
  AppListbox: { template: '<div />' },
  ConfirmationModal: { template: '<div />' },
  NumberInput: { template: '<input />' },
}

async function mountView(serverId = 'agent-1', dnsResponse) {
  // Default: every fanned-out loader resolves to a harmless shape.
  apiRequest.mockImplementation((url) => {
    if (url === `/api/v1/sites/${serverId}/dns`) {
      return Promise.resolve(dnsResponse ?? { config: {}, dns_server_mode: 'custom' })
    }
    return Promise.resolve({})
  })
  const router = createRouter({ history: createMemoryHistory(), routes })
  router.push({ name: 'dns', params: { serverId } })
  await router.isReady()
  const wrapper = mount(DnsConfig, {
    props: { serverId },
    global: { plugins: [router], stubs: childStubs },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('DnsConfig.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    showToast.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('loads DNS config on mount and merges response.config', async () => {
    const { wrapper } = await mountView('agent-9', {
      config: { coredns_port: 5300, sync_status: 'synced', config_version: 4 },
      dns_server_mode: 'privycs',
      dns_ipv4_primary: '10.0.0.1',
    })
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/sites/agent-9/dns')
    expect(wrapper.vm.config.coredns_port).toBe(5300)
    expect(wrapper.vm.config.sync_status).toBe('synced')
    expect(wrapper.vm.dnsServerMode).toBe('privycs')
    expect(wrapper.vm.dnsIPv4Primary).toBe('10.0.0.1')
    expect(wrapper.vm.isLoading).toBe(false)
  })

  it('shows the CoreDNS version the agent reported in the status pill', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/agents') {
        return Promise.resolve({ agents: [{ id: 'agent-v', coredns_installed: true, coredns_version: '1.14.7', dns_routing_capable: true }] })
      }
      if (url === '/api/v1/sites/agent-v/dns') return Promise.resolve({ config: {}, dns_server_mode: 'custom' })
      return Promise.resolve({})
    })
    router.push({ name: 'dns', params: { serverId: 'agent-v' } })
    await router.isReady()
    const wrapper = mount(DnsConfig, { props: { serverId: 'agent-v' }, global: { plugins: [router], stubs: childStubs } })
    await flushPromises()
    wrapper.vm.activeTab = 'stack'
    await flushPromises()
    expect(wrapper.text()).toContain('CoreDNS 1.14.7 installed')
  })

  it('getSyncStatusLabel maps known statuses and a fallback', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.getSyncStatusLabel('synced')).toBe('Synced')
    expect(wrapper.vm.getSyncStatusLabel('pending')).toBe('Pending Sync')
    expect(wrapper.vm.getSyncStatusLabel('failed')).toBe('Sync Failed')
    expect(wrapper.vm.getSyncStatusLabel('weird')).toBe('Unknown')
  })

  it('formatInterval renders seconds/minutes/hours', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.formatInterval(0)).toBe('—')
    expect(wrapper.vm.formatInterval(30)).toBe('30s')
    expect(wrapper.vm.formatInterval(120)).toBe('2m')
    expect(wrapper.vm.formatInterval(3600)).toBe('1h')
    expect(wrapper.vm.formatInterval(5400)).toBe('1h 30m')
  })

  it('formatRelativeTime renders just-now and ago buckets', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.formatRelativeTime('')).toBe('')
    expect(wrapper.vm.formatRelativeTime(new Date().toISOString())).toBe('just now')
    const tenMinAgo = new Date(Date.now() - 10 * 60000).toISOString()
    expect(wrapper.vm.formatRelativeTime(tenMinAgo)).toBe('10m ago')
  })

  it('selectedBlocklistSources is backed by the comma string; toggle adds/removes', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.blocklist.sources = 'hagezi-light, oisd-small'
    expect(wrapper.vm.selectedBlocklistSources).toEqual(['hagezi-light', 'oisd-small'])
    wrapper.vm.toggleBlocklistSource('hagezi-light')
    expect(wrapper.vm.selectedBlocklistSources).toEqual(['oisd-small'])
    wrapper.vm.toggleBlocklistSource('oisd-big')
    expect(wrapper.vm.selectedBlocklistSources).toEqual(['oisd-small', 'oisd-big'])
  })

  it('splits the upstream list by family on load and merges it on save', async () => {
    const { wrapper } = await mountView('agent-1', {
      config: {
        upstream_servers: ['10.100.10.8', '2001:db8::53'],
        coredns_prometheus_port: 9200,
        coredns_health_port: 8190,
        last_sync_error: 'DNSSEC validation not enabled: dnsmasq on this site was built without DNSSEC',
      },
      dns_server_mode: 'custom',
    })
    expect(wrapper.vm.config.upstream_servers).toEqual(['10.100.10.8'])
    expect(wrapper.vm.config.upstream_servers_ipv6).toEqual(['2001:db8::53'])
    expect(wrapper.text()).toContain('built without DNSSEC')

    wrapper.vm.config.upstream_servers_ipv6.push(' 2001:db8::54 ', '')
    apiRequest.mockClear()
    await wrapper.vm.saveConfig()
    const put = apiRequest.mock.calls.find(([, o]) => o?.method === 'PUT')
    const body = JSON.parse(put[1].body)
    expect(body.upstream_servers).toEqual(['10.100.10.8', '2001:db8::53', '2001:db8::54'])
    expect(body).not.toHaveProperty('upstream_servers_ipv6')
    expect(body.coredns_prometheus_port).toBe(9200)
    expect(body.coredns_health_port).toBe(8190)
    expect(body).not.toHaveProperty('prometheus_port')
  })

  it('no longer offers the VPN-interfaces-only bind mode, and offers the default internal mode', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.bindModeOptions.map(o => o.value)).toEqual(['internal', 'all', 'localhost'])
  })

  it('saveConfig reports success and failure of the DNS form', async () => {
    const { wrapper } = await mountView()
    await wrapper.vm.saveConfig()
    expect(showToast).toHaveBeenCalledWith('DNS configuration saved', 'success')

    showToast.mockReset()
    apiRequest.mockImplementation((url, opts) =>
      opts?.method === 'PUT' ? Promise.reject(new Error('invalid upstream')) : Promise.resolve({}))
    await wrapper.vm.saveConfig()
    expect(showToast).toHaveBeenCalledWith('invalid upstream', 'error')
  })

  it('saveBlocklist warns without hitting the API when enabled with no sources', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.blocklist.enabled = true
    wrapper.vm.blocklist.sources = ''
    apiRequest.mockClear()
    await wrapper.vm.saveBlocklist()
    expect(showToast).toHaveBeenCalledWith('Select at least one blocklist source', 'warning')
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('validateSourceForm rejects empty + malformed URLs, accepts a valid one', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.sourceForm.url = ''
    expect(wrapper.vm.validateSourceForm()).toBe(false)
    expect(wrapper.vm.sourceFormErrors.url).toBe('URL is required')

    wrapper.vm.sourceForm.url = 'not a url'
    expect(wrapper.vm.validateSourceForm()).toBe(false)

    wrapper.vm.sourceForm.url = 'http://192.168.1.1'
    expect(wrapper.vm.validateSourceForm()).toBe(true)
    expect(wrapper.vm.sourceFormErrors.url).toBeUndefined()
  })

  it('bind-mode + upstream-server + sourceLabel helpers behave', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.config.bind_mode = 'all'
    expect(wrapper.vm.selectedBindModeDescription).toBe('Required for namespace DNS')

    const before = wrapper.vm.config.upstream_servers.length
    wrapper.vm.addUpstreamServer()
    expect(wrapper.vm.config.upstream_servers.length).toBe(before + 1)
    wrapper.vm.removeUpstreamServer(0)
    expect(wrapper.vm.config.upstream_servers.length).toBe(before)

    expect(wrapper.vm.sourceLabel(404)).toBe('source #404')
  })
})

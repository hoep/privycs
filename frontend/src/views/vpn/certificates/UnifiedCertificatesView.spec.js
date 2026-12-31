// @vitest-environment jsdom
/**
 * UnifiedCertificatesView — unit tests
 *
 * Logic under test (script-side, read from source):
 *   - onMounted -> loadData fetches OpenVPN + IPSec CAs, agents and certs,
 *     then clears `loading`
 *   - allCAs / filteredCAs (protocol + search + sort) and paginatedCAs
 *   - allCertificates / filteredCertificates and stats aggregation
 *   - sortCABy / sortCertBy 3-state toggle (asc -> desc -> clear) + page reset
 *   - keySizeOptions swaps RSA bit sizes for ECDSA curves
 *   - formatExpiry / caExpiryPillClass / formatCertificate / protocolLabel
 *
 * Real memory router (cas/list child routes); app-local services mocked.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('@/services/openvpnApi', () => ({
  getOpenVPNCAs: vi.fn(),
  createOpenVPNCA: vi.fn(),
  getOpenVPNCA: vi.fn(),
  getOpenVPNInterfaces: vi.fn().mockResolvedValue({ interfaces: [] }),
  getOpenVPNClients: vi.fn().mockResolvedValue({ clients: [] }),
  getOpenVPNCRL: vi.fn(),
  generateOpenVPNDH: vi.fn(),
  generateOpenVPNTLSAuth: vi.fn(),
  renameOpenVPNCA: vi.fn(),
  deleteOpenVPNCA: vi.fn(),
  downloadOpenVPNClientConfig: vi.fn(),
  revokeOpenVPNClientCert: vi.fn(),
}))

vi.mock('@/services/ipsecApi', () => ({
  getIPSecCAs: vi.fn(),
  createIPSecCA: vi.fn(),
  getIPSecCA: vi.fn(),
  getIPSecCertificates: vi.fn().mockResolvedValue({ certificates: [] }),
  issueIPSecCertificate: vi.fn(),
  getIPSecCACertificate: vi.fn(),
  getIPSecCRL: vi.fn(),
  deleteIPSecCA: vi.fn(),
  downloadIPSecCertificate: vi.fn(),
  revokeIPSecCertificate: vi.fn(),
  regenerateIPSecCertificate: vi.fn(),
}))

vi.mock('@/config/api', () => ({ apiRequest: vi.fn() }))

const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ showToast }),
}))

import {
  getOpenVPNCAs, getOpenVPNCA, getOpenVPNCRL, createOpenVPNCA, renameOpenVPNCA,
  generateOpenVPNDH, generateOpenVPNTLSAuth, downloadOpenVPNClientConfig
} from '@/services/openvpnApi'
import { getIPSecCAs } from '@/services/ipsecApi'
import { apiRequest } from '@/config/api'
import UnifiedCertificatesView from './UnifiedCertificatesView.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const routes = [
  { path: '/vpn/certificates/cas', name: 'cas', component: UnifiedCertificatesView },
  { path: '/vpn/certificates/list', name: 'list', component: UnifiedCertificatesView },
]

const childStubs = {
  AppListbox: { template: '<div />' },
  NumberInput: { template: '<input />' },
  ProtocolLogo: { template: '<span />' },
  StrongSwanIcon: { template: '<span />' },
  AppTooltip: { template: '<span><slot /></span>' },
}

async function mountView({ ovpnCAs = [], ipsecCAs = [], agents = [] } = {}) {
  getOpenVPNCAs.mockResolvedValue({ cas: ovpnCAs })
  getIPSecCAs.mockResolvedValue({ cas: ipsecCAs })
  apiRequest.mockResolvedValue(agents)
  const router = createRouter({ history: createMemoryHistory(), routes })
  router.push('/vpn/certificates/cas')
  await router.isReady()
  const wrapper = mount(UnifiedCertificatesView, {
    global: { plugins: [router], stubs: childStubs },
  })
  await flushPromises()
  return { wrapper, router }
}

function makeCA(over = {}) {
  return { id: 1, name: 'ca', common_name: 'CN', agent_id: 'a1', certificate_count: 2, ...over }
}

describe('UnifiedCertificatesView', () => {
  beforeEach(() => {
    getOpenVPNCAs.mockReset()
    getIPSecCAs.mockReset()
    apiRequest.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('loads CAs and agents on mount and clears loading', async () => {
    const { wrapper } = await mountView({
      ovpnCAs: [makeCA({ name: 'ovpn-ca' })],
      ipsecCAs: [makeCA({ id: 2, name: 'ipsec-ca' })],
      agents: [{ id: 'a1' }, { id: 'a2' }],
    })
    expect(wrapper.vm.loading).toBe(false)
    expect(wrapper.vm.allCAs).toHaveLength(2)
    expect(wrapper.vm.allCAs.map((c) => c.protocol).sort()).toEqual(['ipsec', 'openvpn'])
    expect(wrapper.vm.availableAgents).toEqual(['a1', 'a2'])
  })

  it('filteredCAs respects protocol + search filters', async () => {
    const { wrapper } = await mountView({
      ovpnCAs: [makeCA({ name: 'alpha-ca' })],
      ipsecCAs: [makeCA({ id: 2, name: 'beta-ca' })],
    })
    wrapper.vm.selectedProtocol = 'openvpn'
    await flushPromises()
    expect(wrapper.vm.filteredCAs.map((c) => c.name)).toEqual(['alpha-ca'])

    wrapper.vm.selectedProtocol = 'all'
    wrapper.vm.searchQuery = 'beta'
    await flushPromises()
    expect(wrapper.vm.filteredCAs.map((c) => c.name)).toEqual(['beta-ca'])
  })

  it('sortCABy toggles asc -> desc -> clear and resets the page', async () => {
    const { wrapper } = await mountView({ ovpnCAs: [makeCA()] })
    wrapper.vm.caPage = 3
    wrapper.vm.sortCABy('name')
    expect(wrapper.vm.caSortColumn).toBe('name')
    expect(wrapper.vm.caSortOrder).toBe('asc')
    expect(wrapper.vm.caPage).toBe(1)
    wrapper.vm.sortCABy('name')
    expect(wrapper.vm.caSortOrder).toBe('desc')
    wrapper.vm.sortCABy('name')
    expect(wrapper.vm.caSortColumn).toBe(null)
    expect(wrapper.vm.caSortOrder).toBe(null)
  })

  it('filteredCAs sorts case-insensitively by name when a sort is active', async () => {
    const { wrapper } = await mountView({
      ovpnCAs: [makeCA({ name: 'Zulu' }), makeCA({ id: 2, name: 'alpha' })],
    })
    wrapper.vm.sortCABy('name') // asc
    await flushPromises()
    expect(wrapper.vm.filteredCAs.map((c) => c.name)).toEqual(['alpha', 'Zulu'])
  })

  it('stats aggregate issued + active/revoked across protocols', async () => {
    const { wrapper } = await mountView({
      ovpnCAs: [makeCA({ certificate_count: 3 })],
      ipsecCAs: [makeCA({ id: 2, certificates_issued: 2 })],
    })
    // Seed certificates directly to exercise the active/revoked tally.
    wrapper.vm.openVPNCertificates = [{ revoked_at: null }, { revoked_at: '2026-01-01' }]
    await flushPromises()
    expect(wrapper.vm.stats.totalCAs).toBe(2)
    expect(wrapper.vm.stats.totalIssued).toBe(5)
    expect(wrapper.vm.stats.totalActive).toBe(1)
    expect(wrapper.vm.stats.totalRevoked).toBe(1)
  })

  it('keySizeOptions swaps RSA bit sizes for ECDSA curves', async () => {
    const { wrapper } = await mountView()
    // OpenVPN: RSA only.
    expect(wrapper.vm.keyTypeOptions.map((o) => o.value)).toEqual(['rsa'])
    expect(wrapper.vm.keySizeOptions.map((o) => o.value)).toEqual([2048, 4096])
    wrapper.vm.caForm.protocol = 'ipsec'
    await flushPromises()
    expect(wrapper.vm.keySizeOptions.map((o) => o.value)).toEqual([2048, 3072, 4096])
    wrapper.vm.caForm.key_type = 'ecdsa'
    await flushPromises()
    expect(wrapper.vm.keySizeOptions.map((o) => o.label)).toEqual(['P-256', 'P-384', 'P-521'])
  })

  it('formatExpiry / caExpiryPillClass classify by days-until', async () => {
    const { wrapper } = await mountView()
    const past = new Date(Date.now() - 86400000).toISOString()
    const soon = new Date(Date.now() + 10 * 86400000).toISOString()
    const far = new Date(Date.now() + 800 * 86400000).toISOString()
    expect(wrapper.vm.formatExpiry(null)).toBe('-')
    expect(wrapper.vm.formatExpiry(past)).toBe('Expired')
    expect(wrapper.vm.formatExpiry(soon)).toMatch(/days/)
    expect(wrapper.vm.formatExpiry(far)).toMatch(/years/)
    expect(wrapper.vm.caExpiryPillClass(past)).toBe('err')
    expect(wrapper.vm.caExpiryPillClass(soon)).toBe('warn')
    expect(wrapper.vm.caExpiryPillClass(far)).toBe('off')
  })

  it('formatCertificate truncates PEM and protocolLabel maps the filter', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.formatCertificate(null)).toBe('No certificate data')
    const pem = wrapper.vm.formatCertificate('a\nb\nc\nd\ne\nf\ng\nh\ni\nj')
    expect(pem).toContain('truncated')
    expect(wrapper.vm.protocolLabel).toBe('All Protocols')
    wrapper.vm.selectedProtocol = 'ipsec'
    await flushPromises()
    expect(wrapper.vm.protocolLabel).toBe('IPSec')
  })
})

describe('UnifiedCertificatesView OpenVPN config download', () => {
  it('saves the downloaded configuration as a .ovpn file', async () => {
    const { wrapper } = await mountView()
    downloadOpenVPNClientConfig.mockResolvedValueOnce('client\nremote vpn.example.com 1194\n')
    const created = []
    const realCreate = document.createElement.bind(document)
    vi.spyOn(document, 'createElement').mockImplementation((tag) => {
      const el = realCreate(tag)
      if (tag === 'a') { el.click = vi.fn(); created.push(el) }
      return el
    })
    URL.createObjectURL = vi.fn(() => 'blob:x')
    URL.revokeObjectURL = vi.fn()

    await wrapper.vm.downloadCert({ id: 4, protocol: 'openvpn', common_name: 'laptop' })

    expect(downloadOpenVPNClientConfig).toHaveBeenCalledWith(4)
    expect(created).toHaveLength(1)
    expect(created[0].download).toBe('laptop.ovpn')
    expect(created[0].click).toHaveBeenCalled()
  })
})

describe('UnifiedCertificatesView OpenVPN CA tools', () => {
  beforeEach(() => vi.restoreAllMocks())
  async function openDetail() {
    getOpenVPNCA.mockResolvedValue({ id: 1, name: 'ca', key_size: 2048 })
    getOpenVPNCRL.mockResolvedValue({ crl_pem: '' })
    const { wrapper } = await mountView({ ovpnCAs: [makeCA()] })
    await wrapper.vm.openCADetail({ ...makeCA(), protocol: 'openvpn' })
    await flushPromises()
    showToast.mockReset()
    return wrapper
  }

  it('downloads the generated DH parameters and TLS-Auth key', async () => {
    const wrapper = await openDetail()
    const files = []
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function () { files.push(this.download) })
    URL.createObjectURL = vi.fn(() => 'blob:x')
    URL.revokeObjectURL = vi.fn()
    generateOpenVPNDH.mockResolvedValueOnce({ data: { result: { dh_params: 'DH' } } })
    generateOpenVPNTLSAuth.mockResolvedValueOnce({ data: { result: { tls_auth_key: 'TA' } } })

    await wrapper.vm.generateDetailDH()
    await wrapper.vm.generateDetailTLSAuth()
    expect(generateOpenVPNDH).toHaveBeenCalledWith(1, 2048)
    expect(files).toEqual(['ca-dh.pem', 'ca-ta.key'])

    // an answer without the parameters is a failure, not a success
    generateOpenVPNDH.mockResolvedValueOnce({ data: {} })
    vi.spyOn(console, 'error').mockImplementation(() => {})
    await wrapper.vm.generateDetailDH()
    expect(files).toHaveLength(2)
    expect(showToast).toHaveBeenLastCalledWith('The site returned no parameters', 'error')
  })

  it('renames the CA in place and sends nothing for the same name', async () => {
    const wrapper = await openDetail()
    renameOpenVPNCA.mockResolvedValue({})
    wrapper.vm.newCAName = 'ca'
    await wrapper.vm.renameDetailCA()
    expect(renameOpenVPNCA).not.toHaveBeenCalled()
    expect(wrapper.vm.newCAName).toBeNull()

    wrapper.vm.newCAName = ' Office '
    await wrapper.vm.renameDetailCA()
    expect(renameOpenVPNCA).toHaveBeenCalledWith(1, 'Office')
    expect(wrapper.vm.detailCAData.name).toBe('Office')
    expect(wrapper.vm.newCAName).toBeNull()
  })

  it('sends the additional subject fields for an OpenVPN CA only when filled in', async () => {
    const { wrapper } = await mountView()
    createOpenVPNCA.mockResolvedValue({})
    Object.assign(wrapper.vm.caForm, { agent_id: 'a1', name: 'x', common_name: 'x', locality: 'Vienna' })
    await wrapper.vm.submitCreateCA()
    expect(createOpenVPNCA.mock.lastCall[0]).toMatchObject({ locality: 'Vienna' })
    expect(createOpenVPNCA.mock.lastCall[0]).not.toHaveProperty('state')
  })
})

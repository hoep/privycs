// @vitest-environment jsdom
/**
 * OpenVPNCADetail — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted -> loadCA() -> getOpenVPNCA(id) populates `ca`
 *     (envelope `.data` is unwrapped; a bare response also works)
 *   - loadCAStatistics aggregates issued/active/revoked from clients across
 *     the interfaces that reference this CA
 *   - showConfirm/showAlert/handleConfirm drive the inline dialog state
 *   - openRenameModal seeds the input from ca.name; handleRename validates empty,
 *     and no-ops when the name is unchanged
 *   - viewCRL switches the tab and stores the returned crl_pem
 *   - formatDate returns 'N/A' for empty; formatCertificate truncates a PEM
 *
 * Real memory router (id param pushed before mount). Only the app-local
 * openvpnApi service is mocked; HeadlessUI/heroicons stay real.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('@/services/openvpnApi', () => ({
  getOpenVPNCA: vi.fn(),
  getOpenVPNInterfaces: vi.fn(),
  getOpenVPNClients: vi.fn(),
  getOpenVPNCRL: vi.fn(),
  generateOpenVPNDH: vi.fn(),
  generateOpenVPNTLSAuth: vi.fn(),
  deleteOpenVPNCA: vi.fn(),
  renameOpenVPNCA: vi.fn(),
}))

import {
  getOpenVPNCA,
  getOpenVPNInterfaces,
  getOpenVPNClients,
  getOpenVPNCRL,
  renameOpenVPNCA,
} from '@/services/openvpnApi'
import OpenVPNCADetail from './OpenVPNCADetail.vue'

const routes = [
  { path: '/vpn/openvpn/pki', name: 'pki', component: { template: '<div/>' } },
  { path: '/vpn/openvpn/ca/:id', name: 'detail', component: OpenVPNCADetail },
]

function makeCA(over = {}) {
  return { id: 5, name: 'Root CA', key_size: 2048, ca_cert: '', ca_serial: 0, ...over }
}

async function mountView(opts = {}) {
  const ca = opts.ca ?? makeCA()
  getOpenVPNCA.mockResolvedValue(opts.raw ? ca : { data: ca })
  getOpenVPNInterfaces.mockResolvedValue({ interfaces: opts.interfaces ?? [] })
  getOpenVPNClients.mockResolvedValue({ clients: opts.clients ?? [] })
  const router = createRouter({ history: createMemoryHistory(), routes })
  router.push({ name: 'detail', params: { id: String(ca?.id ?? 5) } })
  await router.isReady()
  const wrapper = mount(OpenVPNCADetail, {
    global: {
      plugins: [router],
      stubs: { teleport: true },
    },
  })
  await flushPromises()
  return { wrapper, router }
}

describe('OpenVPNCADetail', () => {
  let savedResizeObserver
  beforeEach(() => {
    savedResizeObserver = global.ResizeObserver
    global.ResizeObserver = class {
      observe() {}
      unobserve() {}
      disconnect() {}
    }
    getOpenVPNCA.mockReset()
    getOpenVPNInterfaces.mockReset()
    getOpenVPNClients.mockReset()
    getOpenVPNCRL.mockReset()
    renameOpenVPNCA.mockReset()
  })
  afterEach(() => {
    global.ResizeObserver = savedResizeObserver
    vi.restoreAllMocks()
  })

  it('loads the CA on mount and clears loading', async () => {
    const { wrapper } = await mountView()
    expect(getOpenVPNCA).toHaveBeenCalledWith('5')
    expect(wrapper.vm.ca.name).toBe('Root CA')
    expect(wrapper.vm.loading).toBe(false)
  })

  it('unwraps a bare CA response (no .data envelope)', async () => {
    const { wrapper } = await mountView({ ca: makeCA({ name: 'Bare CA' }), raw: true })
    expect(wrapper.vm.ca.name).toBe('Bare CA')
  })

  it('counts only clients under the CA matching interfaces', async () => {
    const { wrapper } = await mountView({
      interfaces: [{ id: 1, ca_id: 5, interface_name: 'ovpn0' }],
      clients: [
        { id: 10, client_name: 'a', interface_id: 1, certificate_revoked: false },
        { id: 11, client_name: 'b', interface_id: 1, certificate_revoked: true },
      ],
    })
    expect(wrapper.vm.stats.totalIssued).toBe(2)
    expect(wrapper.vm.stats.active).toBe(1)
    expect(wrapper.vm.stats.revoked).toBe(1)
    expect(wrapper.vm.issuedCerts).toHaveLength(2)
  })

  it('showConfirm + handleConfirm run the stored callback', async () => {
    const { wrapper } = await mountView()
    const cb = vi.fn()
    wrapper.vm.showConfirm('T', 'M', cb, { confirmText: 'Go' })
    expect(wrapper.vm.showConfirmDialog).toBe(true)
    expect(wrapper.vm.dialogConfig.confirmText).toBe('Go')
    wrapper.vm.handleConfirm()
    expect(wrapper.vm.showConfirmDialog).toBe(false)
    expect(cb).toHaveBeenCalled()
  })

  it('openRenameModal seeds the input; handleRename rejects an empty name', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.openRenameModal()
    expect(wrapper.vm.showRenameModal).toBe(true)
    expect(wrapper.vm.newCAName).toBe('Root CA')

    wrapper.vm.newCAName = '   '
    await wrapper.vm.handleRename()
    expect(renameOpenVPNCA).not.toHaveBeenCalled()
    expect(wrapper.vm.showAlertDialog).toBe(true)
  })

  it('handleRename no-ops (closes) when the name is unchanged', async () => {
    const { wrapper } = await mountView()
    wrapper.vm.openRenameModal()
    wrapper.vm.newCAName = 'Root CA'
    await wrapper.vm.handleRename()
    expect(renameOpenVPNCA).not.toHaveBeenCalled()
    expect(wrapper.vm.showRenameModal).toBe(false)
  })

  it('viewCRL switches tab to security and stores crl_pem', async () => {
    const { wrapper } = await mountView()
    getOpenVPNCRL.mockResolvedValue({ crl_pem: '-----BEGIN X509 CRL-----' })
    await wrapper.vm.viewCRL()
    await flushPromises()
    expect(wrapper.vm.activeTab).toBe('security')
    expect(wrapper.vm.crl).toContain('CRL')
  })

  it('formatDate and formatCertificate handle empty + populated input', async () => {
    const { wrapper } = await mountView()
    expect(wrapper.vm.formatDate(null)).toBe('N/A')
    expect(typeof wrapper.vm.formatDate('2026-01-01T00:00:00Z')).toBe('string')
    expect(wrapper.vm.formatCertificate(null)).toBe('No certificate data')
    const out = wrapper.vm.formatCertificate('-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----')
    expect(out).toContain('truncated')
  })
})

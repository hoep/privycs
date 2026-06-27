// @vitest-environment jsdom
/**
 * ImportOpenVPNProviderModal — unit tests
 *
 * A 3-step wizard for importing an OpenVPN provider. Pure logic under test:
 * processFile's extension/size guards, formatFileSize unit rounding,
 * getCountryName ISO->name mapping, authHints (provider-keyed lookup with a
 * custom fallback), the canProceed step gate, canImport's required-field gate,
 * and clearFile's reset (which intentionally preserves agentId).
 *
 * We mock ONLY the app-local @/config/api (apiRequest used in onMounted). The
 * real @/utils/openvpnConfigParser is used unmocked (it provides the auth-hint
 * table the component reads). The shared @headlessui/* / @heroicons/* and the
 * Ui app components are stubbed via mount-scoped global.stubs.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn(() => Promise.resolve({ agents: [] })),
}))

import ImportOpenVPNProviderModal from './ImportOpenVPNProviderModal.vue'
import { PROVIDER_AUTH_HINTS, analyzeOpenVPNConfig } from '@/utils/openvpnConfigParser'

// jsdom lacks ResizeObserver, which some listbox internals touch on render.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  }
}

// A minimal but complete OpenVPN config so the REAL parser yields a fully
// shaped analysis object (the step-1 template reads config/summary/geo fields).
const VALID_OVPN = [
  'client',
  'dev tun',
  'proto udp',
  'remote de1.example.test 1194',
  'cipher AES-256-GCM',
  'auth-user-pass',
].join('\n')

function validAnalysis() {
  return analyzeOpenVPNConfig(VALID_OVPN)
}

const stubs = {
  AppListbox: { template: '<div><slot /></div>' },
  AppSwitch: { template: '<div><slot /></div>' },
  AppFileButton: { template: '<div><slot /></div>' },
}

async function mountModal(props = {}) {
  const wrapper = mount(ImportOpenVPNProviderModal, {
    props: { show: true, ...props },
    global: { stubs },
  })
  await flushPromises()
  return wrapper
}

function fakeFile(name, size) {
  return { name, size }
}

describe('ImportOpenVPNProviderModal', () => {
  afterEach(() => { vi.restoreAllMocks() })

  it('processFile rejects a file whose extension is not .ovpn/.conf', async () => {
    const wrapper = await mountModal()
    await wrapper.vm.processFile(fakeFile('config.txt', 100))
    expect(wrapper.vm.selectedFile).toBe(null)
    expect(wrapper.vm.error).toContain('valid OpenVPN')
  })

  it('processFile rejects a config larger than 1MB', async () => {
    const wrapper = await mountModal()
    await wrapper.vm.processFile(fakeFile('big.ovpn', 1024 * 1024 + 1))
    expect(wrapper.vm.selectedFile).toBe(null)
    expect(wrapper.vm.error).toContain('less than 1MB')
  })

  it('processFile accepts a valid .ovpn file, analyses it and pre-fills the form', async () => {
    const wrapper = await mountModal()
    // A real File so the component's FileReader can read it.
    const file = new File([VALID_OVPN], 'remote.ovpn', { type: 'text/plain' })
    await wrapper.vm.processFile(file)
    // FileReader.onload fires on a macrotask; wait until analysis is populated.
    for (let i = 0; i < 20 && wrapper.vm.analysis === null; i++) {
      await new Promise((r) => setTimeout(r, 0))
    }
    await flushPromises()
    expect(wrapper.vm.selectedFile?.name).toBe('remote.ovpn')
    expect(wrapper.vm.analysis).not.toBe(null)
    // providerName is pre-filled from the parsed provider name.
    expect(wrapper.vm.form.providerName).toBeTruthy()
  })

  it('formatFileSize rounds to two decimals in the correct unit', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.formatFileSize(0)).toBe('0 Bytes')
    expect(wrapper.vm.formatFileSize(512)).toBe('512 Bytes')
    expect(wrapper.vm.formatFileSize(1536)).toBe('1.5 KB')
    expect(wrapper.vm.formatFileSize(1024 * 1024)).toBe('1 MB')
  })

  it('getCountryName maps ISO codes and echoes unknown codes back', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.getCountryName('de')).toBe('Germany')
    expect(wrapper.vm.getCountryName('US')).toBe('United States')
    expect(wrapper.vm.getCountryName('ZZ')).toBe('ZZ')
  })

  it('authHints falls back to the custom hint set when no analysis present', async () => {
    const wrapper = await mountModal()
    expect(wrapper.vm.analysis).toBe(null)
    expect(wrapper.vm.authHints).toBe(PROVIDER_AUTH_HINTS.custom)
  })

  it('authHints resolves the provider-specific hint set from the analysis', async () => {
    const wrapper = await mountModal()
    const analysis = validAnalysis()
    analysis.provider.type = 'mullvad'
    wrapper.vm.analysis = analysis
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.authHints).toBe(PROVIDER_AUTH_HINTS.mullvad)
  })

  it('canProceed on step 1 requires a valid analysed file', async () => {
    const wrapper = await mountModal()
    wrapper.vm.step = 1
    wrapper.vm.selectedFile = fakeFile('x.ovpn', 10)
    const invalid = validAnalysis()
    invalid.validation.valid = false
    wrapper.vm.analysis = invalid
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.canProceed).toBe(false)

    const valid = validAnalysis()
    valid.validation.valid = true
    wrapper.vm.analysis = valid
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.canProceed).toBe(true)
  })

  it('canImport requires providerName, countryCode and agentId; clearFile keeps the agent', async () => {
    const wrapper = await mountModal()
    Object.assign(wrapper.vm.form, { providerName: 'P', countryCode: 'DE', agentId: 'agent-7' })
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.canImport).toBeTruthy()

    wrapper.vm.clearFile()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.canImport).toBeFalsy()
    expect(wrapper.vm.form.agentId).toBe('agent-7')
    expect(wrapper.vm.step).toBe(1)
  })
})

// @vitest-environment jsdom
/**
 * ImportProviderModal — unit tests
 *
 * The modal accepts a WireGuard .conf upload (click or drag/drop), validates the
 * file extension + size before accepting it, formats the selected file size for
 * display, and clears the selection. Pure logic under test: processFile's
 * extension/size guards, formatFileSize's unit rounding, and clearFile's reset.
 *
 * We mock ONLY the app-local @/services/overlayApi (never called by these pure
 * paths); shared @headlessui/vue + @heroicons/* are stubbed via mount-scoped
 * global.stubs so the dialog body renders without real transitions.
 */
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@/services/overlayApi', () => ({
  default: { importOverlayInterface: vi.fn(() => Promise.resolve({})) },
}))

import ImportProviderModal from './ImportProviderModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const headless = ['Dialog', 'DialogPanel', 'DialogTitle', 'TransitionChild', 'TransitionRoot']
const stubs = {}
for (const h of headless) stubs[h] = { template: '<div><slot /></div>' }

function mountModal(props = {}) {
  return mount(ImportProviderModal, {
    props: { show: true, ...props },
    global: { stubs },
  })
}

function fakeFile(name, size) {
  return { name, size }
}

describe('ImportProviderModal', () => {
  afterEach(() => { vi.restoreAllMocks() })

  it('accepts a valid .conf file and clears any prior error', () => {
    const wrapper = mountModal()
    wrapper.vm.processFile(fakeFile('client.conf', 2048))
    expect(wrapper.vm.selectedFile?.name).toBe('client.conf')
    expect(wrapper.vm.error).toBe(null)
  })

  it('rejects a file without a .conf extension', () => {
    const wrapper = mountModal()
    wrapper.vm.processFile(fakeFile('client.txt', 100))
    expect(wrapper.vm.selectedFile).toBe(null)
    expect(wrapper.vm.error).toContain('valid WireGuard .conf file')
  })

  it('rejects a .conf file larger than 1MB', () => {
    const wrapper = mountModal()
    wrapper.vm.processFile(fakeFile('big.conf', 1024 * 1024 + 1))
    expect(wrapper.vm.selectedFile).toBe(null)
    expect(wrapper.vm.error).toContain('less than 1MB')
  })

  it('accepts a .conf file exactly at the 1MB boundary', () => {
    const wrapper = mountModal()
    wrapper.vm.processFile(fakeFile('edge.conf', 1024 * 1024))
    expect(wrapper.vm.selectedFile?.name).toBe('edge.conf')
    expect(wrapper.vm.error).toBe(null)
  })

  it('formats file sizes with the right unit and rounding', () => {
    const fmt = mountModal().vm.formatFileSize
    expect(fmt(0)).toBe('0 Bytes')
    expect(fmt(500)).toBe('500 Bytes')
    expect(fmt(1536)).toBe('1.5 KB')
    expect(fmt(1048576)).toBe('1 MB')
  })

  it('clearFile resets the selected file, country code, and error', () => {
    const wrapper = mountModal()
    wrapper.vm.processFile(fakeFile('client.conf', 1000))
    wrapper.vm.form.countryCode = 'DE'
    wrapper.vm.clearFile()
    expect(wrapper.vm.selectedFile).toBe(null)
    expect(wrapper.vm.form.countryCode).toBe('')
    expect(wrapper.vm.error).toBe(null)
  })

  it('renders the import title and upload affordance when shown', () => {
    const wrapper = mountModal({ show: true })
    expect(wrapper.text()).toContain('Import VPN Provider')
    expect(wrapper.text()).toContain('Upload a file')
  })
})

// @vitest-environment jsdom
/**
 * BulkImportExitsModal — unit tests
 *
 * Bulk ".zip of exits" upload modal. It has no onMounted fetch, so the closed
 * mount (open=false) is side-effect free and the pure logic is the focus:
 *   - sortedInterfaces: case-insensitive A->Z sort of the interfaces prop
 *   - canSubmit: needs both a selected interface id AND a selected file
 *   - jobDone: true once the job status is 'done' or 'error'
 *   - jobStatusPillClass / jobStatusLabel: map job.status to a pill class/label
 *   - protocolLabel: maps a protocol string to its display name
 *   - formatFileSize: human-readable byte size with unit
 *   - acceptFile / clearFile: set + clear the chosen file and error
 *
 * APP-LOCAL deps (@/config/api, @/composables/useToast) are vi.mock'd and reset
 * per-test. Headless UI + AppListbox are mount-scoped stubs; no SHARED lib is
 * vi.mock'd.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const apiRequest = vi.fn()
const buildApiUrl = vi.fn((p) => `http://test${p}`)
const showToast = vi.fn()

vi.mock('@/config/api', () => ({
  apiRequest: (...a) => apiRequest(...a),
  buildApiUrl: (...a) => buildApiUrl(...a),
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))

import BulkImportExitsModal from './BulkImportExitsModal.vue'

// Headless-UI Dialog (the .dlg modal shell) uses ResizeObserver in jsdom.
if (typeof globalThis.ResizeObserver === 'undefined') {
  globalThis.ResizeObserver = class { observe() {} unobserve() {} disconnect() {} }
}


const passthrough = (tag = 'div') => ({ template: `<${tag}><slot /></${tag}>` })
const inert = { template: '<div />' }

const stubs = {
  Dialog: passthrough(),
  DialogPanel: passthrough(),
  DialogTitle: { template: '<h3><slot /></h3>' },
  TransitionRoot: { props: ['show'], template: '<div v-if="show"><slot /></div>' },
  TransitionChild: passthrough(),
  AppListbox: inert,
}

const IFACES = [
  { id: 1, interface_name: 'Ovl10', protocol: 'wireguard' },
  { id: 2, interface_name: 'ovl2', protocol: 'openvpn' },
]

function mountModal(props = {}) {
  return mount(BulkImportExitsModal, {
    props: { open: false, interfaces: IFACES, ...props },
    global: { stubs },
  })
}

describe('BulkImportExitsModal', () => {
  let wrapper
  beforeEach(async () => {
    wrapper = mountModal()
    await flushPromises()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('mounts closed without any network side effects', () => {
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('sortedInterfaces orders names case-insensitively and numerically', () => {
    expect(wrapper.vm.sortedInterfaces.map(i => i.interface_name)).toEqual(['ovl2', 'Ovl10'])
  })

  it('canSubmit needs both an interface id and a file', async () => {
    expect(wrapper.vm.canSubmit).toBe(false)
    wrapper.vm.selectedInterfaceId = 1
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.canSubmit).toBe(false)
    wrapper.vm.acceptFile({ name: 'exits.zip', size: 1024 })
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.canSubmit).toBe(true)
  })

  it('jobDone flips true on done/error and false otherwise', async () => {
    wrapper.vm.jobData = { status: 'running' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.jobDone).toBe(false)
    wrapper.vm.jobData = { status: 'done' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.jobDone).toBe(true)
    wrapper.vm.jobData = { status: 'error' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.jobDone).toBe(true)
  })

  it('jobStatusPillClass and jobStatusLabel map the job status', async () => {
    wrapper.vm.jobData = { status: 'running' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.jobStatusPillClass).toBe('warn')
    expect(wrapper.vm.jobStatusLabel).toBe('Running')

    wrapper.vm.jobData = { status: 'done' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.jobStatusPillClass).toBe('on')
    expect(wrapper.vm.jobStatusLabel).toBe('Done')

    wrapper.vm.jobData = { status: 'error' }
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.jobStatusPillClass).toBe('err')
    expect(wrapper.vm.jobStatusLabel).toBe('Error')
  })

  it('protocolLabel maps known protocols and falls back to the raw value', () => {
    expect(wrapper.vm.protocolLabel('wireguard')).toBe('WireGuard')
    expect(wrapper.vm.protocolLabel('openvpn')).toBe('OpenVPN')
    expect(wrapper.vm.protocolLabel('ipsec')).toBe('IPSec')
    expect(wrapper.vm.protocolLabel('mystery')).toBe('mystery')
    expect(wrapper.vm.protocolLabel('')).toBe('Unknown')
  })

  it('formatFileSize renders human-readable sizes', () => {
    expect(wrapper.vm.formatFileSize(0)).toBe('0 B')
    expect(wrapper.vm.formatFileSize(512)).toBe('512 B')
    expect(wrapper.vm.formatFileSize(2048)).toBe('2.0 KB')
    expect(wrapper.vm.formatFileSize(1048576)).toBe('1.0 MB')
  })

  it('acceptFile sets the file and clears error; clearFile resets both', async () => {
    wrapper.vm.formError = 'prior error'
    wrapper.vm.acceptFile({ name: 'exits.zip', size: 10 })
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.selectedFile.name).toBe('exits.zip')
    expect(wrapper.vm.formError).toBe('')
    wrapper.vm.clearFile()
    await wrapper.vm.$nextTick()
    expect(wrapper.vm.selectedFile).toBeNull()
  })
})

// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const { api, showToast } = vi.hoisted(() => ({
  api: {
    downloadIPSecIOSProfile: vi.fn(),
    downloadIPSecAndroidProfile: vi.fn(),
    downloadIPSecWindowsProfile: vi.fn(),
    downloadIPSecLinuxProfile: vi.fn(),
    downloadIPSecPKCS12WithPassword: vi.fn(),
  },
  showToast: vi.fn(),
}))
vi.mock('@/services/ipsecApi', () => api)
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))

import IPSecProfileDownloadModal from './IPSecProfileDownloadModal.vue'

const slot = { template: '<div><slot /></div>' }
const stubs = { TransitionRoot: slot, TransitionChild: slot, Dialog: slot, DialogPanel: slot, DialogTitle: slot }
let files

const mountModal = () => mount(IPSecProfileDownloadModal, {
  props: { open: true, connection: { id: 3, connection_name: 'phone' } },
  global: { stubs },
})
const click = async (wrapper, text) => {
  await wrapper.findAll('button').find(b => b.text().includes(text)).trigger('click')
  await flushPromises()
}

describe('IPSecProfileDownloadModal', () => {
  beforeEach(() => {
    Object.values(api).forEach(fn => fn.mockReset().mockResolvedValue(new Blob(['x'])))
    showToast.mockReset()
    files = []
    window.URL.createObjectURL = vi.fn(() => 'blob:x')
    window.URL.revokeObjectURL = vi.fn()
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function () { files.push(this.download) })
  })

  it('saves each platform\'s profile under its own name', async () => {
    const wrapper = mountModal()
    for (const text of ['iPhone', 'Android', 'Windows', 'Linux']) await click(wrapper, text)
    expect(files).toEqual(['phone.mobileconfig', 'phone.sswan', 'phone-vpn-setup.cmd', 'phone-vpn-setup.sh'])
    expect(api.downloadIPSecLinuxProfile).toHaveBeenCalledWith(3)
  })

  it('shows the password of the certificate bundle until the dialog closes', async () => {
    api.downloadIPSecPKCS12WithPassword.mockResolvedValue({ blob: new Blob(['x']), password: 'example-value' })
    const wrapper = mountModal()
    expect(wrapper.find('[data-testid="p12-password"]').exists()).toBe(false)
    await click(wrapper, 'PKCS#12')
    expect(files).toEqual(['phone.p12'])
    expect(wrapper.find('[data-testid="p12-password"] input').element.value).toBe('example-value')
    await wrapper.setProps({ open: false })
    expect(wrapper.find('[data-testid="p12-password"]').exists()).toBe(false)
  })

  it('shows why the server refuses a profile', async () => {
    api.downloadIPSecIOSProfile.mockRejectedValue(new Error('HTTP 409: This platform does not support PPK'))
    const wrapper = mountModal()
    await click(wrapper, 'iPhone')
    expect(wrapper.find('[role="alert"]').text()).toBe('This platform does not support PPK')
    expect(files).toEqual([])
  })
})

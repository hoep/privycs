// @vitest-environment jsdom
/**
 * CreateTokenModal — unit tests
 *
 * A self-service enrollment-token form. Real logic under test:
 *  - `open` gates the entire dialog (v-if).
 *  - the Create button is disabled until a label is present / while submitting.
 *  - handleSubmit parses the comma-separated tags string into a trimmed,
 *    empty-filtered array, POSTs via the app-local apiRequest, emits `created`
 *    with the result, fires a success toast, and resets the form.
 *  - a rejected apiRequest fires an error toast and never emits `created`.
 *  - the selected*Label computeds map the numeric form value back to its label.
 *
 * Only app-local modules are mocked (apiRequest, useToast) — both are reset in
 * afterEach. AppListbox is stubbed via mount-scoped global.stubs so the
 * portal-ing Headless dropdown never renders.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
const addToast = vi.fn()

vi.mock('@/config/api.js', () => ({
  apiRequest: (...args) => apiRequest(...args),
}))
vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ addToast }),
}))

import CreateTokenModal from './CreateTokenModal.vue'

const AppListboxStub = {
  name: 'AppListbox',
  props: ['modelValue', 'options'],
  emits: ['update:modelValue'],
  template: '<div class="listbox-stub"></div>',
}

function mountModal(props = {}) {
  return mount(CreateTokenModal, {
    props: { open: true, ...props },
    global: { stubs: { AppListbox: AppListboxStub } },
  })
}

beforeEach(() => {
  apiRequest.mockReset()
  addToast.mockReset()
})

afterEach(() => {
  vi.clearAllMocks()
})

describe('CreateTokenModal', () => {
  it('renders nothing when open is false', () => {
    const wrapper = mountModal({ open: false })
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
  })

  it('renders the dialog when open is true', () => {
    const wrapper = mountModal()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Create Enrollment Token')
  })

  it('disables the create button while the label is empty', () => {
    const wrapper = mountModal()
    const createBtn = wrapper.findAll('button').find((b) => b.text().includes('Create Token'))
    expect(createBtn.attributes('disabled')).toBeDefined()
  })

  it('emits close when the cancel button is clicked', async () => {
    const wrapper = mountModal()
    const cancel = wrapper.findAll('button').find((b) => b.text() === 'Cancel')
    await cancel.trigger('click')
    expect(wrapper.emitted('close')).toBeTruthy()
  })

  it('does not call apiRequest when handleSubmit runs with an empty label', async () => {
    const wrapper = mountModal()
    await wrapper.vm.handleSubmit()
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('parses comma-separated tags into a trimmed, empty-filtered array and POSTs', async () => {
    apiRequest.mockResolvedValue({ id: 'tok-1' })
    const wrapper = mountModal()
    wrapper.vm.form.label = 'NYC Edge'
    wrapper.vm.form.tagsInput = 'production, , edge ,vpn'
    await wrapper.vm.handleSubmit()
    await flushPromises()

    expect(apiRequest).toHaveBeenCalledTimes(1)
    const [url, opts] = apiRequest.mock.calls[0]
    expect(url).toBe('/api/v1/admin/enrollment-tokens')
    expect(opts.method).toBe('POST')
    expect(opts.data.label).toBe('NYC Edge')
    expect(opts.data.tags).toEqual(['production', 'edge', 'vpn'])
  })

  it('emits created with the result and resets the form on success', async () => {
    apiRequest.mockResolvedValue({ id: 'tok-9' })
    const wrapper = mountModal()
    wrapper.vm.form.label = 'Edge'
    wrapper.vm.form.tagsInput = 'a,b'
    await wrapper.vm.handleSubmit()
    await flushPromises()

    expect(wrapper.emitted('created')[0]).toEqual([{ id: 'tok-9' }])
    expect(addToast).toHaveBeenCalledWith('Enrollment token created successfully', 'success')
    // Form reset to defaults.
    expect(wrapper.vm.form.label).toBe('')
    expect(wrapper.vm.form.expiry_hours).toBe(24)
    expect(wrapper.vm.form.max_uses).toBe(1)
  })

  it('fires an error toast and never emits created when the request fails', async () => {
    apiRequest.mockRejectedValue(new Error('boom'))
    const wrapper = mountModal()
    wrapper.vm.form.label = 'Edge'
    await wrapper.vm.handleSubmit()
    await flushPromises()

    expect(addToast).toHaveBeenCalledWith('Failed to create token: boom', 'error')
    expect(wrapper.emitted('created')).toBeFalsy()
    // submitting flag released in finally.
    expect(wrapper.vm.submitting).toBe(false)
  })

  it('maps the selected expiry/max-uses values back to their labels', () => {
    const wrapper = mountModal()
    wrapper.vm.form.expiry_hours = 168
    wrapper.vm.form.max_uses = 100
    expect(wrapper.vm.selectedExpiryLabel).toBe('7 days')
    expect(wrapper.vm.selectedMaxUsesLabel).toBe('Unlimited (100)')
  })
})

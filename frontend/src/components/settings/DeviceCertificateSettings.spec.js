// @vitest-environment jsdom
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import DeviceCertificateSettings from './DeviceCertificateSettings.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...args) => apiRequest(...args) }))
const showToast = vi.fn()
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast }) }))

const NumberInput = {
  name: 'NumberInput',
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template: '<input />'
}

async function mountView() {
  const wrapper = mount(DeviceCertificateSettings, { global: { stubs: { NumberInput } } })
  await flushPromises()
  return wrapper
}

describe('DeviceCertificateSettings.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    showToast.mockReset()
  })

  it('shows the stored validity and saves a changed one', async () => {
    apiRequest.mockResolvedValueOnce({ config: { validity_years: 3 } })
    const wrapper = await mountView()
    const input = wrapper.findComponent(NumberInput)
    expect(input.props('modelValue')).toBe(3)
    expect(wrapper.find('button').attributes('disabled')).toBeDefined()

    apiRequest.mockResolvedValueOnce({ config: { validity_years: 7 } })
    await input.vm.$emit('update:modelValue', 7)
    await wrapper.find('button').trigger('click')
    await flushPromises()
    expect(apiRequest).toHaveBeenLastCalledWith('/api/v1/settings/device-certificates', {
      method: 'PUT', data: { validity_years: 7 }
    })
    expect(showToast.mock.calls.at(-1)[1]).toBe('success')
    expect(wrapper.find('button').attributes('disabled')).toBeDefined()
  })

  it('does not save when the stored value could not be read', async () => {
    apiRequest.mockRejectedValueOnce(new Error('no'))
    const wrapper = await mountView()
    await wrapper.findComponent(NumberInput).vm.$emit('update:modelValue', 7)
    expect(wrapper.find('button').attributes('disabled')).toBeDefined()
    expect(showToast.mock.calls[0][1]).toBe('error')
  })
})

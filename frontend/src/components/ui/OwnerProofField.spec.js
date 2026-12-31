/** OwnerProofField: what an account has to prove itself with. */
import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import OwnerProofField from './OwnerProofField.vue'

async function open(answer) {
  apiRequest.mockImplementation(answer)
  const wrapper = mount(OwnerProofField, { props: { fieldId: 'x' } })
  await flushPromises()
  return wrapper
}
const proof = (wrapper) => wrapper.emitted('update:modelValue').at(-1)[0]

describe('OwnerProofField.vue', () => {
  it('is missing until the password is entered, and again after clear', async () => {
    const wrapper = await open(async () => ({ profile: { password_change_allowed: true } }))
    expect(proof(wrapper)).toBeNull()
    await wrapper.find('#x-password').setValue('my-password')
    expect(proof(wrapper)).toEqual({ current_password: 'my-password' })
    wrapper.vm.clear()
    await flushPromises()
    expect(proof(wrapper)).toBeNull()
  })

  it('asks a directory account with an authenticator app for a code', async () => {
    const wrapper = await open(async () => ({ profile: { password_change_allowed: false, totp_enabled: true } }))
    await wrapper.find('#x-code').setValue('123456')
    expect(proof(wrapper)).toEqual({ code: '123456' })
  })

  it('asks a directory account without one for nothing', async () => {
    const wrapper = await open(async () => ({ profile: { password_change_allowed: false, totp_enabled: false } }))
    expect(wrapper.find('input').exists()).toBe(false)
    expect(proof(wrapper)).toEqual({})
  })

  it('gives no proof when the account could not be loaded', async () => {
    const wrapper = await open(() => Promise.reject(new Error('HTTP 500: down')))
    expect(wrapper.find('[role="alert"]').text()).toContain('down')
    expect(proof(wrapper)).toBeNull()
  })
})

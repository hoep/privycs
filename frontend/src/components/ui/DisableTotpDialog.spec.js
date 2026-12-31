/** DisableTotpDialog: the second factor is only switched off with a proof. */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import DisableTotpDialog from './DisableTotpDialog.vue'

const box = { template: '<div><slot /></div>' }
const stubs = { TransitionRoot: box, TransitionChild: box, Dialog: box, DialogPanel: box, DialogTitle: box }

async function open(passwordHere, answer) {
  apiRequest.mockImplementation((url) => url === '/api/v1/self/profile'
    ? Promise.resolve({ profile: { password_change_allowed: passwordHere, totp_enabled: true } })
    : answer())
  const wrapper = mount(DisableTotpDialog, { props: { show: true }, global: { stubs } })
  await flushPromises()
  return wrapper
}

const sent = () => apiRequest.mock.calls.find(([url]) => url === '/api/v1/user/mfa/totp/disable')

describe('DisableTotpDialog.vue', () => {
  beforeEach(() => {
    apiRequest.mockReset()
  })

  it('sends the password of an account that has one here', async () => {
    const wrapper = await open(true, () => Promise.resolve({ success: true }))
    await wrapper.find('form').trigger('submit')
    expect(sent()).toBeUndefined()
    await wrapper.find('#disable-totp-password').setValue('my-password')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(sent()[1]).toEqual({ method: 'POST', data: { current_password: 'my-password' } })
    expect(wrapper.emitted('disabled')).toHaveLength(1)
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('asks a directory account for a code instead', async () => {
    const wrapper = await open(false, () => Promise.resolve({ success: true }))
    expect(wrapper.find('#disable-totp-password').exists()).toBe(false)
    await wrapper.find('#disable-totp-code').setValue('123456')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(sent()[1].data).toEqual({ code: '123456' })
  })

  it('stays open and shows why it was refused', async () => {
    const wrapper = await open(true, () => Promise.reject(new Error('Current password is incorrect')))
    await wrapper.find('#disable-totp-password').setValue('wrong')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.find('[role="alert"]').text()).toContain('Current password is incorrect')
    expect(wrapper.emitted('disabled')).toBeUndefined()
    expect(wrapper.find('#disable-totp-password').element.value).toBe('')
  })
})

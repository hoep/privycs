// @vitest-environment jsdom
/**
 * MFAChallenge — unit tests
 *
 * Two-factor challenge form with three methods (totp / backup-code / passkey).
 * Real logic under test:
 *  - initializeSelectedMethod priority: preferred > totp > passkey > first.
 *  - canSubmit gate per method (6-digit TOTP, >=6 char backup, always-true
 *    passkey).
 *  - getMethodLabel mapping with a passthrough default.
 *  - handleTOTPInput strips non-digits and auto-submits at 6 digits.
 *  - handleSubmit emits {method, code}; passkey routes to a dummy challenge
 *    code; the submit is blocked while !canSubmit or isLoading.
 *
 * No shared lib is mocked. Heroicons are stubbed via mount-scoped global.stubs.
 */
import { describe, it, expect } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import MFAChallenge from './MFAChallenge.vue'

const iconStub = { template: '<i />' }

function mountChallenge(props = {}) {
  return mount(MFAChallenge, {
    props: { availableMethods: ['totp'], ...props },
    global: { stubs: { ShieldCheckIcon: iconStub, ExclamationTriangleIcon: iconStub } },
  })
}

describe('MFAChallenge', () => {
  it('selects the preferred method when it is available', () => {
    const wrapper = mountChallenge({
      availableMethods: ['totp', 'backup-code', 'passkey'],
      preferredMethod: 'backup-code',
    })
    expect(wrapper.vm.selectedMethod).toBe('backup-code')
  })

  it('falls back to totp when the preferred method is unavailable', () => {
    const wrapper = mountChallenge({
      availableMethods: ['totp', 'passkey'],
      preferredMethod: 'sms',
    })
    expect(wrapper.vm.selectedMethod).toBe('totp')
  })

  it('falls back to passkey then the first method when totp is absent', () => {
    const passkeyFirst = mountChallenge({ availableMethods: ['passkey', 'backup-code'] })
    expect(passkeyFirst.vm.selectedMethod).toBe('passkey')

    const onlyBackup = mountChallenge({ availableMethods: ['backup-code'] })
    expect(onlyBackup.vm.selectedMethod).toBe('backup-code')
  })

  it('maps method ids to human labels with a passthrough default', () => {
    const wrapper = mountChallenge()
    expect(wrapper.vm.getMethodLabel('totp')).toBe('Authenticator App')
    expect(wrapper.vm.getMethodLabel('backup-code')).toBe('Backup Code')
    expect(wrapper.vm.getMethodLabel('passkey')).toBe('Passkey')
    expect(wrapper.vm.getMethodLabel('mystery')).toBe('mystery')
  })

  it('gates canSubmit on a 6-digit TOTP code', async () => {
    const wrapper = mountChallenge({ availableMethods: ['totp'] })
    await flushPromises()
    expect(wrapper.vm.canSubmit).toBe(false)
    const input = wrapper.find('#totp-code')
    await input.setValue('123456')
    expect(wrapper.vm.canSubmit).toBe(true)
  })

  it('strips non-digits and auto-submits TOTP at six digits', async () => {
    const wrapper = mountChallenge({ availableMethods: ['totp'] })
    await flushPromises()
    const input = wrapper.find('#totp-code')
    // jsdom does not honor maxlength on programmatic input; feed exactly the
    // mixed string and assert the filter result.
    input.element.value = '12a3b4c5d6'.slice(0, 6) // '12a3b4'
    await input.trigger('input')
    // Non-digits removed -> '1234' (only 4 digits) so no auto-submit yet.
    expect(wrapper.vm.totpCode).toBe('1234')
    expect(wrapper.emitted('submit')).toBeFalsy()

    input.element.value = '123456'
    await input.trigger('input')
    expect(wrapper.vm.totpCode).toBe('123456')
    expect(wrapper.emitted('submit')[0][0]).toEqual({ method: 'totp', code: '123456' })
  })

  it('requires at least six characters for a backup code', async () => {
    const wrapper = mountChallenge({ availableMethods: ['backup-code'] })
    await flushPromises()
    expect(wrapper.vm.selectedMethod).toBe('backup-code')
    expect(wrapper.vm.canSubmit).toBe(false)
    await wrapper.find('#backup-code').setValue('12345')
    expect(wrapper.vm.canSubmit).toBe(false)
    await wrapper.find('#backup-code').setValue('123456')
    expect(wrapper.vm.canSubmit).toBe(true)
  })

  it('emits a passkey challenge code without requiring manual input', async () => {
    const wrapper = mountChallenge({ availableMethods: ['passkey'] })
    expect(wrapper.vm.canSubmit).toBe(true)
    await wrapper.vm.handleSubmit()
    expect(wrapper.emitted('submit')[0][0]).toEqual({
      method: 'passkey',
      code: 'PASSKEY_MFA_CHALLENGE',
    })
  })

  it('does not emit submit while isLoading is set', async () => {
    const wrapper = mountChallenge({ availableMethods: ['totp'], isLoading: true })
    await flushPromises()
    await wrapper.find('#totp-code').setValue('123456')
    await wrapper.vm.handleSubmit()
    expect(wrapper.emitted('submit')).toBeFalsy()
  })
})

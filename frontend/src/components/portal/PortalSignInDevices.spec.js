// @vitest-environment jsdom
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import PortalSignInDevices from './PortalSignInDevices.vue'

const { apiRequest, passkeyApi } = vi.hoisted(() => ({
  apiRequest: vi.fn(),
  passkeyApi: { listPasskeys: vi.fn(), deletePasskey: vi.fn() }
}))
vi.mock('@/config/api', () => ({ apiRequest }))
vi.mock('@/services/passkeyApi', () => ({ default: passkeyApi }))

const stubs = {
  RouterLink: { template: '<a><slot /></a>' },
  ConfirmationModal: { name: 'ConfirmationModal', props: ['isOpen', 'title', 'message', 'confirmText'], emits: ['confirm', 'cancel'], template: '<div v-if="isOpen" class="ask">{{ title }} {{ message }}</div>' }
}
async function open() {
  const w = mount(PortalSignInDevices, { global: { stubs } })
  await flushPromises()
  return w
}
const buttons = (w) => w.findAll('.revoke')

describe('PortalSignInDevices', () => {
  beforeEach(() => {
    apiRequest.mockReset().mockResolvedValue({ tvs: [{ id: 't1', name: 'Apple TV', linked_at: '2026-06-13T10:00:00Z', last_used_at: null }] })
    passkeyApi.listPasskeys.mockReset().mockResolvedValue({ passkeys: [{ id: 'p1', name: 'My phone', created_at: '2026-06-13T10:00:00Z', last_used: '2026-12-01T10:00:00Z' }] })
    passkeyApi.deletePasskey.mockReset().mockResolvedValue({ success: true })
  })

  it('lists passkeys and TVs', async () => {
    const w = await open()
    expect(w.text()).toContain('My phone')
    expect(w.text()).toContain('Apple TV')
    expect(w.text()).toContain('not used yet')
  })

  it('removes a passkey only after the question', async () => {
    const w = await open()
    await buttons(w)[0].trigger('click')
    expect(w.find('.ask').text()).toContain('My phone')
    expect(passkeyApi.deletePasskey).not.toHaveBeenCalled()
    passkeyApi.listPasskeys.mockResolvedValue({ passkeys: null })
    await w.findComponent({ name: 'ConfirmationModal' }).vm.$emit('confirm')
    await flushPromises()
    expect(passkeyApi.deletePasskey).toHaveBeenCalledWith('p1')
    expect(w.emitted('passkeys-changed')).toHaveLength(1)
    expect(w.text()).toContain('No passkeys yet')
  })

  it('unlinks a TV', async () => {
    const w = await open()
    await buttons(w)[1].trigger('click')
    await w.findComponent({ name: 'ConfirmationModal' }).vm.$emit('confirm')
    await flushPromises()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/self/tvs/t1', { method: 'DELETE' })
  })

  it('says so when a list or a removal fails', async () => {
    passkeyApi.listPasskeys.mockRejectedValue(new Error('down'))
    const w = await open()
    expect(w.text()).toContain('passkeys could not be loaded')
    expect(w.text()).not.toContain('No passkeys yet')
    apiRequest.mockRejectedValue(new Error('refused'))
    await buttons(w)[0].trigger('click')
    await w.findComponent({ name: 'ConfirmationModal' }).vm.$emit('confirm')
    await flushPromises()
    expect(w.text()).toContain('could not be unlinked')
  })
})

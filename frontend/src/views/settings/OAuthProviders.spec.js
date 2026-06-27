// @vitest-environment jsdom
/**
 * OAuthProviders — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loads /api/v1/oauth/providers/config and stores data.providers
 *     when data.success; tolerates failure (keeps [] + toasts error)
 *   - scopesString get/set bridges the array <-> space-joined string
 *   - selectedProviderLabel resolves from providerOptions
 *   - getProviderIconSVG returns a known SVG per provider type + custom fallback
 *   - watch(provider_type) auto-fills providerDefaults only in create mode
 *   - applyDefaultColors copies brand colors for known providers (no-op for custom)
 *   - editProvider / confirmDeleteProvider / closeModal mutate the modal state
 *
 * @/config/api is APP-LOCAL and mocked (allowed). Real useToast. DOMPurify is a
 * real (3rd-party but pure) dep — not mocked. Heavy children (AppColorPicker,
 * AppSlider) stubbed at mount scope. Shared libs not mocked.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import OAuthProviders from './OAuthProviders.vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args)
}))

// ResizeObserver is referenced by floating-ui inside some headless children.
// jsdom lacks it; polyfill with snapshot + restore (no permanent global mutation).
let prevResizeObserver
class TestResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}

async function mountView() {
  const wrapper = mount(OAuthProviders, {
    global: {
      stubs: {
        AppColorPicker: true,
        AppSlider: true,
        Teleport: true
      }
    }
  })
  await flushPromises()
  return wrapper
}

describe('OAuthProviders.vue', () => {
  beforeEach(() => {
    prevResizeObserver = globalThis.ResizeObserver
    globalThis.ResizeObserver = TestResizeObserver
    apiRequest.mockReset()
    apiRequest.mockResolvedValue({
      success: true,
      providers: [
        { id: 'p1', name: 'Google', provider_type: 'google', enabled: true },
        { id: 'p2', name: 'GitHub', provider_type: 'github', enabled: false }
      ]
    })
  })

  afterEach(() => {
    globalThis.ResizeObserver = prevResizeObserver
    vi.clearAllMocks()
  })

  it('loads providers on mount and stores them', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/oauth/providers/config')
    expect(wrapper.vm.providers).toHaveLength(2)
    expect(wrapper.vm.providers[0].id).toBe('p1')
  })

  it('tolerates a failed providers fetch without throwing', async () => {
    apiRequest.mockReset()
    apiRequest.mockRejectedValueOnce(new Error('boom'))
    const wrapper = await mountView()
    expect(wrapper.vm.providers).toEqual([])
  })

  it('scopesString get/set bridges array and space-joined string', async () => {
    const wrapper = await mountView()
    wrapper.vm.providerForm.scopes = ['openid', 'email', 'profile']
    await flushPromises()
    expect(wrapper.vm.scopesString).toBe('openid email profile')
    wrapper.vm.scopesString = 'a  b c'
    await flushPromises()
    expect(wrapper.vm.providerForm.scopes).toEqual(['a', 'b', 'c'])
  })

  it('selectedProviderLabel resolves from the static option list', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.selectedProviderLabel).toBe('Select provider type')
    wrapper.vm.providerForm.provider_type = 'gitlab'
    await flushPromises()
    expect(wrapper.vm.selectedProviderLabel).toBe('GitLab')
  })

  it('getProviderIconSVG returns a github svg and a custom fallback', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.getProviderIconSVG('github')).toContain('<svg')
    expect(wrapper.vm.getProviderIconSVG('github')).toContain('viewBox="0 0 24 24"')
    // unknown type uses the custom 20x20 fallback
    expect(wrapper.vm.getProviderIconSVG('nope')).toContain('viewBox="0 0 20 20"')
  })

  it('selecting a provider type in create mode auto-fills defaults', async () => {
    const wrapper = await mountView()
    wrapper.vm.isEditMode = false
    wrapper.vm.providerForm.provider_type = 'google'
    await flushPromises()
    expect(wrapper.vm.providerForm.auth_url).toBe('https://accounts.google.com/o/oauth2/v2/auth')
    expect(wrapper.vm.providerForm.scopes).toEqual(['openid', 'email', 'profile'])
  })

  it('applyDefaultColors copies brand colors for known providers, no-op for custom', async () => {
    const wrapper = await mountView()
    wrapper.vm.providerForm.provider_type = 'discord'
    await flushPromises()
    wrapper.vm.providerForm.button_color = '#000000'
    wrapper.vm.applyDefaultColors()
    expect(wrapper.vm.providerForm.button_color).toBe('#5865F2')

    wrapper.vm.providerForm.provider_type = 'custom'
    wrapper.vm.providerForm.button_color = '#123456'
    wrapper.vm.applyDefaultColors()
    expect(wrapper.vm.providerForm.button_color).toBe('#123456')
  })

  it('editProvider / confirmDeleteProvider / closeModal manage modal state', async () => {
    const wrapper = await mountView()
    wrapper.vm.editProvider({ id: 'p1', name: 'Google', provider_type: 'google', scopes: ['email'] })
    expect(wrapper.vm.isEditMode).toBe(true)
    expect(wrapper.vm.showEditModal).toBe(true)
    expect(wrapper.vm.providerForm.id).toBe('p1')

    wrapper.vm.confirmDeleteProvider({ id: 'p2', name: 'GitHub' })
    expect(wrapper.vm.showDeleteModal).toBe(true)
    expect(wrapper.vm.providerToDelete.id).toBe('p2')

    wrapper.vm.closeModal()
    expect(wrapper.vm.showCreateModal).toBe(false)
    expect(wrapper.vm.showEditModal).toBe(false)
    expect(wrapper.vm.isEditMode).toBe(false)
  })
})

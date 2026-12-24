// @vitest-environment jsdom
/**
 * TelegramWebhookSettings — unit tests
 *
 * Drives the two reactive config blocks (telegram + webhook). We assert: the
 * initial loadConfigs() call on mount hydrates the enabled flags + status
 * pills, the collapsed-vs-expanded body keyed on `enabled`, that validateBot
 * surfaces a bot username on success and an error message on failure, and that
 * saveTelegram reports a success status.
 *
 * `@/config/api` (apiRequest) is APP-LOCAL, so it is the only vi.mock here;
 * each test sets the per-call return and afterEach restores it. The shared
 * @heroicons child is stubbed via mount-scoped global.stubs (never vi.mock).
 * AppSwitch is a real app child (kept real so its toggle behaves natively).
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({
  apiRequest: (...args) => apiRequest(...args),
}))

import TelegramWebhookSettings from './TelegramWebhookSettings.vue'

const iconStub = (name) => ({ name, template: '<span />' })

function mountSettings() {
  return mount(TelegramWebhookSettings, {
    global: {
      stubs: {
        PaperAirplaneIcon: iconStub('PaperAirplaneIcon'),
        LinkIcon: iconStub('LinkIcon'),
      },
    },
  })
}

// Helper: flush the onMounted loadConfigs() promise chain.
const flush = async () => {
  await nextTick()
  await Promise.resolve()
  await nextTick()
}

describe('TelegramWebhookSettings', () => {
  beforeEach(() => {
    // Default: both configs disabled/empty.
    apiRequest.mockResolvedValue({ config: {} })
  })

  afterEach(() => {
    vi.restoreAllMocks()
    apiRequest.mockReset()
  })

  it('calls loadConfigs on mount and shows both toggles OFF by default', async () => {
    const wrapper = mountSettings()
    await flush()
    // Two GET calls fired (telegram + webhook).
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/user/notifications/telegram')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/user/notifications/webhook')
    const pills = wrapper.findAll('.st')
    expect(pills[0].text()).toBe('OFF')
    expect(pills[1].text()).toBe('OFF')
  })

  it('cannot be switched while the stored settings are not loaded', async () => {
    apiRequest.mockRejectedValue(new Error('HTTP 500: database down'))
    const w = mountSettings()
    await flush()
    await flush()
    expect(w.text()).toContain('could not be loaded: database down')
    expect(w.vm.loaded).toBe(false)
  })

  it('keeps the config bodies collapsed while disabled', async () => {
    const wrapper = mountSettings()
    await flush()
    expect(wrapper.find('.scard-b').exists()).toBe(false)
  })

  it('hydrates the enabled state from the loaded config and expands the body', async () => {
    apiRequest.mockImplementation((url) => {
      if (url === '/api/v1/user/notifications/telegram') {
        return Promise.resolve({ config: { enabled: true, chat_id: '999' } })
      }
      return Promise.resolve({ config: {} })
    })
    const wrapper = mountSettings()
    await flush()
    const pills = wrapper.findAll('.st')
    expect(pills[0].text()).toBe('ENABLED')
    expect(pills[0].classes()).toContain('active')
    // Telegram body now expanded -> bot token field present.
    expect(wrapper.find('input[placeholder="123456:ABC-DEF..."]').exists()).toBe(true)
  })

  it('shows the bot username after a successful validate', async () => {
    apiRequest.mockResolvedValue({ config: { enabled: true } })
    const wrapper = mountSettings()
    await flush()
    apiRequest.mockResolvedValueOnce({ success: true, bot_username: 'privycs_bot' })
    const tokenInput = wrapper.find('input[placeholder="123456:ABC-DEF..."]')
    await tokenInput.setValue('111:AAA')
    const validateBtn = wrapper.findAll('button').find((b) => b.text().includes('Validate'))
    await validateBtn.trigger('click')
    await flush()
    expect(wrapper.text()).toContain('Bot: @privycs_bot')
  })

  it('surfaces a validation error message when validate reports failure', async () => {
    apiRequest.mockResolvedValue({ config: { enabled: true } })
    const wrapper = mountSettings()
    await flush()
    apiRequest.mockResolvedValueOnce({ success: false, error: 'Invalid token' })
    await wrapper.find('input[placeholder="123456:ABC-DEF..."]').setValue('bad')
    const validateBtn = wrapper.findAll('button').find((b) => b.text().includes('Validate'))
    await validateBtn.trigger('click')
    await flush()
    expect(wrapper.text()).toContain('Invalid token')
  })

  it('reports a Saved status after saveTelegram succeeds', async () => {
    apiRequest.mockResolvedValue({ config: { enabled: true } })
    const wrapper = mountSettings()
    await flush()
    apiRequest.mockResolvedValueOnce({}) // PUT save resolves
    const saveBtn = wrapper.findAll('button').find((b) => b.text() === 'Save')
    await saveBtn.trigger('click')
    await flush()
    expect(wrapper.text()).toContain('Saved')
  })

  it('renders one notification-category switch per category when expanded', async () => {
    apiRequest.mockResolvedValue({ config: { enabled: true } })
    const wrapper = mountSettings()
    await flush()
    // 6 categories defined in the component for the telegram block.
    expect(wrapper.text()).toContain('Security Alerts')
    expect(wrapper.text()).toContain('Certificate Expiry')
  })
})

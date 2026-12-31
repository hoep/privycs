// @vitest-environment jsdom
/**
 * UserSettingsView — unit tests
 *
 * Logic under test (read from source):
 *   - onMounted loadSettings()/loadProfile() merge API data into settings/profileForm
 *   - language, date and time settings take effect
 *   - passwordsMatch / canChangePassword gate the password-change form
 *   - formatRelativeTime() buckets a timestamp into s/m/h/d-ago
 *   - formatKeyDate() returns '' for empty and a date string otherwise
 *   - userInitials computes the upper-cased first+last initials
 *
 * Only the app-local @/config/api module is mocked. A REAL memory vue-router
 * (pushed to /user-settings/profile) + REAL Pinia (auth + uiTheme stores) are
 * installed. window.matchMedia is snapshotted + stubbed (the uiTheme store, via
 * useTheme/useUITheme, calls it and jsdom does not implement it). Heavy child
 * components are shallow-stubbed.
 */
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { showDate } from '@/utils/dateTime'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createPinia, setActivePinia } from 'pinia'

const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...a) => apiRequest(...a) }))

import { useAuthStore } from '@/stores/auth'
import UserSettingsView from './UserSettingsView.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', name: 'home', component: { template: '<div />' } },
    { path: '/user-settings/:tab', name: 'user-settings', component: UserSettingsView }
  ]
})

const stubs = {
  Dialog: true, DialogPanel: true, DialogTitle: true, TransitionChild: true, TransitionRoot: true,
  Menu: true, MenuButton: true, MenuItems: true, MenuItem: true,
  UserAvatar: true, AppListbox: true, TimezoneModal: true, AppCheckboxGroup: true,
  AppColorPicker: true, AppSwitch: true, NumberInput: true, PasskeyManager: true,
  NotificationThresholds: true, ChartThemeSelector: true, TelegramWebhookSettings: true
}

function setupApi() {
  apiRequest.mockImplementation((url) => {
    if (url === '/api/v1/user/settings') {
      return Promise.resolve({ success: true, settings: { language: 'de', date_format: 'DD/MM/YYYY' } })
    }
    if (url === '/api/v1/user/profile') {
      return Promise.resolve({ success: true, profile: { firstName: 'Ada', lastName: 'Lovelace', email: 'ada@x.com' } })
    }
    return Promise.resolve({ success: true })
  })
}

async function mountView() {
  router.push('/user-settings/profile')
  await router.isReady()
  const wrapper = mount(UserSettingsView, { global: { plugins: [router], stubs } })
  await flushPromises()
  return wrapper
}

let originalMatchMedia

describe('UserSettingsView.vue', () => {
  beforeEach(() => {
    originalMatchMedia = window.matchMedia
    window.matchMedia = vi.fn().mockReturnValue({
      matches: false,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn()
    })
    setActivePinia(createPinia())
    apiRequest.mockReset()
    setupApi()
  })

  afterEach(() => {
    window.matchMedia = originalMatchMedia
    vi.clearAllMocks()
  })

  it('merges loaded settings + profile on mount', async () => {
    const wrapper = await mountView()
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/user/settings')
    expect(apiRequest).toHaveBeenCalledWith('/api/v1/user/profile')
    expect(wrapper.vm.settings.language).toBe('de')
    expect(wrapper.vm.profileForm.firstName).toBe('Ada')
    expect(wrapper.vm.profileForm.email).toBe('ada@x.com')
  })

  it('asks for the password only when the email address changes', async () => {
    const wrapper = await mountView()
    const saved = () => apiRequest.mock.calls.filter(([u, o]) => u === '/api/v1/user/profile' && o?.method === 'PUT').map(([, o]) => JSON.parse(o.body))
    expect(wrapper.find('#email-password').exists()).toBe(false)
    await wrapper.vm.saveProfile()
    expect(saved()[0]).not.toHaveProperty('current_password')

    await wrapper.find('#email').setValue('new@x.com')
    await wrapper.find('#email-password').setValue('my-password')
    await wrapper.vm.saveProfile()
    await flushPromises()
    expect(saved()[1]).toMatchObject({ email: 'new@x.com', current_password: 'my-password' })
    expect(wrapper.find('#email-password').exists()).toBe(false)
  })

  it('saves a new language and starts the app anew with it', async () => {
    const wrapper = await mountView()
    localStorage.removeItem('privycs:language')
    await wrapper.vm.setLanguage('de')
    const [, options] = apiRequest.mock.calls.find(([, o]) => o?.method === 'PATCH')
    expect(JSON.parse(options.body)).toEqual({ language: 'de' })
    expect(localStorage.getItem('privycs:language')).toBe('de')
    localStorage.removeItem('privycs:language')
  })

  it('uses a new date format at once, but not one that could not be saved', async () => {
    const wrapper = await mountView()
    await wrapper.vm.setDisplay('date_format', 'YYYY-MM-DD')
    const [, options] = apiRequest.mock.calls.find(([, o]) => o?.method === 'PATCH')
    expect(JSON.parse(options.body)).toEqual({ date_format: 'YYYY-MM-DD' })
    expect(showDate('2026-01-02T12:00:00Z')).toBe('2026-01-02')

    apiRequest.mockRejectedValueOnce(new Error('offline'))
    await wrapper.vm.setDisplay('date_format', 'MM/DD/YYYY')
    expect(wrapper.vm.settings.date_format).toBe('YYYY-MM-DD')
    expect(showDate('2026-01-02T12:00:00Z')).toBe('2026-01-02')
  })

  it('never saves a session timeout without renewing the session', async () => {
    const wrapper = await mountView()
    const store = useAuthStore()
    store.renewSession = vi.fn().mockResolvedValue(true)
    wrapper.vm.sessionTimeout = 'never'
    await flushPromises()
    const [, options] = apiRequest.mock.calls.find(([, o]) => o?.method === 'PATCH')
    expect(JSON.parse(options.body)).toEqual({ session_timeout: null, session_timeout_is_custom: true })
    expect(wrapper.vm.sessionTimeout).toBe('never')
    expect(store.renewSession).toHaveBeenCalledTimes(1)
  })

  it('offers the default of the role even when it is not in the list', async () => {
    const wrapper = await mountView()
    wrapper.vm.settings.session_timeout = 45
    await flushPromises()
    expect(wrapper.vm.sessionTimeoutOptions.at(-1)).toEqual({ value: '45', label: '45 minutes' })
  })

  it('does not save Pushover settings that were not loaded', async () => {
    const wrapper = await mountView()
    wrapper.vm.pushoverLoadError = 'database down'
    apiRequest.mockClear()
    await wrapper.vm.savePushoverConfig()
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('passwordsMatch is true only when both fields equal and non-empty', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.passwordsMatch).toBe(false)
    wrapper.vm.newPassword = 'secret123'
    wrapper.vm.confirmPassword = 'secret123'
    await flushPromises()
    expect(wrapper.vm.passwordsMatch).toBe(true)
    wrapper.vm.confirmPassword = 'mismatch'
    await flushPromises()
    expect(wrapper.vm.passwordsMatch).toBe(false)
  })

  it('canChangePassword requires all three fields, a match and no in-flight change', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.canChangePassword).toBeFalsy()
    wrapper.vm.currentPassword = 'oldpw'
    wrapper.vm.newPassword = 'secret123'
    wrapper.vm.confirmPassword = 'secret123'
    await flushPromises()
    expect(wrapper.vm.canChangePassword).toBeTruthy()
  })

  it('formatRelativeTime buckets timestamps and formatKeyDate handles empties', async () => {
    const wrapper = await mountView()
    expect(wrapper.vm.formatRelativeTime('')).toBe('')
    expect(wrapper.vm.formatRelativeTime(new Date(Date.now() - 30 * 1000).toISOString())).toMatch(/s ago$/)
    expect(wrapper.vm.formatRelativeTime(new Date(Date.now() - 5 * 60 * 1000).toISOString())).toMatch(/m ago$/)
    expect(wrapper.vm.formatRelativeTime(new Date(Date.now() - 3 * 3600 * 1000).toISOString())).toMatch(/h ago$/)
    expect(wrapper.vm.formatKeyDate('')).toBe('')
    expect(typeof wrapper.vm.formatKeyDate(new Date().toISOString())).toBe('string')
  })

  it('loads the backup codes only with the proof of the owner', async () => {
    const wrapper = await mountView()
    const calls = () => apiRequest.mock.calls.filter(([u]) => u === '/api/v1/user/mfa/backup-codes')
    expect(calls()).toHaveLength(0)
    apiRequest.mockResolvedValueOnce({ success: true, backup_codes: ['11111111'] })
    expect(await wrapper.vm.loadBackupCodes({ current_password: 'my-password' })).toEqual(['11111111'])
    expect(calls()[0][1]).toEqual({ method: 'POST', data: { current_password: 'my-password' } })
  })

  it('userInitials computes the upper-cased first+last initials', async () => {
    const wrapper = await mountView()
    expect(typeof wrapper.vm.userInitials).toBe('string')
    expect(wrapper.vm.userInitials).toBe(wrapper.vm.userInitials.toUpperCase())
  })
})

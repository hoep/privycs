// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

// The chartTheme store touches a few collaborators at module/store level that
// have nothing to do with the pure logic under test, so we mock them out:
//  - @/config/api      -> apiRequest (server sync; happy/fail branches)
//  - @/utils/colorPalette -> applyPaletteToCssVars (CSS var writes)
//  - @/utils/echarts-theme -> registerDynamicTheme (ECharts registration)
// The import paths MUST match the specifiers used inside chartTheme.js.
vi.mock('@/config/api', () => ({ apiRequest: vi.fn() }))
vi.mock('@/utils/colorPalette', () => ({ applyPaletteToCssVars: vi.fn() }))
vi.mock('@/utils/echarts-theme', () => ({ registerDynamicTheme: vi.fn() }))

import { apiRequest } from '@/config/api'
import { applyPaletteToCssVars } from '@/utils/colorPalette'
import { registerDynamicTheme } from '@/utils/echarts-theme'
import { useChartThemeStore, CHART_THEMES } from './chartTheme'

const STORAGE_KEY = 'privycs-chart-theme'
const USER_THEMES_KEY = 'privycs-user-themes'
const CUSTOM_COLORS_KEY = 'privycs-custom-colors'

describe('chartTheme store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    localStorage.clear()
    // Guard now reads the csrf-token cookie; clear it so a prior test's cookie
    // does not leak into the 'no auth' skip test.
    document.cookie = 'csrf-token=; expires=Thu, 01 Jan 1970 00:00:00 GMT; path=/'
    // Remove any user-created themes that previous tests injected into the
    // shared CHART_THEMES module singleton, so each test sees a clean catalog.
    Object.keys(CHART_THEMES).forEach((id) => {
      if (CHART_THEMES[id]?.isUserCreated) delete CHART_THEMES[id]
    })
    document.documentElement.classList.remove('dark')
    apiRequest.mockResolvedValue({ success: true, settings: {} })
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  describe('CHART_THEMES catalog (exported constant)', () => {
    it('exposes the privycs default with six brand colors', () => {
      expect(CHART_THEMES.privycs).toBeDefined()
      expect(CHART_THEMES.privycs.colors).toHaveLength(6)
      expect(CHART_THEMES.privycs.semantic.primary).toBe(0)
    })

    it('every built-in theme defines all six semantic role indices', () => {
      const roles = ['primary', 'secondary', 'success', 'error', 'warning', 'info']
      Object.values(CHART_THEMES).forEach((theme) => {
        if (theme.isUserCreated) return
        roles.forEach((r) => {
          expect(typeof theme.semantic[r]).toBe('number')
          expect(theme.colors[theme.semantic[r]]).toBeTruthy()
        })
      })
    })
  })

  describe('initial active theme', () => {
    it('defaults to privycs when no valid saved theme exists', () => {
      const store = useChartThemeStore()
      expect(store.activeThemeId).toBe('privycs')
      expect(store.activeTheme).toBe(CHART_THEMES.privycs)
    })

    it('restores a valid saved theme from localStorage', () => {
      localStorage.setItem(STORAGE_KEY, 'macarons')
      const store = useChartThemeStore()
      expect(store.activeThemeId).toBe('macarons')
    })

    it('ignores an unknown saved theme and falls back to privycs', () => {
      localStorage.setItem(STORAGE_KEY, 'does-not-exist')
      const store = useChartThemeStore()
      expect(store.activeThemeId).toBe('privycs')
    })
  })

  describe('semanticColors getter', () => {
    it('maps the active theme indices to concrete hex colors', () => {
      const store = useChartThemeStore()
      const t = CHART_THEMES.privycs
      expect(store.semanticColors.primary).toBe(t.colors[t.semantic.primary])
      expect(store.semanticColors.error).toBe(t.colors[t.semantic.error])
    })
  })

  describe('currentThemeName getter', () => {
    it('appends -dark suffix only when dark mode is active', () => {
      const store = useChartThemeStore()
      expect(store.currentThemeName).toBe('privycs')
      store.isDarkMode = true
      expect(store.currentThemeName).toBe('privycs-dark')
    })
  })

  describe('setTheme', () => {
    it('switches theme, persists to localStorage and syncs to server', () => {
      const store = useChartThemeStore()
      store.setTheme('roma')
      expect(store.activeThemeId).toBe('roma')
      expect(localStorage.getItem(STORAGE_KEY)).toBe('roma')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/user/settings', expect.objectContaining({ method: 'PATCH' }))
    })

    it('does not sync to server when skipServerSync is true', () => {
      const store = useChartThemeStore()
      store.setTheme('shine', true)
      expect(store.activeThemeId).toBe('shine')
      expect(apiRequest).not.toHaveBeenCalled()
    })

    it('ignores an unknown theme id', () => {
      const store = useChartThemeStore()
      store.setTheme('bogus-theme')
      expect(store.activeThemeId).toBe('privycs')
    })

    it('swallows server-sync failures (localStorage still updated)', async () => {
      apiRequest.mockRejectedValueOnce(new Error('offline'))
      const store = useChartThemeStore()
      store.setTheme('vintage')
      expect(localStorage.getItem(STORAGE_KEY)).toBe('vintage')
      // saveThemeToServer awaits internally; flush the microtask queue.
      await Promise.resolve()
      expect(store.activeThemeId).toBe('vintage')
    })
  })

  describe('nextTheme', () => {
    it('advances to the next catalog theme and wraps around', () => {
      const store = useChartThemeStore()
      const ids = Object.keys(CHART_THEMES)
      const startIndex = ids.indexOf(store.activeThemeId)
      store.nextTheme()
      expect(store.activeThemeId).toBe(ids[(startIndex + 1) % ids.length])
    })
  })

  describe('getSemanticColor', () => {
    it('returns the requested role color', () => {
      const store = useChartThemeStore()
      expect(store.getSemanticColor('primary')).toBe(store.semanticColors.primary)
    })

    it('falls back to indigo for an unknown role', () => {
      const store = useChartThemeStore()
      expect(store.getSemanticColor('nonsense')).toBe('#6366f1')
    })
  })

  describe('getAllThemes', () => {
    it('returns every theme object in the catalog', () => {
      const store = useChartThemeStore()
      expect(store.getAllThemes().length).toBe(Object.keys(CHART_THEMES).length)
    })
  })

  describe('custom colors', () => {
    it('setCustomColor rejects an invalid color name', () => {
      const store = useChartThemeStore()
      const before = store.getCustomColors()
      store.setCustomColor('not-a-role', '#123456')
      expect(store.getCustomColors()).toEqual(before)
    })

    it('setCustomColor updates one role and persists it', () => {
      const store = useChartThemeStore()
      store.setCustomColor('primary', '#abcdef')
      expect(store.getCustomColors().primary).toBe('#abcdef')
      const persisted = JSON.parse(localStorage.getItem(CUSTOM_COLORS_KEY))
      expect(persisted.primary).toBe('#abcdef')
    })

    it('setCustomColors writes only known roles', () => {
      const store = useChartThemeStore()
      store.setCustomColors({ primary: '#111111', warning: '#222222', junk: '#333333' })
      const cc = store.getCustomColors()
      expect(cc.primary).toBe('#111111')
      expect(cc.warning).toBe('#222222')
      expect(cc.junk).toBeUndefined()
    })

    it('resetCustomColors restores the indigo defaults', () => {
      const store = useChartThemeStore()
      store.setCustomColor('primary', '#000000')
      store.resetCustomColors()
      expect(store.getCustomColors().primary).toBe('#6366f1')
    })

    it('applies CSS vars only while the custom theme is active', () => {
      const store = useChartThemeStore()
      applyPaletteToCssVars.mockClear()
      store.setCustomColor('primary', '#aaaaaa') // privycs active -> no apply
      expect(applyPaletteToCssVars).not.toHaveBeenCalled()

      store.setTheme('custom', true)
      applyPaletteToCssVars.mockClear()
      store.setCustomColor('secondary', '#bbbbbb') // custom active -> apply
      expect(applyPaletteToCssVars).toHaveBeenCalled()
    })
  })

  describe('user themes', () => {
    it('createTheme registers, persists, activates and returns the new theme', () => {
      vi.useFakeTimers()
      const store = useChartThemeStore()
      const theme = store.createTheme('My Theme', { primary: '#101010' }, 'desc')
      expect(theme.isUserCreated).toBe(true)
      expect(theme.colors[0]).toBe('#101010')
      expect(store.activeThemeId).toBe(theme.id)
      expect(registerDynamicTheme).toHaveBeenCalledWith(theme.id, theme.colors)
      const saved = JSON.parse(localStorage.getItem(USER_THEMES_KEY))
      expect(saved[theme.id]).toBeDefined()
    })

    it('isUserTheme distinguishes user from built-in themes', () => {
      const store = useChartThemeStore()
      const theme = store.createTheme('Mine', {})
      expect(store.isUserTheme(theme.id)).toBe(true)
      expect(store.isUserTheme('privycs')).toBe(false)
    })

    it('getUserThemes lists only user-created themes', () => {
      const store = useChartThemeStore()
      const theme = store.createTheme('Solo', {})
      const userThemes = store.getUserThemes()
      expect(userThemes).toHaveLength(1)
      expect(userThemes[0].id).toBe(theme.id)
    })

    it('updateUserTheme refuses to mutate a built-in theme', () => {
      const store = useChartThemeStore()
      expect(store.updateUserTheme('privycs', { name: 'hacked' })).toBe(false)
    })

    it('updateUserTheme edits name/colors of a user theme', () => {
      const store = useChartThemeStore()
      const theme = store.createTheme('Editable', { primary: '#010101' })
      const ok = store.updateUserTheme(theme.id, { name: 'Renamed', colors: { primary: '#020202' } })
      expect(ok).toBe(true)
      expect(CHART_THEMES[theme.id].name).toBe('Renamed')
      expect(CHART_THEMES[theme.id].colors[0]).toBe('#020202')
    })

    it('deleteUserTheme refuses to delete a built-in theme', () => {
      const store = useChartThemeStore()
      expect(store.deleteUserTheme('privycs')).toBe(false)
      expect(CHART_THEMES.privycs).toBeDefined()
    })

    it('deleteUserTheme removes a user theme and resets active when needed', () => {
      const store = useChartThemeStore()
      const theme = store.createTheme('Doomed', {}) // becomes active
      expect(store.deleteUserTheme(theme.id)).toBe(true)
      expect(CHART_THEMES[theme.id]).toBeUndefined()
      expect(store.activeThemeId).toBe('privycs')
    })
  })

  describe('updateDarkMode', () => {
    it('reads the dark class off the document root', () => {
      const store = useChartThemeStore()
      document.documentElement.classList.add('dark')
      store.updateDarkMode()
      expect(store.isDarkMode).toBe(true)
      document.documentElement.classList.remove('dark')
      store.updateDarkMode()
      expect(store.isDarkMode).toBe(false)
    })
  })

  describe('syncFromServer', () => {
    it('applies a server-provided theme preference', async () => {
      apiRequest.mockResolvedValueOnce({ success: true, settings: { color_theme: 'walden' } })
      document.cookie = 'csrf-token=test'
      const store = useChartThemeStore()
      await store.syncFromServer()
      expect(store.activeThemeId).toBe('walden')
    })

    it('skips the server call entirely on the logged-out login page', async () => {
      const store = useChartThemeStore()
      apiRequest.mockClear()
      const orig = window.location
      Object.defineProperty(window, 'location', { configurable: true, value: new URL('http://localhost/login') })
      await store.syncFromServer()
      Object.defineProperty(window, 'location', { configurable: true, value: orig })
      expect(apiRequest).not.toHaveBeenCalled()
    })

    it('swallows a server error without throwing', async () => {
      document.cookie = 'csrf-token=test'
      apiRequest.mockRejectedValueOnce(new Error('boom'))
      const store = useChartThemeStore()
      await expect(store.syncFromServer()).resolves.toBeUndefined()
    })
  })
})

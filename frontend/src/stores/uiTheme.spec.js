// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

// Mock the server-sync collaborator. apiRequest is the only external call the
// store makes; everything else is local state + CSS-var writes on the (jsdom)
// document. The path must match the specifier used in uiTheme.js.
vi.mock('@/config/api', () => ({ apiRequest: vi.fn() }))

import { apiRequest } from '@/config/api'
import { useUIThemeStore, UI_THEMES, FONT_OPTIONS } from './uiTheme'

const STORAGE_KEY_DARK = 'privycs-ui-theme-dark'
const STORAGE_KEY_LIGHT = 'privycs-ui-theme-light'
const ACTIVE_MODE_KEY = 'privycs-ui-mode'
const CUSTOM_COLORS_KEY = 'privycs-ui-custom-colors'
const FONT_SANS_KEY = 'privycs-font-sans'
const FONT_MONO_KEY = 'privycs-font-mono'
const USER_UI_THEMES_KEY = 'privycs-user-ui-themes'

// jsdom does not implement matchMedia; the store registers a listener on it at
// creation time. Provide a minimal non-matching stub.
function stubMatchMedia (matches = false) {
  window.matchMedia = vi.fn().mockImplementation((query) => ({
    matches,
    media: query,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    addListener: vi.fn(),
    removeListener: vi.fn(),
    dispatchEvent: vi.fn()
  }))
}

describe('uiTheme store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    localStorage.clear()
    stubMatchMedia(false)
    // Purge user-created themes from the shared UI_THEMES singleton.
    Object.keys(UI_THEMES).forEach((id) => {
      if (UI_THEMES[id]?.isUserCreated) delete UI_THEMES[id]
    })
    document.documentElement.classList.remove('dark')
    apiRequest.mockResolvedValue({ success: true, settings: {} })
  })

  describe('FONT_OPTIONS catalog (exported constant)', () => {
    it('exposes sans and mono lists with inter/firacode as defaults', () => {
      expect(FONT_OPTIONS.sans[0].id).toBe('inter')
      expect(FONT_OPTIONS.mono[0].id).toBe('firacode')
      FONT_OPTIONS.sans.forEach((f) => expect(f.value).toContain('sans-serif'))
      FONT_OPTIONS.mono.forEach((f) => expect(f.value).toContain('monospace'))
    })
  })

  describe('UI_THEMES catalog', () => {
    it('contains the privycs dark/light presets tagged by mode', () => {
      expect(UI_THEMES['privycs-dark'].mode).toBe('dark')
      expect(UI_THEMES['privycs-light'].mode).toBe('light')
    })
  })

  describe('initial state', () => {
    it('defaults to dark mode and privycs themes', () => {
      const store = useUIThemeStore()
      expect(store.activeMode).toBe('dark')
      expect(store.effectiveMode).toBe('dark')
      expect(store.activeThemeId).toBe('privycs-dark')
    })

    it('restores saved theme/mode from localStorage', () => {
      localStorage.setItem(ACTIVE_MODE_KEY, 'light')
      localStorage.setItem(STORAGE_KEY_LIGHT, 'privycs-light')
      const store = useUIThemeStore()
      expect(store.activeMode).toBe('light')
      expect(store.activeThemeId).toBe('privycs-light')
    })
  })

  describe('effectiveMode with system preference', () => {
    it('resolves system mode via matchMedia (prefers dark)', () => {
      localStorage.setItem(ACTIVE_MODE_KEY, 'system')
      stubMatchMedia(true)
      const store = useUIThemeStore()
      expect(store.effectiveMode).toBe('dark')
    })

    it('resolves system mode to light when matchMedia does not match', () => {
      localStorage.setItem(ACTIVE_MODE_KEY, 'system')
      stubMatchMedia(false)
      const store = useUIThemeStore()
      expect(store.effectiveMode).toBe('light')
    })
  })

  describe('font value getters', () => {
    it('returns the configured font value', () => {
      const store = useUIThemeStore()
      expect(store.fontSansValue).toBe(FONT_OPTIONS.sans[0].value)
      expect(store.fontMonoValue).toBe(FONT_OPTIONS.mono[0].value)
    })

    it('restores a saved font selection', () => {
      localStorage.setItem(FONT_SANS_KEY, 'roboto')
      const store = useUIThemeStore()
      const roboto = FONT_OPTIONS.sans.find((f) => f.id === 'roboto')
      expect(store.fontSansValue).toBe(roboto.value)
    })
  })

  describe('setMode', () => {
    it('accepts a valid mode, persists it and syncs to server', () => {
      const store = useUIThemeStore()
      apiRequest.mockClear()
      store.setMode('light')
      expect(store.activeMode).toBe('light')
      expect(localStorage.getItem(ACTIVE_MODE_KEY)).toBe('light')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/user/settings', expect.objectContaining({ method: 'PATCH' }))
    })

    it('ignores an invalid mode', () => {
      const store = useUIThemeStore()
      store.setMode('rainbow')
      expect(store.activeMode).toBe('dark')
    })

    it('skips server sync when requested', () => {
      const store = useUIThemeStore()
      apiRequest.mockClear()
      store.setMode('light', true)
      expect(apiRequest).not.toHaveBeenCalled()
    })
  })

  describe('setTheme / setDarkTheme / setLightTheme', () => {
    it('sets the dark theme id and clears custom colors', () => {
      const store = useUIThemeStore()
      store.setCustomColor('card', '#123456')
      expect(Object.keys(store.customColors)).toContain('card')
      store.setDarkTheme('privycs-dark', true)
      expect(store.darkThemeId).toBe('privycs-dark')
      expect(localStorage.getItem(STORAGE_KEY_DARK)).toBe('privycs-dark')
      expect(store.customColors).toEqual({})
      expect(localStorage.getItem(CUSTOM_COLORS_KEY)).toBeNull()
    })

    it('setLightTheme targets the light slot', () => {
      const store = useUIThemeStore()
      store.setLightTheme('privycs-light', true)
      expect(store.lightThemeId).toBe('privycs-light')
      expect(localStorage.getItem(STORAGE_KEY_LIGHT)).toBe('privycs-light')
    })

    it('ignores an unknown theme id', () => {
      const store = useUIThemeStore()
      const before = store.darkThemeId
      store.setTheme('nope', null, true)
      expect(store.darkThemeId).toBe(before)
    })
  })

  describe('custom colors', () => {
    it('setCustomColor stores a single override and persists it', () => {
      const store = useUIThemeStore()
      store.setCustomColor('border', '#abcdef')
      expect(store.customColors.border).toBe('#abcdef')
      expect(JSON.parse(localStorage.getItem(CUSTOM_COLORS_KEY)).border).toBe('#abcdef')
    })

    it('setCustomColors merges multiple overrides', () => {
      const store = useUIThemeStore()
      store.setCustomColors({ card: '#111', content: '#222' }, true)
      expect(store.customColors.card).toBe('#111')
      expect(store.customColors.content).toBe('#222')
    })

    it('resetCustomColors clears overrides and localStorage', () => {
      const store = useUIThemeStore()
      store.setCustomColor('card', '#333')
      store.resetCustomColors()
      expect(store.customColors).toEqual({})
      expect(localStorage.getItem(CUSTOM_COLORS_KEY)).toBeNull()
    })

    it('effectiveColors layers custom overrides on top of theme colors', () => {
      const store = useUIThemeStore()
      store.setCustomColor('card', '#deadbe')
      expect(store.effectiveColors.card).toBe('#deadbe')
    })
  })

  describe('font setters', () => {
    it('setFontSans accepts a valid id and persists', () => {
      const store = useUIThemeStore()
      store.setFontSans('lato')
      expect(store.fontSansId).toBe('lato')
      expect(localStorage.getItem(FONT_SANS_KEY)).toBe('lato')
    })

    it('setFontSans ignores an unknown id', () => {
      const store = useUIThemeStore()
      store.setFontSans('comic-sans')
      expect(store.fontSansId).toBe('inter')
    })

    it('setFontMono accepts a valid id', () => {
      const store = useUIThemeStore()
      store.setFontMono('jetbrains')
      expect(store.fontMonoId).toBe('jetbrains')
    })

    it('resetFonts restores the defaults', () => {
      const store = useUIThemeStore()
      store.setFontSans('lato')
      store.setFontMono('jetbrains')
      store.resetFonts()
      expect(store.fontSansId).toBe('inter')
      expect(store.fontMonoId).toBe('firacode')
      expect(localStorage.getItem(FONT_SANS_KEY)).toBeNull()
    })
  })

  describe('getThemesByMode', () => {
    it('filters the catalog by mode', () => {
      const store = useUIThemeStore()
      const dark = store.getThemesByMode('dark')
      expect(dark.length).toBeGreaterThan(0)
      expect(dark.every((t) => t.mode === 'dark')).toBe(true)
    })
  })

  describe('user UI themes', () => {
    it('createUITheme registers, persists, activates and returns the theme', () => {
      const store = useUIThemeStore()
      const theme = store.createUITheme('Mine', 'dark', { card: '#0a0a0a' }, 'desc')
      expect(theme.isUserCreated).toBe(true)
      expect(theme.colors.card).toBe('#0a0a0a')
      expect(UI_THEMES[theme.id]).toBeDefined()
      expect(store.darkThemeId).toBe(theme.id)
      expect(JSON.parse(localStorage.getItem(USER_UI_THEMES_KEY))[theme.id]).toBeDefined()
    })

    it('isUserUITheme distinguishes user from built-in themes', () => {
      const store = useUIThemeStore()
      const theme = store.createUITheme('U', 'dark', {})
      expect(store.isUserUITheme(theme.id)).toBe(true)
      expect(store.isUserUITheme('privycs-dark')).toBe(false)
    })

    it('getUserUIThemes lists only user-created themes', () => {
      const store = useUIThemeStore()
      const theme = store.createUITheme('Only', 'light', {})
      const list = store.getUserUIThemes()
      expect(list).toHaveLength(1)
      expect(list[0].id).toBe(theme.id)
    })

    it('updateUITheme refuses built-in themes but edits user ones', () => {
      const store = useUIThemeStore()
      expect(store.updateUITheme('privycs-dark', { name: 'x' })).toBe(false)
      const theme = store.createUITheme('Edit', 'dark', {})
      expect(store.updateUITheme(theme.id, { name: 'Renamed' })).toBe(true)
      expect(UI_THEMES[theme.id].name).toBe('Renamed')
    })

    it('deleteUITheme refuses built-in themes and removes user ones', () => {
      const store = useUIThemeStore()
      expect(store.deleteUITheme('privycs-dark')).toBe(false)
      const theme = store.createUITheme('Doomed', 'dark', {})
      expect(store.deleteUITheme(theme.id)).toBe(true)
      expect(UI_THEMES[theme.id]).toBeUndefined()
    })
  })

  describe('updateDocumentClass', () => {
    it('toggles the dark class on the document root', () => {
      const store = useUIThemeStore()
      store.setMode('dark', true)
      store.updateDocumentClass()
      expect(document.documentElement.classList.contains('dark')).toBe(true)
      store.setMode('light', true)
      store.updateDocumentClass()
      expect(document.documentElement.classList.contains('dark')).toBe(false)
    })
  })

  describe('syncFromServer', () => {
    it('applies server-provided dark/light/mode settings', async () => {
      apiRequest.mockResolvedValueOnce({
        success: true,
        settings: { ui_theme_dark: 'privycs-dark', ui_theme_light: 'privycs-light', ui_mode: 'light' }
      })
      const store = useUIThemeStore()
      await store.syncFromServer()
      expect(store.activeMode).toBe('light')
      expect(store.darkThemeId).toBe('privycs-dark')
    })

    it('swallows a server error without throwing', async () => {
      apiRequest.mockRejectedValueOnce(new Error('down'))
      const store = useUIThemeStore()
      await expect(store.syncFromServer()).resolves.toBeUndefined()
    })
  })
})

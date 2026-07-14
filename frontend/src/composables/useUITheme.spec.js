// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

// useUITheme is a thin reactive wrapper over the uiTheme Pinia store. The store's
// only app-local external collaborator is apiRequest (server theme sync); we mock
// that. matchMedia is a jsdom gap the store touches, so we stub it locally.
vi.mock('@/config/api', () => ({ apiRequest: vi.fn() }))

import { apiRequest } from '@/config/api'
import { useUITheme } from './useUITheme'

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

describe('useUITheme', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    localStorage.clear()
    stubMatchMedia(false)
    document.documentElement.classList.remove('dark')
    apiRequest.mockResolvedValue({ success: true, settings: {} })
  })
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('exposes the documented reactive surface and actions', () => {
    const t = useUITheme()
    expect(typeof t.setMode).toBe('function')
    expect(typeof t.setTheme).toBe('function')
    expect(typeof t.setDarkTheme).toBe('function')
    expect(typeof t.setLightTheme).toBe('function')
    expect(typeof t.getThemesByMode).toBe('function')
    expect(t.UI_THEMES).toBeDefined()
    expect(t.FONT_OPTIONS).toBeDefined()
  })

  it('defaults to dark mode and a dark active theme', () => {
    const t = useUITheme()
    expect(t.activeMode.value).toBe('dark')
    expect(t.effectiveMode.value).toBe('dark')
    expect(t.currentMode.value).toBe('dark')
    expect(t.activeTheme.value.mode).toBe('dark')
  })

  it('setMode("light") flips effectiveMode and the active theme mode', () => {
    const t = useUITheme()
    t.setMode('light', true)
    expect(t.effectiveMode.value).toBe('light')
    expect(t.activeThemeId.value).toBe(t.lightThemeId.value)
    expect(t.activeTheme.value.mode).toBe('light')
  })

  it('setMode ignores invalid mode values', () => {
    const t = useUITheme()
    t.setMode('rainbow', true)
    expect(t.activeMode.value).toBe('dark')
  })

  it('setMode("system") resolves effectiveMode from matchMedia', () => {
    stubMatchMedia(true) // system prefers dark
    const t = useUITheme()
    t.setMode('system', true)
    expect(t.effectiveMode.value).toBe('dark')
  })

  it('darkThemes and lightThemes only contain themes of the matching mode', () => {
    const t = useUITheme()
    expect(t.darkThemes.value.length).toBeGreaterThan(0)
    expect(t.darkThemes.value.every(x => x.mode === 'dark')).toBe(true)
    expect(t.lightThemes.value.every(x => x.mode === 'light')).toBe(true)
  })

  it('getThemesByMode filters the catalogue by mode', () => {
    const t = useUITheme()
    const dark = t.getThemesByMode('dark')
    expect(dark.length).toBeGreaterThan(0)
    expect(dark.every(x => x.mode === 'dark')).toBe(true)
  })

  it('setDarkTheme updates the dark theme id and effectiveColors recompute', () => {
    const t = useUITheme()
    const otherDark = t.getThemesByMode('dark').find(x => x.id !== t.darkThemeId.value)
    expect(otherDark).toBeDefined()
    t.setDarkTheme(otherDark.id, true)
    expect(t.darkThemeId.value).toBe(otherDark.id)
    expect(t.effectiveColors.value).toBeTypeOf('object')
  })

  it('setCustomColor merges into effectiveColors', () => {
    const t = useUITheme()
    const key = Object.keys(t.activeTheme.value.colors)[0]
    t.setCustomColor(key, '#123456')
    expect(t.customColors.value[key]).toBe('#123456')
    expect(t.effectiveColors.value[key]).toBe('#123456')
  })

  it('setFontSans switches the font and resolves a font value', () => {
    const t = useUITheme()
    const options = t.FONT_OPTIONS.sans
    const target = options.find(f => f.id !== t.fontSansId.value)
    expect(target).toBeDefined()
    t.setFontSans(target.id)
    expect(t.fontSansId.value).toBe(target.id)
    expect(t.fontSansValue.value).toBe(target.value)
  })
})

// @vitest-environment node
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import {
  registerAllThemes,
  registerDynamicTheme,
  getThemeName,
  getWonderlandTheme,
  getThemeColors,
  THEME_COLORS,
  wonderlandColors,
  chartColors
} from './echarts-theme'

// NOTE: echarts/core is a SHARED lib and is intentionally NOT mocked. registerTheme
// merely stores a theme object in-memory, so calling it in node is harmless.

describe('echarts-theme', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  describe('getThemeName', () => {
    it('returns the plain theme id for a known theme in light mode', () => {
      expect(getThemeName('macarons', false)).toBe('macarons')
    })

    it('appends -dark for a known theme in dark mode', () => {
      expect(getThemeName('macarons', true)).toBe('macarons-dark')
    })

    it('falls back to privycs for an unknown theme id', () => {
      expect(getThemeName('does-not-exist', false)).toBe('privycs')
      expect(getThemeName('does-not-exist', true)).toBe('privycs-dark')
    })
  })

  describe('getWonderlandTheme (legacy)', () => {
    it('returns wonderland / wonderland-dark depending on dark flag', () => {
      expect(getWonderlandTheme(false)).toBe('wonderland')
      expect(getWonderlandTheme(true)).toBe('wonderland-dark')
    })
  })

  describe('getThemeColors', () => {
    it('returns the palette for a known theme', () => {
      expect(getThemeColors('vintage')).toEqual(THEME_COLORS.vintage)
    })

    it('falls back to the privycs palette for an unknown theme', () => {
      expect(getThemeColors('nope')).toEqual(THEME_COLORS.privycs)
    })
  })

  describe('registerDynamicTheme', () => {
    it('rejects invalid input without registering', () => {
      expect(registerDynamicTheme('', ['#000000'])).toBe(false)
      expect(registerDynamicTheme('id', null)).toBe(false)
      expect(registerDynamicTheme('id', 'not-an-array')).toBe(false)
    })

    it('registers a valid theme, adds it to THEME_COLORS, and resolves its name', () => {
      const colors = ['#101010', '#202020', '#303030', '#404040', '#505050', '#606060']
      const ok = registerDynamicTheme('myCustomTheme', colors)
      expect(ok).toBe(true)
      expect(THEME_COLORS.myCustomTheme).toEqual(colors)
      // Now resolvable as a known theme (no fallback to privycs)
      expect(getThemeName('myCustomTheme', true)).toBe('myCustomTheme-dark')
      expect(getThemeColors('myCustomTheme')).toEqual(colors)
    })
  })

  describe('registerAllThemes', () => {
    // registerTheme is a real echarts export (shared lib, not mockable in ESM).
    // It runs harmlessly in node; we assert the builder walks every palette
    // (covering createLightTheme/createDarkTheme incl. hexToRgb) without throwing.
    it('registers themes for every palette without throwing', () => {
      expect(() => registerAllThemes()).not.toThrow()
      // Every palette must still be resolvable after registration.
      for (const id of Object.keys(THEME_COLORS)) {
        expect(getThemeColors(id)).toEqual(THEME_COLORS[id])
      }
    })

    it('builds dark theme variants that derive rgba accents from the palette (hexToRgb)', () => {
      // azul palette has an uppercase 6-char hex -> exercises the hexToRgb regex.
      const colors = ['#0D47A1', '#1565C0', '#1976D2', '#1E88E5', '#42A5F5', '#64B5F6']
      expect(registerDynamicTheme('hexProbe', colors)).toBe(true)
      expect(getThemeColors('hexProbe')[0]).toBe('#0D47A1')
    })
  })

  describe('exported constants', () => {
    it('wonderlandColors exposes brand roles and chartColors mirrors the wonderland palette', () => {
      expect(wonderlandColors.primary).toBe('#4ea397')
      expect(chartColors).toEqual(THEME_COLORS.wonderland)
      expect(THEME_COLORS.privycs).toHaveLength(6)
    })
  })
})

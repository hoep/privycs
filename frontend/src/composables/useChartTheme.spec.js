// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

// useChartTheme is a thin reactive wrapper over the chartTheme Pinia store plus
// the real echarts-theme name/colors helpers. We mock ONLY the store's app-local
// side-effecting collaborators (apiRequest server sync, CSS-var writes); the
// echarts-theme util is used by the composable under test, so it stays REAL.
vi.mock('@/config/api', () => ({ apiRequest: vi.fn() }))
vi.mock('@/utils/colorPalette', async (orig) => {
  const actual = await orig()
  return { ...actual, applyPaletteToCssVars: vi.fn() }
})

import { apiRequest } from '@/config/api'
import { useChartTheme } from './useChartTheme'
import { getThemeName, getThemeColors } from '@/utils/echarts-theme'

describe('useChartTheme', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    localStorage.clear()
    document.documentElement.classList.remove('dark')
    apiRequest.mockResolvedValue({ success: true, settings: {} })
  })
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('exposes the documented reactive surface and actions', () => {
    const t = useChartTheme()
    expect(t.currentTheme).toBeDefined()
    expect(t.themeColors).toBeDefined()
    expect(t.tooltipColors).toBeDefined()
    expect(typeof t.setTheme).toBe('function')
    expect(typeof t.nextTheme).toBe('function')
    expect(typeof t.getAllThemes).toBe('function')
    expect(t.CHART_THEMES).toBeDefined()
  })

  it('currentTheme matches getThemeName for the active theme in light mode', () => {
    const t = useChartTheme()
    expect(t.currentTheme.value).toBe(getThemeName(t.activeThemeId.value, false))
    expect(t.currentTheme.value).not.toContain('-dark')
  })

  it('currentTheme gains the -dark suffix when dark mode is active', () => {
    document.documentElement.classList.add('dark')
    const t = useChartTheme()
    // isDarkMode is read from the document class at store init
    expect(t.isDarkMode.value).toBe(true)
    expect(t.currentTheme.value.endsWith('-dark')).toBe(true)
  })

  it('themeColors mirrors getThemeColors for the active theme', () => {
    const t = useChartTheme()
    expect(t.themeColors.value).toEqual(getThemeColors(t.activeThemeId.value))
    expect(Array.isArray(t.themeColors.value)).toBe(true)
    expect(t.themeColors.value.length).toBeGreaterThan(0)
  })

  it('setTheme switches the active theme and currentTheme recomputes', () => {
    const t = useChartTheme()
    const themes = t.getAllThemes()
    const target = themes.find(x => x.id !== t.activeThemeId.value)
    expect(target).toBeDefined()
    t.setTheme(target.id)
    expect(t.activeThemeId.value).toBe(target.id)
    expect(t.currentTheme.value).toBe(getThemeName(target.id, t.isDarkMode.value))
  })

  it('nextTheme advances to a different theme id', () => {
    const t = useChartTheme()
    const before = t.activeThemeId.value
    t.nextTheme()
    expect(t.activeThemeId.value).not.toBe(before)
  })

  it('tooltipColors returns a complete colour map with fallbacks', () => {
    const t = useChartTheme()
    const c = t.tooltipColors.value
    expect(c).toHaveProperty('backgroundColor')
    expect(c).toHaveProperty('borderColor')
    expect(c).toHaveProperty('textColor')
    expect(c).toHaveProperty('axisLineColor')
    expect(c).toHaveProperty('axisLabelColor')
    // every value resolves to a non-empty string (fallbacks kick in under jsdom)
    Object.values(c).forEach(v => expect(typeof v === 'string' && v.length > 0).toBe(true))
  })

  it('colors and semanticColors expose store-driven palettes', () => {
    const t = useChartTheme()
    expect(Array.isArray(t.colors.value)).toBe(true)
    expect(t.colors.value.length).toBeGreaterThan(0)
    expect(t.semanticColors.value).toBeTypeOf('object')
  })

  it('getAllThemes returns entries each carrying an id', () => {
    const t = useChartTheme()
    const all = t.getAllThemes()
    expect(Array.isArray(all)).toBe(true)
    expect(all.length).toBeGreaterThan(0)
    all.forEach(theme => expect(theme.id).toBeTruthy())
  })
})

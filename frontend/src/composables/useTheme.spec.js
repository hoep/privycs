// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

// useTheme delegates to the uiTheme store, whose only external collaborator is
// apiRequest (app-local). Mock that; everything else is local state + jsdom DOM.
vi.mock('@/config/api', () => ({ apiRequest: vi.fn() }))

import { apiRequest } from '@/config/api'
import { useTheme } from './useTheme'

// jsdom lacks matchMedia; the uiTheme store touches it at creation time.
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

describe('useTheme (legacy compatibility layer)', () => {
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

  it('exposes the expected surface', () => {
    const t = useTheme()
    expect(typeof t.toggleTheme).toBe('function')
    expect(typeof t.setTheme).toBe('function')
    expect(typeof t.initializeTheme).toBe('function')
    expect(t.isDark).toBeDefined()
    expect(t.currentTheme).toBeDefined()
  })

  it('currentTheme reflects the store effective mode (default dark)', () => {
    const { currentTheme, isDark } = useTheme()
    expect(currentTheme.value).toBe('dark')
    expect(isDark.value).toBe(true)
  })

  it('setTheme("light") switches the effective mode to light', () => {
    const { setTheme, currentTheme, isDark } = useTheme()
    setTheme('light')
    expect(currentTheme.value).toBe('light')
    expect(isDark.value).toBe(false)
  })

  it('setTheme ignores invalid theme values', () => {
    const { setTheme, currentTheme } = useTheme()
    const before = currentTheme.value
    setTheme('rainbow')
    setTheme(null)
    setTheme('')
    expect(currentTheme.value).toBe(before)
  })

  it('toggleTheme flips dark -> light -> dark', () => {
    const { toggleTheme, currentTheme } = useTheme()
    expect(currentTheme.value).toBe('dark')
    toggleTheme()
    expect(currentTheme.value).toBe('light')
    toggleTheme()
    expect(currentTheme.value).toBe('dark')
  })

  it('isDark is reactive to setTheme', () => {
    const { setTheme, isDark } = useTheme()
    setTheme('dark')
    expect(isDark.value).toBe(true)
    setTheme('light')
    expect(isDark.value).toBe(false)
  })

  it('setTheme("dark") drives the document root dark class through the store watcher', async () => {
    const { setTheme } = useTheme()
    setTheme('light')
    setTheme('dark')
    await Promise.resolve()
    expect(document.documentElement.classList.contains('dark')).toBe(true)
  })

  it('initializeTheme runs without throwing and keeps the current mode', () => {
    const { initializeTheme, currentTheme } = useTheme()
    const before = currentTheme.value
    expect(() => initializeTheme()).not.toThrow()
    expect(currentTheme.value).toBe(before)
  })

  it('two consumers share the same singleton store state', () => {
    const a = useTheme()
    const b = useTheme()
    a.setTheme('light')
    expect(b.currentTheme.value).toBe('light')
  })
})

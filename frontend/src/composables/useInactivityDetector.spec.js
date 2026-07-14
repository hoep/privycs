// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

// The detector logs out via the auth store and warns via a toast. Both are
// mocked so we can assert the timer-driven behaviour with fake timers.
const logout = vi.fn()
const authStore = { isAuthenticated: true, logout }
vi.mock('@/stores/auth', () => ({ useAuthStore: () => authStore }))

const addToast = vi.fn()
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ addToast }) }))

import { useInactivityDetector } from './useInactivityDetector'

describe('useInactivityDetector', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    logout.mockReset()
    addToast.mockReset()
    authStore.isAuthenticated = true
    localStorage.clear()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('logs out after the configured timeout elapses', () => {
    localStorage.setItem('session-timeout', '5') // 5 minutes
    const { resetTimer, stopMonitoring } = useInactivityDetector()
    resetTimer()

    // Warning fires at 80% of 5min = 4min.
    vi.advanceTimersByTime(4 * 60 * 1000)
    expect(addToast).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'warning', title: 'Session Expiring Soon' })
    )
    expect(logout).not.toHaveBeenCalled()

    // Logout fires at the full 5min.
    vi.advanceTimersByTime(1 * 60 * 1000)
    expect(logout).toHaveBeenCalledTimes(1)
    expect(addToast).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'info', title: 'Session Expired' })
    )
    stopMonitoring()
  })

  it('never logs out when timeout is set to "never"', () => {
    localStorage.setItem('session-timeout', 'never')
    const { resetTimer, stopMonitoring } = useInactivityDetector()
    resetTimer()
    vi.advanceTimersByTime(60 * 60 * 1000) // 1 hour
    expect(logout).not.toHaveBeenCalled()
    expect(addToast).not.toHaveBeenCalled()
    stopMonitoring()
  })

  it('does not arm timers when the user is unauthenticated', () => {
    authStore.isAuthenticated = false
    localStorage.setItem('session-timeout', '5')
    const { resetTimer, stopMonitoring } = useInactivityDetector()
    resetTimer()
    vi.advanceTimersByTime(10 * 60 * 1000)
    expect(logout).not.toHaveBeenCalled()
    stopMonitoring()
  })

  it('falls back to a 5-minute default for invalid timeout values', () => {
    localStorage.setItem('session-timeout', 'garbage')
    const { resetTimer, stopMonitoring } = useInactivityDetector()
    resetTimer()
    // Default 5min -> logout at 5min.
    vi.advanceTimersByTime(5 * 60 * 1000)
    expect(logout).toHaveBeenCalledTimes(1)
    stopMonitoring()
  })

  it('resetTimer restarts the countdown, cancelling the previous timer', () => {
    localStorage.setItem('session-timeout', '5')
    const { resetTimer, stopMonitoring } = useInactivityDetector()
    resetTimer()
    vi.advanceTimersByTime(4.5 * 60 * 1000) // past the warning, before logout
    resetTimer() // reset -> clears prior logout timer
    vi.advanceTimersByTime(1 * 60 * 1000) // would have logged out without reset
    expect(logout).not.toHaveBeenCalled()
    stopMonitoring()
  })

  it('startMonitoring then stopMonitoring leaves no live logout timer', () => {
    localStorage.setItem('session-timeout', '5')
    const { startMonitoring, stopMonitoring } = useInactivityDetector()
    startMonitoring()
    stopMonitoring()
    vi.advanceTimersByTime(10 * 60 * 1000)
    expect(logout).not.toHaveBeenCalled()
  })

  it('exposes a global restart hook on window', () => {
    useInactivityDetector()
    expect(typeof window.restartInactivityTimer).toBe('function')
  })

  it('warns 1 minute before timeout for long durations (>5min)', () => {
    localStorage.setItem('session-timeout', '10') // 10 minutes
    const { resetTimer, stopMonitoring } = useInactivityDetector()
    resetTimer()
    // Warning at 10min - 1min = 9min.
    vi.advanceTimersByTime(9 * 60 * 1000)
    expect(addToast).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'warning' })
    )
    expect(logout).not.toHaveBeenCalled()
    stopMonitoring()
  })
})

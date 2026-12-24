// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

const authStore = {
  isAuthenticated: true,
  sessionTimeoutMinutes: null,
  sessionExpiresAt: null,
  logout: vi.fn(),
  silentLogout: vi.fn(),
  renewSession: vi.fn()
}
const addToast = vi.fn()
vi.mock('@/stores/auth', () => ({ useAuthStore: () => authStore }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ addToast }) }))

import { useInactivityDetector } from './useInactivityDetector'

const MINUTE = 60 * 1000
const session = (timeout, expiresInMs) => {
  localStorage.setItem('session-timeout-minutes', String(timeout))
  localStorage.setItem('session-expires-at', String(Date.now() + expiresInMs))
}
const move = () => document.dispatchEvent(new Event('mousemove'))

describe('useInactivityDetector', () => {
  let detector
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2030-01-01T00:00:00Z'))
    vi.clearAllMocks()
    localStorage.clear()
    authStore.isAuthenticated = true
    authStore.renewSession.mockImplementation(async () => {
      const timeout = Number(localStorage.getItem('session-timeout-minutes')) || 24 * 60
      localStorage.setItem('session-expires-at', String(Date.now() + timeout * MINUTE))
      return true
    })
    detector = useInactivityDetector()
  })
  afterEach(() => {
    detector.stopMonitoring()
    vi.useRealTimers()
  })

  it('warns, then signs out after the timeout without activity', async () => {
    session(30, 30 * MINUTE)
    detector.startMonitoring()
    await vi.advanceTimersByTimeAsync(29.5 * MINUTE)
    expect(addToast).toHaveBeenCalledTimes(1)
    expect(authStore.logout).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(MINUTE)
    expect(authStore.logout).toHaveBeenCalledTimes(1)
  })

  it('keeps an active user signed in beyond the life of the token', async () => {
    session(5, 5 * MINUTE)
    detector.startMonitoring()
    for (let i = 0; i < 30; i++) {
      await vi.advanceTimersByTimeAsync(MINUTE)
      move()
    }
    expect(authStore.renewSession.mock.calls.length).toBeGreaterThan(5)
    expect(authStore.logout).not.toHaveBeenCalled()
    expect(authStore.silentLogout).not.toHaveBeenCalled()
  })

  it('counts activity in another tab', async () => {
    session(5, 5 * MINUTE)
    detector.startMonitoring()
    for (let i = 0; i < 10; i++) {
      await vi.advanceTimersByTimeAsync(MINUTE)
      localStorage.setItem('session-last-activity', String(Date.now()))
    }
    expect(authStore.logout).not.toHaveBeenCalled()
  })

  it('does not take the first movement after a sleep for activity', () => {
    session(5, 5 * MINUTE)
    detector.startMonitoring()
    vi.setSystemTime(Date.now() + 60 * MINUTE)
    move()
    expect(authStore.logout).toHaveBeenCalledTimes(1)
  })

  it('never signs out for inactivity when so chosen, but renews', async () => {
    session(0, 24 * 60 * MINUTE)
    detector.startMonitoring()
    await vi.advanceTimersByTimeAsync(13 * 60 * MINUTE)
    expect(authStore.logout).not.toHaveBeenCalled()
    expect(authStore.renewSession).toHaveBeenCalledTimes(1)
  })

  it('signs out only when a refused session has really ended', async () => {
    session(5, 5 * MINUTE)
    authStore.renewSession.mockResolvedValue(false)
    detector.startMonitoring()
    for (let i = 0; i < 4; i++) { await vi.advanceTimersByTimeAsync(MINUTE); move() }
    expect(authStore.silentLogout).not.toHaveBeenCalled()
    for (let i = 0; i < 2; i++) { await vi.advanceTimersByTimeAsync(MINUTE); move() }
    expect(authStore.silentLogout).toHaveBeenCalledTimes(1)
  })

  it('tries again when the server cannot be reached', async () => {
    session(5, MINUTE)
    authStore.renewSession.mockRejectedValue(new Error('HTTP 502'))
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    detector.startMonitoring()
    await vi.advanceTimersByTimeAsync(2 * MINUTE)
    expect(authStore.renewSession.mock.calls.length).toBeGreaterThan(3)
    expect(authStore.silentLogout).not.toHaveBeenCalled()
  })

  it('does nothing while the gateway does not say how long the session lasts', async () => {
    detector.startMonitoring()
    await vi.advanceTimersByTimeAsync(24 * 60 * MINUTE)
    expect(authStore.logout).not.toHaveBeenCalled()
    expect(authStore.renewSession).not.toHaveBeenCalled()
  })
})

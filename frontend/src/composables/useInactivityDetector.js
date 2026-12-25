// Signs the user out after the chosen time without activity and keeps the
// session alive until then. The access token lasts as long as that time, so
// without renewing it an active user was signed out in the middle of the work.
// All tabs share the last activity and the end of the session.

import { tr } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import { useToast } from '@/composables/useToast'

const TICK_MS = 5000
const MINUTE_MS = 60 * 1000
const RETRY_MS = 15 * 1000
const ACTIVITY_KEY = 'session-last-activity'
const EXPIRES_KEY = 'session-expires-at'
const TIMEOUT_KEY = 'session-timeout-minutes'
const EVENTS = ['mousedown', 'mousemove', 'keydown', 'scroll', 'touchstart', 'click', 'focus']

const shared = (key) => Number(localStorage.getItem(key)) || 0

export function useInactivityDetector() {
  const authStore = useAuthStore()
  const { addToast } = useToast()

  let interval = null
  let lastActivity = Date.now()
  let lastShared = 0
  let warned = false
  let renewing = false
  let nextRenewal = 0

  const timeoutMs = () => {
    const stored = localStorage.getItem(TIMEOUT_KEY)
    const minutes = stored !== null ? Number(stored) : authStore.sessionTimeoutMinutes
    return minutes === null || Number.isNaN(minutes) ? null : minutes * MINUTE_MS
  }
  const idleMs = () => Date.now() - Math.max(lastActivity, shared(ACTIVITY_KEY))

  const signOutIfIdle = () => {
    const timeout = timeoutMs()
    if (!timeout || idleMs() < timeout) return false
    stopMonitoring()
    addToast({
      type: 'info',
      title: tr('Session Expired'),
      message: tr('You have been logged out due to inactivity.'),
      duration: 5000
    })
    authStore.logout()
    return true
  }

  const renewIfDue = async () => {
    const expires = shared(EXPIRES_KEY) || authStore.sessionExpiresAt
    const timeout = timeoutMs()
    if (!expires || timeout === null || renewing || Date.now() < nextRenewal) return
    const margin = timeout === 0 ? 12 * 60 * MINUTE_MS : Math.min(timeout / 2, 2 * MINUTE_MS)
    if (expires - Date.now() > margin) return

    renewing = true
    nextRenewal = Date.now() + RETRY_MS
    try {
      const renewed = await authStore.renewSession()
      // Another tab may have renewed it in the meantime.
      if (!renewed && shared(EXPIRES_KEY) <= Date.now() && interval) {
        stopMonitoring()
        authStore.silentLogout()
      }
    } catch (error) {
      console.warn('The session could not be renewed, trying again:', error)
    } finally {
      renewing = false
    }
  }

  const tick = () => {
    if (!authStore.isAuthenticated || signOutIfIdle()) return
    const timeout = timeoutMs()
    if (timeout) {
      const left = timeout - idleMs()
      if (left > MINUTE_MS) {
        warned = false
      } else if (!warned) {
        warned = true
        addToast({
          type: 'warning',
          title: tr('Session Expiring Soon'),
          message: tr('Your session will expire in 1 minute due to inactivity.'),
          duration: 10000
        })
      }
    }
    renewIfDue()
  }

  const handleActivity = () => {
    const now = Date.now()
    if (now - lastActivity < 1000) return
    // After a sleep the first thing seen is the user's return, before any tick.
    if (signOutIfIdle()) return
    lastActivity = now
    if (now - lastShared > TICK_MS) {
      lastShared = now
      localStorage.setItem(ACTIVITY_KEY, String(now))
    }
  }

  const startMonitoring = () => {
    if (interval) return
    lastActivity = lastShared = Date.now()
    warned = false
    localStorage.setItem(ACTIVITY_KEY, String(lastActivity))
    EVENTS.forEach(event => document.addEventListener(event, handleActivity, { passive: true, capture: true }))
    interval = setInterval(tick, TICK_MS)
  }

  const stopMonitoring = () => {
    clearInterval(interval)
    interval = null
    EVENTS.forEach(event => document.removeEventListener(event, handleActivity, { capture: true }))
  }

  return { startMonitoring, stopMonitoring }
}

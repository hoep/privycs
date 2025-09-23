// Inactivity Detector Composable
// Automatically logs out user after period of inactivity

import { onMounted, onUnmounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { useToast } from '@/composables/useToast'

export function useInactivityDetector() {
  const authStore = useAuthStore()
  const { addToast } = useToast()
  
  let inactivityTimer = null
  let warningTimer = null
  let lastActivity = Date.now()
  
  // Get timeout from localStorage (in minutes, default 5)
  const getTimeoutMinutes = () => {
    const timeout = localStorage.getItem('session-timeout')
    if (timeout === 'never') return null
    return parseInt(timeout) || 5
  }
  
  // Convert minutes to milliseconds
  const getTimeoutMs = () => {
    const minutes = getTimeoutMinutes()
    if (minutes === null) return null
    return minutes * 60 * 1000
  }
  
  // Get warning time (1 minute before timeout or 20% of timeout for short durations)
  const getWarningMs = () => {
    const timeoutMs = getTimeoutMs()
    if (timeoutMs === null) return null
    const oneMinute = 60 * 1000
    // For short timeouts (5 min), warn at 4 min (80% of timeout)
    // For longer timeouts, warn 1 minute before
    if (timeoutMs <= 5 * 60 * 1000) {
      return timeoutMs * 0.8
    }
    return timeoutMs - oneMinute
  }
  
  // Reset the inactivity timer
  const resetTimer = () => {
    lastActivity = Date.now()
    
    // Clear existing timers
    if (inactivityTimer) {
      clearTimeout(inactivityTimer)
      inactivityTimer = null
    }
    if (warningTimer) {
      clearTimeout(warningTimer)
      warningTimer = null
    }
    
    // Only set new timers if authenticated and timeout is not 'never'
    if (authStore.isAuthenticated) {
      const timeoutMs = getTimeoutMs()
      const warningMs = getWarningMs()
      
      if (timeoutMs === null) return // 'never' selected
      
      // Set warning timer
      if (warningMs) {
        warningTimer = setTimeout(() => {
          const remainingMinutes = Math.ceil((timeoutMs - warningMs) / 60000)
          addToast({
            type: 'warning',
            title: 'Session Expiring Soon',
            message: `Your session will expire in ${remainingMinutes} minute${remainingMinutes > 1 ? 's' : ''} due to inactivity.`,
            duration: 10000
          })
        }, warningMs)
      }
      
      // Set logout timer
      inactivityTimer = setTimeout(() => {
        addToast({
          type: 'info',
          title: 'Session Expired',
          message: 'You have been logged out due to inactivity.',
          duration: 5000
        })
        authStore.logout()
      }, timeoutMs)
    }
  }
  
  // Activity events to track
  const activityEvents = [
    'mousedown',
    'mousemove',
    'keypress',
    'keydown',
    'scroll',
    'touchstart',
    'click',
    'focus'
  ]
  
  // Throttle activity detection to avoid excessive timer resets
  let activityThrottle = null
  const handleActivity = () => {
    // Only reset if more than 1 second has passed since last reset
    const now = Date.now()
    if (now - lastActivity < 1000) return
    
    if (activityThrottle) return
    activityThrottle = setTimeout(() => {
      activityThrottle = null
    }, 1000)
    
    resetTimer()
  }
  
  // Start monitoring
  const startMonitoring = () => {
    // Initial timer setup
    resetTimer()
    
    // Add event listeners
    activityEvents.forEach(event => {
      document.addEventListener(event, handleActivity, { passive: true })
    })
  }
  
  // Stop monitoring
  const stopMonitoring = () => {
    // Clear timers
    if (inactivityTimer) {
      clearTimeout(inactivityTimer)
      inactivityTimer = null
    }
    if (warningTimer) {
      clearTimeout(warningTimer)
      warningTimer = null
    }
    if (activityThrottle) {
      clearTimeout(activityThrottle)
      activityThrottle = null
    }
    
    // Remove event listeners
    activityEvents.forEach(event => {
      document.removeEventListener(event, handleActivity)
    })
  }
  
  // Expose restart function globally for settings to trigger
  window.restartInactivityTimer = resetTimer
  
  // Lifecycle
  onMounted(() => {
    if (authStore.isAuthenticated) {
      startMonitoring()
    }
  })
  
  onUnmounted(() => {
    stopMonitoring()
    delete window.restartInactivityTimer
  })
  
  return {
    resetTimer,
    startMonitoring,
    stopMonitoring
  }
}
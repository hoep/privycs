import { ref, computed, readonly } from 'vue'

/**
 * Toast notification system
 * Simple toast composable for system notifications
 */

const toasts = ref([])
let toastId = 0

export function useToast() {
  const addToast = (...args) => {
    const id = ++toastId
    let options = {}

    // Support both API styles:
    // addToast(title, message, type) - shorthand
    // addToast(options) - full object
    if (args.length === 1 && typeof args[0] === 'object') {
      options = args[0]
    } else if (args.length >= 2) {
      options = {
        title: args[0],
        message: args[1],
        type: args[2] || 'info'
      }
    } else {
      options = { message: args[0] || '', type: 'info' }
    }

    const toast = {
      id,
      type: options.type || 'info',
      title: options.title,
      message: options.message,
      duration: options.duration || 5000,
      persistent: options.persistent || false,
      actions: options.actions || []
    }

    toasts.value.push(toast)

    // Auto-remove non-persistent toasts
    if (!toast.persistent && toast.duration > 0) {
      setTimeout(() => {
        removeToast(id)
      }, toast.duration)
    }

    return id
  }

  const removeToast = (id) => {
    const index = toasts.value.findIndex(t => t.id === id)
    if (index > -1) {
      toasts.value.splice(index, 1)
    }
  }

  const clearAllToasts = () => {
    toasts.value = []
  }

  // Convenience function for simple toast messages
  const showToast = (message, type = 'info', duration = 5000) => {
    return addToast({
      message,
      type,
      duration
    })
  }

  // Convenience helpers for common toast types
  const success = (message, duration = 5000) => {
    return showToast(message, 'success', duration)
  }

  const error = (message, duration = 5000) => {
    return showToast(message, 'error', duration)
  }

  const warning = (message, duration = 5000) => {
    return showToast(message, 'warning', duration)
  }

  const info = (message, duration = 5000) => {
    return showToast(message, 'info', duration)
  }

  return {
    toasts: readonly(toasts),
    addToast,
    showToast,
    removeToast,
    clearAllToasts,
    success,
    error,
    warning,
    info
  }
}

import { ref, computed, readonly } from 'vue'

/**
 * Toast notification system
 * Simple toast composable for system notifications
 */

const TOAST_TYPES = ['success', 'error', 'warning', 'info']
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
    } else if (TOAST_TYPES.includes(args[1]) && !TOAST_TYPES.includes(args[2])) {
      // addToast(message, type, duration): read as title and message, every
      // such toast came out as an info that just said "success" or "error".
      options = { message: args[0], type: args[1], duration: args[2] }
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

  // Convenience function for simple toast messages: showToast(message, type,
  // duration). Many callers use the addToast shorthand showToast(title,
  // message, type) instead; read that form when the third argument is a toast
  // type and the second is not, so the message and the type are not lost.
  const showToast = (message, type = 'info', duration = 5000) => {
    if (TOAST_TYPES.includes(duration) && !TOAST_TYPES.includes(type)) {
      return addToast({ title: message, message: type ?? '', type: duration })
    }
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

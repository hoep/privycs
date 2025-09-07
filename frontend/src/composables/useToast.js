import { ref, computed } from 'vue'

/**
 * Toast notification system
 * Simple toast composable for system notifications
 */

const toasts = ref([])
let toastId = 0

export function useToast() {
  const addToast = (options) => {
    const id = ++toastId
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

  return {
    toasts: readonly(toasts),
    addToast,
    showToast,
    removeToast,
    clearAllToasts
  }
}

// Helper function to make refs readonly
function readonly(ref) {
  return computed(() => ref.value)
}
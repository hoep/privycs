import { tr } from '@/i18n'
import { ref } from 'vue'

// Global dialog state
const dialog = ref({
  show: false,
  type: 'confirm', // 'confirm', 'alert', 'error', 'success'
  title: '',
  message: '',
  confirmText: tr('Confirm'),
  cancelText: tr('Cancel'),
  onConfirm: null,
  onCancel: null,
  confirmButtonClass: 'bg-primary-600 hover:bg-primary-500 text-white',
})

export function useDialog() {
  const showConfirm = ({ title, message, confirmText = tr('Confirm'), cancelText = tr('Cancel'), danger = false }) => {
    return new Promise((resolve) => {
      dialog.value = {
        show: true,
        type: 'confirm',
        title,
        message,
        confirmText,
        cancelText,
        confirmButtonClass: danger
          ? 'bg-error-600 hover:bg-error-500 text-white'
          : 'bg-primary-600 hover:bg-primary-500 text-white',
        onConfirm: () => {
          dialog.value.show = false
          resolve(true)
        },
        onCancel: () => {
          dialog.value.show = false
          resolve(false)
        },
      }
    })
  }

  const showAlert = ({ title, message, type = 'info' }) => {
    return new Promise((resolve) => {
      let buttonClass = 'bg-primary-600 hover:bg-primary-700 text-white'
      if (type === 'error') buttonClass = 'bg-error-600 hover:bg-error-700 text-white'
      if (type === 'success') buttonClass = 'bg-primary-600 hover:bg-primary-700 text-white'

      dialog.value = {
        show: true,
        type: 'alert',
        title,
        message,
        confirmText: tr('OK'),
        confirmButtonClass: buttonClass,
        onConfirm: () => {
          dialog.value.show = false
          resolve()
        },
      }
    })
  }

  const closeDialog = () => {
    dialog.value.show = false
  }

  return {
    dialog,
    showConfirm,
    showAlert,
    closeDialog,
  }
}

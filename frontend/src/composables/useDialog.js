import { ref } from 'vue'

// Global dialog state
const dialog = ref({
  show: false,
  type: 'confirm', // 'confirm', 'alert', 'error', 'success'
  title: '',
  message: '',
  confirmText: 'Confirm',
  cancelText: 'Cancel',
  onConfirm: null,
  onCancel: null,
  confirmButtonClass: 'bg-indigo-600 hover:bg-indigo-500 text-white',
})

export function useDialog() {
  const showConfirm = ({ title, message, confirmText = 'Confirm', cancelText = 'Cancel', danger = false }) => {
    return new Promise((resolve) => {
      dialog.value = {
        show: true,
        type: 'confirm',
        title,
        message,
        confirmText,
        cancelText,
        confirmButtonClass: danger
          ? 'bg-red-600 hover:bg-red-500 text-white'
          : 'bg-indigo-600 hover:bg-indigo-500 text-white',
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
      let buttonClass = 'bg-indigo-600 hover:bg-indigo-500 text-white'
      if (type === 'error') buttonClass = 'bg-red-600 hover:bg-red-500 text-white'
      if (type === 'success') buttonClass = 'bg-green-600 hover:bg-green-500 text-white'

      dialog.value = {
        show: true,
        type: 'alert',
        title,
        message,
        confirmText: 'OK',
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

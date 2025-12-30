<template>
  <div class="card p-6">
    <h3 class="text-lg font-medium mb-4">Toast System Test</h3>
    <div class="space-y-3">
      <div class="grid grid-cols-2 gap-3">
        <button @click="showSuccessToast" class="btn btn-primary">
          Success Toast
        </button>
        <button @click="showErrorToast" class="btn bg-error-500 text-white hover:bg-error-600">
          Error Toast
        </button>
        <button @click="showWarningToast" class="btn bg-warning-500 text-white hover:bg-warning-600">
          Warning Toast
        </button>
        <button @click="showInfoToast" class="btn bg-info-500 text-white hover:bg-primary-600">
          Info Toast
        </button>
      </div>
      <button @click="showLongToast" class="btn btn-secondary w-full">
        Long Message Toast
      </button>
    </div>
  </div>
</template>

<script setup>
import { useToast } from '@/composables/useToast'

const { showToast } = useToast()

const showSuccessToast = () => {
  showToast('Success!', 'Operation completed successfully', 'success')
}

const showErrorToast = () => {
  showToast('Error occurred', 'Something went wrong while processing your request', 'error')
}

const showWarningToast = () => {
  showToast('Warning', 'Please check your configuration before proceeding', 'warning')
}

const showInfoToast = () => {
  showToast('Information', 'This is an informational message', 'info')
}

const showLongToast = () => {
  showToast(
    'Very Long Message Test',
    'This is a very long toast message to test how the toast system handles text wrapping and longer content. It should properly wrap text and maintain good readability across different screen sizes.',
    'info'
  )
}
</script>

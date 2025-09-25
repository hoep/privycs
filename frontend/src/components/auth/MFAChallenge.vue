<template>
  <div class="bg-white dark:bg-gray-800 shadow-xl rounded-lg overflow-hidden max-w-md mx-auto">
    <div class="px-6 py-8">
      <!-- Header -->
      <div class="text-center mb-6">
        <div class="mx-auto flex items-center justify-center h-12 w-12 rounded-full bg-primary-100 dark:bg-primary-900">
          <ShieldCheckIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
        </div>
        <h2 class="mt-4 text-xl font-bold text-gray-900 dark:text-white">
          Two-Factor Authentication
        </h2>
        <p class="mt-2 text-sm text-gray-600 dark:text-gray-400">
          Enter your authentication code to complete login
        </p>
      </div>

      <!-- Method Selection -->
      <div v-if="availableMethods.length > 1" class="mb-6">
        <div class="flex rounded-lg border border-gray-300 dark:border-gray-600 overflow-hidden">
          <button
            v-for="method in availableMethods"
            :key="method"
            @click="selectedMethod = method"
            :class="[
              'flex-1 px-3 py-2 text-sm font-medium transition-colors',
              selectedMethod === method
                ? 'bg-primary-50 text-primary-700 dark:bg-primary-900 dark:text-primary-300'
                : 'text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300'
            ]"
          >
            {{ getMethodLabel(method) }}
          </button>
        </div>
      </div>

      <!-- TOTP Form -->
      <div v-if="selectedMethod === 'totp'" class="space-y-4">
        <div>
          <label for="totp-code" class="block text-sm font-medium text-gray-700 dark:text-gray-300">
            Authentication Code
          </label>
          <div class="mt-1">
            <input
              id="totp-code"
              ref="totpInput"
              v-model="totpCode"
              type="text"
              maxlength="6"
              placeholder="123456"
              class="appearance-none block w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm placeholder-gray-400 dark:placeholder-gray-500 focus:outline-none focus:ring-primary-500 focus:border-primary-500 bg-white dark:bg-gray-700 text-gray-900 dark:text-white text-center text-lg tracking-widest"
              :class="{ 'border-red-300 focus:ring-red-500 focus:border-red-500': error }"
              @input="handleTOTPInput"
              @keyup.enter="handleSubmit"
            />
          </div>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            Enter the 6-digit code from your authenticator app
          </p>
        </div>
      </div>

      <!-- Backup Code Form -->
      <div v-if="selectedMethod === 'backup-code'" class="space-y-4">
        <div>
          <label for="backup-code" class="block text-sm font-medium text-gray-700 dark:text-gray-300">
            Backup Code
          </label>
          <div class="mt-1">
            <input
              id="backup-code"
              ref="backupInput"
              v-model="backupCode"
              type="text"
              placeholder="12345678"
              class="appearance-none block w-full px-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm placeholder-gray-400 dark:placeholder-gray-500 focus:outline-none focus:ring-primary-500 focus:border-primary-500 bg-white dark:bg-gray-700 text-gray-900 dark:text-white text-center text-lg tracking-widest"
              :class="{ 'border-red-300 focus:ring-red-500 focus:border-red-500': error }"
              @keyup.enter="handleSubmit"
            />
          </div>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            Enter one of your backup codes
          </p>
        </div>
      </div>

      <!-- Error Message -->
      <div v-if="error" class="mb-4">
        <div class="rounded-md bg-red-50 dark:bg-red-900/20 p-4">
          <div class="flex">
            <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
            <div class="ml-3">
              <p class="text-sm text-red-800 dark:text-red-200">{{ error }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Submit Button -->
      <div class="space-y-3">
        <button
          @click="handleSubmit"
          :disabled="!canSubmit || isLoading"
          class="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <span v-if="!isLoading">Verify & Login</span>
          <span v-else class="flex items-center">
            <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            Verifying...
          </span>
        </button>

        <!-- Alternative Methods -->
        <div v-if="availableMethods.length > 1" class="text-center">
          <button
            v-if="selectedMethod === 'totp' && availableMethods.includes('backup-code')"
            @click="selectedMethod = 'backup-code'"
            class="text-sm text-primary-600 hover:text-primary-500 dark:text-primary-400 dark:hover:text-primary-300"
          >
            Use a backup code instead
          </button>
          <button
            v-else-if="selectedMethod === 'backup-code' && availableMethods.includes('totp')"
            @click="selectedMethod = 'totp'"
            class="text-sm text-primary-600 hover:text-primary-500 dark:text-primary-400 dark:hover:text-primary-300"
          >
            Use authenticator app instead
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, nextTick } from 'vue'
import { ShieldCheckIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'

interface Props {
  availableMethods: string[]
  isLoading?: boolean
  error?: string | null
}

interface Emits {
  (event: 'submit', payload: { method: string; code: string }): void
  (event: 'error', error: string): void
}

const props = withDefaults(defineProps<Props>(), {
  isLoading: false,
  error: null
})

const emit = defineEmits<Emits>()

// Reactive state
const selectedMethod = ref(props.availableMethods.includes('totp') ? 'totp' : props.availableMethods[0])
const totpCode = ref('')
const backupCode = ref('')

// Refs for input focus
const totpInput = ref<HTMLInputElement>()
const backupInput = ref<HTMLInputElement>()

// Computed
const canSubmit = computed(() => {
  if (selectedMethod.value === 'totp') {
    return totpCode.value.length === 6
  } else if (selectedMethod.value === 'backup-code') {
    return backupCode.value.length >= 6
  }
  return false
})

// Methods
const getMethodLabel = (method: string): string => {
  switch (method) {
    case 'totp':
      return 'Authenticator App'
    case 'backup-code':
      return 'Backup Code'
    case 'passkey':
      return 'Passkey'
    default:
      return method
  }
}

const handleTOTPInput = (event: Event) => {
  const input = event.target as HTMLInputElement
  // Only allow numbers
  input.value = input.value.replace(/[^0-9]/g, '')
  totpCode.value = input.value
  
  // Auto-submit when 6 digits entered
  if (input.value.length === 6) {
    handleSubmit()
  }
}

const handleSubmit = () => {
  if (!canSubmit.value || props.isLoading) return
  
  const code = selectedMethod.value === 'totp' ? totpCode.value : backupCode.value
  
  if (!code) {
    emit('error', 'Please enter a code')
    return
  }
  
  emit('submit', {
    method: selectedMethod.value,
    code
  })
}

// Focus input on mount and method change
onMounted(async () => {
  await nextTick()
  if (selectedMethod.value === 'totp' && totpInput.value) {
    totpInput.value.focus()
  } else if (selectedMethod.value === 'backup-code' && backupInput.value) {
    backupInput.value.focus()
  }
})

// Watch for method changes to focus input
const focusCurrentInput = async () => {
  await nextTick()
  if (selectedMethod.value === 'totp' && totpInput.value) {
    totpInput.value.focus()
  } else if (selectedMethod.value === 'backup-code' && backupInput.value) {
    backupInput.value.focus()
  }
}

// Watch selectedMethod changes
import { watch } from 'vue'
watch(selectedMethod, focusCurrentInput)
</script>

<style scoped>
/* Custom styles for authentication code input */
input[type="text"]:focus {
  box-shadow: 0 0 0 3px rgba(var(--color-primary-500), 0.1);
}

/* Ensure consistent input appearance across browsers */
input::-webkit-outer-spin-button,
input::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

input[type=number] {
  -moz-appearance: textfield;
}
</style>
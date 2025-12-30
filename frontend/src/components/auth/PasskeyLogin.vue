<template>
  <div class="space-y-4">
    <!-- Passkey Login Button -->
    <button
      @click="authenticateWithPasskey"
      :disabled="authenticating || !isWebAuthnSupported"
      class="w-full flex justify-center items-center py-3 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
    >
      <svg v-if="authenticating" class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
      </svg>
      <svg v-else class="w-5 h-5 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z"/>
      </svg>
      {{ authenticating ? 'Authenticating...' : 'Sign in with Passkey' }}
    </button>

    <!-- Browser not supported warning -->
    <div v-if="!browserCompatibility.isSupported" class="mt-3 p-3 bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800 rounded-md">
      <div class="flex">
        <div class="flex-shrink-0">
          <svg class="h-5 w-5 text-warning-400" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clip-rule="evenodd"/>
          </svg>
        </div>
        <div class="ml-3">
          <h3 class="text-sm font-medium text-primary-800 dark:text-primary-200">Passkeys Not Available</h3>
          <div class="mt-1 text-sm text-warning-700 dark:text-warning-300">
            <p>{{ browserCompatibility.browserInfo }} on {{ browserCompatibility.platform }} doesn't support passkeys.</p>
            <div class="mt-2">
              <p class="font-medium">Supported browsers:</p>
              <ul class="list-disc list-inside text-xs mt-1 space-y-1">
                <li>Chrome 67+ / Edge 79+</li>
                <li>Firefox 60+</li>
                <li>Safari 14+ (macOS/iOS)</li>
              </ul>
            </div>
            <p class="mt-2">Please upgrade your browser or sign in with your password.</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Email input for passwordless login -->
    <div v-if="showEmailInput" class="mt-4">
      <label for="passkey-email" class="block text-sm font-medium text-text">Email Address</label>
      <div class="mt-1 relative rounded-md shadow-sm">
        <input
          id="passkey-email"
          v-model="email"
          type="email"
          autocomplete="email"
          placeholder="Enter your email address"
          class="block w-full pr-10 border-border rounded-md focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
          @keydown.enter="authenticateWithPasskey"
        />
        <div class="absolute inset-y-0 right-0 pr-3 flex items-center">
          <svg class="h-5 w-5 text-text-tertiary" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 12a4 4 0 10-8 0 4 4 0 008 0zm0 0v1.5a2.5 2.5 0 005 0V12a9 9 0 10-9 9m4.5-1.206a8.959 8.959 0 01-4.5 1.207"/>
          </svg>
        </div>
      </div>
      <p class="mt-2 text-sm text-text-secondary">We'll use your email to find your passkeys.</p>
    </div>

    <!-- Error display -->
    <div v-if="error" class="mt-4 p-3 bg-error-50 border border-error-200 rounded-md">
      <div class="flex">
        <div class="flex-shrink-0">
          <svg class="h-5 w-5 text-error-400" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd"/>
          </svg>
        </div>
        <div class="ml-3">
          <p class="text-sm text-error-800">{{ error }}</p>
        </div>
      </div>
    </div>

    <!-- Success message -->
    <div v-if="success" class="mt-4 p-3 bg-success-50 border border-success-200 rounded-md">
      <div class="flex">
        <div class="flex-shrink-0">
          <svg class="h-5 w-5 text-success-400" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd"/>
          </svg>
        </div>
        <div class="ml-3">
          <p class="text-sm text-success-800">{{ success }}</p>
        </div>
      </div>
    </div>

  </div>
</template>

<script setup>
import { ref, computed, defineEmits } from 'vue'
import { passkeyApi } from '../../services/passkeyApi.js'

const emit = defineEmits(['success', 'error'])

// Props
const props = defineProps({
  userEmail: {
    type: String,
    default: ''
  },
  showEmailInput: {
    type: Boolean,
    default: true
  }
})

// State
const authenticating = ref(false)
const email = ref(props.userEmail)
const error = ref('')
const success = ref('')

// Computed
const browserCompatibility = computed(() => passkeyApi.getBrowserCompatibility())
const isWebAuthnSupported = computed(() => browserCompatibility.value.isSupported)

// Authenticate with passkey
async function authenticateWithPasskey() {
  if (!isWebAuthnSupported.value) {
    const compatibility = browserCompatibility.value
    error.value = `Passkeys are not supported on ${compatibility.browserInfo} (${compatibility.platform}). Please upgrade your browser or use password login.`
    emit('error', error.value)
    return
  }

  // Use email from props if available, otherwise require email input
  const userIdentifier = props.userEmail || email.value
  if (!userIdentifier) {
    error.value = 'Please enter your email address to authenticate with passkeys'
    return
  }

  // Email validation
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!emailRegex.test(userIdentifier)) {
    error.value = 'Please enter a valid email address'
    return
  }

  try {
    authenticating.value = true
    error.value = ''
    success.value = ''

    const response = await passkeyApi.authenticateWithPasskey(userIdentifier)

    if (response.success) {
      success.value = 'Authentication successful! Signing you in...'

      // Emit success event with login data
      emit('success', {
        token: response.token,
        refresh_token: response.refresh_token,
        user: response.user,
        security_level: response.security_level || 'maximum',
        passkey_used: true
      })
    } else {
      error.value = response.message || 'Passkey authentication failed'
      emit('error', error.value)
    }
  } catch (err) {
    console.error('Passkey authentication error:', err)

    // Enhanced error handling for different scenarios
    let errorMessage = 'Failed to authenticate with passkey'

    if (err.message.includes('cancelled by user')) {
      errorMessage = 'Passkey authentication was cancelled. Please try again.'
    } else if (err.message.includes('not support')) {
      errorMessage = 'This device or browser does not support passkeys. Please use password login.'
    } else if (err.message.includes('security restrictions')) {
      errorMessage = 'Authentication failed due to security restrictions. Please check your device settings.'
    } else if (err.message.includes('aborted')) {
      errorMessage = 'Authentication was interrupted. Please try again.'
    } else if (err.message.includes('timeout')) {
      errorMessage = 'Authentication timed out. Please try again.'
    } else if (err.message.includes('network') || err.message.includes('fetch')) {
      errorMessage = 'Network error. Please check your connection and try again.'
    } else if (err.message.includes('User not found')) {
      errorMessage = 'No account found with this email address. Please register first or use password login.'
    } else if (err.message) {
      errorMessage = err.message
    }

    error.value = errorMessage
    emit('error', error.value)
  } finally {
    authenticating.value = false
  }
}

// Clear error when email changes
function clearError() {
  error.value = ''
  success.value = ''
}

// Watch email changes
import { watch } from 'vue'
watch(email, clearError)
watch(() => props.userEmail, (newEmail) => {
  email.value = newEmail
  clearError()
})

// Expose functions for parent component
defineExpose({
  authenticateWithPasskey,
  clearError
})
</script>

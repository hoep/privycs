<template>
  <div class="bg-background p-6 rounded-lg border border-border">
    <div class="flex items-center justify-between mb-6">
      <div>
        <h3 class="text-lg font-medium text-text">Passkeys</h3>
        <p class="text-sm text-text-secondary">Manage your passkeys for passwordless authentication</p>
      </div>
      <button
        type="button"
        @click="openAddPasskey"
        :disabled="false"
        class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <svg class="w-4 h-4 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6"/>
        </svg>
        Add Passkey
      </button>
    </div>

    <!-- Browser compatibility warning -->
    <div v-if="!isWebAuthnSupported" class="mb-6 p-4 bg-warning-50 border border-warning-200 rounded-md">
      <div class="flex">
        <div class="flex-shrink-0">
          <svg class="h-5 w-5 text-warning-400" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clip-rule="evenodd"/>
          </svg>
        </div>
        <div class="ml-3">
          <h3 class="text-sm font-medium text-warning-800">Browser Not Supported</h3>
          <div class="mt-2 text-sm text-warning-700">
            <p>Your browser doesn't support passkeys. Please use Chrome 67+, Firefox 60+, Safari 14+, or Edge 79+.</p>
            <p class="mt-1">Current browser: {{ browserInfo.browserInfo }} on {{ browserInfo.platform }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Passkeys List -->
    <div v-if="loading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <div v-else-if="!passkeys || passkeys.length === 0" class="text-center py-8">
      <svg class="mx-auto h-12 w-12 text-text-tertiary" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z"/>
      </svg>
      <h3 class="mt-4 text-sm font-medium text-text">No passkeys</h3>
      <p class="mt-2 text-sm text-text-secondary">Get started by adding your first passkey.</p>
      <div class="mt-4">
        <button
          @click="openAddPasskey"
          :disabled="false"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
        >
          Add Your First Passkey
        </button>
      </div>
    </div>

    <ul role="list" class="divide-y divide-border">
      <li
        v-for="passkey in passkeys"
        :key="passkey.id"
        class="flex items-center justify-between gap-x-6 py-5 hover:bg-surface-tertiary"
      >
        <div class="flex min-w-0 gap-x-4">
          <div class="flex-shrink-0 flex items-center justify-center w-10 h-10 rounded-lg bg-primary-50 dark:bg-primary-900/20">
            <KeyIcon v-if="passkey.deviceType.icon === 'key'" class="w-5 h-5 text-primary-600 dark:text-primary-400" />
            <FingerPrintIcon v-else-if="passkey.deviceType.icon === 'fingerprint'" class="w-5 h-5 text-primary-600 dark:text-primary-400" />
            <ComputerDesktopIcon v-else-if="passkey.deviceType.icon === 'computer'" class="w-5 h-5 text-primary-600 dark:text-primary-400" />
            <DevicePhoneMobileIcon v-else-if="passkey.deviceType.icon === 'device-phone'" class="w-5 h-5 text-primary-600 dark:text-primary-400" />
            <ShieldCheckIcon v-else class="w-5 h-5 text-primary-600 dark:text-primary-400" />
          </div>
          <div class="min-w-0 flex-auto">
            <div class="flex items-center gap-x-2">
              <p class="text-sm/6 font-semibold text-text">{{ passkey.name }}</p>
              <p class="mt-0.5 rounded-md bg-success-50 dark:bg-success-400/10 px-1.5 py-0.5 text-xs font-medium text-success-700 dark:text-success-400 ring-1 ring-inset ring-success-600/20 dark:ring-success-500/20">{{ passkey.deviceType.label }}</p>
            </div>
            <p class="mt-1 truncate text-xs/5 text-text-secondary">
              Created {{ passkey.createdAt }}<span v-if="passkey.lastUsed !== 'Never'"> • Last used {{ passkey.lastUsed }}</span>
            </p>
          </div>
        </div>
        <div class="flex flex-none items-center gap-x-4">
          <button
            @click="deletePasskey(passkey)"
            class="rounded-md bg-surface-tertiary px-2.5 py-1.5 text-sm font-semibold text-error-600 ring-1 ring-inset ring-border hover:bg-error-50"
          >
            <svg class="w-4 h-4 mr-1 inline" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"/>
            </svg>
            Delete
          </button>
        </div>
      </li>
    </ul>

    <!-- Add Passkey Modal -->
    <div v-if="showAddPasskey" class="fixed inset-0 z-50 bg-black/50 dark:bg-black/70 backdrop-blur-sm">
      <div class="flex items-center justify-center min-h-screen p-4">
        <div class="bg-surface dark:bg-surface rounded-xl shadow-xl border border-border dark:border-border p-6 max-w-md w-full">
          <div class="flex items-start mb-6">
            <div class="flex-shrink-0">
              <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <svg class="h-6 w-6 text-primary-600 dark:text-primary-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z"/>
                </svg>
              </div>
            </div>
            <div class="ml-4">
              <h3 class="text-lg font-semibold text-text dark:text-text">Add New Passkey</h3>
              <p class="mt-1 text-sm text-text-secondary dark:text-text-secondary">Create a secure passkey for passwordless authentication</p>
            </div>
          </div>

          <div class="mb-6">
            <label for="passkey-name" class="block text-sm font-medium text-text dark:text-text mb-2">
              Passkey Name
            </label>
            <input
              id="passkey-name"
              v-model="newPasskeyName"
              type="text"
              placeholder="e.g., YubiKey, iPhone, Windows Hello"
              class="w-full px-3 py-2 bg-background dark:bg-background border border-border dark:border-border rounded-md text-text dark:text-text placeholder-text-tertiary dark:placeholder-text-tertiary focus:ring-2 focus:ring-primary-500 dark:focus:ring-primary-400 focus:border-primary-500 dark:focus:border-primary-400 disabled:opacity-50 disabled:bg-surface-secondary dark:disabled:bg-surface-secondary"
              :disabled="registering"
            />
            <p class="mt-2 text-xs text-text-tertiary dark:text-text-tertiary">Give your passkey a recognizable name</p>
          </div>

          <!-- Error display -->
          <div v-if="registrationError" class="mb-6 p-4 bg-primary-50 dark:bg-primary-900/20 border border-error-200 dark:border-error-800 rounded-lg">
            <div class="flex">
              <div class="flex-shrink-0">
                <svg class="h-5 w-5 text-error-400 dark:text-error-300" fill="currentColor" viewBox="0 0 20 20">
                  <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd"/>
                </svg>
              </div>
              <div class="ml-3">
                <p class="text-sm text-error-800 dark:text-error-200">{{ registrationError }}</p>
              </div>
            </div>
          </div>

          <!-- Actions -->
          <div class="flex space-x-3">
            <button
              type="button"
              @click="addPasskey"
              :disabled="registering || !newPasskeyName.trim()"
              class="flex-1 inline-flex justify-center items-center px-4 py-2 border border-transparent text-sm font-medium rounded-lg text-white bg-primary-600 hover:bg-primary-700 dark:bg-primary-500 dark:hover:bg-primary-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 dark:focus:ring-offset-surface disabled:opacity-50 disabled:cursor-not-allowed transition-colors duration-200"
            >
              <svg v-if="registering" class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ registering ? 'Creating...' : 'Create Passkey' }}
            </button>
            <button
              type="button"
              @click="closeAddPasskey"
              :disabled="registering"
              class="inline-flex justify-center px-4 py-2 border border-border dark:border-border text-sm font-medium rounded-lg text-text-secondary dark:text-text-secondary bg-background dark:bg-background hover:bg-surface-secondary dark:hover:bg-surface-secondary focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 dark:focus:ring-offset-surface disabled:opacity-50 transition-colors duration-200"
            >
              Cancel
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Delete Confirmation Modal -->
    <div v-if="passkeyToDelete" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
        <div class="fixed inset-0 bg-black/50 dark:bg-black/70 backdrop-blur-sm transition-opacity" @click="passkeyToDelete = null"></div>

        <div class="inline-block align-bottom bg-surface dark:bg-surface rounded-lg text-left overflow-hidden shadow-xl border border-border dark:border-border transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
          <div class="bg-surface dark:bg-surface px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
            <div class="sm:flex sm:items-start">
              <div class="mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-error-100 dark:bg-error-900/20 sm:mx-0 sm:h-10 sm:w-10">
                <svg class="h-6 w-6 text-primary-600 dark:text-primary-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L4.732 15.5c-.77.833.192 2.5 1.732 2.5z"/>
                </svg>
              </div>
              <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left">
                <h3 class="text-lg leading-6 font-medium text-text">Delete Passkey</h3>
                <div class="mt-2">
                  <p class="text-sm text-text-secondary">
                    Are you sure you want to delete "{{ passkeyToDelete.name }}"? This action cannot be undone.
                  </p>
                </div>
              </div>
            </div>
          </div>
          <div class="bg-surface-secondary dark:bg-surface-secondary px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
            <button
              @click="confirmDelete"
              :disabled="deleting"
              class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-error-600 dark:bg-error-600 text-base font-medium text-white hover:bg-error-700 dark:hover:bg-error-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-error-500 dark:focus:ring-error-400 focus:ring-offset-surface sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50"
            >
              {{ deleting ? 'Deleting...' : 'Delete' }}
            </button>
            <button
              @click="passkeyToDelete = null"
              :disabled="deleting"
              class="mt-3 w-full inline-flex justify-center rounded-md border border-border dark:border-border shadow-sm px-4 py-2 bg-background dark:bg-background text-base font-medium text-text-secondary dark:text-text-secondary hover:bg-surface-secondary dark:hover:bg-surface-secondary focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 dark:focus:ring-primary-400 focus:ring-offset-surface sm:mt-0 sm:ml-3 sm:w-auto sm:text-sm disabled:opacity-50"
            >
              Cancel
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed, watch } from 'vue'
import { passkeyApi } from '../../services/passkeyApi.js'
import { useToast } from '../../composables/useToast.js'
import { KeyIcon, FingerPrintIcon, ComputerDesktopIcon, DevicePhoneMobileIcon, ShieldCheckIcon } from '@heroicons/vue/24/outline'

const { addToast } = useToast()

// State
const passkeys = ref([])
const loading = ref(true)
const showAddPasskey = ref(false)
const newPasskeyName = ref('')
const registering = ref(false)
const registrationError = ref('')
const passkeyToDelete = ref(null)
const deleting = ref(false)

// DEBUG: Watch removed for testing

// Browser compatibility
const isWebAuthnSupported = computed(() => passkeyApi.isWebAuthnSupported())
const browserInfo = ref(passkeyApi.getBrowserCompatibility())

// Load passkeys
async function loadPasskeys() {
  try {
    loading.value = true
    const response = await passkeyApi.listPasskeys()
    if (response.success) {
      passkeys.value = (response.passkeys || []).map(pk => passkeyApi.formatPasskeyForDisplay(pk))
    }
  } catch (error) {
    console.error('Failed to load passkeys:', error)
    addToast({
      type: 'error',
      title: 'Error Loading Passkeys',
      message: error.message || 'Failed to load your passkeys',
      duration: 5000
    })
  } finally {
    loading.value = false
  }
}

// TEST function removed - using real addPasskey

// Add passkey
async function addPasskey() {
  if (!newPasskeyName.value.trim()) {
    registrationError.value = 'Please enter a name for your passkey'
    return
  }

  // Validate passkey name
  if (newPasskeyName.value.trim().length < 2) {
    registrationError.value = 'Passkey name must be at least 2 characters long'
    return
  }

  if (newPasskeyName.value.trim().length > 50) {
    registrationError.value = 'Passkey name must be less than 50 characters'
    return
  }

  try {
    registering.value = true
    registrationError.value = ''

    await passkeyApi.registerPasskey(newPasskeyName.value.trim())

    addToast({
      type: 'success',
      title: 'Passkey Added',
      message: `"${newPasskeyName.value}" has been successfully added to your account`,
      duration: 5000
    })

    closeAddPasskey()
    await loadPasskeys()
  } catch (error) {
    console.error('Failed to register passkey:', error)
    console.error('Error details:', {
      name: error.name,
      message: error.message,
      stack: error.stack
    })

    let errorMessage = 'Failed to register passkey'

    if (error.message.includes('cancelled by user')) {
      errorMessage = 'Passkey registration was cancelled. Please try again.'
    } else if (error.message.includes('not supported')) {
      errorMessage = 'This device does not support passkeys. Please use a compatible device.'
    } else if (error.message.includes('security restrictions')) {
      errorMessage = 'Registration failed due to security restrictions. Please check your device settings.'
    } else if (error.message.includes('timeout')) {
      errorMessage = 'Registration timed out. Please try again.'
    } else if (error.message.includes('network')) {
      errorMessage = 'Network error. Please check your connection and try again.'
    } else if (error.message) {
      errorMessage = error.message
    }

    registrationError.value = errorMessage
    addToast({
      type: 'error',
      title: 'Registration Failed',
      message: errorMessage,
      duration: 5000
    })
  } finally {
    registering.value = false
  }
}

// Open add passkey modal
function openAddPasskey() {
  showAddPasskey.value = true
  newPasskeyName.value = ''
  registrationError.value = ''
}

// Close add passkey modal
function closeAddPasskey() {
  showAddPasskey.value = false
  newPasskeyName.value = ''
  registrationError.value = ''
  registering.value = false
}

// Delete passkey
function deletePasskey(passkey) {
  passkeyToDelete.value = passkey
}

// Confirm delete
async function confirmDelete() {
  if (!passkeyToDelete.value) return

  try {
    deleting.value = true
    await passkeyApi.deletePasskey(passkeyToDelete.value.id)

    addToast({
      type: 'success',
      title: 'Passkey Deleted',
      message: `"${passkeyToDelete.value.name}" has been removed from your account`,
      duration: 5000
    })

    passkeyToDelete.value = null
    await loadPasskeys()
  } catch (error) {
    console.error('Failed to delete passkey:', error)
    addToast({
      type: 'error',
      title: 'Error Deleting Passkey',
      message: error.message || 'Failed to delete passkey',
      duration: 5000
    })
  } finally {
    deleting.value = false
  }
}

// Load passkeys on mount
onMounted(() => {
  loadPasskeys()
})
</script>

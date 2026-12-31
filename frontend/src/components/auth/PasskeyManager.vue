<template>
  <div class="scard">
    <div class="scard-h">
      <span class="ci">
        <KeyIcon />
      </span>
      <div>
        <b>Passkeys</b>
        <div class="sub">Manage your passkeys for passwordless authentication</div>
      </div>
      <button
        type="button"
        @click="openAddPasskey"
        :disabled="false"
        class="btn btn-primary btn-sm"
        style="margin-left:auto"
      >
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6"/>
        </svg>
        Add Passkey
      </button>
    </div>

    <div class="scard-b">
      <!-- Browser compatibility warning -->
      <div
        v-if="!isWebAuthnSupported"
        style="display:flex;gap:12px;margin-bottom:18px;padding:14px 16px;border-radius:12px;border:1px solid rgba(245,158,11,.3);background:rgba(245,158,11,.08)"
      >
        <div class="flex-shrink-0">
          <svg class="h-5 w-5" style="color:var(--warn-fg)" fill="currentColor" viewBox="0 0 20 20">
            <path fill-rule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clip-rule="evenodd"/>
          </svg>
        </div>
        <div>
          <div class="ttl" style="color:var(--warn-fg)">Browser Not Supported</div>
          <p class="txt" style="margin-top:6px">Your browser doesn't support passkeys. Please use Chrome 67+, Firefox 60+, Safari 14+, or Edge 79+.</p>
          <p class="txt-xs" style="margin-top:4px">Current browser: {{ browserInfo.browserInfo }} on {{ browserInfo.platform }}</p>
        </div>
      </div>

      <!-- Passkeys List -->
      <div v-if="loading" class="flex justify-center py-8">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2" style="border-color:var(--teal)"></div>
      </div>

      <div v-else-if="!passkeys || passkeys.length === 0" class="text-center py-8">
        <svg class="mx-auto h-12 w-12" style="color:var(--fg-4)" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z"/>
        </svg>
        <div class="ttl" style="margin-top:14px">No passkeys</div>
        <p class="txt" style="margin-top:6px">Get started by adding your first passkey.</p>
        <div class="mt-4">
          <button
            @click="openAddPasskey"
            :disabled="false"
            class="btn btn-primary btn-sm"
            style="display:inline-flex"
          >
            Add Your First Passkey
          </button>
        </div>
      </div>

      <div v-else>
        <div
          v-for="passkey in passkeys"
          :key="passkey.id"
          class="prow"
        >
          <span class="pi">
            <KeyIcon v-if="passkey.deviceType.icon === 'key'" class="w-5 h-5" />
            <FingerPrintIcon v-else-if="passkey.deviceType.icon === 'fingerprint'" class="w-5 h-5" />
            <ComputerDesktopIcon v-else-if="passkey.deviceType.icon === 'computer'" class="w-5 h-5" />
            <DevicePhoneMobileIcon v-else-if="passkey.deviceType.icon === 'device-phone'" class="w-5 h-5" />
            <ShieldCheckIcon v-else class="w-5 h-5" />
          </span>
          <div class="pm">
            <b>{{ passkey.name }}</b>
            <span>
              Created {{ passkey.createdAt }}<template v-if="passkey.lastUsed !== tr('Never')"> · Last used {{ passkey.lastUsed }}</template>
            </span>
          </div>
          <span class="st active">{{ passkey.deviceType.label }}</span>
          <button
            @click="deletePasskey(passkey)"
            class="btn btn-ghost btn-sm"
            style="margin-left:12px"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"/>
            </svg>
            Delete
          </button>
        </div>
      </div>
    </div>

    <!-- Add Passkey Modal -->
    <div v-if="showAddPasskey" class="fixed inset-0 z-50 bg-overlay backdrop-blur-sm">
      <div class="flex items-center justify-center min-h-screen p-4">
        <div class="dlg dlg--sm">
          <div class="dlg-head">
            <span class="gi">
              <KeyIcon />
            </span>
            <div>
              <span class="k"><span class="br">[</span> ADD PASSKEY <span class="br">]</span></span>
              <h2>Add New Passkey</h2>
              <p class="sub">Create a secure passkey for passwordless authentication</p>
            </div>
            <button type="button" class="x" aria-label="Close" @click="closeAddPasskey">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>

          <div class="dlg-body">
            <div>
              <label for="passkey-name" class="flabel">
                Passkey Name
              </label>
              <input
                id="passkey-name"
                v-model="newPasskeyName"
                type="text"
                placeholder="e.g., YubiKey, iPhone, Windows Hello"
                class="inp"
                :disabled="registering"
              />
              <p class="fhint">Give your passkey a recognizable name</p>
            </div>
            <div style="margin-top:18px">
              <OwnerProofField ref="proofField" v-model="proof" field-id="passkey" />
            </div>
            <PasskeyLockoutHint />

            <!-- Error display -->
            <div
              v-if="registrationError"
              style="margin-top:18px;padding:14px 16px;border-radius:12px;border:1px solid rgba(239,68,68,.3);background:rgba(239,68,68,.08)"
            >
              <div class="flex">
                <div class="flex-shrink-0">
                  <svg class="h-5 w-5" style="color:var(--danger-fg)" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd"/>
                  </svg>
                </div>
                <div class="ml-3">
                  <p style="color:var(--danger-fg);font-size:13px;line-height:1.5;margin:0">{{ registrationError }}</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Actions -->
          <div class="dlg-foot dlg-foot--end">
            <button
              type="button"
              @click="closeAddPasskey"
              :disabled="registering"
              class="btn btn-ghost"
            >
              Cancel
            </button>
            <button
              type="button"
              @click="addPasskey"
              :disabled="registering || !newPasskeyName.trim() || !proof"
              class="btn btn-primary"
            >
              <svg v-if="registering" class="animate-spin h-4 w-4" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ registering ? 'Creating...' : 'Create Passkey' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Delete Confirmation Modal -->
    <div v-if="passkeyToDelete" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex items-center justify-center min-h-screen p-4">
        <div class="fixed inset-0 bg-overlay backdrop-blur-sm transition-opacity" @click="passkeyToDelete = null"></div>

        <div class="dlg dlg--sm">
          <div class="dlg-head">
            <span class="gi">
              <ExclamationTriangleIcon />
            </span>
            <div>
              <span class="k"><span class="br">[</span> DELETE PASSKEY <span class="br">]</span></span>
              <h2>Delete Passkey</h2>
            </div>
            <button type="button" class="x" aria-label="Close" @click="passkeyToDelete = null">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>

          <div class="dlg-body">
            <p style="font-size:14px;line-height:1.55;color:var(--fg-2);margin:0">
              Are you sure you want to delete "{{ passkeyToDelete.name }}"? This action cannot be undone.
            </p>
          </div>

          <div class="dlg-foot dlg-foot--end">
            <button
              @click="passkeyToDelete = null"
              :disabled="deleting"
              class="btn btn-ghost"
            >
              Cancel
            </button>
            <button
              @click="confirmDelete"
              :disabled="deleting"
              class="btn btn-danger"
            >
              {{ deleting ? 'Deleting...' : 'Delete' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted, computed, watch } from 'vue'
import { passkeyApi } from '../../services/passkeyApi.js'
import PasskeyLockoutHint from './PasskeyLockoutHint.vue'
import OwnerProofField from '../ui/OwnerProofField.vue'
import { apiErrorText } from '../../utils/apiErrorText.js'
import { useToast } from '../../composables/useToast.js'
import { KeyIcon, FingerPrintIcon, ComputerDesktopIcon, DevicePhoneMobileIcon, ShieldCheckIcon, XMarkIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'

const { addToast } = useToast()

// State
const passkeys = ref([])
const loading = ref(true)
const showAddPasskey = ref(false)
const newPasskeyName = ref('')
const proof = ref(null)
const proofField = ref(null)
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
      title: tr('Error Loading Passkeys'),
      message: error.message || tr('Failed to load your passkeys'),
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
    registrationError.value = tr('Please enter a name for your passkey')
    return
  }

  // Validate passkey name
  if (newPasskeyName.value.trim().length < 2) {
    registrationError.value = tr('Passkey name must be at least 2 characters long')
    return
  }

  if (newPasskeyName.value.trim().length > 50) {
    registrationError.value = tr('Passkey name must be less than 50 characters')
    return
  }

  try {
    registering.value = true
    registrationError.value = ''

    await passkeyApi.registerPasskey(newPasskeyName.value.trim(), proof.value)

    addToast({
      type: 'success',
      title: tr('Passkey Added'),
      message: tr('"{0}" has been successfully added to your account', [newPasskeyName.value]),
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

    let errorMessage = tr('Failed to register passkey')

    if (error.message.includes('cancelled by user')) {
      errorMessage = tr('Passkey registration was cancelled. Please try again.')
    } else if (error.message.includes('not supported')) {
      errorMessage = tr('This device does not support passkeys. Please use a compatible device.')
    } else if (error.message.includes('security restrictions')) {
      errorMessage = tr('Registration failed due to security restrictions. Please check your device settings.')
    } else if (error.message.includes('timeout')) {
      errorMessage = tr('Registration timed out. Please try again.')
    } else if (error.message.includes('network')) {
      errorMessage = tr('Network error. Please check your connection and try again.')
    } else if (error.message) {
      errorMessage = apiErrorText(error)
    }
    proofField.value?.clear()

    registrationError.value = errorMessage
    addToast({
      type: 'error',
      title: tr('Registration Failed'),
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
      title: tr('Passkey Deleted'),
      message: tr('"{0}" has been removed from your account', [passkeyToDelete.value.name]),
      duration: 5000
    })

    passkeyToDelete.value = null
    await loadPasskeys()
  } catch (error) {
    console.error('Failed to delete passkey:', error)
    addToast({
      type: 'error',
      title: tr('Error Deleting Passkey'),
      message: error.message || tr('Failed to delete passkey'),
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

<template>
  <TransitionRoot as="template" :show="true" @after-leave="$emit('close')">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/50 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6 border border-border">
              <div>
                <div class="flex items-center justify-between mb-4">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                    {{ isEditing ? 'Edit Exit Point' : 'Add Exit to ' + provider.name }}
                  </DialogTitle>
                  <button
                    @click="$emit('close')"
                    class="text-text-tertiary hover:text-text-secondary"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <form @submit.prevent="handleSubmit" class="space-y-4">
                  <!-- Exit Name -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Exit Name
                    </label>
                    <input
                      v-model="form.exit_name"
                      @input="validateExitName"
                      type="text"
                      required
                      :class="[
                        'mt-1 block w-full rounded-md shadow-sm dark:bg-surface-secondary dark:text-white sm:text-sm',
                        exitNameError ? 'border-error-500 focus:border-error-500 focus:ring-error-500' : 'border-border focus:border-primary-500 focus:ring-primary-500'
                      ]"
                      placeholder="e.g., US-East, Germany-Frankfurt"
                    />
                    <p v-if="exitNameError" class="mt-1 text-xs text-error-500">{{ exitNameError }}</p>
                  </div>

                  <!-- Remote Host & Port -->
                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Remote Host
                      </label>
                      <input
                        v-model="form.remote_host"
                        type="text"
                        required
                        class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                        placeholder="vpn.example.com"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Remote Port
                      </label>
                      <NumberInput
                        v-model="form.remote_port"
                        :min="1"
                        :max="65535"
                        placeholder="1194"
                        size="md"
                        input-class="mt-1"
                      />
                    </div>
                  </div>

                  <!-- Protocol -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Protocol
                    </label>
                    <select
                      v-model="form.protocol"
                      class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                    >
                      <option value="udp">UDP</option>
                      <option value="tcp">TCP</option>
                    </select>
                  </div>

                  <!-- Authentication (Optional - overrides provider auth) -->
                  <div class="border-t border-border pt-4">
                    <div class="flex items-center justify-between mb-3">
                      <h4 class="text-sm font-medium text-text">Authentication</h4>
                      <span class="text-xs text-text-tertiary">Optional - overrides provider credentials</span>
                    </div>
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Username
                        </label>
                        <input
                          v-model="form.auth_username"
                          type="text"
                          autocomplete="off"
                          class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                          placeholder="VPN username"
                        />
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text">
                          Password
                        </label>
                        <div class="relative mt-1">
                          <input
                            v-model="form.auth_password"
                            :type="showPassword ? 'text' : 'password'"
                            autocomplete="new-password"
                            class="block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm pr-10"
                            :placeholder="isEditing && hasExistingPassword ? 'Enter new password to change' : 'VPN password'"
                          />
                          <button
                            v-if="form.auth_password"
                            type="button"
                            @click="showPassword = !showPassword"
                            class="absolute inset-y-0 right-0 flex items-center pr-3 text-text-tertiary hover:text-text-secondary"
                          >
                            <EyeSlashIcon v-if="showPassword" class="h-4 w-4" />
                            <EyeIcon v-else class="h-4 w-4" />
                          </button>
                          <span
                            v-else-if="isEditing && hasExistingPassword"
                            class="absolute inset-y-0 right-0 flex items-center pr-3 text-success-500"
                            title="Password is already set"
                          >
                            <CheckIcon class="h-4 w-4" />
                          </span>
                        </div>
                        <p v-if="isEditing && hasExistingPassword && !form.auth_password" class="mt-1 text-xs text-success-600 dark:text-success-400">
                          Password already set. Leave empty to keep current.
                        </p>
                        <p v-else-if="isEditing && hasExistingPassword && form.auth_password" class="mt-1 text-xs text-warning-600 dark:text-warning-400">
                          New password will replace the existing one.
                        </p>
                      </div>
                    </div>
                    <p class="mt-2 text-xs text-text-tertiary">
                      {{ isEditing ? 'Leave both empty to use provider-level authentication.' : 'Leave empty to use provider-level authentication. Required for most commercial VPN providers.' }}
                    </p>
                  </div>

                  <!-- Location -->
                  <div class="grid grid-cols-3 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Country Code
                      </label>
                      <input
                        v-model="form.country_code"
                        type="text"
                        required
                        maxlength="2"
                        class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm uppercase"
                        placeholder="US"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text">
                        City (optional)
                      </label>
                      <input
                        v-model="form.city"
                        type="text"
                        class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                        placeholder="New York"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text">
                        Region (optional)
                      </label>
                      <input
                        v-model="form.region"
                        type="text"
                        class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm"
                        placeholder="NY"
                      />
                    </div>
                  </div>

                  <!-- Extra Config -->
                  <div>
                    <label class="block text-sm font-medium text-text">
                      Extra Configuration (optional)
                    </label>
                    <textarea
                      v-model="form.extra_config"
                      rows="3"
                      class="mt-1 block w-full rounded-md border-border shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-surface-secondary dark:border-border dark:text-white sm:text-sm font-mono text-xs"
                      placeholder="Additional OpenVPN directives, one per line"
                    ></textarea>
                  </div>

                  <!-- Error Display -->
                  <div v-if="error" class="rounded-md bg-error-50 dark:bg-error-900/50 p-4">
                    <div class="flex">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                      <div class="ml-3">
                        <h3 class="text-sm font-medium text-error-800 dark:text-error-200">{{ error }}</h3>
                      </div>
                    </div>
                  </div>

                  <!-- Actions -->
                  <div class="mt-5 sm:mt-6 sm:grid sm:grid-flow-row-dense sm:grid-cols-2 sm:gap-3">
                    <button
                      type="submit"
                      :disabled="submitting"
                      class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 sm:col-start-2 disabled:opacity-50"
                    >
                      <span v-if="submitting" class="flex items-center">
                        <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        {{ isEditing ? 'Saving...' : 'Creating...' }}
                      </span>
                      <span v-else>{{ isEditing ? 'Save Changes' : 'Add Exit' }}</span>
                    </button>
                    <button
                      type="button"
                      @click="$emit('close')"
                      class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary sm:col-start-1 sm:mt-0"
                    >
                      Cancel
                    </button>
                  </div>
                </form>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import { XMarkIcon, ExclamationCircleIcon, EyeIcon, EyeSlashIcon, CheckIcon } from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'

const props = defineProps({
  provider: {
    type: Object,
    required: true
  },
  exit: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'created', 'updated'])

// Determine if we're in edit mode
const isEditing = computed(() => !!props.exit)

// Check if the exit has an existing password set (backend returns has_auth_password flag)
const hasExistingPassword = computed(() => {
  if (!props.exit) return false
  return props.exit.has_auth_password === true
})

const form = ref({
  exit_name: '',
  remote_host: '',
  remote_port: 1194,
  protocol: 'udp',
  country_code: '',
  city: '',
  region: '',
  extra_config: '',
  auth_username: '',
  auth_password: ''
})

const submitting = ref(false)
const error = ref('')
const showPassword = ref(false)
const exitNameError = ref('')

// Initialize form with exit data when editing
onMounted(() => {
  if (props.exit) {
    form.value = {
      exit_name: props.exit.exit_name || '',
      remote_host: props.exit.server_hostname || props.exit.server_ip || props.exit.remote_host || '',
      remote_port: props.exit.port || props.exit.remote_port || 1194,
      protocol: props.exit.protocol || 'udp',
      country_code: props.exit.country_code || '',
      city: props.exit.city || '',
      region: props.exit.region || '',
      extra_config: props.exit.extra_config || '',
      auth_username: props.exit.auth_username || '',
      auth_password: '' // Don't pre-fill password for security
    }
  }
})

// Validate exit name for namespace-safe characters (used for Linux network namespace naming)
function validateExitName() {
  const name = form.value.exit_name
  exitNameError.value = ''

  if (!name) {
    return true // Empty is handled by required attribute
  }

  if (name.length < 2) {
    exitNameError.value = 'Exit name must be at least 2 characters'
    return false
  }

  if (name.length > 64) {
    exitNameError.value = 'Exit name must be at most 64 characters'
    return false
  }

  // Only allow alphanumeric, hyphens, and underscores (namespace-safe)
  const validPattern = /^[a-zA-Z0-9][a-zA-Z0-9_-]*$/
  if (!validPattern.test(name)) {
    exitNameError.value = 'Exit name can only contain letters, numbers, hyphens, and underscores'
    return false
  }

  // Detect placeholder patterns
  const placeholderPattern = /^(insert|your|placeholder|example|xxx|replace|todo|fixme|change_me|edit_this|test|exit|name)$/i
  if (placeholderPattern.test(name)) {
    exitNameError.value = 'Please provide a meaningful exit name (not a placeholder)'
    return false
  }

  return true
}

async function handleSubmit() {
  submitting.value = true
  error.value = ''

  // Validate exit name before submitting
  if (!validateExitName()) {
    submitting.value = false
    return
  }

  try {
    const data = {
      provider_id: props.provider.id,
      exit_name: form.value.exit_name,
      remote_host: form.value.remote_host,
      remote_port: form.value.remote_port,
      protocol: form.value.protocol,
      country_code: form.value.country_code.toUpperCase()
    }

    if (form.value.city) {
      data.city = form.value.city
    }
    if (form.value.region) {
      data.region = form.value.region
    }
    if (form.value.extra_config) {
      data.extra_config = form.value.extra_config
    }
    // Add per-exit authentication credentials if provided
    if (form.value.auth_username) {
      data.auth_username = form.value.auth_username
    }
    if (form.value.auth_password) {
      data.auth_password = form.value.auth_password
    }

    if (isEditing.value) {
      // Update existing exit
      await openvpnOverlayApi.updateExit(props.exit.id, data)
      emit('updated')
    } else {
      // Create new exit
      await openvpnOverlayApi.createExit(data)
      emit('created')
    }
  } catch (err) {
    error.value = err.message || (isEditing.value ? 'Failed to update exit' : 'Failed to create exit')
  } finally {
    submitting.value = false
  }
}
</script>

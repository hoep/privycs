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
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-900 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
              <div>
                <div class="flex items-center justify-between mb-4">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                    Add OpenVPN Provider
                  </DialogTitle>
                  <button
                    @click="$emit('close')"
                    class="text-gray-400 hover:text-gray-500 dark:hover:text-gray-300"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>

                <form @submit.prevent="handleSubmit" class="space-y-6">
                  <!-- Agent Selection -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      Target Agent
                    </label>
                    <select
                      v-model="form.agent_id"
                      required
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                    >
                      <option value="" disabled>Select an agent</option>
                      <option v-for="agent in agents" :key="agent.agent_id" :value="agent.agent_id">
                        {{ agent.agent_id }} ({{ agent.location || 'Unknown' }})
                      </option>
                    </select>
                    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                      The agent that will manage this VPN provider
                    </p>
                  </div>

                  <!-- Basic Info -->
                  <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        Provider Name
                      </label>
                      <input
                        v-model="form.name"
                        type="text"
                        required
                        class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                        placeholder="e.g., NordVPN, Mullvad"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        Provider Type
                      </label>
                      <select
                        v-model="form.provider_type"
                        class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                      >
                        <option value="commercial">Commercial VPN</option>
                        <option value="self_hosted">Self-Hosted</option>
                        <option value="p2p">Peer-to-Peer</option>
                      </select>
                    </div>
                  </div>

                  <!-- Authentication Type -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      Authentication Type
                    </label>
                    <select
                      v-model="form.auth_type"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                    >
                      <option value="certificate">Certificate Only</option>
                      <option value="userpass">Username/Password</option>
                      <option value="certificate_userpass">Certificate + Password</option>
                    </select>
                  </div>

                  <!-- CA Certificate -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      CA Certificate
                    </label>
                    <textarea
                      v-model="form.ca_certificate"
                      required
                      rows="4"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm font-mono text-xs"
                      placeholder="-----BEGIN CERTIFICATE-----
...
-----END CERTIFICATE-----"
                    ></textarea>
                  </div>

                  <!-- Client Certificate (optional) -->
                  <div v-if="form.auth_type === 'certificate' || form.auth_type === 'certificate_userpass'">
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      Client Certificate
                    </label>
                    <textarea
                      v-model="form.client_certificate"
                      rows="4"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm font-mono text-xs"
                      placeholder="-----BEGIN CERTIFICATE-----
...
-----END CERTIFICATE-----"
                    ></textarea>
                  </div>

                  <!-- Client Key (optional) -->
                  <div v-if="form.auth_type === 'certificate' || form.auth_type === 'certificate_userpass'">
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      Client Private Key
                    </label>
                    <textarea
                      v-model="form.client_key"
                      rows="4"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm font-mono text-xs"
                      placeholder="-----BEGIN PRIVATE KEY-----
...
-----END PRIVATE KEY-----"
                    ></textarea>
                  </div>

                  <!-- TLS Auth Key (optional) -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      TLS Auth Key (optional)
                    </label>
                    <textarea
                      v-model="form.tls_auth_key"
                      rows="3"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm font-mono text-xs"
                      placeholder="-----BEGIN OpenVPN Static key V1-----
...
-----END OpenVPN Static key V1-----"
                    ></textarea>
                    <div v-if="form.tls_auth_key" class="mt-2">
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        TLS Auth Direction
                      </label>
                      <select
                        v-model="form.tls_auth_direction"
                        class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                      >
                        <option :value="null">None</option>
                        <option :value="0">0 (Server)</option>
                        <option :value="1">1 (Client)</option>
                      </select>
                    </div>
                  </div>

                  <!-- Username/Password -->
                  <div v-if="form.auth_type === 'userpass' || form.auth_type === 'certificate_userpass'" class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        Username
                      </label>
                      <input
                        v-model="form.username"
                        type="text"
                        class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        Password
                      </label>
                      <input
                        v-model="form.password"
                        type="password"
                        class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 dark:bg-gray-800 dark:border-gray-600 dark:text-white sm:text-sm"
                      />
                    </div>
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
                      :disabled="submitting || !form.agent_id"
                      class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 sm:col-start-2 disabled:opacity-50"
                    >
                      <span v-if="submitting" class="flex items-center">
                        <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                        </svg>
                        Creating...
                      </span>
                      <span v-else>Create Provider</span>
                    </button>
                    <button
                      type="button"
                      @click="$emit('close')"
                      class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-700 hover:bg-gray-50 dark:hover:bg-gray-700 sm:col-start-1 sm:mt-0"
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
import { ref, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import { XMarkIcon, ExclamationCircleIcon } from '@heroicons/vue/24/outline'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'
import gatewayService from '@/services/gateway.service'

const emit = defineEmits(['close', 'created'])

const agents = ref([])
const form = ref({
  agent_id: '',
  name: '',
  provider_type: 'commercial',
  auth_type: 'certificate',
  ca_certificate: '',
  client_certificate: '',
  client_key: '',
  tls_auth_key: '',
  tls_auth_direction: null,
  username: '',
  password: ''
})

const submitting = ref(false)
const error = ref('')

async function loadAgents() {
  try {
    const response = await gatewayService.getAgents()
    agents.value = response.agents || []
    // Auto-select first agent if only one
    if (agents.value.length === 1) {
      form.value.agent_id = agents.value[0].agent_id
    }
  } catch (err) {
    console.error('Failed to load agents:', err)
  }
}

async function handleSubmit() {
  submitting.value = true
  error.value = ''

  try {
    const data = {
      name: form.value.name,
      provider_type: form.value.provider_type,
      auth_type: form.value.auth_type,
      ca_certificate: form.value.ca_certificate
    }

    if (form.value.client_certificate) {
      data.client_certificate = form.value.client_certificate
    }
    if (form.value.client_key) {
      data.client_key = form.value.client_key
    }
    if (form.value.tls_auth_key) {
      data.tls_auth_key = form.value.tls_auth_key
      data.tls_auth_direction = form.value.tls_auth_direction
    }
    if (form.value.username) {
      data.username = form.value.username
    }
    if (form.value.password) {
      data.password = form.value.password
    }

    await openvpnOverlayApi.createProvider(form.value.agent_id, data)
    emit('created')
  } catch (err) {
    error.value = err.message || 'Failed to create provider'
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadAgents()
})
</script>

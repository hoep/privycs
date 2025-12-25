<template>
  <TransitionRoot :show="show" as="template">
    <Dialog as="div" class="relative z-50" @close="handleClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-gray-500 bg-opacity-75 dark:bg-gray-900 dark:bg-opacity-80 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-3xl sm:p-6">
              <!-- Close Button -->
              <div class="absolute right-0 top-0 pr-4 pt-4">
                <button
                  type="button"
                  class="rounded-md bg-white dark:bg-gray-800 text-gray-400 hover:text-gray-500 dark:hover:text-gray-300"
                  @click="handleClose"
                >
                  <span class="sr-only">Close</span>
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <!-- Header -->
              <div class="sm:flex sm:items-start">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-warning-100 dark:bg-warning-900/30 sm:mx-0 sm:h-10 sm:w-10">
                  <ShieldCheckIcon class="h-6 w-6 text-warning-600 dark:text-warning-400" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                    Import OpenVPN Provider
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-gray-500 dark:text-gray-400">
                      Upload an OpenVPN configuration file (.ovpn) to add a new overlay provider.
                    </p>
                  </div>
                </div>
              </div>

              <!-- Step Indicator -->
              <div class="mt-6">
                <nav aria-label="Progress">
                  <ol class="flex items-center">
                    <li v-for="(stepItem, index) in steps" :key="stepItem.name" :class="[index !== steps.length - 1 ? 'pr-8 sm:pr-20' : '', 'relative']">
                      <template v-if="step > index + 1">
                        <div class="absolute inset-0 flex items-center" aria-hidden="true">
                          <div class="h-0.5 w-full bg-primary-600" />
                        </div>
                        <div class="relative flex h-8 w-8 items-center justify-center rounded-full bg-primary-600">
                          <CheckIcon class="h-5 w-5 text-white" aria-hidden="true" />
                        </div>
                      </template>
                      <template v-else-if="step === index + 1">
                        <div class="absolute inset-0 flex items-center" aria-hidden="true">
                          <div class="h-0.5 w-full bg-gray-200 dark:bg-gray-700" />
                        </div>
                        <div class="relative flex h-8 w-8 items-center justify-center rounded-full border-2 border-primary-600 bg-white dark:bg-gray-800">
                          <span class="text-primary-600 font-medium text-sm">{{ index + 1 }}</span>
                        </div>
                      </template>
                      <template v-else>
                        <div class="absolute inset-0 flex items-center" aria-hidden="true">
                          <div class="h-0.5 w-full bg-gray-200 dark:bg-gray-700" />
                        </div>
                        <div class="relative flex h-8 w-8 items-center justify-center rounded-full border-2 border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-800">
                          <span class="text-gray-500 dark:text-gray-400 text-sm">{{ index + 1 }}</span>
                        </div>
                      </template>
                      <span class="hidden sm:block absolute top-10 text-xs text-gray-500 dark:text-gray-400 whitespace-nowrap" :class="index === 0 ? '-left-2' : '-left-4'">
                        {{ stepItem.name }}
                      </span>
                    </li>
                  </ol>
                </nav>
              </div>

              <!-- Step 1: File Upload -->
              <div v-if="step === 1" class="mt-8">
                <div
                  class="relative rounded-lg border-2 border-dashed border-gray-300 dark:border-gray-600 p-6 hover:border-primary-400 dark:hover:border-primary-500 transition-colors"
                  :class="{ 'border-primary-500 dark:border-primary-400 bg-primary-50 dark:bg-primary-900/20': isDragging }"
                  @drop.prevent="handleDrop"
                  @dragover.prevent="isDragging = true"
                  @dragleave="isDragging = false"
                >
                  <div class="text-center">
                    <DocumentArrowUpIcon class="mx-auto h-12 w-12 text-gray-400 dark:text-gray-500" />
                    <div class="mt-4 flex text-sm leading-6 text-gray-600 dark:text-gray-400 justify-center">
                      <label
                        for="ovpn-file-upload"
                        class="relative cursor-pointer rounded-md font-semibold text-primary-600 dark:text-primary-400 hover:text-primary-500"
                      >
                        <span>Upload .ovpn file</span>
                        <input
                          id="ovpn-file-upload"
                          name="ovpn-file-upload"
                          type="file"
                          accept=".ovpn,.conf"
                          class="sr-only"
                          @change="handleFileSelect"
                        />
                      </label>
                      <p class="pl-1">or drag and drop</p>
                    </div>
                    <p class="text-xs leading-5 text-gray-600 dark:text-gray-500">OpenVPN .ovpn or .conf files</p>
                  </div>
                </div>

                <!-- Selected File Info -->
                <div v-if="selectedFile" class="mt-4 rounded-md bg-success-50 dark:bg-success-900/20 p-4">
                  <div class="flex items-center">
                    <CheckCircleIcon class="h-5 w-5 text-success-400 flex-shrink-0" />
                    <div class="ml-3 flex-1">
                      <p class="text-sm font-medium text-success-800 dark:text-success-300">
                        {{ selectedFile.name }}
                      </p>
                      <p class="mt-1 text-sm text-success-700 dark:text-success-400">
                        {{ formatFileSize(selectedFile.size) }}
                      </p>
                    </div>
                    <button
                      type="button"
                      @click="clearFile"
                      class="ml-3 inline-flex rounded-md bg-success-50 dark:bg-success-900/20 p-1.5 text-success-500 hover:bg-success-100 dark:hover:bg-success-900/30"
                    >
                      <XMarkIcon class="h-5 w-5" />
                    </button>
                  </div>
                </div>

                <!-- Analysis Result -->
                <div v-if="analysis" class="mt-4 rounded-md bg-info-50 dark:bg-info-900/20 p-4">
                  <h4 class="text-sm font-medium text-info-800 dark:text-info-300 mb-2">Configuration Analysis</h4>
                  <dl class="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
                    <div>
                      <dt class="text-info-600 dark:text-info-400">Provider</dt>
                      <dd class="font-medium text-info-900 dark:text-info-200">{{ analysis.provider.name }}</dd>
                    </div>
                    <div>
                      <dt class="text-info-600 dark:text-info-400">Server</dt>
                      <dd class="font-medium text-info-900 dark:text-info-200">{{ analysis.config.remotes[0]?.host || 'N/A' }}</dd>
                    </div>
                    <div>
                      <dt class="text-info-600 dark:text-info-400">Protocol</dt>
                      <dd class="font-medium text-info-900 dark:text-info-200">{{ analysis.summary.protocol.toUpperCase() }} {{ analysis.summary.port }}</dd>
                    </div>
                    <div>
                      <dt class="text-info-600 dark:text-info-400">Cipher</dt>
                      <dd class="font-medium text-info-900 dark:text-info-200">{{ analysis.summary.cipher || 'Default' }}</dd>
                    </div>
                    <div v-if="analysis.geo.countryName">
                      <dt class="text-info-600 dark:text-info-400">Location</dt>
                      <dd class="font-medium text-info-900 dark:text-info-200">
                        {{ analysis.geo.city ? analysis.geo.city + ', ' : '' }}{{ analysis.geo.countryName }}
                      </dd>
                    </div>
                    <div>
                      <dt class="text-info-600 dark:text-info-400">Auth Type</dt>
                      <dd class="font-medium text-info-900 dark:text-info-200">{{ analysis.summary.authType }}</dd>
                    </div>
                  </dl>

                  <!-- Warnings -->
                  <div v-if="analysis.validation.warnings.length > 0" class="mt-3 border-t border-info-200 dark:border-info-800 pt-3">
                    <p class="text-xs font-medium text-warning-700 dark:text-warning-400 mb-1">Notes:</p>
                    <ul class="text-xs text-warning-600 dark:text-warning-500 list-disc list-inside">
                      <li v-for="warning in analysis.validation.warnings" :key="warning">{{ warning }}</li>
                    </ul>
                  </div>
                </div>
              </div>

              <!-- Step 2: External Files & Credentials -->
              <div v-if="step === 2" class="mt-8 space-y-6">
                <!-- External Files Upload (if needed) -->
                <div v-if="analysis?.validation.hasExternalFiles" class="space-y-4">
                  <h4 class="text-sm font-medium text-gray-900 dark:text-white">Upload External Files</h4>
                  <p class="text-sm text-gray-500 dark:text-gray-400">
                    Your configuration references external files. Please upload them:
                  </p>

                  <!-- CA Certificate -->
                  <div v-if="analysis.config.ca.file && !analysis.config.ca.inline">
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      CA Certificate ({{ analysis.config.ca.file }}) <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-1 flex items-center gap-2">
                      <input
                        type="file"
                        accept=".crt,.pem,.cer"
                        @change="handleCaFileSelect"
                        class="block w-full text-sm text-gray-500 dark:text-gray-400
                          file:mr-4 file:py-2 file:px-4
                          file:rounded-md file:border-0
                          file:text-sm file:font-semibold
                          file:bg-primary-50 file:text-primary-700
                          dark:file:bg-primary-900/30 dark:file:text-primary-400
                          hover:file:bg-primary-100 dark:hover:file:bg-primary-900/50"
                      />
                      <CheckCircleIcon v-if="form.caCertificate" class="h-5 w-5 text-success-500 flex-shrink-0" />
                    </div>
                  </div>

                  <!-- TLS Auth Key -->
                  <div v-if="analysis.config.tlsAuth.file && !analysis.config.tlsAuth.inline">
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      TLS Auth Key ({{ analysis.config.tlsAuth.file }})
                    </label>
                    <div class="mt-1 flex items-center gap-2">
                      <input
                        type="file"
                        accept=".key,.pem"
                        @change="handleTlsAuthFileSelect"
                        class="block w-full text-sm text-gray-500 dark:text-gray-400
                          file:mr-4 file:py-2 file:px-4
                          file:rounded-md file:border-0
                          file:text-sm file:font-semibold
                          file:bg-primary-50 file:text-primary-700
                          dark:file:bg-primary-900/30 dark:file:text-primary-400
                          hover:file:bg-primary-100 dark:hover:file:bg-primary-900/50"
                      />
                      <CheckCircleIcon v-if="form.tlsAuthKey" class="h-5 w-5 text-success-500 flex-shrink-0" />
                    </div>
                  </div>
                </div>

                <!-- Credentials -->
                <div class="space-y-4">
                  <div class="flex items-center justify-between">
                    <h4 class="text-sm font-medium text-gray-900 dark:text-white">Authentication Credentials</h4>
                    <a
                      v-if="authHints.helpUrl"
                      :href="authHints.helpUrl"
                      target="_blank"
                      class="text-xs text-primary-600 dark:text-primary-400 hover:underline flex items-center gap-1"
                    >
                      Get credentials <ArrowTopRightOnSquareIcon class="h-3 w-3" />
                    </a>
                  </div>

                  <!-- Provider-specific hint box -->
                  <div v-if="authHints.example" class="rounded-md bg-warning-50 dark:bg-warning-900/20 p-3">
                    <div class="flex">
                      <InformationCircleIcon class="h-5 w-5 text-warning-400 flex-shrink-0" />
                      <div class="ml-3 text-sm">
                        <p class="text-warning-700 dark:text-warning-300">
                          <strong>{{ authHints.name }}</strong>: {{ authHints.usernameHint }}
                        </p>
                        <p class="mt-1 text-warning-600 dark:text-warning-400">
                          Example: Username = <code class="bg-warning-100 dark:bg-warning-900/50 px-1 rounded">{{ authHints.example.username }}</code>,
                          Password = <code class="bg-warning-100 dark:bg-warning-900/50 px-1 rounded">{{ authHints.example.password }}</code>
                        </p>
                      </div>
                    </div>
                  </div>

                  <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        {{ authHints.usernameLabel || 'Username' }} <span class="text-error-500">*</span>
                      </label>
                      <input
                        type="text"
                        v-model="form.username"
                        :placeholder="authHints.usernameHint"
                        class="mt-1 block w-full rounded-md border-0 py-1.5 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-white dark:bg-gray-700"
                      />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                        {{ authHints.passwordLabel || 'Password' }} <span class="text-error-500">*</span>
                      </label>
                      <div class="relative mt-1">
                        <input
                          :type="showPassword ? 'text' : 'password'"
                          v-model="form.password"
                          :placeholder="authHints.passwordHint"
                          class="block w-full rounded-md border-0 py-1.5 pr-10 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-white dark:bg-gray-700"
                        />
                        <button
                          type="button"
                          @click="showPassword = !showPassword"
                          class="absolute inset-y-0 right-0 flex items-center pr-3"
                        >
                          <EyeIcon v-if="!showPassword" class="h-5 w-5 text-gray-400" />
                          <EyeSlashIcon v-else class="h-5 w-5 text-gray-400" />
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Step 3: Provider Settings -->
              <div v-if="step === 3" class="mt-8 space-y-6">
                <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <div class="sm:col-span-2">
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      Provider Name <span class="text-error-500">*</span>
                    </label>
                    <input
                      type="text"
                      v-model="form.providerName"
                      placeholder="e.g., Mullvad Vienna"
                      class="mt-1 block w-full rounded-md border-0 py-1.5 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-white dark:bg-gray-700"
                    />
                  </div>

                  <div class="sm:col-span-2">
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      Description
                    </label>
                    <input
                      type="text"
                      v-model="form.description"
                      placeholder="Optional description"
                      class="mt-1 block w-full rounded-md border-0 py-1.5 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-white dark:bg-gray-700"
                    />
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      Country Code <span class="text-error-500">*</span>
                    </label>
                    <input
                      type="text"
                      v-model="form.countryCode"
                      maxlength="2"
                      placeholder="DE, US, AT..."
                      class="mt-1 block w-full rounded-md border-0 py-1.5 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-white dark:bg-gray-700 uppercase"
                    />
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      City
                    </label>
                    <input
                      type="text"
                      v-model="form.city"
                      placeholder="Vienna, Frankfurt..."
                      class="mt-1 block w-full rounded-md border-0 py-1.5 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-white dark:bg-gray-700"
                    />
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                      Agent
                    </label>
                    <select
                      v-model="form.agentId"
                      class="mt-1 block w-full rounded-md border-0 py-1.5 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-white dark:bg-gray-700"
                    >
                      <option value="">Select agent...</option>
                      <option v-for="agent in agents" :key="agent.agent_id" :value="agent.agent_id">
                        {{ agent.hostname || agent.agent_id }}
                      </option>
                    </select>
                  </div>

                  <div class="flex items-center gap-4">
                    <div class="flex items-center">
                      <input
                        id="use-dco"
                        type="checkbox"
                        v-model="form.useDco"
                        class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-600"
                      />
                      <label for="use-dco" class="ml-2 block text-sm text-gray-700 dark:text-gray-300">
                        Enable DCO
                      </label>
                    </div>
                    <div class="flex items-center">
                      <input
                        id="autostart"
                        type="checkbox"
                        v-model="form.autostart"
                        class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-600"
                      />
                      <label for="autostart" class="ml-2 block text-sm text-gray-700 dark:text-gray-300">
                        Autostart Exit
                      </label>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Error Display -->
              <div v-if="error" class="mt-4 rounded-md bg-error-50 dark:bg-error-900/20 p-4">
                <div class="flex">
                  <ExclamationCircleIcon class="h-5 w-5 text-error-400 flex-shrink-0" />
                  <div class="ml-3">
                    <p class="text-sm text-error-800 dark:text-error-300">{{ error }}</p>
                  </div>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="mt-6 flex justify-between">
                <button
                  v-if="step > 1"
                  type="button"
                  @click="step--"
                  class="inline-flex items-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600"
                >
                  <ArrowLeftIcon class="h-4 w-4 mr-1" />
                  Back
                </button>
                <div v-else></div>

                <div class="flex gap-3">
                  <button
                    type="button"
                    :disabled="importing"
                    @click="handleClose"
                    class="inline-flex justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50"
                  >
                    Cancel
                  </button>
                  <button
                    v-if="step < 3"
                    type="button"
                    :disabled="!canProceed"
                    @click="step++"
                    class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    Next
                    <ArrowRightIcon class="h-4 w-4 ml-1" />
                  </button>
                  <button
                    v-else
                    type="button"
                    :disabled="!canImport || importing"
                    @click="handleImport"
                    class="inline-flex items-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed"
                  >
                    <span v-if="importing" class="flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Importing...
                    </span>
                    <span v-else>Import Provider</span>
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  XMarkIcon,
  DocumentArrowUpIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  ShieldCheckIcon,
  CheckIcon,
  ArrowLeftIcon,
  ArrowRightIcon,
  EyeIcon,
  EyeSlashIcon,
  InformationCircleIcon,
  ArrowTopRightOnSquareIcon
} from '@heroicons/vue/24/outline'
import {
  analyzeOpenVPNConfig,
  extractProviderData,
  extractExitData,
  PROVIDER_AUTH_HINTS
} from '@/utils/openvpnConfigParser'
import { apiRequest } from '@/config/api'

const props = defineProps({
  show: {
    type: Boolean,
    required: true
  }
})

const emit = defineEmits(['close', 'imported'])

// Step management
const step = ref(1)
const steps = [
  { name: 'Upload' },
  { name: 'Credentials' },
  { name: 'Settings' }
]

// File handling
const selectedFile = ref(null)
const configContent = ref('')
const analysis = ref(null)
const isDragging = ref(false)

// Form data
const form = ref({
  providerName: '',
  description: '',
  countryCode: '',
  city: '',
  agentId: '',
  username: '',
  password: '',
  caCertificate: '',
  tlsAuthKey: '',
  useDco: true,
  autostart: false
})

// UI state
const error = ref(null)
const importing = ref(false)
const showPassword = ref(false)
const agents = ref([])

// Computed
const authHints = computed(() => {
  if (!analysis.value) return PROVIDER_AUTH_HINTS.custom
  return PROVIDER_AUTH_HINTS[analysis.value.provider.type] || PROVIDER_AUTH_HINTS.custom
})

const canProceed = computed(() => {
  if (step.value === 1) {
    return selectedFile.value && analysis.value && analysis.value.validation.valid
  }
  if (step.value === 2) {
    // Check external files
    if (analysis.value?.config.ca.file && !analysis.value?.config.ca.inline && !form.value.caCertificate) {
      return false
    }
    // Check credentials
    return form.value.username && form.value.password
  }
  return true
})

const canImport = computed(() => {
  return form.value.providerName && form.value.countryCode && form.value.agentId
})

// Methods
const handleFileSelect = (event) => {
  const file = event.target.files[0]
  if (file) processFile(file)
}

const handleDrop = (event) => {
  isDragging.value = false
  const file = event.dataTransfer.files[0]
  if (file) processFile(file)
}

const processFile = async (file) => {
  error.value = null

  if (!file.name.endsWith('.ovpn') && !file.name.endsWith('.conf')) {
    error.value = 'Please select a valid OpenVPN .ovpn or .conf file'
    return
  }

  if (file.size > 1024 * 1024) {
    error.value = 'File size must be less than 1MB'
    return
  }

  selectedFile.value = file

  // Read and analyze
  const reader = new FileReader()
  reader.onload = (e) => {
    configContent.value = e.target.result
    try {
      analysis.value = analyzeOpenVPNConfig(configContent.value)

      // Pre-fill form with detected values
      form.value.providerName = analysis.value.provider.name
      if (analysis.value.geo.countryCode) {
        form.value.countryCode = analysis.value.geo.countryCode
      }
      if (analysis.value.geo.city) {
        form.value.city = analysis.value.geo.city
      }

      // Set CA cert if inline
      if (analysis.value.config.ca.inline) {
        form.value.caCertificate = analysis.value.config.ca.inline
      }

      // Set TLS auth if inline
      if (analysis.value.config.tlsAuth.inline) {
        form.value.tlsAuthKey = analysis.value.config.tlsAuth.inline
      }

      if (!analysis.value.validation.valid) {
        error.value = analysis.value.validation.errors.join(', ')
      }
    } catch (err) {
      error.value = `Failed to parse configuration: ${err.message}`
    }
  }
  reader.onerror = () => {
    error.value = 'Failed to read file'
  }
  reader.readAsText(file)
}

const handleCaFileSelect = async (event) => {
  const file = event.target.files[0]
  if (!file) return

  const reader = new FileReader()
  reader.onload = (e) => {
    form.value.caCertificate = e.target.result
  }
  reader.readAsText(file)
}

const handleTlsAuthFileSelect = async (event) => {
  const file = event.target.files[0]
  if (!file) return

  const reader = new FileReader()
  reader.onload = (e) => {
    form.value.tlsAuthKey = e.target.result
  }
  reader.readAsText(file)
}

const clearFile = () => {
  selectedFile.value = null
  configContent.value = ''
  analysis.value = null
  error.value = null
  step.value = 1
  form.value = {
    providerName: '',
    description: '',
    countryCode: '',
    city: '',
    agentId: form.value.agentId, // Keep agent selection
    username: '',
    password: '',
    caCertificate: '',
    tlsAuthKey: '',
    useDco: true,
    autostart: false
  }
}

const handleImport = async () => {
  if (!analysis.value || !canImport.value) return

  importing.value = true
  error.value = null

  try {
    // 1. Create provider
    const providerData = {
      agent_id: form.value.agentId,
      name: form.value.providerName,
      description: form.value.description || `${form.value.providerName} OpenVPN Provider`,
      provider_type: analysis.value.provider.type,
      auth_type: analysis.value.summary.authType,
      ca_certificate: form.value.caCertificate,
      tls_auth_key: form.value.tlsAuthKey || '',
      tls_auth_direction: analysis.value.config.tlsAuth.direction?.toString() || '',
      username: form.value.username,
      password: form.value.password,
      default_cipher: analysis.value.config.cipher || 'AES-256-GCM',
      default_auth: analysis.value.config.auth || 'SHA512',
      use_dco: form.value.useDco,
      extra_options: analysis.value.config.extraOptions.join('\n'),
      enabled: true
    }

    const providerResult = await apiRequest('/api/v1/openvpn-overlay/providers', {
      method: 'POST',
      body: JSON.stringify(providerData)
    })

    if (!providerResult.success) {
      throw new Error(providerResult.message || 'Failed to create provider')
    }

    const providerId = providerResult.id

    // 2. Create exit points for each remote
    const exitPromises = analysis.value.config.remotes.map(async (remote, index) => {
      const geo = extractExitData(analysis.value.config, providerId, {
        countryCode: form.value.countryCode,
        countryName: getCountryName(form.value.countryCode),
        city: form.value.city,
        autostart: form.value.autostart && index === 0 // Only autostart first exit
      })[index]

      return apiRequest('/api/v1/openvpn-overlay/exits', {
        method: 'POST',
        body: JSON.stringify(geo)
      })
    })

    await Promise.all(exitPromises)

    emit('imported', {
      providerId,
      providerName: form.value.providerName,
      exitCount: analysis.value.config.remotes.length
    })

    handleClose()
  } catch (err) {
    error.value = err.message || 'Failed to import provider'
  } finally {
    importing.value = false
  }
}

const handleClose = () => {
  if (!importing.value) {
    clearFile()
    emit('close')
  }
}

const formatFileSize = (bytes) => {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i]
}

const getCountryName = (code) => {
  const countries = {
    'AT': 'Austria', 'AU': 'Australia', 'BE': 'Belgium', 'BR': 'Brazil',
    'CA': 'Canada', 'CH': 'Switzerland', 'CZ': 'Czech Republic', 'DE': 'Germany',
    'DK': 'Denmark', 'ES': 'Spain', 'FI': 'Finland', 'FR': 'France',
    'GB': 'United Kingdom', 'HK': 'Hong Kong', 'HU': 'Hungary', 'IE': 'Ireland',
    'IL': 'Israel', 'IN': 'India', 'IT': 'Italy', 'JP': 'Japan',
    'KR': 'South Korea', 'LU': 'Luxembourg', 'MX': 'Mexico', 'NL': 'Netherlands',
    'NO': 'Norway', 'NZ': 'New Zealand', 'PL': 'Poland', 'PT': 'Portugal',
    'RO': 'Romania', 'RS': 'Serbia', 'RU': 'Russia', 'SE': 'Sweden',
    'SG': 'Singapore', 'UA': 'Ukraine', 'US': 'United States', 'ZA': 'South Africa'
  }
  return countries[code?.toUpperCase()] || code
}

const loadAgents = async () => {
  try {
    const data = await apiRequest('/api/v1/agents')
    agents.value = data.agents || []
    // Auto-select first agent if only one
    if (agents.value.length === 1) {
      form.value.agentId = agents.value[0].agent_id
    }
  } catch (err) {
    console.error('Failed to load agents:', err)
  }
}

onMounted(() => {
  loadAgents()
})
</script>

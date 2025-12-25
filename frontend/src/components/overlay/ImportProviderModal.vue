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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl sm:p-6">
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

              <div class="sm:flex sm:items-start">
                <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-secondary-100 dark:bg-secondary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                  <ArrowUpTrayIcon class="h-6 w-6 text-secondary-600 dark:text-secondary-400" />
                </div>
                <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                  <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                    Import VPN Provider
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-gray-500 dark:text-gray-400">
                      Upload a WireGuard configuration file to add a new overlay provider.
                    </p>
                  </div>
                </div>
              </div>

              <!-- File Upload Area -->
              <div class="mt-6">
                <div
                  class="relative rounded-lg border-2 border-dashed border-gray-300 dark:border-gray-600 p-6 hover:border-primary-400 dark:hover:border-primary-500 transition-colors"
                  :class="{ 'border-primary-500 dark:border-primary-400 bg-primary-50 dark:bg-primary-900/20': isDragging }"
                  @drop.prevent="handleDrop"
                  @dragover.prevent="isDragging = true"
                  @dragleave="isDragging = false"
                >
                  <div class="text-center">
                    <DocumentArrowUpIcon class="mx-auto h-12 w-12 text-gray-400 dark:text-gray-500" />
                    <div class="mt-4 flex text-sm leading-6 text-gray-600 dark:text-gray-400">
                      <label
                        for="file-upload"
                        class="relative cursor-pointer rounded-md font-semibold text-primary-600 dark:text-primary-400 hover:text-primary-500"
                      >
                        <span>Upload a file</span>
                        <input
                          id="file-upload"
                          name="file-upload"
                          type="file"
                          accept=".conf"
                          class="sr-only"
                          @change="handleFileSelect"
                        />
                      </label>
                      <p class="pl-1">or drag and drop</p>
                    </div>
                    <p class="text-xs leading-5 text-gray-600 dark:text-gray-500">WireGuard .conf files only</p>
                  </div>
                </div>

                <!-- Selected File Info -->
                <div v-if="selectedFile" class="mt-4 rounded-md bg-success-50 dark:bg-success-900/20 p-4">
                  <div class="flex">
                    <div class="flex-shrink-0">
                      <CheckCircleIcon class="h-5 w-5 text-success-400" />
                    </div>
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

                <!-- Error Display -->
                <div v-if="error" class="mt-4 rounded-md bg-error-50 dark:bg-error-900/20 p-4">
                  <div class="flex">
                    <div class="flex-shrink-0">
                      <ExclamationCircleIcon class="h-5 w-5 text-error-400" />
                    </div>
                    <div class="ml-3">
                      <p class="text-sm text-error-800 dark:text-error-300">{{ error }}</p>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Configuration Override Fields -->
              <div v-if="selectedFile" class="mt-6">
                <div>
                  <label for="country-code" class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                    Country Code <span class="text-error-500">*</span>
                  </label>
                  <input
                    type="text"
                    id="country-code"
                    v-model="form.countryCode"
                    placeholder="DE, US, FR, etc."
                    maxlength="2"
                    required
                    class="mt-1 block w-full rounded-md border-0 py-1.5 text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-white dark:bg-gray-700 uppercase"
                  />
                  <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                    ISO 3166-1 alpha-2 country code for this peer. Each peer will run in an isolated network namespace.
                  </p>
                </div>
              </div>

              <!-- Action Buttons -->
              <div class="mt-6 sm:flex sm:flex-row-reverse gap-3">
                <button
                  type="button"
                  :disabled="!selectedFile || uploading"
                  @click="handleImport"
                  class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 disabled:opacity-50 disabled:cursor-not-allowed sm:w-auto"
                >
                  <span v-if="uploading" class="flex items-center">
                    <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                    </svg>
                    Importing...
                  </span>
                  <span v-else>Import Provider</span>
                </button>
                <button
                  type="button"
                  :disabled="uploading"
                  @click="handleClose"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 disabled:opacity-50 disabled:cursor-not-allowed sm:mt-0 sm:w-auto"
                >
                  Cancel
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  ArrowUpTrayIcon,
  XMarkIcon,
  DocumentArrowUpIcon,
  CheckCircleIcon,
  ExclamationCircleIcon
} from '@heroicons/vue/24/outline'
import overlayApi from '@/services/overlayApi'

const props = defineProps({
  show: {
    type: Boolean,
    required: true
  }
})

const emit = defineEmits(['close', 'imported'])

const selectedFile = ref(null)
const uploading = ref(false)
const error = ref(null)
const isDragging = ref(false)

const form = ref({
  countryCode: ''
})

const handleFileSelect = (event) => {
  const file = event.target.files[0]
  if (file) {
    processFile(file)
  }
}

const handleDrop = (event) => {
  isDragging.value = false
  const file = event.dataTransfer.files[0]
  if (file) {
    processFile(file)
  }
}

const processFile = (file) => {
  error.value = null

  if (!file.name.endsWith('.conf')) {
    error.value = 'Please select a valid WireGuard .conf file'
    return
  }

  if (file.size > 1024 * 1024) {
    error.value = 'File size must be less than 1MB'
    return
  }

  selectedFile.value = file
}

const clearFile = () => {
  selectedFile.value = null
  form.value.countryCode = ''
  error.value = null
}

const handleImport = async () => {
  if (!selectedFile.value) {
    error.value = 'Please select a file'
    return
  }

  uploading.value = true
  error.value = null

  try {
    const reader = new FileReader()
    reader.onload = async (e) => {
      try {
        const configContent = e.target.result
        const base64Content = btoa(configContent)

        // Validate country code (required)
        const countryCode = form.value.countryCode?.trim().toUpperCase()
        if (!countryCode || countryCode.length !== 2) {
          error.value = 'Country code is required (2-letter ISO code, e.g., DE, US, FR)'
          uploading.value = false
          return
        }

        const payload = {
          config_file: base64Content,
          country_code: countryCode
        }

        const result = await overlayApi.importOverlayInterface(payload)

        // Show success message with interface and peer info
        if (result.is_duplicate) {
          error.value = `Peer already exists in namespace "${result.peer_namespace}".`
        } else {
          emit('imported', result)
          handleClose()
        }
      } catch (err) {
        // Better error messages
        let errorMessage = err.message || 'Failed to import provider'

        if (errorMessage.includes('already exists')) {
          errorMessage = 'This provider configuration already exists. Please use a different configuration or delete the existing provider first.'
        } else if (errorMessage.includes('validation failed')) {
          errorMessage = 'Invalid configuration file. Please check the file format and try again.'
        }

        error.value = errorMessage
      } finally {
        uploading.value = false
      }
    }

    reader.onerror = () => {
      error.value = 'Failed to read file'
      uploading.value = false
    }

    reader.readAsText(selectedFile.value)
  } catch (err) {
    error.value = err.message || 'Failed to import provider'
    uploading.value = false
  }
}

const handleClose = () => {
  if (!uploading.value) {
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
</script>

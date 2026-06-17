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
        <div class="fixed inset-0 ip-backdrop transition-opacity" />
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
            <DialogPanel class="set-scope ip-panel w-full max-w-2xl transform transition-all">
              <div class="ip-body">
                <button
                  type="button"
                  class="ip-close"
                  @click="handleClose"
                >
                  <span class="sr-only">Close</span>
                  <XMarkIcon class="h-5 w-5" />
                </button>

                <div class="kick" style="margin-bottom:6px">[ IMPORT PROVIDER ]</div>
                <DialogTitle as="h3" class="ttl ip-title">
                  Import VPN Provider
                </DialogTitle>
                <p class="txt ip-sub">
                  Upload a WireGuard configuration file to add a new overlay provider.
                </p>

                <!-- File Upload Area -->
                <div class="ip-section">
                  <div
                    class="ip-drop"
                    :class="{ 'is-drag': isDragging }"
                    @drop.prevent="handleDrop"
                    @dragover.prevent="isDragging = true"
                    @dragleave="isDragging = false"
                  >
                    <div class="ip-drop-inner">
                      <DocumentArrowUpIcon class="ip-drop-icon" />
                      <div class="ip-drop-cta">
                        <label for="file-upload" class="ip-drop-link">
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
                        <span>or drag and drop</span>
                      </div>
                      <p class="fh">WireGuard .conf files only</p>
                    </div>
                  </div>

                  <!-- Selected File Info -->
                  <div v-if="selectedFile" class="ip-file">
                    <CheckCircleIcon class="h-5 w-5 ip-file-icon" />
                    <div class="ip-file-meta">
                      <p class="ttl">{{ selectedFile.name }}</p>
                      <p class="txt-xs">{{ formatFileSize(selectedFile.size) }}</p>
                    </div>
                    <button type="button" class="ip-file-x" @click="clearFile">
                      <XMarkIcon class="h-5 w-5" />
                    </button>
                  </div>

                  <!-- Error Display -->
                  <div v-if="error" class="ip-error">
                    <ExclamationCircleIcon class="h-5 w-5 ip-error-icon" />
                    <p class="txt ip-error-text">{{ error }}</p>
                  </div>
                </div>

                <!-- Configuration Override Fields -->
                <div v-if="selectedFile" class="ip-section">
                  <label for="country-code" class="fl">
                    Country Code <span class="ip-req">*</span>
                  </label>
                  <input
                    type="text"
                    id="country-code"
                    v-model="form.countryCode"
                    placeholder="DE, US, FR, etc."
                    maxlength="2"
                    required
                    class="inp ip-cc"
                  />
                  <p class="fh">
                    ISO 3166-1 alpha-2 country code for this peer. Each peer will run in an isolated network namespace.
                  </p>
                </div>

                <!-- Action Buttons -->
                <div class="ip-actions">
                  <button
                    type="button"
                    :disabled="uploading"
                    @click="handleClose"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    :disabled="!selectedFile || uploading"
                    @click="handleImport"
                    class="btn btn-primary btn-sm"
                  >
                    <span v-if="uploading" class="flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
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
import { ref } from 'vue'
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

<style scoped>
/* Dim backdrop (per console modal spec). */
.ip-backdrop { background: rgba(0, 0, 0, .55); }

/* Panel surface — console token styling. */
.ip-panel {
  position: relative;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  box-shadow: 0 30px 80px -30px rgba(0, 0, 0, .65);
  max-height: 88vh;
  overflow-y: auto;
  scrollbar-width: none;
}
.ip-panel::-webkit-scrollbar { width: 0; height: 0; display: none; }
.ip-body { padding: 24px; }
.ip-title { font-size: 16px; margin-bottom: 6px; }
.ip-sub { margin-bottom: 18px; }

.ip-close {
  position: absolute;
  top: 16px;
  right: 16px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border-radius: 9px;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  cursor: pointer;
  transition: .16s;
}
.ip-close:hover { color: var(--fg); background: var(--surface-2); }

.ip-section { margin-top: 18px; }
.ip-req { color: var(--danger-fg); }
.ip-cc { text-transform: uppercase; }

/* Drag-and-drop zone */
.ip-drop {
  position: relative;
  border: 2px dashed var(--line-2);
  border-radius: 14px;
  padding: 26px;
  transition: .2s;
}
.ip-drop:hover { border-color: var(--line-teal); }
.ip-drop.is-drag { border-color: var(--teal); background: rgba(0, 205, 171, .08); }
.ip-drop-inner { text-align: center; }
.ip-drop-icon { width: 44px; height: 44px; margin: 0 auto; color: var(--fg-3); }
.ip-drop-cta {
  margin-top: 14px;
  display: flex;
  justify-content: center;
  gap: 5px;
  font-size: 14px;
  color: var(--fg-2);
}
.ip-drop-link { font-weight: 600; color: var(--teal); cursor: pointer; }
.ip-drop-link:hover { text-decoration: underline; }

/* Selected file chip */
.ip-file {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 14px;
  padding: 13px 15px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--surface-2);
}
.ip-file-icon { color: var(--ok-fg); flex: none; }
.ip-file-meta { flex: 1; min-width: 0; }
.ip-file-x {
  display: inline-flex;
  padding: 6px;
  border-radius: 8px;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  cursor: pointer;
  transition: .16s;
  flex: none;
}
.ip-file-x:hover { color: var(--fg); background: var(--surface-3); }

/* Error banner */
.ip-error {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-top: 14px;
  padding: 13px 15px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: rgba(239, 68, 68, .08);
}
.ip-error-icon { color: var(--danger-fg); flex: none; }
.ip-error-text { color: var(--danger-fg); }

/* Footer */
.ip-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 22px;
}
</style>

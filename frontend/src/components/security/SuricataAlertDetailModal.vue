<template>
  <TransitionRoot appear :show="true" as="template">
    <Dialog as="div" @close="$emit('close')" class="relative z-50">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black bg-opacity-25" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4 text-center">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="w-full max-w-4xl transform overflow-hidden rounded-2xl bg-white dark:bg-gray-800 text-left align-middle shadow-xl transition-all">
              <!-- Header -->
              <div class="bg-gradient-to-r from-purple-600 to-pink-600 px-6 py-4">
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-3">
                    <component :is="severityIcon" class="h-8 w-8 text-white" />
                    <div>
                      <DialogTitle as="h3" class="text-lg font-bold text-white">
                        Alert Details
                      </DialogTitle>
                      <p class="text-sm text-purple-100">{{ alert.signature }}</p>
                    </div>
                  </div>
                  <button
                    @click="$emit('close')"
                    class="text-white hover:text-gray-200 transition-colors"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Content -->
              <div class="max-h-[calc(100vh-12rem)] overflow-y-auto">
                <div class="p-6 space-y-6">
                  <!-- Alert Information -->
                  <div>
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-3">Alert Information</h4>
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Severity</label>
                        <span :class="severityClasses" class="inline-flex items-center px-3 py-1 rounded-full text-xs font-semibold mt-1">
                          {{ alert.severity }}
                        </span>
                      </div>
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Category</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">{{ formatCategory(alert.category) }}</p>
                      </div>
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Signature ID</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">{{ alert.signature_id }}</p>
                      </div>
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Timestamp</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">{{ formatTimestamp(alert.timestamp) }}</p>
                      </div>
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Action</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">{{ alert.action || 'N/A' }}</p>
                      </div>
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Alert ID</label>
                        <p class="text-sm font-mono text-gray-600 dark:text-gray-400 mt-1">{{ alert.alert_id }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- Network Information -->
                  <div>
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-3">Network Information</h4>
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Source IP</label>
                        <div class="flex items-center space-x-2 mt-1">
                          <p class="text-sm font-mono font-medium text-gray-900 dark:text-white">{{ alert.src_ip }}</p>
                          <button @click="copyToClipboard(alert.src_ip)" class="p-1 hover:bg-gray-100 dark:hover:bg-gray-700 rounded">
                            <ClipboardDocumentIcon class="h-4 w-4 text-gray-400" />
                          </button>
                        </div>
                      </div>
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Source Port</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">{{ alert.src_port || 'N/A' }}</p>
                      </div>
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Destination IP</label>
                        <div class="flex items-center space-x-2 mt-1">
                          <p class="text-sm font-mono font-medium text-gray-900 dark:text-white">{{ alert.dest_ip }}</p>
                          <button @click="copyToClipboard(alert.dest_ip)" class="p-1 hover:bg-gray-100 dark:hover:bg-gray-700 rounded">
                            <ClipboardDocumentIcon class="h-4 w-4 text-gray-400" />
                          </button>
                        </div>
                      </div>
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Destination Port</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">{{ alert.dest_port || 'N/A' }}</p>
                      </div>
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Protocol</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">{{ alert.proto || 'N/A' }}</p>
                      </div>
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Interface</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">{{ alert.in_iface || 'N/A' }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- HTTP Information (if present) -->
                  <div v-if="alert.http">
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-3">HTTP Details</h4>
                    <div class="grid grid-cols-2 gap-4">
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Hostname</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">{{ alert.http.hostname || 'N/A' }}</p>
                      </div>
                      <div>
                        <label class="text-xs text-gray-500 dark:text-gray-400">Method</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white mt-1">{{ alert.http.http_method || 'N/A' }}</p>
                      </div>
                      <div class="col-span-2">
                        <label class="text-xs text-gray-500 dark:text-gray-400">URL</label>
                        <p class="text-sm font-mono text-gray-900 dark:text-white mt-1 break-all">{{ alert.http.url || 'N/A' }}</p>
                      </div>
                      <div class="col-span-2">
                        <label class="text-xs text-gray-500 dark:text-gray-400">User Agent</label>
                        <p class="text-sm font-mono text-gray-900 dark:text-white mt-1 break-all">{{ alert.http.http_user_agent || 'N/A' }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- Payload (if present) -->
                  <div v-if="alert.payload_printable">
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-3">Payload</h4>
                    <div class="bg-gray-50 dark:bg-gray-900 rounded-lg p-4">
                      <pre class="text-xs font-mono text-gray-700 dark:text-gray-300 whitespace-pre-wrap break-all max-h-48 overflow-y-auto">{{ alert.payload_printable }}</pre>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer Actions -->
              <div class="bg-gray-50 dark:bg-gray-900 px-6 py-4 border-t border-gray-200 dark:border-gray-700">
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-3">
                    <button
                      @click="banIP"
                      :disabled="isBanning || alert.auto_ban_triggered"
                      class="inline-flex items-center px-4 py-2 text-sm font-semibold text-white bg-red-600 hover:bg-red-700 disabled:bg-gray-400 rounded-lg transition-colors"
                    >
                      <ShieldExclamationIcon class="h-4 w-4 mr-2" />
                      {{ alert.auto_ban_triggered ? 'Already Banned' : 'Ban Source IP' }}
                    </button>
                    <button
                      @click="copyAlertJSON"
                      class="inline-flex items-center px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700 rounded-lg transition-colors"
                    >
                      <ClipboardDocumentIcon class="h-4 w-4 mr-2" />
                      Copy JSON
                    </button>
                  </div>
                  <button
                    @click="$emit('close')"
                    class="inline-flex items-center px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700 rounded-lg transition-colors"
                  >
                    Close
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

<script>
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
  ClipboardDocumentIcon,
  ShieldExclamationIcon,
  ExclamationCircleIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import { formatCategory as formatCategoryHelper, formatSeverity } from '@/services/suricataApi'
import { useToast } from '@/composables/useToast'

export default {
  name: 'SuricataAlertDetailModal',
  components: {
    Dialog,
    DialogPanel,
    DialogTitle,
    TransitionChild,
    TransitionRoot,
    XMarkIcon,
    ClipboardDocumentIcon,
    ShieldExclamationIcon,
    ExclamationCircleIcon,
    ExclamationTriangleIcon,
    InformationCircleIcon
  },
  props: {
    alert: {
      type: Object,
      required: true
    },
    serverId: {
      type: String,
      required: true
    }
  },
  emits: ['close', 'ban'],
  setup(props, { emit }) {
    const { showToast } = useToast()
    const isBanning = ref(false)

    const severityInfo = formatSeverity(props.alert.severity)
    const severityIcon = ExclamationCircleIcon // Simplified
    const severityClasses = severityInfo.bgColor + ' ' + severityInfo.textColor

    const formatCategory = (category) => {
      return formatCategoryHelper(category)
    }

    const formatTimestamp = (timestamp) => {
      return new Date(timestamp).toLocaleString()
    }

    const copyToClipboard = async (text) => {
      try {
        await navigator.clipboard.writeText(text)
        showToast('Copied to clipboard', 'success')
      } catch (error) {
        showToast('Failed to copy', 'error')
      }
    }

    const copyAlertJSON = async () => {
      try {
        const json = JSON.stringify(props.alert, null, 2)
        await navigator.clipboard.writeText(json)
        showToast('Alert JSON copied to clipboard', 'success')
      } catch (error) {
        showToast('Failed to copy JSON', 'error')
      }
    }

    const banIP = async () => {
      isBanning.value = true
      try {
        emit('ban', props.alert)
        showToast('Ban request sent', 'success')
      } catch (error) {
        showToast('Failed to ban IP', 'error')
      } finally {
        isBanning.value = false
      }
    }

    return {
      isBanning,
      severityIcon,
      severityClasses,
      formatCategory,
      formatTimestamp,
      copyToClipboard,
      copyAlertJSON,
      banIP
    }
  }
}
</script>

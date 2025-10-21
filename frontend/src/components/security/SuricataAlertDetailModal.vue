<template>
  <TransitionRoot as="template" :show="true">
    <Dialog class="relative z-[9998]" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-4xl border border-gray-200 dark:border-gray-700">
              <!-- Header -->
              <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-4">
                    <div :class="[
                      'flex h-12 w-12 items-center justify-center rounded-full',
                      severityBgClass
                    ]">
                      <component :is="severityIcon" class="h-6 w-6" :class="severityIconClass" />
                    </div>
                    <div>
                      <DialogTitle as="h3" class="text-lg font-semibold text-gray-900 dark:text-white">
                        Security Alert Details
                      </DialogTitle>
                      <p class="text-sm text-gray-600 dark:text-gray-400 mt-0.5">
                        {{ alert.signature }}
                      </p>
                    </div>
                  </div>
                  <button
                    @click="$emit('close')"
                    class="rounded-md text-gray-400 hover:text-gray-500 dark:hover:text-gray-300 focus:outline-none transition-colors"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Content -->
              <div class="px-6 py-5 max-h-[calc(100vh-16rem)] overflow-y-auto">
                <div class="space-y-6">
                  <!-- Alert Information -->
                  <div>
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">Alert Information</h4>
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Severity</label>
                        <span :class="severityBadgeClass" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold">
                          {{ alert.severity ? alert.severity.charAt(0).toUpperCase() + alert.severity.slice(1) : 'Unknown' }}
                        </span>
                      </div>
                      <div v-if="alert.threat_category_name" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Threat Category</label>
                        <ThreatCategoryBadge
                          :domain="alert.threat_domain"
                          :category-id="alert.threat_category_id"
                          :category-name="alert.threat_category_name"
                          :subcategory-id="alert.threat_subcategory_id"
                          :subcategory-name="alert.threat_subcategory_name"
                          :severity="alert.threat_severity"
                        />
                      </div>
                      <div v-else class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Category</label>
                        <span class="inline-flex items-center px-2 py-0.5 bg-gray-100 dark:bg-gray-800 text-gray-800 dark:text-gray-300 rounded text-xs font-medium">
                          {{ formatCategory(alert.category) }}
                        </span>
                      </div>
                      <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Alert ID</label>
                        <p class="text-sm font-mono text-gray-600 dark:text-gray-400 truncate">{{ alert.id }}</p>
                      </div>
                      <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Timestamp</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white">{{ formatTimestamp(alert.timestamp) }}</p>
                      </div>
                      <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Signature ID</label>
                        <p class="text-sm font-mono text-gray-600 dark:text-gray-400">{{ alert.signature_id || 'N/A' }}</p>
                      </div>
                      <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Action</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white capitalize">{{ alert.action || 'N/A' }}</p>
                      </div>
                      <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Interface</label>
                        <p class="text-sm font-mono text-gray-600 dark:text-gray-400">{{ alert.in_iface || 'N/A' }}</p>
                      </div>
                      <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Flow ID</label>
                        <p class="text-sm font-mono text-gray-600 dark:text-gray-400">{{ alert.flow_id || 'N/A' }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- Threat Classification (if available) -->
                  <div v-if="alert.threat_domain || alert.threat_severity || alert.threat_priority">
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">Threat Classification</h4>
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div v-if="alert.threat_domain" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Threat Domain</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white">{{ alert.threat_domain }}</p>
                      </div>
                      <div v-if="alert.threat_severity" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Threat Severity</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white capitalize">{{ alert.threat_severity }}</p>
                      </div>
                      <div v-if="alert.threat_priority" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Priority</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white">{{ alert.threat_priority }}/5</p>
                      </div>
                      <div v-if="alert.mitre_tactic_id" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">MITRE ATT&CK Tactic</label>
                        <p class="text-sm font-mono text-gray-900 dark:text-white">{{ alert.mitre_tactic_id }}</p>
                      </div>
                      <div v-if="alert.classification_confidence" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Classification Confidence</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white">{{ Math.round(alert.classification_confidence * 100) }}%</p>
                      </div>
                    </div>
                  </div>

                  <!-- Network Information -->
                  <div>
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">Network Information</h4>
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Source IP:Port</label>
                        <div class="flex items-center space-x-2">
                          <p class="text-sm font-mono font-semibold text-gray-900 dark:text-white">
                            {{ alert.src_ip }}{{ alert.src_port ? ':' + alert.src_port : '' }}
                          </p>
                          <button @click="copyToClipboard(alert.src_ip)" class="p-1 hover:bg-gray-200 dark:hover:bg-gray-700 rounded transition-colors">
                            <ClipboardDocumentIcon class="h-4 w-4 text-gray-400" />
                          </button>
                        </div>
                      </div>
                      <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Destination IP:Port</label>
                        <div class="flex items-center space-x-2">
                          <p class="text-sm font-mono font-semibold text-gray-900 dark:text-white">
                            {{ alert.dest_ip }}{{ alert.dest_port ? ':' + alert.dest_port : '' }}
                          </p>
                          <button @click="copyToClipboard(alert.dest_ip)" class="p-1 hover:bg-gray-200 dark:hover:bg-gray-700 rounded transition-colors">
                            <ClipboardDocumentIcon class="h-4 w-4 text-gray-400" />
                          </button>
                        </div>
                      </div>
                      <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Protocol</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white uppercase">{{ alert.proto || 'N/A' }}</p>
                      </div>
                      <div class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Event Type</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white">{{ alert.event_type || 'N/A' }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- HTTP Details (if available) -->
                  <div v-if="alert.http_hostname || alert.http_url || alert.http_method">
                    <h4 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">HTTP Details</h4>
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div v-if="alert.http_hostname" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Host</label>
                        <p class="text-sm font-mono text-gray-900 dark:text-white break-all">{{ alert.http_hostname }}</p>
                      </div>
                      <div v-if="alert.http_method" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Method</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white">{{ alert.http_method }}</p>
                      </div>
                      <div v-if="alert.http_url" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3 md:col-span-2">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">URL</label>
                        <p class="text-sm font-mono text-gray-900 dark:text-white break-all">{{ alert.http_url }}</p>
                      </div>
                      <div v-if="alert.http_user_agent" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3 md:col-span-2">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">User Agent</label>
                        <p class="text-sm font-mono text-gray-600 dark:text-gray-400 break-all">{{ alert.http_user_agent }}</p>
                      </div>
                      <div v-if="alert.http_status" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-3">
                        <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-1">Status Code</label>
                        <p class="text-sm font-medium text-gray-900 dark:text-white">{{ alert.http_status }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- Payload (if available) -->
                  <div v-if="alert.payload_printable" class="bg-gray-50 dark:bg-gray-900/50 rounded-lg p-4">
                    <label class="block text-xs font-medium text-gray-500 dark:text-gray-400 mb-2">Payload</label>
                    <pre class="text-xs font-mono text-gray-700 dark:text-gray-300 whitespace-pre-wrap break-all">{{ alert.payload_printable }}</pre>
                  </div>

                  <!-- Auto-Ban Status -->
                  <div v-if="alert.auto_ban_triggered || isIpBanned" class="bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800 rounded-lg p-4">
                    <div class="flex items-start space-x-3">
                      <ShieldExclamationIcon class="h-5 w-5 text-amber-600 dark:text-amber-400 flex-shrink-0 mt-0.5" />
                      <div class="flex-1">
                        <h5 class="text-sm font-semibold text-amber-900 dark:text-amber-200">Ban Status</h5>
                        <div class="mt-2 space-y-1">
                          <div v-if="alert.auto_ban_triggered" class="flex items-center space-x-2">
                            <span class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-red-100 dark:bg-red-900/30 text-red-800 dark:text-red-300">
                              Auto-ban triggered
                            </span>
                          </div>
                          <div v-if="isIpBanned" class="flex items-center space-x-2">
                            <span class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-green-100 dark:bg-green-900/30 text-green-800 dark:text-green-300">
                              Currently banned
                            </span>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer Actions -->
              <div class="bg-gray-50 dark:bg-gray-900/50 px-6 py-4 border-t border-gray-200 dark:border-gray-700">
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-3">
                    <button
                      v-if="!isIpBanned"
                      @click="banIP"
                      :disabled="isBanning"
                      class="inline-flex items-center px-4 py-2 text-sm font-semibold rounded-lg transition-colors bg-red-600 hover:bg-red-700 text-white disabled:opacity-50 disabled:cursor-not-allowed"
                    >
                      <ShieldExclamationIcon class="h-4 w-4 mr-2" />
                      {{ isBanning ? 'Banning...' : 'Ban Source IP' }}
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
import { ref, computed } from 'vue'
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
import { formatCategory as formatCategoryHelper } from '@/services/suricataApi'
import { useToast } from '@/composables/useToast'
import ThreatCategoryBadge from '@/components/security/ThreatCategoryBadge.vue'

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
    InformationCircleIcon,
    ThreatCategoryBadge
  },
  props: {
    alert: {
      type: Object,
      required: true
    },
    bannedIps: {
      type: Array,
      default: () => []
    }
  },
  emits: ['close', 'ban'],
  setup(props, { emit }) {
    const { showToast } = useToast()
    const isBanning = ref(false)

    // Severity icon and styling
    const severityMap = {
      critical: {
        icon: ExclamationCircleIcon,
        bgClass: 'bg-red-100 dark:bg-red-900/30',
        iconClass: 'text-red-600 dark:text-red-400',
        badgeClass: 'bg-red-100 dark:bg-red-900/30 text-red-800 dark:text-red-300'
      },
      high: {
        icon: ExclamationTriangleIcon,
        bgClass: 'bg-orange-100 dark:bg-orange-900/30',
        iconClass: 'text-orange-600 dark:text-orange-400',
        badgeClass: 'bg-orange-100 dark:bg-orange-900/30 text-orange-800 dark:text-orange-300'
      },
      medium: {
        icon: InformationCircleIcon,
        bgClass: 'bg-yellow-100 dark:bg-yellow-900/30',
        iconClass: 'text-yellow-600 dark:text-yellow-400',
        badgeClass: 'bg-yellow-100 dark:bg-yellow-900/30 text-yellow-800 dark:text-yellow-300'
      },
      low: {
        icon: InformationCircleIcon,
        bgClass: 'bg-blue-100 dark:bg-blue-900/30',
        iconClass: 'text-blue-600 dark:text-blue-400',
        badgeClass: 'bg-blue-100 dark:bg-blue-900/30 text-blue-800 dark:text-blue-300'
      }
    }

    const severityInfo = computed(() => {
      return severityMap[props.alert.severity] || severityMap.medium
    })

    const severityIcon = computed(() => severityInfo.value.icon)
    const severityBgClass = computed(() => severityInfo.value.bgClass)
    const severityIconClass = computed(() => severityInfo.value.iconClass)
    const severityBadgeClass = computed(() => severityInfo.value.badgeClass)

    // Check if IP is currently banned
    const isIpBanned = computed(() => {
      if (!props.bannedIps || props.bannedIps.length === 0) {
        return false
      }

      // Strategy 1: If alert has crowdsec_decision_id, check by decision ID (most reliable)
      if (props.alert.crowdsec_decision_id) {
        const matchingBan = props.bannedIps.find(decision => decision.id === props.alert.crowdsec_decision_id)
        if (matchingBan) {
          return matchingBan.is_active === true
        }
      }

      // Strategy 2: Fallback to IP-based matching
      // Check both 'value' and 'ip_address' fields since some decisions only have ip_address populated
      if (props.alert.src_ip) {
        const matchingBan = props.bannedIps.find(decision =>
          (decision.value === props.alert.src_ip || decision.ip_address === props.alert.src_ip) &&
          decision.is_active === true
        )
        if (matchingBan) {
          return true
        }
      }

      return false
    })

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
      console.log('[SuricataAlertDetailModal] banIP clicked, emitting ban event')
      emit('ban', props.alert)
    }

    return {
      isBanning,
      severityIcon,
      severityBgClass,
      severityIconClass,
      severityBadgeClass,
      isIpBanned,
      formatCategory,
      formatTimestamp,
      copyToClipboard,
      copyAlertJSON,
      banIP
    }
  }
}
</script>

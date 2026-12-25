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
        <div class="fixed inset-0 bg-overlay backdrop-blur-sm transition-opacity" />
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
            <DialogPanel class="dlg dlg--lg">
              <!-- Header -->
              <div class="dlg-head">
                <span class="gi">
                  <component :is="severityIcon" class="h-5 w-5" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> SECURITY · SURICATA ALERT <span class="br">]</span></span>
                  <DialogTitle as="h2">Security Alert Details</DialogTitle>
                  <p class="sub">{{ alert.signature }}</p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <!-- Content -->
              <div class="dlg-body">
                <div class="space-y-6">
                  <!-- Alert Information -->
                  <div>
                    <h4 class="text-sm font-semibold text-text mb-4">Alert Information</h4>
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div class="bg-surface-tertiary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Severity</label>
                        <span :class="severityBadgeClass" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold">
                          {{ alert.severity ? wordTitle(alert.severity) : 'Unknown' }}
                        </span>
                      </div>
                      <div v-if="alert.threat_category_name" class="bg-surface-secondary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Threat Category</label>
                        <ThreatCategoryBadge
                          :domain="alert.threat_domain"
                          :category-id="alert.threat_category_id"
                          :category-name="alert.threat_category_name"
                          :subcategory-id="alert.threat_subcategory_id"
                          :subcategory-name="alert.threat_subcategory_name"
                          :severity="alert.threat_severity"
                        />
                      </div>
                      <div v-else class="bg-surface-secondary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Category</label>
                        <span class="inline-flex items-center px-2 py-0.5 bg-surface-tertiary text-text rounded text-xs font-medium">
                          {{ formatCategory(alert.category) }}
                        </span>
                      </div>
                      <div class="bg-surface-tertiary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Alert ID</label>
                        <p class="text-sm font-mono text-text-secondary truncate">{{ alert.id }}</p>
                      </div>
                      <div class="bg-surface-tertiary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Timestamp</label>
                        <p class="text-sm font-medium text-text">{{ formatTimestamp(alert.timestamp) }}</p>
                      </div>
                      <div class="bg-surface-tertiary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Signature ID</label>
                        <p class="text-sm font-mono text-text-secondary">{{ alert.signature_id || 'N/A' }}</p>
                      </div>
                      <div class="bg-surface-tertiary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Action</label>
                        <p class="text-sm font-medium text-text capitalize">{{ alert.action || 'N/A' }}</p>
                      </div>
                      <div class="bg-surface-tertiary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Interface</label>
                        <p class="text-sm font-mono text-text-secondary">{{ alert.in_iface || 'N/A' }}</p>
                      </div>
                      <div class="bg-surface-tertiary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Flow ID</label>
                        <p class="text-sm font-mono text-text-secondary">{{ alert.flow_id || 'N/A' }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- Threat Classification (if available) -->
                  <div v-if="alert.threat_domain || alert.threat_severity || alert.threat_priority">
                    <h4 class="text-sm font-semibold text-text mb-4">Threat Classification</h4>
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div v-if="alert.threat_domain" class="bg-surface-secondary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Threat Domain</label>
                        <p class="text-sm font-medium text-text">{{ alert.threat_domain }}</p>
                      </div>
                      <div v-if="alert.threat_severity" class="bg-surface-secondary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Threat Severity</label>
                        <p class="text-sm font-medium text-text capitalize">{{ alert.threat_severity }}</p>
                      </div>
                      <div v-if="alert.threat_priority" class="bg-surface-secondary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Priority</label>
                        <p class="text-sm font-medium text-text">{{ alert.threat_priority }}/5</p>
                      </div>
                      <div v-if="alert.mitre_tactic_id" class="bg-surface-secondary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">MITRE ATT&CK Tactic</label>
                        <p class="text-sm font-mono text-text">{{ alert.mitre_tactic_id }}</p>
                      </div>
                      <div v-if="alert.classification_confidence" class="bg-surface-secondary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Classification Confidence</label>
                        <p class="text-sm font-medium text-text">{{ Math.round(alert.classification_confidence * 100) }}%</p>
                      </div>
                    </div>
                  </div>

                  <!-- Network Information -->
                  <div>
                    <h4 class="text-sm font-semibold text-text mb-4">Network Information</h4>
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div class="bg-surface-tertiary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Source IP:Port</label>
                        <div class="flex items-center space-x-2">
                          <p class="text-sm font-mono font-semibold text-text">
                            {{ alert.src_ip }}{{ alert.src_port ? ':' + alert.src_port : '' }}
                          </p>
                          <button @click="copyToClipboard(alert.src_ip)" class="p-1 hover:bg-surface-tertiary rounded transition-colors">
                            <ClipboardDocumentIcon class="h-4 w-4 text-text-tertiary" />
                          </button>
                        </div>
                      </div>
                      <div class="bg-surface-tertiary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Destination IP:Port</label>
                        <div class="flex items-center space-x-2">
                          <p class="text-sm font-mono font-semibold text-text">
                            {{ alert.dest_ip }}{{ alert.dest_port ? ':' + alert.dest_port : '' }}
                          </p>
                          <button @click="copyToClipboard(alert.dest_ip)" class="p-1 hover:bg-surface-tertiary rounded transition-colors">
                            <ClipboardDocumentIcon class="h-4 w-4 text-text-tertiary" />
                          </button>
                        </div>
                      </div>
                      <div class="bg-surface-tertiary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Protocol</label>
                        <p class="text-sm font-medium text-text uppercase">{{ alert.proto || 'N/A' }}</p>
                      </div>
                      <div class="bg-surface-tertiary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Event Type</label>
                        <p class="text-sm font-medium text-text">{{ alert.event_type || 'N/A' }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- HTTP Details (if available) -->
                  <div v-if="alert.http_hostname || alert.http_url || alert.http_method">
                    <h4 class="text-sm font-semibold text-text mb-4">HTTP Details</h4>
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                      <div v-if="alert.http_hostname" class="bg-surface-secondary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Host</label>
                        <p class="text-sm font-mono text-text break-all">{{ alert.http_hostname }}</p>
                      </div>
                      <div v-if="alert.http_method" class="bg-surface-secondary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Method</label>
                        <p class="text-sm font-medium text-text">{{ alert.http_method }}</p>
                      </div>
                      <div v-if="alert.http_url" class="bg-surface-secondary rounded-lg p-3 md:col-span-2">
                        <label class="block text-xs font-medium text-text-secondary mb-1">URL</label>
                        <p class="text-sm font-mono text-text break-all">{{ alert.http_url }}</p>
                      </div>
                      <div v-if="alert.http_user_agent" class="bg-surface-secondary rounded-lg p-3 md:col-span-2">
                        <label class="block text-xs font-medium text-text-secondary mb-1">User Agent</label>
                        <p class="text-sm font-mono text-text-secondary break-all">{{ alert.http_user_agent }}</p>
                      </div>
                      <div v-if="alert.http_status" class="bg-surface-secondary rounded-lg p-3">
                        <label class="block text-xs font-medium text-text-secondary mb-1">Status Code</label>
                        <p class="text-sm font-medium text-text">{{ alert.http_status }}</p>
                      </div>
                    </div>
                  </div>

                  <!-- Payload (if available) -->
                  <div v-if="alert.payload_printable" class="bg-surface-secondary rounded-lg p-4">
                    <label class="block text-xs font-medium text-text-secondary mb-2">Payload</label>
                    <pre class="text-xs font-mono text-text whitespace-pre-wrap break-all">{{ alert.payload_printable }}</pre>
                  </div>

                  <!-- Auto-Ban Status -->
                  <div v-if="alert.auto_ban_triggered || isIpBanned" class="bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800 rounded-lg p-4">
                    <div class="flex items-start space-x-3">
                      <ShieldExclamationIcon class="h-5 w-5 text-primary-600 dark:text-primary-400 flex-shrink-0 mt-0.5" />
                      <div class="flex-1">
                        <h5 class="text-sm font-semibold text-warning-900 dark:text-warning-200">Ban Status</h5>
                        <div class="mt-2 space-y-1">
                          <div v-if="alert.auto_ban_triggered" class="flex items-center space-x-2">
                            <span class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300">
                              Auto-ban triggered
                            </span>
                          </div>
                          <div v-if="isIpBanned" class="flex items-center space-x-2">
                            <span class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300">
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
              <div class="dlg-foot dlg-foot--end">
                <button
                  @click="$emit('close')"
                  class="btn btn-ghost"
                >
                  Close
                </button>
                <button
                  @click="copyAlertJSON"
                  class="btn btn-ghost"
                >
                  <ClipboardDocumentIcon class="h-4 w-4 mr-2" />
                  Copy JSON
                </button>
                <button
                  v-if="!isBannedByHand"
                  @click="banIP"
                  :disabled="isBanning"
                  class="btn btn-primary"
                >
                  <ShieldExclamationIcon class="h-4 w-4 mr-2" />
                  {{ isBanning ? 'Banning...' : 'Ban Source IP' }}
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script>
import { tr, wordTitle } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, computed } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  ClipboardDocumentIcon,
  ShieldExclamationIcon,
  ExclamationCircleIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  XMarkIcon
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
    ClipboardDocumentIcon,
    ShieldExclamationIcon,
    ExclamationCircleIcon,
    ExclamationTriangleIcon,
    InformationCircleIcon,
    XMarkIcon,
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
        bgClass: 'bg-primary-100 dark:bg-primary-900/30',
        iconClass: 'text-primary-600 dark:text-primary-400',
        badgeClass: 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
      },
      high: {
        icon: ExclamationTriangleIcon,
        bgClass: 'bg-primary-100 dark:bg-primary-900/30',
        iconClass: 'text-primary-600 dark:text-primary-400',
        badgeClass: 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
      },
      medium: {
        icon: InformationCircleIcon,
        bgClass: 'bg-primary-100 dark:bg-primary-900/30',
        iconClass: 'text-primary-600 dark:text-primary-400',
        badgeClass: 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
      },
      low: {
        icon: InformationCircleIcon,
        bgClass: 'bg-primary-100 dark:bg-primary-900/30',
        iconClass: 'text-primary-600 dark:text-primary-400',
        badgeClass: 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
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

    // Only a manual ban applies to all sites; an automatic one ends after some
    // hours, so the address can still be banned by hand.
    const isBannedByHand = computed(() => (props.bannedIps || []).some(decision =>
      decision.origin === 'manual' && decision.is_active === true &&
      decision.ip_address === props.alert.src_ip
    ))

    const formatCategory = (category) => {
      return formatCategoryHelper(category)
    }

    const formatTimestamp = (timestamp) => {
      return showDateTime(timestamp)
    }

    const copyToClipboard = async (text) => {
      try {
        await navigator.clipboard.writeText(text)
        showToast(tr('Copied to clipboard'), 'success')
      } catch (error) {
        showToast(tr('Failed to copy'), 'error')
      }
    }

    const copyAlertJSON = async () => {
      try {
        const json = JSON.stringify(props.alert, null, 2)
        await navigator.clipboard.writeText(json)
        showToast(tr('Alert JSON copied to clipboard'), 'success')
      } catch (error) {
        showToast(tr('Failed to copy JSON'), 'error')
      }
    }

    const banIP = async () => {
      emit('ban', props.alert)
    }

    return {
      wordTitle,
      isBanning,
      severityIcon,
      severityBgClass,
      severityIconClass,
      severityBadgeClass,
      isIpBanned,
      isBannedByHand,
      formatCategory,
      formatTimestamp,
      copyToClipboard,
      copyAlertJSON,
      banIP
    }
  }
}
</script>

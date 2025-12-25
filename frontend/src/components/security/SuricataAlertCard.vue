<template>
  <div
    class="px-6 py-4 hover:bg-gray-50 dark:hover:bg-gray-900/50 cursor-pointer transition-colors"
    @click="$emit('click', alert)"
  >
    <div class="flex items-start space-x-4">
      <!-- Severity Badge -->
      <div class="flex-shrink-0">
        <span
          :class="severityClasses"
          class="inline-flex items-center px-3 py-1 rounded-full text-xs font-semibold"
        >
          <component :is="severityIcon" class="h-4 w-4 mr-1" />
          {{ severityLabel }}
        </span>
      </div>

      <!-- Alert Content -->
      <div class="flex-1 min-w-0">
        <div class="flex items-center justify-between">
          <p class="text-sm font-semibold text-gray-900 dark:text-white truncate">
            {{ alert.signature }}
          </p>
          <time class="ml-2 flex-shrink-0 text-xs text-gray-500 dark:text-gray-400">
            {{ formatTime(alert.timestamp) }}
          </time>
        </div>

        <div class="mt-1 flex items-center flex-wrap gap-x-4 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
          <div class="flex items-center">
            <span class="font-medium">Source:</span>
            <div
              class="ml-1 inline-flex items-center space-x-1 cursor-pointer rounded px-1 py-0.5 transition-colors hover:bg-gray-100 dark:hover:bg-gray-700"
              @mouseenter="handleTooltipShow($event, alert.src_ip)"
              @mouseleave="handleTooltipHide"
            >
              <FlagIcon
                v-if="getGeoData && getGeoData(alert.src_ip)"
                :country-code="getGeoData(alert.src_ip)?.country_code"
                size="sm"
              />
              <span>{{ alert.src_ip }}</span>
              <span v-if="alert.src_port">:{{ alert.src_port }}</span>
            </div>
          </div>
          <span class="text-gray-300 dark:text-gray-600">→</span>
          <div class="flex items-center">
            <span class="font-medium">Dest:</span>
            <span class="ml-1">{{ alert.dest_ip }}</span>
            <span v-if="alert.dest_port" class="ml-0.5">:{{ alert.dest_port }}</span>
          </div>
          <div v-if="alert.proto" class="flex items-center">
            <span class="px-2 py-0.5 bg-info-100 dark:bg-info-900/30 text-info-800 dark:text-info-300 rounded text-xs font-medium uppercase">
              {{ alert.proto }}
            </span>
          </div>
          <div v-if="alert.threat_category_name || alert.category" class="flex items-center">
            <ThreatCategoryBadge
              v-if="alert.threat_category_name"
              :domain="alert.threat_domain"
              :category-id="alert.threat_category_id"
              :category-name="alert.threat_category_name"
              :subcategory-id="alert.threat_subcategory_id"
              :subcategory-name="alert.threat_subcategory_name"
              :severity="alert.threat_severity"
            />
            <span v-else class="px-2 py-0.5 bg-gray-100 dark:bg-gray-800 rounded text-xs">
              {{ formatCategory(alert.category) }}
            </span>
          </div>
          <div v-if="alert.signature_id" class="flex items-center text-xs">
            <span class="text-gray-500 dark:text-gray-500">SID: {{ alert.signature_id }}</span>
          </div>
        </div>

        <div v-if="alert.auto_ban_triggered || isIpBanned" class="mt-2 flex items-center space-x-2">
          <span v-if="alert.auto_ban_triggered" class="inline-flex items-center px-2 py-1 rounded-md text-xs font-medium bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-300">
            <ShieldExclamationIcon class="h-3 w-3 mr-1" />
            Auto-ban triggered
          </span>
          <span v-if="isIpBanned" class="inline-flex items-center px-2 py-1 rounded-md text-xs font-medium bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-300">
            <CheckBadgeIcon class="h-3 w-3 mr-1" />
            Banned
          </span>
        </div>
      </div>

      <!-- Quick Actions -->
      <div class="flex items-center space-x-2">
        <button
          @click.stop="$emit('ban', alert)"
          class="p-2 text-error-600 hover:bg-error-50 dark:hover:bg-error-900/20 rounded-lg transition-colors"
          title="Ban IP"
        >
          <ShieldExclamationIcon class="h-5 w-5" />
        </button>
        <button
          @click.stop="$emit('details', alert)"
          class="p-2 text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg transition-colors"
          title="View Details"
        >
          <ChevronRightIcon class="h-5 w-5" />
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import { computed } from 'vue'
import {
  ExclamationCircleIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  ShieldExclamationIcon,
  ChevronRightIcon,
  CheckBadgeIcon
} from '@heroicons/vue/24/outline'
import { formatCategory as formatCategoryHelper } from '@/services/suricataApi'
import ThreatCategoryBadge from '@/components/security/ThreatCategoryBadge.vue'
import FlagIcon from '@/components/ui/FlagIcon.vue'

export default {
  name: 'SuricataAlertCard',
  components: {
    ExclamationCircleIcon,
    ExclamationTriangleIcon,
    InformationCircleIcon,
    ShieldExclamationIcon,
    ChevronRightIcon,
    CheckBadgeIcon,
    ThreatCategoryBadge,
    FlagIcon
  },
  props: {
    alert: {
      type: Object,
      required: true
    },
    bannedIps: {
      type: Array,
      default: () => []
    },
    getGeoData: {
      type: Function,
      default: null
    },
    onTooltipShow: {
      type: Function,
      default: null
    },
    onTooltipHide: {
      type: Function,
      default: null
    }
  },
  emits: ['click', 'ban', 'details'],
  setup(props) {
    const severityMap = {
      critical: {
        label: 'Critical',
        classes: 'bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-300',
        icon: ExclamationCircleIcon
      },
      high: {
        label: 'High',
        classes: 'bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-300',
        icon: ExclamationTriangleIcon
      },
      medium: {
        label: 'Medium',
        classes: 'bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-300',
        icon: InformationCircleIcon
      },
      low: {
        label: 'Low',
        classes: 'bg-info-100 dark:bg-info-900/30 text-info-800 dark:text-info-300',
        icon: InformationCircleIcon
      }
    }

    const severityInfo = computed(() => {
      return severityMap[props.alert.severity] || severityMap.medium
    })

    const severityLabel = computed(() => severityInfo.value.label)
    const severityClasses = computed(() => severityInfo.value.classes)
    const severityIcon = computed(() => severityInfo.value.icon)

    const formatTime = (timestamp) => {
      const date = new Date(timestamp)
      const now = new Date()
      const diff = now - date

      if (diff < 60000) {
        return 'Just now'
      } else if (diff < 3600000) {
        const minutes = Math.floor(diff / 60000)
        return `${minutes}m ago`
      } else if (diff < 86400000) {
        const hours = Math.floor(diff / 3600000)
        return `${hours}h ago`
      } else {
        return date.toLocaleString()
      }
    }

    const formatCategory = (category) => {
      return formatCategoryHelper(category)
    }

    // Check if the source IP is currently banned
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

      // Strategy 2: Fallback to IP-based matching (for alerts without crowdsec_decision_id)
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

    const handleTooltipShow = (event, ip) => {
      if (props.onTooltipShow) {
        props.onTooltipShow(event, ip)
      }
    }

    const handleTooltipHide = () => {
      if (props.onTooltipHide) {
        props.onTooltipHide()
      }
    }

    return {
      severityLabel,
      severityClasses,
      severityIcon,
      formatTime,
      formatCategory,
      isIpBanned,
      handleTooltipShow,
      handleTooltipHide
    }
  }
}
</script>

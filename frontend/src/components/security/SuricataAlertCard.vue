<template>
  <div class="alert-row" @click="$emit('click', alert)">
    <!-- Severity Badge -->
    <span class="sev-badge" :class="sevClass">
      <component :is="severityIcon" />
      {{ severityLabel }}
    </span>

    <!-- Alert Content -->
    <div class="alert-body">
      <div class="alert-title">{{ alert.signature }}</div>
      <div class="alert-meta">
        Source:
        <span
          class="ip ipgeo"
          @mouseenter="handleTooltipShow($event, alert.src_ip)"
          @mouseleave="handleTooltipHide"
        >
          <FlagIcon
            v-if="getGeoData && getGeoData(alert.src_ip)"
            :country-code="getGeoData(alert.src_ip)?.country_code"
            size="sm"
          />
          {{ alert.src_ip }}<template v-if="alert.src_port"> :{{ alert.src_port }}</template>
        </span>
        <span class="arr">&rarr;</span>
        Dest:
        <span class="ip">{{ alert.dest_ip }}<template v-if="alert.dest_port"> :{{ alert.dest_port }}</template></span>
        <span v-if="alert.proto" class="proto-pill">{{ alert.proto }}</span>
        <ThreatCategoryBadge
          v-if="alert.threat_category_name"
          :domain="alert.threat_domain"
          :category-id="alert.threat_category_id"
          :category-name="alert.threat_category_name"
          :subcategory-id="alert.threat_subcategory_id"
          :subcategory-name="alert.threat_subcategory_name"
          :severity="alert.threat_severity"
        />
        <span v-else-if="alert.category" class="cat-pill">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M3 12a9 9 0 0 1 18 0" /></svg>
          {{ formatCategory(alert.category) }}
        </span>
        <span v-if="alert.signature_id" class="sid">SID: {{ alert.signature_id }}</span>
      </div>

      <div v-if="alert.auto_ban_triggered || isIpBanned" class="ban-tags">
        <span v-if="alert.auto_ban_triggered" class="ban-tag trig">
          <ShieldExclamationIcon /> Auto-ban triggered
        </span>
        <span v-if="isIpBanned" class="ban-tag banned">
          <CheckBadgeIcon /> Banned
        </span>
      </div>
    </div>

    <!-- When -->
    <span class="alert-when">{{ formatTime(alert.timestamp) }}</span>

    <!-- Quick Actions -->
    <span class="alert-act">
      <AppTooltip text="Ban IP">
        <button @click.stop="$emit('ban', alert)"><ShieldExclamationIcon /></button>
      </AppTooltip>
      <AppTooltip text="View Details">
        <button @click.stop="$emit('details', alert)"><ChevronRightIcon /></button>
      </AppTooltip>
    </span>
  </div>
</template>

<script>
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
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
import AppTooltip from '@/components/ui/AppTooltip.vue'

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
    FlagIcon,
    AppTooltip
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
      critical: { label: tr('Critical'), cls: 'crit', icon: ExclamationCircleIcon },
      high: { label: tr('High'), cls: 'high', icon: ExclamationTriangleIcon },
      medium: { label: tr('Medium'), cls: 'med', icon: InformationCircleIcon },
      low: { label: tr('Low'), cls: 'low', icon: InformationCircleIcon }
    }

    const severityInfo = computed(() => severityMap[props.alert.severity] || severityMap.medium)
    const severityLabel = computed(() => severityInfo.value.label)
    const sevClass = computed(() => severityInfo.value.cls)
    const severityIcon = computed(() => severityInfo.value.icon)

    const formatTime = (timestamp) => {
      const date = new Date(timestamp)
      const now = new Date()
      const diff = now - date

      if (diff < 60000) {
        return tr('Just now')
      } else if (diff < 3600000) {
        const minutes = Math.floor(diff / 60000)
        return tr('{0}m ago', [minutes])
      } else if (diff < 86400000) {
        const hours = Math.floor(diff / 3600000)
        return tr('{0}h ago', [hours])
      } else {
        return showDateTime(date)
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
      sevClass,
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

<style scoped>
/* ===== alert row (mock: Security Center / Intrusion) ===== */
.alert-row{display:flex;align-items:flex-start;gap:16px;padding:18px 22px;border-bottom:1px solid var(--line);cursor:pointer}
.alert-row:hover{background:rgba(255,255,255,.015)}
:global(body.light) .alert-row:hover{background:rgba(12,44,42,.02)}
.sev-badge{font-family:var(--mono);font-size:11px;font-weight:600;padding:4px 10px;border-radius:8px;display:inline-flex;align-items:center;gap:6px;flex:none}
.sev-badge svg{width:12px;height:12px}
.sev-badge.high{color:var(--warn-fg);background:rgba(245,158,11,.12);border:1px solid rgba(245,158,11,.3)}
.sev-badge.crit{color:var(--danger-fg);background:rgba(238,66,61,.12);border:1px solid rgba(238,66,61,.3)}
.sev-badge.med{color:var(--teal);background:rgba(0,205,171,.12);border:1px solid var(--line-teal)}
.sev-badge.low{color:var(--fg-3);background:var(--surface-2);border:1px solid var(--line)}
.alert-body{flex:1;min-width:0}
.alert-title{font-size:14px;font-weight:600;color:var(--fg)}
.alert-meta{font-family:var(--mono);font-size:11.5px;color:var(--fg-3);margin-top:6px;display:flex;align-items:center;gap:9px;flex-wrap:wrap}
.alert-meta .ip{color:var(--fg-2);display:inline-flex;align-items:center;gap:5px}
.alert-meta .ipgeo{cursor:pointer;border-radius:5px;padding:1px 3px;transition:background .15s}
.alert-meta .ipgeo:hover{background:var(--surface-2)}
.alert-meta .arr{color:var(--fg-4)}
.proto-pill{font-family:var(--mono);font-size:10px;font-weight:700;color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal);border-radius:5px;padding:2px 6px;text-transform:uppercase}
.cat-pill{display:inline-flex;align-items:center;gap:5px;font-family:var(--mono);font-size:10.5px;color:var(--ok-fg)}
.cat-pill svg{width:11px;height:11px}
.sid{font-family:var(--mono);font-size:10.5px;color:var(--fg-4)}
.ban-tags{display:flex;gap:8px;margin-top:9px;flex-wrap:wrap}
.ban-tag{display:inline-flex;align-items:center;gap:5px;font-family:var(--mono);font-size:10px;font-weight:600;padding:3px 8px;border-radius:6px}
.ban-tag svg{width:11px;height:11px}
.ban-tag.trig{color:var(--warn-fg);background:rgba(245,158,11,.12);border:1px solid rgba(245,158,11,.28)}
.ban-tag.banned{color:var(--danger-fg);background:rgba(238,66,61,.12);border:1px solid rgba(238,66,61,.28)}
.alert-when{font-family:var(--mono);font-size:10.5px;color:var(--fg-4);flex:none;padding-top:3px;white-space:nowrap}
.alert-act{flex:none;display:flex;align-items:center;gap:6px;padding-top:1px}
.alert-act button{width:30px;height:30px;border-radius:8px;border:0;background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.alert-act button:hover{background:rgba(0,205,171,.1);color:var(--teal)}
.alert-act button svg{width:16px;height:16px}
</style>

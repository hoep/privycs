<template>
  <!--
    Activity-state badge for VPN connections (WG peers, OpenVPN clients, IPSec connections).
    Computed from is_connected + last_byte_delta_at:
      active        — green   — bytes flowed in the last 60 seconds
      idle          — yellow  — bytes flowed in the last 10 minutes
      stale         — orange  — connected per status-sync, but no byte delta for >10 min
                                (likely phantom: app sending keepalives only, no user-traffic)
      disconnected  — gray    — is_connected=false
  -->
  <span
    :title="tooltip"
    class="inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-xs font-medium"
    :class="badgeClass"
  >
    <span class="h-1.5 w-1.5 rounded-full" :class="dotClass"></span>
    {{ label }}
  </span>
</template>

<script setup>
import { tr } from '@/i18n'
import { computed } from 'vue'

const props = defineProps({
  isConnected: { type: Boolean, default: false },
  // ISO 8601 string from API (last_byte_delta_at). Optional. When missing for
  // a connected entry, treated as 'stale' until the next byte delta arrives.
  lastByteDeltaAt: { type: [String, Date, null], default: null },
  // Optional: hide label, show only colored dot (compact mode for dense lists).
  compact: { type: Boolean, default: false },
})

const ageSeconds = computed(() => {
  if (!props.lastByteDeltaAt) return null
  const t = props.lastByteDeltaAt instanceof Date
    ? props.lastByteDeltaAt
    : new Date(props.lastByteDeltaAt)
  if (isNaN(t.getTime())) return null
  return Math.floor((Date.now() - t.getTime()) / 1000)
})

const state = computed(() => {
  if (!props.isConnected) return 'disconnected'
  const age = ageSeconds.value
  if (age === null) return 'stale'
  if (age < 60) return 'active'
  if (age < 600) return 'idle'
  return 'stale'
})

const label = computed(() => {
  if (props.compact) return ''
  switch (state.value) {
    case 'active': return tr('Active')
    case 'idle': return tr('Idle')
    case 'stale': return tr('Stale')
    default: return tr('Offline')
  }
})

// Tailwind classes use semantic theme tokens (success/warning/error/text-secondary)
// so the badge respects user's theme override (dark/light/custom). Avoid raw
// color classes — they break theming and the pre-commit check rejects them.
const badgeClass = computed(() => {
  switch (state.value) {
    case 'active':
      return 'bg-success-50 text-success-700 dark:bg-success-900/30 dark:text-success-400'
    case 'idle':
      return 'bg-warning-50 text-warning-700 dark:bg-warning-900/30 dark:text-warning-400'
    case 'stale':
      return 'bg-error-50 text-error-700 dark:bg-error-900/30 dark:text-error-400'
    default:
      return 'bg-surface-secondary text-text-tertiary'
  }
})

const dotClass = computed(() => {
  switch (state.value) {
    case 'active': return 'bg-success-500'
    case 'idle': return 'bg-warning-500'
    case 'stale': return 'bg-error-500'
    default: return 'bg-text-tertiary'
  }
})

const tooltip = computed(() => {
  const age = ageSeconds.value
  if (!props.isConnected) return tr('Disconnected — server has no active session')
  if (age === null) return tr('Connected, but no byte-counter delta tracked yet')
  const formatted = formatAge(age)
  switch (state.value) {
    case 'active': return tr('Active — last data {0} ago', [formatted])
    case 'idle': return tr('Idle — last data {0} ago (tunnel up, no recent user-traffic)', [formatted])
    case 'stale': return tr('Stale — last data {0} ago. Tunnel may be a phantom (app keepalives only).', [formatted])
    default: return ''
  }
})

function formatAge(seconds) {
  if (seconds < 60) return `${seconds}s`
  const m = Math.floor(seconds / 60)
  if (m < 60) return `${m}m`
  const h = Math.floor(m / 60)
  return `${h}h ${m % 60}m`
}
</script>

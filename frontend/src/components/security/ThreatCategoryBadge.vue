<template>
  <span
    v-if="displayName"
    :class="badgeClasses"
    class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded text-xs font-medium"
    :title="tooltipText"
  >
    <component v-if="showIcon && domainIconComponent" :is="domainIconComponent" class="h-3 w-3" />
    <span>{{ displayName }}</span>
  </span>
</template>

<script setup>
import { tr } from '@/i18n'
import { computed } from 'vue'
import {
  MagnifyingGlassIcon,
  LockClosedIcon,
  BoltIcon,
  LinkIcon,
  ArrowDownTrayIcon,
  ClipboardDocumentListIcon,
  ShieldExclamationIcon
} from '@heroicons/vue/24/outline'

const props = defineProps({
  domain: {
    type: String,
    default: null
  },
  categoryId: {
    type: String,
    default: null
  },
  categoryName: {
    type: String,
    required: true
  },
  subcategoryId: {
    type: String,
    default: null
  },
  subcategoryName: {
    type: String,
    default: null
  },
  severity: {
    type: String,
    default: null,
    validator: (value) => !value || ['low', 'medium', 'high', 'critical'].includes(value)
  },
  showIcon: {
    type: Boolean,
    default: true
  },
  showSeverity: {
    type: Boolean,
    default: true
  }
})

// Display category + subcategory if both available, otherwise just category
const displayName = computed(() => {
  if (props.subcategoryName && props.categoryName) {
    return `${props.categoryName} → ${props.subcategoryName}`
  }
  return props.categoryName
})

// Domain icon components mapping (Heroicons)
const domainIconComponents = {
  'RECONNAISSANCE': MagnifyingGlassIcon,
  'UNAUTHORIZED ACCESS': LockClosedIcon,
  'EXECUTION & EXPLOITATION': BoltIcon,
  'COMMAND & CONTROL': LinkIcon,
  'EXFILTRATION & IMPACT': ArrowDownTrayIcon,
  'POLICY & REPUTATION': ClipboardDocumentListIcon
}

const domainIconComponent = computed(() => {
  return props.domain ? domainIconComponents[props.domain] || ShieldExclamationIcon : ShieldExclamationIcon
})

// Severity-based colors (matching standard badges)
const severityColors = {
  critical: 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300',
  high: 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300',
  medium: 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300',
  low: 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
}

const badgeClasses = computed(() => {
  if (props.severity && severityColors[props.severity]) {
    return severityColors[props.severity]
  }
  return 'bg-surface-tertiary text-text'
})

const tooltipText = computed(() => {
  const parts = []
  if (props.domain) parts.push(tr('Domain: {0}', [props.domain]))
  if (props.categoryName && props.subcategoryName) {
    // If showing subcategory, also show parent category in tooltip
    parts.push(tr('Category: {0}', [props.categoryName]))
  }
  if (props.categoryId) parts.push(tr('Category ID: {0}', [props.categoryId]))
  if (props.subcategoryId) parts.push(tr('Subcategory ID: {0}', [props.subcategoryId]))
  if (props.severity) parts.push(tr('Severity: {0}', [props.severity]))
  return parts.join(' | ')
})
</script>

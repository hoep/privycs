<template>
  <!--
    TwinClusterConnector — tiny SVG gutter element showing the tree
    structure between a master interface and its twin(s).

    variant:
      'trunk'       — vertical line only (master row with more twins below)
      'elbow-mid'   — L-turn with a continuation line below (not-last twin)
      'elbow-last'  — L-turn, no continuation below (last twin in cluster)

    Dimensions: 24×36px desktop, 16×28px on <sm breakpoint.
    Color is driven by currentColor so it inherits from the theme via
    text-border-secondary (set on the wrapper in the parent).
  -->
  <svg
    v-if="variant === 'trunk'"
    :width="size"
    :height="rowHeight"
    viewBox="0 0 24 36"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
    class="flex-shrink-0"
  >
    <!-- Vertical trunk line centered at x=12 -->
    <line x1="12" y1="0" x2="12" y2="36" stroke="currentColor" stroke-width="1.5" />
  </svg>

  <svg
    v-else-if="variant === 'elbow-mid'"
    :width="size"
    :height="rowHeight"
    viewBox="0 0 24 36"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
    class="flex-shrink-0"
  >
    <!-- Vertical line from top to elbow midpoint -->
    <line x1="12" y1="0" x2="12" y2="18" stroke="currentColor" stroke-width="1.5" />
    <!-- Horizontal arm to the right -->
    <line x1="12" y1="18" x2="24" y2="18" stroke="currentColor" stroke-width="1.5" />
    <!-- Continuation line below elbow -->
    <line x1="12" y1="18" x2="12" y2="36" stroke="currentColor" stroke-width="1.5" />
  </svg>

  <svg
    v-else
    :width="size"
    :height="rowHeight"
    viewBox="0 0 24 36"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
    class="flex-shrink-0"
  >
    <!-- Vertical line from top to elbow midpoint only -->
    <line x1="12" y1="0" x2="12" y2="18" stroke="currentColor" stroke-width="1.5" />
    <!-- Horizontal arm to the right -->
    <line x1="12" y1="18" x2="24" y2="18" stroke="currentColor" stroke-width="1.5" />
  </svg>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  variant: {
    type: String,
    default: 'elbow-last',
    validator: (v) => ['trunk', 'elbow-mid', 'elbow-last'].includes(v)
  },
  // Compact mode for mobile (<sm)
  compact: {
    type: Boolean,
    default: false
  }
})

const size = computed(() => (props.compact ? 16 : 24))
const rowHeight = computed(() => (props.compact ? 28 : 36))
</script>

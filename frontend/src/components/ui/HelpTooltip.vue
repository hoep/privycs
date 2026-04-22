<template>
  <div class="relative inline-flex items-center ml-1.5">
    <button
      ref="triggerRef"
      type="button"
      class="inline-flex items-center justify-center w-4 h-4 rounded-full bg-surface-tertiary hover:bg-info-100 dark:hover:bg-info-900/30 text-text-tertiary hover:text-info-600 dark:hover:text-info-400 transition-colors focus:outline-none focus:ring-2 focus:ring-info-500 focus:ring-offset-1"
      @mouseenter="showTooltip = true"
      @mouseleave="showTooltip = false"
      @focus="showTooltip = true"
      @blur="showTooltip = false"
    >
      <QuestionMarkCircleIcon class="w-3.5 h-3.5" />
    </button>

    <!-- Teleport to body to avoid overflow clipping and z-index issues -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition ease-out duration-200"
        enter-from-class="opacity-0 translate-y-1"
        enter-to-class="opacity-100 translate-y-0"
        leave-active-class="transition ease-in duration-150"
        leave-from-class="opacity-100 translate-y-0"
        leave-to-class="opacity-0 translate-y-1"
      >
        <div
          v-if="showTooltip"
          class="fixed pointer-events-none"
          :style="tooltipStyle"
          style="z-index: 99999;"
        >
          <div class="relative">
            <!-- Arrow -->
            <div
              class="absolute w-2 h-2 bg-surface-tertiary dark:bg-surface-tertiary transform rotate-45 border-border dark:border-surface-hover"
              :class="arrowClasses"
            ></div>

            <!-- Tooltip Content -->
            <div class="relative bg-surface-tertiary dark:bg-surface-tertiary border border-border dark:border-surface-hover rounded-lg shadow-xl px-3 py-2 max-w-xs">
              <p class="text-xs text-text dark:text-text-tertiary leading-relaxed">{{ text }}</p>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick } from 'vue'
import { QuestionMarkCircleIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  text: {
    type: String,
    required: true
  },
  position: {
    type: String,
    default: 'top',
    validator: (value) => ['top', 'bottom', 'left', 'right'].includes(value)
  }
})

const showTooltip = ref(false)
const triggerRef = ref(null)
const tooltipPosition = ref({ top: 0, left: 0 })

// Calculate tooltip position based on trigger element
const updatePosition = () => {
  if (!triggerRef.value) return

  const rect = triggerRef.value.getBoundingClientRect()
  const tooltipWidth = 280 // max-w-xs approximate
  const tooltipHeight = 60 // estimated height
  const offset = 8

  let top, left
  const actualPosition = props.position

  switch (actualPosition) {
    case 'bottom':
      top = rect.bottom + offset
      left = rect.left + rect.width / 2 - tooltipWidth / 2
      break
    case 'left':
      top = rect.top + rect.height / 2 - tooltipHeight / 2
      left = rect.left - tooltipWidth - offset
      break
    case 'right':
      top = rect.top + rect.height / 2 - tooltipHeight / 2
      left = rect.right + offset
      break
    case 'top':
    default:
      top = rect.top - tooltipHeight - offset
      left = rect.left + rect.width / 2 - tooltipWidth / 2
      break
  }

  // Boundary checks
  if (left < 10) left = 10
  if (left + tooltipWidth > window.innerWidth - 10) {
    left = window.innerWidth - tooltipWidth - 10
  }
  if (top < 10) {
    // Flip to bottom if too close to top
    top = rect.bottom + offset
  }
  if (top + tooltipHeight > window.innerHeight - 10) {
    // Flip to top if too close to bottom
    top = rect.top - tooltipHeight - offset
  }

  tooltipPosition.value = { top, left }
}

const tooltipStyle = computed(() => ({
  top: `${tooltipPosition.value.top}px`,
  left: `${tooltipPosition.value.left}px`
}))

const arrowClasses = computed(() => {
  switch (props.position) {
    case 'top':
      return '-bottom-1 left-1/2 -translate-x-1/2 border-l-0 border-t-0 border-r border-b'
    case 'bottom':
      return '-top-1 left-1/2 -translate-x-1/2 border-r-0 border-b-0 border-l border-t'
    case 'left':
      return '-right-1 top-1/2 -translate-y-1/2 border-l-0 border-t-0 border-r border-b'
    case 'right':
      return '-left-1 top-1/2 -translate-y-1/2 border-r-0 border-b-0 border-l border-t'
    default:
      return '-bottom-1 left-1/2 -translate-x-1/2 border-l-0 border-t-0 border-r border-b'
  }
})

// Update position when tooltip becomes visible
watch(showTooltip, async (visible) => {
  if (visible) {
    await nextTick()
    updatePosition()
  }
})
</script>

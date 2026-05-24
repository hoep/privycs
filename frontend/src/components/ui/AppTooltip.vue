<!--
  AppTooltip — generic tooltip wrapper using @floating-ui/vue.

  Replaces native `title="..."` attributes with a themed Headless-UI
  Popover-style tooltip that:
  - Looks consistent with Privycs theme tokens (dark/light)
  - Positions itself correctly via floating-ui (auto-flip, viewport-aware)
  - Shows on hover OR focus (keyboard-accessible)
  - Uses Teleport so it never gets clipped by overflow:hidden parents

  Usage (replaces title="..." attribute):
    <AppTooltip text="Helpful context">
      <button>...</button>
    </AppTooltip>

  Disabled when no text -- caller can conditionally render without
  wrapping logic.

  Geolocation-specific tooltips (GeolocationTooltip) and the
  existing question-mark HelpTooltip are NOT replaced -- they have
  their own UX patterns the operator wants preserved.

  v0.9.0.21 Headless-UI sweep phase 3d: introduces this wrapper for
  the 425 `title=""` callsites. Initial release migrates the top-N
  files; remainder is a follow-up sweep.
-->
<template>
  <span
    v-if="!text"
    class="contents"
  >
    <slot />
  </span>
  <template v-else>
    <span
      ref="triggerRef"
      class="inline-flex"
      @mouseenter="open = true"
      @mouseleave="open = false"
      @focusin="open = true"
      @focusout="open = false"
    >
      <slot />
    </span>
    <Teleport to="body">
      <Transition
        enter-active-class="transition ease-out duration-150"
        enter-from-class="opacity-0 translate-y-0.5"
        enter-to-class="opacity-100 translate-y-0"
        leave-active-class="transition ease-in duration-100"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div
          v-if="open"
          ref="floatingRef"
          :style="floatingStyles"
          class="pointer-events-none z-[99999]"
        >
          <div
            class="max-w-xs rounded-md border border-border bg-surface-tertiary px-2 py-1 text-xs text-text shadow-lg"
          >
            {{ text }}
          </div>
        </div>
      </Transition>
    </Teleport>
  </template>
</template>

<script setup>
import { ref } from 'vue'
import { useFloating, autoUpdate, offset, flip, shift } from '@floating-ui/vue'

const props = defineProps({
  text: { type: String, default: '' },
  placement: {
    type: String,
    default: 'top',
    validator: (v) => ['top', 'bottom', 'left', 'right'].includes(v),
  },
})

const open = ref(false)
const triggerRef = ref(null)
const floatingRef = ref(null)

// floating-ui handles all the positioning math: offset 6px from
// trigger, auto-flip if it would overflow the viewport, shift sideways
// to stay within padding. autoUpdate re-runs on scroll/resize.
const { floatingStyles } = useFloating(triggerRef, floatingRef, {
  placement: props.placement,
  middleware: [offset(6), flip(), shift({ padding: 8 })],
  whileElementsMounted: autoUpdate,
})
</script>

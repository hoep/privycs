<template>
  <!-- Global notification live region, render this permanently at the end of the document -->
  <div aria-live="assertive" class="pointer-events-none fixed inset-0 flex items-end px-4 py-6 sm:items-start sm:p-6 z-50">
    <div class="flex w-full flex-col items-center space-y-4 sm:items-end">
      <!-- Notification panel, dynamically insert this into the live region when it needs to be displayed -->
      <transition-group
        enter-active-class="transform ease-out duration-300 transition"
        enter-from-class="translate-y-2 opacity-0 sm:translate-y-0 sm:translate-x-2"
        enter-to-class="translate-y-0 opacity-100 sm:translate-x-0"
        leave-active-class="transition ease-in duration-100"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
        tag="div"
        class="space-y-4 w-full flex flex-col items-center sm:items-end"
      >
        <div
          v-for="toast in toasts"
          :key="toast.id"
          class="pointer-events-auto w-full max-w-sm rounded-2xl bg-surface shadow-2xl overflow-hidden"
          :style="`border:1px solid var(--line);border-left:3px solid ${toastAccent(toast.type)}`"
        >
          <div style="padding:9px 12px">
            <div class="flex items-center gap-2.5">
              <div
                class="shrink-0 flex items-center justify-center"
                :style="`width:24px;height:24px;border-radius:7px;background:${toastBg(toast.type)}`"
              >
                <CheckCircleIcon v-if="toast.type === 'success'" class="size-4" style="color:var(--teal)" aria-hidden="true" />
                <ExclamationTriangleIcon v-else-if="toast.type === 'warning'" class="size-4" style="color:var(--warn-fg)" aria-hidden="true" />
                <XCircleIcon v-else-if="toast.type === 'error'" class="size-4" style="color:var(--danger-fg)" aria-hidden="true" />
                <InformationCircleIcon v-else class="size-4" style="color:var(--info)" aria-hidden="true" />
              </div>
              <div class="w-0 flex-1">
                <p v-if="toast.title" class="font-semibold text-text" style="font-size:12.5px;line-height:1.3">{{ toast.title }}</p>
                <p :class="toast.title ? 'text-text-secondary' : 'font-medium text-text'" style="font-size:12px;line-height:1.35">{{ toast.message }}</p>
              </div>
              <div class="flex shrink-0">
                <button
                  type="button"
                  @click="removeToast(toast.id)"
                  class="toast-close inline-flex rounded-lg p-1 text-text-secondary hover:text-text transition-colors"
                >
                  <span class="sr-only">Close</span>
                  <XMarkIcon class="size-5" aria-hidden="true" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </transition-group>
    </div>
  </div>
</template>

<script setup>
import {
  CheckCircleIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import { XMarkIcon } from '@heroicons/vue/20/solid'
import { useToast } from '@/composables/useToast'

const { toasts, removeToast } = useToast()

// Console accent + chip-background per toast type.
function toastAccent(type) {
  if (type === 'success') return 'var(--teal)'
  if (type === 'warning') return 'var(--warn-fg)'
  if (type === 'error') return 'var(--danger-fg)'
  return 'var(--info)'
}
function toastBg(type) {
  if (type === 'success') return 'rgba(0,205,171,.12)'
  if (type === 'warning') return 'rgba(245,158,11,.12)'
  if (type === 'error') return 'rgba(238,66,61,.12)'
  return 'rgba(31,142,250,.12)'
}
</script>

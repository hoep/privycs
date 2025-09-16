<template>
  <div class="toast-container">
    <TransitionGroup name="toast" tag="div" class="fixed top-4 right-4 z-50 space-y-3 max-w-md">
      <div
        v-for="toast in toasts"
        :key="toast.id"
        :class="[
          'w-full backdrop-blur-sm shadow-xl rounded-xl pointer-events-auto overflow-hidden border transform transition-all duration-300',
          getToastClasses(toast.type),
          isDark ? 'bg-gray-800/90 border-gray-700' : 'bg-white/90 border-gray-200'
        ]"
      >
        <div class="p-4">
          <div class="flex items-start">
            <div class="flex-shrink-0">
              <CheckCircleIcon v-if="toast.type === 'success'" class="h-6 w-6 text-green-500" />
              <ExclamationTriangleIcon v-else-if="toast.type === 'warning'" class="h-6 w-6 text-amber-500" />
              <XCircleIcon v-else-if="toast.type === 'error'" class="h-6 w-6 text-red-500" />
              <InformationCircleIcon v-else class="h-6 w-6 text-blue-500" />
            </div>
            <div class="ml-3 flex-1 min-w-0">
              <p :class="[
                'text-sm font-medium break-words',
                isDark ? 'text-gray-100' : 'text-gray-900'
              ]">
                {{ toast.message }}
              </p>
              <p v-if="toast.description" :class="[
                'mt-1 text-xs break-words',
                isDark ? 'text-gray-300' : 'text-gray-600'
              ]">
                {{ toast.description }}
              </p>
            </div>
            <div class="ml-4 flex-shrink-0">
              <button
                @click="removeToast(toast.id)"
                :class="[
                  'rounded-md inline-flex p-1.5 focus:outline-none focus:ring-2 focus:ring-offset-2 transition-colors',
                  isDark 
                    ? 'text-gray-400 hover:text-gray-200 focus:ring-gray-500 hover:bg-gray-700' 
                    : 'text-gray-400 hover:text-gray-600 focus:ring-gray-500 hover:bg-gray-100'
                ]"
              >
                <XMarkIcon class="h-4 w-4" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </TransitionGroup>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import {
  CheckCircleIcon,
  ExclamationTriangleIcon,
  XCircleIcon,
  InformationCircleIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { useTheme } from '@/composables/useTheme'

const { toasts, removeToast } = useToast()
const { isDark } = useTheme()

const getToastClasses = (type) => {
  const baseClasses = 'border-l-4'
  
  switch (type) {
    case 'success':
      return `${baseClasses} border-green-500 ${isDark.value ? 'bg-green-900/20' : 'bg-green-50/80'}`
    case 'warning':
      return `${baseClasses} border-amber-500 ${isDark.value ? 'bg-amber-900/20' : 'bg-amber-50/80'}`
    case 'error':
      return `${baseClasses} border-red-500 ${isDark.value ? 'bg-red-900/20' : 'bg-red-50/80'}`
    default:
      return `${baseClasses} border-blue-500 ${isDark.value ? 'bg-blue-900/20' : 'bg-blue-50/80'}`
  }
}
</script>

<style scoped>
.toast-enter-active {
  transition: all 0.4s cubic-bezier(0.16, 1, 0.3, 1);
}

.toast-leave-active {
  transition: all 0.3s cubic-bezier(0.4, 0, 1, 1);
}

.toast-enter-from {
  opacity: 0;
  transform: translateX(100%) scale(0.95);
}

.toast-leave-to {
  opacity: 0;
  transform: translateX(100%) scale(0.95);
}

.toast-move {
  transition: transform 0.3s cubic-bezier(0.16, 1, 0.3, 1);
}

/* Responsive adjustments */
@media (max-width: 640px) {
  .toast-container {
    padding: 0 1rem;
  }
  
  .toast-container > div {
    max-width: calc(100vw - 2rem);
    right: 1rem;
    left: 1rem;
  }
}
</style>
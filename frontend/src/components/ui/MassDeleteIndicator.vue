<template>
  <Transition
    enter-active-class="transition ease-out duration-200"
    enter-from-class="opacity-0 scale-95"
    enter-to-class="opacity-100 scale-100"
    leave-active-class="transition ease-in duration-150"
    leave-from-class="opacity-100 scale-100"
    leave-to-class="opacity-0 scale-95"
  >
    <div
      v-if="massDeleteStore.isActive"
      class="flex items-center space-x-2"
    >
      <!-- Pulsing Delete Badge -->
      <div
        :class="[
          'flex items-center space-x-2 px-3 py-1.5 rounded-full text-sm font-medium',
          'transition-all duration-300',
          massDeleteStore.showCompletedMessage
            ? 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400'
            : 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-400 animate-pulse-delete'
        ]"
      >
        <!-- Icon -->
        <component
          :is="massDeleteStore.showCompletedMessage ? CheckCircleIcon : TrashIcon"
          class="h-4 w-4 flex-shrink-0"
          :class="{ 'animate-spin-slow': !massDeleteStore.showCompletedMessage && massDeleteStore.processedItems > 0 }"
        />

        <!-- Text -->
        <span v-if="massDeleteStore.showCompletedMessage">
          Done
        </span>
        <span v-else>
          {{ massDeleteStore.progressText }}
        </span>

        <!-- Mini Progress Bar (only during active deletion) -->
        <div
          v-if="!massDeleteStore.showCompletedMessage"
          class="w-16 h-1.5 bg-error-200 dark:bg-error-900/50 rounded-full overflow-hidden"
        >
          <div
            class="h-full bg-error-500 dark:bg-error-400 rounded-full transition-all duration-300 ease-out"
            :style="{ width: `${massDeleteStore.progress}%` }"
          ></div>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup>
import { onMounted, onUnmounted } from 'vue'
import { TrashIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import { useMassDeleteStore } from '@/stores/massDelete'
import { useWebSocket } from '@/composables/useWebSocket'

const massDeleteStore = useMassDeleteStore()
const { on } = useWebSocket()

// Expose test function to browser console
if (typeof window !== 'undefined') {
  window.testMassDelete = () => {
    console.log('[TEST] Starting simulated mass delete...')
    massDeleteStore.startOperation(10, 'peers')

    let count = 0
    const interval = setInterval(() => {
      count++
      massDeleteStore.incrementProgress()
      console.log('[TEST] Simulated delete ' + count + '/10')
      if (count >= 10) {
        clearInterval(interval)
        console.log('[TEST] Mass delete simulation complete!')
      }
    }, 500)
  }
}

let unsubscribePeerDeleted = null
let unsubscribeSystemActivity = null

onMounted(() => {
  // Subscribe to system_peer_deleted WebSocket events (direct broadcast)
  unsubscribePeerDeleted = on('system_peer_deleted', () => {
    console.log('[MassDeleteIndicator] Received system_peer_deleted event')
    massDeleteStore.handlePeerDeleted()
  })

  // Also listen to system_activity_update for deletion events
  // This handles both peer_deleted and openvpn_exit_deleted events
  unsubscribeSystemActivity = on('system_activity_update', (data) => {
    if (data?.event_type === 'peer_deleted') {
      console.log('[MassDeleteIndicator] Received peer_deleted via system_activity_update')
      massDeleteStore.handlePeerDeleted()
    } else if (data?.event_type === 'openvpn_exit_deleted') {
      console.log('[MassDeleteIndicator] Received openvpn_exit_deleted via system_activity_update')
      massDeleteStore.handlePeerDeleted() // Reuse same handler - increments progress
    }
  })
})

onUnmounted(() => {
  if (unsubscribePeerDeleted) {
    unsubscribePeerDeleted()
  }
  if (unsubscribeSystemActivity) {
    unsubscribeSystemActivity()
  }
})
</script>

<style scoped>
/* Custom pulsing animation for delete indicator */
@keyframes pulse-delete {
  0%, 100% {
    opacity: 1;
    box-shadow: 0 0 0 0 rgba(239, 68, 68, 0.4);
  }
  50% {
    opacity: 0.85;
    box-shadow: 0 0 0 4px rgba(239, 68, 68, 0);
  }
}

.animate-pulse-delete {
  animation: pulse-delete 1.5s cubic-bezier(0.4, 0, 0.6, 1) infinite;
}

/* Slow spin for trash icon during deletion */
@keyframes spin-slow {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(-15deg);
  }
}

.animate-spin-slow {
  animation: spin-slow 0.3s ease-in-out infinite alternate;
}
</style>

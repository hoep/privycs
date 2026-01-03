import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

/**
 * Global store for tracking mass delete operations across all pages
 * Shows a pulsing indicator in the header during bulk delete operations
 */
export const useMassDeleteStore = defineStore('massDelete', () => {
  // State
  const isActive = ref(false)
  const totalItems = ref(0)
  const processedItems = ref(0)
  const operationType = ref('peers') // 'peers', 'providers', 'interfaces'
  const startTime = ref(null)
  const completedAt = ref(null)
  const showCompletedMessage = ref(false)

  // Computed
  const progress = computed(() => {
    if (totalItems.value === 0) return 0
    return Math.round((processedItems.value / totalItems.value) * 100)
  })

  const remaining = computed(() => {
    return totalItems.value - processedItems.value
  })

  const progressText = computed(() => {
    return `${processedItems.value}/${totalItems.value}`
  })

  // Actions
  function startOperation(total, type = 'peers') {
    console.log('[MassDeleteStore] startOperation called with total:', total, 'type:', type)
    isActive.value = true
    totalItems.value = total
    processedItems.value = 0
    operationType.value = type
    startTime.value = Date.now()
    completedAt.value = null
    showCompletedMessage.value = false
    console.log('[MassDeleteStore] Operation started, isActive:', isActive.value)
  }

  function incrementProgress() {
    if (processedItems.value < totalItems.value) {
      processedItems.value++
    }

    // Check if completed
    if (processedItems.value >= totalItems.value) {
      completeOperation()
    }
  }

  function setProgress(processed) {
    processedItems.value = processed

    // Check if completed
    if (processedItems.value >= totalItems.value) {
      completeOperation()
    }
  }

  function completeOperation() {
    completedAt.value = Date.now()
    showCompletedMessage.value = true

    // Hide the indicator after 2 seconds
    setTimeout(() => {
      reset()
    }, 2000)
  }

  function reset() {
    isActive.value = false
    totalItems.value = 0
    processedItems.value = 0
    operationType.value = 'peers'
    startTime.value = null
    completedAt.value = null
    showCompletedMessage.value = false
  }

  // Handle WebSocket peer_deleted events
  function handlePeerDeleted() {
    console.log('[MassDeleteStore] handlePeerDeleted called, isActive:', isActive.value, 'processed:', processedItems.value, 'total:', totalItems.value)
    if (isActive.value) {
      incrementProgress()
      console.log('[MassDeleteStore] Progress incremented to:', processedItems.value, '/', totalItems.value)
    }
  }

  return {
    // State
    isActive,
    totalItems,
    processedItems,
    operationType,
    startTime,
    completedAt,
    showCompletedMessage,

    // Computed
    progress,
    remaining,
    progressText,

    // Actions
    startOperation,
    incrementProgress,
    setProgress,
    completeOperation,
    reset,
    handlePeerDeleted
  }
})


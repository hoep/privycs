import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useMassDeleteStore } from './massDelete'

// The massDelete store is pure (no API / websocket). Its only side effect is
// a setTimeout in completeOperation() that resets state after 2s -- we drive
// that with fake timers.

describe('massDelete store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.runOnlyPendingTimers()
    vi.useRealTimers()
  })

  describe('initial state', () => {
    it('starts idle with zeroed counters', () => {
      const store = useMassDeleteStore()
      expect(store.isActive).toBe(false)
      expect(store.totalItems).toBe(0)
      expect(store.processedItems).toBe(0)
      expect(store.operationType).toBe('peers')
      expect(store.startTime).toBeNull()
      expect(store.completedAt).toBeNull()
      expect(store.showCompletedMessage).toBe(false)
    })
  })

  describe('progress getter', () => {
    it('returns 0 when no items (guards divide-by-zero)', () => {
      const store = useMassDeleteStore()
      expect(store.progress).toBe(0)
    })

    it('rounds the processed/total percentage', () => {
      const store = useMassDeleteStore()
      store.startOperation(3, 'peers')
      store.incrementProgress() // 1/3 -> 33
      expect(store.progress).toBe(33)
      store.incrementProgress() // 2/3 -> 67 (rounded)
      expect(store.progress).toBe(67)
    })
  })

  describe('remaining + progressText getters', () => {
    it('computes remaining count and the n/total label', () => {
      const store = useMassDeleteStore()
      store.startOperation(10, 'providers')
      store.setProgress(4)
      expect(store.remaining).toBe(6)
      expect(store.progressText).toBe('4/10')
    })
  })

  describe('startOperation', () => {
    it('activates and seeds fields, defaulting type to peers', () => {
      const store = useMassDeleteStore()
      store.startOperation(5)
      expect(store.isActive).toBe(true)
      expect(store.totalItems).toBe(5)
      expect(store.processedItems).toBe(0)
      expect(store.operationType).toBe('peers')
      expect(typeof store.startTime).toBe('number')
      expect(store.completedAt).toBeNull()
      expect(store.showCompletedMessage).toBe(false)
    })

    it('honours an explicit operation type', () => {
      const store = useMassDeleteStore()
      store.startOperation(2, 'interfaces')
      expect(store.operationType).toBe('interfaces')
    })
  })

  describe('incrementProgress', () => {
    it('increments while below total', () => {
      const store = useMassDeleteStore()
      store.startOperation(3)
      store.incrementProgress()
      expect(store.processedItems).toBe(1)
    })

    it('does not exceed the total', () => {
      const store = useMassDeleteStore()
      store.startOperation(1)
      store.incrementProgress() // hits total -> completes
      store.incrementProgress() // already at total -> no-op
      expect(store.processedItems).toBe(1)
    })

    it('triggers completion when the last item is processed', () => {
      const store = useMassDeleteStore()
      store.startOperation(2)
      store.incrementProgress()
      store.incrementProgress()
      expect(store.showCompletedMessage).toBe(true)
      expect(typeof store.completedAt).toBe('number')
    })
  })

  describe('setProgress', () => {
    it('sets the processed count directly', () => {
      const store = useMassDeleteStore()
      store.startOperation(10)
      store.setProgress(7)
      expect(store.processedItems).toBe(7)
      expect(store.showCompletedMessage).toBe(false)
    })

    it('completes when processed reaches total', () => {
      const store = useMassDeleteStore()
      store.startOperation(5)
      store.setProgress(5)
      expect(store.showCompletedMessage).toBe(true)
    })
  })

  describe('completeOperation auto-reset', () => {
    it('resets the whole store 2s after completion', () => {
      const store = useMassDeleteStore()
      store.startOperation(1, 'interfaces')
      store.incrementProgress() // completes
      expect(store.showCompletedMessage).toBe(true)

      vi.advanceTimersByTime(2000)

      expect(store.isActive).toBe(false)
      expect(store.totalItems).toBe(0)
      expect(store.processedItems).toBe(0)
      expect(store.operationType).toBe('peers')
      expect(store.showCompletedMessage).toBe(false)
      expect(store.completedAt).toBeNull()
    })
  })

  describe('reset', () => {
    it('returns all fields to their initial values', () => {
      const store = useMassDeleteStore()
      store.startOperation(8, 'providers')
      store.setProgress(3)
      store.reset()
      expect(store.isActive).toBe(false)
      expect(store.totalItems).toBe(0)
      expect(store.processedItems).toBe(0)
      expect(store.operationType).toBe('peers')
      expect(store.startTime).toBeNull()
      expect(store.completedAt).toBeNull()
      expect(store.showCompletedMessage).toBe(false)
    })
  })

  describe('handlePeerDeleted', () => {
    it('increments only while an operation is active', () => {
      const store = useMassDeleteStore()
      store.handlePeerDeleted() // inactive -> ignored
      expect(store.processedItems).toBe(0)

      store.startOperation(3)
      store.handlePeerDeleted()
      expect(store.processedItems).toBe(1)
    })
  })
})

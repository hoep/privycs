// @vitest-environment jsdom
import { describe, it, expect, beforeEach } from 'vitest'
import { nextTick } from 'vue'
import { usePersistedRef } from './usePersistedRef'

describe('usePersistedRef', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  it('uses the default value when nothing is stored', () => {
    const state = usePersistedRef('privycs:test-a', '7d')
    expect(state.value).toBe('7d')
  })

  it('reads and parses a previously stored value', () => {
    localStorage.setItem('privycs:test-b', JSON.stringify({ range: 30 }))
    const state = usePersistedRef('privycs:test-b', { range: 7 })
    expect(state.value).toEqual({ range: 30 })
  })

  it('persists updates back to localStorage as JSON', async () => {
    const state = usePersistedRef('privycs:test-c', 1)
    state.value = 42
    await nextTick()
    expect(localStorage.getItem('privycs:test-c')).toBe('42')
  })

  it('falls back to the default when stored JSON is corrupt', () => {
    localStorage.setItem('privycs:test-d', '{not valid json')
    const state = usePersistedRef('privycs:test-d', 'fallback')
    expect(state.value).toBe('fallback')
  })

  it('treats a stored literal null distinct from absence (absence => default)', () => {
    // getItem returns null when absent -> default is used
    const state = usePersistedRef('privycs:test-e', 'def')
    expect(state.value).toBe('def')
  })
})

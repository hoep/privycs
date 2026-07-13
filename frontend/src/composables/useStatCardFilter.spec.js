/**
 * useStatCardFilter — unit tests
 *
 * Logic under test:
 *   - apply() writes the card's value into the filter ref
 *   - clicking the active card toggles back to the allValue sentinel
 *   - clicking a second card switches the filter rather than clearing it
 *   - the all-sentinel card round-trips (set a filter, click all, back to all)
 *   - statCard() exposes the active flag as aria-pressed + the .is-active class
 *   - onChange fires with the resolved value (pagination rewind / refetch hook)
 *
 * Pure ref logic, no DOM and no localStorage, so no jsdom environment needed.
 */
import { describe, it, expect, vi } from 'vitest'
import { ref } from 'vue'
import { useStatCardFilter } from './useStatCardFilter.js'

describe('useStatCardFilter', () => {
  it('apply() sets the filter to the card value', () => {
    const statusFilter = ref('')
    const { apply } = useStatCardFilter(statusFilter)

    apply('active')

    expect(statusFilter.value).toBe('active')
  })

  it('clicking the active card toggles the filter back to allValue', () => {
    const statusFilter = ref('')
    const { apply, isActive } = useStatCardFilter(statusFilter)

    apply('healthy')
    expect(isActive('healthy')).toBe(true)

    apply('healthy')
    expect(statusFilter.value).toBe('')
    expect(isActive('healthy')).toBe(false)
  })

  it('switching between two cards replaces the filter instead of clearing it', () => {
    const statusFilter = ref('')
    const { apply, isActive } = useStatCardFilter(statusFilter)

    apply('healthy')
    apply('unhealthy')

    expect(statusFilter.value).toBe('unhealthy')
    expect(isActive('unhealthy')).toBe(true)
    expect(isActive('healthy')).toBe(false)
  })

  it('round-trips the all-sentinel card', () => {
    const statusFilter = ref('')
    const { apply, isActive } = useStatCardFilter(statusFilter)

    // The all-card is active while nothing is filtered.
    expect(isActive('')).toBe(true)

    apply('active')
    expect(isActive('')).toBe(false)

    // Clicking the all-card clears back to "show everything".
    apply('')
    expect(statusFilter.value).toBe('')
    expect(isActive('')).toBe(true)

    // Clicking it again is idempotent, not a toggle into some other value.
    apply('')
    expect(statusFilter.value).toBe('')
  })

  it('honours a non-empty allValue sentinel', () => {
    // PeersView-style: filters.status uses the string 'all'.
    const status = ref('all')
    const { apply, isActive } = useStatCardFilter(status, { allValue: 'all' })

    apply('connected')
    expect(status.value).toBe('connected')

    apply('connected')
    expect(status.value).toBe('all')
    expect(isActive('all')).toBe(true)
  })

  it('honours a null allValue sentinel', () => {
    // UnifiedConnectionsView-style: filters.protocol resets to null.
    const protocol = ref(null)
    const { apply } = useStatCardFilter(protocol, { allValue: null })

    apply('wireguard')
    expect(protocol.value).toBe('wireguard')

    apply('wireguard')
    expect(protocol.value).toBeNull()
  })

  it('statCard() reflects the active state as aria-pressed and .is-active', () => {
    const statusFilter = ref('')
    const { statCard } = useStatCardFilter(statusFilter)

    expect(statCard('active')['aria-pressed']).toBe(false)
    expect(statCard('active').class).toEqual({ 'is-active': false })

    statCard('active').onClick()

    expect(statusFilter.value).toBe('active')
    expect(statCard('active')['aria-pressed']).toBe(true)
    expect(statCard('active').class).toEqual({ 'is-active': true })
  })

  it('calls onChange with the resolved value on every change', () => {
    const statusFilter = ref('')
    const onChange = vi.fn()
    const { apply } = useStatCardFilter(statusFilter, { onChange })

    apply('unhealthy')
    expect(onChange).toHaveBeenCalledWith('unhealthy')

    // Toggling off reports the sentinel, not the card's own value.
    apply('unhealthy')
    expect(onChange).toHaveBeenLastCalledWith('')
    expect(onChange).toHaveBeenCalledTimes(2)
  })
})

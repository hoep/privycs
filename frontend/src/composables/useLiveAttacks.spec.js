import { describe, it, expect, vi } from 'vitest'

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn(async () => ({
    // What the gateway sends for an hour without alerts: null, not [].
    stats: { alerts: 0, per_minute: null, categories: null, agents: null, signatures: null, ports: null },
    events: [],
  })),
}))

import { useLiveAttacks } from './useLiveAttacks'

describe('useLiveAttacks', () => {
  it('treats null lists from the gateway as empty instead of crashing', async () => {
    const live = useLiveAttacks()
    await live.poll()
    expect(live.stats.per_minute).toEqual([])
    expect(live.stats.categories).toEqual([])
    expect(() => live.tiles.value).not.toThrow()
    expect(() => live.rings()).not.toThrow()
  })
})

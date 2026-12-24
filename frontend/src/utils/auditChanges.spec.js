import { describe, it, expect } from 'vitest'
import { auditChanges } from './auditChanges'

describe('auditChanges', () => {
  it('lists only the fields that change', () => {
    expect(auditChanges({ state_before: { role: 'user', email: 'a' }, state_after: { role: 'admin', email: 'a', tags: ['x'] } })).toEqual([
      { field: 'role', before: 'user', after: 'admin' },
      { field: 'tags', before: '-', after: '["x"]' },
    ])
  })
  it('shows what a deleted entry was', () => {
    expect(auditChanges({ state_before: { name: 'wg1' } })).toEqual([{ field: 'name', before: 'wg1', after: '-' }])
  })
  it('has nothing without states', () => {
    expect(auditChanges(null)).toEqual([])
  })
})

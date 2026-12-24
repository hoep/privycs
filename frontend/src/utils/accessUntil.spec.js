import { describe, it, expect } from 'vitest'
import { expiryChange, toLocalInput } from './accessUntil.js'

describe('accessUntil', () => {
  it('round-trips a time through the local input', () => {
    const local = toLocalInput('2030-05-01T10:30:00Z')
    expect(expiryChange(local, '')).toEqual({ expires_at: '2030-05-01T10:30:00.000Z' })
    expect(toLocalInput(null)).toBe('')
  })
  it('sends only a change', () => {
    expect(expiryChange('', '')).toEqual({})
    expect(expiryChange('', '2030-05-01T10:30')).toEqual({ clear_expiry: true })
  })
})

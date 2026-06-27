import { describe, it, expect } from 'vitest'
import { smallSubnetWarning } from './subnet'

describe('smallSubnetWarning', () => {
  it('warns for /32 (singular address)', () => {
    const w = smallSubnetWarning('10.0.0.1/32')
    expect(w).toContain('/32')
    expect(w).toContain('only 1 address')
    expect(w).not.toContain('addresses')
  })

  it('warns for /31 (2 addresses, plural)', () => {
    const w = smallSubnetWarning('10.0.0.0/31')
    expect(w).toContain('only 2 addresses')
  })

  it('warns for /30 (4 addresses, plural)', () => {
    const w = smallSubnetWarning('10.0.0.0/30')
    expect(w).toContain('only 4 addresses')
  })

  it('returns empty for a comfortable /24', () => {
    expect(smallSubnetWarning('10.0.0.1/24')).toBe('')
  })

  it('uses the IPv4 part of a dual-stack value', () => {
    expect(smallSubnetWarning('10.0.0.1/30,fd00::/64')).toContain('/30')
  })

  it('returns empty for falsy input', () => {
    expect(smallSubnetWarning('')).toBe('')
    expect(smallSubnetWarning(null)).toBe('')
    expect(smallSubnetWarning(undefined)).toBe('')
  })

  it('returns empty when no IPv4 part present', () => {
    expect(smallSubnetWarning('fd00::/64')).toBe('')
  })

  it('returns empty when no prefix is present', () => {
    expect(smallSubnetWarning('10.0.0.1')).toBe('')
  })

  it('returns empty for prefixes below 30', () => {
    expect(smallSubnetWarning('10.0.0.0/29')).toBe('')
    expect(smallSubnetWarning('10.0.0.0/0')).toBe('')
  })

  it('tolerates trailing whitespace after the prefix', () => {
    expect(smallSubnetWarning('10.0.0.1/30  ')).toContain('/30')
  })
})

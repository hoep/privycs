import { describe, it, expect } from 'vitest'
import { niceCeil, niceAxisMax, compactNum } from './divergingChart'

describe('niceCeil', () => {
  it('rounds magnitudes up to 1/2/5 * 10^n bounds', () => {
    expect(niceCeil(0.9)).toBe(1)
    expect(niceCeil(1)).toBe(1)
    expect(niceCeil(1.5)).toBe(2)
    expect(niceCeil(2)).toBe(2)
    expect(niceCeil(3)).toBe(5)
    expect(niceCeil(5)).toBe(5)
    expect(niceCeil(6)).toBe(10)
    expect(niceCeil(42)).toBe(50)
    expect(niceCeil(120)).toBe(200)
  })

  it('uses absolute value of negatives', () => {
    expect(niceCeil(-42)).toBe(50)
  })

  it('returns 1 for zero, negative-zero, and non-finite input', () => {
    expect(niceCeil(0)).toBe(1)
    expect(niceCeil(-0)).toBe(1)
    expect(niceCeil(Infinity)).toBe(1)
    expect(niceCeil(NaN)).toBe(1)
  })
})

describe('niceAxisMax', () => {
  it('finds the largest absolute value across multiple series and rounds up', () => {
    expect(niceAxisMax([1, 2, 3], [-42, 5])).toBe(50)
  })

  it('handles a single series', () => {
    expect(niceAxisMax([10, 20, 30])).toBe(50)
  })

  it('ignores null/undefined series and falls back to 1 when all zero', () => {
    expect(niceAxisMax(null, undefined, [0, 0])).toBe(1)
    expect(niceAxisMax()).toBe(1)
  })
})

describe('compactNum', () => {
  it('returns plain "0" for zero', () => {
    expect(compactNum(0)).toBe('0')
  })

  it('renders sub-unit values with a k suffix instead of collapsing to 0', () => {
    expect(compactNum(0.5)).toBe('512k')
    expect(compactNum(0.001)).toBe('1k')
  })

  it('renders mid-range values with adaptive precision', () => {
    expect(compactNum(2.1)).toBe('2.1M')
    expect(compactNum(12)).toBe('12M')
    expect(compactNum(320)).toBe('320M')
  })

  it('renders values below one kilobyte in bytes instead of 0k', () => {
    expect(compactNum(0.0001)).toBe('105B')
    expect(compactNum(1e-9)).toBe('1B')
  })

  it('renders large values with a G suffix', () => {
    expect(compactNum(1024)).toBe('1.0G')
    expect(compactNum(2150)).toBe('2.1G')
  })

  it('uses absolute value of negatives', () => {
    expect(compactNum(-12)).toBe('12M')
  })
})

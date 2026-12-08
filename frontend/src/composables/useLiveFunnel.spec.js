// @vitest-environment jsdom
import { describe, it, expect, vi, afterEach } from 'vitest'
import { createFunnel, weightedPick, formatMbps, readFunnelColors } from './useLiveFunnel'

afterEach(() => {
  vi.restoreAllMocks()
  document.documentElement.style.removeProperty('--color-primary-500')
})

describe('weightedPick', () => {
  it('picks proportionally to the weight', () => {
    const items = [{ n: 'a', w: 1 }, { n: 'b', w: 3 }]
    vi.spyOn(Math, 'random').mockReturnValue(0.2) // 0.8 of 4 -> inside a
    expect(weightedPick(items, (x) => x.w).n).toBe('a')
    Math.random.mockReturnValue(0.5) // 2.0 of 4 -> inside b
    expect(weightedPick(items, (x) => x.w).n).toBe('b')
  })

  it('returns the first item when every weight is zero', () => {
    vi.spyOn(Math, 'random').mockReturnValue(0.9999999)
    expect(weightedPick([{ w: 0, first: true }, { w: 0 }], (x) => x.w).first).toBe(true)
  })
})

describe('formatMbps', () => {
  it('uses more decimals for small values', () => {
    expect(formatMbps(0.0234)).toBe('0.023')
    expect(formatMbps(3.789)).toBe('3.79')
    expect(formatMbps(29.67)).toBe('29.7')
    expect(formatMbps(undefined)).toBe('0')
  })
})

describe('readFunnelColors', () => {
  it('wraps theme triplets in rgb() and falls back when unset', () => {
    document.documentElement.style.setProperty('--color-primary-500', '0 205 171')
    const c = readFunnelColors()
    expect(c.teal).toBe('rgb(0 205 171)')
    expect(c.danger).toBe('#ef4444')
  })
})

describe('createFunnel', () => {
  it('is inert without a 2D context (jsdom) and cleans up', () => {
    const canvas = document.createElement('canvas')
    vi.spyOn(canvas, 'getContext').mockReturnValue(null)
    const removeSpy = vi.spyOn(window, 'removeEventListener')
    const f = createFunnel(canvas, { compact: true, rings: () => [{ nodes: [] }, { nodes: [] }, { nodes: [] }, { nodes: [] }], labels: [], center: () => ({}) })
    f.add({ path: [null, 'a', 'b', 'c'], stop: 4, size: 2 })
    expect(f.particleCount()).toBe(0)
    f.destroy()
    expect(removeSpy).toHaveBeenCalledWith('resize', expect.any(Function))
  })
})

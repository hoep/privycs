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

  // A recording 2D context: text is 6 px per character.
  function fakeContext(texts) {
    const noop = () => {}
    const ctx = { textAlign: 'left', font: '' }
    for (const m of ['setTransform', 'clearRect', 'fillRect', 'beginPath', 'moveTo', 'lineTo', 'stroke', 'ellipse',
      'arc', 'fill', 'save', 'restore', 'clip', 'drawImage', 'rect', 'roundRect']) ctx[m] = noop
    ctx.measureText = (t) => ({ width: String(t).length * 6 })
    ctx.fillText = (t, x) => texts.push({ t, x, align: ctx.textAlign })
    return ctx
  }

  it('keeps labels inside a phone-width canvas and observes its size', () => {
    const texts = []
    const canvas = document.createElement('canvas')
    vi.spyOn(canvas, 'getContext').mockReturnValue(fakeContext(texts))
    Object.defineProperty(canvas, 'clientWidth', { value: 340 })
    Object.defineProperty(canvas, 'clientHeight', { value: 500 })
    Object.defineProperty(canvas, 'offsetParent', { value: document.body })
    const observe = vi.fn(), disconnect = vi.fn()
    vi.stubGlobal('ResizeObserver', class { observe(el) { observe(el) } disconnect() { disconnect() } })
    let frames = 0
    vi.stubGlobal('requestAnimationFrame', (cb) => (frames++ < 2 ? cb(16 * frames) : 0))
    vi.stubGlobal('cancelAnimationFrame', () => {})
    const long = 'wgVPNProviders2@prod-'.repeat(3) // 60 chars = 360 px, wider than the canvas
    const f = createFunnel(canvas, {
      compact: false,
      rings: () => [{ name: 'IN', nodes: ['wgShield1', 'wgShield2'] }, { name: 'AGENT', nodes: ['dev', 'edge-vienna'] },
        { name: 'PROVIDER', nodes: ['wgVPNProviders1', long] }, { name: 'COUNTRY', nodes: ['AT', 'JP'] }],
      labels: [0, 1, 2, 3], nodeColor: () => 'teal', center: () => ({ value: '1', unit: 'Mbit/s', label: 'X', frac: 0.5 }),
    })
    expect(observe).toHaveBeenCalledWith(canvas)
    const nodeLabels = texts.filter((x) => !['1', 'Mbit/s', 'X'].includes(x.t))
    expect(nodeLabels.length).toBeGreaterThan(0)
    for (const { t, x, align } of nodeLabels) {
      const w = t.length * 6
      const [l, r] = align === 'right' ? [x - w, x] : align === 'center' ? [x - w / 2, x + w / 2] : [x, x + w]
      expect(l).toBeGreaterThanOrEqual(0)
      expect(r).toBeLessThanOrEqual(340)
    }
    // ring 0 and the ring names are not drawn on a phone
    expect(texts.some((x) => ['wgShield1', 'AGENT', 'PROVIDER'].includes(x.t))).toBe(false)
    expect(texts.some((x) => x.t.endsWith('…'))).toBe(true)
    f.destroy()
    expect(disconnect).toHaveBeenCalled()
    vi.unstubAllGlobals()
  })
})

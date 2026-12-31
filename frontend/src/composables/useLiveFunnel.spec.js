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
    const f = createFunnel(canvas, { compact: true, rings: () => [{ nodes: [] }, { nodes: [] }, { nodes: [] }, { nodes: [] }], center: () => ({}) })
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
    ctx.fillText = (t, x, y) => texts.push({ t, x, y, align: ctx.textAlign })
    return ctx
  }

  const node = (id, extra) => ({ id, label: id, value: '1.5', color: 'teal', ...extra })
  function draw(width, height, rings, links) {
    const texts = []
    const canvas = document.createElement('canvas')
    vi.spyOn(canvas, 'getContext').mockReturnValue(fakeContext(texts))
    Object.defineProperty(canvas, 'clientWidth', { value: width })
    Object.defineProperty(canvas, 'clientHeight', { value: height })
    Object.defineProperty(canvas, 'offsetParent', { value: document.body })
    const observe = vi.fn(), disconnect = vi.fn()
    vi.stubGlobal('ResizeObserver', class { observe(el) { observe(el) } disconnect() { disconnect() } })
    let frames = 0
    vi.stubGlobal('requestAnimationFrame', (cb) => (frames++ < 1 ? cb(16) : 0))
    vi.stubGlobal('cancelAnimationFrame', () => {})
    const f = createFunnel(canvas, { compact: true, rings: () => rings, links, center: () => ({ value: '1', unit: 'Mbit/s', label: 'X', frac: 0.5 }) })
    expect(observe).toHaveBeenCalledWith(canvas)
    f.add({ path: ['c0', 'gone', 'dev', 'AT'], stop: 4, size: 2, color: 'teal' })
    expect(f.particleCount()).toBe(1)
    f.destroy()
    expect(disconnect).toHaveBeenCalled()
    vi.unstubAllGlobals()
    return texts.filter((x) => !['1', 'Mbit/s', 'X'].includes(x.t))
  }

  it.each([[340, 400], [586, 400]])('writes every node once, inside a canvas of %i px, without overlaps', (width, height) => {
    const long = 'Laptop of a person with a very long name '.repeat(3)
    const rings = [
      { name: 'CLIENTS', nodes: [...Array(8)].map((_, i) => node('c' + i, i ? {} : { label: long })) },
      { name: 'INTERFACES', nodes: [...Array(7)].map((_, i) => node('i' + i)) },
      { name: 'SITES', nodes: [...Array(5)].map((_, i) => node(i ? 's' + i : 'dev', { dim: i > 2 })) },
      { name: 'EXITS', nodes: [...Array(8)].map((_, i) => node(i ? 'x' + i : 'AT')) },
    ]
    const texts = draw(width, height, rings, () => [{ path: ['c0', 'i0', 'dev', 'AT'], color: 'teal', frac: 1 }])
    const names = texts.filter((x) => x.t !== '1.5').map((x) => x.t)
    const labels = rings.flatMap((r) => [r.name, ...r.nodes.map((n) => n.label)]).filter((t) => t !== long)
    expect(names.filter((t) => !t.endsWith('…')).sort()).toEqual(labels.sort())
    expect(names.filter((t) => t.endsWith('…'))).toHaveLength(1) // only the long name is shortened
    expect(texts.filter((x) => x.t === '1.5')).toHaveLength(28) // never the value
    const box = ({ t, x, y, align }) => (align === 'right' ? [x - t.length * 6, x, y] : [x, x + t.length * 6, y])
    const boxes = texts.map(box)
    boxes.forEach(([l, r, y], i) => {
      expect(l).toBeGreaterThanOrEqual(0)
      expect(r).toBeLessThanOrEqual(width)
      expect(y).toBeLessThanOrEqual(height)
      for (const [l2, r2, y2] of boxes.slice(i + 1)) expect(Math.abs(y - y2) < 9 && l < r2 && l2 < r).toBe(false)
    })
  })
})

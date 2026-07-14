// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { createScrollHintTracker } from './scrollHintTracker'

// jsdom does not lay elements out, so a real element's scrollHeight/clientHeight
// are 0. We use a real <div> (so MutationObserver/ResizeObserver accept it as a
// Node) and override the geometry getters to drive the overflow/at-bottom logic.
function makeEl({ scrollHeight, clientHeight, scrollTop }) {
  const el = document.createElement('div')
  Object.defineProperty(el, 'scrollHeight', { value: scrollHeight, configurable: true })
  Object.defineProperty(el, 'clientHeight', { value: clientHeight, configurable: true })
  let _top = scrollTop
  Object.defineProperty(el, 'scrollTop', {
    get: () => _top,
    set: (v) => { _top = v },
    configurable: true,
  })
  document.body.appendChild(el)
  return el
}

describe('createScrollHintTracker', () => {
  let rafQueue
  beforeEach(() => {
    rafQueue = []
    // Queue RAF callbacks, flush them on demand for deterministic timing.
    vi.stubGlobal('requestAnimationFrame', (cb) => {
      rafQueue.push(cb)
      return rafQueue.length
    })
    vi.stubGlobal('cancelAnimationFrame', () => {})
  })
  afterEach(() => {
    vi.unstubAllGlobals()
    document.body.innerHTML = ''
  })

  const flush = () => {
    const q = rafQueue
    rafQueue = []
    q.forEach((cb) => cb())
  }

  it('reports true when content overflows and is not scrolled to the bottom', () => {
    const el = makeEl({ scrollHeight: 1000, clientHeight: 200, scrollTop: 0 })
    const calls = []
    createScrollHintTracker(el, (show) => calls.push(show))
    flush()
    expect(calls.at(-1)).toBe(true)
  })

  it('reports false when scrolled to the bottom', () => {
    const el = makeEl({ scrollHeight: 1000, clientHeight: 200, scrollTop: 800 })
    const calls = []
    createScrollHintTracker(el, (show) => calls.push(show))
    flush()
    expect(calls.at(-1)).toBe(false)
  })

  it('reports false when content does not overflow', () => {
    const el = makeEl({ scrollHeight: 150, clientHeight: 200, scrollTop: 0 })
    const calls = []
    createScrollHintTracker(el, (show) => calls.push(show))
    flush()
    expect(calls.at(-1)).toBe(false)
  })

  it('coalesces multiple schedules into a single compute via one RAF', () => {
    const el = makeEl({ scrollHeight: 1000, clientHeight: 200, scrollTop: 0 })
    const calls = []
    const tracker = createScrollHintTracker(el, (show) => calls.push(show))
    // constructor already scheduled once; extra refresh() calls must not stack
    tracker.refresh()
    tracker.refresh()
    expect(rafQueue.length).toBe(1)
    flush()
    expect(calls.length).toBe(1)
  })

  it('recomputes on a scroll event after geometry changes', () => {
    const el = makeEl({ scrollHeight: 1000, clientHeight: 200, scrollTop: 0 })
    const calls = []
    createScrollHintTracker(el, (show) => calls.push(show))
    flush()
    expect(calls.at(-1)).toBe(true)
    el.scrollTop = 800
    el.dispatchEvent(new Event('scroll'))
    flush()
    expect(calls.at(-1)).toBe(false)
  })

  it('destroy removes the scroll listener so later events do not recompute', () => {
    const el = makeEl({ scrollHeight: 1000, clientHeight: 200, scrollTop: 0 })
    const calls = []
    const tracker = createScrollHintTracker(el, (show) => calls.push(show))
    flush()
    const countBefore = calls.length
    tracker.destroy()
    el.scrollTop = 800
    el.dispatchEvent(new Event('scroll'))
    flush()
    expect(calls.length).toBe(countBefore)
  })
})

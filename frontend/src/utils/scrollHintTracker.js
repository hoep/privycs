/**
 * createScrollHintTracker
 *
 * Framework-agnostic core for the "scroll for more" affordance. Watches a
 * scroll container and reports whether more content sits below the fold
 * (i.e. the element overflows AND is not scrolled to the bottom).
 *
 * Updates fire on scroll, on content mutation (a fixed-height scroller can grow
 * its content without changing its own box, so a ResizeObserver alone misses
 * it), and on resize -- all batched into a single animation frame.
 *
 * @param {HTMLElement} el scroll container
 * @param {(show: boolean) => void} onChange called with the current hint state
 * @returns {{ refresh: () => void, destroy: () => void }}
 */
export function createScrollHintTracker(el, onChange) {
  let raf = 0

  const compute = () => {
    raf = 0
    const overflowing = el.scrollHeight - el.clientHeight > 2
    const atBottom = el.scrollTop + el.clientHeight >= el.scrollHeight - 2
    onChange(overflowing && !atBottom)
  }

  const schedule = () => {
    if (raf) return
    raf = requestAnimationFrame(compute)
  }

  el.addEventListener('scroll', schedule, { passive: true })

  let mo = null
  let ro = null
  if (typeof MutationObserver !== 'undefined') {
    mo = new MutationObserver(schedule)
    mo.observe(el, { childList: true, subtree: true, characterData: true })
  }
  if (typeof ResizeObserver !== 'undefined') {
    ro = new ResizeObserver(schedule)
    ro.observe(el)
  }
  window.addEventListener('resize', schedule, { passive: true })

  schedule()

  return {
    refresh: schedule,
    destroy() {
      el.removeEventListener('scroll', schedule)
      window.removeEventListener('resize', schedule)
      if (mo) mo.disconnect()
      if (ro) ro.disconnect()
      if (raf) cancelAnimationFrame(raf)
    },
  }
}

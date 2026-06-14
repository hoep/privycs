import { ref, watch, onMounted, onBeforeUnmount } from 'vue'

/**
 * useScrollHint
 *
 * Tracks whether a scrollable element has more content below the fold, so a
 * card can show a "scroll for more" affordance (a down chevron) that hides once
 * the user has scrolled to the bottom.
 *
 * Pass a template ref pointing at the scroll container. The element may appear
 * after mount (e.g. behind a v-if loading state) -- the watcher re-attaches the
 * listeners whenever the ref resolves.
 *
 * @param {import('vue').Ref<HTMLElement|null>} elRef template ref of the scroll container
 * @returns {{ showHint: import('vue').Ref<boolean>, refresh: () => void }}
 */
export function useScrollHint(elRef) {
  const showHint = ref(false)
  let target = null
  let mo = null
  let raf = 0

  const update = () => {
    raf = 0
    const el = target
    if (!el) {
      showHint.value = false
      return
    }
    const overflowing = el.scrollHeight - el.clientHeight > 2
    const atBottom = el.scrollTop + el.clientHeight >= el.scrollHeight - 2
    showHint.value = overflowing && !atBottom
  }

  // Batch updates from scroll / mutation / resize bursts into one frame.
  const schedule = () => {
    if (raf) return
    raf = requestAnimationFrame(update)
  }

  const detach = () => {
    if (target) target.removeEventListener('scroll', schedule)
    if (mo) {
      mo.disconnect()
      mo = null
    }
    target = null
  }

  const attach = (el) => {
    detach()
    if (!el) {
      showHint.value = false
      return
    }
    target = el
    el.addEventListener('scroll', schedule, { passive: true })
    if (typeof MutationObserver !== 'undefined') {
      // Content can grow inside a fixed-height scroller without changing the
      // scroller's own box, so watch the subtree rather than the element size.
      mo = new MutationObserver(schedule)
      mo.observe(el, { childList: true, subtree: true })
    }
    schedule()
  }

  watch(elRef, (el) => attach(el), { immediate: true })

  onMounted(() => {
    window.addEventListener('resize', schedule, { passive: true })
    schedule()
  })

  onBeforeUnmount(() => {
    detach()
    window.removeEventListener('resize', schedule)
    if (raf) cancelAnimationFrame(raf)
  })

  return { showHint, refresh: schedule }
}

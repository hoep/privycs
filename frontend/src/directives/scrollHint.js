import { createScrollHintTracker } from '@/utils/scrollHintTracker'

/**
 * v-scroll-hint
 *
 * Drop-in scroll affordance for cards. Put it on the scrollable element inside a
 * card and it injects a bobbing down-chevron (+ a soft fade) pinned to the
 * bottom-right of the surrounding card panel, shown only while more content
 * sits below the fold and hidden once scrolled to the bottom.
 *
 * The chevron is appended to the nearest card-like ancestor (.panel / .card, or
 * an element marked data-scroll-hint-host) so it sits at the card corner rather
 * than inside the scroll area. That host is made position:relative if needed.
 *
 * Usage: <div class="dx-feed" style="overflow-y:auto;max-height:384px" v-scroll-hint>
 */

const CHEVRON_SVG =
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 9l6 6 6-6"/></svg>'

function isCardLike(elm) {
  if (!elm.classList) return false
  if (elm.classList.contains('panel') || elm.classList.contains('card')) return true
  // Tailwind-utility card: rounded corners + a border/shadow + a surface bg.
  const c = typeof elm.className === 'string' ? elm.className : ''
  return /\brounded(-|\b)/.test(c) && /\b(border|shadow)/.test(c) && /\bbg-(surface|card|white|neutral)/.test(c)
}

function findHost(el) {
  let p = el.parentElement
  while (p) {
    if (p.dataset && p.dataset.scrollHintHost !== undefined) return p
    if (isCardLike(p)) return p
    p = p.parentElement
  }
  return el.parentElement || el
}

export const scrollHint = {
  mounted(el) {
    // Defer one frame so layout and any initial child content exist.
    requestAnimationFrame(() => {
      if (el.__scrollHint) return

      const host = findHost(el)
      if (getComputedStyle(host).position === 'static') {
        host.style.position = 'relative'
      }

      const fade = document.createElement('div')
      fade.className = 'scroll-hint-fade'
      fade.style.display = 'none'

      const chip = document.createElement('div')
      chip.className = 'scroll-hint'
      chip.setAttribute('aria-hidden', 'true')
      chip.innerHTML = CHEVRON_SVG
      chip.style.display = 'none'

      host.appendChild(fade)
      host.appendChild(chip)

      const tracker = createScrollHintTracker(el, (show) => {
        const v = show ? '' : 'none'
        fade.style.display = v
        chip.style.display = v
      })

      el.__scrollHint = {
        refresh: tracker.refresh,
        destroy() {
          tracker.destroy()
          fade.remove()
          chip.remove()
        },
      }
    })
  },
  updated(el) {
    if (el.__scrollHint) el.__scrollHint.refresh()
  },
  unmounted(el) {
    if (el.__scrollHint) {
      el.__scrollHint.destroy()
      el.__scrollHint = null
    }
  },
}

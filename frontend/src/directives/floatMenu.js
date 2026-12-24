// Keeps an open Headless UI menu next to its button while the menu itself is
// teleported to <body>. A menu inside a table would otherwise be cut off by the
// table's scroll box. The value names the edge that lines up with the button:
//
//   <Teleport to="body"><transition><MenuItems v-float-menu="'right'" ...>
//
// Headless UI writes the id of the button into aria-labelledby.
const GAP = 4
const EDGE = 8

function place(el, side) {
  const button = document.getElementById(el.getAttribute('aria-labelledby') || '')
  if (!button) return
  const b = button.getBoundingClientRect()
  // offsetWidth/Height ignore the scale of the opening transition.
  const width = el.offsetWidth
  const height = el.offsetHeight
  const wanted = side === 'right' ? b.right - width : b.left
  const left = Math.max(EDGE, Math.min(wanted, window.innerWidth - width - EDGE))
  const below = window.innerHeight - b.bottom
  const up = below < height + GAP + EDGE && b.top > below
  const top = up ? Math.max(EDGE, b.top - height - GAP) : b.bottom + GAP
  Object.assign(el.style, {
    position: 'fixed', margin: '0', right: 'auto', bottom: 'auto', zIndex: '9999',
    left: `${left}px`, top: `${top}px`,
  })
}

export default {
  mounted(el, binding) {
    if (!(el instanceof HTMLElement)) return
    const update = () => place(el, binding.value)
    el.__floatMenu = update
    update()
    window.addEventListener('scroll', update, true)
    window.addEventListener('resize', update)
  },
  updated(el) {
    el.__floatMenu?.()
  },
  beforeUnmount(el) {
    if (!el.__floatMenu) return
    window.removeEventListener('scroll', el.__floatMenu, true)
    window.removeEventListener('resize', el.__floatMenu)
    delete el.__floatMenu
  },
}

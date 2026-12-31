/**
 * Live funnel canvas engine for the dashboard cards "Live traffic" and
 * "Attacks live".
 *
 * Four labelled rings from outside in, then the Privycs logo at the bottom.
 * Each ring has its own list beside the funnel: a heading and one line per
 * node with its value, joined to the node by a thin line. Rings alternate
 * between the left and the right list and keep their nodes on that side, so a
 * list never crosses the funnel and every node is written exactly once.
 *
 * Particles travel ring to ring along a path of node IDS (nodes come and go as
 * live data changes; an id that vanished continues straight in). A particle
 * either stops on a ring and fades (stop = ring index) or falls into the logo
 * (stop = 4), which lights up.
 *
 * Colours come from the console theme tokens and are re-read when the theme
 * changes. The engine renders nothing when the canvas has no 2D context
 * (jsdom), so components stay testable.
 */

const SQUASH = 0.36
const NARROW_PX = 460
const ARC = 1.15 // nodes of a ring spread over +/- this angle on their side
const SANS = 'Inter, system-ui, sans-serif'
const MONO = '"Fira Code", monospace'

function rgbVar(cs, name, fallback) {
  const v = cs.getPropertyValue(name).trim()
  return v ? `rgb(${v})` : fallback
}

/** Resolve the theme colours the funnel draws with. */
export function readFunnelColors() {
  const cs = getComputedStyle(document.documentElement)
  const plain = (n, f) => cs.getPropertyValue(n).trim() || f
  return {
    teal: rgbVar(cs, '--color-primary-500', '#00cdab'),
    teal2: rgbVar(cs, '--color-primary-300', '#5eead4'),
    warn: rgbVar(cs, '--color-warning-500', '#f59e0b'),
    danger: rgbVar(cs, '--color-error-500', '#ef4444'),
    info: rgbVar(cs, '--color-info-500', '#3b82f6'),
    fg: rgbVar(cs, '--color-text', '#e6f1ef'),
    fg2: rgbVar(cs, '--color-text-secondary', '#9db1ad'),
    fg3: rgbVar(cs, '--color-text-tertiary', '#627773'),
    card: plain('--card', '#0c1318'),
    line: plain('--line', 'rgba(127,127,127,.2)'),
  }
}

/**
 * Create a funnel on a canvas.
 * cfg: {
 *   compact: bool,
 *   rings: () => [{ name, nodes: [{ id, label, value, color, dim }] } x4],
 *   links: () => [{ path: [id x4], color, frac }], // current connections (optional)
 *   dust: () => number,                 // points in the outer cloud
 *   center: () => ({ value, unit, label, frac, color }),
 *   logo: HTMLImageElement | null,
 * }
 */
export function createFunnel(canvas, cfg) {
  const ctx = canvas && canvas.getContext ? canvas.getContext('2d') : null
  const parts = []
  let dust = []
  let colors = readFunnelColors()
  let W = 0, H = 0, cx = 0, cy = 0, R = 0, colW = 0
  let view = [] // the rings with the place of every node, set once per frame
  // narrow: phone width. Smaller type, and the lists reach over the edge of
  // the funnel. stretch = depth factor, uses the height of the canvas.
  let narrow = false, stretch = 1.9
  let flash = 0, gauge = 0, last = 0, raf = 0, stopped = false
  const compact = !!cfg.compact
  const radii = compact ? [1, 0.74, 0.52, 0.32, 0.12] : [1, 0.76, 0.55, 0.36, 0.13]
  const depth = compact ? [0, 0.10, 0.22, 0.36, 0.52] : [0, 0.12, 0.25, 0.40, 0.58]

  function resize() {
    if (!ctx) return
    const dpr = Math.min(window.devicePixelRatio || 1, 2)
    W = canvas.clientWidth || 600
    H = canvas.clientHeight || 400
    canvas.width = W * dpr
    canvas.height = H * dpr
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    narrow = W < NARROW_PX
    colW = narrow ? W * 0.36 : Math.min(compact ? 194 : 240, W * 0.33)
    const free = W / 2 - colW + (narrow ? 16 : 2)
    R = Math.max(40, Math.min(free, H / (SQUASH * 2 + 1.42)))
    cx = W / 2
    fitHeight()
    layout()
    seedDust()
  }

  // The lists limit the width of the funnel, so its default depth would leave
  // the lower part of the canvas empty: stretch it (capped) and centre the
  // funnel in what is left.
  function fitHeight() {
    cy = R * SQUASH * 1.15 + 14
    const free = H - cy - (gaugeR() + plateGap() + plateH() + 10)
    stretch = Math.max(1.9, Math.min(6, free / (R * depth[4])))
    cy += Math.max(0, (free - R * depth[4] * stretch) / 2)
  }

  const isLeft = (l) => l % 2 === 0
  const rowH = () => (compact ? 15 : 18)
  const headH = () => (compact ? 17 : 21)

  // Places every ring's list and its nodes. The upper list of a side starts at
  // the top, the lower one beside its ring, both kept inside the canvas.
  function layout() {
    const rings = cfg.rings()
    view = rings.map((ring, l) => {
      const n = ring.nodes.length
      return {
        name: ring.name,
        nodes: ring.nodes.map((node, i) => {
          const spread = n > 1 ? -ARC + (i / (n - 1)) * 2 * ARC : 0
          return { ...node, a: isLeft(l) ? Math.PI - spread : spread }
        }),
      }
    })
    for (const side of [[0, 2], [1, 3]]) {
      const h = side.map((l) => (view[l]?.nodes.length ? headH() + view[l].nodes.length * rowH() : 0))
      const lower = Math.max(h[0] + 22, Math.min(ringY(side[1]) - h[1] / 2, H - h[1] - 8))
      ;[8, lower].forEach((top, i) => { if (view[side[i]]) view[side[i]].top = top })
    }
  }

  const logoR = () => Math.max(compact ? 22 : 30, R * radii[4] * 1.05)
  const gaugeR = () => logoR() + (compact ? 7 : 10)
  const plateGap = () => (compact ? 12 : 16)
  const plateH = () => (compact ? 40 : 52)

  function seedDust() {
    const n = Math.min(compact ? 320 : 700, Math.max(40, cfg.dust ? cfg.dust() : 200))
    dust = []
    for (let i = 0; i < n; i++) {
      dust.push({ a: Math.random() * Math.PI * 2, r: R * (1 + Math.random() * 0.15), s: Math.random() * 1.3 + 0.3, v: (Math.random() * 0.4 + 0.1) * 0.002 })
    }
  }

  const ringY = (l) => cy + R * depth[l] * stretch
  const ringPt = (l, a) => ({ x: cx + Math.cos(a) * R * radii[l], y: ringY(l) + Math.sin(a) * R * radii[l] * SQUASH })

  function angleOf(l, id) {
    const node = view[l]?.nodes.find((x) => x.id === id)
    return node ? node.a : null
  }

  // A path entry that is null or not (any more) a node continues the
  // particle straight in from the previous ring instead of jumping.
  function baseAngle(p, l) {
    const a = p.path[l] == null ? null : angleOf(l, p.path[l])
    if (a != null) return a
    return l === 0 ? p.a0 : baseAngle(p, l - 1)
  }

  function pointOf(p, l) {
    return l >= 4 ? { x: cx, y: ringY(4) } : ringPt(l, baseAngle(p, l) + p.jit)
  }

  function position(p) {
    const seg = Math.min(Math.floor(p.t), 4)
    const f = p.t - seg
    const A = pointOf(p, seg)
    const B = pointOf(p, Math.min(seg + 1, 4))
    const e = f * f * (3 - 2 * f)
    return { x: A.x + (B.x - A.x) * e, y: A.y + (B.y - A.y) * e }
  }

  /** Add a particle: { path: [id0, id1, id2, id3], stop: 3|4, color, size, alpha } */
  function add(p) {
    if (!ctx || parts.length > 900) return
    parts.push({
      ...p, t: 0, a0: Math.random() * Math.PI * 2, jit: (Math.random() - 0.5) * 0.1,
      v: (0.004 + Math.random() * 0.003) * (compact ? 1.2 : 1),
    })
  }

  function drawFrame(dt) {
    layout()
    ctx.clearRect(0, 0, W, H)
    ctx.fillStyle = colors.fg3
    ctx.globalAlpha = 0.45
    for (const d of dust) {
      d.a += d.v * dt * 0.06
      ctx.fillRect(cx + Math.cos(d.a) * d.r, cy + Math.sin(d.a) * d.r * SQUASH, d.s, d.s)
    }
    ctx.globalAlpha = 1
    drawGrid()
    drawLinks()
    drawParticles(dt)
    view.forEach(drawRing)
    drawCenter(dt)
  }

  function drawGrid() {
    ctx.strokeStyle = colors.line
    ctx.lineWidth = 1
    for (let i = 0; i < 36; i++) {
      const a = (i / 36) * Math.PI * 2
      const o = ringPt(0, a), n = ringPt(4, a)
      ctx.beginPath(); ctx.moveTo(o.x, o.y); ctx.lineTo(n.x, n.y); ctx.stroke()
    }
    for (let l = 0; l < 5; l++) {
      const r = R * radii[l]
      ctx.beginPath(); ctx.ellipse(cx, ringY(l), r, r * SQUASH, 0, 0, Math.PI * 2)
      ctx.strokeStyle = l === 0 ? colors.line : colors.teal
      ctx.globalAlpha = l === 0 ? 1 : 0.35
      ctx.stroke(); ctx.globalAlpha = 1
    }
  }

  function drawParticles(dt) {
    for (let i = parts.length - 1; i >= 0; i--) {
      const p = parts[i]
      if (p.t < p.stop) {
        p.t = Math.min(p.stop, p.t + p.v * dt * 0.06 * (1 + p.t * 0.3))
      } else {
        p.fade = (p.fade ?? 1) - dt * (p.stop === 4 ? 0.006 : 0.0016)
        if (p.fade <= 0) {
          if (p.stop === 4) flash = Math.max(flash, p.flash ?? 1)
          parts.splice(i, 1)
          continue
        }
      }
      const q = position(p)
      ctx.globalAlpha = Math.max(0, p.fade ?? 1) * (p.alpha ?? 0.9)
      ctx.fillStyle = colors[p.color] || colors.teal
      ctx.beginPath(); ctx.arc(q.x, q.y, p.size * (compact ? 0.85 : 1), 0, Math.PI * 2); ctx.fill()
    }
    ctx.globalAlpha = 1
  }

  // The current connections as faint lines, so the way of a client stays
  // readable between two particles.
  function drawLinks() {
    for (const link of cfg.links ? cfg.links() : []) {
      const p = { path: link.path, a0: 0, jit: 0 }
      ctx.strokeStyle = colors[link.color] || colors.teal
      ctx.lineWidth = 1 + 3 * Math.max(0, Math.min(1, link.frac || 0))
      ctx.globalAlpha = 0.28
      ctx.beginPath()
      for (let l = 0; l <= 4; l++) {
        const q = pointOf(p, l)
        if (l) ctx.lineTo(q.x, q.y); else ctx.moveTo(q.x, q.y)
      }
      ctx.stroke()
    }
    ctx.globalAlpha = 1
  }

  // One ring: the heading and the lines of its list, and its markers.
  function drawRing(ring, l) {
    if (!ring.nodes.length) return
    const left = isLeft(l), pad = narrow ? 6 : 12
    const outer = left ? pad : W - pad, inner = left ? colW : W - colW
    const px = narrow ? 9.5 : compact ? 11 : 12
    ctx.textAlign = left ? 'left' : 'right'
    ctx.font = `500 ${narrow ? 8.5 : 9.5}px ${MONO}`
    ctx.fillStyle = colors.teal
    ctx.fillText(ring.name, outer, ring.top + 9)
    ring.nodes.forEach((node, i) => {
      const y = ring.top + headH() + i * rowH() + rowH() / 2
      const q = ringPt(l, node.a)
      const color = colors[node.color] || colors.teal
      const width = drawRow(node, { left, outer, y, px, max: colW - pad - 6 })
      ctx.strokeStyle = color; ctx.lineWidth = 0.8; ctx.globalAlpha = node.dim ? 0.18 : 0.4
      ctx.beginPath(); ctx.moveTo(outer + (left ? 1 : -1) * (width + 5), y); ctx.lineTo(inner, y); ctx.lineTo(q.x, q.y); ctx.stroke()
      ctx.globalAlpha = node.dim ? 0.5 : 1
      ctx.fillStyle = colors.card; ctx.lineWidth = 1.5
      ctx.beginPath(); ctx.arc(q.x, q.y, narrow ? 3 : 4, 0, Math.PI * 2); ctx.fill(); ctx.stroke()
      ctx.globalAlpha = 1
    })
  }

  // Name and value of a node; the name is shortened, never the value. The
  // name is on the outside, returns the width used.
  function drawRow(node, { left, outer, y, px, max }) {
    const dir = left ? 1 : -1
    const nameFont = `500 ${px}px ${SANS}`, valueFont = `500 ${px - 0.5}px ${MONO}`
    ctx.font = valueFont
    const vw = node.value ? ctx.measureText(node.value).width + 6 : 0
    ctx.font = nameFont
    const name = fitWidth(node.label, max - vw)
    const nw = ctx.measureText(name).width
    ctx.fillStyle = node.dim ? colors.fg3 : colors.fg
    ctx.fillText(name, outer, y + px * 0.35)
    if (vw) {
      ctx.font = valueFont
      ctx.fillStyle = node.dim ? colors.fg3 : colors[node.color] || colors.teal
      ctx.fillText(node.value, outer + dir * (nw + 6), y + px * 0.35)
    }
    return nw + vw
  }

  function fitWidth(text, max) {
    if (ctx.measureText(text).width <= max) return text
    let t = text
    while (t.length > 1 && ctx.measureText(t + '…').width > max) t = t.slice(0, -1)
    return t + '…'
  }

  function drawCenter(dt) {
    const c = cfg.center()
    const col = colors[c.color] || colors.teal
    const wy = ringY(4)
    const lr = logoR()
    const gr = gaugeR()
    flash = Math.max(0, flash - dt * 0.002)
    if (flash > 0) {
      ctx.beginPath(); ctx.arc(cx, wy, gr + 4 + flash * 10, 0, Math.PI * 2)
      ctx.fillStyle = col; ctx.globalAlpha = flash * 0.18; ctx.fill(); ctx.globalAlpha = 1
    }
    const a0 = Math.PI * 0.75, a1 = Math.PI * 2.25
    ctx.lineCap = 'round'; ctx.lineWidth = compact ? 4 : 5
    ctx.beginPath(); ctx.arc(cx, wy, gr, a0, a1); ctx.strokeStyle = colors.line; ctx.stroke()
    gauge += (Math.max(0, Math.min(1, c.frac || 0)) - gauge) * Math.min(1, dt * 0.006)
    ctx.beginPath(); ctx.arc(cx, wy, gr, a0, a0 + (a1 - a0) * gauge); ctx.strokeStyle = col; ctx.stroke()
    ctx.lineCap = 'butt'
    ctx.save(); ctx.beginPath(); ctx.arc(cx, wy, lr, 0, Math.PI * 2); ctx.clip()
    if (cfg.logo && cfg.logo.complete && cfg.logo.naturalWidth) ctx.drawImage(cfg.logo, cx - lr, wy - lr, lr * 2, lr * 2)
    else { ctx.fillStyle = colors.teal; ctx.fill() }
    ctx.restore()
    drawPlate(c, col, wy + gr + plateGap())
  }

  function drawPlate(c, col, py) {
    const vf = (compact ? '600 20px' : '600 28px') + ' "Fira Code", monospace'
    const uf = '500 10px "Fira Code", monospace'
    ctx.font = vf; const vw = ctx.measureText(c.value).width
    ctx.font = uf; const uw = ctx.measureText(c.unit || '').width
    const pw = Math.max(vw + uw + (compact ? 26 : 34), compact ? 120 : 160)
    const ph = plateH()
    ctx.beginPath()
    if (ctx.roundRect) ctx.roundRect(cx - pw / 2, py, pw, ph, 8); else ctx.rect(cx - pw / 2, py, pw, ph)
    ctx.fillStyle = colors.card; ctx.fill()
    ctx.strokeStyle = col; ctx.globalAlpha = 0.55; ctx.lineWidth = 1; ctx.stroke(); ctx.globalAlpha = 1
    const tx = cx - (vw + 6 + uw) / 2, ty = py + (compact ? 22 : 30)
    ctx.textAlign = 'left'
    ctx.font = vf; ctx.fillStyle = col; ctx.fillText(c.value, tx, ty)
    ctx.font = uf; ctx.fillStyle = colors.fg2; ctx.fillText(c.unit || '', tx + vw + 6, ty)
    ctx.textAlign = 'center'; ctx.font = '500 9.5px "Fira Code", monospace'; ctx.fillStyle = colors.fg3
    ctx.fillText(c.label || '', cx, py + ph - (compact ? 7 : 9))
  }

  function frame(ts) {
    if (stopped) return
    const dt = Math.min(50, ts - (last || ts))
    last = ts
    if (canvas.offsetParent !== null && W > 0) drawFrame(dt)
    raf = requestAnimationFrame(frame)
  }

  const themeObserver = new MutationObserver(() => { colors = readFunnelColors() })
  themeObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['class', 'data-theme', 'style'] })
  // The canvas also changes size without a window resize (sidebar, grid
  // breakpoints), so observe the element itself where supported.
  const onResize = () => resize()
  window.addEventListener('resize', onResize)
  const sizeObserver = typeof ResizeObserver !== 'undefined' && canvas ? new ResizeObserver(onResize) : null
  if (sizeObserver) sizeObserver.observe(canvas)
  resize()
  if (ctx) raf = requestAnimationFrame(frame)

  return {
    add,
    resize,
    reseed: seedDust,
    particleCount: () => parts.length,
    destroy() {
      stopped = true
      cancelAnimationFrame(raf)
      themeObserver.disconnect()
      window.removeEventListener('resize', onResize)
      if (sizeObserver) sizeObserver.disconnect()
    },
  }
}

let logoImage = null
/** The Privycs logo drawn in the funnel centre (loaded once). */
export function funnelLogo() {
  if (!logoImage && typeof Image !== 'undefined') {
    logoImage = new Image()
    logoImage.src = '/privycs.png'
  }
  return logoImage
}

/** Pick one item with probability proportional to weight(item). */
export function weightedPick(items, weight) {
  const total = items.reduce((s, x) => s + weight(x), 0)
  let r = Math.random() * total
  for (const x of items) {
    r -= weight(x)
    if (r <= 0) return x
  }
  return items[items.length - 1]
}

/** Format Mbit/s with sensible precision. */
export function formatMbps(v) {
  const n = Number(v) || 0
  return n.toLocaleString('en-US', { maximumFractionDigits: n < 1 ? 3 : n < 10 ? 2 : 1 })
}

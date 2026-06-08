<template>
  <div class="pcx-auth" :class="{ dark: isDark }">
    <!-- HUD corner frame -->
    <div class="hud"><i class="a"></i><i class="b"></i><i class="c"></i><i class="d"></i></div>

    <!-- Theme toggle -->
    <button class="theme-tgl" @click="toggleTheme" :aria-label="isDark ? 'Switch to light mode' : 'Switch to dark mode'">
      <SunIcon v-if="isDark" />
      <MoonIcon v-else />
    </button>

    <div class="wrap">
      <!-- LEFT - brand panel with animated network mesh -->
      <div class="brand-pane">
        <canvas ref="meshCanvas" class="mesh"></canvas>
        <div class="bg-dots"></div>
        <div class="brand-inner">
          <div class="brand-top">
            <img src="/privycs.png" alt="Privycs" />
            <b>Privycs</b>
          </div>

          <div class="brand-mid">
            <div class="kick"><span class="br">[</span> SECURE ACCESS <span class="br">]</span></div>
            <h2>Manage every tunnel from one <span class="em">console</span>.</h2>
            <div class="chips">
              <span class="chip"><span class="dot"></span>WireGuard</span>
              <span class="chip"><span class="dot"></span>OpenVPN</span>
              <span class="chip"><span class="dot"></span>IPSec</span>
              <span class="chip"><span class="dot"></span>AmneziaWG</span>
            </div>
          </div>

          <div>
            <div class="brand-tag">Secure<span class="d">.</span> Private<span class="d">.</span> Simple<span class="d">.</span></div>
            <div class="brand-foot">
              <span>© {{ currentYear }} Privycs</span>
              <span>self-hosted</span>
            </div>
          </div>
        </div>
      </div>

      <!-- RIGHT - form pane (auth views render here) -->
      <div class="form-pane">
        <slot />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { SunIcon, MoonIcon } from '@heroicons/vue/24/outline'
import { useTheme } from '@/composables/useTheme'

const { isDark, toggleTheme } = useTheme()
const currentYear = computed(() => new Date().getFullYear())

// Animated teal network mesh behind the brand panel (same spirit as the
// marketing hero). Lightweight: drifting nodes + proximity links, rAF loop,
// reduced-motion aware, cleaned up on unmount.
const meshCanvas = ref<HTMLCanvasElement | null>(null)
let raf = 0
onMounted(() => {
  const cv = meshCanvas.value
  if (!cv) return
  const ctx = cv.getContext('2d')
  if (!ctx) return
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  const dpr = Math.min(window.devicePixelRatio || 1, 2)
  const TEAL = '0,205,171'
  let W = 0, H = 0
  let nodes: { x: number; y: number; vx: number; vy: number }[] = []

  const init = () => {
    const r = cv.getBoundingClientRect()
    W = cv.width = Math.max(1, Math.round(r.width * dpr))
    H = cv.height = Math.max(1, Math.round(r.height * dpr))
    const count = Math.max(16, Math.min(46, Math.round((r.width * r.height) / 16000)))
    nodes = Array.from({ length: count }, () => ({
      x: Math.random() * W,
      y: Math.random() * H,
      vx: (Math.random() - 0.5) * 0.18 * dpr,
      vy: (Math.random() - 0.5) * 0.18 * dpr,
    }))
  }

  const draw = () => {
    ctx.clearRect(0, 0, W, H)
    const max = 150 * dpr
    for (const n of nodes) {
      if (!reduce) {
        n.x += n.vx; n.y += n.vy
        if (n.x < 0 || n.x > W) n.vx *= -1
        if (n.y < 0 || n.y > H) n.vy *= -1
      }
    }
    for (let i = 0; i < nodes.length; i++) {
      for (let j = i + 1; j < nodes.length; j++) {
        const a = nodes[i], b = nodes[j]
        const dx = a.x - b.x, dy = a.y - b.y
        const d = Math.hypot(dx, dy)
        if (d < max) {
          ctx.strokeStyle = `rgba(${TEAL},${0.16 * (1 - d / max)})`
          ctx.lineWidth = dpr
          ctx.beginPath(); ctx.moveTo(a.x, a.y); ctx.lineTo(b.x, b.y); ctx.stroke()
        }
      }
    }
    for (const n of nodes) {
      ctx.fillStyle = `rgba(${TEAL},0.5)`
      ctx.beginPath(); ctx.arc(n.x, n.y, 1.6 * dpr, 0, Math.PI * 2); ctx.fill()
    }
    if (!reduce) raf = requestAnimationFrame(draw)
  }

  const onResize = () => { init(); if (reduce) draw() }
  init(); draw()
  window.addEventListener('resize', onResize)
  onUnmounted(() => {
    if (raf) cancelAnimationFrame(raf)
    window.removeEventListener('resize', onResize)
  })
})
</script>

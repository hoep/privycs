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
      <div ref="brandPane" class="brand-pane">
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

            <!-- Protocol marquee (logos) -->
            <div class="marquee">
              <div class="marquee-track">
                <template v-for="n in 2" :key="n">
                  <span class="mq-item"><ProtocolLogo protocol="wireguard" /> WireGuard <small>kernel</small></span>
                  <span class="mq-item"><ProtocolLogo protocol="amneziawg" /> AmneziaWG <small>dpi-bypass</small></span>
                  <span class="mq-item"><ProtocolLogo protocol="openvpn" /> OpenVPN <small>tls</small></span>
                  <span class="mq-item"><ProtocolLogo protocol="ipsec" /> IPSec <small>ikev2</small></span>
                </template>
              </div>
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
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'

const { isDark, toggleTheme } = useTheme()
const currentYear = computed(() => new Date().getFullYear())

// Animated teal network mesh behind the brand panel. Sizes itself via a
// ResizeObserver (robust against the panel laying out after mount), redraws
// each frame, respects reduced-motion, and is cleaned up on unmount.
const meshCanvas = ref<HTMLCanvasElement | null>(null)
const brandPane = ref<HTMLElement | null>(null)
let raf = 0
let ro: ResizeObserver | null = null
onMounted(() => {
  const cv = meshCanvas.value
  const pane = brandPane.value
  if (!cv || !pane) return
  const ctx = cv.getContext('2d')
  if (!ctx) return
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  const dpr = Math.min(window.devicePixelRatio || 1, 2)
  const TEAL = '0,205,171'
  let W = 0, H = 0
  let nodes: { x: number; y: number; vx: number; vy: number }[] = []

  const build = () => {
    const w = pane.clientWidth, h = pane.clientHeight
    if (w < 2 || h < 2) return false
    W = cv.width = Math.round(w * dpr)
    H = cv.height = Math.round(h * dpr)
    const count = Math.max(22, Math.min(54, Math.round((w * h) / 13000)))
    nodes = Array.from({ length: count }, () => ({
      x: Math.random() * W,
      y: Math.random() * H,
      vx: (Math.random() - 0.5) * 0.22 * dpr,
      vy: (Math.random() - 0.5) * 0.22 * dpr,
    }))
    return true
  }

  const draw = () => {
    ctx.clearRect(0, 0, W, H)
    const max = 165 * dpr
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
          ctx.strokeStyle = `rgba(${TEAL},${0.32 * (1 - d / max)})`
          ctx.lineWidth = dpr
          ctx.beginPath(); ctx.moveTo(a.x, a.y); ctx.lineTo(b.x, b.y); ctx.stroke()
        }
      }
    }
    for (const n of nodes) {
      ctx.fillStyle = `rgba(${TEAL},0.9)`
      ctx.shadowColor = `rgba(${TEAL},0.8)`
      ctx.shadowBlur = 6 * dpr
      ctx.beginPath(); ctx.arc(n.x, n.y, 1.8 * dpr, 0, Math.PI * 2); ctx.fill()
      ctx.shadowBlur = 0
    }
    if (!reduce) raf = requestAnimationFrame(draw)
  }

  ro = new ResizeObserver(() => {
    if (build()) { if (reduce) draw() }
  })
  ro.observe(pane)
  if (build()) draw()

  onUnmounted(() => {
    if (raf) cancelAnimationFrame(raf)
    if (ro) ro.disconnect()
  })
})
</script>

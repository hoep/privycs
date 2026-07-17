<template>
  <!-- Raw-HTML mode: the operator owns a full document; show it sandboxed so it
       cannot touch the app, and let its own links navigate. -->
  <iframe
    v-if="cfg.mode === 'html' && cfg.enabled && cfg.custom_html"
    class="nf-html"
    title="404"
    sandbox="allow-popups allow-top-navigation-by-user-activation"
    :srcdoc="cfg.custom_html"
  />

  <!-- Fields mode (and the default): the Vue twin of the Go template. -->
  <div v-else class="nf" :class="{ 'nf-no-anim': !cfg.animation }" :style="accentStyle">
    <div class="nf-stars" aria-hidden="true">
      <i v-for="s in stars" :key="s.id" :style="s.style" />
    </div>

    <main class="nf-wrap">
      <p class="nf-kicker">{{ cfg.kicker }}</p>

      <img v-if="cfg.image_data_uri" class="nf-img" :src="cfg.image_data_uri" alt="" />
      <svg v-else class="nf-scene" viewBox="0 0 560 200" aria-hidden="true" focusable="false">
        <path class="nf-void" d="M300 118 H560 V200 H300 Z" opacity=".5" />
        <path class="nf-cable-dim" d="M0 96 H286" />
        <path class="nf-cable" d="M0 96 H286" />
        <g class="nf-frayed">
          <path d="M286 96 q14 -5 24 -14" />
          <path d="M286 96 q16 1 28 6" />
          <path d="M286 96 q12 9 16 21" />
        </g>
        <circle cx="286" cy="96" r="3.5" class="nf-tip" />
        <rect class="nf-pkt" x="0" y="90" width="11" height="11" rx="2.5" />
        <rect class="nf-pkt" x="0" y="90" width="11" height="11" rx="2.5" />
        <rect class="nf-pkt" x="0" y="90" width="11" height="11" rx="2.5" />
        <g class="nf-book" transform="translate(392 88)">
          <rect class="nf-book-cover" x="-30" y="-22" width="60" height="44" rx="4" />
          <path class="nf-book-edge" d="M-30 -22 h27 a3 3 0 0 1 3 3 v38 a3 3 0 0 0 -3 -3 h-27 z" />
          <path class="nf-book-edge" d="M30 -22 h-27 a3 3 0 0 0 -3 3 v38 a3 3 0 0 1 3 -3 h27 z" />
          <path class="nf-book-line" d="M-24 -12 h16 M-24 -4 h16 M-24 4 h11" />
          <path class="nf-book-line" d="M8 -12 h16 M8 -4 h16 M8 4 h11" />
        </g>
      </svg>

      <h1 class="nf-code">{{ cfg.code }}</h1>
      <h2 class="nf-title">{{ cfg.title }}</h2>
      <p v-if="cfg.line1" class="nf-text">{{ cfg.line1 }}</p>
      <p v-if="cfg.line2" class="nf-text">{{ cfg.line2 }}</p>

      <div class="nf-actions">
        <component :is="isInternal(cfg.button_target) ? 'router-link' : 'a'"
          class="nf-btn nf-btn-primary"
          v-bind="linkProps(cfg.button_target)">{{ cfg.button_label }}</component>
        <component v-if="cfg.secondary_label"
          :is="isInternal(cfg.secondary_target) ? 'router-link' : 'a'"
          class="nf-btn"
          v-bind="linkProps(cfg.secondary_target)">{{ cfg.secondary_label }}</component>
      </div>

      <p v-if="cfg.hint" class="nf-hint">{{ cfg.hint }}</p>
    </main>
  </div>
</template>

<script setup lang="ts">
import { reactive, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api'

// Defaults mirror the gateway's defaultErrorPageConfig so the SPA shows the same
// page even if the config fetch fails or the feature is disabled.
const cfg = reactive({
  mode: 'fields',
  enabled: false,
  code: '404',
  kicker: 'Error 404 · Route Not Found',
  title: 'Congratulations! You found the end of the Internet.',
  line1: 'There is nothing more to explore. Every packet that came this way has already fallen off the edge.',
  line2: 'We suggest you read a book now.',
  button_label: 'Back to Dashboard',
  button_target: '/dashboard',
  secondary_label: '',
  secondary_target: '',
  hint: '// the cable ends here. it is not you, it is the route.',
  accent: '#00cdab',
  animation: true,
  image_data_uri: '',
  custom_html: '',
})

const accentStyle = computed(() =>
  /^#[0-9a-fA-F]{6}$/.test(cfg.accent) ? { '--teal': cfg.accent } : {})

const isInternal = (t: string) => typeof t === 'string' && t.startsWith('/')
const linkProps = (t: string) =>
  isInternal(t) ? { to: t } : { href: t }

// Fixed positions: a starfield that reshuffles on every render reads as a glitch.
const stars = [
  { top: '12%', left: '14%', delay: '0s' },
  { top: '22%', left: '82%', delay: '.6s' },
  { top: '68%', left: '8%', delay: '1.2s' },
  { top: '78%', left: '74%', delay: '1.8s' },
  { top: '38%', left: '92%', delay: '2.4s' },
  { top: '86%', left: '36%', delay: '3s' },
  { top: '8%', left: '56%', delay: '1.5s' },
  { top: '56%', left: '26%', delay: '2.1s' },
].map((s, id) => ({
  id,
  style: { top: s.top, left: s.left, animationDelay: s.delay },
}))

onMounted(async () => {
  try {
    const data = await apiRequest('/api/v1/branding/error-page')
    // Only override the built-in defaults when the operator has enabled a custom
    // page; a disabled config keeps the familiar page.
    if (data && data.enabled) Object.assign(cfg, data)
  } catch {
    /* keep the built-in defaults */
  }
})
</script>

<style scoped>
/* Tokens (--teal, --fg, --card, --line, --mono) come from console-kit.css, which
   is imported globally and already flips with the app's .dark class -- so this
   view needs no theme logic of its own.

   The standalone twin of this page lives at cmd/gateway/assets/error_404.html
   (served by nginx via error_page, and embedded by the gateway for Web Access
   backends). It cannot share this CSS: it must render with zero external
   requests on origins that have no app assets. Keep the two visually in step. */

.nf {
  position: relative;
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 32px 20px;
  background:
    radial-gradient(120% 90% at 78% 12%, rgba(0, 205, 171, .13), transparent 55%),
    radial-gradient(90% 80% at 8% 96%, rgba(15, 118, 110, .12), transparent 60%);
}

/* The starfield and the void only exist in dark. `.dark` sits on <html>, outside
   this component -- which scoped CSS handles fine: only the LAST selector gets the
   scope attribute, ancestors are matched as-is. */
.nf-stars { position: absolute; inset: 0; pointer-events: none; opacity: 0; }
.dark .nf-stars { opacity: 1; }
.nf-stars i {
  position: absolute; width: 2px; height: 2px; border-radius: 50%;
  background: var(--teal); opacity: .35;
  animation: nf-twinkle 4s ease-in-out infinite;
}
@keyframes nf-twinkle {
  0%, 100% { opacity: .12; transform: scale(.7); }
  50% { opacity: .55; transform: scale(1); }
}

.nf-wrap { position: relative; width: 100%; max-width: 660px; text-align: center; }

.nf-kicker {
  font-family: var(--mono);
  font-size: 11px; letter-spacing: .22em; text-transform: uppercase;
  color: var(--teal); margin: 0 0 14px;
}

.nf-html { width: 100%; height: 100vh; border: 0; display: block; }
.nf-img { max-width: min(320px, 80%); max-height: 220px; margin: 0 auto 10px; display: block; border-radius: 14px; }
.nf-scene { width: 100%; max-width: 560px; margin: 0 auto 6px; display: block; overflow: visible; }
.nf-cable { stroke: var(--teal); stroke-width: 2.5; fill: none; opacity: .85; }
.nf-cable-dim { stroke: var(--line); stroke-width: 2.5; fill: none; }
.nf-tip { fill: var(--teal); opacity: .9; }
.nf-void { fill: rgba(12, 38, 36, .06); }
.dark .nf-void { fill: rgba(0, 0, 0, .35); }

.nf-frayed {
  stroke: var(--teal); stroke-width: 1.6; fill: none; opacity: .6;
  animation: nf-fray 3.4s ease-in-out infinite;
}
@keyframes nf-fray {
  0%, 100% { transform: translateY(0) rotate(0); }
  50% { transform: translateY(-1.5px) rotate(-1.2deg); }
}

.nf-pkt { fill: var(--teal); animation: nf-ride 3.6s cubic-bezier(.4, 0, .75, .35) infinite; }
.nf-pkt:nth-of-type(2) { animation-delay: 1.2s; }
.nf-pkt:nth-of-type(3) { animation-delay: 2.4s; }
@keyframes nf-ride {
  0%   { transform: translate(0, 0) scale(1); opacity: 0; }
  12%  { opacity: 1; }
  58%  { transform: translate(196px, 0) scale(1); opacity: 1; }
  72%  { transform: translate(232px, 10px) scale(.9); opacity: .85; }
  100% { transform: translate(286px, 86px) scale(.2); opacity: 0; }
}

.nf-book { animation: nf-float 5s ease-in-out infinite; transform-origin: center; }
@keyframes nf-float {
  0%, 100% { transform: translateY(0) rotate(-4deg); }
  50% { transform: translateY(-7px) rotate(3deg); }
}
.nf-book-cover { fill: var(--teal); opacity: .16; }
.nf-book-edge { stroke: var(--teal); stroke-width: 2; fill: none; }
.nf-book-line { stroke: var(--teal); stroke-width: 1.5; fill: none; }

.nf-code {
  font-family: var(--mono);
  font-size: clamp(64px, 17vw, 116px); line-height: 1; font-weight: 700;
  letter-spacing: -.04em; margin: 4px 0 10px;
  color: var(--teal); text-shadow: 0 0 42px rgba(0, 205, 171, .34);
}
.nf-title {
  font-size: clamp(19px, 4.2vw, 25px); font-weight: 650;
  letter-spacing: -.01em; margin: 0 0 12px; color: var(--fg);
}
.nf-text { font-size: 15px; line-height: 1.65; color: var(--fg-2); margin: 0 auto 8px; max-width: 44ch; }
.nf-hint { font-family: var(--mono); font-size: 12.5px; color: var(--fg-3); margin-top: 22px; }

.nf-actions { display: flex; gap: 12px; justify-content: center; flex-wrap: wrap; margin-top: 26px; }
.nf-btn {
  display: inline-flex; align-items: center; gap: 8px;
  font-size: 14px; font-weight: 600; padding: 11px 20px; border-radius: 11px;
  border: 1px solid var(--line); background: var(--card); color: var(--fg);
  text-decoration: none; cursor: pointer; transition: .22s;
}
.nf-btn:hover {
  border-color: rgba(0, 205, 171, .45); transform: translateY(-2px);
  box-shadow: 0 14px 28px -18px rgba(0, 205, 171, .55);
}
.nf-btn-primary { background: var(--teal); border-color: var(--teal); color: #04120f; }
.nf-btn-primary:hover { background: var(--teal-2); border-color: var(--teal-2); }

.nf-no-anim .nf-stars i,
.nf-no-anim .nf-frayed,
.nf-no-anim .nf-pkt,
.nf-no-anim .nf-book { animation: none; }

@media (prefers-reduced-motion: reduce) {
  .nf-stars i, .nf-frayed, .nf-pkt, .nf-book { animation: none; }
  .nf-btn { transition: none; }
  .nf-pkt { opacity: .9; }
}
</style>

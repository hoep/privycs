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
      <svg v-else class="nf-scene" viewBox="0 0 440 300" aria-hidden="true" focusable="false">
        <circle class="nf-sun-glow" cx="220" cy="150" r="30" />
        <circle class="nf-ring" cx="220" cy="150" r="52" />
        <circle class="nf-ring" cx="220" cy="150" r="90" />
        <circle class="nf-ring" cx="220" cy="150" r="130" />
        <circle class="nf-sun" cx="220" cy="150" r="14" />

        <g class="nf-orbit nf-orbit-1"><circle class="nf-planet" cx="272" cy="150" r="6" /></g>
        <g class="nf-orbit nf-orbit-2"><circle class="nf-planet nf-planet-2" cx="220" cy="60" r="9" /></g>
        <g class="nf-orbit nf-orbit-3"><circle class="nf-moon" cx="176" cy="272" r="5" /></g>

        <g class="nf-comet">
          <line class="nf-comet-tail" x1="236" y1="150" x2="255" y2="150" />
          <circle class="nf-comet-dot" cx="258" cy="150" r="3.5" />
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
import { tr } from '@/i18n'
import { reactive, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api'

// Defaults mirror the gateway's defaultErrorPageConfig so the SPA shows the same
// page even if the config fetch fails or the feature is disabled.
const cfg = reactive({
  mode: 'fields',
  enabled: false,
  code: '404',
  kicker: tr('Error 404 · Route Not Found'),
  title: tr('Congratulations! You found the end of the Internet.'),
  line1: tr('There is nothing more to explore. Every packet that came this way has already fallen off the edge.'),
  line2: tr('We suggest you read a book now.'),
  button_label: tr('Back to Dashboard'),
  button_target: '/dashboard',
  secondary_label: '',
  secondary_target: '',
  hint: tr('// the last route drifted past the edge. nothing else out here.'),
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
.nf-scene { width: 100%; max-width: 440px; margin: 0 auto 8px; display: block; overflow: visible; }

.nf-ring { fill: none; stroke: var(--teal); stroke-opacity: .15; stroke-width: 1; }
.nf-sun-glow { fill: var(--teal); transform-box: view-box; transform-origin: 220px 150px; animation: nf-sunglow 3.6s ease-in-out infinite; }
.nf-sun { fill: var(--teal); transform-box: view-box; transform-origin: 220px 150px; animation: nf-sunpulse 3.6s ease-in-out infinite; }

.nf-orbit { transform-box: view-box; transform-origin: 220px 150px; }
.nf-orbit-1 { animation: nf-spin 16s linear infinite; }
.nf-orbit-2 { animation: nf-spin 27s linear infinite reverse; }
.nf-orbit-3 { animation: nf-spin 41s linear infinite; }
.nf-planet { fill: var(--teal); }
.nf-planet-2 { fill: var(--teal-2); }
.nf-moon { fill: var(--fg-3); }

.nf-comet { transform-box: view-box; transform-origin: 220px 150px; animation: nf-comet 7s ease-in infinite; }
.nf-comet-dot { fill: var(--teal); }
.nf-comet-tail { stroke: var(--teal); stroke-width: 2.5; stroke-linecap: round; opacity: .45; }

@keyframes nf-spin { to { transform: rotate(360deg); } }
@keyframes nf-sunpulse { 0%, 100% { transform: scale(1); } 50% { transform: scale(1.09); } }
@keyframes nf-sunglow { 0%, 100% { opacity: .13; transform: scale(1); } 50% { opacity: .3; transform: scale(1.4); } }
@keyframes nf-comet {
  0%   { opacity: 0; transform: translate(0, 0) scale(.4); }
  14%  { opacity: 1; }
  68%  { opacity: 1; }
  100% { opacity: 0; transform: translate(168px, -126px) scale(.55); }
}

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
.nf-no-anim .nf-sun,
.nf-no-anim .nf-sun-glow,
.nf-no-anim .nf-orbit,
.nf-no-anim .nf-comet { animation: none; }

@media (prefers-reduced-motion: reduce) {
  .nf-stars i, .nf-sun, .nf-sun-glow, .nf-orbit, .nf-comet { animation: none; }
  .nf-btn { transition: none; }
}
</style>

<template>
<div class="pcx" :class="{ light }">
<div class="bg-dots"></div><div class="bg-bloom bloom-1"></div><div class="bg-bloom bloom-2"></div>
<div class="hud"><i class="a"></i><i class="b"></i><i class="c"></i><i class="d"></i></div>

<div class="strip"><div class="wrap">
  <span class="live"><span class="dot"></span> privycs · engineering blog</span>
  <span class="right mono"><span><b id="postCount">0</b> articles</span><span>updated weekly</span><span>secure.private.simple</span></span>
</div></div>

<nav><div class="wrap">
  <a class="brand" href="/"><img src="/privycs.png" alt="Privycs"><b>Privycs</b><span class="tag">BLOG</span></a>
  <div class="nav-links">
    <a href="/">Server</a>
    <a href="/app">App</a>
    <a class="active" href="/blog">Blog</a>
    <a href="/docs/overview">Docs</a>
  </div>
  <div class="nav-cta">
    <button class="theme-tgl" aria-label="Toggle light/dark" @click="toggleTheme" v-html="light ? SUN : MOON"></button>
    <a class="btn btn-ghost" href="https://github.com/hoep/privycs" target="_blank" rel="noopener"><svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 .5C5.7.5.5 5.7.5 12c0 5.1 3.3 9.4 7.9 10.9.6.1.8-.25.8-.56v-2c-3.2.7-3.9-1.5-3.9-1.5-.5-1.3-1.3-1.7-1.3-1.7-1-.7.1-.7.1-.7 1.2.1 1.8 1.2 1.8 1.2 1 1.8 2.7 1.3 3.4 1 .1-.8.4-1.3.7-1.6-2.6-.3-5.2-1.3-5.2-5.7 0-1.3.4-2.3 1.2-3.1-.1-.3-.5-1.5.1-3 0 0 1-.3 3.2 1.2a11 11 0 015.8 0c2.2-1.5 3.2-1.2 3.2-1.2.6 1.5.2 2.7.1 3 .8.8 1.2 1.8 1.2 3.1 0 4.4-2.7 5.4-5.2 5.7.4.3.8 1 .8 2.1v3.2c0 .3.2.7.8.5A11.5 11.5 0 0023.5 12C23.5 5.7 18.3.5 12 .5z"/></svg>GitHub</a>
  </div>
</div></nav>

<header class="phead"><div class="wrap reveal">
  <span class="kicker"><span class="br">[</span> <span class="num">//</span> INSIGHTS <span class="br">]</span></span>
  <h1>Field notes from building a <span class="em">self-hosted VPN</span> platform.</h1>
  <p>Deep dives on multi-protocol routing, threat detection, clients and the engineering behind Privycs Server. No fluff, no marketing — just how it actually works.</p>
</div></header>

<div class="filterbar"><div class="wrap" id="filters"></div></div>

<section class="feed"><div class="wrap">
  <div class="grid" id="grid"></div>
</div></section>

<footer><div class="wrap">
  <div class="foot-grid">
    <div class="foot-brand"><img src="/privycs.png" alt=""><span>Privycs — <span class="foot-tag">Secure. Private. Simple.</span></span></div>
    <div class="foot-links">
      <a href="/">Privycs Server</a>
      <a href="/app">VPN Client</a>
      <a href="/docs/overview">Documentation</a>
      <a href="https://github.com/hoep/privycs" target="_blank" rel="noopener">GitHub</a>
    </div>
  </div>
  <div class="foot-bottom"><span>© 2026 Privycs Maintainer — open source</span><span>built to be owned, not rented</span></div>
</div></footer>
</div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { blogPosts } from '../docs-blog.js'
const light = ref(false)
const SUN = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><circle cx='12' cy='12' r='4'/><path d='M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.3 11.3l1.4 1.4M2 12h2m16 0h2M6.3 17.7l-1.4 1.4M19.1 4.9l-1.4 1.4'/></svg>"
const MOON = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><path d='M21 12.8A9 9 0 1111.2 3 7 7 0 0021 12.8z'/></svg>"
const THEME_KEY = 'privycs-theme-srv'
function toggleTheme(){ light.value = !light.value; try { localStorage.setItem(THEME_KEY, light.value ? 'light':'dark') } catch(e){} }
function fmtDate(d){ try { return new Date(d).toLocaleDateString('en-US',{month:'short',day:'numeric',year:'numeric'}) } catch(e){ return d } }

onMounted(() => {
  try { if (localStorage.getItem(THEME_KEY) === 'light') light.value = true } catch(e){}

  const grid = document.getElementById('grid')
  const filters = document.getElementById('filters')
  const countEl = document.getElementById('postCount')
  if (!grid) return

  const posts = Array.isArray(blogPosts) ? blogPosts.slice() : []
  if (countEl) countEl.textContent = String(posts.length)

  const cats = {}
  posts.forEach(p => { if (p.category) cats[p.category] = (cats[p.category] || 0) + 1 })
  const catList = ['All', ...Object.keys(cats).sort()]
  let active = 'All'

  function renderCards(){
    grid.innerHTML = ''
    const shown = posts.filter(p => active === 'All' || p.category === active)
    if (!shown.length){
      const e = document.createElement('div'); e.className = 'empty'
      e.textContent = 'No articles in this category yet.'; grid.appendChild(e); return
    }
    shown.forEach(p => {
      const a = document.createElement('a')
      a.className = 'card reveal in'; a.href = '/blog/' + p.slug
      const meta = document.createElement('div'); meta.className = 'meta'
      const cat = document.createElement('span'); cat.className = 'cat'; cat.textContent = p.category || ''; meta.appendChild(cat)
      if (p.readTime){ const rt = document.createElement('span'); rt.textContent = p.readTime; meta.appendChild(rt) }
      const dt = document.createElement('span'); dt.className = 'date'; dt.textContent = fmtDate(p.date); meta.appendChild(dt)
      a.appendChild(meta)
      const h = document.createElement('h3'); h.textContent = p.title || ''; a.appendChild(h)
      const ex = document.createElement('p'); ex.textContent = p.excerpt || ''; a.appendChild(ex)
      const more = document.createElement('span'); more.className = 'more'; more.textContent = 'Read article →'; a.appendChild(more)
      grid.appendChild(a)
    })
  }

  function renderFilters(){
    if (!filters) return
    filters.innerHTML = ''
    catList.forEach(c => {
      const b = document.createElement('button')
      b.className = 'chip' + (c === active ? ' on' : ''); b.type = 'button'; b.textContent = c
      if (c !== 'All' && cats[c]){ const ct = document.createElement('span'); ct.className = 'ct'; ct.textContent = cats[c]; b.appendChild(ct) }
      b.addEventListener('click', () => { active = c; renderFilters(); renderCards() })
      filters.appendChild(b)
    })
  }

  renderFilters(); renderCards()
});
</script>

<style>
.pcx{min-height:100vh}
.pcx{
  --teal:#00CDAB; --teal-2:#16E0BE; --teal-deep:#0F766E;
  --ink:#070B0E; --ink-2:#0A1014; --surface:#0E161C; --surface-2:#121C24; --surface-3:#17242E;
  --line:rgba(255,255,255,.08); --line-2:rgba(255,255,255,.14); --line-teal:rgba(0,205,171,.28);
  --fg:#EAF1F3; --fg-2:#9DB2BD; --fg-3:#5C7280; --fg-4:#3C4E58;
  --mono:'Fira Code','SF Mono',ui-monospace,monospace; --sans:'Inter','Helvetica Neue',system-ui,sans-serif;
  --maxw:1240px;
}.pcx *{box-sizing:border-box}.pcx{scroll-behavior:smooth}.pcx{margin:0;background:var(--ink);color:var(--fg);font-family:var(--sans);-webkit-font-smoothing:antialiased;overflow-x:hidden}.pcx a{color:inherit;text-decoration:none}.pcx ::selection{background:rgba(0,205,171,.3);color:#fff}.pcx .bg-dots{position:fixed;inset:0;z-index:0;pointer-events:none;background-image:radial-gradient(rgba(255,255,255,.05) 1px,transparent 1px);background-size:42px 42px;-webkit-mask:radial-gradient(ellipse 100% 60% at 50% 0%,#000 35%,transparent 78%);mask:radial-gradient(ellipse 100% 60% at 50% 0%,#000 35%,transparent 78%)}.pcx .bg-bloom{position:fixed;z-index:0;pointer-events:none;filter:blur(90px);opacity:.5}.pcx .bloom-1{top:-220px;right:-120px;width:600px;height:600px;border-radius:50%;background:radial-gradient(circle,rgba(0,205,171,.30),transparent 64%)}.pcx .bloom-2{top:680px;left:-240px;width:640px;height:640px;border-radius:50%;background:radial-gradient(circle,rgba(15,118,110,.28),transparent 66%)}.pcx .hud{position:fixed;inset:0;z-index:30;pointer-events:none}.pcx .hud i{position:absolute;width:22px;height:22px;border:1.5px solid var(--line-teal)}.pcx .hud .a{top:16px;left:16px;border-right:0;border-bottom:0}.pcx .hud .b{top:16px;right:16px;border-left:0;border-bottom:0}.pcx .hud .c{bottom:16px;left:16px;border-right:0;border-top:0}.pcx .hud .d{bottom:16px;right:16px;border-left:0;border-top:0}.pcx .wrap{max-width:var(--maxw);margin:0 auto;padding:0 32px;position:relative;z-index:2}.pcx .mono{font-family:var(--mono)}.pcx .teal{color:var(--teal)}.pcx .kicker{font-family:var(--mono);font-size:12px;letter-spacing:.18em;text-transform:uppercase;color:var(--teal);display:inline-flex;align-items:center;gap:9px}.pcx .kicker .br{color:var(--fg-4)}.pcx .kicker .num{color:var(--teal-2)}.pcx .kicker .sl{color:var(--fg-4)}.pcx .strip{position:relative;z-index:5;border-bottom:1px solid var(--line);background:rgba(7,11,14,.6);backdrop-filter:blur(8px)}.pcx .strip .wrap{display:flex;justify-content:space-between;align-items:center;height:38px;font-family:var(--mono);font-size:11.5px;color:var(--fg-3)}.pcx .strip .live{display:inline-flex;align-items:center;gap:8px;color:var(--fg-2)}.pcx .dot{width:7px;height:7px;border-radius:50%;background:var(--teal);box-shadow:0 0 0 0 rgba(0,205,171,.6);animation:pulse 2.4s infinite}@keyframes pulse{0%{box-shadow:0 0 0 0 rgba(0,205,171,.5)}70%{box-shadow:0 0 0 7px rgba(0,205,171,0)}100%{box-shadow:0 0 0 0 rgba(0,205,171,0)}}.pcx .strip .right span{margin-left:18px}.pcx .strip .right b{color:var(--fg-2);font-weight:500}.pcx nav{position:sticky;top:0;z-index:40;border-bottom:1px solid var(--line);background:rgba(7,11,14,.72);backdrop-filter:blur(14px)}.pcx nav .wrap{display:flex;align-items:center;justify-content:space-between;height:72px}.pcx .brand{display:flex;align-items:center;gap:12px}.pcx .brand img{width:36px;height:36px;border-radius:9px;box-shadow:0 0 0 1px var(--line-teal),0 6px 18px -6px rgba(0,205,171,.5)}.pcx .brand b{font-size:19px;font-weight:700}.pcx .brand .tag{font-family:var(--mono);font-size:10px;letter-spacing:.2em;color:var(--fg-3);border:1px solid var(--line);padding:2px 7px;border-radius:5px}.pcx .nav-links{display:flex;align-items:center;gap:4px}.pcx .nav-links a{font-size:14px;color:var(--fg-2);padding:9px 14px;border-radius:9px;transition:.2s}.pcx .nav-links a:hover{color:var(--fg);background:rgba(255,255,255,.04)}.pcx .nav-links a.active{color:var(--teal);background:rgba(0,205,171,.1)}.pcx .nav-cta{display:flex;align-items:center;gap:12px}.pcx .btn{display:inline-flex;align-items:center;gap:9px;font-weight:600;font-size:14px;border:0;cursor:pointer;border-radius:11px;transition:.2s}.pcx .btn svg{width:16px;height:16px}.pcx .btn-primary{background:var(--teal);color:#04231d;padding:11px 20px;box-shadow:0 10px 24px -10px rgba(0,205,171,.7)}.pcx .btn-primary:hover{background:var(--teal-2);transform:translateY(-1px)}.pcx .btn-ghost{background:transparent;color:var(--fg);border:1px solid var(--line-2);padding:10px 19px}.pcx .btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}.pcx .theme-tgl{display:inline-flex;align-items:center;justify-content:center;width:38px;height:38px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-2);cursor:pointer;transition:.2s;flex:none}.pcx .theme-tgl:hover{border-color:var(--line-teal);color:var(--teal)}.pcx .theme-tgl svg{width:18px;height:18px}.pcx .phead{position:relative;z-index:2;padding:72px 0 26px}.pcx .phead h1{font-size:clamp(34px,4.6vw,56px);line-height:1.04;letter-spacing:-.025em;font-weight:700;margin:22px 0 0;color:var(--fg)}.pcx .phead h1 .em{color:var(--teal)}.pcx .phead p{font-size:18px;line-height:1.6;color:var(--fg-2);margin:20px 0 0;max-width:46em}.pcx .filterbar{position:sticky;top:72px;z-index:20;background:rgba(7,11,14,.7);backdrop-filter:blur(10px);border-top:1px solid var(--line);border-bottom:1px solid var(--line)}.pcx .filterbar .wrap{display:flex;gap:9px;flex-wrap:wrap;padding:16px 32px}.pcx .chip{font-family:var(--mono);font-size:12px;color:var(--fg-2);border:1px solid var(--line);background:transparent;border-radius:9999px;padding:7px 14px;cursor:pointer;transition:.2s;white-space:nowrap}.pcx .chip:hover{border-color:var(--line-teal);color:var(--fg)}.pcx .chip.on{background:var(--teal);color:#04231d;border-color:var(--teal);font-weight:600}.pcx .chip .ct{opacity:.6;margin-left:6px}.pcx .feed{position:relative;z-index:2;padding:44px 0 96px}.pcx .grid{display:grid;grid-template-columns:repeat(3,1fr);gap:22px}.pcx .card{display:flex;flex-direction:column;border:1px solid var(--line);border-radius:16px;background:rgba(14,22,28,.5);padding:24px;transition:.3s;text-decoration:none}.pcx .card:hover{border-color:var(--line-teal);transform:translateY(-3px);box-shadow:0 16px 36px -20px rgba(0,205,171,.25)}.pcx .card .meta{display:flex;align-items:center;gap:10px;font-family:var(--mono);font-size:11px;color:var(--fg-3);margin-bottom:14px}.pcx .card .cat{color:var(--teal);border:1px solid var(--line-teal);border-radius:5px;padding:2px 7px}.pcx .card h3{font-size:18px;font-weight:600;line-height:1.32;letter-spacing:-.01em;margin:0 0 10px;color:var(--fg)}.pcx .card p{font-size:13.5px;line-height:1.56;color:var(--fg-2);margin:0;flex:1;display:-webkit-box;-webkit-line-clamp:3;-webkit-box-orient:vertical;overflow:hidden}.pcx .card .more{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;color:var(--teal);margin-top:16px}.pcx .card .date{margin-left:auto}.pcx .empty{grid-column:1/-1;text-align:center;color:var(--fg-3);font-family:var(--mono);font-size:13px;padding:60px 0}.pcx footer{position:relative;z-index:2;border-top:1px solid var(--line);padding:48px 0 40px;margin-top:20px}.pcx .foot-grid{display:flex;justify-content:space-between;align-items:center;gap:20px;flex-wrap:wrap}.pcx .foot-brand{display:flex;align-items:center;gap:10px;font-size:14px;color:var(--fg-3)}.pcx .foot-brand img{width:26px;height:26px;border-radius:7px}.pcx .foot-links{display:flex;gap:22px;flex-wrap:wrap;font-size:14px}.pcx .foot-links a{color:var(--fg-2)}.pcx .foot-links a:hover{color:var(--teal)}.pcx .foot-tag{font-family:var(--mono);font-size:12px;color:var(--teal)}.pcx .foot-bottom{display:flex;justify-content:space-between;gap:18px;flex-wrap:wrap;margin-top:30px;padding-top:22px;border-top:1px solid var(--line);font-family:var(--mono);font-size:12px;color:var(--fg-4)}.pcx .reveal{opacity:0;transform:translateY(18px);transition:opacity .6s cubic-bezier(.2,.6,.2,1),transform .6s cubic-bezier(.2,.6,.2,1)}.pcx .reveal.in{opacity:1;transform:none}@media(prefers-reduced-motion:reduce){.pcx .reveal{opacity:1;transform:none}.pcx .dot{animation:none}}.pcx.light{--ink:#EDF3F2;--ink-2:#fff;--surface:#fff;--surface-2:#f2f7f6;--surface-3:#e7eeed;--line:rgba(12,38,36,.10);--line-2:rgba(12,38,36,.16);--line-teal:rgba(0,150,127,.34);--fg:#08191C;--fg-2:#44585E;--fg-3:#71848A;--fg-4:#A7B6B9;--teal-deep:#0a7d69;background:#EDF3F2}.pcx.light .kicker,.pcx.light .teal,.pcx.light .phead h1 .em{color:#0a8f78}.pcx.light .kicker .num{color:#08a085}.pcx.light .bloom-1{background:radial-gradient(circle,rgba(0,205,171,.16),transparent 64%)}.pcx.light .bloom-2{background:radial-gradient(circle,rgba(15,118,110,.12),transparent 66%)}.pcx.light .bg-dots{background-image:radial-gradient(rgba(12,44,42,.07) 1px,transparent 1px)}.pcx.light .strip,.pcx.light .filterbar{background:rgba(255,255,255,.72)}.pcx.light nav{background:rgba(255,255,255,.8)}.pcx.light .nav-links a:hover{background:rgba(12,38,36,.05)}.pcx.light .nav-links a.active{background:rgba(0,205,171,.12);color:#0a7d69}.pcx.light .btn-ghost{color:#0a1a1e}.pcx.light .btn-ghost:hover{background:rgba(0,205,171,.08)}.pcx.light .btn-primary{color:#04231d}.pcx.light .card{background:#fff}.pcx.light .chip.on{color:#04231d}@media(max-width:980px){.pcx .grid{grid-template-columns:1fr 1fr}.pcx .nav-links{display:none}.pcx .hud i{display:none}}@media(max-width:620px){.pcx .grid{grid-template-columns:1fr}.pcx .wrap{padding:0 20px}.pcx .filterbar .wrap{padding:14px 20px}.pcx .strip .right span:nth-child(1){display:none}}
</style>

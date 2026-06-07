<template>
<div class="pcx" :class="{ light }">
<div class="bg-bloom bloom-1"></div>
<nav><div class="nwrap">
  <a class="brand" href="/"><img src="/privycs.png" alt="Privycs"><b>Privycs</b><span class="tag">DOCS</span></a>
  <div class="nav-links">
    <a href="/">Server</a>
    <a href="/app">App</a>
    <a href="/blog">Blog</a>
    <a class="active" href="/docs/overview">Docs</a>
  </div>
  <div class="nav-cta">
    <button class="theme-tgl" aria-label="Toggle light/dark" @click="toggleTheme" v-html="light ? SUN : MOON"></button>
    <a class="btn-ghost" href="https://github.com/hoep/privycs" target="_blank" rel="noopener"><svg viewBox="0 0 24 24" fill="currentColor" stroke="none"><path d="M12 .5C5.7.5.5 5.7.5 12c0 5.1 3.3 9.4 7.9 10.9.6.1.8-.25.8-.56v-2c-3.2.7-3.9-1.5-3.9-1.5-.5-1.3-1.3-1.7-1.3-1.7-1-.7.1-.7.1-.7 1.2.1 1.8 1.2 1.8 1.2 1 1.8 2.7 1.3 3.4 1 .1-.8.4-1.3.7-1.6-2.6-.3-5.2-1.3-5.2-5.7 0-1.3.4-2.3 1.2-3.1-.1-.3-.5-1.5.1-3 0 0 1-.3 3.2 1.2a11 11 0 015.8 0c2.2-1.5 3.2-1.2 3.2-1.2.6 1.5.2 2.7.1 3 .8.8 1.2 1.8 1.2 3.1 0 4.4-2.7 5.4-5.2 5.7.4.3.8 1 .8 2.1v3.2c0 .3.2.7.8.5A11.5 11.5 0 0023.5 12C23.5 5.7 18.3.5 12 .5z"/></svg>GitHub</a>
  </div>
</div></nav>

<div class="docs">
  <aside class="side">
    <div class="guidesw" id="guidesw"></div>
    <div id="navtree"></div>
  </aside>
  <main class="content">
    <div class="crumbs" id="crumbs">Docs <span class="teal">/</span> Admin Guide <span class="teal">/</span> Platform Overview</div>
    <article class="prose" id="prose">
      <h1>Platform Overview</h1>
      <p class="lede">Privycs is a self-hosted, multi-protocol VPN management platform. One central <strong>gateway</strong> orchestrates lightweight <strong>agents</strong> across every site — together they form your Privycs <strong>Server</strong>.</p>
      <div class="callout"><span class="ic"><svg viewBox="0 0 24 24"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M9 12l2 2 4-4"/></svg></span><p>A <b>Server</b> = one Gateway (web UI, REST API, WebSocket hub, PostgreSQL) + one or more Agents running on your VPN sites. The gateway pushes configuration down an encrypted TLS WebSocket; agents enforce it locally and stream metrics back up.</p></div>
      <h2>What you can run</h2>
      <p>Manage <a href="/docs/vpn-wireguard">WireGuard</a>, AmneziaWG, <a href="/docs/vpn-openvpn">OpenVPN</a> and <a href="/docs/vpn-ipsec">IPSec/IKEv2</a> side by side from a single dashboard, with multi-hop privacy overlay routing, built-in CrowdSec + Suricata threat detection, zero-trust device posture and browser-based access.</p>
      <h3>Architecture at a glance</h3>
      <ul>
        <li><b>Central Gateway</b> — Web UI · REST API · WebSocket hub · PostgreSQL</li>
        <li><b>Encrypted Control Channel</b> — TLS WebSocket · auto-reconnect · config ↓ / metrics ↑</li>
        <li><b>Lightweight Site Agents</b> — single Go binary per site, manage services locally</li>
        <li><b>Local Network &amp; Security</b> — WireGuard, OpenVPN, IPSec, iptables, CoreDNS, CrowdSec, Suricata</li>
      </ul>
      <p>Continue with <a href="/docs/installation">Installation</a> to bring up your first gateway, then enroll an agent in the <a href="/docs/agent-guide">Agent Guide</a>.</p>
      <pre><code>curl -sSL https://get.privycs.io | sh</code></pre>
    </article>
    <div class="prevnext" id="prevnext"></div>
  </main>
</div>
</div>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminNav, techNav, apiNav, getGuideType, getNavForGuide, getPrevNext, docsBySlug } from '../docs.js'
import mermaid from 'mermaid'
const props = defineProps({ slug: { type: String, default: 'overview' } })
const route = useRoute(); const router = useRouter()
const light = ref(false)
const SUN = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><circle cx='12' cy='12' r='4'/><path d='M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.3 11.3l1.4 1.4M2 12h2m16 0h2M6.3 17.7l-1.4 1.4M19.1 4.9l-1.4 1.4'/></svg>"
const MOON = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><path d='M21 12.8A9 9 0 1111.2 3 7 7 0 0021 12.8z'/></svg>"
const THEME_KEY = 'privycs-theme-srv'
function toggleTheme(){ light.value = !light.value; try { localStorage.setItem(THEME_KEY, light.value ? 'light':'dark') } catch(e){}; build() }
const NAV = { admin: adminNav, tech: techNav, api: apiNav }
const GUIDE_META = { admin:{label:'Admin Guide',icon:'<path d=\"M4 6h16M4 12h16M4 18h10\"/>'}, tech:{label:'Technical Guide',icon:'<path d=\"M8 9l3 3-3 3M13 15h3\"/><rect x=\"3\" y=\"4\" width=\"18\" height=\"16\" rx=\"2\"/>'}, api:{label:'API Reference',icon:'<path d=\"M10 8l-4 4 4 4M14 8l4 4-4 4\"/>'} }
// minimal markdown renderer
function esc(s){return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;')}
function inline(s){return s.replace(/`([^`]+)`/g,(m,c)=>'<code>'+esc(c)+'</code>').replace(/\*\*([^*]+)\*\*/g,'<strong>$1</strong>').replace(/\[([^\]]+)\]\(([^)]+)\)/g,'<a href="$2">$1</a>')}
function mdToHtml(md){
  const lines = md.replace(/\r/g,'').split('\n'); let html=''; let i=0;
  while(i<lines.length){ let ln=lines[i];
    if(/^```/.test(ln)){ const lang=ln.replace(/^```/,'').trim().toLowerCase(); let code=''; i++; while(i<lines.length && !/^```/.test(lines[i])){ code+=lines[i]+'\n'; i++; } i++; if(lang==='mermaid'){ html+='<div class="mmd" data-src="'+btoa(unescape(encodeURIComponent(code)))+'"></div>' } else { html+='<pre><code>'+esc(code)+'</code></pre>' } continue; }
    if(/^#{1,3}\s/.test(ln)){ const lvl=ln.match(/^#+/)[0].length; const t=ln.replace(/^#+\s/,''); html+='<h'+lvl+'>'+inline(esc(t))+'</h'+lvl+'>'; i++; continue; }
    if(/^>\s?/.test(ln)){ let q=''; while(i<lines.length && /^>\s?/.test(lines[i])){ q+=lines[i].replace(/^>\s?/,'')+' '; i++; } html+='<blockquote><p>'+inline(esc(q.trim()))+'</p></blockquote>'; continue; }
    if(/^[-*]\s/.test(ln)){ let items=''; while(i<lines.length && /^[-*]\s/.test(lines[i])){ items+='<li>'+inline(esc(lines[i].replace(/^[-*]\s/,'')))+'</li>'; i++; } html+='<ul>'+items+'</ul>'; continue; }
    if(/^\d+\.\s/.test(ln)){ let items=''; while(i<lines.length && /^\d+\.\s/.test(lines[i])){ items+='<li>'+inline(esc(lines[i].replace(/^\d+\.\s/,'')))+'</li>'; i++; } html+='<ol>'+items+'</ol>'; continue; }
    if(ln.trim()===''){ i++; continue; }
    let para=ln; i++; while(i<lines.length && lines[i].trim()!=='' && !/^(#{1,3}\s|[-*]\s|>\s?|\d+\.\s|```)/.test(lines[i])){ para+=' '+lines[i]; i++; }
    html+='<p>'+inline(esc(para))+'</p>';
  }
  return html;
}
// Mermaid: render ```mermaid fences as diagrams, themed to match the .pcx CI.
let mermaidSeq=0
function initMermaid(){
  try {
    mermaid.initialize({
      startOnLoad: false,
      securityLevel: 'loose',
      theme: light.value ? 'default' : 'dark',
      themeVariables: {
        fontFamily: 'Inter, sans-serif',
        primaryColor: light.value ? '#e7eeed' : '#17242E',
        primaryBorderColor: '#00CDAB',
        primaryTextColor: light.value ? '#08191C' : '#EAF1F3',
        lineColor: '#00CDAB'
      }
    })
  } catch(e){}
}
async function renderMermaid(){
  const prose=document.getElementById('prose'); if(!prose) return
  const nodes=prose.querySelectorAll('.mmd'); if(!nodes.length) return
  initMermaid()
  for(const el of nodes){
    let src=''
    try { src=decodeURIComponent(escape(atob(el.getAttribute('data-src')||''))) } catch(e){ src=el.getAttribute('data-src')||'' }
    try {
      const { svg } = await mermaid.render('mmd-'+(mermaidSeq++), src.trim())
      el.innerHTML = svg
    } catch(e){
      el.innerHTML = '<pre><code>'+esc(src)+'</code></pre>'
      console.warn('mermaid render failed:', e)
    }
  }
}
let guide='admin'
function build(){
  const slug = props.slug || route.params.slug || 'overview'
  guide = getGuideType(slug)
  const gw=document.getElementById('guidesw'); const tree=document.getElementById('navtree')
  if(gw) gw.innerHTML = Object.keys(GUIDE_META).map(k=>'<button class="'+(k===guide?'on':'')+'" data-g="'+k+'"><span class="gi"><svg viewBox="0 0 24 24">'+GUIDE_META[k].icon+'</svg></span>'+GUIDE_META[k].label+'</button>').join('')
  if(gw) gw.querySelectorAll('button').forEach(b=>b.addEventListener('click',()=>{ const g=b.dataset.g; const first=NAV[g][0].items[0].slug; router.push('/docs/'+first) }))
  if(tree) tree.innerHTML = NAV[guide].map(grp=>'<div class="navgroup"><h4>'+grp.title+'</h4>'+grp.items.map(it=>'<a class="'+(it.slug===slug?'active':'')+'" href="/docs/'+it.slug+'">'+it.title+'</a>').join('')+'</div>').join('')
  const item = docsBySlug[slug]
  const crumbs=document.getElementById('crumbs'); if(crumbs) crumbs.innerHTML='Docs <span class="teal">/</span> '+GUIDE_META[guide].label+' <span class="teal">/</span> '+(item?item.title:slug)
  const prose=document.getElementById('prose')
  if(prose && item){ prose.innerHTML='<h1>'+item.title+'</h1><p class="lede mono" style="color:var(--fg-3)">Loading…</p>'
    fetch('/docs/'+item.file).then(r=>r.ok?r.text():Promise.reject()).then(md=>{ prose.innerHTML = mdToHtml(md); renderMermaid() }).catch(()=>{ prose.innerHTML='<h1>'+item.title+'</h1><p>Documentation content loads from <code>/docs/'+item.file+'</code>.</p>' }) }
  const pn=getPrevNext(slug); const pnEl=document.getElementById('prevnext')
  if(pnEl) pnEl.innerHTML=(pn.prev?'<a href="/docs/'+pn.prev.slug+'"><small>← Previous</small><b>'+pn.prev.title+'</b></a>':'<span></span>')+(pn.next?'<a class="nx" href="/docs/'+pn.next.slug+'"><small>Next →</small><b>'+pn.next.title+'</b></a>':'<span></span>')
}
onMounted(()=>{ try { if (localStorage.getItem(THEME_KEY)==='light') light.value=true } catch(e){}; build() })
watch(()=>props.slug, build); watch(()=>route.params.slug, build)
</script>

<style>
.pcx{min-height:100vh}
.pcx{
  --teal:#00CDAB; --teal-2:#16E0BE; --teal-deep:#0F766E;
  --ink:#070B0E; --ink-2:#0A1014; --surface:#0E161C; --surface-2:#121C24; --surface-3:#17242E;
  --line:rgba(255,255,255,.08); --line-2:rgba(255,255,255,.14); --line-teal:rgba(0,205,171,.28);
  --fg:#EAF1F3; --fg-2:#9DB2BD; --fg-3:#5C7280; --fg-4:#3C4E58;
  --mono:'Fira Code','SF Mono',ui-monospace,monospace; --sans:'Inter','Helvetica Neue',system-ui,sans-serif;
}.pcx *{box-sizing:border-box}.pcx{scroll-behavior:smooth}.pcx{margin:0;background:var(--ink);color:var(--fg);font-family:var(--sans);-webkit-font-smoothing:antialiased}.pcx a{color:inherit;text-decoration:none}.pcx ::selection{background:rgba(0,205,171,.3);color:#fff}.pcx .bg-bloom{position:fixed;z-index:0;pointer-events:none;filter:blur(90px);opacity:.4}.pcx .bloom-1{top:-220px;right:-160px;width:560px;height:560px;border-radius:50%;background:radial-gradient(circle,rgba(0,205,171,.26),transparent 64%)}.pcx .mono{font-family:var(--mono)}.pcx .teal{color:var(--teal)}.pcx nav{position:sticky;top:0;z-index:40;border-bottom:1px solid var(--line);background:rgba(7,11,14,.78);backdrop-filter:blur(14px)}.pcx .nwrap{max-width:1340px;margin:0 auto;padding:0 28px;display:flex;align-items:center;justify-content:space-between;height:64px}.pcx .brand{display:flex;align-items:center;gap:11px}.pcx .brand img{width:34px;height:34px;border-radius:9px;box-shadow:0 0 0 1px var(--line-teal),0 6px 18px -6px rgba(0,205,171,.5)}.pcx .brand b{font-size:18px;font-weight:700}.pcx .brand .tag{font-family:var(--mono);font-size:10px;letter-spacing:.2em;color:var(--fg-3);border:1px solid var(--line);padding:2px 7px;border-radius:5px}.pcx .nav-links{display:flex;align-items:center;gap:4px}.pcx .nav-links a{font-size:14px;color:var(--fg-2);padding:8px 13px;border-radius:9px;transition:.2s}.pcx .nav-links a:hover{color:var(--fg);background:rgba(255,255,255,.04)}.pcx .nav-links a.active{color:var(--teal);background:rgba(0,205,171,.1)}.pcx .nav-cta{display:flex;align-items:center;gap:11px}.pcx .theme-tgl{display:inline-flex;align-items:center;justify-content:center;width:36px;height:36px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-2);cursor:pointer;transition:.2s}.pcx .theme-tgl:hover{border-color:var(--line-teal);color:var(--teal)}.pcx .theme-tgl svg{width:18px;height:18px}.pcx .btn-ghost{display:inline-flex;align-items:center;gap:8px;font-size:13px;font-weight:600;color:var(--fg);border:1px solid var(--line-2);padding:8px 14px;border-radius:10px;transition:.2s}.pcx .btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}.pcx .btn-ghost svg{width:15px;height:15px}.pcx .docs{max-width:1340px;margin:0 auto;padding:0 28px;display:grid;grid-template-columns:280px 1fr;gap:40px;position:relative;z-index:2}.pcx .side{position:sticky;top:64px;align-self:start;height:calc(100vh - 64px);overflow-y:auto;padding:26px 14px 60px 0;border-right:1px solid var(--line)}.pcx .guidesw{display:flex;flex-direction:column;gap:4px;margin-bottom:22px}.pcx .guidesw button{display:flex;align-items:center;gap:10px;text-align:left;font-family:var(--sans);font-size:13.5px;font-weight:600;color:var(--fg-2);background:transparent;border:1px solid var(--line);border-radius:10px;padding:10px 13px;cursor:pointer;transition:.2s}.pcx .guidesw button:hover{border-color:var(--line-teal);color:var(--fg)}.pcx .guidesw button.on{background:rgba(0,205,171,.1);border-color:var(--line-teal);color:var(--teal)}.pcx .guidesw button .gi{width:16px;height:16px;flex:none}.pcx .guidesw button .gi svg{width:16px;height:16px;fill:none;stroke:currentColor;stroke-width:1.8}.pcx .navgroup{margin-bottom:18px}.pcx .navgroup h4{font-family:var(--mono);font-size:10.5px;letter-spacing:.14em;text-transform:uppercase;color:var(--fg-4);margin:0 0 8px;padding-left:13px}.pcx .navgroup a{display:block;font-size:13.5px;color:var(--fg-2);padding:6px 13px;border-radius:8px;border-left:2px solid transparent;transition:.15s}.pcx .navgroup a:hover{color:var(--fg);background:rgba(255,255,255,.03)}.pcx .navgroup a.active{color:var(--teal);border-left-color:var(--teal);background:rgba(0,205,171,.07);font-weight:500}.pcx .content{padding:40px 0 90px;min-width:0}.pcx .crumbs{font-family:var(--mono);font-size:12px;color:var(--fg-3);margin-bottom:18px}.pcx .crumbs .teal{color:var(--teal)}.pcx .prose{max-width:760px}.pcx .prose h1{font-size:clamp(30px,3.4vw,42px);line-height:1.1;letter-spacing:-.02em;font-weight:700;margin:0 0 8px;color:var(--teal)}.pcx .prose .lede{font-size:18px;line-height:1.6;color:var(--fg-2);margin:0 0 30px}.pcx .prose h2{font-size:24px;font-weight:700;letter-spacing:-.01em;margin:38px 0 14px;padding-top:18px;border-top:1px solid var(--line);color:var(--teal)}.pcx .prose h3{font-size:18px;font-weight:600;margin:26px 0 10px;color:var(--fg)}.pcx .prose p{font-size:15.5px;line-height:1.72;color:var(--fg-2);margin:0 0 16px}.pcx .prose ul,.pcx .prose ol{margin:0 0 18px;padding-left:22px}.pcx .prose li{font-size:15.5px;line-height:1.7;color:var(--fg-2);margin:6px 0}.pcx .prose a{color:var(--teal);text-decoration:underline;text-underline-offset:2px}.pcx .prose code{font-family:var(--mono);font-size:13px;color:var(--teal);background:rgba(0,205,171,.08);padding:2px 6px;border-radius:5px}.pcx .prose pre{background:rgba(7,11,14,.7);border:1px solid var(--line);border-radius:12px;padding:18px;overflow:auto;margin:0 0 20px}.pcx .prose pre code{color:var(--fg);background:none;padding:0;font-size:13px;line-height:1.6}.pcx .prose .mmd{margin:0 0 20px;padding:14px;text-align:center;overflow:auto;border:1px solid var(--line);border-radius:12px;background:var(--surface-2)}.pcx .prose .mmd svg{max-width:100%;height:auto}.pcx .prose blockquote{margin:0 0 18px;padding:4px 18px;border-left:3px solid var(--line-teal);color:var(--fg-3)}.pcx .prose table{width:100%;border-collapse:collapse;font-size:14px;margin:0 0 20px}.pcx .prose th,.pcx .prose td{border:1px solid var(--line);padding:9px 12px;text-align:left}.pcx .prose th{font-family:var(--mono);font-size:12px;color:var(--fg-3);background:var(--surface-2)}.pcx .callout{display:flex;gap:12px;border:1px solid var(--line-teal);background:rgba(0,205,171,.05);border-radius:12px;padding:16px 18px;margin:0 0 22px}.pcx .callout .ic{color:var(--teal);flex:none}.pcx .callout .ic svg{width:20px;height:20px;fill:none;stroke:currentColor;stroke-width:1.8}.pcx .callout p{margin:0;font-size:14px;color:var(--fg-2);line-height:1.6}.pcx .prevnext{display:flex;justify-content:space-between;gap:16px;margin-top:44px;padding-top:24px;border-top:1px solid var(--line)}.pcx .prevnext a{flex:1;border:1px solid var(--line);border-radius:12px;padding:14px 18px;transition:.2s}.pcx .prevnext a:hover{border-color:var(--line-teal);background:rgba(0,205,171,.04)}.pcx .prevnext small{font-family:var(--mono);font-size:11px;color:var(--fg-3)}.pcx .prevnext b{display:block;font-size:14px;color:var(--fg);margin-top:3px}.pcx .prevnext .nx{text-align:right}.pcx.light{--ink:#EDF3F2;--ink-2:#fff;--surface:#fff;--surface-2:#f2f7f6;--surface-3:#e7eeed;--line:rgba(12,38,36,.10);--line-2:rgba(12,38,36,.16);--line-teal:rgba(0,150,127,.34);--fg:#08191C;--fg-2:#44585E;--fg-3:#71848A;--fg-4:#A7B6B9;--teal-deep:#0a7d69;background:#EDF3F2}.pcx.light .teal,.pcx.light .guidesw button.on,.pcx.light .navgroup a.active,.pcx.light .prose a,.pcx.light .prose code,.pcx.light .prose h1,.pcx.light .prose h2{color:#0a8f78}.pcx.light .bloom-1{background:radial-gradient(circle,rgba(0,205,171,.14),transparent 64%)}.pcx.light nav{background:rgba(255,255,255,.82)}.pcx.light .nav-links a:hover{background:rgba(12,38,36,.05)}.pcx.light .nav-links a.active{background:rgba(0,205,171,.12);color:#0a7d69}.pcx.light .btn-ghost{color:#0a1a1e}.pcx.light .prose pre{background:#0b1418}.pcx.light .prose pre code{color:#EAF1F3}@media(max-width:920px){.pcx .docs{grid-template-columns:1fr}.pcx .side{display:none}.pcx .nav-links{display:none}}
</style>

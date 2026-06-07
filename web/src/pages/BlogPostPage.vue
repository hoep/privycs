<template>
<div class="pcx" :class="{ light }">
<div id="prog"></div>
<div class="bg-bloom bloom-1"></div>
<nav><div class="nwrap">
  <a class="brand" href="/"><img src="/privycs.png" alt="Privycs"><b>Privycs</b><span class="tag">BLOG</span></a>
  <div class="nav-links">
    <a href="/">Server</a>
    <a href="/app">App</a>
    <a class="active" href="/blog">Blog</a>
    <a href="/docs/overview">Docs</a>
  </div>
  <div class="nav-cta">
    <button class="theme-tgl" aria-label="Toggle light/dark" @click="toggleTheme" v-html="light ? SUN : MOON"></button>
    <a class="btn-ghost" href="https://github.com/hoep/privycs" target="_blank" rel="noopener"><svg viewBox="0 0 24 24" fill="currentColor" stroke="none"><path d="M12 .5C5.7.5.5 5.7.5 12c0 5.1 3.3 9.4 7.9 10.9.6.1.8-.25.8-.56v-2c-3.2.7-3.9-1.5-3.9-1.5-.5-1.3-1.3-1.7-1.3-1.7-1-.7.1-.7.1-.7 1.2.1 1.8 1.2 1.8 1.2 1 1.8 2.7 1.3 3.4 1 .1-.8.4-1.3.7-1.6-2.6-.3-5.2-1.3-5.2-5.7 0-1.3.4-2.3 1.2-3.1-.1-.3-.5-1.5.1-3 0 0 1-.3 3.2 1.2a11 11 0 015.8 0c2.2-1.5 3.2-1.2 3.2-1.2.6 1.5.2 2.7.1 3 .8.8 1.2 1.8 1.2 3.1 0 4.4-2.7 5.4-5.2 5.7.4.3.8 1 .8 2.1v3.2c0 .3.2.7.8.5A11.5 11.5 0 0023.5 12C23.5 5.7 18.3.5 12 .5z"/></svg>GitHub</a>
  </div>
</div></nav>

<article class="art">
  <a class="back" href="/blog">← All articles</a>
  <div class="ameta"><span class="cat" id="aCat">Architecture</span><span id="aRead">5 min read</span><span id="aDate">Mar 2026</span></div>
  <h1 class="atitle" id="aTitle">Why Multi-Protocol Matters: WireGuard, OpenVPN and IPSec in One Platform</h1>
  <p class="alede" id="aLede">Most VPN platforms force you to pick one protocol. Privycs lets you run WireGuard, OpenVPN and IPSec/IKEv2 side by side — and manage them all from a single dashboard.</p>
  <div class="arule"></div>
  <div class="prose" id="prose">
    <p>Every VPN protocol is a set of trade-offs. WireGuard is fast, modern and lean. OpenVPN is battle-tested and firewall-friendly over TCP/443. IPSec/IKEv2 is native on mobile and survives network switches. AmneziaWG layers DPI-bypass obfuscation on top of WireGuard for restrictive networks. No single protocol wins everywhere — so a serious platform should not make you choose.</p>
    <h2>One control plane, four protocols</h2>
    <p>Privycs manages all four from one dashboard. A site can terminate WireGuard for road-warriors, IPSec for corporate laptops and OpenVPN for the one network that blocks UDP — without running four separate stacks by hand. The <strong>gateway</strong> renders each peer's config; the <strong>agent</strong> on the site applies it locally.</p>
    <blockquote>A Server is one Gateway plus one or more Agents. The gateway never touches the data path — it orchestrates; the agents enforce.</blockquote>
    <h3>Why it matters operationally</h3>
    <ul>
      <li><strong>Failover across protocols</strong> — a DPI-blocked WireGuard tunnel can fall back to AmneziaWG automatically.</li>
      <li><strong>One identity, many tunnels</strong> — issue a user once; hand them whichever protocol fits their device.</li>
      <li><strong>Unified monitoring</strong> — health, bandwidth and latency for every protocol in one place.</li>
    </ul>
    <p>Import a standard <code>.conf</code>, <code>.ovpn</code> or <code>.sswan</code> and it just works. Continue in the <a href="/docs/vpn-wireguard">WireGuard guide</a> or read about <a href="/blog/privacy-overlay-routing">privacy overlay routing</a>.</p>
  </div>

  <div class="endcta">
    <div><b>Run this yourself.</b><p>Self-host the Privycs Server — one gateway, your agents, zero cloud.</p></div>
    <a class="btn-primary" href="/docs/overview">Read the docs →</a>
  </div>

  <div class="more-grid">
    <h4>More from the blog</h4>
    <div class="mg" id="more"></div>
  </div>
</article>

<footer><div class="fwrap">
  <span>© 2026 Privycs Maintainer — open source</span>
  <span><a href="/">Privycs Server</a> · <a href="/app">VPN Client</a> · <a href="/docs/overview">Docs</a></span>
</div></footer>
</div>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { blogPosts } from '../docs-blog.js'
import mermaid from 'mermaid'
const props = defineProps({ slug: { type: String, default: '' } })
const route = useRoute()
const light = ref(false)
const SUN = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><circle cx='12' cy='12' r='4'/><path d='M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.3 11.3l1.4 1.4M2 12h2m16 0h2M6.3 17.7l-1.4 1.4M19.1 4.9l-1.4 1.4'/></svg>"
const MOON = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><path d='M21 12.8A9 9 0 1111.2 3 7 7 0 0021 12.8z'/></svg>"
const THEME_KEY = 'privycs-theme-srv'
function toggleTheme(){ light.value = !light.value; try { localStorage.setItem(THEME_KEY, light.value ? 'light':'dark') } catch(e){}; load() }
function esc(s){return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;')}
function inl(s){return s.replace(/`([^`]+)`/g,(m,c)=>'<code>'+esc(c)+'</code>').replace(/\*\*([^*]+)\*\*/g,'<strong>$1</strong>').replace(/\[([^\]]+)\]\(([^)]+)\)/g,'<a href="$2">$1</a>')}
function md2html(md){const L=md.replace(/\r/g,'').split('\n');let h='',i=0;while(i<L.length){let ln=L[i];
  if(/^```/.test(ln)){const lang=ln.replace(/^```/,'').trim().toLowerCase();let c='';i++;while(i<L.length&&!/^```/.test(L[i])){c+=L[i]+'\n';i++;}i++;if(lang==='mermaid'){h+='<div class="mmd" data-src="'+btoa(unescape(encodeURIComponent(c)))+'"></div>'}else{h+='<pre><code>'+esc(c)+'</code></pre>'}continue;}
  if(/^#{1,3}\s/.test(ln)){const lv=ln.match(/^#+/)[0].length;h+='<h'+lv+'>'+inl(esc(ln.replace(/^#+\s/,'')))+'</h'+lv+'>';i++;continue;}
  if(/^>\s?/.test(ln)){let q='';while(i<L.length&&/^>\s?/.test(L[i])){q+=L[i].replace(/^>\s?/,'')+' ';i++;}h+='<blockquote>'+inl(esc(q.trim()))+'</blockquote>';continue;}
  if(/^[-*]\s/.test(ln)){let it='';while(i<L.length&&/^[-*]\s/.test(L[i])){it+='<li>'+inl(esc(L[i].replace(/^[-*]\s/,'')))+'</li>';i++;}h+='<ul>'+it+'</ul>';continue;}
  if(ln.trim()===''){i++;continue;}
  let p=ln;i++;while(i<L.length&&L[i].trim()!==''&&!/^(#{1,3}\s|[-*]\s|>\s?|```)/.test(L[i])){p+=' '+L[i];i++;}h+='<p>'+inl(esc(p))+'</p>';}
  return h;}
function fmt(d){try{return new Date(d).toLocaleDateString('en-US',{month:'short',year:'numeric'})}catch(e){return ''}}
let mermaidSeq=0
function initMermaid(){try{mermaid.initialize({startOnLoad:false,securityLevel:'loose',theme: light.value?'default':'dark',themeVariables:{fontFamily:'Inter, sans-serif',primaryColor: light.value?'#e7eeed':'#17242E',primaryBorderColor:'#00CDAB',primaryTextColor: light.value?'#08191C':'#EAF1F3',lineColor:'#00CDAB'}})}catch(e){}}
async function renderMermaid(){const prose=document.getElementById('prose');if(!prose)return;const nodes=prose.querySelectorAll('.mmd');if(!nodes.length)return;initMermaid();for(const el of nodes){let src='';try{src=decodeURIComponent(escape(atob(el.getAttribute('data-src')||'')))}catch(e){src=el.getAttribute('data-src')||''}try{const {svg}=await mermaid.render('mmd-'+(mermaidSeq++),src.trim());el.innerHTML=svg}catch(e){el.innerHTML='<pre><code>'+esc(src)+'</code></pre>';console.warn('mermaid render failed:',e)}}}
function load(){
  const slug = props.slug || route.params.slug
  const post = blogPosts.find(p=>p.slug===slug)
  if(!post) return
  const set=(id,v)=>{const el=document.getElementById(id);if(el)el.textContent=v}
  set('aCat',post.category);set('aRead',post.readTime+' read');set('aDate',fmt(post.date));set('aTitle',post.title);set('aLede',post.excerpt||'')
  const more=blogPosts.filter(p=>p.slug!==slug && p.category===post.category).slice(0,4)
  const fallback=blogPosts.filter(p=>p.slug!==slug).slice(0,4)
  const list=(more.length?more:fallback)
  const mEl=document.getElementById('more'); if(mEl) mEl.innerHTML=list.map(p=>'<a class="mcard" href="/blog/'+p.slug+'"><div class="c">'+p.category+'</div><b>'+p.title+'</b></a>').join('')
  const prose=document.getElementById('prose'); if(prose){ prose.innerHTML='<p class="mono" style="color:var(--fg-3)">Loading…</p>'
    fetch('/blog/'+slug+'.md').then(r=>r.ok?r.text():Promise.reject()).then(t=>{ prose.innerHTML=md2html(t); renderMermaid() }).catch(()=>{ prose.innerHTML='<p>'+esc(post.excerpt||'')+'</p><p class="mono" style="color:var(--fg-3)">Full article loads from <code>/blog/'+slug+'.md</code>.</p>' }) }
}
onMounted(()=>{ try { if (localStorage.getItem(THEME_KEY)==='light') light.value=true } catch(e){};
  const bar=document.getElementById('prog'); function pr(){const h=document.documentElement;const m=h.scrollHeight-h.clientHeight;if(bar)bar.style.width=(m>0?(h.scrollTop||window.pageYOffset)/m*100:0).toFixed(1)+'%'} pr(); addEventListener('scroll',pr,{passive:true});
  load() })
watch(()=>props.slug, load); watch(()=>route.params.slug, load)
</script>

<style>
.pcx{min-height:100vh}
.pcx{
  --teal:#00CDAB; --teal-2:#16E0BE; --teal-deep:#0F766E;
  --ink:#070B0E; --ink-2:#0A1014; --surface:#0E161C; --surface-2:#121C24; --surface-3:#17242E;
  --line:rgba(255,255,255,.08); --line-2:rgba(255,255,255,.14); --line-teal:rgba(0,205,171,.28);
  --fg:#EAF1F3; --fg-2:#9DB2BD; --fg-3:#5C7280; --fg-4:#3C4E58;
  --mono:'Fira Code','SF Mono',ui-monospace,monospace; --sans:'Inter','Helvetica Neue',system-ui,sans-serif;
}.pcx *{box-sizing:border-box}.pcx{scroll-behavior:smooth}.pcx{margin:0;background:var(--ink);color:var(--fg);font-family:var(--sans);-webkit-font-smoothing:antialiased;overflow-x:hidden}.pcx a{color:inherit;text-decoration:none}.pcx ::selection{background:rgba(0,205,171,.3);color:#fff}.pcx .bg-bloom{position:fixed;z-index:0;pointer-events:none;filter:blur(90px);opacity:.4}.pcx .bloom-1{top:-240px;right:-160px;width:560px;height:560px;border-radius:50%;background:radial-gradient(circle,rgba(0,205,171,.24),transparent 64%)}.pcx .mono{font-family:var(--mono)}.pcx .teal{color:var(--teal)}.pcx #prog{position:fixed;top:0;left:0;height:2px;width:0;z-index:60;background:linear-gradient(90deg,var(--teal-deep),var(--teal),var(--teal-2));box-shadow:0 0 12px rgba(0,205,171,.7);transition:width .1s linear}.pcx nav{position:sticky;top:0;z-index:40;border-bottom:1px solid var(--line);background:rgba(7,11,14,.78);backdrop-filter:blur(14px)}.pcx .nwrap{max-width:1180px;margin:0 auto;padding:0 28px;display:flex;align-items:center;justify-content:space-between;height:64px}.pcx .brand{display:flex;align-items:center;gap:11px}.pcx .brand img{width:34px;height:34px;border-radius:9px;box-shadow:0 0 0 1px var(--line-teal),0 6px 18px -6px rgba(0,205,171,.5)}.pcx .brand b{font-size:18px;font-weight:700}.pcx .brand .tag{font-family:var(--mono);font-size:10px;letter-spacing:.2em;color:var(--fg-3);border:1px solid var(--line);padding:2px 7px;border-radius:5px}.pcx .nav-links{display:flex;align-items:center;gap:4px}.pcx .nav-links a{font-size:14px;color:var(--fg-2);padding:8px 13px;border-radius:9px;transition:.2s}.pcx .nav-links a:hover{color:var(--fg);background:rgba(255,255,255,.04)}.pcx .nav-links a.active{color:var(--teal);background:rgba(0,205,171,.1)}.pcx .nav-cta{display:flex;align-items:center;gap:11px}.pcx .theme-tgl{display:inline-flex;align-items:center;justify-content:center;width:36px;height:36px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-2);cursor:pointer;transition:.2s}.pcx .theme-tgl:hover{border-color:var(--line-teal);color:var(--teal)}.pcx .theme-tgl svg{width:18px;height:18px}.pcx .btn-ghost{display:inline-flex;align-items:center;gap:8px;font-size:13px;font-weight:600;color:var(--fg);border:1px solid var(--line-2);padding:8px 14px;border-radius:10px;transition:.2s}.pcx .btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}.pcx .btn-ghost svg{width:15px;height:15px}.pcx .art{max-width:760px;margin:0 auto;padding:48px 28px 90px;position:relative;z-index:2}.pcx .back{display:inline-flex;align-items:center;gap:8px;font-family:var(--mono);font-size:12px;color:var(--fg-3);margin-bottom:26px;transition:.2s}.pcx .back:hover{color:var(--teal)}.pcx .ameta{display:flex;align-items:center;gap:11px;font-family:var(--mono);font-size:12px;color:var(--fg-3);margin-bottom:16px}.pcx .ameta .cat{color:var(--teal);border:1px solid var(--line-teal);border-radius:5px;padding:2px 8px}.pcx .atitle{font-size:clamp(30px,4vw,46px);line-height:1.08;letter-spacing:-.022em;font-weight:700;margin:0 0 16px;color:var(--teal)}.pcx .alede{font-size:19px;line-height:1.6;color:var(--fg-2);margin:0 0 14px}.pcx .arule{height:1px;background:var(--line);margin:28px 0 34px}.pcx .prose p{font-size:16.5px;line-height:1.75;color:var(--fg-2);margin:0 0 18px}.pcx .prose h2{font-size:25px;font-weight:700;letter-spacing:-.01em;margin:40px 0 14px;color:var(--teal)}.pcx .prose h3{font-size:19px;font-weight:600;margin:28px 0 10px;color:var(--fg)}.pcx .prose ul,.pcx .prose ol{margin:0 0 18px;padding-left:22px}.pcx .prose li{font-size:16.5px;line-height:1.7;color:var(--fg-2);margin:7px 0}.pcx .prose a{color:var(--teal);text-decoration:underline;text-underline-offset:2px}.pcx .prose strong{color:var(--fg)}.pcx .prose code{font-family:var(--mono);font-size:13.5px;color:var(--teal);background:rgba(0,205,171,.08);padding:2px 6px;border-radius:5px}.pcx .prose pre{background:rgba(7,11,14,.7);border:1px solid var(--line);border-radius:12px;padding:18px;overflow:auto;margin:0 0 20px}.pcx .prose pre code{color:var(--fg);background:none;padding:0;font-size:13.5px;line-height:1.6}.pcx .prose .mmd{margin:0 0 20px;padding:14px;text-align:center;overflow:auto;border:1px solid var(--line);border-radius:12px;background:var(--surface-2)}.pcx .prose .mmd svg{max-width:100%;height:auto}.pcx .prose blockquote{margin:0 0 18px;padding:6px 20px;border-left:3px solid var(--line-teal);color:var(--fg-3);font-style:italic}.pcx .endcta{margin-top:50px;border:1px solid var(--line);border-radius:16px;background:rgba(14,22,28,.5);padding:26px 28px;display:flex;align-items:center;justify-content:space-between;gap:18px;flex-wrap:wrap}.pcx .endcta b{font-size:17px}.pcx .endcta p{margin:4px 0 0;font-size:14px;color:var(--fg-2)}.pcx .btn-primary{display:inline-flex;align-items:center;gap:9px;background:var(--teal);color:#04231d;font-weight:600;font-size:14px;border-radius:11px;padding:11px 20px;box-shadow:0 10px 24px -10px rgba(0,205,171,.7);transition:.2s;white-space:nowrap}.pcx .btn-primary:hover{background:var(--teal-2)}.pcx .more-grid{margin-top:54px}.pcx .more-grid h4{font-family:var(--mono);font-size:11px;letter-spacing:.16em;text-transform:uppercase;color:var(--fg-3);margin:0 0 16px}.pcx .mg{display:grid;grid-template-columns:1fr 1fr;gap:16px}.pcx .mcard{border:1px solid var(--line);border-radius:14px;background:rgba(14,22,28,.5);padding:18px;transition:.2s}.pcx .mcard:hover{border-color:var(--line-teal)}.pcx .mcard .c{font-family:var(--mono);font-size:11px;color:var(--teal);margin-bottom:7px}.pcx .mcard b{font-size:15px;line-height:1.3;display:block}.pcx footer{position:relative;z-index:2;border-top:1px solid var(--line);padding:34px 0;margin-top:30px}.pcx .fwrap{max-width:1180px;margin:0 auto;padding:0 28px;display:flex;justify-content:space-between;gap:18px;flex-wrap:wrap;font-family:var(--mono);font-size:12px;color:var(--fg-4)}.pcx .fwrap a{color:var(--fg-2)}.pcx .fwrap a:hover{color:var(--teal)}.pcx.light{--ink:#EDF3F2;--ink-2:#fff;--surface:#fff;--surface-2:#f2f7f6;--surface-3:#e7eeed;--line:rgba(12,38,36,.10);--line-2:rgba(12,38,36,.16);--line-teal:rgba(0,150,127,.34);--fg:#08191C;--fg-2:#44585E;--fg-3:#71848A;--fg-4:#A7B6B9;--teal-deep:#0a7d69;background:#EDF3F2}.pcx.light .teal,.pcx.light .ameta .cat,.pcx.light .prose a,.pcx.light .prose code,.pcx.light .mcard .c,.pcx.light .atitle,.pcx.light .prose h2{color:#0a8f78}.pcx.light .bloom-1{background:radial-gradient(circle,rgba(0,205,171,.14),transparent 64%)}.pcx.light nav{background:rgba(255,255,255,.82)}.pcx.light .nav-links a:hover{background:rgba(12,38,36,.05)}.pcx.light .nav-links a.active{background:rgba(0,205,171,.12);color:#0a7d69}.pcx.light .btn-ghost{color:#0a1a1e}.pcx.light .btn-primary{color:#04231d}.pcx.light .prose pre{background:#0b1418}.pcx.light .prose pre code{color:#EAF1F3}.pcx.light .endcta,.pcx.light .mcard{background:#fff}@media(max-width:680px){.pcx .nav-links{display:none}.pcx .mg{grid-template-columns:1fr}}
</style>

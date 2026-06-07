<template>
<div class="pcx" :class="{ light }">
<div class="bg-dots"></div>
<div class="bg-bloom bloom-1"></div>
<div class="bg-bloom bloom-2"></div>
<div class="grain"></div>

<!-- HUD frame -->
<div class="hud">
  <span class="corner tl"></span><span class="corner tr"></span>
  <span class="corner bl"></span><span class="corner br"></span>
  <span class="crosshair ch-l">LAT 50.110 · LON 8.682</span>
  <span class="crosshair ch-r">AES-256-GCM · CHACHA20</span>
</div>

<!-- status strip -->
<div class="strip"><div class="wrap">
  <span class="live"><span class="dot"></span> server · all systems nominal</span>
  <span class="right mono"><span><b id="liveAgents">42</b> agents online</span><span>4 protocols</span><span>uptime <b>312d</b></span><span>v2.4.1</span></span>
</div></div>

<!-- nav -->
<nav><div class="wrap">
  <a class="brand" href="#top">
    <img src="/privycs.png" alt="Privycs">
    <b>Privycs</b><span class="tag">SERVER</span>
  </a>
  <div class="nav-links">
    <a href="#platform">Platform</a>
    <a href="#mesh">Mesh</a>
    <a href="#architecture">Architecture</a>
    <a href="#compare">Compare</a>
    <a href="/docs/overview">Docs</a>
    <a href="/blog">Blog</a>
  </div>
  <div class="nav-cta">
    <button class="theme-tgl" aria-label="Toggle light/dark" @click="toggleTheme" v-html="light ? SUN : MOON"></button>
    
    <a class="nav-switch" href="/app"><span class="teal">◆</span> Client app <span class="ar">↗</span></a>
    <a class="btn btn-ghost" href="https://github.com/hoep/privycs" target="_blank" rel="noopener"><svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 .5C5.7.5.5 5.7.5 12c0 5.1 3.3 9.4 7.9 10.9.6.1.8-.25.8-.56v-2c-3.2.7-3.9-1.5-3.9-1.5-.5-1.3-1.3-1.7-1.3-1.7-1-.7.1-.7.1-.7 1.2.1 1.8 1.2 1.8 1.2 1 1.8 2.7 1.3 3.4 1 .1-.8.4-1.3.7-1.6-2.6-.3-5.2-1.3-5.2-5.7 0-1.3.4-2.3 1.2-3.1-.1-.3-.5-1.5.1-3 0 0 1-.3 3.2 1.2a11 11 0 015.8 0c2.2-1.5 3.2-1.2 3.2-1.2.6 1.5.2 2.7.1 3 .8.8 1.2 1.8 1.2 3.1 0 4.4-2.7 5.4-5.2 5.7.4.3.8 1 .8 2.1v3.2c0 .3.2.7.8.5A11.5 11.5 0 0023.5 12C23.5 5.7 18.3.5 12 .5z"/></svg>GitHub</a>
    <a class="btn btn-primary" href="#deploy"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M13 6l6 6-6 6"/></svg>Deploy</a>
  </div>
</div></nav>

<!-- hero -->
<header class="hero" id="top">
  <canvas id="heroMesh"></canvas>
  <div class="wrap">
  <div class="hero-grid">
    <div class="hero-copy">
      <span class="kicker"><span class="br">[</span> <span class="num">00</span> <span class="sl">//</span> SELF-HOSTED VPN ORCHESTRATION <span class="br">]</span></span>
      <h1 class="h1">Every VPN protocol.<br>One server <span class="em" id="scramble" data-final="you actually own.">you actually own.</span></h1>
      <p class="hero-lead">Orchestrate WireGuard, AmneziaWG, OpenVPN and IPSec across every site from a single control plane — with <b>CrowdSec + Suricata</b> threat detection, multi-hop overlay routing and browser-based access. No cloud. No accounts. No telemetry.</p>
      <div class="hero-cta">
        <a class="btn btn-primary btn-lg" href="#deploy"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14M13 6l6 6-6 6"/></svg>Deploy your server</a>
        <a class="btn btn-ghost btn-lg" href="#platform"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6.5 7.5L10 12l-3.5 4.5M12.5 16.5H18"/></svg>Explore the platform</a>
      </div>
      <div class="hero-meta">
        <div><b>4</b>protocols, one plane</div>
        <div><b>1 min</b>setup per site</div>
        <div><b>0</b>cloud dependencies</div>
      </div>
    </div>

    <div class="hero-media reveal">
      <div class="console">
        <div class="scanline"></div>
        <div class="con-bar">
          <span class="tl2"><i></i><i></i><i></i></span>
          <span class="ttl">privycs · <b>gateway.console</b></span>
          <span class="uptime" id="conUptime">↑ 312d 04:17:09</span>
        </div>
        <div class="bootlog" id="bootlog"></div>
        <div class="con-body">
          <div class="agents" id="agents">
            <div class="agent"><span class="pmark" data-mark="wireguard"></span><span class="loc">fra-01 <small>Frankfurt</small></span><span class="lat" data-base="18">18 ms</span><span class="st"><span class="d"></span>online</span></div>
            <div class="agent"><span class="pmark" data-mark="amneziawg"></span><span class="loc">waw-03 <small>Warsaw</small></span><span class="lat" data-base="29">29 ms</span><span class="st"><span class="d"></span>online</span></div>
            <div class="agent conn" id="connRow"><span class="pmark" data-mark="openvpn"></span><span class="loc">nyc-02 <small>New York</small></span><span class="lat">—</span><span class="st"><span class="d"></span>connecting</span></div>
            <div class="agent warn"><span class="pmark" data-mark="ipsec"></span><span class="loc">sgp-01 <small>Singapore</small></span><span class="lat" data-base="141">141 ms</span><span class="st"><span class="d"></span>degraded</span></div>
          </div>
          <div class="con-split"></div>
          <div class="con-foot">
            <div class="spark">
              <div class="slabel"><span>INGRESS · 60s</span><span class="teal" id="sparkPeak">peak 3.1G</span></div>
              <svg viewBox="0 0 320 46" preserveAspectRatio="none"><defs><linearGradient id="sg" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="rgba(0,205,171,.35)"/><stop offset="1" stop-color="rgba(0,205,171,0)"/></linearGradient></defs><path id="sparkFill" fill="url(#sg)"></path><path id="sparkLine" fill="none" stroke="#00CDAB" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"></path></svg>
            </div>
            <div class="thru"><b id="thru">2.4 Gb/s</b><span>aggregate</span>
              <div class="meter" id="meter"></div>
            </div>
          </div>
          <div class="con-chips">
            <span class="c"><span class="pmark" data-mark="wireguard"></span>WireGuard</span>
            <span class="c"><span class="pmark" data-mark="amneziawg"></span>AmneziaWG</span>
            <span class="c"><span class="pmark" data-mark="openvpn"></span>OpenVPN</span>
            <span class="c"><span class="pmark" data-mark="ipsec"></span>IPSec</span>
          </div>
        </div>
      </div>
      <div class="float-badge"><span class="dot"></span>tunnel health · 99.98%</div>
      <div class="float-tag"><span class="teal">▍</span> wg-keepalive · <span class="teal">25s</span></div>
    </div>
  </div>
  </div>

  <!-- marquee -->
  <div class="marquee"><div class="marquee-track" id="mq"></div></div>
</header>

<!-- features -->
<section class="block" id="platform"><div class="wrap">
  <div class="sec-head reveal">
    <div class="l">
      <span class="kicker"><span class="br">[</span> <span class="num">01</span> <span class="sl">//</span> THE PLATFORM <span class="br">]</span></span>
      <h2 class="sec-h2">One control plane for every tunnel, every site, every policy.</h2>
    </div>
    <div class="r">06 capabilities<br><span class="v">server core</span></div>
  </div>
  <div class="feat" id="feat"></div>
</div></section>

<!-- global mesh -->
<section class="mesh-sec" id="mesh"><div class="wrap">
  <div class="sec-head reveal">
    <div class="l">
      <span class="kicker"><span class="br">[</span> <span class="num">02</span> <span class="sl">//</span> GLOBAL AGENT MESH <span class="br">]</span></span>
      <h2 class="sec-h2">Every site on one private mesh — that you run.</h2>
      <p class="sec-sub">Agents hold a persistent encrypted link to the gateway and route between each other on demand. Watch tunnels come up, fail over and rebalance in real time — no broker in the middle.</p>
    </div>
    <div class="r">nodes online<br><span class="v" id="meshCount">12 / 12</span></div>
  </div>
  <div class="globe reveal">
    <div class="sweep"></div>
    <span class="ghud gh-tl">MESH · OVERVIEW</span>
    <span class="ghud gh-tr">PROJ: EQUIRECTANGULAR</span>
    <span class="ghud gh-bl">REFRESH 1.0s</span>
    <span class="ghud gh-br" id="meshThru">↹ 2.4 Gb/s</span>
    <svg class="globe-svg" viewBox="0 0 1000 460" id="globeSvg"></svg>
  </div>
  <div class="mesh-legend">
    <span><b class="teal">●</b> online agent</span>
    <span><b style="color:#f5b942">●</b> degraded</span>
    <span><b class="teal">—</b> active tunnel</span>
    <span><b>↹</b> live throughput</span>
  </div>
</div></section>

<!-- architecture -->
<section class="arch" id="architecture"><div class="wrap">
  <div class="sec-head reveal"><div class="l">
    <span class="kicker"><span class="br">[</span> <span class="num">03</span> <span class="sl">//</span> ARCHITECTURE <span class="br">]</span></span>
    <h2 class="sec-h2">One Server = a central Gateway commanding many Agents.</h2>
    <p class="sec-sub">The Gateway pushes configuration down an encrypted TLS WebSocket; lightweight Site Agents enforce it locally and stream metrics back up. No inbound ports, no cloud broker.</p>
  </div></div>
  <div class="hub reveal"><svg class="hub-svg" viewBox="0 0 1000 480"><line x1="500" y1="240" x2="175" y2="100" stroke="rgba(0,205,171,.26)" stroke-width="1.5" stroke-dasharray="2 7"/><circle r="3.2" fill="#00CDAB"><animateMotion dur="2.6s" repeatCount="indefinite" path="M500,240 L175,100"/></circle><circle r="2.6" fill="#16E0BE"><animateMotion dur="3.2s" begin="1s" repeatCount="indefinite" path="M175,100 L500,240"/></circle><line x1="500" y1="240" x2="825" y2="100" stroke="rgba(0,205,171,.26)" stroke-width="1.5" stroke-dasharray="2 7"/><circle r="3.2" fill="#00CDAB"><animateMotion dur="2.9s" repeatCount="indefinite" path="M500,240 L825,100"/></circle><circle r="2.6" fill="#16E0BE"><animateMotion dur="3.5s" begin="1s" repeatCount="indefinite" path="M825,100 L500,240"/></circle><line x1="500" y1="240" x2="175" y2="380" stroke="rgba(0,205,171,.26)" stroke-width="1.5" stroke-dasharray="2 7"/><circle r="3.2" fill="#00CDAB"><animateMotion dur="3.2s" repeatCount="indefinite" path="M500,240 L175,380"/></circle><circle r="2.6" fill="#16E0BE"><animateMotion dur="3.8s" begin="1s" repeatCount="indefinite" path="M175,380 L500,240"/></circle><line x1="500" y1="240" x2="825" y2="380" stroke="rgba(0,205,171,.26)" stroke-width="1.5" stroke-dasharray="2 7"/><circle r="3.2" fill="#00CDAB"><animateMotion dur="3.5s" repeatCount="indefinite" path="M500,240 L825,380"/></circle><circle r="2.6" fill="#16E0BE"><animateMotion dur="4.1s" begin="1s" repeatCount="indefinite" path="M825,380 L500,240"/></circle><g><rect class="chip" x="311.5" y="161" width="52" height="18" rx="5"/><text class="chiptxt" x="337.5" y="173.5" text-anchor="middle" font-size="9">TLS·WS</text></g><g><rect class="chip" x="636.5" y="161" width="52" height="18" rx="5"/><text class="chiptxt" x="662.5" y="173.5" text-anchor="middle" font-size="9">TLS·WS</text></g><g><rect class="chip" x="311.5" y="301" width="52" height="18" rx="5"/><text class="chiptxt" x="337.5" y="313.5" text-anchor="middle" font-size="9">TLS·WS</text></g><g><rect class="chip" x="636.5" y="301" width="52" height="18" rx="5"/><text class="chiptxt" x="662.5" y="313.5" text-anchor="middle" font-size="9">TLS·WS</text></g><g><rect class="node" x="109" y="70" width="132" height="60" rx="13"/><rect x="125" y="83" width="22" height="16" rx="2" fill="none" stroke="var(--teal)" stroke-width="1.3" opacity=".8"/><line x1="130" y1="91" x2="142" y2="91" stroke="var(--teal)" stroke-width="1.3" opacity=".8"/><text class="t1" x="183" y="96" text-anchor="middle" font-size="13" font-weight="600">Site Agent</text><text x="183" y="113" text-anchor="middle" font-size="10">fra-01</text></g><g><rect class="node" x="759" y="70" width="132" height="60" rx="13"/><rect x="775" y="83" width="22" height="16" rx="2" fill="none" stroke="var(--teal)" stroke-width="1.3" opacity=".8"/><line x1="780" y1="91" x2="792" y2="91" stroke="var(--teal)" stroke-width="1.3" opacity=".8"/><text class="t1" x="833" y="96" text-anchor="middle" font-size="13" font-weight="600">Site Agent</text><text x="833" y="113" text-anchor="middle" font-size="10">waw-03</text></g><g><rect class="node" x="109" y="350" width="132" height="60" rx="13"/><rect x="125" y="363" width="22" height="16" rx="2" fill="none" stroke="var(--teal)" stroke-width="1.3" opacity=".8"/><line x1="130" y1="371" x2="142" y2="371" stroke="var(--teal)" stroke-width="1.3" opacity=".8"/><text class="t1" x="183" y="376" text-anchor="middle" font-size="13" font-weight="600">Site Agent</text><text x="183" y="393" text-anchor="middle" font-size="10">nyc-02</text></g><g><rect class="node" x="759" y="350" width="132" height="60" rx="13"/><rect x="775" y="363" width="22" height="16" rx="2" fill="none" stroke="var(--teal)" stroke-width="1.3" opacity=".8"/><line x1="780" y1="371" x2="792" y2="371" stroke="var(--teal)" stroke-width="1.3" opacity=".8"/><text class="t1" x="833" y="376" text-anchor="middle" font-size="13" font-weight="600">Site Agent</text><text x="833" y="393" text-anchor="middle" font-size="10">sgp-01</text></g><circle cx="500" cy="240" r="78" fill="none" stroke="rgba(0,205,171,.25)" stroke-width="1"><animate attributeName="r" values="64;90;64" dur="4s" repeatCount="indefinite"/><animate attributeName="opacity" values=".5;0;.5" dur="4s" repeatCount="indefinite"/></circle><rect class="hub-core" x="408" y="190" width="184" height="100" rx="16"/><g transform="translate(500,222)"><rect x="-26" y="-10" width="52" height="11" rx="2" fill="none" stroke="var(--teal)" stroke-width="1.4"/><rect x="-26" y="3" width="52" height="11" rx="2" fill="none" stroke="var(--teal)" stroke-width="1.4"/><circle cx="-19" cy="-4.5" r="1.4" fill="var(--teal)"/><circle cx="-19" cy="8.5" r="1.4" fill="var(--teal)"/></g><text class="t1" x="500" y="266" text-anchor="middle" font-size="15" font-weight="700">Central Gateway</text><text x="500" y="282" text-anchor="middle" font-size="9.5">web · api · ws · postgres</text></svg>
    <div class="hub-legend"><span><b class="teal">↓</b> Config pushes down</span><span><b class="teal">↑</b> Metrics &amp; events flow up</span><span><b class="teal">⇄</b> Encrypted TLS WebSocket</span></div>
  </div>
  <div class="arch4 reveal">
<div class="layer"><div class="ln">1</div><div><h3>Central Gateway</h3><div class="chips"><span>Web UI</span><span>REST API</span><span>WebSocket Hub</span><span>PostgreSQL</span></div></div></div><div class="arch-flow"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14M6 13l6 6 6-6"/></svg></div><div class="layer"><div class="ln">2</div><div><h3>Encrypted Control Channel</h3><div class="chips"><span>TLS WebSocket</span><span>Auto-reconnect</span><span>Config ↓</span><span>Metrics / events ↑</span></div></div></div><div class="arch-flow"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14M6 13l6 6 6-6"/></svg></div><div class="layer"><div class="ln">3</div><div><h3>Lightweight Site Agents</h3><div class="chips"><span>Go binaries</span><span>Run on each VPN site</span><span>Manage services locally</span></div></div></div><div class="arch-flow"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14M6 13l6 6 6-6"/></svg></div><div class="layer"><div class="ln">4</div><div><h3>Local Network &amp; Security</h3><div class="chips"><span>WireGuard</span><span>AmneziaWG</span><span>OpenVPN</span><span>IPSec/IKEv2</span><span>iptables</span><span>CoreDNS</span><span>CrowdSec</span><span>Suricata</span></div></div></div>
  </div>
</div></section>

<!-- comparison -->
<section class="block" id="compare"><div class="wrap">
  <div class="sec-head reveal">
    <div class="l">
      <span class="kicker"><span class="br">[</span> <span class="num">04</span> <span class="sl">//</span> HOW IT COMPARES <span class="br">]</span></span>
      <h2 class="sec-h2">More protocols, more control, none of the cloud.</h2>
    </div>
    <div class="r">privycs vs.<br><span class="v">the field</span></div>
  </div>
  <div class="cmp-wrap reveal"><table class="cmp" id="cmp"></table></div>
  <p class="mono" style="font-size:12px;color:var(--fg-4);margin-top:16px">/ competitors shown as text labels — third-party marks omitted</p>
</div></section>

<!-- stats -->
<div class="stats reveal"><div class="wrap"><div class="stats-grid">
  <div class="stat"><span class="tick">/01</span><div class="v" data-count="4">0</div><div class="l">VPN protocols, one plane</div></div>
  <div class="stat"><span class="tick">/02</span><div class="v"><span data-count="1">0</span><span class="u"> min</span></div><div class="l">to onboard a new site</div></div>
  <div class="stat"><span class="tick">/03</span><div class="v"><span data-count="100">0</span><span class="u">%</span></div><div class="l">self-hosted &amp; open source</div></div>
  <div class="stat"><span class="tick">/04</span><div class="v" data-count="0">0</div><div class="l">cloud dependencies</div></div>
</div></div></div>

<!-- blog -->
<section class="blog" id="blog"><div class="wrap">
  <div class="sec-head reveal"><div class="l"><span class="kicker"><span class="br">[</span> <span class="num">05</span> <span class="sl">//</span> FROM THE BLOG <span class="br">]</span></span><h2 class="sec-h2">Deep dives from the Privycs engineering blog.</h2><p class="sec-sub">100+ articles on protocols, routing, threat detection, clients and self-hosting.</p></div><div class="r">latest writing<br><span class="v">/blog</span></div></div>
  <div class="blog-grid reveal" id="blogGrid"></div>
  <div class="blog-all"><a class="btn btn-ghost btn-lg" href="/blog">Read all 100+ articles →</a></div>
</div></section>

<!-- deploy CTA -->
<section class="cta" id="deploy"><div class="wrap">
  <div class="cta-inner reveal">
    <span class="kicker"><span class="br">[</span> <span class="num">06</span> <span class="sl">//</span> DEPLOY <span class="br">]</span></span>
    <h2 class="cta-h2">Bring up your server in a single line.</h2>
    <p class="cta-sub">Self-host the control plane on any Linux box, enroll your first agent with a one-liner, and push your first tunnel before the kettle boils.</p>
    <div class="term">
      <span class="pr">$</span>
      <span class="cmd" id="cmd">curl -sSL https://get.privycs.io <span class="pipe">|</span> sh</span>
      <button class="copy" id="copyBtn"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15V5a2 2 0 012-2h10"/></svg>copy</button>
    </div>
    <div class="cta-row">
      <a class="btn btn-primary btn-lg" href="/docs/overview">Read the admin guide</a>
      <a class="btn btn-ghost btn-lg" href="/docs/tech-architecture">Technical reference</a>
    </div>
  </div>
</div></section>

<!-- footer -->
<footer><div class="wrap">
  <div class="foot-grid">
    <div class="foot-brand">
      <a class="brand" href="#top"><img src="/privycs.png" alt="Privycs"><b>Privycs</b><span class="tag">SERVER</span></a>
      <p>Self-hosted, multi-protocol VPN orchestration. Your infrastructure, your keys, your rules.</p>
      <div class="foot-tag">Secure. Private. Simple.</div>
    </div>
    <div class="foot-col"><h5>Platform</h5><a href="#platform">Features</a><a href="#mesh">Agent mesh</a><a href="#architecture">Architecture</a><a href="#compare">Comparison</a></div>
    <div class="foot-col"><h5>Resources</h5><a href="/docs/overview">Admin guide</a><a href="/docs/tech-architecture">Technical guide</a><a href="/docs/api-authentication">API reference</a><a href="/blog">Engineering blog</a></div>
    <div class="foot-col"><h5>Project</h5><a href="https://github.com/hoep/privycs" target="_blank" rel="noopener">GitHub</a><a href="/ipv6-test">IPv6 leak test</a><a href="/docs/legal-notice">Legal notice</a><a href="/docs/privacy">Privacy policy</a></div>
  </div>
  <div class="foot-bottom">
    <span>© 2026 Privycs Maintainer — open source</span>
    <span class="foot-cross">On the move? <a href="/app">Privycs VPN client ↗</a></span>
    <span>built to be owned, not rented</span>
  </div>
</div></footer>



<div id="scrollProg"></div>
</div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
const light = ref(false)
const SUN = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><circle cx='12' cy='12' r='4'/><path d='M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.3 11.3l1.4 1.4M2 12h2m16 0h2M6.3 17.7l-1.4 1.4M19.1 4.9l-1.4 1.4'/></svg>"
const MOON = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><path d='M21 12.8A9 9 0 1111.2 3 7 7 0 0021 12.8z'/></svg>"
const THEME_KEY = 'privycs-theme-srv'
function toggleTheme(){ light.value = !light.value; try { localStorage.setItem(THEME_KEY, light.value ? 'light':'dark') } catch(e){} }
onMounted(() => {
  try { if (localStorage.getItem(THEME_KEY) === 'light') light.value = true } catch(e){}
  ;(function(){

const RM = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/* ---- protocol marks ---- */
const MARKS = {
  wireguard:'<svg viewBox="0 0 24 24" fill="#88171A"><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z"/></svg>',
  openvpn:'<svg viewBox="0 0 24 24" fill="#EA7E20"><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>',
  ipsec:'<svg viewBox="0 0 80 50" fill="#2563eb"><path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/></svg>',
  amneziawg:'<span class="awgmark"></span>'
};
document.querySelectorAll('.pmark[data-mark]').forEach(e=>e.innerHTML=MARKS[e.dataset.mark]);

/* ---- marquee ---- */
const MQ=[['amneziawg','AmneziaWG','DPI-resistant'],['wireguard','WireGuard','modern · fast'],['openvpn','OpenVPN','battle-tested'],['ipsec','IPSec / IKEv2','native · mobile']];
let mqHtml='';
for(let r=0;r<2;r++) MQ.forEach(([k,n,t])=>{mqHtml+=`<span class="mq-item"><span class="pmark">${MARKS[k]}</span>${n}<small>${t}</small></span>`;});
document.getElementById('mq').innerHTML=mqHtml;

/* ---- features ---- */
const IC={
  layers:'<path d="M12 3l9 5-9 5-9-5 9-5zM3 13l9 5 9-5M3 17l9 5 9-5"/>',
  eye:'<path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/><path d="M3 3l18 18"/>',
  shield:'<path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M9 12l2 2 4-4"/>',
  finger:'<path d="M12 11a3 3 0 016 0c0 4-1 6-2 8M6 8a8 8 0 0113 6M4 12a10 10 0 011-4M9 21c1.5-3 2-5 2-9"/>',
  window:'<rect x="3" y="4" width="18" height="15" rx="2"/><path d="M3 9h18M7 6.5h.01"/>',
  route:'<circle cx="6" cy="6" r="2.5"/><circle cx="18" cy="18" r="2.5"/><path d="M8.5 6H15a3 3 0 013 3v0a3 3 0 01-3 3H9a3 3 0 00-3 3v0a3 3 0 003 3h2.5"/>'
};
const FEATURES=[
  ['01','layers','Multi-protocol orchestration',['WireGuard','AmneziaWG','OpenVPN','IPSec/IKEv2'],'Run all four protocols side by side from one dashboard. <code>AmneziaWG</code> layers DPI-bypass obfuscation on top of WireGuard, so a blocked tunnel fails over without anyone noticing.'],
  ['02','eye','Privacy overlay routing',['network namespaces','multi-hop','no IP leak'],'Chain client traffic through external providers inside isolated Linux network namespaces. Traffic exits through the provider while the client\u2019s real IP is never exposed.'],
  ['03','shield','Built-in threat detection',['CrowdSec','Suricata','IDS / IPS'],'Deploy behavioral and signature-based intrusion prevention to any site with one click. Community blocklists and alerts stream straight back to the gateway.'],
  ['04','finger','Zero-trust device posture',['firewall','encryption','quarantine'],'Verify firewall, disk encryption, antivirus and installed software before a device connects. Non-compliant devices are warned or quarantined automatically.'],
  ['05','window','Browser-based access',['reverse proxy','wildcard TLS','clientless'],'Expose internal resources at <code>service.yourdomain.com</code> with automatic DNS and wildcard certificates. Reach them from any browser — no VPN client required.'],
  ['06','route','Domain-based routing',['geo-routing','per-domain exits','split'],'Steer traffic to different VPN exits by destination domain — streaming through one region, banking through another, everything else direct.']
];
document.getElementById('feat').innerHTML=FEATURES.map(([n,ic,t,tags,d])=>`
  <div class="feat-row reveal">
    <div class="feat-num"><span class="bk">[</span>${n}<span class="bk">]</span></div>
    <div class="feat-main">
      <h3><span class="ic"><svg viewBox="0 0 24 24" stroke-linecap="round" stroke-linejoin="round">${IC[ic]}</svg></span>${t}</h3>
      <div class="feat-tags">${tags.map(x=>`<span class="t">${x}</span>`).join('')}</div>
    </div>
    <div class="feat-desc">${d}</div>
  </div>`).join('');

/* ---- comparison ---- */
const COLS=['Privycs','Pangolin','Defguard','Netmaker','Tailscale'];
const ROWS=[
  ['AmneziaWG (DPI bypass)',1,0,0,0,0],
  ['OpenVPN + IPSec',1,0,0,0,0],
  ['Multi-hop overlay',1,0,0,0,0],
  ['CrowdSec + Suricata IDS',1,0,0,0,0],
  ['Device posture checks',1,0,0,0,'paid'],
  ['Browser-based access',1,'soft',0,0,0],
  ['Domain-based routing',1,0,0,0,0],
  ['Fully self-hosted',1,'soft','soft','soft',0]
];
const CK='<svg class="ck" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 13l4 4L19 7"/></svg>';
const CKS='<svg class="ck soft" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 13l4 4L19 7"/></svg>';
const XK='<svg class="xk" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>';
function cell(v){if(v===1)return CK;if(v==='soft')return CKS;if(v==='paid')return '<span class="paid">paid</span>';return XK;}
document.getElementById('cmp').innerHTML=`
  <thead><tr><th>Capability</th>${COLS.map((c,i)=>`<th class="c ${i===0?'us':''}">${c}</th>`).join('')}</tr></thead>
  <tbody>${ROWS.map(r=>`<tr><td class="feat-name">${r[0]}</td>${r.slice(1).map((v,i)=>`<td class="c ${i===0?'col-us':''}">${cell(v)}</td>`).join('')}</tr>`).join('')}</tbody>`;

/* ---- hero network mesh (canvas) ---- */
(function(){
  const cv=document.getElementById('heroMesh');if(!cv)return;
  const ctx=cv.getContext('2d');let W,H,DPR,nodes=[],raf,running=true;
  function size(){const h=cv.parentElement;DPR=Math.min(window.devicePixelRatio||1,2);
    W=h.offsetWidth;H=h.offsetHeight;cv.width=W*DPR;cv.height=H*DPR;ctx.setTransform(DPR,0,0,DPR,0,0);}
  function init(){const n=Math.min(64,Math.round(W*H/16000));nodes=[];
    for(let i=0;i<n;i++)nodes.push({x:Math.random()*W,y:Math.random()*H,vx:(Math.random()-.5)*.22,vy:(Math.random()-.5)*.22});}
  function frame(){ctx.clearRect(0,0,W,H);
    for(const p of nodes){p.x+=p.vx;p.y+=p.vy;if(p.x<0||p.x>W)p.vx*=-1;if(p.y<0||p.y>H)p.vy*=-1;}
    for(let i=0;i<nodes.length;i++){for(let j=i+1;j<nodes.length;j++){
      const a=nodes[i],b=nodes[j],dx=a.x-b.x,dy=a.y-b.y,d=Math.hypot(dx,dy);
      if(d<118){ctx.strokeStyle='rgba(0,205,171,'+(0.16*(1-d/118))+')';ctx.lineWidth=1;
        ctx.beginPath();ctx.moveTo(a.x,a.y);ctx.lineTo(b.x,b.y);ctx.stroke();}}}
    for(const p of nodes){ctx.fillStyle='rgba(0,205,171,.55)';ctx.beginPath();ctx.arc(p.x,p.y,1.4,0,7);ctx.fill();}
    if(running)raf=requestAnimationFrame(frame);}
  size();init();if(!RM)frame();else{ /* draw one static frame */ running=false;frame();}
  window.addEventListener('resize',()=>{cancelAnimationFrame(raf);size();init();if(!RM){running=true;frame();}else frame();});
  // pause when hero off-screen
  const hero=cv.parentElement;
  new IntersectionObserver(es=>{es.forEach(e=>{if(RM)return;
    if(e.isIntersecting&&!running){running=true;frame();}
    else if(!e.isIntersecting){running=false;cancelAnimationFrame(raf);}});},{threshold:0}).observe(hero);
})();

/* ---- headline scramble ---- */
(function(){
  if(RM)return;const el=document.getElementById('scramble');if(!el)return;
  const final=el.dataset.final,chars='█▓▒ABCDEFGHIJKLMNOPQRSTUVWXYZ#@%&/<>';let f=0;
  const id=setInterval(()=>{
    let out='';for(let i=0;i<final.length;i++){
      if(i<f||final[i]===' ')out+=final[i];
      else out+=chars[Math.floor(Math.random()*chars.length)];}
    el.textContent=out;f+=0.6;
    if(f>=final.length){clearInterval(id);el.innerHTML=final+'<span class="cur">▍</span>';}
  },42);
})();

/* ---- sparkline (streaming) ---- */
(function(){
  const N=30,line=document.getElementById('sparkLine'),fill=document.getElementById('sparkFill');
  const W=320,H=46,step=W/(N-1);let data=[];
  for(let i=0;i<N;i++)data.push(13+Math.sin(i/2.1)*7+Math.random()*12);
  function draw(){let d='M0,'+(H-data[0]).toFixed(1);
    for(let i=1;i<N;i++)d+=' L'+(i*step).toFixed(1)+','+(H-data[i]).toFixed(1);
    line.setAttribute('d',d);fill.setAttribute('d',d+` L${W},${H} L0,${H} Z`);}
  draw();
  if(!RM)setInterval(()=>{data.shift();data.push(12+Math.random()*26);draw();},1100);
})();

/* ---- live telemetry: throughput, meter, latency jitter, uptime ---- */
(function(){
  const thru=document.getElementById('thru'),meter=document.getElementById('meter'),
        meshThru=document.getElementById('meshThru'),liveAgents=document.getElementById('liveAgents');
  for(let i=0;i<7;i++){const b=document.createElement('i');b.style.height=(6+Math.random()*16)+'px';meter.appendChild(b);}
  const bars=[...meter.children];
  function tick(){const v=(2.1+Math.random()*0.9);
    thru.textContent=v.toFixed(1)+' Gb/s';if(meshThru)meshThru.textContent='↹ '+v.toFixed(1)+' Gb/s';
    bars.forEach(b=>b.style.height=(6+Math.random()*16)+'px');
    document.querySelectorAll('.lat[data-base]').forEach(l=>{const b=+l.dataset.base;
      l.textContent=Math.max(1,Math.round(b+(Math.random()-.5)*6))+' ms';});}
  if(!RM)setInterval(tick,1400);
  // uptime ticker
  const up=document.getElementById('conUptime');let s=312*86400+4*3600+17*60+9;
  function fmt(){const d=Math.floor(s/86400),h=Math.floor(s%86400/3600),m=Math.floor(s%3600/60),x=s%60;
    up.textContent='↑ '+d+'d '+String(h).padStart(2,'0')+':'+String(m).padStart(2,'0')+':'+String(x).padStart(2,'0');}
  fmt();if(!RM)setInterval(()=>{s++;fmt();},1000);
  if(!RM)setInterval(()=>{liveAgents.textContent=41+Math.floor(Math.random()*3);},3200);
})();

/* ---- boot log typing ---- */
(function(){
  const el=document.getElementById('bootlog');if(!el)return;
  const lines=['gateway: handshake ok','agents: 42 linked','suricata: rules synced','mesh: converged'];
  if(RM){el.innerHTML='<span class="ok">✓</span> mesh: converged';return;}
  let li=0,ci=0,cur='';
  function type(){if(li>=lines.length){li=0;}const t=lines[li];
    cur=t.slice(0,ci);el.innerHTML='<span class="ok">✓</span> '+cur+'<span class="bcur">▍</span>';
    ci++;if(ci>t.length){setTimeout(()=>{li++;ci=0;type();},1400);}else setTimeout(type,38);}
  type();
})();

/* ---- global mesh svg ---- */
(function(){
  const svg=document.getElementById('globeSvg');if(!svg)return;
  const NS='http://www.w3.org/2000/svg';
  const W=1000,H=460;
  // faint lon/lat grid
  let grid='';
  for(let i=1;i<8;i++){const x=i*W/8;grid+=`<line x1="${x}" y1="20" x2="${x}" y2="${H-20}" stroke="rgba(255,255,255,.04)"/>`;}
  for(let j=1;j<5;j++){const y=j*H/5;grid+=`<line x1="20" y1="${y}" x2="${W-20}" y2="${y}" stroke="rgba(255,255,255,.04)"/>`;}
  // nodes [x,y,code,state]
  const N=[[150,150,'sea-04',1],[265,170,'nyc-02',1],[360,330,'sao-05',1],[470,140,'lon-01',1],
    [535,165,'fra-01',1],[575,150,'waw-03',1],[545,355,'cpt-02',1],[640,205,'dxb-04',1],
    [705,225,'mum-06',2],[785,275,'sgp-01',1],[860,170,'tok-03',1],[885,355,'syd-07',1]];
  const hub=4; // fra-01
  const links=[[4,1],[4,3],[4,5],[4,7],[4,2],[1,2],[7,8],[8,9],[9,10],[3,2],[7,9],[9,11],[5,10]];
  let arcs='';
  links.forEach(([a,b],idx)=>{const A=N[a],B=N[b];
    const mx=(A[0]+B[0])/2,my=(A[1]+B[1])/2-Math.hypot(A[0]-B[0],A[1]-B[1])*0.18;
    const id='arc'+idx;
    arcs+=`<path id="${id}" d="M${A[0]},${A[1]} Q${mx},${my} ${B[0]},${B[1]}" fill="none" stroke="rgba(0,205,171,.22)" stroke-width="1.2"/>`;
    if(!RM&&idx%2===0)arcs+=`<circle r="2.4" fill="#16E0BE"><animateMotion dur="${(2.6+idx*0.4).toFixed(1)}s" repeatCount="indefinite"><mpath href="#${id}"/></animateMotion></circle>`;
  });
  let dots='';
  N.forEach(([x,y,code,st])=>{const col=st===2?'#f5b942':'#00CDAB';
    if(!RM)dots+=`<circle cx="${x}" cy="${y}" r="4" fill="none" stroke="${col}" stroke-width="1.4" class="node-pulse"/>`;
    dots+=`<circle cx="${x}" cy="${y}" r="3.4" fill="${col}"/>`;
    dots+=`<text x="${x+9}" y="${y+3.5}" font-family="'Fira Code',monospace" font-size="10" fill="rgba(157,178,189,.8)">${code}</text>`;});
  svg.innerHTML=grid+arcs+dots;
})();

/* ---- count up ---- */
function countUp(el){const target=+el.dataset.count;const dur=1100;const t0=performance.now();
  function tick(t){const p=Math.min((t-t0)/dur,1);const e=1-Math.pow(1-p,3);
    el.textContent=Math.round(target*e);if(p<1)requestAnimationFrame(tick);}requestAnimationFrame(tick);}

/* ---- reveal ---- */
const io=new IntersectionObserver((ents)=>{ents.forEach(en=>{if(en.isIntersecting){en.target.classList.add('in');
  en.target.querySelectorAll&&en.target.querySelectorAll('[data-count]').forEach(countUp);io.unobserve(en.target);}});},{threshold:.16});
document.querySelectorAll('.reveal').forEach(e=>io.observe(e));

/* ---- connecting -> online ---- */
setTimeout(()=>{const row=document.getElementById('connRow');if(!row)return;
  row.classList.remove('conn');row.querySelector('.lat').textContent='37 ms';
  row.querySelector('.lat').setAttribute('data-base','37');
  row.querySelector('.st').innerHTML='<span class="d"></span>online';},2800);

/* ---- copy ---- */
document.getElementById('copyBtn').addEventListener('click',function(){
  const txt='curl -sSL https://get.privycs.io | sh';navigator.clipboard&&navigator.clipboard.writeText(txt);
  const b=this;b.innerHTML='<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 13l4 4L19 7"/></svg>copied';
  setTimeout(()=>{b.innerHTML='<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15V5a2 2 0 012-2h10"/></svg>copy';},1600);
});



(function(){
  setTimeout(function(){document.querySelectorAll('.reveal:not(.in)').forEach(function(e){if(e.getBoundingClientRect().top<innerHeight*0.94)e.classList.add('in');});},500);
  if(window.matchMedia('(prefers-reduced-motion: reduce)').matches)return;
  var doc=document.documentElement,bar=document.getElementById('scrollProg');
  function prog(){var max=doc.scrollHeight-doc.clientHeight,y=doc.scrollTop||window.pageYOffset;bar.style.width=(max>0?(y/max*100):0).toFixed(2)+'%';}
  prog();addEventListener('scroll',prog,{passive:true});addEventListener('resize',prog);
  if(!window.matchMedia('(pointer:fine)').matches)return;
  var hero=document.querySelector('.hero');
  var vis=document.querySelector('.hero-media,.device-wrap');
  if(hero){
    var spot=document.createElement('div');spot.className='hero-spot';hero.appendChild(spot);
    hero.addEventListener('pointermove',function(e){
      var r=hero.getBoundingClientRect();
      spot.style.setProperty('--mx',(e.clientX-r.left)+'px');
      spot.style.setProperty('--my',(e.clientY-r.top)+'px');
      spot.style.opacity=1;
      if(vis){var v=vis.getBoundingClientRect(),dx=(e.clientX-(v.left+v.width/2))/v.width,dy=(e.clientY-(v.top+v.height/2))/v.height;
        vis.style.transition='transform .25s cubic-bezier(.2,.6,.2,1)';
        vis.style.transform='perspective(1100px) rotateY('+(dx*5).toFixed(2)+'deg) rotateX('+(-dy*5).toFixed(2)+'deg)';}
    });
    hero.addEventListener('pointerleave',function(){spot.style.opacity=0;if(vis)vis.style.transform='';});
  }
  document.querySelectorAll('.btn-primary').forEach(function(b){
    b.addEventListener('pointermove',function(e){var r=b.getBoundingClientRect();
      b.style.transform='translate('+((e.clientX-(r.left+r.width/2))/r.width*6).toFixed(1)+'px,'+((e.clientY-(r.top+r.height/2))/r.height*6).toFixed(1)+'px)';});
    b.addEventListener('pointerleave',function(){b.style.transform='';});
  });
})();



(function(){var P=[["multi-protocol-vpn","Architecture","5 min","Why Multi-Protocol Matters: WireGuard, OpenVPN and IPSec in One Platform","Run all three side by side — and manage them from a single dashboard."],["privacy-overlay-routing","Privacy","6 min","Privacy Overlay: How Multi-Hop VPN Routing Protects Your Identity","Clients exit through a commercial provider; the destination never sees your real IP. Network-namespace isolation, explained."],["crowdsec-suricata-integration","Security","5 min","Built-In Threat Detection: CrowdSec + Suricata From Your Dashboard","Deploy IDS/IPS on any site with one click — community blocklists and signature-based prevention."],["4-layer-routing","Architecture","12 min","The 4-Layer Routing System: Networks, Templates, Groups, Assignments","Define once, propagate automatically — how the 4-layer system kills combinatorial config explosion."],["multi-agent-architecture","Architecture","13 min","Scaling Beyond One Server: Multi-Agent Architecture over WebSocket","One gateway, many agents, persistent coordination — scaling VPN infra without a service mesh."],["post-quantum-crypto-vpn","Security","22 min","Post-Quantum Safety in a VPN: What It Means, and How Privycs Gets There","Harvest-now-decrypt-later is real. Reaching PQ safety today across WireGuard, IPSec and OpenVPN."],["ldap-ad-sync","Identity","8 min","LDAP and Active Directory Sync for Your VPN Platform","Directory-backed auth with no local passwords and no drift between directory and access list."],["data-retention-prometheus","Observability","7 min","Metrics That Scale: 4-Tier Aggregation, Retention and Prometheus","Automatic compression through a 4-tier pipeline and a native Prometheus endpoint for Grafana."],["encryption-at-rest","Security","13 min","Encryption at Rest: How Privycs Protects Every Key in Your Database","Every key under AES-256-GCM with a two-tier hierarchy that limits blast radius."]];var el=document.getElementById('blogGrid');if(!el)return;el.innerHTML=P.map(function(p){return '<a class="blog-card" href="/blog/'+p[0]+'"><div class="blog-meta"><span class="blog-cat">'+p[1]+'</span><span>'+p[2]+'</span></div><h3>'+p[3]+'</h3><p>'+p[4]+'</p><span class="blog-more">Read more →</span></a>';}).join('');})();

  })();
});
</script>

<style>
.pcx{min-height:100vh}
.pcx .pmark{display:inline-block;line-height:0}.pcx .pmark>svg,.pcx .pmark>.awgmark{display:block;width:100%;height:100%}.pcx .awgmark{--awgm:url("/img/amneziawg.svg");-webkit-mask:var(--awgm) center/contain no-repeat;mask:var(--awgm) center/contain no-repeat;background-color:#6366F1}.pcx{
  --teal:#00CDAB; --teal-2:#16E0BE; --teal-deep:#0F766E; --teal-700:#0c5f59;
  --ink:#070B0E; --ink-2:#0A1014; --surface:#0E161C; --surface-2:#121C24; --surface-3:#17242E;
  --line:rgba(255,255,255,.08); --line-2:rgba(255,255,255,.14); --line-teal:rgba(0,205,171,.28);
  --fg:#EAF1F3; --fg-2:#9DB2BD; --fg-3:#5C7280; --fg-4:#3C4E58;
  --mono:'Fira Code','SF Mono',ui-monospace,monospace;
  --sans:'Inter','Helvetica Neue',system-ui,sans-serif;
  --maxw:1240px;
}.pcx *{box-sizing:border-box}.pcx{scroll-behavior:smooth}.pcx{margin:0;background:var(--ink);color:var(--fg);font-family:var(--sans);-webkit-font-smoothing:antialiased;overflow-x:hidden}.pcx a{color:inherit;text-decoration:none}.pcx ::selection{background:rgba(0,205,171,.3);color:#fff}.pcx #heroMesh{position:absolute;inset:0;z-index:0;pointer-events:none;width:100%;height:100%}.pcx .bg-dots{position:fixed;inset:0;z-index:0;pointer-events:none;
  background-image:radial-gradient(rgba(255,255,255,.05) 1px,transparent 1px);
  background-size:42px 42px;mask-image:radial-gradient(ellipse 100% 70% at 50% 0%,#000 35%,transparent 78%)}.pcx .bg-bloom{position:fixed;z-index:0;pointer-events:none;filter:blur(90px);opacity:.55}.pcx .bloom-1{top:-220px;right:-120px;width:620px;height:620px;border-radius:50%;
  background:radial-gradient(circle,rgba(0,205,171,.34),transparent 64%)}.pcx .bloom-2{top:780px;left:-240px;width:680px;height:680px;border-radius:50%;
  background:radial-gradient(circle,rgba(15,118,110,.34),transparent 66%)}.pcx .grain{position:fixed;inset:0;z-index:1;pointer-events:none;opacity:.04;mix-blend-mode:overlay;
  background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='120' height='120'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='.9' numOctaves='2'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E")}.pcx .hud{position:fixed;inset:0;z-index:30;pointer-events:none}.pcx .hud .corner{position:absolute;width:24px;height:24px;border:1.5px solid var(--line-teal)}.pcx .hud .tl{top:16px;left:16px;border-right:0;border-bottom:0}.pcx .hud .tr{top:16px;right:16px;border-left:0;border-bottom:0}.pcx .hud .bl{bottom:16px;left:16px;border-right:0;border-top:0}.pcx .hud .br{bottom:16px;right:16px;border-left:0;border-top:0}.pcx .hud .crosshair{position:absolute;font-family:var(--mono);font-size:9.5px;letter-spacing:.12em;color:var(--fg-4)}.pcx .hud .ch-l{top:50%;left:18px;transform:translateY(-50%) rotate(180deg);writing-mode:vertical-rl}.pcx .hud .ch-r{top:50%;right:18px;transform:translateY(-50%);writing-mode:vertical-rl}.pcx .wrap{max-width:var(--maxw);margin:0 auto;padding:0 32px;position:relative;z-index:2}.pcx .mono{font-family:var(--mono)}.pcx .teal{color:var(--teal)}.pcx .kicker{font-family:var(--mono);font-size:12px;letter-spacing:.18em;text-transform:uppercase;color:var(--teal);display:inline-flex;align-items:center;gap:9px}.pcx .kicker .br{color:var(--fg-4)}.pcx .kicker .num{color:var(--teal-2)}.pcx .kicker .sl{color:var(--fg-4)}.pcx .strip{position:relative;z-index:5;border-bottom:1px solid var(--line);background:rgba(7,11,14,.6);backdrop-filter:blur(8px)}.pcx .strip .wrap{display:flex;justify-content:space-between;align-items:center;height:38px;font-family:var(--mono);font-size:11.5px;letter-spacing:.04em;color:var(--fg-3)}.pcx .strip .live{display:inline-flex;align-items:center;gap:8px;color:var(--fg-2)}.pcx .dot{width:7px;height:7px;border-radius:50%;background:var(--teal);box-shadow:0 0 0 0 rgba(0,205,171,.6);animation:pulse 2.4s infinite}@keyframes pulse{0%{box-shadow:0 0 0 0 rgba(0,205,171,.5)}70%{box-shadow:0 0 0 7px rgba(0,205,171,0)}100%{box-shadow:0 0 0 0 rgba(0,205,171,0)}}.pcx .strip .right span{margin-left:18px}.pcx .strip .right b{color:var(--fg-2);font-weight:500}.pcx nav{position:sticky;top:0;z-index:40;border-bottom:1px solid var(--line);background:rgba(7,11,14,.72);backdrop-filter:blur(14px)}.pcx nav .wrap{display:flex;align-items:center;justify-content:space-between;height:72px}.pcx .brand{display:flex;align-items:center;gap:12px}.pcx .brand img{width:36px;height:36px;border-radius:9px;box-shadow:0 0 0 1px var(--line-teal),0 6px 18px -6px rgba(0,205,171,.5)}.pcx .brand b{font-size:19px;font-weight:700;letter-spacing:-.01em}.pcx .brand .tag{font-family:var(--mono);font-size:10px;letter-spacing:.2em;color:var(--fg-3);border:1px solid var(--line);padding:2px 7px;border-radius:5px;margin-left:2px}.pcx .nav-links{display:flex;align-items:center;gap:6px}.pcx .nav-links a{font-size:14px;color:var(--fg-2);padding:9px 14px;border-radius:9px;transition:.2s;font-weight:450}.pcx .nav-links a:hover{color:var(--fg);background:rgba(255,255,255,.04)}.pcx .btn{display:inline-flex;align-items:center;gap:9px;font-family:var(--sans);font-weight:600;font-size:14px;border:0;cursor:pointer;border-radius:11px;transition:.2s;text-decoration:none}.pcx .btn svg{width:16px;height:16px}.pcx .btn-primary{background:var(--teal);color:#04231d;padding:11px 20px;box-shadow:0 10px 24px -10px rgba(0,205,171,.7)}.pcx .btn-primary:hover{background:var(--teal-2);transform:translateY(-1px);box-shadow:0 16px 30px -10px rgba(0,205,171,.8)}.pcx .btn-ghost{background:transparent;color:var(--fg);border:1px solid var(--line-2);padding:10px 19px}.pcx .btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}.pcx .btn-lg{font-size:15px;padding:14px 26px}.pcx .nav-cta{display:flex;align-items:center;gap:12px}.pcx .nav-switch{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;color:var(--fg-2);border:1px solid var(--line);border-radius:9px;padding:8px 12px;transition:.2s}.pcx .nav-switch:hover{border-color:var(--line-teal);color:var(--teal);background:rgba(0,205,171,.05)}.pcx .nav-switch .ar{color:var(--fg-4)}.pcx .foot-cross{color:var(--fg-3)}.pcx .foot-cross a{color:var(--teal)}.pcx .foot-cross a:hover{text-decoration:underline}.pcx .hero{position:relative;padding:84px 0 72px;overflow:hidden}.pcx .hero-grid{display:grid;grid-template-columns:1.05fr .95fr;gap:56px;align-items:center}.pcx .h1{font-size:clamp(40px,5.4vw,68px);line-height:1.02;letter-spacing:-.028em;font-weight:700;margin:26px 0 0}.pcx .h1 .em{position:relative;color:var(--teal);white-space:nowrap}.pcx .h1 .em .cur{color:var(--teal-2);animation:caret 1.05s steps(2) infinite}@keyframes caret{50%{opacity:0}}.pcx .hero-lead{font-size:19px;line-height:1.62;color:var(--fg-2);margin:26px 0 0;max-width:34em}.pcx .hero-lead b{color:var(--fg);font-weight:600}.pcx .hero-cta{display:flex;gap:14px;flex-wrap:wrap;margin-top:34px}.pcx .hero-meta{display:flex;gap:26px;flex-wrap:wrap;margin-top:30px;padding-top:26px;border-top:1px solid var(--line)}.pcx .hero-meta div{font-family:var(--mono);font-size:12.5px;color:var(--fg-3)}.pcx .hero-meta div b{display:block;font-size:21px;color:var(--fg);font-weight:600;letter-spacing:-.01em;margin-bottom:3px;font-family:var(--sans)}.pcx .console{position:relative;border:1px solid var(--line-2);border-radius:18px;background:linear-gradient(180deg,var(--surface),var(--ink-2));
  box-shadow:0 40px 90px -40px rgba(0,0,0,.9),0 0 0 1px rgba(0,205,171,.05),inset 0 1px 0 rgba(255,255,255,.04);overflow:hidden}.pcx .console::after{content:"";position:absolute;inset:0;border-radius:18px;pointer-events:none;
  background:linear-gradient(120deg,rgba(0,205,171,.08),transparent 40%)}.pcx .scanline{position:absolute;left:0;right:0;height:60px;z-index:2;pointer-events:none;
  background:linear-gradient(180deg,transparent,rgba(0,205,171,.07),transparent);animation:scan 5.5s linear infinite}@keyframes scan{0%{top:-60px}100%{top:100%}}.pcx .con-bar{display:flex;align-items:center;gap:8px;padding:13px 16px;border-bottom:1px solid var(--line);background:rgba(255,255,255,.015)}.pcx .con-bar .tl2{display:flex;gap:7px}.pcx .con-bar .tl2 i{width:11px;height:11px;border-radius:50%;background:var(--surface-3);display:block}.pcx .con-bar .ttl{font-family:var(--mono);font-size:12px;color:var(--fg-3);margin-left:8px}.pcx .con-bar .ttl b{color:var(--fg-2);font-weight:500}.pcx .con-bar .uptime{margin-left:auto;font-family:var(--mono);font-size:10.5px;color:var(--fg-4)}.pcx .bootlog{font-family:var(--mono);font-size:11px;color:var(--fg-3);padding:11px 16px;border-bottom:1px solid var(--line);min-height:34px;background:rgba(0,0,0,.18)}.pcx .bootlog .ok{color:var(--teal)}.pcx .bootlog .bcur{color:var(--teal-2);animation:caret 1.05s steps(2) infinite}.pcx .con-body{padding:18px;position:relative;z-index:1}.pcx .agents{display:flex;flex-direction:column;gap:2px;font-family:var(--mono);font-size:12.5px}.pcx .agent{display:grid;grid-template-columns:16px 1fr auto auto;align-items:center;gap:12px;padding:9px 10px;border-radius:8px;transition:background .3s}.pcx .agent:hover{background:rgba(255,255,255,.03)}.pcx .agent .pmark{width:16px;height:16px}.pcx .agent .loc{color:var(--fg);font-weight:500}.pcx .agent .loc small{color:var(--fg-3);font-weight:400;margin-left:8px}.pcx .agent .lat{color:var(--fg-3);font-size:11.5px;font-variant-numeric:tabular-nums}.pcx .agent .st{display:inline-flex;align-items:center;gap:7px;color:var(--teal);font-size:11.5px}.pcx .agent .st .d{width:6px;height:6px;border-radius:50%;background:var(--teal);box-shadow:0 0 8px var(--teal)}.pcx .agent.warn .st{color:#f5b942}.pcx .agent.warn .st .d{background:#f5b942;box-shadow:0 0 8px #f5b942}.pcx .agent.conn .st{color:var(--fg-3)}.pcx .agent.conn .st .d{background:var(--fg-3);box-shadow:none;animation:blink 1s steps(2) infinite}@keyframes blink{50%{opacity:.25}}.pcx .con-split{height:1px;background:var(--line);margin:14px 0}.pcx .con-foot{display:flex;align-items:flex-end;justify-content:space-between;gap:14px}.pcx .spark{flex:1}.pcx .spark .slabel{font-family:var(--mono);font-size:10px;color:var(--fg-4);letter-spacing:.1em;margin-bottom:4px;display:flex;justify-content:space-between}.pcx .spark svg{display:block;width:100%;height:46px}.pcx .thru{font-family:var(--mono);text-align:right}.pcx .thru b{display:block;font-size:18px;color:var(--fg);font-weight:600;font-variant-numeric:tabular-nums}.pcx .thru span{font-size:11px;color:var(--fg-3)}.pcx .meter{display:flex;align-items:flex-end;gap:3px;height:22px;margin-top:6px;justify-content:flex-end}.pcx .meter i{width:4px;background:var(--teal);border-radius:1px;opacity:.85;transition:height .4s ease}.pcx .con-chips{display:flex;gap:7px;margin-top:14px;flex-wrap:wrap}.pcx .con-chips .c{font-family:var(--mono);font-size:11px;color:var(--fg-2);border:1px solid var(--line);border-radius:6px;padding:5px 9px;display:inline-flex;align-items:center;gap:7px}.pcx .con-chips .c .pmark{width:14px;height:14px}.pcx .float-badge{position:absolute;right:-14px;bottom:38px;z-index:4;font-family:var(--mono);font-size:9px;color:var(--teal);
  background:rgba(10,16,20,.92);border:1px solid var(--line-teal);border-radius:7px;padding:3px 7px;
  box-shadow:0 16px 40px -18px rgba(0,0,0,.9);backdrop-filter:blur(6px);display:flex;align-items:center;gap:8px}.pcx .float-tag{position:absolute;left:-16px;top:64px;z-index:4;font-family:var(--mono);font-size:9px;color:var(--fg-2);
  background:rgba(10,16,20,.9);border:1px solid var(--line);border-radius:6px;padding:3px 6px;
  box-shadow:0 16px 40px -18px rgba(0,0,0,.9);letter-spacing:.06em}.pcx .float-tag .teal{color:var(--teal)}.pcx .float-badge .dot{width:5px;height:5px}.pcx .float-badge{gap:6px}.pcx .marquee{position:relative;z-index:2;border-top:1px solid var(--line);border-bottom:1px solid var(--line);
  padding:22px 0;margin-top:30px;overflow:hidden;mask-image:linear-gradient(90deg,transparent,#000 12%,#000 88%,transparent)}.pcx .marquee-track{display:flex;gap:54px;width:max-content;animation:scroll 28s linear infinite}.pcx .marquee:hover .marquee-track{animation-play-state:paused}@keyframes scroll{to{transform:translateX(-50%)}}.pcx .mq-item{display:flex;align-items:center;gap:14px;font-family:var(--mono);font-size:15px;color:var(--fg-2);white-space:nowrap}.pcx .mq-item .pmark{width:24px;height:24px}.pcx .mq-item small{color:var(--fg-4);font-size:11px;letter-spacing:.1em;text-transform:uppercase}.pcx section.block{position:relative;z-index:2;padding:104px 0}.pcx .sec-head{display:flex;align-items:flex-end;justify-content:space-between;gap:40px;margin-bottom:64px}.pcx .sec-head .l{max-width:640px}.pcx .sec-h2{font-size:clamp(30px,3.6vw,46px);line-height:1.08;letter-spacing:-.02em;font-weight:700;margin:18px 0 0}.pcx .sec-sub{font-size:17px;line-height:1.6;color:var(--fg-2);margin:18px 0 0}.pcx .sec-head .r{font-family:var(--mono);font-size:11px;color:var(--fg-3);text-align:right;white-space:nowrap;padding-bottom:6px;line-height:1.7}.pcx .sec-head .r .v{color:var(--teal)}.pcx .mesh-sec{position:relative;z-index:2;padding:104px 0;border-top:1px solid var(--line);overflow:hidden}.pcx .globe{position:relative;margin-top:50px;border:1px solid var(--line);border-radius:18px;background:
  radial-gradient(ellipse 70% 90% at 50% 50%,rgba(0,205,171,.06),transparent 70%),linear-gradient(180deg,rgba(14,22,28,.6),rgba(10,16,20,.6));
  overflow:hidden}.pcx .globe-svg{display:block;width:100%;height:auto}.pcx .globe .sweep{position:absolute;inset:0;pointer-events:none;
  background:conic-gradient(from 0deg at 50% 50%,transparent 0deg,rgba(0,205,171,.10) 26deg,transparent 52deg);
  animation:rot 9s linear infinite;mix-blend-mode:screen}@keyframes rot{to{transform:rotate(360deg)}}.pcx .globe .ghud{position:absolute;font-family:var(--mono);font-size:10px;letter-spacing:.1em;color:var(--fg-4)}.pcx .globe .gh-tl{top:14px;left:16px;color:var(--fg-3)}.pcx .globe .gh-tr{top:14px;right:16px}.pcx .globe .gh-bl{bottom:14px;left:16px}.pcx .globe .gh-br{bottom:14px;right:16px;color:var(--teal)}.pcx .node-pulse{transform-box:fill-box;transform-origin:center;animation:ping 2.6s ease-out infinite}@keyframes ping{0%{r:4;opacity:.7}70%{r:18;opacity:0}100%{opacity:0}}.pcx .mesh-legend{display:flex;gap:28px;flex-wrap:wrap;margin-top:26px;font-family:var(--mono);font-size:12px;color:var(--fg-3)}.pcx .mesh-legend b{color:var(--fg);font-weight:500}.pcx .feat{border-top:1px solid var(--line)}.pcx .feat-row{display:grid;grid-template-columns:80px 1.1fr 1fr;gap:40px;padding:38px 0;border-bottom:1px solid var(--line);align-items:start;transition:.4s}.pcx .feat-row:hover{background:linear-gradient(90deg,rgba(0,205,171,.04),transparent 70%)}.pcx .feat-num{font-family:var(--mono);font-size:13px;color:var(--teal);padding-top:6px;letter-spacing:.05em}.pcx .feat-num .bk{color:var(--fg-4)}.pcx .feat-main h3{font-size:25px;font-weight:600;letter-spacing:-.015em;margin:0;display:flex;align-items:center;gap:13px}.pcx .feat-main h3 .ic{width:30px;height:30px;color:var(--teal);flex:none}.pcx .feat-main h3 .ic svg{width:30px;height:30px;stroke-width:1.5;fill:none;stroke:currentColor}.pcx .feat-tags{display:flex;gap:8px;flex-wrap:wrap;margin-top:16px}.pcx .feat-tags .t{font-family:var(--mono);font-size:11px;color:var(--fg-3);border:1px solid var(--line);border-radius:6px;padding:4px 9px}.pcx .feat-desc{font-size:15.5px;line-height:1.66;color:var(--fg-2);padding-top:5px}.pcx .feat-desc code{font-family:var(--mono);font-size:13px;color:var(--teal);background:rgba(0,205,171,.08);padding:2px 6px;border-radius:5px}.pcx .arch{position:relative;z-index:2;padding:104px 0;border-top:1px solid var(--line);background:linear-gradient(180deg,transparent,rgba(0,205,171,.025))}.pcx .arch-stage{display:grid;grid-template-columns:1fr 1.3fr 1fr;gap:0;align-items:center;margin-top:54px;
  border:1px solid var(--line);border-radius:18px;background:rgba(14,22,28,.5);overflow:hidden}.pcx .arch-col{padding:38px 30px}.pcx .arch-col.mid{border-left:1px solid var(--line);border-right:1px solid var(--line);background:rgba(0,205,171,.03);position:relative}.pcx .arch-node{border:1px solid var(--line-2);border-radius:13px;padding:18px;background:var(--surface)}.pcx .arch-node .nh{display:flex;align-items:center;gap:11px;margin-bottom:10px}.pcx .arch-node .nh .ic{width:34px;height:34px;border-radius:9px;background:rgba(0,205,171,.12);color:var(--teal);display:flex;align-items:center;justify-content:center}.pcx .arch-node .nh .ic svg{width:19px;height:19px;stroke-width:1.7;fill:none;stroke:currentColor}.pcx .arch-node .nh b{font-size:16px;font-weight:600}.pcx .arch-node p{font-size:13px;line-height:1.55;color:var(--fg-2);margin:0}.pcx .arch-stack{display:flex;flex-direction:column;gap:12px}.pcx .arch-lbl{font-family:var(--mono);font-size:11px;letter-spacing:.16em;text-transform:uppercase;color:var(--fg-3);margin-bottom:16px}.pcx .wire{position:relative;height:64px;display:flex;align-items:center;justify-content:center}.pcx .wire svg{width:100%;height:64px;overflow:visible}.pcx .wire .lbl{position:absolute;top:-8px;left:50%;transform:translateX(-50%);font-family:var(--mono);font-size:10.5px;color:var(--teal);background:var(--ink);padding:0 8px;letter-spacing:.08em}.pcx .cmp-wrap{margin-top:50px;border:1px solid var(--line);border-radius:16px;overflow:hidden;background:rgba(14,22,28,.5)}.pcx table.cmp{width:100%;border-collapse:collapse;font-size:14px}.pcx table.cmp th,.pcx table.cmp td{padding:15px 18px;text-align:left}.pcx table.cmp thead th{font-family:var(--mono);font-size:11.5px;letter-spacing:.08em;text-transform:uppercase;color:var(--fg-3);font-weight:500;border-bottom:1px solid var(--line)}.pcx table.cmp thead th.us{color:var(--teal)}.pcx table.cmp tbody td{border-bottom:1px solid var(--line);color:var(--fg-2)}.pcx table.cmp tbody tr:last-child td{border-bottom:0}.pcx table.cmp tbody tr:hover td{background:rgba(255,255,255,.02)}.pcx table.cmp td.feat-name{color:var(--fg);font-weight:500}.pcx table.cmp td.c{text-align:center}.pcx .col-us{background:rgba(0,205,171,.05)}.pcx .ck{width:19px;height:19px;color:var(--teal);margin:0 auto;display:block}.pcx .ck.soft{color:rgba(0,205,171,.45)}.pcx .xk{width:15px;height:15px;color:var(--fg-4);margin:0 auto;display:block}.pcx .paid{font-family:var(--mono);font-size:11px;color:#f5b942}.pcx .stats{position:relative;z-index:2;border-top:1px solid var(--line);border-bottom:1px solid var(--line)}.pcx .stats-grid{display:grid;grid-template-columns:repeat(4,1fr)}.pcx .stat{padding:46px 30px;border-right:1px solid var(--line);position:relative}.pcx .stat:last-child{border-right:0}.pcx .stat .tick{position:absolute;top:0;left:30px;font-family:var(--mono);font-size:10px;color:var(--fg-4);letter-spacing:.1em}.pcx .stat .v{font-family:var(--mono);font-size:46px;font-weight:600;letter-spacing:-.02em;color:var(--fg);line-height:1;margin-top:14px;font-variant-numeric:tabular-nums}.pcx .stat .v .u{color:var(--teal);font-size:30px}.pcx .stat .l{font-size:13.5px;color:var(--fg-3);margin-top:12px}.pcx .cta{position:relative;z-index:2;padding:110px 0}.pcx .cta-inner{position:relative;border:1px solid var(--line-2);border-radius:22px;padding:64px 56px;overflow:hidden;
  background:linear-gradient(140deg,var(--surface),var(--ink-2));box-shadow:0 40px 100px -50px rgba(0,205,171,.4)}.pcx .cta-inner::before{content:"";position:absolute;top:-160px;right:-120px;width:480px;height:480px;border-radius:50%;
  background:radial-gradient(circle,rgba(0,205,171,.22),transparent 64%);filter:blur(40px);pointer-events:none}.pcx .cta-h2{font-size:clamp(30px,3.8vw,48px);line-height:1.06;letter-spacing:-.022em;font-weight:700;margin:18px 0 0;max-width:16em;position:relative}.pcx .cta-sub{font-size:17px;line-height:1.6;color:var(--fg-2);margin:20px 0 0;max-width:40em;position:relative}.pcx .term{position:relative;margin-top:34px;display:flex;align-items:center;gap:14px;font-family:var(--mono);font-size:14.5px;
  background:rgba(7,11,14,.7);border:1px solid var(--line-2);border-radius:12px;padding:16px 18px;max-width:560px}.pcx .term .pr{color:var(--teal)}.pcx .term .cmd{color:var(--fg);flex:1;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.pcx .term .cmd .pipe{color:var(--fg-3)}.pcx .copy{background:rgba(255,255,255,.05);border:1px solid var(--line);color:var(--fg-2);font-family:var(--mono);font-size:12px;
  padding:7px 12px;border-radius:8px;cursor:pointer;transition:.2s;display:inline-flex;align-items:center;gap:7px}.pcx .copy:hover{border-color:var(--line-teal);color:var(--teal)}.pcx .copy svg{width:13px;height:13px}.pcx .cta-row{display:flex;gap:14px;margin-top:30px;flex-wrap:wrap;position:relative}.pcx footer{position:relative;z-index:2;border-top:1px solid var(--line);padding:64px 0 40px;margin-top:20px}.pcx .foot-grid{display:grid;grid-template-columns:1.6fr 1fr 1fr 1fr;gap:40px}.pcx .foot-brand .brand{margin-bottom:18px}.pcx .foot-brand p{font-size:14px;color:var(--fg-3);line-height:1.6;max-width:26em}.pcx .foot-tag{font-family:var(--mono);font-size:12px;color:var(--teal);margin-top:14px;letter-spacing:.04em}.pcx .foot-col h5{font-family:var(--mono);font-size:11px;letter-spacing:.16em;text-transform:uppercase;color:var(--fg-3);margin:0 0 16px;font-weight:500}.pcx .foot-col a{display:block;font-size:14px;color:var(--fg-2);padding:6px 0;transition:.2s}.pcx .foot-col a:hover{color:var(--teal)}.pcx .blog{position:relative;z-index:2;padding:104px 0;border-top:1px solid var(--line)}.pcx .blog-grid{display:grid;grid-template-columns:repeat(3,1fr);gap:20px;margin-top:50px}.pcx .blog-card{display:flex;flex-direction:column;border:1px solid var(--line);border-radius:16px;background:rgba(14,22,28,.5);padding:24px;transition:.3s;text-decoration:none}.pcx .blog-card:hover{border-color:var(--line-teal);transform:translateY(-3px)}.pcx .blog-meta{display:flex;align-items:center;gap:10px;font-family:var(--mono);font-size:11px;color:var(--fg-3);margin-bottom:14px}.pcx .blog-cat{color:var(--teal);border:1px solid var(--line-teal);border-radius:5px;padding:2px 7px}.pcx .blog-card h3{font-size:17px;font-weight:600;line-height:1.32;letter-spacing:-.01em;margin:0 0 10px;color:var(--fg)}.pcx .blog-card p{font-size:13.5px;line-height:1.55;color:var(--fg-2);margin:0;flex:1}.pcx .blog-more{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;color:var(--teal);margin-top:16px}.pcx .blog-all{display:flex;justify-content:center;margin-top:44px}.pcx.light .blog-card{background:#fff}.pcx .foot-bottom{display:flex;justify-content:space-between;align-items:center;gap:20px;flex-wrap:wrap;margin-top:54px;padding-top:26px;border-top:1px solid var(--line);font-family:var(--mono);font-size:12px;color:var(--fg-4)}.pcx .reveal{opacity:0;transform:translateY(22px);transition:opacity .7s cubic-bezier(.2,.6,.2,1),transform .7s cubic-bezier(.2,.6,.2,1)}.pcx .reveal.in{opacity:1;transform:none}@media(prefers-reduced-motion:reduce){.pcx .reveal{opacity:1;transform:none;transition:none}.pcx .marquee-track,.pcx .dot,.pcx .scanline,.pcx .globe .sweep,.pcx .node-pulse,.pcx .h1 .em .cur,.pcx .bcur{animation:none}}@media(max-width:980px){.pcx .hero-grid{grid-template-columns:1fr;gap:44px}.pcx .feat-row{grid-template-columns:48px 1fr;gap:20px}.pcx .feat-desc{grid-column:1/-1;padding-left:68px}.pcx .arch-stage{grid-template-columns:1fr}.pcx .arch-col.mid{border-left:0;border-right:0;border-top:1px solid var(--line);border-bottom:1px solid var(--line)}.pcx .stats-grid{grid-template-columns:1fr 1fr}.pcx .stat:nth-child(2){border-right:0}.pcx .foot-grid{grid-template-columns:1fr 1fr}.pcx .nav-links{display:none}.pcx .sec-head{flex-direction:column;align-items:flex-start;gap:18px}.pcx .sec-head .r{text-align:left}.pcx .hud .crosshair{display:none}}@media(max-width:560px){.pcx .wrap{padding:0 20px}.pcx .strip .right span:nth-child(1){display:none}.pcx .stats-grid{grid-template-columns:1fr}.pcx .stat{border-right:0;border-bottom:1px solid var(--line)}.pcx .cta-inner{padding:40px 26px}.pcx .nav-cta .btn-ghost{display:none}}.pcx .theme-tgl{display:inline-flex;align-items:center;justify-content:center;width:38px;height:38px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-2);cursor:pointer;transition:.2s;flex:none}.pcx .theme-tgl:hover{border-color:var(--line-teal);color:var(--teal)}.pcx .theme-tgl svg{width:18px;height:18px}.pcx.light{--ink:#EDF3F2;--ink-2:#ffffff;--surface:#ffffff;--surface-2:#f2f7f6;--surface-3:#e7eeed;
  --line:rgba(12,38,36,.10);--line-2:rgba(12,38,36,.16);--line-teal:rgba(0,150,127,.34);
  --fg:#08191C;--fg-2:#44585E;--fg-3:#71848A;--fg-4:#A7B6B9;--teal-deep:#0a7d69;background:#EDF3F2}.pcx.light .kicker,.pcx.light .teal,.pcx.light .h1 .em,.pcx.light .h1 .em .cur,.pcx.light .eyebrow,.pcx.light .stat .v,.pcx.light .proto-t,.pcx.light .foot-tag,.pcx.light .foot-cross a{color:#0a8f78}.pcx.light .kicker .num{color:#08a085}.pcx.light .bloom-1{background:radial-gradient(circle,rgba(0,205,171,.18),transparent 64%)}.pcx.light .bloom-2{background:radial-gradient(circle,rgba(15,118,110,.14),transparent 66%)}.pcx.light .grain{opacity:.02}.pcx.light .bg-dots{background-image:radial-gradient(rgba(12,44,42,.07) 1px,transparent 1px)}.pcx.light .strip{background:rgba(255,255,255,.72)}.pcx.light nav{background:rgba(255,255,255,.8)}.pcx.light .nav-links a:hover{background:rgba(12,38,36,.05)}.pcx.light .btn-ghost:hover,.pcx.light .nav-switch:hover{background:rgba(0,205,171,.08)}.pcx.light .btn-primary{color:#04231d}.pcx.light .btn-ghost{color:#0a1a1e}.pcx.light .nav-links a{color:#44585E}.pcx.light .console{background:linear-gradient(180deg,#ffffff,#f3f8f7);box-shadow:0 30px 70px -34px rgba(12,44,42,.28),0 0 0 1px rgba(0,205,171,.06),inset 0 1px 0 rgba(255,255,255,.6)}.pcx.light .console::after{background:linear-gradient(120deg,rgba(0,205,171,.06),transparent 40%)}.pcx.light .con-bar{background:rgba(12,44,42,.02)}.pcx.light .con-bar .tl2 i{background:#d5dfde}.pcx.light .bootlog{background:rgba(12,44,42,.03)}.pcx.light .agent:hover{background:rgba(12,44,42,.04)}.pcx.light .scanline{background:linear-gradient(180deg,transparent,rgba(0,205,171,.1),transparent)}.pcx.light .arch-stage,.pcx.light .cmp-wrap,.pcx.light .globe{background:#ffffff}.pcx.light .arch-col.mid{background:rgba(0,205,171,.04)}.pcx.light .arch-node{background:#ffffff}.pcx.light table.cmp tbody tr:hover td{background:rgba(12,44,42,.025)}.pcx.light .feat-row:hover{background:linear-gradient(90deg,rgba(0,205,171,.06),transparent 70%)}.pcx.light .cta-inner{background:linear-gradient(140deg,#ffffff,#f1f7f6)}.pcx.light .term{background:#0b1418}.pcx.light .float-badge,.pcx.light .float-tag{background:rgba(255,255,255,.94);box-shadow:0 16px 40px -18px rgba(12,44,42,.28)}.pcx.light .float-tag{color:#44585E}.pcx.light .globe-svg line[stroke^="rgba(255"]{stroke:rgba(12,44,42,.06)}.pcx .float-badge,.pcx .float-tag{white-space:nowrap}.pcx .hub{margin-top:46px;border:1px solid var(--line);border-radius:18px;background:radial-gradient(ellipse 70% 90% at 50% 45%,rgba(0,205,171,.06),transparent 70%),rgba(14,22,28,.5);overflow:hidden}.pcx .hub-svg{display:block;width:100%;height:auto}.pcx .hub-svg .node{fill:var(--surface-2);stroke:var(--line-2);stroke-width:1}.pcx .hub-svg .hub-core{fill:var(--surface-3);stroke:var(--line-teal);stroke-width:1.5}.pcx .hub-svg text{fill:var(--fg-2);font-family:var(--mono)}.pcx .hub-svg .t1{fill:var(--fg);font-family:var(--sans)}.pcx .hub-svg .chip{fill:var(--ink)}.pcx .hub-svg .chiptxt{fill:var(--teal)}.pcx .hub-legend{display:flex;gap:26px;justify-content:center;flex-wrap:wrap;padding:4px 0 22px;font-family:var(--mono);font-size:12px;color:var(--fg-3)}.pcx .hub-legend .teal{color:var(--teal)}.pcx .arch4{margin-top:26px;display:flex;flex-direction:column;gap:4px}.pcx .layer{display:grid;grid-template-columns:50px 1fr;gap:18px;align-items:center;border:1px solid var(--line);border-radius:16px;background:rgba(14,22,28,.5);padding:20px 22px;transition:.3s}.pcx .layer:hover{border-color:var(--line-teal);background:rgba(0,205,171,.03)}.pcx .layer .ln{width:42px;height:42px;border-radius:12px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;font-family:var(--mono);font-weight:700;font-size:16px}.pcx .layer h3{font-size:17px;font-weight:600;margin:0 0 11px;color:var(--fg)}.pcx .layer .chips{display:flex;gap:8px;flex-wrap:wrap}.pcx .layer .chips span{font-family:var(--mono);font-size:12px;color:var(--fg-2);border:1px solid var(--line);border-radius:7px;padding:5px 10px}.pcx .arch-flow{display:flex;justify-content:center;color:var(--fg-4);padding:2px 0}.pcx .arch-flow svg{width:18px;height:18px}.pcx.light .hub,.pcx.light .layer{background:#fff}.pcx.light .layer:hover{background:rgba(0,205,171,.04)}.pcx.light .layer .chips span{background:#fff}.pcx.light .hub-svg .chip{fill:#fff}.pcx #scrollProg{position:fixed;top:0;left:0;height:2px;width:0;z-index:60;background:linear-gradient(90deg,var(--teal-deep),var(--teal),var(--teal-2));box-shadow:0 0 12px rgba(0,205,171,.7);transition:width .12s linear}.pcx .hero-spot{position:absolute;inset:0;z-index:1;pointer-events:none;opacity:0;transition:opacity .45s ease;background:radial-gradient(440px circle at var(--mx,50%) var(--my,28%),rgba(0,205,171,.12),transparent 60%);mix-blend-mode:screen}@media(prefers-reduced-motion:reduce){.pcx .hero-spot{display:none}}.pcx .theme-tgl{display:inline-flex;align-items:center;justify-content:center;width:38px;height:38px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-2);cursor:pointer;transition:.2s;flex:none}.pcx .theme-tgl:hover{border-color:var(--line-teal);color:var(--teal)}.pcx .theme-tgl svg{width:18px;height:18px}.pcx.light{--ink:#EDF3F2;--ink-2:#ffffff;--surface:#ffffff;--surface-2:#f2f7f6;--surface-3:#e7eeed;
  --line:rgba(12,38,36,.10);--line-2:rgba(12,38,36,.16);--line-teal:rgba(0,150,127,.34);
  --fg:#08191C;--fg-2:#44585E;--fg-3:#71848A;--fg-4:#A7B6B9;--teal-deep:#0a7d69;background:#EDF3F2}.pcx.light .kicker,.pcx.light .teal,.pcx.light .h1 .em,.pcx.light .h1 .em .cur,.pcx.light .eyebrow,.pcx.light .stat .v,.pcx.light .proto-t,.pcx.light .foot-tag,.pcx.light .foot-cross a{color:#0a8f78}.pcx.light .kicker .num{color:#08a085}.pcx.light .bloom-1{background:radial-gradient(circle,rgba(0,205,171,.18),transparent 64%)}.pcx.light .bloom-2{background:radial-gradient(circle,rgba(15,118,110,.14),transparent 66%)}.pcx.light .grain{opacity:.02}.pcx.light .bg-dots{background-image:radial-gradient(rgba(12,44,42,.07) 1px,transparent 1px)}.pcx.light .strip{background:rgba(255,255,255,.72)}.pcx.light nav{background:rgba(255,255,255,.8)}.pcx.light .nav-links a:hover{background:rgba(12,38,36,.05)}.pcx.light .btn-ghost:hover,.pcx.light .nav-switch:hover{background:rgba(0,205,171,.08)}.pcx.light .btn-primary{color:#04231d}.pcx.light .btn-ghost{color:#0a1a1e}.pcx.light .nav-links a{color:#44585E}.pcx.light .console{background:linear-gradient(180deg,#ffffff,#f3f8f7);box-shadow:0 30px 70px -34px rgba(12,44,42,.28),0 0 0 1px rgba(0,205,171,.06),inset 0 1px 0 rgba(255,255,255,.6)}.pcx.light .console::after{background:linear-gradient(120deg,rgba(0,205,171,.06),transparent 40%)}.pcx.light .con-bar{background:rgba(12,44,42,.02)}.pcx.light .con-bar .tl2 i{background:#d5dfde}.pcx.light .bootlog{background:rgba(12,44,42,.03)}.pcx.light .agent:hover{background:rgba(12,44,42,.04)}.pcx.light .scanline{background:linear-gradient(180deg,transparent,rgba(0,205,171,.1),transparent)}.pcx.light .arch-stage,.pcx.light .cmp-wrap,.pcx.light .globe{background:#ffffff}.pcx.light .arch-col.mid{background:rgba(0,205,171,.04)}.pcx.light .arch-node{background:#ffffff}.pcx.light table.cmp tbody tr:hover td{background:rgba(12,44,42,.025)}.pcx.light .feat-row:hover{background:linear-gradient(90deg,rgba(0,205,171,.06),transparent 70%)}.pcx.light .cta-inner{background:linear-gradient(140deg,#ffffff,#f1f7f6)}.pcx.light .term{background:#0b1418}.pcx.light .float-badge,.pcx.light .float-tag{background:rgba(255,255,255,.94);box-shadow:0 16px 40px -18px rgba(12,44,42,.28)}.pcx.light .float-tag{color:#44585E}.pcx.light .globe-svg line[stroke^="rgba(255"]{stroke:rgba(12,44,42,.06)}.pcx .float-badge,.pcx .float-tag{white-space:nowrap}.pcx .hub{margin-top:46px;border:1px solid var(--line);border-radius:18px;background:radial-gradient(ellipse 70% 90% at 50% 45%,rgba(0,205,171,.06),transparent 70%),rgba(14,22,28,.5);overflow:hidden}.pcx .hub-svg{display:block;width:100%;height:auto}.pcx .hub-svg .node{fill:var(--surface-2);stroke:var(--line-2);stroke-width:1}.pcx .hub-svg .hub-core{fill:var(--surface-3);stroke:var(--line-teal);stroke-width:1.5}.pcx .hub-svg text{fill:var(--fg-2);font-family:var(--mono)}.pcx .hub-svg .t1{fill:var(--fg);font-family:var(--sans)}.pcx .hub-svg .chip{fill:var(--ink)}.pcx .hub-svg .chiptxt{fill:var(--teal)}.pcx .hub-legend{display:flex;gap:26px;justify-content:center;flex-wrap:wrap;padding:4px 0 22px;font-family:var(--mono);font-size:12px;color:var(--fg-3)}.pcx .hub-legend .teal{color:var(--teal)}.pcx .arch4{margin-top:26px;display:flex;flex-direction:column;gap:4px}.pcx .layer{display:grid;grid-template-columns:50px 1fr;gap:18px;align-items:center;border:1px solid var(--line);border-radius:16px;background:rgba(14,22,28,.5);padding:20px 22px;transition:.3s}.pcx .layer:hover{border-color:var(--line-teal);background:rgba(0,205,171,.03)}.pcx .layer .ln{width:42px;height:42px;border-radius:12px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;font-family:var(--mono);font-weight:700;font-size:16px}.pcx .layer h3{font-size:17px;font-weight:600;margin:0 0 11px;color:var(--fg)}.pcx .layer .chips{display:flex;gap:8px;flex-wrap:wrap}.pcx .layer .chips span{font-family:var(--mono);font-size:12px;color:var(--fg-2);border:1px solid var(--line);border-radius:7px;padding:5px 10px}.pcx .arch-flow{display:flex;justify-content:center;color:var(--fg-4);padding:2px 0}.pcx .arch-flow svg{width:18px;height:18px}.pcx.light .hub,.pcx.light .layer{background:#fff}.pcx.light .layer:hover{background:rgba(0,205,171,.04)}.pcx.light .layer .chips span{background:#fff}.pcx.light .hub-svg .chip{fill:#fff}
</style>

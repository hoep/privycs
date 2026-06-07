<template>
<div class="pcx" :class="{ light }">
<div class="bg-dots"></div>
<div class="bg-bloom bloom-1"></div>
<div class="bg-bloom bloom-2"></div>
<div class="grain"></div>

<div class="hud">
  <span class="corner tl"></span><span class="corner tr"></span><span class="corner bl"></span><span class="corner br"></span>
  <span class="crosshair ch-l">CLIENT · 5 PLATFORMS</span>
  <span class="crosshair ch-r">NO ACCOUNT · NO TELEMETRY</span>
</div>

<div class="strip"><div class="wrap">
  <span class="live"><span class="dot"></span> client · connected · kill-switch armed</span>
  <span class="right mono"><span><b>4</b> protocols</span><span><b>5</b> platforms</span><span>0 accounts</span><span>v3.1</span></span>
</div></div>

<nav><div class="wrap">
  <a class="brand" href="#top"><img src="/privycs.png" alt="Privycs"><b>Privycs</b><span class="sub">VPN</span><span class="tag">CLIENT</span></a>
  <div class="nav-links">
    <a href="#features">Features</a>
    <a href="#automation">Automation</a>
    <a href="/blog">Blog</a>
    <a href="#platforms">Platforms</a>
    <a href="#compare">Compare</a>
    <a href="#get">Get the app</a>
  </div>
  <div class="nav-cta">
    <button class="theme-tgl" aria-label="Toggle light/dark" @click="toggleTheme" v-html="light ? SUN : MOON"></button>
    
    <a class="nav-switch" href="/"><span class="teal">◆</span> Server <span class="ar">↗</span></a>
    <a class="btn btn-ghost" href="https://github.com/hoep/privycs-vpn" target="_blank" rel="noopener"><svg viewBox="0 0 24 24" fill="currentColor"><path d="M12 .5C5.7.5.5 5.7.5 12c0 5.1 3.3 9.4 7.9 10.9.6.1.8-.25.8-.56v-2c-3.2.7-3.9-1.5-3.9-1.5-.5-1.3-1.3-1.7-1.3-1.7-1-.7.1-.7.1-.7 1.2.1 1.8 1.2 1.8 1.2 1 1.8 2.7 1.3 3.4 1 .1-.8.4-1.3.7-1.6-2.6-.3-5.2-1.3-5.2-5.7 0-1.3.4-2.3 1.2-3.1-.1-.3-.5-1.5.1-3 0 0 1-.3 3.2 1.2a11 11 0 015.8 0c2.2-1.5 3.2-1.2 3.2-1.2.6 1.5.2 2.7.1 3 .8.8 1.2 1.8 1.2 3.1 0 4.4-2.7 5.4-5.2 5.7.4.3.8 1 .8 2.1v3.2c0 .3.2.7.8.5A11.5 11.5 0 0023.5 12C23.5 5.7 18.3.5 12 .5z"/></svg>GitHub</a>
    <a class="btn btn-primary" href="#get"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4v12M7 11l5 5 5-5M5 20h14"/></svg>Get the app</a>
  </div>
</div></nav>

<header class="hero" id="top">
  <canvas id="heroMesh"></canvas>
  <div class="wrap"><div class="hero-grid">
    <div class="hero-copy">
      <span class="kicker"><span class="br">[</span> <span class="num">00</span> <span class="sl">//</span> MULTI-PROTOCOL VPN CLIENT <span class="br">]</span></span>
      <h1 class="h1">Every protocol. Every server.<br>One client <span class="em" id="scramble" data-final="that obeys you.">that obeys you.</span></h1>
      <p class="hero-lead">Bring a config from <b>any</b> provider or your own server — WireGuard, AmneziaWG, OpenVPN or IPSec — into one app, then add what no provider app gives you: <b>VPN pools</b>, fine-grained on-demand rules and <b>automatic failover</b>. No accounts. No tracking. No ads.</p>
      <div class="hero-cta">
        <a class="btn btn-primary btn-lg" href="#get"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4v12M7 11l5 5 5-5M5 20h14"/></svg>Get Privycs VPN</a>
        <a class="btn btn-ghost btn-lg" href="#automation"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2L4.5 13H11l-1 9 8.5-11H12l1-9z"/></svg>See the automation</a>
      </div>
      <div class="trust">
        <span><span class="c">✓</span> 4 protocols, 1 app</span>
        <span><span class="c">✓</span> any provider or server</span>
        <span><span class="c">✓</span> kill switch</span>
        <span><span class="c">✓</span> open source</span>
      </div>
    </div>

    <div class="device-wrap reveal">
      <div class="device-glow"></div>
      <div class="device">
        <div class="notch"></div>
        <div class="screen">
          <div class="scr-top"><span class="net">●●● Public Wi-Fi</span><span id="scrClock">21:04</span></div>
          <div class="scr-head"><img src="/privycs.png" alt=""><div><b>Privycs VPN</b><small>config · self-hosted · de-fra</small></div></div>
          <div class="ring-wrap">
            <div class="ring">
              <svg viewBox="0 0 148 148"><circle class="rc-track" cx="74" cy="74" r="64"/><circle class="rc-prog" cx="74" cy="74" r="64"/></svg>
              <div class="spin"></div>
              <div class="core">
                <svg class="sh" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M9 12l2 2 4-4"/></svg>
                <span class="pct mono">AES-256</span>
              </div>
            </div>
            <div class="scr-status">
              <div class="s1" id="scrStatus">Connected</div>
              <div class="s2" id="scrProto">AmneziaWG · auto-failover</div>
            </div>
          </div>
          <div class="scr-toast" id="scrToast"><span>⚠</span> DPI detected on WireGuard — failed over to AmneziaWG</div>
          <div class="scr-pool" id="scrPool">
            <div class="p" data-k="wireguard"><span class="pmark" data-mark="wireguard"></span><small>wg</small></div>
            <div class="p active" data-k="amneziawg"><span class="pmark" data-mark="amneziawg"></span><small>awg</small></div>
            <div class="p" data-k="openvpn"><span class="pmark" data-mark="openvpn"></span><small>ovpn</small></div>
            <div class="p" data-k="ipsec"><span class="pmark" data-mark="ipsec"></span><small>ipsec</small></div>
          </div>
          <div class="scr-meta"><span>↓ <b id="scrDn">12.4 MB/s</b></span><span>pool · 4 nodes</span><span>↑ <b id="scrUp">1.3 MB/s</b></span></div>
          <div class="scr-nav">
            <i class="on"><svg viewBox="0 0 24 24"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/></svg></i>
            <i><svg viewBox="0 0 24 24"><path d="M4 7l8-4 8 4-8 4-8-4zM4 7v6l8 4 8-4V7"/></svg></i>
            <i><svg viewBox="0 0 24 24"><path d="M10.5 6h9.75M3.75 6H7.5m3 12h9.75m-13.5 0H3.75m13.5-6H21M3.75 12H14"/></svg></i>
            <i><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="3"/><path d="M19 12a7 7 0 00-.1-1l2-1.5-2-3.5-2.4 1a7 7 0 00-1.7-1l-.4-2.5h-4l-.4 2.5a7 7 0 00-1.7 1l-2.4-1-2 3.5 2 1.5a7 7 0 000 2l-2 1.5 2 3.5 2.4-1a7 7 0 001.7 1l.4 2.5h4l.4-2.5a7 7 0 001.7-1l2.4 1 2-3.5-2-1.5a7 7 0 00.1-1z"/></svg></i>
          </div>
        </div>
      </div>
      <div class="float-badge"><span class="dot"></span>kill switch · armed</div>
      <div class="float-tag"><span class="teal">▍</span> on-demand · Public Wi-Fi</div>
    </div>
  </div></div>

  <div class="marquee"><div class="marquee-track" id="mq"></div></div>
</header>

<!-- config ingest -->
<section class="block" id="ingest"><div class="wrap">
  <div class="sec-head reveal">
    <div class="l">
      <span class="kicker"><span class="br">[</span> <span class="num">01</span> <span class="sl">//</span> CONFIG INGEST <span class="br">]</span></span>
      <h2 class="sec-h2">Bring any config. Privycs parses the rest.</h2>
      <p class="sec-sub">Scan a QR code, open a file or paste a token. Privycs reads standard config formats from any provider or your own server — nothing to register, no account to create.</p>
    </div>
    <div class="r">parser<br><span class="v" id="ingestState">idle</span></div>
  </div>
  <div class="code-grid">
    <div class="codecard reveal">
      <div class="cc-bar">
        <span class="tl2"><i></i><i></i><i></i></span>
        <span class="ttl">privycs · import <b>de-fra.wg0.conf</b></span>
        <span class="cc-fmt" id="ccFmt">WIREGUARD</span>
      </div>
      <pre class="code" id="ccCode"></pre>
      <div class="cc-foot"><span id="ccStat">reading…</span><span class="ok" id="ccOk"></span></div>
    </div>
    <div class="formats reveal">
      <div class="fmt"><span class="ext">.conf</span><span class="ft">WireGuard · AmneziaWG</span><span class="ckw"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 13l4 4L19 7"/></svg></span></div>
      <div class="fmt"><span class="ext">.ovpn</span><span class="ft">OpenVPN profile</span><span class="ckw"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 13l4 4L19 7"/></svg></span></div>
      <div class="fmt"><span class="ext">.sswan</span><span class="ft">strongSwan · IPSec/IKEv2</span><span class="ckw"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 13l4 4L19 7"/></svg></span></div>
      <div class="fmt"><span class="ext">.mobileconfig</span><span class="ft">Apple IKEv2 payload</span><span class="ckw"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 13l4 4L19 7"/></svg></span></div>
    </div>
  </div>
</div></section>

<!-- features -->
<section class="block" id="features"><div class="wrap">
  <div class="sec-head reveal">
    <div class="l">
      <span class="kicker"><span class="br">[</span> <span class="num">02</span> <span class="sl">//</span> THE FEATURES <span class="br">]</span></span>
      <h2 class="sec-h2">The power-user features no provider app gives you.</h2>
    </div>
    <div class="r">06 capabilities<br><span class="v">on any config</span></div>
  </div>
  <div class="feat" id="feat"></div>
</div></section>

<!-- automation showpiece -->
<section class="auto" id="automation"><div class="wrap">
  <div class="sec-head reveal">
    <div class="l">
      <span class="kicker"><span class="br">[</span> <span class="num">03</span> <span class="sl">//</span> AUTOMATION <span class="br">]</span></span>
      <h2 class="sec-h2">It connects, switches and recovers on its own.</h2>
      <p class="sec-sub">Define the policy once. Privycs watches every tunnel and reacts in real time — failing over when a protocol is blocked and rotating through a pool to spread load and identities.</p>
    </div>
    <div class="r">live policy<br><span class="v" id="autoState">healthy</span></div>
  </div>
  <div class="auto-grid">
    <div class="panel reveal">
      <div class="ph"><b>Automatic failover</b><span class="tag">priority chain</span></div>
      <div class="chain" id="chain">
        <div class="node" data-k="wireguard"><span class="pmark" data-mark="wireguard"></span><span class="nm">WireGuard<small>de-fra · :51820</small></span><span class="stt"><span class="d"></span><span class="lbl">standby</span></span></div>
        <div class="arrow"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14M6 13l6 6 6-6"/></svg></div>
        <div class="node" data-k="amneziawg"><span class="pmark" data-mark="amneziawg"></span><span class="nm">AmneziaWG<small>de-fra · obfuscated</small></span><span class="stt"><span class="d"></span><span class="lbl">standby</span></span></div>
        <div class="arrow"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14M6 13l6 6 6-6"/></svg></div>
        <div class="node" data-k="openvpn"><span class="pmark" data-mark="openvpn"></span><span class="nm">OpenVPN<small>nl-ams · tcp/443</small></span><span class="stt"><span class="d"></span><span class="lbl">standby</span></span></div>
      </div>
      <div class="pfoot"><span class="teal">▍</span> <span id="chainNote">monitoring · 4 health checks / s</span></div>
    </div>
    <div class="panel reveal">
      <div class="ph"><b>VPN pool · rotation</b><span class="tag">round-robin · 10m</span></div>
      <div class="pool" id="pool">
        <div class="ep active"><span class="ix"></span><span class="en">de-fra-01</span><span class="ld">load 18%</span></div>
        <div class="ep"><span class="ix"></span><span class="en">nl-ams-02</span><span class="ld">load 24%</span></div>
        <div class="ep"><span class="ix"></span><span class="en">se-sto-01</span><span class="ld">load 11%</span></div>
        <div class="ep"><span class="ix"></span><span class="en">ch-zrh-03</span><span class="ld">load 31%</span></div>
      </div>
      <div class="pfoot"><span class="teal">▍</span> next rotation in <span id="poolTimer">06:12</span> · pre-warmed</div>
    </div>
  </div>
</div></section>

<!-- on-demand rules -->
<section class="block" id="ondemand"><div class="wrap">
  <div class="sec-head reveal">
    <div class="l">
      <span class="kicker"><span class="br">[</span> <span class="num">04</span> <span class="sl">//</span> ON-DEMAND ENGINE <span class="br">]</span></span>
      <h2 class="sec-h2">Rules decide. Per network, per app, per packet.</h2>
      <p class="sec-sub">Privycs evaluates your rule table the moment the network changes — matching SSID, BSSID or network type and connecting through exactly the tunnel or pool you assigned. Split tunneling decides which apps ride it.</p>
    </div>
    <div class="r">current network<br><span class="v" id="odNet">Public Wi-Fi</span></div>
  </div>
  <div class="od-grid">
    <div class="rules reveal" id="rules">
      <div class="rh"><span>WHEN</span><span></span><span>THEN CONNECT</span></div>
      <div class="rule" data-net="Home-5G"><span class="when">SSID = <b>"Home-5G"</b></span><span class="arr">→</span><span class="then"><span class="off">trusted · no VPN</span></span></div>
      <div class="rule" data-net="Office"><span class="when">BSSID = <b>a4:…:9f</b> · office</span><span class="arr">→</span><span class="then">OpenVPN · corp <span class="badge">split</span></span></div>
      <div class="rule" data-net="Cellular"><span class="when">Network = <b>Cellular</b></span><span class="arr">→</span><span class="then">WireGuard · pool EU</span></div>
      <div class="rule" data-net="Public Wi-Fi"><span class="when">Network = <b>Public Wi-Fi</b></span><span class="arr">→</span><span class="then">AmneziaWG · pool EU <span class="badge">kill-switch</span></span></div>
      <div class="rule" data-net="Hotel"><span class="when">SSID matches <b>"*Hotel*"</b></span><span class="arr">→</span><span class="then">AmneziaWG · obfuscated</span></div>
    </div>
    <div class="split reveal">
      <div class="sh"><span>PER-APP ROUTING</span><span>split tunnel</span></div>
      <div class="app"><span class="ai"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 000 18M12 3a14 14 0 010 18"/></svg></span><span class="an">Browser<small>all web traffic</small></span><span class="tgl on">tunnel</span></div>
      <div class="app"><span class="ai"><svg viewBox="0 0 24 24"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 10h18M7 15h4"/></svg></span><span class="an">Banking<small>regional rules</small></span><span class="tgl off">direct</span></div>
      <div class="app"><span class="ai"><svg viewBox="0 0 24 24"><path d="M4 5h16v11H4zM2 20h20M9 9l4 1.5L9 12z"/></svg></span><span class="an">Streaming<small>geo-exit</small></span><span class="tgl on">pool US</span></div>
      <div class="app"><span class="ai"><svg viewBox="0 0 24 24"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 7l9 6 9-6"/></svg></span><span class="an">Email<small>always protected</small></span><span class="tgl on">tunnel</span></div>
      <div class="app"><span class="ai"><svg viewBox="0 0 24 24"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/></svg></span><span class="an">P2P client<small>leak-guarded</small></span><span class="tgl on">kill</span></div>
    </div>
  </div>
</div></section>

<!-- platforms -->
<section class="block" id="platforms"><div class="wrap">
  <div class="sec-head reveal">
    <div class="l">
      <span class="kicker"><span class="br">[</span> <span class="num">05</span> <span class="sl">//</span> PLATFORMS <span class="br">]</span></span>
      <h2 class="sec-h2">Same app, native everywhere.</h2>
    </div>
    <div class="r">build targets<br><span class="v">5 / 5</span></div>
  </div>
  <div class="plat-grid reveal" id="plats"></div>
</div></section>

<!-- comparison -->
<section class="block" id="compare" style="padding-top:0"><div class="wrap">
  <div class="sec-head reveal">
    <div class="l">
      <span class="kicker"><span class="br">[</span> <span class="num">06</span> <span class="sl">//</span> VS A PROVIDER APP <span class="br">]</span></span>
      <h2 class="sec-h2">Keep your VPN. Lose the limitations.</h2>
    </div>
  </div>
  <div class="cmp-wrap reveal"><table class="cmp" id="cmp"></table></div>
</div></section>

<!-- stats -->
<div class="stats reveal"><div class="wrap"><div class="stats-grid">
  <div class="stat"><span class="tick">/01</span><div class="v" data-count="4">0</div><div class="l">protocols in one app</div></div>
  <div class="stat"><span class="tick">/02</span><div class="v" data-count="5">0</div><div class="l">native platforms</div></div>
  <div class="stat"><span class="tick">/03</span><div class="v" data-count="0">0</div><div class="l">accounts required</div></div>
  <div class="stat"><span class="tick">/04</span><div class="v" data-count="0">0</div><div class="l">trackers · ads · telemetry</div></div>
</div></div></div>

<!-- blog -->
<section class="blog" id="blog"><div class="wrap">
  <div class="sec-head reveal"><div class="l"><span class="kicker"><span class="br">[</span> FROM THE BLOG <span class="br">]</span></span><h2 class="sec-h2">Deep dives from the Privycs engineering blog.</h2><p class="sec-sub">100+ articles on protocols, routing, threat detection, clients and self-hosting.</p></div><div class="r">latest writing<br><span class="v">/blog</span></div></div>
  <div class="blog-grid reveal" id="blogGridApp"></div>
  <div class="blog-all"><a class="btn btn-ghost btn-lg" href="/blog">Read all 100+ articles →</a></div>
</div></section>

<!-- get app CTA -->
<section class="cta" id="get"><div class="wrap">
  <div class="cta-inner reveal">
    <span class="kicker" style="justify-content:center"><span class="br">[</span> <span class="num">07</span> <span class="sl">//</span> GET THE APP <span class="br">]</span></span>
    <h2 class="cta-h2">One client. Every VPN. Your rules.</h2>
    <p class="cta-sub">Keep your provider — or your own server. Get the protocols, pools, on-demand automation and failover that turn it into something far more capable.</p>
    <div class="cta-plats">
      <a href="#"><svg viewBox="0 0 24 24"><path d="M12 2a10 10 0 00-3 19.5c.5.1.7-.2.7-.5v-2c-2.8.6-3.4-1.2-3.4-1.2-.5-1.2-1.1-1.5-1.1-1.5-.9-.6.1-.6.1-.6 1 .1 1.5 1 1.5 1 .9 1.5 2.3 1.1 2.9.8 0-.6.3-1.1.6-1.4-2.2-.2-4.6-1.1-4.6-5a4 4 0 011-2.7c-.1-.3-.4-1.3.1-2.6 0 0 .8-.3 2.7 1a9 9 0 015 0c1.9-1.3 2.7-1 2.7-1 .5 1.3.2 2.3.1 2.6a4 4 0 011 2.7c0 3.9-2.4 4.8-4.6 5 .3.3.6.9.6 1.8v2.7c0 .3.2.6.7.5A10 10 0 0012 2z"/></svg>Android</a>
      <a href="#"><svg viewBox="0 0 24 24"><path d="M16 2a4 4 0 01-1 3 4 4 0 01-3 1.4A4 4 0 0113 3a4.5 4.5 0 013-1zM19 17c-.5 1.2-.8 1.7-1.5 2.7-1 1.5-2.4 3.3-4.1 3.3-1.5 0-1.9-1-3.9-1s-2.5 1-3.9 1c-1.7 0-3-1.6-4-3.1C-.5 16-1 11.5 1.4 9c1-1.2 2.4-2 3.9-2 1.6 0 2.6 1 3.9 1 1.2 0 2-1 3.9-1 1.3 0 2.7.7 3.7 1.9-3.2 1.8-2.7 6.4 2.3 8.1z"/></svg>iOS</a>
      <a href="#"><svg viewBox="0 0 24 24"><path d="M3 5l8-1v8H3V5zm0 9h8v6l-8-1v-5zm9-10l9-1v9h-9V4zm0 9h9v9l-9-1v-8z" stroke="none" fill="currentColor"/></svg>Windows</a>
      <a href="#"><svg viewBox="0 0 24 24"><path d="M16 2a4 4 0 01-1 3 4 4 0 01-3 1.4A4 4 0 0113 3a4.5 4.5 0 013-1zM19 17c-.5 1.2-.8 1.7-1.5 2.7-1 1.5-2.4 3.3-4.1 3.3-1.5 0-1.9-1-3.9-1s-2.5 1-3.9 1c-1.7 0-3-1.6-4-3.1C-.5 16-1 11.5 1.4 9c1-1.2 2.4-2 3.9-2 1.6 0 2.6 1 3.9 1 1.2 0 2-1 3.9-1 1.3 0 2.7.7 3.7 1.9-3.2 1.8-2.7 6.4 2.3 8.1z"/></svg>macOS</a>
      <a href="#"><svg viewBox="0 0 24 24"><path d="M12 2c-1.5 0-2.5 1.5-2.5 3.5 0 1 .2 2 .2 2.8-.5.8-2.2 3-2.2 5.7 0 .8-.8 1.5-.8 2.5 0 1.5 1.5 2 1.5 3 0 .8-1 1-1 2 0 .8 1.5 1 4.8 1s4.8-.2 4.8-1c0-1-1-1.2-1-2 0-1 1.5-1.5 1.5-3 0-1-.8-1.7-.8-2.5 0-2.7-1.7-4.9-2.2-5.7 0-.8.2-1.8.2-2.8C14.5 3.5 13.5 2 12 2z"/></svg>Linux</a>
    </div>
    <div class="cta-note">no account · no card · <span class="teal">one-time purchase, never a subscription</span></div>
  </div>
</div></section>

<footer><div class="wrap">
  <div class="foot-grid">
    <div class="foot-brand">
      <a class="brand" href="#top"><img src="/privycs.png" alt="Privycs"><b>Privycs</b><span class="sub">VPN</span><span class="tag">CLIENT</span></a>
      <p>A multi-protocol VPN client for any provider or your own server. Pools, on-demand automation and failover — privacy by design.</p>
      <div class="foot-tag">Secure. Private. Simple.</div>
    </div>
    <div class="foot-col"><h5>App</h5><a href="#features">Features</a><a href="#automation">Automation</a><a href="#platforms">Platforms</a><a href="#compare">Compare</a></div>
    <div class="foot-col"><h5>Get it</h5><a href="/app/android">Android</a><a href="/app/ios">iOS</a><a href="/app/windows">Windows</a><a href="/app/pricing">Pricing</a></div>
    <div class="foot-col"><h5>Project</h5><a href="https://github.com/hoep/privycs-vpn" target="_blank" rel="noopener">GitHub</a><a href="/">Privycs Server</a><a href="/docs/legal-notice">Legal notice</a><a href="/docs/privacy">Privacy policy</a></div>
  </div>
  <div class="foot-bottom"><span>© 2026 Privycs Maintainer — open source</span><span class="foot-cross">Running infrastructure? <a href="/">Privycs Server ↗</a></span><span>your device · your keys · your rules</span></div>
</div></footer>



<div id="scrollProg"></div>
</div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
const light = ref(false)
const SUN = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><circle cx='12' cy='12' r='4'/><path d='M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.3 11.3l1.4 1.4M2 12h2m16 0h2M6.3 17.7l-1.4 1.4M19.1 4.9l-1.4 1.4'/></svg>"
const MOON = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><path d='M21 12.8A9 9 0 1111.2 3 7 7 0 0021 12.8z'/></svg>"
const THEME_KEY = 'privycs-theme-app'
function toggleTheme(){ light.value = !light.value; try { localStorage.setItem(THEME_KEY, light.value ? 'light' : 'dark') } catch(e){} }
onMounted(() => {
  try { if (localStorage.getItem(THEME_KEY) === 'light') light.value = true } catch(e){}
  ;(function(){

const RM = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const MARKS = {
  wireguard:'<svg viewBox="0 0 24 24" fill="#88171A"><path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956zM6.04 18.258c-.455.116-.895.286-1.359.438.227-1.532 2.021-2.943 3.539-2.782a3.91 3.91 0 0 0-.74 2.072c-.504.093-.98.155-1.44.272zM15.703 3.3c.448.017.898.01 1.347.02a2.324 2.324 0 0 1 .334.047 3.249 3.249 0 0 1-.34.434c-.16.15-.341.296-.573.069-.055-.055-.187-.042-.283-.044-.447-.005-.894-.02-1.34-.003a8.323 8.323 0 0 0-1.154.118c-.072.013-.178.25-.146.338.078.207.191.435.359.567.619.49 1.277.928 1.9 1.413.604.472 1.167.99 1.51 1.7.446.928.46 1.9.267 2.877-.322 1.63-1.147 2.98-2.483 3.962-.538.395-1.205.62-1.821.903-.543.25-1.1.465-1.644.712-.98.446-1.53 1.51-1.369 2.615.149 1.015 1.04 1.862 2.059 2.037 1.223.21 2.486-.586 2.785-1.83.336-1.397-.423-2.646-1.845-3.024l-.256-.066c.38-.17.708-.291 1.012-.458q.793-.437 1.558-.925c.15-.096.231-.096.36.014.977.846 1.56 1.898 1.724 3.187.27 2.135-.74 4.096-2.646 5.101-2.948 1.555-6.557-.215-7.208-3.484-.558-2.8 1.418-5.34 3.797-5.83 1.023-.211 1.958-.637 2.685-1.425.47-.508.697-.944.775-1.141a3.165 3.165 0 0 0 .217-1.158 2.71 2.71 0 0 0-.237-.992c-.248-.566-1.2-1.466-1.435-1.656l-2.24-1.754c-.079-.065-.168-.06-.36-.047-.23.016-.815.048-1.067-.018.204-.155.76-.38 1-.56-.726-.49-1.554-.314-2.315-.46.176-.328 1.046-.831 1.541-.888a7.323 7.323 0 0 0-.135-.822c-.03-.111-.154-.22-.263-.283-.262-.154-.541-.281-.843-.434a1.755 1.755 0 0 1 .906-.28 3.385 3.385 0 0 1 .908.088c.54.123.97.042 1.399-.324-.338-.136-.676-.26-1.003-.407a9.843 9.843 0 0 1-.942-.493c.85.118 1.671.437 2.54.32l.022-.118-2.018-.47c1.203-.11 2.323-.128 3.384.388.299.146.61.266.897.432.14.08.233.24.348.365.09.098.164.23.276.29.424.225.89.234 1.366.223l.01-.16c.479.15 1.017.702 1.017 1.105-.776 0-1.55-.003-2.325.004-.083 0-.165.061-.247.094.078.046.155.128.235.131z"/></svg>',
  openvpn:'<svg viewBox="0 0 24 24" fill="#EA7E20"><path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/></svg>',
  ipsec:'<svg viewBox="0 0 80 50" fill="#2563eb"><path fill-rule="evenodd" d="M79.54,8.91c-1.1-.81-2.12-.6-3.65-.16-.36,.08-.72,.16-1.08,.24-.74-.16-1.66-.69-2.25-1.08-1.27-.86-.51-1.24-.24-2.33,.15-.61,.06-1.38-.08-1.93-.04-.2-.08-.4-.12-.6-.29-.47-1.87-1.25-2.45-1.52-1.23-.58-2.54-1.06-4.09-1.36-3.82-.74-8.23,1.19-9.35,3.45-.35,.7-.64,1.76-.48,2.73,.74,4.55,3.54,4.87,5.78,7.66,2.15,2.68,4.61,5.4,5.86,8.95,2.3,6.53-2.01,12.33-5.82,15.05-1.98,1.41-4.36,2.8-7.26,3.25,.24,.82,.48,1.63,.72,2.45,.58,1.81,.38,3.89,.32,5.82,1.87-.12,3.72-.79,5.26-1.32,8.22-2.86,12.22-8.15,15.01-16.29,1.54-4.49,.79-10.31-1.12-13.84-.72-1.33-1.67-2.43-2.57-3.57-.71-.9-2.2-2.58-3.25-3.05-.07-.08-.13-.16-.2-.24,1.42,.05,2.84,.11,4.25,.16,1.89,.29,4.02-.19,5.38-.52,1.07-.26,1.56-.25,2.09-1-.04-.53-.32-.68-.64-.92Zm-19.98,15.13c-.98-4.36-4.77-6.5-7.83-8.83-.97-.74-1.68-2.07-2.33-3.13-.77-1.27-1.91-3.78-1.52-5.98,.19-1.08,.49-2.11,.68-3.05-4.1-.23-8.77-.95-12.6-.24-8.21,1.52-13.17,6.51-16.73,12.52-1.06,1.79-2.35,3.44-3.29,5.22-.91,1.72-1.41,3.71-2.13,5.5-1.95,4.87-3.9,9.65-8.19,12.4C4.03,39.46,2.35,40.84,0,40.85v9.11c5.58,.01,11.16,.03,16.73,.04-.03-.67-.05-1.34-.08-2.01,0-3.08,.5-5.5,1.52-7.62,2.44-5.06,4.85-7.49,9.51-10.31,.92-.56,1.96-.66,3.01-1.12,1.87-.83,5.35-1.18,7.91-.68,4.06,.79,7.2,2.33,9.79,4.57,.87,.75,1.57,1.72,2.45,2.45v.08c.01-.08,.03-.16,.04-.24,1.21,.55,3.34-.89,4.05-1.36,2.72-1.81,5.62-5.21,4.61-9.71Z"/></svg>',
  amneziawg:'<span class="awgmark"></span>'
};
document.querySelectorAll('.pmark[data-mark]').forEach(e=>e.innerHTML=MARKS[e.dataset.mark]);

/* marquee */
const MQ=[['amneziawg','AmneziaWG','DPI-resistant'],['wireguard','WireGuard','modern · fast'],['openvpn','OpenVPN','battle-tested'],['ipsec','IPSec / IKEv2','native · mobile']];
let mqHtml='';for(let r=0;r<2;r++)MQ.forEach(([k,n,t])=>{mqHtml+=`<span class="mq-item"><span class="pmark">${MARKS[k]}</span>${n}<small>${t}</small></span>`;});
document.getElementById('mq').innerHTML=mqHtml;

/* features */
const IC={
  layers:'<path d="M12 3l9 5-9 5-9-5 9-5zM3 13l9 5 9-5M3 17l9 5 9-5"/>',
  stack:'<rect x="3" y="4" width="18" height="5" rx="1.5"/><rect x="3" y="11" width="18" height="5" rx="1.5"/><path d="M7 6.5h.01M7 13.5h.01"/>',
  adjust:'<path d="M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M1 14h6M9 8h6M17 16h6"/>',
  refresh:'<path d="M3 12a9 9 0 0115-6.7L21 8M21 3v5h-5M21 12a9 9 0 01-15 6.7L3 16M3 21v-5h5"/>',
  shield:'<path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M15 9l-4 4-2-2"/>',
  eye:'<path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/><path d="M3 3l18 18"/>'
};
const FEATURES=[
  ['01','layers','Four protocols in one app',['WireGuard','AmneziaWG','OpenVPN','IPSec'],'Run all four side by side — even multiple configs of the same protocol on one connection. No more juggling four separate vendor apps.'],
  ['02','stack','VPN pools',['round-robin','pre-warm','per-pool split'],'Group many endpoints into a pool with rotation and policies. Spread usage, rotate identities and survive a dead node — automatically.'],
  ['03','adjust','Fine-grained on-demand',['per-SSID','per-BSSID','trusted nets'],'Per-network rules, network-type triggers and trusted-network exceptions, each pointing at its own connection or pool. Connect <code>exactly</code> when you want.'],
  ['04','refresh','Automatic failover',['health checks','DPI fallback','seamless'],'A protocol or endpoint goes unhealthy and Privycs fails over on its own — DPI-blocked WireGuard drops to AmneziaWG without you touching anything.'],
  ['05','shield','Kill switch',['leak-proof','IPv6','on reconnect'],'All traffic is blocked the instant a tunnel drops — no silent leaks while reconnecting or failing over.'],
  ['06','eye','Privacy by design',['no accounts','no telemetry','on-device'],'No analytics, no accounts, no ads. Configs and keys live in the app\u2019s private on-device storage. The app never phones home.']
];
document.getElementById('feat').innerHTML=FEATURES.map(([n,ic,t,tags,d])=>`
  <div class="feat-row reveal"><div class="feat-num"><span class="bk">[</span>${n}<span class="bk">]</span></div>
    <div class="feat-main"><h3><span class="ic"><svg viewBox="0 0 24 24" stroke-linecap="round" stroke-linejoin="round">${IC[ic]}</svg></span>${t}</h3>
      <div class="feat-tags">${tags.map(x=>`<span class="t">${x}</span>`).join('')}</div></div>
    <div class="feat-desc">${d}</div></div>`).join('');

/* platforms */
const PLATS=[['01','Android','closed beta'],['02','iOS','TestFlight'],['03','Windows','10 / 11'],['04','macOS','universal'],['05','Linux','GTK · tray']];
const PIC={
  Android:'<path d="M12 2a10 10 0 00-3 19.5c.5.1.7-.2.7-.5v-2c-2.8.6-3.4-1.2-3.4-1.2-.5-1.2-1.1-1.5-1.1-1.5-.9-.6.1-.6.1-.6 1 .1 1.5 1 1.5 1 .9 1.5 2.3 1.1 2.9.8 0-.6.3-1.1.6-1.4-2.2-.2-4.6-1.1-4.6-5a4 4 0 011-2.7c-.1-.3-.4-1.3.1-2.6 0 0 .8-.3 2.7 1a9 9 0 015 0c1.9-1.3 2.7-1 2.7-1 .5 1.3.2 2.3.1 2.6a4 4 0 011 2.7c0 3.9-2.4 4.8-4.6 5 .3.3.6.9.6 1.8v2.7c0 .3.2.6.7.5A10 10 0 0012 2z"/>',
  mac:'<path d="M16 2a4 4 0 01-1 3 4 4 0 01-3 1.4A4 4 0 0113 3a4.5 4.5 0 013-1zM19 17c-.5 1.2-.8 1.7-1.5 2.7-1 1.5-2.4 3.3-4.1 3.3-1.5 0-1.9-1-3.9-1s-2.5 1-3.9 1c-1.7 0-3-1.6-4-3.1C-.5 16-1 11.5 1.4 9c1-1.2 2.4-2 3.9-2 1.6 0 2.6 1 3.9 1 1.2 0 2-1 3.9-1 1.3 0 2.7.7 3.7 1.9-3.2 1.8-2.7 6.4 2.3 8.1z"/>',
  win:'<path d="M3 5l8-1v8H3V5zm0 9h8v6l-8-1v-5zm9-10l9-1v9h-9V4zm0 9h9v9l-9-1v-8z"/>',
  linux:'<path d="M12 2c-1.5 0-2.5 1.5-2.5 3.5 0 1 .2 2 .2 2.8-.5.8-2.2 3-2.2 5.7 0 .8-.8 1.5-.8 2.5 0 1.5 1.5 2 1.5 3 0 .8-1 1-1 2 0 .8 1.5 1 4.8 1s4.8-.2 4.8-1c0-1-1-1.2-1-2 0-1 1.5-1.5 1.5-3 0-1-.8-1.7-.8-2.5 0-2.7-1.7-4.9-2.2-5.7 0-.8.2-1.8.2-2.8C14.5 3.5 13.5 2 12 2z"/>'
};
function platIcon(n){if(n==='Android')return PIC.Android;if(n==='iOS'||n==='macOS')return PIC.mac;if(n==='Windows')return PIC.win;return PIC.linux;}
document.getElementById('plats').innerHTML=PLATS.map(([num,n,s])=>`
  <a href="/app/${n.toLowerCase()}" class="plat"><span class="num">/${num}</span><span class="pic"><svg viewBox="0 0 24 24" fill="${(n==='Android'||n==='iOS'||n==='macOS'||n==='Windows'||n==='Linux')?'currentColor':'none'}" stroke="none">${platIcon(n)}</svg></span><b>${n}</b><small>${s}</small></a>`).join('');

/* comparison */
const ROWS=[
  ['4 protocols + multi-config',1,0],['Any provider or your own server',1,0],
  ['VPN pools with rotation',1,0],['Fine-grained on-demand rules',1,0],
  ['Automatic protocol failover',1,0],['Kill switch + IPv6 leak guard',1,'half'],
  ['No accounts · no telemetry',1,0]
];
const CK='<svg class="ck" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M5 13l4 4L19 7"/></svg>';
const XK='<svg class="xk" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>';
const HF='<span class="mono" style="font-size:11px;color:var(--fg-3)">sometimes</span>';
function cell(v){return v===1?CK:v==='half'?HF:XK;}
document.getElementById('cmp').innerHTML=`
  <thead><tr><th>Capability</th><th class="them">Typical provider app</th><th class="us">Privycs VPN</th></tr></thead>
  <tbody>${ROWS.map(r=>`<tr><td class="feat-name">${r[0]}</td><td class="c">${cell(r[2])}</td><td class="c col-us">${cell(r[1])}</td></tr>`).join('')}</tbody>`;

/* hero mesh canvas */
(function(){
  const cv=document.getElementById('heroMesh');if(!cv)return;
  const ctx=cv.getContext('2d');let W,H,DPR,nodes=[],raf,running=true;
  function size(){const h=cv.parentElement;DPR=Math.min(window.devicePixelRatio||1,2);W=h.offsetWidth;H=h.offsetHeight;cv.width=W*DPR;cv.height=H*DPR;ctx.setTransform(DPR,0,0,DPR,0,0);}
  function init(){const n=Math.min(60,Math.round(W*H/16000));nodes=[];for(let i=0;i<n;i++)nodes.push({x:Math.random()*W,y:Math.random()*H,vx:(Math.random()-.5)*.22,vy:(Math.random()-.5)*.22});}
  function frame(){ctx.clearRect(0,0,W,H);for(const p of nodes){p.x+=p.vx;p.y+=p.vy;if(p.x<0||p.x>W)p.vx*=-1;if(p.y<0||p.y>H)p.vy*=-1;}
    for(let i=0;i<nodes.length;i++)for(let j=i+1;j<nodes.length;j++){const a=nodes[i],b=nodes[j],d=Math.hypot(a.x-b.x,a.y-b.y);
      if(d<118){ctx.strokeStyle='rgba(0,205,171,'+(0.16*(1-d/118))+')';ctx.lineWidth=1;ctx.beginPath();ctx.moveTo(a.x,a.y);ctx.lineTo(b.x,b.y);ctx.stroke();}}
    for(const p of nodes){ctx.fillStyle='rgba(0,205,171,.55)';ctx.beginPath();ctx.arc(p.x,p.y,1.4,0,7);ctx.fill();}
    if(running)raf=requestAnimationFrame(frame);}
  size();init();frame();if(RM)running=false;
  window.addEventListener('resize',()=>{cancelAnimationFrame(raf);size();init();if(!RM){running=true;frame();}else frame();});
  new IntersectionObserver(es=>{es.forEach(e=>{if(RM)return;if(e.isIntersecting&&!running){running=true;frame();}else if(!e.isIntersecting){running=false;cancelAnimationFrame(raf);}});},{threshold:0}).observe(cv.parentElement);
})();

/* scramble */
(function(){if(RM)return;const el=document.getElementById('scramble');if(!el)return;
  const final=el.dataset.final,chars='█▓▒ABCDEFGHIJKLMNOPQRSTUVWXYZ#@%&/<>';let f=0;
  const id=setInterval(()=>{let out='';for(let i=0;i<final.length;i++){out+=(i<f||final[i]===' ')?final[i]:chars[Math.floor(Math.random()*chars.length)];}
    el.textContent=out;f+=0.6;if(f>=final.length){clearInterval(id);el.innerHTML=final+'<span class="cur">▍</span>';}},42);
})();

/* device live: clock, throughput, failover toast + pool highlight */
(function(){
  const dn=document.getElementById('scrDn'),up=document.getElementById('scrUp'),clock=document.getElementById('scrClock');
  if(!RM)setInterval(()=>{dn.textContent=(8+Math.random()*9).toFixed(1)+' MB/s';up.textContent=(0.8+Math.random()*1.2).toFixed(1)+' MB/s';},1500);
  // failover demo on the phone
  const toast=document.getElementById('scrToast'),proto=document.getElementById('scrProto'),status=document.getElementById('scrStatus');
  const pool=[...document.querySelectorAll('#scrPool .p')];
  function setActive(k){pool.forEach(p=>{p.classList.toggle('active',p.dataset.k===k);});}
  if(!RM){let phase=0;setInterval(()=>{phase=(phase+1)%4;
    if(phase===1){pool.find(p=>p.dataset.k==='wireguard').classList.add('blocked');toast.classList.add('show');
      proto.textContent='AmneziaWG · auto-failover';setActive('amneziawg');}
    else if(phase===3){pool.forEach(p=>p.classList.remove('blocked'));toast.classList.remove('show');
      proto.textContent='WireGuard · primary';setActive('wireguard');}
  },3600);}
})();

/* automation: failover chain cycle + pool rotation */
(function(){
  const chain=[...document.querySelectorAll('#chain .node')];const note=document.getElementById('chainNote');
  const autoState=document.getElementById('autoState');
  function setChain(activeIdx,blockedIdx){chain.forEach((n,i)=>{n.classList.remove('active','blocked');
    const lbl=n.querySelector('.lbl');
    if(i===blockedIdx){n.classList.add('blocked');lbl.textContent='blocked';}
    else if(i===activeIdx){n.classList.add('active');lbl.textContent='active';}
    else lbl.textContent='standby';});}
  setChain(0,-1);
  if(!RM){let step=0;setInterval(()=>{step=(step+1)%4;
    if(step===0){setChain(0,-1);note.textContent='monitoring · 4 health checks / s';autoState.textContent='healthy';}
    if(step===1){setChain(1,0);note.textContent='WireGuard blocked → failover to AmneziaWG';autoState.textContent='failover';}
    if(step===2){setChain(1,0);note.textContent='AmneziaWG active · obfuscation on';autoState.textContent='mitigated';}
    if(step===3){setChain(2,-1);note.textContent='rebalanced to OpenVPN · tcp/443';autoState.textContent='healthy';}
  },2800);}
  // pool rotation
  const eps=[...document.querySelectorAll('#pool .ep')];let pi=0;
  if(!RM)setInterval(()=>{pi=(pi+1)%eps.length;eps.forEach((e,i)=>e.classList.toggle('active',i===pi));},2200);
  // pool timer
  const pt=document.getElementById('poolTimer');let s=372;
  if(!RM)setInterval(()=>{s=s>0?s-1:600;pt.textContent=String(Math.floor(s/60)).padStart(2,'0')+':'+String(s%60).padStart(2,'0');},1000);
})();

/* config ingest: line-by-line parse reveal */
(function(){
  const code=document.getElementById('ccCode');if(!code)return;
  const stat=document.getElementById('ccStat'),ok=document.getElementById('ccOk'),ist=document.getElementById('ingestState');
  const L=[
    '<span class="sec">[Interface]</span>',
    '<span class="key">PrivateKey</span> = <span class="mut">cOFk··········································=</span>',
    '<span class="key">Address</span>    = <span class="val">10.7.0.2/32</span>',
    '<span class="key">DNS</span>        = <span class="val">10.7.0.1</span>',
    '',
    '<span class="sec">[Peer]</span>',
    '<span class="key">PublicKey</span>  = <span class="mut">aF3k····························9Qd=</span>',
    '<span class="key">Endpoint</span>   = <span class="val">de-fra.privycs.net:51820</span>',
    '<span class="key">AllowedIPs</span> = <span class="val">0.0.0.0/0, ::/0</span>',
    '<span class="key">PersistentKeepalive</span> = <span class="val">25</span>'
  ];
  function run(){
    code.innerHTML='';if(ist)ist.textContent='parsing';if(ok)ok.textContent='';
    if(RM){code.innerHTML=L.join('\n');stat.textContent='parsed · 10 directives';ok.textContent='✓ ready';if(ist)ist.textContent='ready';return;}
    let i=0;stat.textContent='reading…';
    (function step(){
      if(i>=L.length){code.innerHTML=L.join('\n');stat.textContent='parsed · 10 directives · 2 peers keyed';ok.textContent='✓ ready to connect';if(ist)ist.textContent='ready';return;}
      code.innerHTML=L.slice(0,i+1).join('\n')+'<span class="cur">▍</span>';
      i++;setTimeout(step,150);
    })();
  }
  new IntersectionObserver((es,o)=>{es.forEach(e=>{if(e.isIntersecting){run();o.unobserve(e.target);}});},{threshold:.4}).observe(code);
})();

/* on-demand: live rule matching by current network */
(function(){
  const rules=[...document.querySelectorAll('#rules .rule')];const net=document.getElementById('odNet');if(!rules.length)return;
  const seq=['Public Wi-Fi','Cellular','Office','Hotel','Home-5G'];
  function apply(name){net.textContent=name;rules.forEach(r=>r.classList.toggle('match',r.dataset.net===name));}
  apply('Public Wi-Fi');
  rules.forEach(r=>r.addEventListener('mouseenter',()=>apply(r.dataset.net)));
  if(!RM){let i=0;setInterval(()=>{i=(i+1)%seq.length;apply(seq[i]);},2600);}
})();

/* count up */
function countUp(el){const target=+el.dataset.count;const dur=1100;const t0=performance.now();
  function tick(t){const p=Math.min((t-t0)/dur,1);const e=1-Math.pow(1-p,3);el.textContent=Math.round(target*e);if(p<1)requestAnimationFrame(tick);}requestAnimationFrame(tick);}
const io=new IntersectionObserver((es)=>{es.forEach(en=>{if(en.isIntersecting){en.target.classList.add('in');
  en.target.querySelectorAll&&en.target.querySelectorAll('[data-count]').forEach(countUp);io.unobserve(en.target);}});},{threshold:.16});
document.querySelectorAll('.reveal').forEach(e=>io.observe(e));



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



(function(){var P=[["connection-pools","Product","14 min","From 600 Configs to One Click: Connection Pools in the Desktop Client","A whole commercial archive collapsed into one virtual connection — rotation, pre-warm, three-layer recovery."],["desktop-vpn-client","Product","8 min","One App, Three Protocols: The Privycs Desktop VPN Client","Replace WireGuard, OpenVPN Connect and strongSwan with a single < 15 MB app."],["kill-switch-always-on","Security","12 min","Kill Switch and Always-On VPN: Preventing Traffic Leaks","iptables, pf, WFP, includeAllNetworks — how each platform blocks non-VPN traffic when the tunnel drops."],["nat-traversal","Networking","11 min","NAT Traversal Without a Public IP: Punching Through Firewalls","UDP hole punching, relay fallback, automatic credential rotation, zero manual port forwarding."],["split-tunnel","Product","12 min","Some Traffic Deserves to Skip the Tunnel: Per-Pool Split Tunnel","A few CIDRs plus a private-networks toggle, and AllowedIPs is rewritten as the complement of the bypass set."],["ios-dns-leaks","Networking","12 min","Solving iOS DNS Leaks: Why Your iPhone Ignores VPN DNS","Three independent DNS bypass mechanisms — how to defeat all three without breaking iMessage."]];var el=document.getElementById('blogGridApp');if(!el)return;el.innerHTML=P.map(function(p){return '<a class="blog-card" href="/blog/'+p[0]+'"><div class="blog-meta"><span class="blog-cat">'+p[1]+'</span><span>'+p[2]+'</span></div><h3>'+p[3]+'</h3><p>'+p[4]+'</p><span class="blog-more">Read more →</span></a>';}).join('');})();

  })();
});
</script>

<style>
.pcx{min-height:100vh}
.pcx .pmark{display:inline-block;line-height:0}.pcx .pmark>svg,.pcx .pmark>.awgmark{display:block;width:100%;height:100%}.pcx .awgmark{--awgm:url("/img/amneziawg.svg");-webkit-mask:var(--awgm) center/contain no-repeat;mask:var(--awgm) center/contain no-repeat;background-color:#6366F1}.pcx{
  --teal:#00CDAB; --teal-2:#16E0BE; --teal-deep:#0F766E;
  --danger:#EF4444; --warn:#f5b942;
  --ink:#070B0E; --ink-2:#0A1014; --surface:#0E161C; --surface-2:#121C24; --surface-3:#17242E;
  --line:rgba(255,255,255,.08); --line-2:rgba(255,255,255,.14); --line-teal:rgba(0,205,171,.28);
  --fg:#EAF1F3; --fg-2:#9DB2BD; --fg-3:#5C7280; --fg-4:#3C4E58;
  --mono:'Fira Code','SF Mono',ui-monospace,monospace;
  --sans:'Inter','Helvetica Neue',system-ui,sans-serif;
  --maxw:1240px;
}.pcx *{box-sizing:border-box}.pcx{scroll-behavior:smooth}.pcx{margin:0;background:var(--ink);color:var(--fg);font-family:var(--sans);-webkit-font-smoothing:antialiased;overflow-x:hidden}.pcx a{color:inherit;text-decoration:none}.pcx ::selection{background:rgba(0,205,171,.3);color:#fff}.pcx #heroMesh{position:absolute;inset:0;z-index:0;pointer-events:none;width:100%;height:100%}.pcx .bg-dots{position:fixed;inset:0;z-index:0;pointer-events:none;
  background-image:radial-gradient(rgba(255,255,255,.05) 1px,transparent 1px);
  background-size:42px 42px;mask-image:radial-gradient(ellipse 100% 70% at 50% 0%,#000 35%,transparent 78%)}.pcx .bg-bloom{position:fixed;z-index:0;pointer-events:none;filter:blur(90px);opacity:.55}.pcx .bloom-1{top:-220px;right:-120px;width:620px;height:620px;border-radius:50%;background:radial-gradient(circle,rgba(0,205,171,.34),transparent 64%)}.pcx .bloom-2{top:880px;left:-240px;width:680px;height:680px;border-radius:50%;background:radial-gradient(circle,rgba(15,118,110,.34),transparent 66%)}.pcx .grain{position:fixed;inset:0;z-index:1;pointer-events:none;opacity:.04;mix-blend-mode:overlay;
  background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='120' height='120'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='.9' numOctaves='2'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E")}.pcx .hud{position:fixed;inset:0;z-index:30;pointer-events:none}.pcx .hud .corner{position:absolute;width:24px;height:24px;border:1.5px solid var(--line-teal)}.pcx .hud .tl{top:16px;left:16px;border-right:0;border-bottom:0}.pcx .hud .tr{top:16px;right:16px;border-left:0;border-bottom:0}.pcx .hud .bl{bottom:16px;left:16px;border-right:0;border-top:0}.pcx .hud .br{bottom:16px;right:16px;border-left:0;border-top:0}.pcx .hud .crosshair{position:absolute;font-family:var(--mono);font-size:9.5px;letter-spacing:.12em;color:var(--fg-4)}.pcx .hud .ch-l{top:50%;left:18px;transform:translateY(-50%) rotate(180deg);writing-mode:vertical-rl}.pcx .hud .ch-r{top:50%;right:18px;transform:translateY(-50%);writing-mode:vertical-rl}.pcx .wrap{max-width:var(--maxw);margin:0 auto;padding:0 32px;position:relative;z-index:2}.pcx .mono{font-family:var(--mono)}.pcx .teal{color:var(--teal)}.pcx .kicker{font-family:var(--mono);font-size:12px;letter-spacing:.18em;text-transform:uppercase;color:var(--teal);display:inline-flex;align-items:center;gap:9px}.pcx .kicker .br{color:var(--fg-4)}.pcx .kicker .num{color:var(--teal-2)}.pcx .kicker .sl{color:var(--fg-4)}.pcx .strip{position:relative;z-index:5;border-bottom:1px solid var(--line);background:rgba(7,11,14,.6);backdrop-filter:blur(8px)}.pcx .strip .wrap{display:flex;justify-content:space-between;align-items:center;height:38px;font-family:var(--mono);font-size:11.5px;letter-spacing:.04em;color:var(--fg-3)}.pcx .strip .live{display:inline-flex;align-items:center;gap:8px;color:var(--fg-2)}.pcx .dot{width:7px;height:7px;border-radius:50%;background:var(--teal);box-shadow:0 0 0 0 rgba(0,205,171,.6);animation:pulse 2.4s infinite}@keyframes pulse{0%{box-shadow:0 0 0 0 rgba(0,205,171,.5)}70%{box-shadow:0 0 0 7px rgba(0,205,171,0)}100%{box-shadow:0 0 0 0 rgba(0,205,171,0)}}.pcx .strip .right span{margin-left:18px}.pcx .strip .right b{color:var(--fg-2);font-weight:500}.pcx nav{position:sticky;top:0;z-index:40;border-bottom:1px solid var(--line);background:rgba(7,11,14,.72);backdrop-filter:blur(14px)}.pcx nav .wrap{display:flex;align-items:center;justify-content:space-between;height:72px}.pcx .brand{display:flex;align-items:center;gap:12px}.pcx .brand img{width:36px;height:36px;border-radius:9px;box-shadow:0 0 0 1px var(--line-teal),0 6px 18px -6px rgba(0,205,171,.5)}.pcx .brand b{font-size:19px;font-weight:700;letter-spacing:-.01em}.pcx .brand .sub{color:var(--fg-3);font-weight:500;font-size:19px}.pcx .brand .tag{font-family:var(--mono);font-size:10px;letter-spacing:.2em;color:var(--fg-3);border:1px solid var(--line);padding:2px 7px;border-radius:5px;margin-left:2px}.pcx .nav-links{display:flex;align-items:center;gap:6px}.pcx .nav-links a{font-size:14px;color:var(--fg-2);padding:9px 14px;border-radius:9px;transition:.2s;font-weight:450}.pcx .nav-links a:hover{color:var(--fg);background:rgba(255,255,255,.04)}.pcx .btn{display:inline-flex;align-items:center;gap:9px;font-family:var(--sans);font-weight:600;font-size:14px;border:0;cursor:pointer;border-radius:11px;transition:.2s;text-decoration:none}.pcx .btn svg{width:16px;height:16px}.pcx .btn-primary{background:var(--teal);color:#04231d;padding:11px 20px;box-shadow:0 10px 24px -10px rgba(0,205,171,.7)}.pcx .btn-primary:hover{background:var(--teal-2);transform:translateY(-1px);box-shadow:0 16px 30px -10px rgba(0,205,171,.8)}.pcx .btn-ghost{background:transparent;color:var(--fg);border:1px solid var(--line-2);padding:10px 19px}.pcx .btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}.pcx .btn-lg{font-size:15px;padding:14px 26px}.pcx .nav-cta{display:flex;align-items:center;gap:12px}.pcx .hero{position:relative;padding:84px 0 64px;overflow:hidden}.pcx .hero-grid{display:grid;grid-template-columns:1.08fr .92fr;gap:48px;align-items:center}.pcx .h1{font-size:clamp(40px,5.4vw,66px);line-height:1.03;letter-spacing:-.028em;font-weight:700;margin:26px 0 0}.pcx .h1 .em{position:relative;color:var(--teal);white-space:nowrap}.pcx .h1 .em .cur{color:var(--teal-2);animation:caret 1.05s steps(2) infinite}@keyframes caret{50%{opacity:0}}.pcx .hero-lead{font-size:19px;line-height:1.62;color:var(--fg-2);margin:26px 0 0;max-width:35em}.pcx .hero-lead b{color:var(--fg);font-weight:600}.pcx .hero-cta{display:flex;gap:14px;flex-wrap:wrap;margin-top:32px}.pcx .trust{display:flex;flex-wrap:wrap;gap:9px 18px;margin-top:26px;padding-top:24px;border-top:1px solid var(--line)}.pcx .trust span{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;color:var(--fg-3)}.pcx .trust span .c{color:var(--teal)}.pcx .device-wrap{position:relative;display:flex;justify-content:center}.pcx .device-glow{position:absolute;inset:-30px;background:radial-gradient(ellipse 60% 70% at 60% 40%,rgba(0,205,171,.22),transparent 70%);filter:blur(36px);pointer-events:none}.pcx .device{position:relative;width:298px;border-radius:42px;border:1px solid var(--line-2);background:linear-gradient(180deg,#0e171e,#090f13);padding:11px;
  box-shadow:0 50px 100px -40px rgba(0,0,0,.95),0 0 0 1px rgba(0,205,171,.05),inset 0 1px 0 rgba(255,255,255,.05)}.pcx .notch{position:absolute;top:18px;left:50%;transform:translateX(-50%);width:96px;height:7px;border-radius:9px;background:#05090c;z-index:3}.pcx .screen{border-radius:32px;background:radial-gradient(ellipse 90% 60% at 50% 0%,rgba(0,205,171,.06),transparent 60%),linear-gradient(180deg,#0c141a,#0a1014);overflow:hidden;border:1px solid var(--line)}.pcx .scr-top{display:flex;align-items:center;justify-content:space-between;padding:30px 18px 12px;font-family:var(--mono);font-size:10px;color:var(--fg-3)}.pcx .scr-top .net{display:flex;align-items:center;gap:6px;color:var(--fg-2)}.pcx .scr-head{display:flex;align-items:center;gap:10px;padding:4px 18px 14px}.pcx .scr-head img{width:26px;height:26px;border-radius:7px}.pcx .scr-head b{font-size:13px;font-weight:600}.pcx .scr-head small{display:block;font-family:var(--mono);font-size:9.5px;color:var(--fg-3)}.pcx .ring-wrap{display:flex;flex-direction:column;align-items:center;padding:10px 0 4px}.pcx .ring{position:relative;width:148px;height:148px}.pcx .ring svg{width:148px;height:148px;transform:rotate(-90deg)}.pcx .ring .rc-track{fill:none;stroke:rgba(255,255,255,.06);stroke-width:6}.pcx .ring .rc-prog{fill:none;stroke:var(--teal);stroke-width:6;stroke-linecap:round;stroke-dasharray:402;stroke-dashoffset:90;filter:drop-shadow(0 0 6px rgba(0,205,171,.6))}.pcx .ring .spin{position:absolute;inset:0;border-radius:50%;border:1px solid transparent;border-top-color:rgba(0,205,171,.5);animation:rot 3.2s linear infinite}@keyframes rot{to{transform:rotate(360deg)}}.pcx .ring .core{position:absolute;inset:0;display:flex;flex-direction:column;align-items:center;justify-content:center}.pcx .ring .core svg.sh{width:38px;height:38px;color:var(--teal);transform:none}.pcx .ring .core .pct{font-family:var(--mono);font-size:10px;color:var(--fg-3);margin-top:3px}.pcx .scr-status{text-align:center;margin-top:8px}.pcx .scr-status .s1{font-size:16px;font-weight:600;color:var(--fg)}.pcx .scr-status .s2{font-family:var(--mono);font-size:10.5px;color:var(--teal);margin-top:2px}.pcx .scr-toast{margin:12px 16px 0;display:flex;align-items:center;gap:8px;font-family:var(--mono);font-size:10px;color:var(--warn);
  background:rgba(245,185,66,.08);border:1px solid rgba(245,185,66,.25);border-radius:9px;padding:8px 10px;opacity:0;transition:opacity .4s,transform .4s;transform:translateY(6px)}.pcx .scr-toast.show{opacity:1;transform:none}.pcx .scr-pool{display:grid;grid-template-columns:repeat(4,1fr);gap:7px;padding:14px 16px 6px}.pcx .scr-pool .p{display:flex;flex-direction:column;align-items:center;gap:5px;padding:9px 4px;border:1px solid var(--line);border-radius:10px;transition:.3s;position:relative}.pcx .scr-pool .p .pmark{width:18px;height:18px;opacity:.7;transition:.3s}.pcx .scr-pool .p small{font-family:var(--mono);font-size:8px;color:var(--fg-4)}.pcx .scr-pool .p.active{border-color:var(--line-teal);background:rgba(0,205,171,.08)}.pcx .scr-pool .p.active .pmark{opacity:1}.pcx .scr-pool .p.active small{color:var(--teal)}.pcx .scr-pool .p.blocked{border-color:rgba(239,68,68,.3);background:rgba(239,68,68,.06)}.pcx .scr-pool .p.blocked .pmark{opacity:.4;filter:grayscale(1)}.pcx .scr-pool .p.blocked small{color:var(--danger)}.pcx .scr-meta{display:flex;justify-content:space-between;padding:8px 18px 0;font-family:var(--mono);font-size:9.5px;color:var(--fg-3)}.pcx .scr-meta b{color:var(--fg-2);font-weight:500}.pcx .scr-nav{display:flex;justify-content:space-around;padding:14px 0 16px;margin-top:10px;border-top:1px solid var(--line)}.pcx .scr-nav i{width:20px;height:20px;color:var(--fg-4)}.pcx .scr-nav i.on{color:var(--teal)}.pcx .scr-nav i svg{width:20px;height:20px;fill:none;stroke:currentColor;stroke-width:1.7}.pcx .float-badge{position:absolute;right:-18px;top:120px;z-index:4;font-family:var(--mono);font-size:9px;color:var(--teal);
  background:rgba(10,16,20,.92);border:1px solid var(--line-teal);border-radius:7px;padding:3px 7px;box-shadow:0 16px 40px -18px rgba(0,0,0,.9);backdrop-filter:blur(6px);display:flex;align-items:center;gap:8px}.pcx .float-tag{position:absolute;left:-22px;bottom:90px;z-index:4;font-family:var(--mono);font-size:9px;color:var(--fg-2);
  background:rgba(10,16,20,.9);border:1px solid var(--line);border-radius:6px;padding:3px 6px;box-shadow:0 16px 40px -18px rgba(0,0,0,.9);letter-spacing:.04em}.pcx .float-tag .teal{color:var(--teal)}.pcx .float-badge .dot{width:5px;height:5px}.pcx .float-badge{gap:6px}.pcx .marquee{position:relative;z-index:2;border-top:1px solid var(--line);border-bottom:1px solid var(--line);padding:22px 0;margin-top:34px;overflow:hidden;mask-image:linear-gradient(90deg,transparent,#000 12%,#000 88%,transparent)}.pcx .marquee-track{display:flex;gap:54px;width:max-content;animation:scroll 28s linear infinite}.pcx .marquee:hover .marquee-track{animation-play-state:paused}@keyframes scroll{to{transform:translateX(-50%)}}.pcx .mq-item{display:flex;align-items:center;gap:14px;font-family:var(--mono);font-size:15px;color:var(--fg-2);white-space:nowrap}.pcx .mq-item .pmark{width:24px;height:24px}.pcx .mq-item small{color:var(--fg-4);font-size:11px;letter-spacing:.1em;text-transform:uppercase}.pcx section.block{position:relative;z-index:2;padding:100px 0}.pcx .sec-head{display:flex;align-items:flex-end;justify-content:space-between;gap:40px;margin-bottom:60px}.pcx .sec-head .l{max-width:660px}.pcx .sec-h2{font-size:clamp(30px,3.6vw,46px);line-height:1.08;letter-spacing:-.02em;font-weight:700;margin:18px 0 0}.pcx .sec-sub{font-size:17px;line-height:1.6;color:var(--fg-2);margin:18px 0 0}.pcx .sec-head .r{font-family:var(--mono);font-size:11px;color:var(--fg-3);text-align:right;white-space:nowrap;padding-bottom:6px;line-height:1.7}.pcx .sec-head .r .v{color:var(--teal)}.pcx .feat{border-top:1px solid var(--line)}.pcx .feat-row{display:grid;grid-template-columns:80px 1.1fr 1fr;gap:40px;padding:38px 0;border-bottom:1px solid var(--line);align-items:start;transition:.4s}.pcx .feat-row:hover{background:linear-gradient(90deg,rgba(0,205,171,.04),transparent 70%)}.pcx .feat-num{font-family:var(--mono);font-size:13px;color:var(--teal);padding-top:6px;letter-spacing:.05em}.pcx .feat-num .bk{color:var(--fg-4)}.pcx .feat-main h3{font-size:25px;font-weight:600;letter-spacing:-.015em;margin:0;display:flex;align-items:center;gap:13px}.pcx .feat-main h3 .ic{width:30px;height:30px;color:var(--teal);flex:none}.pcx .feat-main h3 .ic svg{width:30px;height:30px;stroke-width:1.5;fill:none;stroke:currentColor}.pcx .feat-tags{display:flex;gap:8px;flex-wrap:wrap;margin-top:16px}.pcx .feat-tags .t{font-family:var(--mono);font-size:11px;color:var(--fg-3);border:1px solid var(--line);border-radius:6px;padding:4px 9px}.pcx .feat-desc{font-size:15.5px;line-height:1.66;color:var(--fg-2);padding-top:5px}.pcx .feat-desc code{font-family:var(--mono);font-size:13px;color:var(--teal);background:rgba(0,205,171,.08);padding:2px 6px;border-radius:5px}.pcx .auto{position:relative;z-index:2;padding:100px 0;border-top:1px solid var(--line);background:linear-gradient(180deg,transparent,rgba(0,205,171,.025))}.pcx .auto-grid{display:grid;grid-template-columns:1fr 1fr;gap:24px;margin-top:50px}.pcx .panel{position:relative;border:1px solid var(--line);border-radius:18px;background:rgba(14,22,28,.55);padding:26px;overflow:hidden}.pcx .panel .ph{display:flex;align-items:center;justify-content:space-between;margin-bottom:22px}.pcx .panel .ph b{font-size:16px;font-weight:600}.pcx .panel .ph .tag{font-family:var(--mono);font-size:10px;color:var(--fg-3);border:1px solid var(--line);border-radius:6px;padding:4px 8px}.pcx .chain{display:flex;flex-direction:column;gap:0}.pcx .chain .node{display:grid;grid-template-columns:28px 1fr auto;align-items:center;gap:13px;padding:13px;border:1px solid var(--line);border-radius:12px;transition:.4s;background:rgba(255,255,255,.01)}.pcx .chain .node .pmark{width:24px;height:24px;transition:.3s}.pcx .chain .node .nm{font-family:var(--mono);font-size:13px;color:var(--fg-2)}.pcx .chain .node .nm small{display:block;font-size:10px;color:var(--fg-4)}.pcx .chain .node .stt{font-family:var(--mono);font-size:11px;display:inline-flex;align-items:center;gap:7px;color:var(--fg-3)}.pcx .chain .node .stt .d{width:6px;height:6px;border-radius:50%;background:var(--fg-4)}.pcx .chain .node.active{border-color:var(--line-teal);background:rgba(0,205,171,.07);box-shadow:0 0 0 1px rgba(0,205,171,.1)}.pcx .chain .node.active .stt{color:var(--teal)}.pcx .chain .node.active .stt .d{background:var(--teal);box-shadow:0 0 8px var(--teal)}.pcx .chain .node.blocked .pmark{filter:grayscale(1);opacity:.45}.pcx .chain .node.blocked .nm{color:var(--fg-4)}.pcx .chain .node.blocked .stt{color:var(--danger)}.pcx .chain .node.blocked .stt .d{background:var(--danger)}.pcx .chain .arrow{height:20px;display:flex;align-items:center;justify-content:center;color:var(--fg-4)}.pcx .chain .arrow svg{width:14px;height:14px}.pcx .panel .pfoot{font-family:var(--mono);font-size:10.5px;color:var(--fg-3);margin-top:18px;display:flex;align-items:center;gap:8px}.pcx .pool{display:flex;flex-direction:column;gap:9px}.pcx .pool .ep{display:grid;grid-template-columns:auto 1fr auto;align-items:center;gap:12px;padding:12px 14px;border:1px solid var(--line);border-radius:11px;transition:.4s}.pcx .pool .ep .ix{width:8px;height:8px;border-radius:50%;background:var(--fg-4);transition:.3s}.pcx .pool .ep .en{font-family:var(--mono);font-size:13px;color:var(--fg-2)}.pcx .pool .ep .ld{font-family:var(--mono);font-size:10.5px;color:var(--fg-4)}.pcx .pool .ep.active{border-color:var(--line-teal);background:rgba(0,205,171,.07)}.pcx .pool .ep.active .ix{background:var(--teal);box-shadow:0 0 8px var(--teal)}.pcx .pool .ep.active .en{color:var(--fg)}.pcx .pool .ep.active .ld{color:var(--teal)}.pcx .chain .node,.pcx .pool .ep{cursor:pointer}.pcx .nav-switch{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;color:var(--fg-2);border:1px solid var(--line);border-radius:9px;padding:8px 12px;transition:.2s}.pcx .nav-switch:hover{border-color:var(--line-teal);color:var(--teal);background:rgba(0,205,171,.05)}.pcx .nav-switch .ar{color:var(--fg-4)}.pcx .foot-cross{color:var(--fg-3)}.pcx .foot-cross a{color:var(--teal)}.pcx .foot-cross a:hover{text-decoration:underline}.pcx .scr-hs{font-family:var(--mono);font-size:9px;color:var(--teal);text-align:center;margin-top:5px;letter-spacing:.04em}.pcx .code-grid{display:grid;grid-template-columns:1.5fr 1fr;gap:24px;margin-top:50px}.pcx .codecard{border:1px solid var(--line-2);border-radius:16px;overflow:hidden;background:linear-gradient(180deg,var(--surface),var(--ink-2));box-shadow:0 30px 70px -40px rgba(0,0,0,.9)}.pcx .cc-bar{display:flex;align-items:center;gap:8px;padding:12px 15px;border-bottom:1px solid var(--line);background:rgba(255,255,255,.015)}.pcx .cc-bar .tl2{display:flex;gap:7px}.pcx .cc-bar .tl2 i{width:11px;height:11px;border-radius:50%;background:var(--surface-3);display:block}.pcx .cc-bar .ttl{font-family:var(--mono);font-size:12px;color:var(--fg-3);margin-left:6px}.pcx .cc-bar .ttl b{color:var(--fg-2);font-weight:500}.pcx .cc-bar .cc-fmt{margin-left:auto;font-family:var(--mono);font-size:10px;color:var(--teal);border:1px solid var(--line-teal);border-radius:6px;padding:3px 8px}.pcx pre.code{margin:0;padding:18px;font-family:var(--mono);font-size:12.5px;line-height:1.78;color:var(--fg-2);min-height:248px;overflow:hidden;white-space:pre-wrap}.pcx pre.code .sec{color:var(--teal)}.pcx pre.code .key{color:var(--fg-3)}.pcx pre.code .val{color:var(--fg)}.pcx pre.code .mut{color:var(--fg-4)}.pcx pre.code .cur{color:var(--teal-2);animation:caret 1.05s steps(2) infinite}.pcx .cc-foot{display:flex;align-items:center;justify-content:space-between;padding:12px 16px;border-top:1px solid var(--line);font-family:var(--mono);font-size:11px;color:var(--fg-3)}.pcx .cc-foot .ok{color:var(--teal)}.pcx .formats{display:flex;flex-direction:column;gap:12px}.pcx .fmt{display:flex;align-items:center;gap:14px;border:1px solid var(--line);border-radius:12px;padding:15px 18px;background:rgba(14,22,28,.4);transition:.3s}.pcx .fmt:hover{border-color:var(--line-teal)}.pcx .fmt .ext{font-family:var(--mono);font-size:13px;color:var(--teal);width:104px;flex:none}.pcx .fmt .ft{font-size:13px;color:var(--fg-2)}.pcx .fmt .ckw{margin-left:auto;color:var(--teal)}.pcx .fmt .ckw svg{width:18px;height:18px;display:block}.pcx .od-grid{display:grid;grid-template-columns:1.25fr 1fr;gap:24px;margin-top:50px}.pcx .rules{border:1px solid var(--line);border-radius:16px;overflow:hidden;background:rgba(14,22,28,.5)}.pcx .rules .rh{display:grid;grid-template-columns:1.15fr 22px 1fr;gap:12px;padding:13px 18px;border-bottom:1px solid var(--line);font-family:var(--mono);font-size:10px;letter-spacing:.12em;color:var(--fg-4);text-transform:uppercase}.pcx .rule{display:grid;grid-template-columns:1.15fr 22px 1fr;gap:12px;padding:15px 18px;border-bottom:1px solid var(--line);align-items:center;transition:.3s;cursor:pointer}.pcx .rule:last-child{border-bottom:0}.pcx .rule.match{background:rgba(0,205,171,.06)}.pcx .rule .when{font-family:var(--mono);font-size:12px;color:var(--fg-2)}.pcx .rule .when b{color:var(--fg);font-weight:500}.pcx .rule.match .when b{color:var(--teal)}.pcx .rule .arr{color:var(--fg-4);text-align:center}.pcx .rule .then{font-family:var(--mono);font-size:11.5px;color:var(--teal);display:flex;align-items:center;gap:6px;flex-wrap:wrap}.pcx .rule .then .off{color:var(--fg-4)}.pcx .rule .badge{font-size:9px;border:1px solid var(--line-teal);border-radius:5px;padding:2px 6px;color:var(--teal)}.pcx .split{border:1px solid var(--line);border-radius:16px;background:rgba(14,22,28,.5);overflow:hidden}.pcx .split .sh{padding:14px 18px;font-family:var(--mono);font-size:10px;letter-spacing:.12em;text-transform:uppercase;color:var(--fg-4);border-bottom:1px solid var(--line);display:flex;justify-content:space-between}.pcx .app{display:flex;align-items:center;gap:12px;padding:13px 18px;border-bottom:1px solid var(--line)}.pcx .app:last-child{border-bottom:0}.pcx .app .ai{width:30px;height:30px;border-radius:8px;background:var(--surface-2);display:flex;align-items:center;justify-content:center;color:var(--fg-2);flex:none}.pcx .app .ai svg{width:16px;height:16px;fill:none;stroke:currentColor;stroke-width:1.7}.pcx .app .an{flex:1;font-size:13px;color:var(--fg);font-weight:500}.pcx .app .an small{display:block;font-family:var(--mono);font-size:9.5px;color:var(--fg-3);font-weight:400}.pcx .tgl{font-family:var(--mono);font-size:10px;padding:5px 10px;border-radius:7px;border:1px solid var(--line)}.pcx .tgl.on{color:var(--teal);border-color:var(--line-teal);background:rgba(0,205,171,.08)}.pcx .tgl.off{color:var(--fg-4)}.pcx .plat-grid{display:grid;grid-template-columns:repeat(5,1fr);gap:14px;margin-top:50px}.pcx .plat{position:relative;border:1px solid var(--line);border-radius:14px;padding:24px 18px;background:rgba(14,22,28,.5);transition:.3s;text-align:center}.pcx .plat:hover{border-color:var(--line-teal);background:rgba(0,205,171,.05);transform:translateY(-3px)}.pcx .plat .pic{width:34px;height:34px;color:var(--teal);margin:0 auto 14px}.pcx .plat .pic svg{width:34px;height:34px;fill:none;stroke:currentColor;stroke-width:1.5}.pcx .plat b{font-size:15px;font-weight:600;display:block}.pcx .plat small{font-family:var(--mono);font-size:10px;color:var(--fg-3);display:block;margin-top:5px}.pcx .plat .num{position:absolute;top:10px;left:12px;font-family:var(--mono);font-size:9px;color:var(--fg-4)}.pcx .cmp-wrap{margin-top:50px;border:1px solid var(--line);border-radius:16px;overflow:hidden;background:rgba(14,22,28,.5)}.pcx table.cmp{width:100%;border-collapse:collapse;font-size:14px}.pcx table.cmp th,.pcx table.cmp td{padding:15px 18px;text-align:left}.pcx table.cmp thead th{font-family:var(--mono);font-size:11.5px;letter-spacing:.08em;text-transform:uppercase;color:var(--fg-3);font-weight:500;border-bottom:1px solid var(--line)}.pcx table.cmp thead th.us{color:var(--teal);text-align:center}.pcx table.cmp thead th.them{text-align:center}.pcx table.cmp tbody td{border-bottom:1px solid var(--line);color:var(--fg-2)}.pcx table.cmp tbody tr:last-child td{border-bottom:0}.pcx table.cmp tbody tr:hover td{background:rgba(255,255,255,.02)}.pcx table.cmp td.feat-name{color:var(--fg);font-weight:500}.pcx table.cmp td.c{text-align:center}.pcx .col-us{background:rgba(0,205,171,.05)}.pcx .ck{width:19px;height:19px;color:var(--teal);margin:0 auto;display:block}.pcx .xk{width:15px;height:15px;color:var(--fg-4);margin:0 auto;display:block}.pcx .stats{position:relative;z-index:2;border-top:1px solid var(--line);border-bottom:1px solid var(--line)}.pcx .stats-grid{display:grid;grid-template-columns:repeat(4,1fr)}.pcx .stat{padding:46px 30px;border-right:1px solid var(--line);position:relative}.pcx .stat:last-child{border-right:0}.pcx .stat .tick{position:absolute;top:0;left:30px;font-family:var(--mono);font-size:10px;color:var(--fg-4);letter-spacing:.1em}.pcx .stat .v{font-family:var(--mono);font-size:46px;font-weight:600;letter-spacing:-.02em;color:var(--fg);line-height:1;margin-top:14px;font-variant-numeric:tabular-nums}.pcx .stat .v .u{color:var(--teal);font-size:30px}.pcx .stat .l{font-size:13.5px;color:var(--fg-3);margin-top:12px}.pcx .cta{position:relative;z-index:2;padding:104px 0}.pcx .cta-inner{position:relative;border:1px solid var(--line-2);border-radius:22px;padding:60px 52px;overflow:hidden;
  background:linear-gradient(140deg,var(--surface),var(--ink-2));box-shadow:0 40px 100px -50px rgba(0,205,171,.4);text-align:center}.pcx .cta-inner::before{content:"";position:absolute;top:-160px;left:50%;transform:translateX(-50%);width:520px;height:420px;border-radius:50%;
  background:radial-gradient(circle,rgba(0,205,171,.2),transparent 64%);filter:blur(40px);pointer-events:none}.pcx .cta-h2{font-size:clamp(30px,3.8vw,48px);line-height:1.06;letter-spacing:-.022em;font-weight:700;margin:18px auto 0;max-width:16em;position:relative}.pcx .cta-sub{font-size:17px;line-height:1.6;color:var(--fg-2);margin:18px auto 0;max-width:40em;position:relative}.pcx .cta-plats{display:flex;gap:12px;justify-content:center;flex-wrap:wrap;margin-top:32px;position:relative}.pcx .cta-plats a{display:inline-flex;align-items:center;gap:9px;font-family:var(--mono);font-size:13px;color:var(--fg-2);border:1px solid var(--line-2);border-radius:11px;padding:11px 16px;transition:.2s}.pcx .cta-plats a:hover{border-color:var(--line-teal);color:var(--teal);background:rgba(0,205,171,.05)}.pcx .cta-plats a svg{width:16px;height:16px;fill:none;stroke:currentColor;stroke-width:1.6}.pcx .cta-note{font-family:var(--mono);font-size:11.5px;color:var(--fg-4);margin-top:22px;letter-spacing:.04em;position:relative}.pcx .cta-note .teal{color:var(--teal)}.pcx footer{position:relative;z-index:2;border-top:1px solid var(--line);padding:64px 0 40px;margin-top:20px}.pcx .foot-grid{display:grid;grid-template-columns:1.6fr 1fr 1fr 1fr;gap:40px}.pcx .foot-brand .brand{margin-bottom:18px}.pcx .foot-brand p{font-size:14px;color:var(--fg-3);line-height:1.6;max-width:26em}.pcx .foot-tag{font-family:var(--mono);font-size:12px;color:var(--teal);margin-top:14px;letter-spacing:.04em}.pcx .foot-col h5{font-family:var(--mono);font-size:11px;letter-spacing:.16em;text-transform:uppercase;color:var(--fg-3);margin:0 0 16px;font-weight:500}.pcx .foot-col a{display:block;font-size:14px;color:var(--fg-2);padding:6px 0;transition:.2s}.pcx .foot-col a:hover{color:var(--teal)}.pcx .blog{position:relative;z-index:2;padding:104px 0;border-top:1px solid var(--line)}.pcx .blog-grid{display:grid;grid-template-columns:repeat(3,1fr);gap:20px;margin-top:50px}.pcx .blog-card{display:flex;flex-direction:column;border:1px solid var(--line);border-radius:16px;background:rgba(14,22,28,.5);padding:24px;transition:.3s;text-decoration:none}.pcx .blog-card:hover{border-color:var(--line-teal);transform:translateY(-3px)}.pcx .blog-meta{display:flex;align-items:center;gap:10px;font-family:var(--mono);font-size:11px;color:var(--fg-3);margin-bottom:14px}.pcx .blog-cat{color:var(--teal);border:1px solid var(--line-teal);border-radius:5px;padding:2px 7px}.pcx .blog-card h3{font-size:17px;font-weight:600;line-height:1.32;letter-spacing:-.01em;margin:0 0 10px;color:var(--fg)}.pcx .blog-card p{font-size:13.5px;line-height:1.55;color:var(--fg-2);margin:0;flex:1}.pcx .blog-more{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:12px;color:var(--teal);margin-top:16px}.pcx .blog-all{display:flex;justify-content:center;margin-top:44px}.pcx.light .blog-card{background:#fff}.pcx .foot-bottom{display:flex;justify-content:space-between;align-items:center;gap:20px;flex-wrap:wrap;margin-top:54px;padding-top:26px;border-top:1px solid var(--line);font-family:var(--mono);font-size:12px;color:var(--fg-4)}.pcx .reveal{opacity:0;transform:translateY(22px);transition:opacity .7s cubic-bezier(.2,.6,.2,1),transform .7s cubic-bezier(.2,.6,.2,1)}.pcx .reveal.in{opacity:1;transform:none}@media(prefers-reduced-motion:reduce){.pcx .reveal{opacity:1;transform:none;transition:none}.pcx .marquee-track,.pcx .dot,.pcx .ring .spin,.pcx .h1 .em .cur{animation:none}}@media(max-width:980px){.pcx .hero-grid{grid-template-columns:1fr;gap:44px}.pcx .feat-row{grid-template-columns:48px 1fr;gap:20px}.pcx .feat-desc{grid-column:1/-1;padding-left:68px}.pcx .auto-grid{grid-template-columns:1fr}.pcx .plat-grid{grid-template-columns:repeat(3,1fr)}.pcx .stats-grid{grid-template-columns:1fr 1fr}.pcx .stat:nth-child(2){border-right:0}.pcx .foot-grid{grid-template-columns:1fr 1fr}.pcx .nav-links{display:none}.pcx .sec-head{flex-direction:column;align-items:flex-start;gap:18px}.pcx .sec-head .r{text-align:left}.pcx .hud .crosshair{display:none}}@media(max-width:560px){.pcx .wrap{padding:0 20px}.pcx .strip .right span:nth-child(1){display:none}.pcx .plat-grid{grid-template-columns:1fr 1fr}.pcx .stats-grid{grid-template-columns:1fr}.pcx .stat{border-right:0;border-bottom:1px solid var(--line)}.pcx .cta-inner{padding:40px 24px}.pcx .nav-cta .btn-ghost{display:none}}.pcx .theme-tgl{display:inline-flex;align-items:center;justify-content:center;width:38px;height:38px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-2);cursor:pointer;transition:.2s;flex:none}.pcx .theme-tgl:hover{border-color:var(--line-teal);color:var(--teal)}.pcx .theme-tgl svg{width:18px;height:18px}.pcx.light{--ink:#EDF3F2;--ink-2:#ffffff;--surface:#ffffff;--surface-2:#f2f7f6;--surface-3:#e7eeed;
  --line:rgba(12,38,36,.10);--line-2:rgba(12,38,36,.16);--line-teal:rgba(0,150,127,.34);
  --fg:#08191C;--fg-2:#44585E;--fg-3:#71848A;--fg-4:#A7B6B9;--teal-deep:#0a7d69;background:#EDF3F2}.pcx.light .kicker,.pcx.light .teal,.pcx.light .h1 .em,.pcx.light .h1 .em .cur,.pcx.light .eyebrow,.pcx.light .stat .v,.pcx.light .proto-t,.pcx.light .foot-tag,.pcx.light .foot-cross a{color:#0a8f78}.pcx.light .kicker .num{color:#08a085}.pcx.light .bloom-1{background:radial-gradient(circle,rgba(0,205,171,.18),transparent 64%)}.pcx.light .bloom-2{background:radial-gradient(circle,rgba(15,118,110,.14),transparent 66%)}.pcx.light .grain{opacity:.02}.pcx.light .bg-dots{background-image:radial-gradient(rgba(12,44,42,.07) 1px,transparent 1px)}.pcx.light .strip{background:rgba(255,255,255,.72)}.pcx.light nav{background:rgba(255,255,255,.8)}.pcx.light .nav-links a:hover{background:rgba(12,38,36,.05)}.pcx.light .btn-ghost:hover,.pcx.light .nav-switch:hover{background:rgba(0,205,171,.08)}.pcx.light .btn-primary{color:#04231d}.pcx.light .btn-ghost{color:#0a1a1e}.pcx.light .nav-links a{color:#44585E}.pcx.light .feat-row:hover{background:linear-gradient(90deg,rgba(0,205,171,.06),transparent 70%)}.pcx.light .float-badge,.pcx.light .float-tag{background:rgba(255,255,255,.94);box-shadow:0 16px 40px -18px rgba(12,44,42,.28)}.pcx.light .float-tag{color:#44585E}.pcx.light .panel,.pcx.light .rules,.pcx.light .split,.pcx.light .plat,.pcx.light .cmp-wrap,.pcx.light .fmt{background:#ffffff}.pcx.light .plat:hover{background:rgba(0,205,171,.05)}.pcx.light .fmt:hover{background:#ffffff}.pcx.light .auto{background:linear-gradient(180deg,transparent,rgba(0,205,171,.03))}.pcx.light table.cmp tbody tr:hover td{background:rgba(12,44,42,.025)}.pcx.light .finalcta{background:linear-gradient(140deg,#ffffff,#f1f7f6)}.pcx.light .codecard{--fg:#EAF1F3;--fg-2:#9DB2BD;--fg-3:#5C7280;--fg-4:#3C4E58;--line:rgba(255,255,255,.08);--line-2:rgba(255,255,255,.14);--line-teal:rgba(0,205,171,.28);--surface:#0E161C;--surface-2:#121C24;--surface-3:#17242E}.pcx .float-badge,.pcx .float-tag{white-space:nowrap}.pcx.light .device{background:linear-gradient(180deg,#ffffff,#eef3f2);box-shadow:0 30px 70px -34px rgba(12,44,42,.30),0 0 0 1px rgba(0,205,171,.06),inset 0 1px 0 rgba(255,255,255,.7)}.pcx.light .screen{background:radial-gradient(ellipse 90% 60% at 50% 0%,rgba(0,205,171,.06),transparent 60%),linear-gradient(180deg,#f7faf9,#eef3f2)}.pcx.light .notch{background:#cdd8d6}.pcx.light .scr-toast{background:rgba(245,185,66,.12)}.pcx #scrollProg{position:fixed;top:0;left:0;height:2px;width:0;z-index:60;background:linear-gradient(90deg,var(--teal-deep),var(--teal),var(--teal-2));box-shadow:0 0 12px rgba(0,205,171,.7);transition:width .12s linear}.pcx .hero-spot{position:absolute;inset:0;z-index:1;pointer-events:none;opacity:0;transition:opacity .45s ease;background:radial-gradient(440px circle at var(--mx,50%) var(--my,28%),rgba(0,205,171,.12),transparent 60%);mix-blend-mode:screen}@media(prefers-reduced-motion:reduce){.pcx .hero-spot{display:none}}.pcx .theme-tgl{display:inline-flex;align-items:center;justify-content:center;width:38px;height:38px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-2);cursor:pointer;transition:.2s;flex:none}.pcx .theme-tgl:hover{border-color:var(--line-teal);color:var(--teal)}.pcx .theme-tgl svg{width:18px;height:18px}.pcx.light{--ink:#EDF3F2;--ink-2:#ffffff;--surface:#ffffff;--surface-2:#f2f7f6;--surface-3:#e7eeed;
  --line:rgba(12,38,36,.10);--line-2:rgba(12,38,36,.16);--line-teal:rgba(0,150,127,.34);
  --fg:#08191C;--fg-2:#44585E;--fg-3:#71848A;--fg-4:#A7B6B9;--teal-deep:#0a7d69;background:#EDF3F2}.pcx.light .kicker,.pcx.light .teal,.pcx.light .h1 .em,.pcx.light .h1 .em .cur,.pcx.light .eyebrow,.pcx.light .stat .v,.pcx.light .proto-t,.pcx.light .foot-tag,.pcx.light .foot-cross a{color:#0a8f78}.pcx.light .kicker .num{color:#08a085}.pcx.light .bloom-1{background:radial-gradient(circle,rgba(0,205,171,.18),transparent 64%)}.pcx.light .bloom-2{background:radial-gradient(circle,rgba(15,118,110,.14),transparent 66%)}.pcx.light .grain{opacity:.02}.pcx.light .bg-dots{background-image:radial-gradient(rgba(12,44,42,.07) 1px,transparent 1px)}.pcx.light .strip{background:rgba(255,255,255,.72)}.pcx.light nav{background:rgba(255,255,255,.8)}.pcx.light .nav-links a:hover{background:rgba(12,38,36,.05)}.pcx.light .btn-ghost:hover,.pcx.light .nav-switch:hover{background:rgba(0,205,171,.08)}.pcx.light .btn-primary{color:#04231d}.pcx.light .btn-ghost{color:#0a1a1e}.pcx.light .nav-links a{color:#44585E}.pcx.light .feat-row:hover{background:linear-gradient(90deg,rgba(0,205,171,.06),transparent 70%)}.pcx.light .float-badge,.pcx.light .float-tag{background:rgba(255,255,255,.94);box-shadow:0 16px 40px -18px rgba(12,44,42,.28)}.pcx.light .float-tag{color:#44585E}.pcx.light .panel,.pcx.light .rules,.pcx.light .split,.pcx.light .plat,.pcx.light .cmp-wrap,.pcx.light .fmt{background:#ffffff}.pcx.light .plat:hover{background:rgba(0,205,171,.05)}.pcx.light .fmt:hover{background:#ffffff}.pcx.light .auto{background:linear-gradient(180deg,transparent,rgba(0,205,171,.03))}.pcx.light table.cmp tbody tr:hover td{background:rgba(12,44,42,.025)}.pcx.light .finalcta{background:linear-gradient(140deg,#ffffff,#f1f7f6)}.pcx.light .codecard{--fg:#EAF1F3;--fg-2:#9DB2BD;--fg-3:#5C7280;--fg-4:#3C4E58;--line:rgba(255,255,255,.08);--line-2:rgba(255,255,255,.14);--line-teal:rgba(0,205,171,.28);--surface:#0E161C;--surface-2:#121C24;--surface-3:#17242E}.pcx .float-badge,.pcx .float-tag{white-space:nowrap}.pcx.light .device{background:linear-gradient(180deg,#ffffff,#eef3f2);box-shadow:0 30px 70px -34px rgba(12,44,42,.30),0 0 0 1px rgba(0,205,171,.06),inset 0 1px 0 rgba(255,255,255,.7)}.pcx.light .screen{background:radial-gradient(ellipse 90% 60% at 50% 0%,rgba(0,205,171,.06),transparent 60%),linear-gradient(180deg,#f7faf9,#eef3f2)}.pcx.light .notch{background:#cdd8d6}.pcx.light .scr-toast{background:rgba(245,185,66,.12)}
</style>

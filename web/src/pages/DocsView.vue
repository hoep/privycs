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
const props = defineProps({ slug: { type: String, default: 'overview' } })
const route = useRoute(); const router = useRouter()
const light = ref(false)
const SUN = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><circle cx='12' cy='12' r='4'/><path d='M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.3 11.3l1.4 1.4M2 12h2m16 0h2M6.3 17.7l-1.4 1.4M19.1 4.9l-1.4 1.4'/></svg>"
const MOON = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><path d='M21 12.8A9 9 0 1111.2 3 7 7 0 0021 12.8z'/></svg>"
const THEME_KEY = 'privycs-theme-srv'
function toggleTheme(){ light.value = !light.value; try { localStorage.setItem(THEME_KEY, light.value ? 'light':'dark') } catch(e){} }
const NAV = { admin: adminNav, tech: techNav, api: apiNav }
const GUIDE_META = { admin:{label:'Admin Guide',icon:'<path d=\"M4 6h16M4 12h16M4 18h10\"/>'}, tech:{label:'Technical Guide',icon:'<path d=\"M8 9l3 3-3 3M13 15h3\"/><rect x=\"3\" y=\"4\" width=\"18\" height=\"16\" rx=\"2\"/>'}, api:{label:'API Reference',icon:'<path d=\"M10 8l-4 4 4 4M14 8l4 4-4 4\"/>'} }
// minimal markdown renderer
function esc(s){return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;')}
function inline(s){return s.replace(/`([^`]+)`/g,(m,c)=>'<code>'+esc(c)+'</code>').replace(/\*\*([^*]+)\*\*/g,'<strong>$1</strong>').replace(/\[([^\]]+)\]\(([^)]+)\)/g,'<a href="$2">$1</a>')}
function mdToHtml(md){
  const lines = md.replace(/\r/g,'').split('\n'); let html=''; let i=0;
  while(i<lines.length){ let ln=lines[i];
    if(/^```/.test(ln)){ const info=ln.replace(/^```/,'').trim(); let code=''; i++; while(i<lines.length && !/^```/.test(lines[i])){ code+=lines[i]+'\n'; i++; } i++; if(/^mermaid/i.test(info)&&window.mermaidLite){ html+=window.mermaidLite(code.trim()); } else { html+='<pre><code>'+esc(code)+'</code></pre>'; } continue; }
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
    fetch('/docs/'+item.file).then(r=>r.ok?r.text():Promise.reject()).then(md=>{ prose.innerHTML = mdToHtml(md) }).catch(()=>{ prose.innerHTML='<h1>'+item.title+'</h1><p>Documentation content loads from <code>/docs/'+item.file+'</code>.</p>' }) }
  const pn=getPrevNext(slug); const pnEl=document.getElementById('prevnext')
  if(pnEl) pnEl.innerHTML=(pn.prev?'<a href="/docs/'+pn.prev.slug+'"><small>← Previous</small><b>'+pn.prev.title+'</b></a>':'<span></span>')+(pn.next?'<a class="nx" href="/docs/'+pn.next.slug+'"><small>Next →</small><b>'+pn.next.title+'</b></a>':'<span></span>')
}
onMounted(()=>{
  if(!window.mermaidLite){
/* ============================================================================
   mermaid-lite — a tiny, dependency-free diagram renderer for Privycs docs.
   Replaces Mermaid (which errors on the docs' named placeholders and bloats
   the bundle) with native, CI-styled SVG. Themed via CSS vars (light/dark).

   Handles:
     • ```mermaid graph TB|TD|LR|RL  → layered flowchart
     • ```mermaid sequenceDiagram     → sequence diagram
     • ```mermaid <single-token>      → named registry (e.g. system-overview)
     • anything else                  → clean styled fallback (never throws)

   Exposes window.mermaidLite(code) → HTML string.
   ============================================================================ */
(function () {
  function esc(s){return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');}
  function titleCase(s){return s.replace(/[-_]+/g,' ').replace(/\b\w/g,c=>c.toUpperCase());}

  // ---- text measuring (approx, mono-ish for labels) ----
  function tw(s){return Math.ceil(String(s).length*7.0);}

  // =========================================================================
  // FLOWCHART
  // =========================================================================
  function parseFlow(src){
    const lines=src.split('\n').map(l=>l.trim()).filter(Boolean);
    let dir='TB';
    const header=lines.shift();
    const dm=header.match(/^(?:graph|flowchart)\s+(TB|TD|BT|LR|RL)/i);
    if(dm) dir=dm[1].toUpperCase(); if(dir==='TD')dir='TB';
    const nodes={}, order=[], edges=[];
    function ensure(id,label,shape){
      if(!nodes[id]){nodes[id]={id,label:label!=null?label:id,shape:shape||'rect'};order.push(id);}
      else if(label!=null){nodes[id].label=label;nodes[id].shape=shape||nodes[id].shape;}
      return nodes[id];
    }
    // node token: ID then optional shape wrapper
    const SHAPES=[
      [/^([A-Za-z0-9_]+)\(\[(.*?)\]\)/,'stadium'],
      [/^([A-Za-z0-9_]+)\[\((.*?)\)\]/,'db'],
      [/^([A-Za-z0-9_]+)\(\((.*?)\)\)/,'circle'],
      [/^([A-Za-z0-9_]+)\{\{(.*?)\}\}/,'hex'],
      [/^([A-Za-z0-9_]+)\{(.*?)\}/,'diamond'],
      [/^([A-Za-z0-9_]+)\[(.*?)\]/,'rect'],
      [/^([A-Za-z0-9_]+)\((.*?)\)/,'round'],
    ];
    function readNode(tok){
      tok=tok.trim();
      for(const [re,shape] of SHAPES){const m=tok.match(re);if(m){let lab=m[2].replace(/^"|"$/g,'').replace(/^'|'$/g,'');return ensure(m[1],lab,shape);}}
      const m=tok.match(/^([A-Za-z0-9_]+)/);if(m)return ensure(m[1],null,null);
      return null;
    }
    const EDGE=/\s(<?-[.-]*-?>|---|-\.->|==>)\s*(?:\|"?(.*?)"?\|)?\s*/;
    for(let ln of lines){
      if(/^(subgraph|end|class|classDef|style|linkStyle|click|direction)\b/i.test(ln)) continue;
      // split on edges, possibly chained A --> B --> C
      let parts=[], labels=[], rest=ln, guard=0;
      let m;
      while((m=rest.match(EDGE)) && guard++<20){
        const idx=m.index;
        parts.push(rest.slice(0,idx));
        labels.push(m[2]!=null?m[2]:null);
        rest=rest.slice(idx+m[0].length);
      }
      parts.push(rest);
      if(parts.length===1){ if(parts[0].trim()) readNode(parts[0]); continue; }
      let prev=readNode(parts[0]);
      for(let k=1;k<parts.length;k++){
        const cur=readNode(parts[k]);
        if(prev&&cur) edges.push({from:prev.id,to:cur.id,label:labels[k-1]});
        prev=cur;
      }
    }
    return {dir,nodes,order,edges};
  }

  function layoutFlow(g){
    const ids=g.order;
    const indeg={}, adj={};
    ids.forEach(i=>{indeg[i]=0;adj[i]=[];});
    g.edges.forEach(e=>{if(adj[e.from]){adj[e.from].push(e.to);indeg[e.to]=(indeg[e.to]||0)+1;}});
    // longest-path rank via relaxation
    const rank={}; ids.forEach(i=>rank[i]=0);
    for(let pass=0;pass<ids.length;pass++){
      let ch=false;
      g.edges.forEach(e=>{if(rank[e.to]<rank[e.from]+1){rank[e.to]=rank[e.from]+1;ch=true;}});
      if(!ch)break;
    }
    // group by rank
    const byRank={}; let maxR=0;
    ids.forEach(i=>{const r=rank[i];(byRank[r]=byRank[r]||[]).push(i);maxR=Math.max(maxR,r);});
    // node sizes
    const NH=46, PADX=20;
    ids.forEach(i=>{const n=g.nodes[i];n.w=Math.max(96,tw(n.label)+PADX*2);n.h=(n.shape==='diamond'||n.shape==='hex')?56:NH;});
    const horizontal=(g.dir==='LR'||g.dir==='RL');
    const RANKGAP=horizontal?96:84, CROSSGAP=26;
    // position
    let x0=30,y0=24;
    const pos={};
    for(let r=0;r<=maxR;r++){
      const row=byRank[r]||[];
      if(horizontal){
        const totH=row.reduce((a,i)=>a+g.nodes[i].h,0)+CROSSGAP*(row.length-1);
        let cy=y0; const colW=Math.max.apply(null,row.map(i=>g.nodes[i].w).concat([0]));
        row.forEach(i=>{const n=g.nodes[i];pos[i]={x:0,y:cy,w:n.w,h:n.h};cy+=n.h+CROSSGAP;});
        // x for this rank
        let rx=x0; for(let rr=0;rr<r;rr++){const pr=byRank[rr]||[];const w=Math.max.apply(null,pr.map(i=>g.nodes[i].w).concat([0]));rx+=w+RANKGAP;}
        row.forEach(i=>{pos[i].x=rx;});
        // vertical-center each rank to the tallest
      } else {
        const totW=row.reduce((a,i)=>a+g.nodes[i].w,0)+CROSSGAP*(row.length-1);
        let cx=x0; row.forEach(i=>{const n=g.nodes[i];pos[i]={x:cx,y:0,w:n.w,h:n.h};cx+=n.w+CROSSGAP;});
        let ry=y0+r*(NH+RANKGAP);
        row.forEach(i=>{pos[i].y=ry;});
      }
    }
    // normalize/center
    let maxX=0,maxY=0;
    ids.forEach(i=>{maxX=Math.max(maxX,pos[i].x+pos[i].w);maxY=Math.max(maxY,pos[i].y+pos[i].h);});
    if(horizontal){
      // center each column vertically against global max
      for(let r=0;r<=maxR;r++){const row=byRank[r]||[];if(!row.length)continue;const top=Math.min.apply(null,row.map(i=>pos[i].y));const bot=Math.max.apply(null,row.map(i=>pos[i].y+pos[i].h));const off=(maxY-(bot-top))/2-top+y0-y0;row.forEach(i=>{pos[i].y+=(maxY-(bot))/2;});}
    } else {
      for(let r=0;r<=maxR;r++){const row=byRank[r]||[];if(!row.length)continue;const left=Math.min.apply(null,row.map(i=>pos[i].x));const right=Math.max.apply(null,row.map(i=>pos[i].x+pos[i].w));row.forEach(i=>{pos[i].x+=(maxX-(right-left))/2-left+30-30;});}
    }
    ids.forEach(i=>{maxX=Math.max(maxX,pos[i].x+pos[i].w);maxY=Math.max(maxY,pos[i].y+pos[i].h);});
    return {pos,W:maxX+30,H:maxY+24,horizontal};
  }

  function nodeSvg(n,p){
    const cls = n.shape==='db'?'mmd-db':(n.shape==='diamond'||n.shape==='hex'?'mmd-dec':'mmd-node');
    let shape;
    const x=p.x,y=p.y,w=p.w,h=p.h,rx=11;
    if(n.shape==='diamond'){shape='<polygon class="'+cls+'" points="'+(x+w/2)+','+y+' '+(x+w)+','+(y+h/2)+' '+(x+w/2)+','+(y+h)+' '+x+','+(y+h/2)+'"/>';}
    else if(n.shape==='circle'){const r=Math.max(w,h)/2;shape='<ellipse class="'+cls+'" cx="'+(x+w/2)+'" cy="'+(y+h/2)+'" rx="'+(w/2)+'" ry="'+(h/2)+'"/>';}
    else if(n.shape==='db'){shape='<rect class="'+cls+'" x="'+x+'" y="'+y+'" width="'+w+'" height="'+h+'" rx="9"/><ellipse class="mmd-db-top" cx="'+(x+w/2)+'" cy="'+(y+7)+'" rx="'+(w/2)+'" ry="6"/>';}
    else if(n.shape==='stadium'||n.shape==='round'){shape='<rect class="'+cls+'" x="'+x+'" y="'+y+'" width="'+w+'" height="'+h+'" rx="'+(h/2)+'"/>';}
    else if(n.shape==='hex'){const o=12;shape='<polygon class="'+cls+'" points="'+(x+o)+','+y+' '+(x+w-o)+','+y+' '+(x+w)+','+(y+h/2)+' '+(x+w-o)+','+(y+h)+' '+(x+o)+','+(y+h)+' '+x+','+(y+h/2)+'"/>';}
    else {shape='<rect class="'+cls+'" x="'+x+'" y="'+y+'" width="'+w+'" height="'+h+'" rx="'+rx+'"/>';}
    const lines=String(n.label).split(/<br\/?>|\\n|\n/);
    let txt;
    if(lines.length>1){txt='<text class="mmd-t" x="'+(x+w/2)+'" y="'+(y+h/2-3)+'" text-anchor="middle">'+esc(lines[0])+'</text><text class="mmd-t2" x="'+(x+w/2)+'" y="'+(y+h/2+13)+'" text-anchor="middle">'+esc(lines.slice(1).join(' '))+'</text>';}
    else {txt='<text class="mmd-t" x="'+(x+w/2)+'" y="'+(y+h/2+4)+'" text-anchor="middle">'+esc(n.label)+'</text>';}
    return shape+txt;
  }

  function edgeSvg(e,a,b,horizontal){
    // connect borders
    let x1,y1,x2,y2;
    const ax=a.x+a.w/2, ay=a.y+a.h/2, bx=b.x+b.w/2, by=b.y+b.h/2;
    if(horizontal){
      if(bx>=ax){x1=a.x+a.w;y1=ay;x2=b.x;y2=by;} else {x1=a.x;y1=ay;x2=b.x+b.w;y2=by;}
    } else {
      if(by>=ay){x1=ax;y1=a.y+a.h;x2=bx;y2=b.y;} else {x1=ax;y1=a.y;x2=bx;y2=b.y+b.h;}
    }
    const mx=(x1+x2)/2,my=(y1+y2)/2;
    let path='<path class="mmd-edge" d="M'+x1+','+y1+' C'+(horizontal?((x1+x2)/2)+','+y1+' '+((x1+x2)/2)+','+y2:x1+','+((y1+y2)/2)+' '+x2+','+((y1+y2)/2))+' '+x2+','+y2+'" marker-end="url(#mmd-arrow)"/>';
    let lab='';
    if(e.label){const w=tw(e.label)+14;lab='<rect class="mmd-elabel-bg" x="'+(mx-w/2)+'" y="'+(my-10)+'" width="'+w+'" height="20" rx="5"/><text class="mmd-elabel" x="'+mx+'" y="'+(my+4)+'" text-anchor="middle">'+esc(e.label)+'</text>';}
    return path+lab;
  }

  function renderFlow(src){
    const g=parseFlow(src);
    if(!g.order.length) return fallback(src);
    const L=layoutFlow(g);
    let body='';
    g.edges.forEach(e=>{const a=L.pos[e.from],b=L.pos[e.to];if(a&&b)body+=edgeSvg(e,a,b,L.horizontal);});
    g.order.forEach(i=>{body+=nodeSvg(g.nodes[i],L.pos[i]);});
    return '<div class="mmd"><svg class="mmd-svg" viewBox="0 0 '+L.W+' '+L.H+'" role="img">'+
      '<defs><marker id="mmd-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" class="mmd-arrowhead"/></marker></defs>'+
      body+'</svg></div>';
  }

  // =========================================================================
  // SEQUENCE
  // =========================================================================
  function renderSequence(src){
    const lines=src.split('\n').map(l=>l.trim()).filter(Boolean);
    lines.shift();
    const parts=[], pidx={}; const msgs=[];
    function ensure(id,label){if(!(id in pidx)){pidx[id]=parts.length;parts.push({id,label:label||id});}return pidx[id];}
    lines.forEach(ln=>{
      let m;
      if(m=ln.match(/^participant\s+(\S+)(?:\s+as\s+(.+))?$/i)){ensure(m[1],m[2]);return;}
      if(m=ln.match(/^actor\s+(\S+)(?:\s+as\s+(.+))?$/i)){ensure(m[1],m[2]);return;}
      if(m=ln.match(/^Note\s+(over|left of|right of)\s+([^:]+):\s*(.+)$/i)){const who=m[2].split(',').map(s=>s.trim());who.forEach(w=>ensure(w));msgs.push({type:'note',pos:m[1].toLowerCase(),who,text:m[3]});return;}
      if(m=ln.match(/^(\S+?)\s*(-?->>?|--?>>?|-x|--x)\s*([^:]+?)\s*:\s*(.+)$/)){const from=m[1].trim(),to=m[3].trim();ensure(from);ensure(to);msgs.push({type:'msg',from,to,text:m[4],dashed:/--/.test(m[2])});return;}
    });
    if(!parts.length) return fallback(src);
    const laneW=Math.max(140, ...parts.map(p=>tw(p.label)+50));
    const padX=24, headerY=18, headH=44, rowH=46, topGap=24;
    const W=padX*2+laneW*parts.length;
    const laneX=i=>padX+laneW*i+laneW/2;
    let rows=msgs.length, H=headerY+headH+topGap+rows*rowH+30;
    let life='', head='', body='';
    parts.forEach((p,i)=>{const x=laneX(i);
      head+='<rect class="mmd-lane" x="'+(x-laneW/2+10)+'" y="'+headerY+'" width="'+(laneW-20)+'" height="'+headH+'" rx="11"/><text class="mmd-t" x="'+x+'" y="'+(headerY+headH/2+4)+'" text-anchor="middle">'+esc(p.label)+'</text>';
      life+='<line class="mmd-life" x1="'+x+'" y1="'+(headerY+headH)+'" x2="'+x+'" y2="'+(H-16)+'"/>';
    });
    let y=headerY+headH+topGap;
    msgs.forEach(mo=>{
      if(mo.type==='note'){
        const idxs=mo.who.map(w=>pidx[w]).filter(v=>v!=null);
        const lo=Math.min.apply(null,idxs),hi=Math.max.apply(null,idxs);
        const x1=laneX(lo)-laneW/2+24,x2=laneX(hi)+laneW/2-24;
        body+='<rect class="mmd-note" x="'+x1+'" y="'+(y-14)+'" width="'+(x2-x1)+'" height="28" rx="6"/><text class="mmd-note-t" x="'+((x1+x2)/2)+'" y="'+(y+4)+'" text-anchor="middle">'+esc(mo.text)+'</text>';
        y+=rowH;
      } else {
        const xa=laneX(pidx[mo.from]), xb=laneX(pidx[mo.to]);
        const dir=xb>=xa?1:-1;
        body+='<path class="mmd-edge'+(mo.dashed?' mmd-dashed':'')+'" d="M'+xa+','+y+' L'+(xb-dir*7)+','+y+'" marker-end="url(#mmd-arrow)"/>';
        const mx=(xa+xb)/2;const w=tw(mo.text)+14;
        body+='<rect class="mmd-elabel-bg" x="'+(mx-w/2)+'" y="'+(y-22)+'" width="'+w+'" height="19" rx="5"/><text class="mmd-elabel" x="'+mx+'" y="'+(y-8)+'" text-anchor="middle">'+esc(mo.text)+'</text>';
        y+=rowH;
      }
    });
    return '<div class="mmd"><svg class="mmd-svg" viewBox="0 0 '+W+' '+H+'" role="img">'+
      '<defs><marker id="mmd-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" class="mmd-arrowhead"/></marker></defs>'+
      life+head+body+'</svg></div>';
  }

  // =========================================================================
  // NAMED REGISTRY
  // =========================================================================
  const DIAGRAMS = {
    'system-overview': function(){
      // Gateway hub with browser + db + agents (curated)
      return renderFlow('graph LR\n'+
        'Browser["Browser\\nVue 3 SPA"] -->|"HTTPS / WS"| Gateway["Central Gateway"]\n'+
        'Gateway -->|"SQL"| DB[(PostgreSQL)]\n'+
        'Gateway <-->|"TLS WebSocket"| A1["Site Agent\\nWireGuard"]\n'+
        'Gateway <-->|"TLS WebSocket"| A2["Site Agent\\nOpenVPN"]\n'+
        'Gateway <-->|"TLS WebSocket"| A3["Site Agent\\nIPSec"]');
    }
  };

  function namedCard(token){
    return '<div class="mmd mmd-named"><div class="mmd-named-ic"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="8.5" y="14" width="7" height="7" rx="1.5"/><path d="M6.5 10v2.5a1.5 1.5 0 0 0 1.5 1.5h4a1.5 1.5 0 0 0 1.5-1.5V10"/></svg></div><div><div class="mmd-named-t">'+esc(titleCase(token))+'</div><div class="mmd-named-s">Architecture diagram</div></div></div>';
  }

  function fallback(src){return '<pre class="mmd-fallback"><code>'+esc(src)+'</code></pre>';}

  window.mermaidLite = function(code){
    try{
      const src=String(code).trim();
      const first=(src.split('\n')[0]||'').trim();
      if(/^[A-Za-z0-9_-]+$/.test(src)){ return DIAGRAMS[src]?DIAGRAMS[src]():namedCard(src); }
      if(/^sequenceDiagram/i.test(first)) return renderSequence(src);
      if(/^(graph|flowchart)\b/i.test(first)) return renderFlow(src);
      return fallback(src);
    }catch(e){ return fallback(String(code)); }
  };
})();

  }
 try { if (localStorage.getItem(THEME_KEY)==='light') light.value=true } catch(e){}; build() })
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
}.pcx *{box-sizing:border-box}.pcx{scroll-behavior:smooth}.pcx{margin:0;background:var(--ink);color:var(--fg);font-family:var(--sans);-webkit-font-smoothing:antialiased}.pcx a{color:inherit;text-decoration:none}.pcx ::selection{background:rgba(0,205,171,.3);color:#fff}.pcx .bg-bloom{position:fixed;z-index:0;pointer-events:none;filter:blur(90px);opacity:.4}.pcx .bloom-1{top:-220px;right:-160px;width:560px;height:560px;border-radius:50%;background:radial-gradient(circle,rgba(0,205,171,.26),transparent 64%)}.pcx .mono{font-family:var(--mono)}.pcx .teal{color:var(--teal)}.pcx nav{position:sticky;top:0;z-index:40;border-bottom:1px solid var(--line);background:rgba(7,11,14,.78);backdrop-filter:blur(14px)}.pcx .nwrap{max-width:1340px;margin:0 auto;padding:0 28px;display:flex;align-items:center;justify-content:space-between;height:64px}.pcx .brand{display:flex;align-items:center;gap:11px}.pcx .brand img{width:34px;height:34px;border-radius:9px;box-shadow:0 0 0 1px var(--line-teal),0 6px 18px -6px rgba(0,205,171,.5)}.pcx .brand b{font-size:18px;font-weight:700}.pcx .brand .tag{font-family:var(--mono);font-size:10px;letter-spacing:.2em;color:var(--fg-3);border:1px solid var(--line);padding:2px 7px;border-radius:5px}.pcx .nav-links{display:flex;align-items:center;gap:4px}.pcx .nav-links a{font-size:14px;color:var(--fg-2);padding:8px 13px;border-radius:9px;transition:.2s}.pcx .nav-links a:hover{color:var(--fg);background:rgba(255,255,255,.04)}.pcx .nav-links a.active{color:var(--teal);background:rgba(0,205,171,.1)}.pcx .nav-cta{display:flex;align-items:center;gap:11px}.pcx .theme-tgl{display:inline-flex;align-items:center;justify-content:center;width:36px;height:36px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-2);cursor:pointer;transition:.2s}.pcx .theme-tgl:hover{border-color:var(--line-teal);color:var(--teal)}.pcx .theme-tgl svg{width:18px;height:18px}.pcx .btn-ghost{display:inline-flex;align-items:center;gap:8px;font-size:13px;font-weight:600;color:var(--fg);border:1px solid var(--line-2);padding:8px 14px;border-radius:10px;transition:.2s}.pcx .btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}.pcx .btn-ghost svg{width:15px;height:15px}.pcx .docs{max-width:1340px;margin:0 auto;padding:0 28px;display:grid;grid-template-columns:280px 1fr;gap:40px;position:relative;z-index:2}.pcx .side{position:sticky;top:64px;align-self:start;height:calc(100vh - 64px);overflow-y:auto;padding:26px 14px 60px 0;border-right:1px solid var(--line)}.pcx .guidesw{display:flex;flex-direction:column;gap:4px;margin-bottom:22px}.pcx .guidesw button{display:flex;align-items:center;gap:10px;text-align:left;font-family:var(--sans);font-size:13.5px;font-weight:600;color:var(--fg-2);background:transparent;border:1px solid var(--line);border-radius:10px;padding:10px 13px;cursor:pointer;transition:.2s}.pcx .guidesw button:hover{border-color:var(--line-teal);color:var(--fg)}.pcx .guidesw button.on{background:rgba(0,205,171,.1);border-color:var(--line-teal);color:var(--teal)}.pcx .guidesw button .gi{width:16px;height:16px;flex:none}.pcx .guidesw button .gi svg{width:16px;height:16px;fill:none;stroke:currentColor;stroke-width:1.8}.pcx .navgroup{margin-bottom:18px}.pcx .navgroup h4{font-family:var(--mono);font-size:10.5px;letter-spacing:.14em;text-transform:uppercase;color:var(--fg-4);margin:0 0 8px;padding-left:13px}.pcx .navgroup a{display:block;font-size:13.5px;color:var(--fg-2);padding:6px 13px;border-radius:8px;border-left:2px solid transparent;transition:.15s}.pcx .navgroup a:hover{color:var(--fg);background:rgba(255,255,255,.03)}.pcx .navgroup a.active{color:var(--teal);border-left-color:var(--teal);background:rgba(0,205,171,.07);font-weight:500}.pcx .content{padding:40px 0 90px;min-width:0}.pcx .crumbs{font-family:var(--mono);font-size:12px;color:var(--fg-3);margin-bottom:18px}.pcx .crumbs .teal{color:var(--teal)}.pcx .prose{max-width:760px}.pcx .prose h1{font-size:clamp(30px,3.4vw,42px);line-height:1.1;letter-spacing:-.02em;font-weight:700;margin:0 0 8px;color:var(--teal)}.pcx .prose .lede{font-size:18px;line-height:1.6;color:var(--fg-2);margin:0 0 30px}.pcx .prose h2{font-size:24px;font-weight:700;letter-spacing:-.01em;margin:38px 0 14px;padding-top:18px;border-top:1px solid var(--line);color:var(--teal)}.pcx .prose h3{font-size:18px;font-weight:600;margin:26px 0 10px;color:var(--fg)}.pcx .prose p{font-size:15.5px;line-height:1.72;color:var(--fg-2);margin:0 0 16px}.pcx .prose ul,.pcx .prose ol{margin:0 0 18px;padding-left:22px}.pcx .prose li{font-size:15.5px;line-height:1.7;color:var(--fg-2);margin:6px 0}.pcx .prose a{color:var(--teal);text-decoration:underline;text-underline-offset:2px}.pcx .prose code{font-family:var(--mono);font-size:13px;color:var(--teal);background:rgba(0,205,171,.08);padding:2px 6px;border-radius:5px}.pcx .prose pre{background:rgba(7,11,14,.7);border:1px solid var(--line);border-radius:12px;padding:18px;overflow:auto;margin:0 0 20px}.pcx .prose pre code{color:var(--fg);background:none;padding:0;font-size:13px;line-height:1.6}.pcx .prose blockquote{margin:0 0 18px;padding:4px 18px;border-left:3px solid var(--line-teal);color:var(--fg-3)}.pcx .prose table{width:100%;border-collapse:collapse;font-size:14px;margin:0 0 20px}.pcx .prose th,.pcx .prose td{border:1px solid var(--line);padding:9px 12px;text-align:left}.pcx .prose th{font-family:var(--mono);font-size:12px;color:var(--fg-3);background:var(--surface-2)}.pcx .callout{display:flex;gap:12px;border:1px solid var(--line-teal);background:rgba(0,205,171,.05);border-radius:12px;padding:16px 18px;margin:0 0 22px}.pcx .callout .ic{color:var(--teal);flex:none}.pcx .callout .ic svg{width:20px;height:20px;fill:none;stroke:currentColor;stroke-width:1.8}.pcx .callout p{margin:0;font-size:14px;color:var(--fg-2);line-height:1.6}.pcx .prevnext{display:flex;justify-content:space-between;gap:16px;margin-top:44px;padding-top:24px;border-top:1px solid var(--line)}.pcx .prevnext a{flex:1;border:1px solid var(--line);border-radius:12px;padding:14px 18px;transition:.2s}.pcx .prevnext a:hover{border-color:var(--line-teal);background:rgba(0,205,171,.04)}.pcx .prevnext small{font-family:var(--mono);font-size:11px;color:var(--fg-3)}.pcx .prevnext b{display:block;font-size:14px;color:var(--fg);margin-top:3px}.pcx .prevnext .nx{text-align:right}.pcx.light{--ink:#EDF3F2;--ink-2:#fff;--surface:#fff;--surface-2:#f2f7f6;--surface-3:#e7eeed;--line:rgba(12,38,36,.10);--line-2:rgba(12,38,36,.16);--line-teal:rgba(0,150,127,.34);--fg:#08191C;--fg-2:#44585E;--fg-3:#71848A;--fg-4:#A7B6B9;--teal-deep:#0a7d69;background:#EDF3F2}.pcx.light .teal,.pcx.light .guidesw button.on,.pcx.light .navgroup a.active,.pcx.light .prose a,.pcx.light .prose code,.pcx.light .prose h1,.pcx.light .prose h2{color:#0a8f78}.pcx.light .bloom-1{background:radial-gradient(circle,rgba(0,205,171,.14),transparent 64%)}.pcx.light nav{background:rgba(255,255,255,.82)}.pcx.light .nav-links a:hover{background:rgba(12,38,36,.05)}.pcx.light .nav-links a.active{background:rgba(0,205,171,.12);color:#0a7d69}.pcx.light .btn-ghost{color:#0a1a1e}.pcx.light .prose pre{background:#0b1418}.pcx.light .prose pre code{color:#EAF1F3}@media(max-width:920px){.pcx .docs{grid-template-columns:1fr}.pcx .side{display:none}.pcx .nav-links{display:none}}
.pcx .mmd{margin:0 0 22px;border:1px solid var(--line);border-radius:14px;background:radial-gradient(ellipse 70% 90% at 50% 30%,rgba(0,205,171,.05),transparent 70%),var(--surface);padding:22px 18px;overflow-x:auto}.pcx .mmd-svg{display:block;width:100%;height:auto;min-width:420px;font-family:var(--sans)}.pcx .mmd-node{fill:var(--surface-2);stroke:var(--line-2);stroke-width:1.2}.pcx .mmd-db{fill:var(--surface-3);stroke:var(--line-2);stroke-width:1.2}.pcx .mmd-db-top{fill:var(--surface-2);stroke:var(--line-2);stroke-width:1.2}.pcx .mmd-dec{fill:var(--surface-3);stroke:var(--line-teal);stroke-width:1.3}.pcx .mmd-t{fill:var(--fg);font-size:13px;font-weight:600;font-family:var(--sans)}.pcx .mmd-t2{fill:var(--fg-2);font-size:11px;font-family:var(--mono)}.pcx .mmd-edge{fill:none;stroke:var(--line-teal);stroke-width:1.6}.pcx .mmd-dashed{stroke-dasharray:5 4;opacity:.85}.pcx .mmd-arrowhead{fill:var(--teal)}.pcx .mmd-elabel{fill:var(--teal);font-size:11px;font-family:var(--mono)}.pcx .mmd-elabel-bg{fill:var(--ink);stroke:var(--line);stroke-width:1}.pcx .mmd-lane{fill:var(--surface-2);stroke:var(--line-teal);stroke-width:1.2}.pcx .mmd-life{stroke:var(--line-2);stroke-width:1;stroke-dasharray:3 5}.pcx .mmd-note{fill:rgba(0,205,171,.1);stroke:var(--line-teal);stroke-width:1}.pcx .mmd-note-t{fill:var(--fg-2);font-size:11px;font-family:var(--mono)}.pcx .mmd-fallback{background:var(--surface);border:1px solid var(--line);border-radius:12px;padding:16px;overflow:auto;font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}.pcx .mmd-named{display:flex;align-items:center;gap:16px}.pcx .mmd-named-ic{width:46px;height:46px;border-radius:12px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center}.pcx .mmd-named-ic svg{width:24px;height:24px}.pcx .mmd-named-t{font-size:16px;font-weight:600;color:var(--fg)}.pcx .mmd-named-s{font-size:12px;color:var(--fg-3);font-family:var(--mono)}

</style>

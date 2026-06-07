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
const props = defineProps({ slug: { type: String, default: '' } })
const route = useRoute()
const light = ref(false)
const SUN = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><circle cx='12' cy='12' r='4'/><path d='M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.3 11.3l1.4 1.4M2 12h2m16 0h2M6.3 17.7l-1.4 1.4M19.1 4.9l-1.4 1.4'/></svg>"
const MOON = "<svg viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.8' stroke-linecap='round' stroke-linejoin='round'><path d='M21 12.8A9 9 0 1111.2 3 7 7 0 0021 12.8z'/></svg>"
const THEME_KEY = 'privycs-theme-srv'
function toggleTheme(){ light.value = !light.value; try { localStorage.setItem(THEME_KEY, light.value ? 'light':'dark') } catch(e){} }
function esc(s){return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;')}
function inl(s){return s.replace(/`([^`]+)`/g,(m,c)=>'<code>'+esc(c)+'</code>').replace(/\*\*([^*]+)\*\*/g,'<strong>$1</strong>').replace(/\[([^\]]+)\]\(([^)]+)\)/g,'<a href="$2">$1</a>')}
function md2html(md){const L=md.replace(/\r/g,'').split('\n');let h='',i=0;while(i<L.length){let ln=L[i];
  if(/^```/.test(ln)){const info=ln.replace(/^```/,'').trim();let c='';i++;while(i<L.length&&!/^```/.test(L[i])){c+=L[i]+'\n';i++;}i++;if(/^mermaid/i.test(info)&&window.mermaidLite){h+=window.mermaidLite(c.trim());}else{h+='<pre><code>'+esc(c)+'</code></pre>';}continue;}
  if(/^#{1,3}\s/.test(ln)){const lv=ln.match(/^#+/)[0].length;h+='<h'+lv+'>'+inl(esc(ln.replace(/^#+\s/,'')))+'</h'+lv+'>';i++;continue;}
  if(/^>\s?/.test(ln)){let q='';while(i<L.length&&/^>\s?/.test(L[i])){q+=L[i].replace(/^>\s?/,'')+' ';i++;}h+='<blockquote>'+inl(esc(q.trim()))+'</blockquote>';continue;}
  if(/^[-*]\s/.test(ln)){let it='';while(i<L.length&&/^[-*]\s/.test(L[i])){it+='<li>'+inl(esc(L[i].replace(/^[-*]\s/,'')))+'</li>';i++;}h+='<ul>'+it+'</ul>';continue;}
  if(ln.trim()===''){i++;continue;}
  let p=ln;i++;while(i<L.length&&L[i].trim()!==''&&!/^(#{1,3}\s|[-*]\s|>\s?|```)/.test(L[i])){p+=' '+L[i];i++;}h+='<p>'+inl(esc(p))+'</p>';}
  return h;}
function fmt(d){try{return new Date(d).toLocaleDateString('en-US',{month:'short',year:'numeric'})}catch(e){return ''}}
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
    fetch('/blog/'+slug+'.md').then(r=>r.ok?r.text():Promise.reject()).then(t=>{ prose.innerHTML=md2html(t) }).catch(()=>{ prose.innerHTML='<p>'+esc(post.excerpt||'')+'</p><p class="mono" style="color:var(--fg-3)">Full article loads from <code>/blog/'+slug+'.md</code>.</p>' }) }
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
 try { if (localStorage.getItem(THEME_KEY)==='light') light.value=true } catch(e){};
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
}.pcx *{box-sizing:border-box}.pcx{scroll-behavior:smooth}.pcx{margin:0;background:var(--ink);color:var(--fg);font-family:var(--sans);-webkit-font-smoothing:antialiased;overflow-x:hidden}.pcx a{color:inherit;text-decoration:none}.pcx ::selection{background:rgba(0,205,171,.3);color:#fff}.pcx .bg-bloom{position:fixed;z-index:0;pointer-events:none;filter:blur(90px);opacity:.4}.pcx .bloom-1{top:-240px;right:-160px;width:560px;height:560px;border-radius:50%;background:radial-gradient(circle,rgba(0,205,171,.24),transparent 64%)}.pcx .mono{font-family:var(--mono)}.pcx .teal{color:var(--teal)}.pcx #prog{position:fixed;top:0;left:0;height:2px;width:0;z-index:60;background:linear-gradient(90deg,var(--teal-deep),var(--teal),var(--teal-2));box-shadow:0 0 12px rgba(0,205,171,.7);transition:width .1s linear}.pcx nav{position:sticky;top:0;z-index:40;border-bottom:1px solid var(--line);background:rgba(7,11,14,.78);backdrop-filter:blur(14px)}.pcx .nwrap{max-width:1180px;margin:0 auto;padding:0 28px;display:flex;align-items:center;justify-content:space-between;height:64px}.pcx .brand{display:flex;align-items:center;gap:11px}.pcx .brand img{width:34px;height:34px;border-radius:9px;box-shadow:0 0 0 1px var(--line-teal),0 6px 18px -6px rgba(0,205,171,.5)}.pcx .brand b{font-size:18px;font-weight:700}.pcx .brand .tag{font-family:var(--mono);font-size:10px;letter-spacing:.2em;color:var(--fg-3);border:1px solid var(--line);padding:2px 7px;border-radius:5px}.pcx .nav-links{display:flex;align-items:center;gap:4px}.pcx .nav-links a{font-size:14px;color:var(--fg-2);padding:8px 13px;border-radius:9px;transition:.2s}.pcx .nav-links a:hover{color:var(--fg);background:rgba(255,255,255,.04)}.pcx .nav-links a.active{color:var(--teal);background:rgba(0,205,171,.1)}.pcx .nav-cta{display:flex;align-items:center;gap:11px}.pcx .theme-tgl{display:inline-flex;align-items:center;justify-content:center;width:36px;height:36px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-2);cursor:pointer;transition:.2s}.pcx .theme-tgl:hover{border-color:var(--line-teal);color:var(--teal)}.pcx .theme-tgl svg{width:18px;height:18px}.pcx .btn-ghost{display:inline-flex;align-items:center;gap:8px;font-size:13px;font-weight:600;color:var(--fg);border:1px solid var(--line-2);padding:8px 14px;border-radius:10px;transition:.2s}.pcx .btn-ghost:hover{border-color:var(--line-teal);background:rgba(0,205,171,.06)}.pcx .btn-ghost svg{width:15px;height:15px}.pcx .art{max-width:760px;margin:0 auto;padding:48px 28px 90px;position:relative;z-index:2}.pcx .back{display:inline-flex;align-items:center;gap:8px;font-family:var(--mono);font-size:12px;color:var(--fg-3);margin-bottom:26px;transition:.2s}.pcx .back:hover{color:var(--teal)}.pcx .ameta{display:flex;align-items:center;gap:11px;font-family:var(--mono);font-size:12px;color:var(--fg-3);margin-bottom:16px}.pcx .ameta .cat{color:var(--teal);border:1px solid var(--line-teal);border-radius:5px;padding:2px 8px}.pcx .atitle{font-size:clamp(30px,4vw,46px);line-height:1.08;letter-spacing:-.022em;font-weight:700;margin:0 0 16px;color:var(--teal)}.pcx .alede{font-size:19px;line-height:1.6;color:var(--fg-2);margin:0 0 14px}.pcx .arule{height:1px;background:var(--line);margin:28px 0 34px}.pcx .prose p{font-size:16.5px;line-height:1.75;color:var(--fg-2);margin:0 0 18px}.pcx .prose h2{font-size:25px;font-weight:700;letter-spacing:-.01em;margin:40px 0 14px;color:var(--teal)}.pcx .prose h3{font-size:19px;font-weight:600;margin:28px 0 10px;color:var(--fg)}.pcx .prose ul,.pcx .prose ol{margin:0 0 18px;padding-left:22px}.pcx .prose li{font-size:16.5px;line-height:1.7;color:var(--fg-2);margin:7px 0}.pcx .prose a{color:var(--teal);text-decoration:underline;text-underline-offset:2px}.pcx .prose strong{color:var(--fg)}.pcx .prose code{font-family:var(--mono);font-size:13.5px;color:var(--teal);background:rgba(0,205,171,.08);padding:2px 6px;border-radius:5px}.pcx .prose pre{background:rgba(7,11,14,.7);border:1px solid var(--line);border-radius:12px;padding:18px;overflow:auto;margin:0 0 20px}.pcx .prose pre code{color:var(--fg);background:none;padding:0;font-size:13.5px;line-height:1.6}.pcx .prose blockquote{margin:0 0 18px;padding:6px 20px;border-left:3px solid var(--line-teal);color:var(--fg-3);font-style:italic}.pcx .endcta{margin-top:50px;border:1px solid var(--line);border-radius:16px;background:rgba(14,22,28,.5);padding:26px 28px;display:flex;align-items:center;justify-content:space-between;gap:18px;flex-wrap:wrap}.pcx .endcta b{font-size:17px}.pcx .endcta p{margin:4px 0 0;font-size:14px;color:var(--fg-2)}.pcx .btn-primary{display:inline-flex;align-items:center;gap:9px;background:var(--teal);color:#04231d;font-weight:600;font-size:14px;border-radius:11px;padding:11px 20px;box-shadow:0 10px 24px -10px rgba(0,205,171,.7);transition:.2s;white-space:nowrap}.pcx .btn-primary:hover{background:var(--teal-2)}.pcx .more-grid{margin-top:54px}.pcx .more-grid h4{font-family:var(--mono);font-size:11px;letter-spacing:.16em;text-transform:uppercase;color:var(--fg-3);margin:0 0 16px}.pcx .mg{display:grid;grid-template-columns:1fr 1fr;gap:16px}.pcx .mcard{border:1px solid var(--line);border-radius:14px;background:rgba(14,22,28,.5);padding:18px;transition:.2s}.pcx .mcard:hover{border-color:var(--line-teal)}.pcx .mcard .c{font-family:var(--mono);font-size:11px;color:var(--teal);margin-bottom:7px}.pcx .mcard b{font-size:15px;line-height:1.3;display:block}.pcx footer{position:relative;z-index:2;border-top:1px solid var(--line);padding:34px 0;margin-top:30px}.pcx .fwrap{max-width:1180px;margin:0 auto;padding:0 28px;display:flex;justify-content:space-between;gap:18px;flex-wrap:wrap;font-family:var(--mono);font-size:12px;color:var(--fg-4)}.pcx .fwrap a{color:var(--fg-2)}.pcx .fwrap a:hover{color:var(--teal)}.pcx.light{--ink:#EDF3F2;--ink-2:#fff;--surface:#fff;--surface-2:#f2f7f6;--surface-3:#e7eeed;--line:rgba(12,38,36,.10);--line-2:rgba(12,38,36,.16);--line-teal:rgba(0,150,127,.34);--fg:#08191C;--fg-2:#44585E;--fg-3:#71848A;--fg-4:#A7B6B9;--teal-deep:#0a7d69;background:#EDF3F2}.pcx.light .teal,.pcx.light .ameta .cat,.pcx.light .prose a,.pcx.light .prose code,.pcx.light .mcard .c,.pcx.light .atitle,.pcx.light .prose h2{color:#0a8f78}.pcx.light .bloom-1{background:radial-gradient(circle,rgba(0,205,171,.14),transparent 64%)}.pcx.light nav{background:rgba(255,255,255,.82)}.pcx.light .nav-links a:hover{background:rgba(12,38,36,.05)}.pcx.light .nav-links a.active{background:rgba(0,205,171,.12);color:#0a7d69}.pcx.light .btn-ghost{color:#0a1a1e}.pcx.light .btn-primary{color:#04231d}.pcx.light .prose pre{background:#0b1418}.pcx.light .prose pre code{color:#EAF1F3}.pcx.light .endcta,.pcx.light .mcard{background:#fff}@media(max-width:680px){.pcx .nav-links{display:none}.pcx .mg{grid-template-columns:1fr}}
.pcx .mmd{margin:0 0 22px;border:1px solid var(--line);border-radius:14px;background:radial-gradient(ellipse 70% 90% at 50% 30%,rgba(0,205,171,.05),transparent 70%),var(--surface);padding:22px 18px;overflow-x:auto}.pcx .mmd-svg{display:block;width:100%;height:auto;min-width:420px;font-family:var(--sans)}.pcx .mmd-node{fill:var(--surface-2);stroke:var(--line-2);stroke-width:1.2}.pcx .mmd-db{fill:var(--surface-3);stroke:var(--line-2);stroke-width:1.2}.pcx .mmd-db-top{fill:var(--surface-2);stroke:var(--line-2);stroke-width:1.2}.pcx .mmd-dec{fill:var(--surface-3);stroke:var(--line-teal);stroke-width:1.3}.pcx .mmd-t{fill:var(--fg);font-size:13px;font-weight:600;font-family:var(--sans)}.pcx .mmd-t2{fill:var(--fg-2);font-size:11px;font-family:var(--mono)}.pcx .mmd-edge{fill:none;stroke:var(--line-teal);stroke-width:1.6}.pcx .mmd-dashed{stroke-dasharray:5 4;opacity:.85}.pcx .mmd-arrowhead{fill:var(--teal)}.pcx .mmd-elabel{fill:var(--teal);font-size:11px;font-family:var(--mono)}.pcx .mmd-elabel-bg{fill:var(--ink);stroke:var(--line);stroke-width:1}.pcx .mmd-lane{fill:var(--surface-2);stroke:var(--line-teal);stroke-width:1.2}.pcx .mmd-life{stroke:var(--line-2);stroke-width:1;stroke-dasharray:3 5}.pcx .mmd-note{fill:rgba(0,205,171,.1);stroke:var(--line-teal);stroke-width:1}.pcx .mmd-note-t{fill:var(--fg-2);font-size:11px;font-family:var(--mono)}.pcx .mmd-fallback{background:var(--surface);border:1px solid var(--line);border-radius:12px;padding:16px;overflow:auto;font-family:var(--mono);font-size:12.5px;color:var(--fg-2)}.pcx .mmd-named{display:flex;align-items:center;gap:16px}.pcx .mmd-named-ic{width:46px;height:46px;border-radius:12px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center}.pcx .mmd-named-ic svg{width:24px;height:24px}.pcx .mmd-named-t{font-size:16px;font-weight:600;color:var(--fg)}.pcx .mmd-named-s{font-size:12px;color:var(--fg-3);font-family:var(--mono)}

</style>

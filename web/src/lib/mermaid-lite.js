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

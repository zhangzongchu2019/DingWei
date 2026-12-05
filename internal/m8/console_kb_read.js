'use strict';
// Independent, deliberately small read-only KB renderer. Untrusted snippet/body
// text is never assigned to HTML; anchors are text, no remote resource is fetched.
(function () {
 const form=document.getElementById('search'), message=document.getElementById('message'), hitsEl=document.getElementById('hits'), detailEl=document.getElementById('detail');
 let generation=0, pending=null;
 function clear(){generation++;if(pending)pending.abort();hitsEl.replaceChildren();detailEl.replaceChildren();message.textContent='';}
 function coordinate(a){return a.ref+'@'+a.commit+':'+a.path+'#'+a.chunk;}
 function metaLine(h){const a=h.anchor||{},m=h.meta||{};return [m.state||'',m.domain_level||'',m.visibility||'','索引 '+(a.indexed_at||'')].filter(Boolean).join(' · ');}
 // escaped renders untrusted text as a text node, never HTML. Mutation tests
 // remove precisely this protection and assert an injected DOM node is absent.
 function escaped(parent,text){parent.append(document.createTextNode(text));}
 function renderHits(page){
  hitsEl.replaceChildren();const hits=page.hits||[];
  for(const h of hits){
   const li=document.createElement('li');
   const a=document.createElement('a');a.className='coordinate';a.href='#detail';a.textContent=coordinate(h.anchor);
   a.addEventListener('click',e=>{e.preventDefault();loadDetail(h.anchor.ref,h.reference);});
   const pre=document.createElement('pre');pre.className='snippet';escaped(pre,h.snippet);
   const meta=document.createElement('p');meta.className='meta';meta.textContent=metaLine(h);
   li.append(a,pre,meta);hitsEl.append(li);
  }
  return hits.length;
 }
 function renderDetail(doc){
  detailEl.replaceChildren();const a=doc.anchor||{},m=doc.meta||{};
  const head=document.createElement('p');head.className='coordinate';head.textContent=coordinate(a);
  const meta=document.createElement('p');meta.className='meta';meta.textContent=[m.state||'',m.domain_level||'',m.visibility||'','代 '+(a.generation||''),'索引 '+(a.indexed_at||'')].filter(Boolean).join(' · ');
  const anchors=document.createElement('ul');anchors.className='anchors';
  for(const an of (a.anchors||[])){const li=document.createElement('li');li.textContent=(an.type||'')+' '+(an.uri||(an.ref+'@'+an.commit+':'+an.path));anchors.append(li);}
  const pre=document.createElement('pre');pre.className='body';escaped(pre,doc.text||'');
  detailEl.append(head,meta,anchors,pre);
 }
 async function loadDetail(ref,reference){
  const mine=generation;if(pending)pending.abort();pending=new AbortController();detailEl.replaceChildren();message.textContent='读取中…';
  try{const r=await fetch('/api/console/kb-fetch?'+new URLSearchParams({ref,reference}),{credentials:'same-origin',cache:'no-store',signal:pending.signal});const data=await r.json();if(mine!==generation)return;
   if(!r.ok){message.textContent=data.error||'读取失败';detailEl.replaceChildren();return;}
   renderDetail(data);message.textContent='只读详情';
  }catch(e){if(mine===generation&&e.name!=='AbortError')message.textContent='检索服务不可用或超时';}
 }
 async function search(q){
  clear();const mine=generation;pending=new AbortController();message.textContent='检索中…';
  try{const r=await fetch('/api/console/kb-read?'+new URLSearchParams({q}),{credentials:'same-origin',cache:'no-store',signal:pending.signal});const data=await r.json();if(mine!==generation)return;
   if(!r.ok){message.textContent=data.error||'检索失败';return;}
   const n=renderHits(data);message.textContent='只读 · 命中 '+n;
  }catch(e){if(mine===generation&&e.name!=='AbortError')message.textContent='检索服务不可用或超时';}
 }
 form.addEventListener('input',clear);
 form.addEventListener('submit',e=>{e.preventDefault();const q=new FormData(form).get('q');if(q)search(String(q));});
 // Export pure policy + renderer only for the local browser security harness.
 window.DwKBRead={coordinate,renderHits,renderDetail,escaped};
})();

(()=>{'use strict';
const seat=document.getElementById('rulesSeat'),feedback=document.getElementById('rulesFeedback'),available=document.getElementById('rulesAvailable'),reports=document.getElementById('rulesReports');let generation=0;
const phases=Object.freeze({fetching:'正在获取',verified:'已校验下载',configured:'已配置',loader_confirmed:'加载器确认（上报）',degraded_cache:'已验证缓存',blocked:'启动已阻止',update_pending:'待下次启动'});
const confidence=Object.freeze({none:'无加载证据',adapter_configured:'适配器已配置',loader_confirmed:'加载器确认（上报）',client_reported:'客户端自报'});
const own=(map,key,fallback)=>Object.prototype.hasOwnProperty.call(map,key)?map[key]:fallback;
function line(parent,label,value){const p=document.createElement('p');p.textContent=label+String(value??'未知');parent.append(p);}
function card(){const a=document.createElement('article');return a;}
async function request(path){const r=await fetch(path,{credentials:'same-origin',cache:'no-store'});if(!r.ok)throw new Error('unavailable');return await r.json();}
async function refresh(){const current=++generation;available.replaceChildren();reports.replaceChildren();feedback.textContent='正在读取…';try{
 if(!seat.options.length){const data=await request('/api/console/default-rules/status');if(current!==generation)return;(data.agents||[]).forEach(a=>{const o=document.createElement('option');o.value=a.agent_id;o.textContent=a.name;seat.append(o);});}
 if(!seat.value){feedback.textContent='暂无可查看的本人席位';return;}
 const data=await request('/api/console/default-rules/status?agent='+encodeURIComponent(seat.value));if(current!==generation)return;
 const a=card();line(a,'平台可用版本：',data.available?.version);line(a,'发布序号：',data.available?.activation_seq);available.append(a);
 const items=Array.isArray(data.observations)?data.observations:[];
 items.forEach(item=>{const r=item.report||{},a=card();line(a,'状态：',item.status==='stale'?'报告已过期':own(phases,r.state,'未知'));line(a,'已配置版本：',r.confidence==='none'?'尚未确认配置':r.version);line(a,'已下载版本：',r.version);line(a,'证据：',own(confidence,r.confidence,'无加载证据'));line(a,'来源：',item.source==='mcp'?'MCP 客户端自报（最近一次报告）':'helper 自报');line(a,'最后接收：',item.received_at);if(r.using_cache)line(a,'降级：','使用校验缓存，启动时缓存年龄 '+r.cache_age_sec+' 秒');if(r.pending_seq)line(a,'待下次启动的发布序号：',r.pending_seq);if(r.overlay)line(a,'项目／编组版本：',r.overlay.version);reports.append(a);});
 feedback.textContent=items.length?'报告只作观测；当前会话的规则不会热替换':'尚无有效加载报告（未知）';
 }catch(_){if(current===generation){available.replaceChildren();reports.replaceChildren();feedback.textContent='读取失败，加载状态未知，请稍后刷新';}}}
seat.onchange=refresh;document.getElementById('rulesRefresh').onclick=refresh;refresh();setInterval(refresh,30000);
})();

// Real Console DOM and iframe lifecycle; isolated HTTP contract fixture.
const assert=require('assert'),http=require('http'),fs=require('fs'),path=require('path');
const {execFileSync}=require('child_process'),{chromium,webkit}=require('playwright');
const root=path.join(__dirname,'..'),args=process.argv.slice(2),cut=(args.find(x=>x.startsWith('--mutate='))||'').split('=')[1]||'';
let html=execFileSync('go',['run','./view-service/console-hosted-page-fixture'],{cwd:process.env.P2A_CONSOLE_SOURCE_ROOT||root,encoding:'utf8',env:{...process.env,DW_CONSOLE_HOSTED_FIXTURE:'0',DW_CONSOLE_HOSTED_ACCESS_FIXTURE:'0'}});
const replace=(a,b)=>{assert(html.includes(a),'mutation anchor absent '+cut);html=html.replace(a,b)};
if(cut==='stale')replace('stale=b.stale||expired','stale=false');
if(cut==='subject')replace('x.agent_id!==expected','false');
if(cut==='no-store')replace("'/delivery-backlog',{cache:'no-store',signal:controller.signal}","'/delivery-backlog',{signal:controller.signal}");
const agents=Array.from({length:6},(_,i)=>({agent_id:'p2a-agent-'+i,full_name:'seat'+i+'.owner',name:'seat'+i,online:true,origin:'selfhost',state:'active'}));
let sample={hub_queued:5,receiver_local_pending:7,receiver_busy:true,receiver_long_turn:false,oldest_pending_age_seconds:1900,as_of:'2026-12-03T00:00:00Z',stale:false};
let budget=15000,level='notice',subject=null,status=200,posts=0;const sockets=new Set();
const json=(s,x,code=200)=>{s.writeHead(code,{'Content-Type':'application/json','Cache-Control':'no-store'});s.end(JSON.stringify(x))};
const server=http.createServer((q,s)=>{const u=new URL(q.url,'http://fixture'),p=u.pathname;
 if(q.method==='POST'){posts++;return json(s,{error:'no business POST'},405)}
 if(p==='/console'){s.writeHead(200,{'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'});return s.end(html)}
 if(p==='/console/pwa/client.js'){s.writeHead(200,{'Content-Type':'application/javascript'});return s.end(fs.readFileSync(path.join(root,'internal/m8/pwa-assets/client.js')))}
 if(p==='/api/console/agents')return json(s,{agents});
 if(p==='/api/console/agent-groups')return json(s,{groups:[],owned_agents:[]});
 if(p==='/api/console/temp-groups')return json(s,{temp_groups:[]});
 if(p==='/api/console/platform')return json(s,{role:'owner',actions:[],items:[],feishu_bound:true});
 if(p.endsWith('/delivery-backlog')){const full=decodeURIComponent(p.split('/')[4]),ag=agents.find(a=>a.full_name===full);return json(s,{agent_id:subject||ag?.agent_id,receiver_backlog:sample,receiver_backlog_level:level,receiver_backlog_valid_for_ms:budget},status)}
 if(p.startsWith('/view/')){s.writeHead(200,{'Content-Type':'text/html; charset=utf-8'});return s.end('<!doctype html><textarea id=draft></textarea><script>parent.postMessage({protocol:"dw-view-refresh/v1",type:"ready",instance:new URLSearchParams(location.search).get("view_refresh_instance")},location.origin)</script>')}
 return json(s,{items:[]});
});server.on('connection',s=>{sockets.add(s);s.on('close',()=>sockets.delete(s))});
(async()=>{await new Promise(r=>server.listen(0,'127.0.0.1',r));const engine=args.includes('--webkit')?webkit:chromium;
 const browser=await engine.launch({headless:true,...(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE?{executablePath:process.env.PW_WEBKIT_EXECUTABLE}:{}),...(engine===chromium?{args:['--no-sandbox']}: {})});
 let passed=0,failed=0;const check=async(name,fn)=>{try{await fn();passed++;console.log('PASS '+name)}catch(e){failed++;console.log('FAIL '+name+' '+e.stack)}};
 try{const page=await browser.newPage({viewport:{width:1280,height:900}});
 await page.addInitScript(()=>{const f=window.fetch;window.backlogFetchOptions=[];window.fetch=function(url,opts){if(String(url).endsWith('/delivery-backlog'))window.backlogFetchOptions.push(opts?.cache);return f.call(this,url,opts)}});
 await page.goto('http://127.0.0.1:'+server.address().port+'/console');await page.waitForFunction(()=>typeof agentListSnapshot!=='undefined'&&agentListSnapshot.length===6);
 await check('DBL_PANEL_PRESENT',async()=>assert.strictEqual(await page.locator('#receiverBacklogPanel').count(),1,'DBL_PANEL_PRESENT'));
 if(!failed){
 await page.evaluate(()=>{for(let i=0;i<6;i++)openTab('seat'+i+'.owner')});
 await page.waitForFunction(()=>Array.from(tabs.values()).every(e=>e.pane.contentDocument?.querySelector('#draft')));
 await page.evaluate(()=>{window.backlogNeighbors=Array.from(tabs.entries()).slice(0,5).map(([name,e],i)=>{e.pane.contentDocument.querySelector('#draft').value='neighbor-draft-'+i;return {name,pane:e.pane,src:e.pane.src}})});
 const refresh=async()=>{await page.evaluate(()=>refreshReceiverBacklog());};
 const text=()=>page.locator('#receiverBacklogPanel').textContent();
 await check('DBL_VISIBLE_SEPARATE_COUNTS',async()=>{await refresh();const s=await text();assert(s.includes('Hub排队 5 条')&&s.includes('本地待注入 7 条')&&s.includes('正忙')&&s.includes('排队提示'),'DBL_VISIBLE_SEPARATE_COUNTS '+s)});
 await check('DBL_NO_STORE',async()=>assert((await page.evaluate(()=>window.backlogFetchOptions)).every(v=>v==='no-store'),'DBL_NO_STORE'));
 await check('DBL_UNKNOWN_NOT_ZERO',async()=>{sample={...sample,receiver_local_pending:null,receiver_busy:null,receiver_long_turn:null,as_of:null,stale:true};budget=0;await refresh();const s=await text();assert(s.includes('Hub排队 5 条')&&s.includes('本地待注入 未知')&&s.includes('接收方状态未知'),'DBL_UNKNOWN_NOT_ZERO '+s)});
 await check('DBL_LOCAL_EXPIRY_NOT_FRESH_ZERO',async()=>{sample={...sample,receiver_local_pending:0,receiver_busy:false,receiver_long_turn:false,as_of:'2026-12-03T00:00:00Z',stale:false};budget=120;await refresh();await page.waitForTimeout(250);const s=await text();assert(s.includes('本地待注入 未知'),'DBL_LOCAL_EXPIRY_NOT_FRESH_ZERO '+s)});
 await check('DBL_SUBJECT_MISMATCH',async()=>{subject='different-agent';sample={...sample,hub_queued:987654321};budget=15000;await refresh();assert(!(await text()).includes('987654321'),'DBL_SUBJECT_MISMATCH');subject=null;sample={...sample,hub_queued:5};});
 await check('DBL_LONG_TURN_AND_ALERT',async()=>{sample={...sample,receiver_local_pending:2,receiver_busy:true,receiver_long_turn:true,oldest_pending_age_seconds:15000,stale:false};level='alert';await refresh();const s=await text();assert(s.includes('积压告警')&&s.includes('长回合中'),'DBL_LONG_TURN_AND_ALERT '+s)});
 await check('DBL_READ_FAILURE_UNKNOWN',async()=>{status=503;await refresh();const s=await text();assert(s.includes('Hub排队 未知')&&s.includes('本地待注入 未知'),'DBL_READ_FAILURE_UNKNOWN '+s);status=200;});
 await check('DBL_FIVE_NEIGHBOR_DRAFTS_AND_FRAMES',async()=>assert(await page.evaluate(()=>window.backlogNeighbors.every((v,i)=>tabs.get(v.name).pane===v.pane&&v.pane.src===v.src&&v.pane.contentDocument.querySelector('#draft').value==='neighbor-draft-'+i)),'DBL_FIVE_NEIGHBOR_DRAFTS_AND_FRAMES'));
 await check('DBL_PLATFORM_TAB_AND_NO_POST',async()=>{assert.strictEqual(posts,0,'DBL_NO_POST');assert(!(await page.evaluate(()=>JSON.stringify([Object.entries(localStorage),Object.entries(sessionStorage)]))).includes('receiver_backlog'),'DBL_NO_PRIVATE_STORAGE');await page.evaluate(()=>Array.from(tabs.keys()).forEach(closeTab));assert(await page.locator('#receiverBacklogPanel').isHidden(),'DBL_CLOSED_TAB_NO_DATA')});
 }
 }finally{await browser.close();for(const s of sockets)s.destroy();await new Promise(r=>server.close(r))}
 console.log('DBL_BROWSER_RESULT '+JSON.stringify({engine:engine===webkit?'webkit':'chromium',passed,failed,mutation:cut}));process.exitCode=failed?2:0;
})().catch(e=>{console.error(e.stack);for(const s of sockets)s.destroy();server.close();process.exitCode=2});

// CSG：生产Console handler＋仓内renderer；真实墙钟30秒，双引擎，不连接生产。
const fs=require('fs'),path=require('path'),http2=require('http2'),os=require('os'),assert=require('assert');
const {execFileSync}=require('child_process'),{chromium,webkit}=require('playwright');
const root=process.cwd(),engine=process.argv.includes('--webkit')?webkit:chromium;
const arg=n=>{const i=process.argv.indexOf(n);return i<0?'':process.argv[i+1]};
const sourceRoot=arg('--source')||root,knife=arg('--knife'),only=arg('--case');
let html=execFileSync('go',['run','./view-service/console-hosted-page-fixture'],{cwd:sourceRoot,encoding:'utf8',env:{...process.env,DW_CONSOLE_HOSTED_FIXTURE:'0',DW_CONSOLE_HOSTED_ACCESS_FIXTURE:'0'}});
const mutate=(a,b)=>{assert(html.includes(a),'knife anchor missing: '+a);html=html.replace(a,b)};
if(knife==='remove-guard')mutate('function armViewStartup(session,e){','function armViewStartup(session,e){return;');
if(knife==='remove-origin')mutate('ev.origin!==location.origin||','');
if(knife==='transparent-notice')mutate('background:#fff;color:#222;text-align:center','background:transparent;color:#222;text-align:center');
if(knife==='remove-source')mutate('ev.source!==v.pane.contentWindow||','');
if(knife==='remove-instance')mutate('||d.instance!==v.pane.dataset.viewRefreshInstance','');
if(knife==='no-navigation')mutate('pane=createViewPane(session);', 'pane=old;');
if(knife==='discard-draft')mutate('if(startupReloadBlocked(e.pane)){','if(false){');
const renderer=fs.readFileSync(path.join(sourceRoot,'view-service/renderer-canary-sse.html'));
const names=['csg-target.zzc',...Array.from({length:5},(_,i)=>`csg-peer${i}.zzc`)];
const temp=fs.mkdtempSync(path.join(os.tmpdir(),'csg.')),sessions=new Set(),pending=new Set();let mode='normal',requests=[],browser,server;
const sleep=ms=>new Promise(r=>setTimeout(r,ms));const result=[];
(async()=>{try{
execFileSync('openssl',['req','-x509','-newkey','rsa:2048','-nodes','-keyout',temp+'/key','-out',temp+'/cert','-days','1','-subj','/CN=localhost'],{stdio:'ignore'});
server=http2.createSecureServer({key:fs.readFileSync(temp+'/key'),cert:fs.readFileSync(temp+'/cert'),allowHTTP1:false});server.on('session',s=>{sessions.add(s);s.on('close',()=>sessions.delete(s))});
server.on('request',async(req,res)=>{res.on('error',()=>{});const u=new URL(req.url,'https://fixture'),p=u.pathname;requests.push({method:req.method,path:p,http:req.httpVersion,at:Date.now(),mode});
const send=(b,type='application/json',head={})=>{if(res.destroyed)return;res.writeHead(200,{'content-type':type,'cache-control':'no-store',...head});res.end(Buffer.isBuffer(b)||typeof b==='string'?b:JSON.stringify(b))};
if(p==='/console')return send(html,'text/html; charset=utf-8');
if(p==='/api/console/agents')return send({agents:names.map(full_name=>({full_name,online:true,platform:'zzc'}))});
if(p.startsWith('/api/'))return send({items:[],groups:[]});
if(p.endsWith('/status'))return send({session:p.split('/')[2],readonly:p.split('/')[2]===names[0],auth_mode:'legacy',datetime_epoch_ms:Date.now()});
if(p.endsWith('/history'))return send({events:[],gaps:[],has_older:false,high_water:0,generation:'g'});
if(p.endsWith('/events')){res.writeHead(200,{'content-type':'text/event-stream'});res.write(': open\n\n');const beat=setInterval(()=>{if(!res.destroyed)res.write('event: heartbeat\ndata: {}\n\n')},1000);pending.add(res);res.on('close',()=>{clearInterval(beat);pending.delete(res)});return;}
if(/^\/view\/[^/]+$/.test(p)){
const target=p==='/view/'+names[0];
if(target&&mode==='partial'){const cut=renderer.indexOf(Buffer.from('  <script>\n    const timeline'));assert(cut>0);res.writeHead(200,{'content-type':'text/html; charset=utf-8','content-length':renderer.length});res.write(renderer.subarray(0,cut));pending.add(res);res.on('close',()=>pending.delete(res));return;}
if(target&&mode==='delay')await sleep(1200);
return send(renderer,'text/html; charset=utf-8',target&&mode==='csp'?{'content-security-policy':"script-src 'none'"}:{});
}return send({});});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const base='https://localhost:'+server.address().port;
const opts={headless:true};if(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE)opts.executablePath=process.env.PW_WEBKIT_EXECUTABLE;browser=await engine.launch(opts);
console.log(JSON.stringify({engine:engine.name(),version:browser.version(),sourceRoot,knife,deadline_ms:30000}));
for(const scenario of ['partial','csp','never','delay']){if(only&&!only.split(',').includes(scenario))continue;let ctx,p;const start=Date.now();try{
mode=scenario;const startRequest=requests.length;ctx=await browser.newContext({ignoreHTTPSErrors:true,viewport:{width:1280,height:900}});p=await ctx.newPage();const errors=[];p.on('pageerror',e=>errors.push(e.message));
await p.goto(base+'/console',{waitUntil:'domcontentloaded'});await p.evaluate(ns=>ns.forEach(n=>openTab(n)),names.slice(1));
async function frame(n){const e=await p.locator(`iframe[title="Agent view: ${n}"]`).elementHandle();return e.contentFrame();}
async function ready(n){await p.frameLocator(`iframe[title="Agent view: ${n}"]`).locator('#headerSessionName').filter({hasText:n}).waitFor({state:'attached',timeout:15000});const f=await frame(n);assert.equal(await f.locator('#headerSessionName').textContent(),n);return f;}
const peers=[];for(const n of names.slice(1)){const f=await ready(n);await p.evaluate(n=>activate(n),n);await f.locator('#humanInput').fill('NEIGHBOR_UNSENT');peers.push({n,origin:await f.evaluate(()=>performance.timeOrigin)});}
if(scenario==='never'){let intercepted=false;await p.route('**/view/csg-target.zzc?*',async route=>{if(!intercepted){intercepted=true;return;}await route.continue();});}
await p.evaluate(n=>openTab(n),names[0]);await p.waitForFunction(()=>document.querySelector('iframe[title="Agent view: csg-target.zzc"]'));const old=await p.evaluate(n=>({instance:tabs.get(n).pane.dataset.viewRefreshInstance,src:tabs.get(n).pane.src}),names[0]);
await p.evaluate(n=>{window.csgStartupFailureSeen=false;const el=tabs.get(n).startupNotice;if(el)new MutationObserver(()=>{if(!el.hidden&&getComputedStyle(el).display!=='none')window.csgStartupFailureSeen=true;}).observe(el,{attributes:true,attributeFilter:['hidden','style']});},names[0]);
if(scenario==='delay'){
 await ready(names[0]);if(html.includes('const VIEW_STARTUP_TIMEOUT_MS'))await p.waitForFunction(n=>tabs.get(n).startupReady===true,names[0],{timeout:15000});assert(!(await p.locator('.view-startup-notice:visible').count()),'within-deadline navigation must not show failure');assert.equal(await p.evaluate(()=>window.csgStartupFailureSeen),false,'within-deadline navigation must never flash a failure');
}else{
 // Same-instance wrong source; then same-source wrong instance/origin. None is readiness.
 await p.evaluate(n=>{const e=tabs.get(n),d={protocol:'dw-view-refresh/v1',type:'ready',instance:e.pane.dataset.viewRefreshInstance};dispatchEvent(new MessageEvent('message',{origin:location.origin,source:window,data:d}));dispatchEvent(new MessageEvent('message',{origin:'https://foreign.invalid',source:e.pane.contentWindow,data:d}));dispatchEvent(new MessageEvent('message',{origin:location.origin,source:e.pane.contentWindow,data:{...d,instance:'0'.repeat(32)}}));},names[0]);
 await p.waitForFunction(key=>{const n=tabs.get(key)?.startupNotice;return n&&!n.hidden&&getComputedStyle(n).display!=='none'},names[0],{timeout:34000}).catch(()=>{throw Error(scenario+': no visible startup failure after deadline')});
 const elapsed=Date.now()-start;assert(elapsed>=29000,'must exercise real deadline');
 for(const theme of ['light','dark']){
  await p.evaluate(t=>{document.documentElement.dataset.theme=t},theme);
  const contrast=await p.locator('.view-startup-notice:visible').evaluate(el=>{const st=getComputedStyle(el),parse=s=>s.match(/[0-9.]+/g).map(Number),bg=parse(st.backgroundColor),fg=parse(st.color),l=c=>c.slice(0,3).map(x=>x/255).map(x=>x<=.04045?x/12.92:((x+.055)/1.055)**2.4).reduce((a,v,i)=>a+v*[.2126,.7152,.0722][i],0),a=l(bg),b=l(fg);return {opaque:bg.length===3||bg[3]===1,ratio:(Math.max(a,b)+.05)/(Math.min(a,b)+.05)};});
  assert(contrast.opaque,'failure notice must be opaque in '+theme);assert(contrast.ratio>=4.5,'failure notice must remain readable in '+theme);
 }
 await p.evaluate(()=>{document.documentElement.dataset.theme='light'});
 const beforeReload=await p.evaluate(n=>tabs.get(n).pane.src,names[0]);assert.equal(beforeReload,old.src,'timeout must not navigate automatically');
 if(scenario==='csp'){
  const f=await frame(names[0]);await f.evaluate(()=>{document.getElementById('humanInput').disabled=false;document.getElementById('humanInput').value='TARGET_UNSENT'});
  await p.locator('.view-startup-notice:visible button').click();assert.equal(await p.evaluate(n=>tabs.get(n).pane.src,names[0]),old.src,'draft must prevent destructive reload');assert.equal(await f.locator('#humanInput').inputValue(),'TARGET_UNSENT');await f.evaluate(()=>{document.getElementById('humanInput').value=''});
 }
 mode='normal';
 await p.locator('.view-startup-notice:visible button').click();await ready(names[0]);await p.waitForFunction(n=>tabs.get(n).startupReady===true,names[0],{timeout:12000});
 const next=await p.evaluate(n=>({instance:tabs.get(n).pane.dataset.viewRefreshInstance,src:tabs.get(n).pane.src}),names[0]);assert.notEqual(next.instance,old.instance,'retry must replace instance');assert.notEqual(next.src,old.src,'retry must cause actual navigation');
 assert(!(await p.locator('.view-startup-notice:visible').count()),'successful retry must hide error');const restored=await frame(names[0]);assert(await restored.evaluate(()=>stats.readonly===true&&document.getElementById('humanInput').disabled),'reload must preserve read-only authorization');
}
for(const peer of peers){const f=await frame(peer.n);assert.equal(await f.evaluate(()=>performance.timeOrigin),peer.origin,'neighbor document retained');assert.equal(await f.locator('#humanInput').inputValue(),'NEIGHBOR_UNSENT','neighbor draft retained');}
assert(!requests.slice(startRequest).some(r=>r.method!=='GET'&&r.method!=='HEAD'),'guard must not send business POST');assert(requests.slice(startRequest).every(r=>r.http==='2.0'),'must use HTTP2');assert.deepEqual(errors,[],'no page exception');
await p.evaluate(n=>closeTab(n),names[0]);assert.equal(await p.locator('.view-startup-notice').count(),html.includes('const VIEW_STARTUP_TIMEOUT_MS')?5:0,'close removes target guard');
result.push({scenario,pass:true,elapsed_ms:Date.now()-start});console.log('CSG_PASS',JSON.stringify(result.at(-1)));
}catch(e){if(p){console.error('CSG_DEBUG',JSON.stringify(await p.evaluate(()=>({frames:[...document.querySelectorAll('#panes iframe')].map(x=>({src:x.src,html:x.contentDocument?.body?.innerText.slice(0,150)})),guard:[...tabs].map(([k,v])=>({k,ready:v.startupReady,failed:v.startupFailed}))})).catch(()=>({}))));console.error('CSG_REQUESTS',JSON.stringify(requests.slice(-20)));}result.push({scenario,pass:false,error:e.stack,elapsed_ms:Date.now()-start});console.error('CSG_FAIL',JSON.stringify(result.at(-1)));}finally{if(ctx)await ctx.close();}}
}finally{if(browser)await browser.close();for(const r of pending)r.destroy();for(const s of sessions)s.destroy();server?.close();fs.rmSync(temp,{recursive:true,force:true});}
console.log(JSON.stringify({engine:engine.name(),knife,result}));process.exitCode=result.some(x=>!x.pass)?1:0;
})().catch(e=>{console.error(e.stack);process.exitCode=1});

// Real EventSource -> byte-dropping HTTP proxy -> actual Python View -> synthetic Hub.
// No model/prod identities. --quick uses browser clock only for timer fault probes;
// the normal registered run measures three wall-clock idle minutes and a real 90s half-open window.
const fs=require('fs'),http=require('http'),http2=require('http2'),path=require('path'),os=require('os'),assert=require('assert');
const {spawn,execFileSync}=require('child_process');
const {chromium,webkit}=require('playwright');
const root=path.resolve(__dirname,'..'),args=process.argv.slice(2),arg=k=>args.find(a=>a.startsWith(k+'='))?.slice(k.length+1);
const engine=args.includes('--webkit')?webkit:chromium,quick=args.includes('--quick'),baseline=args.includes('--baseline');
const useHTTP2=args.includes('--http2');
const mutation=arg('--mutate')||'',only=arg('--case')||'',out=arg('--evidence');
const base='22887ead7f0a0ebe3721e6e5204291bb8bf94a6e',read=p=>baseline?execFileSync('git',['show',base+':'+p],{cwd:root,encoding:'utf8'}):fs.readFileSync(path.join(root,p),'utf8');
let renderer=read('view-service/renderer-canary-sse.html'),replacements=0;
function replace(a,b){const n=renderer.split(a).length-1;assert(n>=1,'mutation anchor must match at least once: '+mutation);renderer=renderer.replace(a,b);replacements+=1;}
switch(mutation){
 case '':break;
 case 'watchdog':replace('        if (!checkStreamLiveness() && eventSource) armStreamIdleCheck(generation);','        if (eventSource) armStreamIdleCheck(generation);');break;
 case 'heartbeat':replace("      eventSource.addEventListener('heartbeat', () => {\n        if (generation !== eventSourceGeneration) return;\n        noteStreamActivity();\n      });",'      /* removed heartbeat receipt */');break;
 case 'after':replace('      if (!lastEventEpoch) return base;','      if (true) return base;');break;
 case 'dedup':replace('          if (!admitEventId(msg.lastEventId)) return;','          admitEventId(msg.lastEventId);');break;
 case 'focus':replace("    window.addEventListener('focus', () => { checkStreamLiveness(); });",'    /* removed focus check */');break;
 case 'visibility':replace("    document.addEventListener('visibilitychange', () => { if (!document.hidden) checkStreamLiveness(); });",'    /* removed visibility check */');break;
 case 'send-before':replace('    async function submitInput(text) {\n      checkStreamLiveness();','    async function submitInput(text) {\n      /* removed pre-send check */');break;
 case 'send-after':replace('      } finally { checkStreamLiveness(); }','      } finally { /* removed post-send check */ }');break;
 case 'generation':replace("      eventSource.addEventListener('heartbeat', () => {\n        if (generation !== eventSourceGeneration) return;", "      eventSource.addEventListener('heartbeat', () => {");break;
 default:throw Error('unknown mutation '+mutation);
}
assert(!mutation||replacements>0,'mutation must modify product bytes');
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
const listen=s=>new Promise(r=>s.listen(0,'127.0.0.1',()=>r(s.address().port)));
const close=s=>new Promise(r=>{s.close(r);s.closeAllConnections?.();});
async function until(fn,ms=8000){const end=Date.now()+ms;while(Date.now()<end){if(await fn())return;await sleep(40);}throw Error('condition timed out');}
const results=[];let browser;
const environmentUnavailable=e=>e.message.includes('TLS support is not available')||(e.code==='ENOENT'&&e.syscall==='spawnSync openssl');
async function fixture(){
 const temp=fs.mkdtempSync(path.join(os.tmpdir(),'dw-idle-fixture-'));fs.writeFileSync(path.join(temp,'view_service.py'),read('view-service/view_service.py'));
 const streams=new Set(),requests=[],posts=[],h2Requests=[];let seq=0,drop=0,id=0,heartbeats=0;const events=[];
 function append(text){const ev={kind:'assistant_text',text,turn_id:'t'+(++seq),delivery_id:'d'+seq,ts:Date.now()};const frame=`id: ab12-${seq}\ndata: ${JSON.stringify(ev)}\n\n`;events.push({seq,frame});for(const res of streams)res.write(frame);return seq;}
 append('FIRST_IDLE_BODY');
 const upstream=http.createServer((req,res)=>{const u=new URL(req.url,'http://fixture');if(u.pathname.endsWith('/events')){res.writeHead(200,{'content-type':'text/event-stream','x-accel-buffering':'no'});res.flushHeaders();streams.add(res);const after=Number((u.searchParams.get('after')||'').split('-')[1]||0);for(const e of events)if(e.seq>after)res.write(e.frame);req.on('close',()=>streams.delete(res));return;}res.writeHead(200,{'content-type':'application/json'});res.end('{}');});
 const hubPort=await listen(upstream);
 // Actual View Service forwarding function, no credentials or online state; fixed synthetic session.
 const py=spawn('python3',['-u','-c',"import sys;sys.path.insert(0,sys.argv[1]);sys.path.append(sys.argv[2]);import view_service as v;from http.server import ThreadingHTTPServer;s=ThreadingHTTPServer(('127.0.0.1',0),v._Handler);print(s.server_port,flush=True);s.serve_forever()",temp,path.join(root,'view-service')],{env:{PATH:process.env.PATH,HOME:temp,PYTHONDONTWRITEBYTECODE:'1',TZ:'UTC',VS_SESSION:'idle.zzc',VS_HUB_INTERNAL:'http://127.0.0.1:'+hubPort,VS_STATE_FILE:path.join(temp,'state.json'),VS_COST_ACCOUNTING_MODE:'active'}});
 let stderr='';py.stderr.on('data',b=>stderr+=b);let buf='';const vsPort=await new Promise((resolve,reject)=>{py.stdout.on('data',b=>{buf+=b;const m=/^(\d+)\n/.exec(buf);if(m)resolve(Number(m[1]));});py.once('exit',c=>reject(Error('View exit '+c+' '+stderr)));}).catch(async e=>{py.kill();await close(upstream);fs.rmSync(temp,{recursive:true,force:true});throw e;});
 const proxies=new Set();const server=http.createServer((req,res)=>{const u=new URL(req.url,'http://fixture');const json=b=>{res.writeHead(200,{'content-type':'application/json'});res.end(JSON.stringify(b));};
  if(u.pathname==='/events'){const n=++id;requests.push({n,after:u.searchParams.get('after'),at:Date.now(),backend_http_version:req.httpVersion});res.writeHead(200,{'content-type':'text/event-stream','cache-control':'no-store','x-accel-buffering':'no'});res.flushHeaders();const remote=http.get(`http://127.0.0.1:${vsPort}/events`+u.search,up=>{up.on('data',b=>{if(n!==drop)res.write(b);});up.on('end',()=>res.end());up.on('error',()=>res.end());});remote.on('error',()=>res.end());proxies.add(remote);res.on('close',()=>{remote.destroy();proxies.delete(remote);});return;}
  if(u.pathname==='/input'&&req.method==='POST'){let b='';req.on('data',c=>b+=c);req.on('end',()=>{posts.push(JSON.parse(b));append(JSON.parse(b).text);json({ok:true});});return;}
  if(u.pathname==='/status')return json({session:'idle.zzc',agent_id:'synthetic-idle',state:'idle',auth_mode:'legacy',readonly:false,can_write:true});
  if(u.pathname==='/history'){res.writeHead(503);return res.end('{}');}
  if(u.pathname==='/'||u.pathname==='/renderer'){res.writeHead(200,{'content-type':'text/html'});return res.end(renderer);}
  return json({});
 });const port=await listen(server);
 let frontend=null,publicBase='http://127.0.0.1:'+port;const sessions=new Map();
 if(useHTTP2){
  const key=path.join(temp,'loopback.key'),cert=path.join(temp,'loopback.crt');
  execFileSync('openssl',['req','-x509','-newkey','rsa:2048','-nodes','-keyout',key,'-out',cert,'-subj','/CN=localhost','-addext','subjectAltName=IP:127.0.0.1,DNS:localhost','-days','1'],{stdio:'ignore'});
  frontend=http2.createSecureServer({key:fs.readFileSync(key),cert:fs.readFileSync(cert),allowHTTP1:false},(req,res)=>{
   const u=new URL(req.url,'https://fixture'),entry={method:req.method,path:u.pathname,inbox_lag_only:u.searchParams.has('inbox_lag_only'),at:Date.now(),http_version:req.httpVersion,stream_id:req.stream.id,session_id:sessions.get(req.stream.session)};
   h2Requests.push(entry);res.on('error',()=>{});res.on('close',()=>{entry.closed_at=Date.now();});
   const headers=Object.fromEntries(Object.entries(req.headers).filter(([k])=>!k.startsWith(':')&&!['connection','keep-alive','transfer-encoding','upgrade','host'].includes(k)));
   headers.host='127.0.0.1:'+port;
   const remote=http.request({host:'127.0.0.1',port,path:req.url,method:req.method,headers},up=>{
    entry.status=up.statusCode;const responseHeaders=Object.fromEntries(Object.entries(up.headers).filter(([k])=>!['connection','keep-alive','transfer-encoding','upgrade'].includes(k)));
    res.writeHead(up.statusCode,responseHeaders);res.flushHeaders();up.pipe(res);
   });remote.on('error',()=>res.destroy());res.on('close',()=>remote.destroy());req.pipe(remote);
  });
  frontend.on('session',session=>{sessions.set(session,sessions.size+1);session.on('error',()=>{});});
  const tlsPort=await listen(frontend);publicBase='https://127.0.0.1:'+tlsPort;
 }
 const heartbeat=()=>{heartbeats++;for(const res of streams)res.write(baseline?': ping\n\n':': ping\nevent: heartbeat\ndata: {}\n\n');};const timer=setInterval(heartbeat,30000);
 return {base:publicBase,requests,posts,h2Requests,heartbeat,append,drop:()=>{drop=id;return drop;},duplicate:()=>{for(const res of streams)res.write(events[0].frame);},get heartbeats(){return heartbeats;},async close(){clearInterval(timer);if(frontend){for(const session of sessions.keys())session.destroy();await close(frontend);}for(const res of streams)res.destroy();for(const p of proxies)p.destroy();await close(server);py.kill();await new Promise(r=>py.once('exit',r));await close(upstream);fs.rmSync(temp,{recursive:true,force:true});}};
}
async function run(name,fn){if(quick&&name==='natural-idle')return;if(only&&name!==only)return;const f=await fixture();const page=await browser.newPage({viewport:{width:1440,height:900},ignoreHTTPSErrors:useHTTP2});await page.addInitScript(()=>{window.__wire={errors:0,hb:0,open:0,objects:[]};const Native=window.EventSource;window.EventSource=class extends Native{constructor(...a){super(...a);window.__wire.objects.push(this);this.addEventListener('error',()=>window.__wire.errors++);this.addEventListener('open',()=>window.__wire.open++);this.addEventListener('heartbeat',()=>window.__wire.hb++);}};});
 const started=Date.now();try{if(quick)await page.clock.install();await page.goto(f.base+'/renderer'+(name==='managed'?'?console_mux=1&iframe_instance='+('a'.repeat(32)):''),{waitUntil:'domcontentloaded'});if(name!=='managed')await page.waitForFunction(()=>document.getElementById('timeline').textContent.includes('FIRST_IDLE_BODY'));await fn(page,f);if(useHTTP2){assert(f.h2Requests.length>0,'HTTP2 trace must exist');assert(f.h2Requests.every(x=>x.http_version==='2.0'),'HTTP2 must not silently downgrade');assert(f.requests.every(x=>x.backend_http_version==='1.1'),'modeled proxy upstream must really use HTTP1.1');}results.push({name,pass:true,elapsed_ms:Date.now()-started,requests:f.requests,h2_requests:f.h2Requests,posts:f.posts.length,wire:await page.evaluate(()=>({errors:__wire.errors,hb:__wire.hb,open:__wire.open}))});console.log('PASS',name,JSON.stringify(results.at(-1)));}catch(e){results.push({name,pass:false,error:e.message,environment_unavailable:environmentUnavailable(e),elapsed_ms:Date.now()-started,requests:f.requests,h2_requests:f.h2Requests});console.log(environmentUnavailable(e)?'ENVIRONMENT_UNAVAILABLE':'FAIL',name,e.message);}finally{await page.close();await f.close();}}
function checkHTTP2Polls(f,start){
 if(!useHTTP2||quick)return;
 const events=f.h2Requests.filter(x=>x.path==='/events'),first=events[0];
 const polls=f.h2Requests.filter(x=>x.path==='/status'&&x.inbox_lag_only&&x.at>=start&&x.status===200);
 assert(polls.length>=3,'HTTP2 stalled SSE must coexist with continuing successful inbox polls');
 // Browser connection pooling may put fetch and EventSource on different H2 sessions.
 assert(polls.every(x=>x.http_version==='2.0'),'status polling must really use HTTP2');
 const gaps=polls.slice(1).map((x,i)=>x.at-polls[i].at);assert(Math.max(0,...gaps)<=10000,'HTTP2 status polling must remain live during stalled SSE');
 console.log('HTTP2_STALL_STATUS',JSON.stringify({polls:polls.length,max_gap_ms:Math.max(0,...gaps),sse_session:first.session_id,shared_sse_session:polls.some(x=>x.session_id===first.session_id),sessions:[...new Set(polls.map(x=>x.session_id))]}));
}
async function stale(p){await p.evaluate(()=>{clearTimeout(streamIdleTimer);streamLastActivityAt=Date.now()-STREAM_IDLE_TIMEOUT_MS-1;});}
(async()=>{try{if(useHTTP2)execFileSync('openssl',['version'],{stdio:'ignore'});browser=await engine.launch({headless:true,...(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE?{executablePath:process.env.PW_WEBKIT_EXECUTABLE}:{}),...(engine===chromium?{args:['--no-sandbox']}: {})});
 await run('natural-idle',async(p,f)=>{assert(!quick,'natural idle must use wall clock');const start=Date.now();await sleep(180000);await p.locator('#humanInput').fill('AFTER_THREE_MINUTES');await p.locator('#sendBtn').click();await p.waitForFunction(()=>document.getElementById('timeline').textContent.includes('AFTER_THREE_MINUTES'));assert.equal(f.requests.length,1,'healthy named-heartbeat idle must not reconnect');assert(f.heartbeats>=5,'three minute idle must receive actual periodic heartbeats');console.log('IDLE_WALL_MS',Date.now()-start);});
 await run('half-open',async(p,f)=>{const old=f.drop();await p.locator('#humanInput').fill('HALF_OPEN_MISSING_BODY');await p.locator('#sendBtn').click();await until(()=>f.posts.length===1);await sleep(200);assert(!(await p.locator('#timeline').textContent()).includes('HALF_OPEN_MISSING_BODY'),'proxy must really drop output before recovery');assert.equal(await p.evaluate(()=>__wire.errors),0,'half-open must not emit onerror');const start=Date.now();if(quick){await p.clock.fastForward(91000);await p.clock.fastForward(2000);}await p.waitForFunction(()=>document.getElementById('timeline').textContent.includes('HALF_OPEN_MISSING_BODY'),{},{timeout:quick?6000:100000}).catch(async()=>{if(baseline){checkHTTP2Polls(f,start);console.log('BASELINE_BEFORE_RELOAD',JSON.stringify({wire:await p.evaluate(()=>({errors:__wire.errors,open:__wire.open,ready:__wire.objects.at(-1).readyState})),http2:useHTTP2}));await p.reload({waitUntil:'domcontentloaded'});await p.waitForFunction(()=>document.getElementById('timeline').textContent.includes('HALF_OPEN_MISSING_BODY'));console.log('BASELINE_RELOAD_RESTORES_MISSING_BODY');}throw Error('half-open missing output must recover without onerror');});checkHTTP2Polls(f,start);assert(f.requests.length>=2,'watchdog must create replacement connection');assert.equal(f.requests[1].after,'ab12-1','replacement must carry contiguous after cursor');assert.equal(f.posts.length,1,'reconnect must not resend input');assert.equal(await p.evaluate(()=>document.getElementById('timeline').textContent.split('HALF_OPEN_MISSING_BODY').length-1),1,'missing output must render once');assert((await p.locator('#timeline').textContent()).includes('FIRST_IDLE_BODY'),'existing body retained');console.log('HALF_OPEN_REPAIR',JSON.stringify({old,wall_ms:Date.now()-start,quick}));});
 await run('heartbeat',async(p,f)=>{await stale(p);await p.evaluate(()=>{reconnectAttempt=4;noteIntegrityIssue('history');window.__beforeCursor=lastContiguousSeq;});const before=Date.now();f.heartbeat();await sleep(250);assert(await p.evaluate(t=>streamLastActivityAt>=t,before),'named heartbeat refreshes transport age');assert.equal(await p.evaluate(()=>lastContiguousSeq),1,'heartbeat does not consume cursor');assert.equal(await p.evaluate(()=>reconnectAttempt),4,'heartbeat does not claim applied business recovery');assert.equal(await p.evaluate(()=>integrityIssue.kind),'history','heartbeat must not clear history warning');});
 for(const kind of ['focus','visibility'])await run(kind,async(p,f)=>{await stale(p);await p.evaluate(k=>{if(k==='focus')window.dispatchEvent(new Event('focus'));else document.dispatchEvent(new Event('visibilitychange'));},kind);await until(()=>f.requests.length>=2).catch(()=>{throw Error(kind+' stale stream must reconnect');});});
 await run('send-before',async(p,f)=>{await stale(p);let seen;await p.route('**/input',async route=>{seen=await p.evaluate(()=>eventSource===null);await route.continue();});await p.locator('#humanInput').fill('BEFORE');await p.locator('#sendBtn').click();await until(()=>f.posts.length===1);assert(seen,'pre-send stale stream must close before HTTP input');});
 await run('send-after',async(p,f)=>{f.drop();await p.route('**/input',async route=>{await stale(p);await route.continue();});await p.locator('#humanInput').fill('AFTER');await p.locator('#sendBtn').click();await until(()=>f.posts.length===1);await until(()=>p.evaluate(()=>eventSource===null)).catch(()=>{throw Error('post-send stale stream must close even after successful POST');});});
 await run('generation',async(p,f)=>{const value=await p.evaluate(()=>{const old=eventSource;connectEventStream();clearTimeout(streamIdleTimer);streamLastActivityAt=123;old.dispatchEvent(new MessageEvent('heartbeat',{data:'{}'}));return streamLastActivityAt;});assert.equal(value,123,'old-generation heartbeat cannot freshen replacement');});
 await run('dedup',async(p,f)=>{await p.evaluate(()=>connectEventStream());await until(()=>f.requests.length>=2);assert.equal(f.requests[1].after,'ab12-1','after cursor retained on direct recovery');await sleep(100);f.duplicate();await sleep(200);assert.equal(await p.evaluate(()=>document.getElementById('timeline').textContent.split('FIRST_IDLE_BODY').length-1),1,'recovery must not render seen event twice');});
 await run('managed',async(p,f)=>{assert.equal(await p.evaluate(()=>checkStreamLiveness()),false);await p.evaluate(()=>{window.dispatchEvent(new Event('focus'));document.dispatchEvent(new Event('visibilitychange'));});await sleep(100);assert.equal(f.requests.length,0,'managed projection must not open competing standalone stream');});
 await run('lifecycle',async(p,f)=>{await p.evaluate(()=>window.dispatchEvent(new PageTransitionEvent('pagehide')));assert(await p.evaluate(()=>eventSource===null&&streamIdleTimer===null),'pagehide clears stream and timer');await p.evaluate(()=>window.dispatchEvent(new PageTransitionEvent('pageshow',{persisted:true})));await until(()=>f.requests.length>=2);});
 }finally{if(browser)await browser.close();if(out){fs.mkdirSync(out,{recursive:true});fs.writeFileSync(path.join(out,'RESULT.json'),JSON.stringify({engine:engine.name(),browserVersion:browser?.version(),baseline,mutation,replacements,quick,http2:useHTTP2,results},null,2)+'\n');}}
 assert(results.length>0,'at least one registered case must execute');
 const failed=results.filter(x=>!x.pass).length;console.log(JSON.stringify({engine:engine.name(),browserVersion:browser?.version(),mutation,baseline,quick,http2:useHTTP2,passed:results.length-failed,failed}));process.exitCode=results.some(x=>!x.pass&&!x.environment_unavailable)?1:failed?3:0;
})().catch(e=>{console.error(environmentUnavailable(e)?'ENVIRONMENT_UNAVAILABLE: '+e.message:e);process.exitCode=environmentUnavailable(e)?3:1;});

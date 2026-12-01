const assert=require('node:assert/strict');
const fs=require('node:fs');const http=require('node:http');const path=require('node:path');
const {chromium,webkit}=require('playwright');
const engine=process.argv.includes('--webkit')?webkit:chromium;
const html=fs.readFileSync(path.join(__dirname,'renderer-canary-sse.html'),'utf8').replace('/* VS_INJECT_SAFETY */ false','true');
let registrationsAllowed=false,registrationDelay=0,holdActivity=false,delayedActivity=null;
const streams=new Set(),posts=[];const epoch='a'.repeat(32);
const server=http.createServer((req,res)=>{
 const url=new URL(req.url,'http://127.0.0.1');
 const json=o=>{res.writeHead(200,{'Content-Type':'application/json','Cache-Control':'no-store'});res.end(JSON.stringify(o));};
 if(url.pathname.endsWith('/events')){res.writeHead(200,{'Content-Type':'text/event-stream','Cache-Control':'no-store'});res.write(': heartbeat\n\n');streams.add(res);req.on('close',()=>streams.delete(res));return;}
 if(url.pathname.endsWith('/input')){let raw='';req.on('data',x=>raw+=x);req.on('end',()=>{const body=JSON.parse(raw);posts.push(body);if(body.input_safety?.action==='register'&&!registrationsAllowed){res.writeHead(503,{'Content-Type':'application/json'});res.end(JSON.stringify({ok:false}));return;}const answer=()=>json(body.input_safety?{ok:true,input_safety:{supported:true,state:'registered',lease_ms:10000}}:{ok:true});if(body.input_safety?.action==='register'&&body.input_safety.active&&holdActivity){delayedActivity={body,answer};return;}if(body.input_safety?.action==='register'&&registrationDelay)setTimeout(answer,registrationDelay);else answer();});return;}
 if(url.pathname.endsWith('/status'))return json({session:'safe.zzc',state:'idle',readonly:false,can_write:true,datetime_epoch_ms:Date.now()});
 if(url.pathname.endsWith('/history'))return json({items:[],gaps:[],has_older:false});
 if(url.pathname.endsWith('/page'))return json({page_id:'p1',page_token:'synthetic-page-token'});
 if(url.pathname.startsWith('/view/')){res.writeHead(200,{'Content-Type':'text/html; charset=utf-8'});res.end(html);return;}
 res.writeHead(404);res.end();
});
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
async function control(page,stage,transaction='b'.repeat(32),extra={}){await page.evaluate(d=>handleIncomingEvent({kind:'injection_safety',data:d}),{stage,transaction,epoch,source:'peer.zzc',...extra});}
(async()=>{
 await new Promise(r=>server.listen(0,'127.0.0.1',r));
 const launch={headless:true};if(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE)launch.executablePath=process.env.PW_WEBKIT_EXECUTABLE;
 const browser=await engine.launch(launch);console.log('ENGINE',engine.name(),browser.version());
 try{
 const context=await browser.newContext();await context.route('https://**',r=>r.abort());
 const page=await context.newPage();await page.goto(`http://127.0.0.1:${server.address().port}/view/safe.zzc?mock=1&unlocked=1`);
 await page.waitForFunction(()=>typeof handleIncomingEvent==='function'&&!stats.readonly);
 assert.equal(await page.locator('#humanInput').evaluate(e=>e.readOnly),true,'IS_UI_STARTUP_NOT_READY');
 registrationsAllowed=true;await control(page,'available');await page.waitForFunction(()=>inputSafety.leaseUntil>Date.now());
 assert(posts.some(x=>x.input_safety?.action==='register'&&x.input_safety.active===false),'IS_UI_EMPTY_ACTIVITY');
 const draft='  中文👩‍💻 draft\n第二行  ';const start=4,end=6;
 await page.evaluate(({draft,start,end})=>{const e=document.createElement('textarea');e.id='editOracle';document.body.appendChild(e);e.value=draft;e.focus();e.setSelectionRange(start,end,'backward');},{draft,start,end});
 await page.keyboard.insertText('新字');const oracle=await page.locator('#editOracle').evaluate(e=>({value:e.value,cursor:[e.selectionStart,e.selectionEnd]}));await page.locator('#editOracle').evaluate(e=>e.remove());
 await page.locator('#humanInput').fill(draft);await page.locator('#humanInput').focus();await page.evaluate(({start,end})=>humanInput.setSelectionRange(start,end,'backward'),{start,end});
 await page.waitForFunction(()=>inputSafety.registering===null);
 assert(posts.some(x=>x.input_safety?.action==='register'&&x.input_safety.active===true),'IS_UI_DRAFT_ACTIVITY');
 assert(posts.filter(x=>x.input_safety).every(x=>x.text===''&&!JSON.stringify(x).includes('第二行')),'IS_UI_ACTIVITY_NO_BODY');
 await control(page,'prepare');await page.waitForSelector('[data-input-safety-buffer]');
 assert.equal(await page.locator('#humanInput').inputValue(),'','IS_UI_CLEAR_BEFORE_PREPARED');
 await page.keyboard.insertText('新字');
 const expected=oracle.value;
 await control(page,'commit');assert.equal(await page.locator('#injectionSafetyNotice').textContent(),'已插入来自 peer.zzc 的消息','IS_UI_NOTICE');
 await sleep(250);assert.equal(await page.locator('#humanInput').inputValue(),'','IS_UI_ONE_SECOND_NOTICE');
 await page.waitForFunction(()=>inputSafety.tx===null);
 assert.equal(await page.locator('#humanInput').inputValue(),expected,'IS_UI_NATIVE_QUEUE_NOT_INTERLEAVED');
 assert.deepEqual(await page.locator('#humanInput').evaluate(e=>[e.selectionStart,e.selectionEnd]),oracle.cursor,'IS_UI_CURSOR');
 assert.equal(posts.filter(x=>!x.input_safety).length,0,'IS_UI_NO_AUTOMATIC_POST');console.log('PASS draft queue/cursor/notice/no POST');
 await page.locator('#humanInput').fill(draft);await page.evaluate(()=>humanInput.setSelectionRange(3,7,'backward'));
 await control(page,'prepare','c'.repeat(32));await control(page,'abort','c'.repeat(32));
 assert.equal(await page.locator('#humanInput').inputValue(),draft,'IS_UI_ABORT_RESTORE');
 assert.deepEqual(await page.locator('#humanInput').evaluate(e=>[e.selectionStart,e.selectionEnd,e.selectionDirection]),[3,7,'backward']);
 await page.evaluate(()=>humanInput.dispatchEvent(new CompositionEvent('compositionstart')));await control(page,'prepare','d'.repeat(32));
 assert.equal(await page.locator('[data-input-safety-buffer]').count(),0,'IS_UI_COMPOSING_NACK');
 await page.evaluate(()=>humanInput.dispatchEvent(new CompositionEvent('compositionend')));
 await control(page,'prepare','e'.repeat(32));
 await page.locator('[data-input-safety-buffer]').evaluate(e=>e.dispatchEvent(new CompositionEvent('compositionstart')));
 await control(page,'commit','e'.repeat(32));await sleep(1150);
 assert.equal(await page.locator('[data-input-safety-buffer]').count(),1,'IS_UI_COMPOSITION_NOT_DESTROYED');
 await page.locator('[data-input-safety-buffer]').evaluate(e=>e.dispatchEvent(new CompositionEvent('compositionend')));
 assert.equal(await page.locator('#humanInput').inputValue(),draft,'IS_UI_COMPOSITION_RESTORED');console.log('PASS abort/selection/IME boundaries');
 await control(page,'prepare','f'.repeat(32),{epoch:'0'.repeat(32)});assert.equal(await page.locator('[data-input-safety-buffer]').count(),0,'IS_UI_OLD_EPOCH');
 const neighbor=await context.newPage();await neighbor.goto(`http://127.0.0.1:${server.address().port}/view/other.zzc?mock=1&unlocked=1`);await neighbor.waitForFunction(()=>typeof handleIncomingEvent==='function'&&!stats.readonly);await control(neighbor,'available');await neighbor.waitForFunction(()=>inputSafety.leaseUntil>Date.now());await neighbor.locator('#humanInput').fill('NEIGHBOR_DRAFT');
 await control(page,'prepare','1'.repeat(32));await control(page,'abort','1'.repeat(32));
 assert.equal(await neighbor.locator('#humanInput').inputValue(),'NEIGHBOR_DRAFT','IS_UI_NEIGHBOR');
 const held=await page.evaluate(()=>{inputSafety.leaseUntil=0;syncInputSafetyReadiness();return {readonly:humanInput.readOnly,value:humanInput.value};});
 assert.equal(held.readonly,true,'IS_UI_EXPIRED_LEASE_NOT_READY');
 assert.equal(held.value,draft,'IS_UI_UNREADY_KEEPS_DRAFT');
 await page.evaluate(()=>registerInputSafety());assert.equal(await page.locator('#humanInput').evaluate(e=>e.readOnly),false,'IS_UI_REGISTERED_READY');
 await page.evaluate(async()=>{inputSafety.enabled=false;if(inputSafety.registering)await inputSafety.registering;});
 registrationDelay=11000;
 const stale=await page.evaluate(async()=>{inputSafety.enabled=true;inputSafety.leaseUntil=0;syncInputSafetyReadiness();const registered=await registerInputSafety();return {registered,readonly:humanInput.readOnly,value:humanInput.value};});
 registrationDelay=0;
 assert.equal(stale.registered,false,'IS_UI_LATE_REGISTRATION_NOT_READY');assert.equal(stale.readonly,true,'IS_UI_LATE_REGISTRATION_LOCKED');assert.equal(stale.value,draft,'IS_UI_LATE_REGISTRATION_KEEPS_DRAFT');
 await page.evaluate(()=>registerInputSafety());
 const leaving=await page.evaluate(()=>{window.dispatchEvent(new PageTransitionEvent('pagehide'));return humanInput.readOnly;});
 assert.equal(leaving,true,'IS_UI_PAGEHIDE_NOT_READY');
 const resumed=await page.evaluate(()=>{window.dispatchEvent(new PageTransitionEvent('pageshow',{persisted:true}));return {enabled:inputSafety.enabled,readonly:humanInput.readOnly,authReadonly:stats.readonly};});
 assert.equal(resumed.enabled,true,'IS_UI_RESUME_PROTECTION_ENABLED');
 assert.equal(resumed.readonly,true,'IS_UI_RESUME_NOT_READY');
 assert.equal(resumed.authReadonly,true,'IS_UI_RESUME_NOT_AUTH_BYPASS');
 // Legacy pagehide revokes the existing UI authorization. A protection lease
 // must not silently unlock it; a fresh load obtains the normal status again.
 registrationsAllowed=false;await page.reload();await page.waitForFunction(()=>typeof handleIncomingEvent==='function'&&!stats.readonly);
 assert.equal(await page.locator('#humanInput').evaluate(e=>e.readOnly),true,'IS_UI_RELOAD_NOT_READY');
 registrationsAllowed=true;await control(page,'available');await page.waitForFunction(()=>inputSafety.leaseUntil>Date.now()&&!humanInput.readOnly);
 assert.equal(posts.filter(x=>!x.input_safety).length,0,'IS_UI_RESUME_NO_AUTOMATIC_POST');
 console.log('PASS startup/lease expiry/page lifecycle readiness');
 // Do not wait for activity registration before beginning a delivery: this is
 // the ordering missed by the original test. The real Python coordinator is
 // used, not a JavaScript reimplementation of its authorization logic.
 const {spawn}=require('node:child_process');const readline=require('node:readline');
 const cleanEnv=Object.fromEntries(Object.entries(process.env).filter(([k])=>!k.startsWith('SH_')&&!k.startsWith('DINGWEI_')));
 const bridge=spawn(process.env.DW_HELPER_TEST_PYTHON||'python3',['-u','-B',path.join(__dirname,'../tools/verify-inject-safety-activity-bridge.py')],{env:cleanEnv,stdio:['pipe','pipe','pipe']});
 const pending=[];let bridgeError='';bridge.stderr.on('data',b=>bridgeError+=b);
 const lines=readline.createInterface({input:bridge.stdout});lines.on('line',line=>{const waiter=pending.shift();if(waiter)waiter.resolve(JSON.parse(line));});
 bridge.on('exit',code=>{while(pending.length)pending.shift().reject(new Error('activity fixture exit '+code+' '+bridgeError));});
 const rpc=action=>new Promise((resolve,reject)=>{pending.push({resolve,reject});bridge.stdin.write(JSON.stringify(action)+'\n');});
 try{
  await page.locator('#humanInput').fill('');await page.waitForFunction(()=>inputSafety.registering===null);
  holdActivity=true;await page.locator('#humanInput').fill('DELAYED_ACTIVITY_DRAFT');
  const until=Date.now()+3000;while(!delayedActivity&&Date.now()<until)await sleep(10);
  assert(delayedActivity,'IS_UI_ACTIVITY_FIXTURE_HELD');
  assert.equal(await page.evaluate(()=>inputSafety.registering!==null),true,'IS_UI_ACTIVITY_NOT_PREWAITED');
  assert.equal((await rpc({action:'begin'})).authorized,true,'IS_UI_IDLE_BEFORE_DELAYED_HINT');
  const late=await rpc({action:'activity',active:delayedActivity.body.input_safety.active,version:1});
  assert(late.received,'IS_UI_ACTIVITY_HINT_RECEIVED');
  assert.equal(late.authorized,false,'IS_UI_LATE_ACTIVITY_FAST_REVOKED');
  assert.equal((await rpc({action:'claim'})).held,true,'IS_UI_LATE_ACTIVITY_NO_CLI_WRITE');
  holdActivity=false;delayedActivity.answer();delayedActivity=null;
  await page.waitForFunction(()=>inputSafety.registering===null);
  assert.equal(await page.locator('#humanInput').inputValue(),'DELAYED_ACTIVITY_DRAFT','IS_UI_DELAYED_DRAFT_PRESERVED');
  assert.equal(posts.filter(x=>!x.input_safety).length,0,'IS_UI_DELAYED_NO_AUTOMATIC_POST');
  console.log('PASS delayed View activity / real helper fast revocation / zero write claim');
 }finally{
  holdActivity=false;if(delayedActivity){delayedActivity.answer();delayedActivity=null;}
  bridge.stdin.end();await new Promise(resolve=>bridge.exitCode!==null?resolve():bridge.once('exit',resolve));lines.close();
 }
 await page.evaluate(()=>{stats.readonly=true;});await control(page,'prepare','2'.repeat(32));assert.equal(await page.locator('[data-input-safety-buffer]').count(),0,'IS_UI_READONLY_NO_PREPARE');
 console.log('PASS old epoch/neighbor/readonly');await context.close();
 }finally{await browser.close();for(const s of streams)s.destroy();server.close();}
})().catch(e=>{console.error(e.stack||e);for(const s of streams)s.destroy();server.close();process.exitCode=2;});

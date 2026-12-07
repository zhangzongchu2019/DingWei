// P2d-c: real renderer DOM, Hub-authoritative public status projection.
const assert=require('assert'),fs=require('fs'),path=require('path');
const {chromium,webkit}=require('playwright');
const {finishRegression,regressionCollector,startRendererServer}=require('./renderer-regression-selfhost');
(async()=>{
 const args=process.argv.slice(2),cut=(args.find(x=>x.startsWith('--mutate='))||'').split('=')[1]||'';
 let html=fs.readFileSync(path.join(__dirname,'renderer-canary-sse.html'),'utf8');
 const replace=(a,b)=>{assert(html.includes(a),'mutation anchor absent '+cut);html=html.replace(a,b)};
 if(cut==='state')replace("else if (publicState === 'withdrawing' || publicState === 'withdrawn' || publicState === 'unknown')","else if (false)");
 if(cut==='unknown')replace("C1_DELIVERY_STATES.has(ev.delivery_state) ? ev.delivery_state : 'unknown'","ev.delivery_state");
 if(cut==='terminal')replace("'archived', 'withdrawn'].includes(norm.stage)","'archived'].includes(norm.stage)");
 const fixture=await startRendererServer(html);let browser;const engine=args.includes('--webkit')?webkit:chromium;
 try{
  try{browser=await engine.launch({headless:true,...(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE?{executablePath:process.env.PW_WEBKIT_EXECUTABLE}:{}),...(engine===chromium?{args:['--no-sandbox']}:{})});}
  catch(err){if(/missing dependencies|executable doesn't exist|browser.*not found/i.test(err.message||'')){console.error('ENVIRONMENT_UNAVAILABLE: '+err.message);process.exitCode=3;return}throw err}
  const page=await browser.newPage({viewport:{width:1280,height:900}}),errors=[];
  page.on('pageerror',e=>errors.push(e.message));
  await page.route('**/status',r=>r.fulfill({status:200,contentType:'application/json',body:JSON.stringify({session:'local-fixture',state:'idle',readonly:false,can_write:true})}));
  await page.route('**/events',r=>r.fulfill({status:200,contentType:'text/event-stream',body:''}));
  await page.goto(fixture.url+'?mock=1&unlocked=1',{waitUntil:'domcontentloaded'});
  const checks=regressionCollector();
  await page.evaluate(()=>{clearInterval(statusTimer);window.controlCalls=[];window.C2_CONTROL_TRANSPORT={send:async msg=>{controlCalls.push(msg);return {ok:true}}};applyStatusData({session:'local-fixture'});resetConversation();finishTimelineReplay(false)});
  const emit=ev=>page.evaluate(ev=>handleIncomingEvent(ev),ev);
  const input=id=>emit({schema_version:'delivery.v2',kind:'input_posted',message_id:'msg-'+id,delivery_id:id,text:'body '+id,stage:'helper_queued',delivery:{role:'primary'}});
  const update=(id,state,extra={})=>emit({schema_version:'delivery.v2',kind:'delivery_update',message_id:'msg-'+id,observed_delivery_id:id,delivery_stage:'helper_received',delivery_state:state,queue_position:null,terminal_reason:null,withdrawn:state==='withdrawn',cancellable:false,delivery:{role:'primary'},...extra});
  const reset=()=>page.evaluate(()=>{resetConversation();controlCalls=[];finishTimelineReplay(false)});
  await input('withdrawing');await update('withdrawing','withdrawing');
  await checks.check('P2D_WITHDRAWING_PUBLIC_FIELDS_NO_WRITE',async()=>{
   const row=page.locator('.waiting-item[data-delivery-id="withdrawing"]'),text=await row.innerText();
   assert(text.includes('撤回处理中')&&text.includes('等待接收方确认')&&text.includes('未自动重发'),'P2D_WITHDRAWING_PRESENTATION '+text);
   assert.strictEqual(await row.locator('button').count(),0,'P2D_CONSOLE_READ_ONLY');
   const norm=await page.evaluate(()=>waitingDeliveries.get('withdrawing').event._norm);
   assert.strictEqual(norm.deliveryState,'withdrawing');assert.strictEqual(norm.queuePosition,null);assert.strictEqual(norm.terminalReason,null);assert.strictEqual(norm.withdrawn,false);
   assert.deepStrictEqual(await page.evaluate(()=>controlCalls),[],'P2D_NO_AUTO_RESEND');
  });
  await reset();await input('future');await update('future','future_private_state');
  await checks.check('P2D_UNKNOWN_ENUM_NOT_ZERO_OR_RAW',async()=>{
   const row=page.locator('.waiting-item[data-delivery-id="future"]'),text=await row.innerText();
   assert(text.includes('Hub投递状态未知'),'P2D_UNKNOWN_PRESENTATION '+text);assert(!text.includes('future_private_state')&&!text.includes('位置 0'),text);
   const norm=await page.evaluate(()=>waitingDeliveries.get('future').event._norm);assert.strictEqual(norm.deliveryState,'unknown');assert.strictEqual(norm.queuePosition,null);
  });
  await reset();await input('position');await update('position','queued',{delivery_stage:'helper_queued',queue_position:2});
  await checks.check('P2D_QUEUE_POSITION_SAME_PUBLIC_FIELD',async()=>assert((await page.locator('.waiting-item[data-delivery-id="position"]').innerText()).includes('等待派发位置 2'),'P2D_QUEUE_POSITION'));
  await reset();await input('withdrawn');await update('withdrawn','withdrawn',{terminal_reason:'withdrawn_by_sender'});
  await checks.check('P2D_WITHDRAWN_TERMINAL_NO_REPLAY',async()=>{
   assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="withdrawn"]').count(),0,'P2D_WITHDRAWN_LEAVES_WAITING');
   const text=await page.locator('#timeline').innerText();assert(text.includes('body withdrawn')&&text.includes('已撤回')&&text.includes('未自动重发'),'P2D_WITHDRAWN_PRESENTATION '+text);
   assert.deepStrictEqual(await page.evaluate(()=>controlCalls),[],'P2D_NO_AUTO_RESEND');
  });
  await reset();await input('refused');await update('refused','admission_unknown',{delivery_status:'not_withdrawable',reason:'model_admission_unknown'});
  await checks.check('P2D_NOT_WITHDRAWABLE_HONEST_UNKNOWN',async()=>{
   const row=page.locator('.waiting-item[data-delivery-id="refused"]'),text=await row.innerText();
   assert(text.includes('未能确认撤回')&&text.includes('结果不明')&&text.includes('未自动重发'),'P2D_NOT_WITHDRAWABLE_PRESENTATION '+text);
   assert.strictEqual(await row.locator('.waiting-cancel-btn,.waiting-retry-btn').count(),0,'P2D_REFUSAL_HAS_NO_WRITE_ACTION');
   assert.deepStrictEqual(await page.evaluate(()=>controlCalls),[],'P2D_NO_AUTO_RESEND');
  });
  await reset();await input('legacy');await emit({schema_version:'delivery.v2',kind:'delivery_update',message_id:'msg-legacy',observed_delivery_id:'legacy',delivery_stage:'helper_received',delivery_status:'cancelled',cancellable:false});
  await checks.check('P2D_LEGACY_CANCEL_UNCHANGED',async()=>assert((await page.locator('#timeline').innerText()).includes('已取消'),'P2D_LEGACY_CANCEL'));
  await checks.check('NO_PAGE_ERRORS',async()=>assert.deepStrictEqual(errors,[]));
  checks.finish();console.log('P2D_DELIVERY_WITHDRAW_BROWSER_PASS '+JSON.stringify({engine:engine===webkit?'webkit':'chromium',checks:checks.total,mutation:cut}));
 }finally{if(browser)await browser.close();await fixture.close()}
})().catch(finishRegression);

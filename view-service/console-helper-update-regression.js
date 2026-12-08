// Actual production helper-update script in Chromium; all HTTP intercepted.
// This proves UI behavior, not real Hub/helper/container lifecycle.
const fs=require('node:fs'),path=require('node:path'),assert=require('node:assert/strict');
const {chromium}=require('playwright');
const source=fs.readFileSync(process.argv[2]||path.join(__dirname,'../internal/m8/console_helper_updates.js'),'utf8');
const go=fs.readFileSync(path.join(__dirname,'../internal/m8/console_auth.go'),'utf8');
const marker='const consolePageHTML = `',start=go.indexOf(marker),end=go.indexOf('`\n\nfunc (h *Hub) HandleConsoleAgents',start);assert(start>=0&&end>start);
const fullHTML=go.slice(start+marker.length,end)+'<script>'+source+'</script>';
const SHA='a'.repeat(64),NEW='b'.repeat(64);
const base=()=>({releases:[{sha256:SHA,version:'0.2.3.2',platform:'linux'}],agents:[
 {agent_id:'mine1',name:'One.owner',version:'0.2.3.1',eligible:true,online:true},
 {agent_id:'mine2',name:'Two.owner',version:'0.2.3.1',eligible:true,online:true},
 {agent_id:'old',name:'Legacy.owner',version:'0.2.3.0',eligible:false,reason:'manual_required'},
]});
(async()=>{
 const browser=await chromium.launch({channel:process.env.PW_CHANNEL||'chrome',headless:true,args:['--no-sandbox']});let passed=0;
 async function test(name,fn,full=false){const page=await browser.newPage();page.on('dialog',d=>d.accept());let snapshot=base(),gets=0,posts=[],fail=false,pending=null;
  await page.route('http://console.test/**',async route=>{
   const req=route.request();if(req.url()==='http://console.test/')return route.fulfill({contentType:'text/html; charset=utf-8',body:full?fullHTML:'<!doctype html><meta charset=utf-8><body><section id="agentRoster"><h3>Agent 列表</h3></section><script>'+source+'</script></body>'});
   if(full&&new URL(req.url()).pathname!=='/api/console/helper-updates')return route.fulfill({json:{items:[],role:'owner',agents:[{agent_id:'mine1',name:'One',session:'one',full_name:'One.owner',online:true,origin:'selfhost',state:'active'}],applications:[],requests:[],groups:[],owned_agents:[]}});
   assert.equal(new URL(req.url()).pathname,'/api/console/helper-updates');
   if(req.method()==='GET'){gets++;const payload=structuredClone(snapshot);if(pending){const hold=pending;pending=null;await hold.wait;try{await route.fulfill({json:payload});}catch(_){}finally{hold.done();}return;}return route.fulfill({status:fail?503:200,json:fail?{error:'unavailable'}:payload});}
   const body=req.postDataJSON();posts.push(body);return route.fulfill({json:{results:body.agent_ids.map(id=>({agent_id:id,ok:true,job:{job_id:'job-'+id,version:'0.2.3.1',stage:'offered'}}))}});
  });
  try{await page.goto('http://console.test/');if(full)await page.evaluate(()=>openGroupWorkspace());await page.locator('#helperUpdateOpen').waitFor();await fn({page,get snapshot(){return snapshot;},set snapshot(v){snapshot=v;},get gets(){return gets;},posts,set fail(v){fail=v;},hold(wait){return new Promise(done=>pending={wait,done});}});console.log('PASS '+name);passed++;}
  catch(e){console.error('fixture status:',await page.locator('#helperUpdateStatus').textContent(),'posts:',JSON.stringify(posts));throw e;}finally{await page.close();}
 }
 try{
  await test('does not fetch catalog until panel opened',async h=>{assert.equal(h.gets,0);await h.page.click('#helperUpdateOpen');await h.page.locator('#helperUpdateRows tr').first().waitFor();assert.equal(h.gets,1);assert.equal(await h.page.locator('input:not([type=checkbox])').count(),0);assert.equal(await h.page.locator('#helperUpdateRelease').inputValue(),SHA);});
  await test('VERSION030 cross-minor default and eligibility',async h=>{
   h.snapshot.releases=[{sha256:NEW,version:'0.3.0.0',platform:'linux'},{sha256:SHA,version:'0.2.3.57',platform:'linux'}];
   h.snapshot.agents[0].version='0.2.3.57';h.snapshot.agents[1].version='0.3.0.0';
   await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1]').waitFor();
   assert.equal(await h.page.locator('#helperUpdateRelease').inputValue(),NEW,'VERSION030_JS_DEFAULT_NOT_030');
   assert.equal(await h.page.locator('[data-agent-id=mine1] button').isDisabled(),false,'VERSION030_JS_OLD_HELPER_NOT_ELIGIBLE');
   assert.equal(await h.page.locator('[data-agent-id=mine1] input').isDisabled(),false,'VERSION030_JS_OLD_HELPER_NOT_SELECTABLE');
   assert.equal(await h.page.locator('[data-agent-id=mine2] button').isDisabled(),true,'VERSION030_JS_SAME_VERSION_NOT_DISABLED');
   assert.match(await h.page.locator('[data-agent-id=mine2]').innerText(),/已是该版本或更新/);
  });
  await test('latest default preserves explicit selection on refresh and recomputes eligibility',async h=>{
   h.snapshot.releases=[{sha256:NEW,version:'0.2.3.41',platform:'linux'},{sha256:SHA,version:'0.2.3.9',platform:'linux'}];
   h.snapshot.agents[0].version='0.2.3.41';h.snapshot.agents[1].version='0.2.3.9';
   await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1]').waitFor();
   assert.equal(await h.page.locator('#helperUpdateRelease').inputValue(),NEW);
   assert.equal(await h.page.locator('[data-agent-id=mine1] button').isDisabled(),true);
   assert.equal(await h.page.locator('[data-agent-id=mine1] input').isDisabled(),true);
   assert.match(await h.page.locator('[data-agent-id=mine1]').innerText(),/已是该版本或更新/);
   await h.page.locator('[data-agent-id=mine2] input').check();
   await h.page.selectOption('#helperUpdateRelease',SHA);
   for(const id of ['mine1','mine2']){assert.equal(await h.page.locator('[data-agent-id='+id+'] button').isDisabled(),true);assert.equal(await h.page.locator('[data-agent-id='+id+'] input').isDisabled(),true);}
   assert.equal(await h.page.locator('#helperUpdateBatch').isDisabled(),true);
   await Promise.all([h.page.waitForResponse('**/api/console/helper-updates'),h.page.click('#helperUpdateRefresh')]);await h.page.waitForFunction(()=>!document.getElementById('helperUpdateStatus').textContent.includes('加载中'));
   assert.equal(await h.page.locator('#helperUpdateRelease').inputValue(),SHA);
   await h.page.selectOption('#helperUpdateRelease',NEW);
   assert.equal(await h.page.locator('[data-agent-id=mine2] button').isDisabled(),false);
   assert.equal(await h.page.locator('[data-agent-id=mine1] button').isDisabled(),true);assert.equal(h.posts.length,0);
  });
  await test('single uses registered SHA and one opaque Agent ID only',async h=>{await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1] button').click();await h.page.waitForFunction(()=>document.getElementById('helperUpdateStatus').textContent.includes('等待升级确认'));assert.deepEqual(h.posts,[{release_sha256:SHA,agent_ids:['mine1']}]);assert.match(await h.page.locator('[data-agent-id=mine1]').innerText(),/已下发/);assert.doesNotMatch(await h.page.locator('[data-agent-id=mine1]').innerText(),/已上线新版本/);});
  await test('batch submits only explicitly selected eligible owned rows',async h=>{await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1] input').check();await h.page.locator('[data-agent-id=mine2] input').check();await h.page.click('#helperUpdateBatch');await h.page.waitForFunction(()=>document.getElementById('helperUpdateStatus').textContent.includes('等待升级确认'));assert.deepEqual(h.posts[0],{release_sha256:SHA,agent_ids:['mine1','mine2']});assert.equal(await h.page.locator('[data-agent-id=old] input').isDisabled(),true);});
  await test('old helper is manual-required with disabled action',async h=>{await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=old]').waitFor();assert.match(await h.page.locator('[data-agent-id=old]').innerText(),/先手动升级/);assert.equal(await h.page.locator('[data-agent-id=old] button').isDisabled(),true);});
  await test('installed and restarted stay unconfirmed, confirmed is explicit',async h=>{h.snapshot.agents[0].job={stage:'installed',version:'0.2.3.2'};h.snapshot.agents[1].job={stage:'restarted',version:'0.2.3.2'};await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1]').waitFor();assert.match(await h.page.locator('[data-agent-id=mine1]').innerText(),/等待重启确认/);assert.match(await h.page.locator('[data-agent-id=mine2]').innerText(),/等待版本确认/);h.snapshot.agents[0].job.stage='confirmed';await h.page.click('#helperUpdateRefresh');await h.page.waitForFunction(()=>document.querySelector('[data-agent-id=mine1]').textContent.includes('已上线新版本'));});
  await test('rollback and failure reason visible without claiming success',async h=>{h.snapshot.agents[0].job={stage:'rolled_back',reason:'sha_mismatch',version:'0.2.3.2'};await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1]').waitFor();const text=await h.page.locator('[data-agent-id=mine1]').innerText();assert.match(text,/已回滚/);assert.match(text,/包校验失败/);assert.doesNotMatch(text,/已上线新版本/);});
  await test('package-invalid is explained while an unknown reason is redacted',async h=>{h.snapshot.agents[0].job={stage:'failed',reason:'package_invalid',version:'0.2.3.2'};await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1]').waitFor();let text=await h.page.locator('[data-agent-id=mine1]').innerText();assert.match(text,/升级包与该 Agent 布局不匹配或包校验失败/);assert.doesNotMatch(text,/package_invalid/);h.snapshot.agents[0].job.reason='helper-internal-detail-must-not-leak';await h.page.click('#helperUpdateRefresh');await h.page.waitForFunction(()=>document.querySelector('[data-agent-id=mine1]').textContent.includes('原因未知'));text=await h.page.locator('[data-agent-id=mine1]').innerText();assert.doesNotMatch(text,/helper-internal-detail-must-not-leak/);});
  await test('download failure explains the step and checks without claiming success',async h=>{
   h.snapshot.agents[0].job={stage:'failed',reason:'download_failed',version:'0.2.3.2'};
   await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1]').waitFor();
   const text=await h.page.locator('[data-agent-id=mine1]').innerText();
   assert.match(text,/升级包下载失败/);assert.match(text,/代理／DNS／文件服务/);
   assert.doesNotMatch(text,/原因未知|download_failed|已上线新版本/);
  });
  await test('prototype reason keys are treated as unknown',async h=>{h.snapshot.agents[0].job={stage:'failed',reason:'constructor',version:'0.2.3.2'};await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1]').waitFor();for(const reason of ['constructor','toString','__proto__']){h.snapshot.agents[0].job.reason=reason;await h.page.click('#helperUpdateRefresh');await h.page.waitForFunction(()=>document.querySelector('[data-agent-id=mine1]').textContent.includes('原因未知'));const text=await h.page.locator('[data-agent-id=mine1]').innerText();assert.doesNotMatch(text,new RegExp(reason.replace(/[.*+?^${}()|[\]\\]/g,'\\$&')));}});
  await test('empty catalog disables all issuance',async h=>{h.snapshot.releases=[];await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1]').waitFor();assert.match(await h.page.locator('#helperUpdateStatus').innerText(),/暂无运维登记/);assert.equal(await h.page.locator('[data-agent-id=mine1] button').isDisabled(),true);});
  await test('rendered remote names are text, not HTML',async h=>{h.snapshot.agents[0].name='<img src=x onerror="window.leaked=true">';await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1]').waitFor();assert.equal(await h.page.locator('#helperUpdateRows img').count(),0);assert.equal(await h.page.evaluate(()=>window.leaked),undefined);});
  await test('failed refresh removes stale actionable rows',async h=>{await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1] input').check();h.fail=true;await h.page.click('#helperUpdateRefresh');await h.page.waitForFunction(()=>document.getElementById('helperUpdateStatus').textContent.includes('加载失败'));assert.equal(await h.page.locator('#helperUpdateRows tr').count(),0);assert.equal(await h.page.locator('#helperUpdateBatch').isDisabled(),true);});
  await test('refresh removes selections for newly ineligible or absent Agents',async h=>{await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1] input').check();h.snapshot.agents=h.snapshot.agents.filter(a=>a.agent_id!=='mine1');await h.page.click('#helperUpdateRefresh');await h.page.waitForFunction(()=>!document.querySelector('[data-agent-id=mine1]'));assert.equal(await h.page.locator('#helperUpdateBatch').isDisabled(),true);});
  await test('late response after close cannot repaint reopened snapshot',async h=>{let release;const finished=h.hold(new Promise(r=>release=r));const started=h.page.waitForRequest('**/api/console/helper-updates');await h.page.click('#helperUpdateOpen');await started;await h.page.click('#helperUpdateOpen');h.snapshot.releases=[{sha256:NEW,version:'0.2.3.13',platform:'linux'}];h.snapshot.agents[0].version='0.2.3.13';await h.page.click('#helperUpdateOpen');await h.page.waitForFunction(()=>document.getElementById('helperUpdateRelease').value==='b'.repeat(64));release();await finished;assert.equal(await h.page.locator('#helperUpdateRelease').inputValue(),NEW);assert.match(await h.page.locator('[data-agent-id=mine1]').innerText(),/0.2.3.13/);});
  await test('full production Console mounts once and survives workspace close/reopen',async h=>{const errors=[];h.page.on('pageerror',e=>errors.push(e.message));await h.page.click('#helperUpdateOpen');await h.page.locator('[data-agent-id=mine1] input').last().waitFor();assert.equal(await h.page.locator('#helperUpdatePanel').count(),1);await h.page.evaluate(()=>closeTab('__agent-groups'));await h.page.waitForFunction(()=>!document.getElementById('helperUpdatePanel'));await h.page.evaluate(()=>openGroupWorkspace());await h.page.locator('#helperUpdateOpen').click();await h.page.locator('#helperUpdateRows [data-agent-id=mine1] button').click();await h.page.waitForFunction(()=>document.getElementById('helperUpdateStatus').textContent.includes('等待升级确认'));assert.equal(h.posts.length,1);assert.equal(await h.page.locator('#helperUpdatePanel').count(),1);assert.deepEqual(errors,[]);},true);
  console.log('TOTAL '+passed+' Chromium helper-update UI checks (HTTP intercepted)');
 }finally{await browser.close();}
})().catch(e=>{console.error(e.stack);process.exitCode=1;});

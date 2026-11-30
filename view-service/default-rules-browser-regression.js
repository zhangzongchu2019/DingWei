// Actual status UI with synthetic authenticated responses; no live services.
const assert=require('assert'),fs=require('fs'),path=require('path');
const {chromium,webkit}=require('playwright');
const root=path.join(__dirname,'..','internal','m8');
let js=fs.readFileSync(path.join(root,'default_rules_console.js'),'utf8');
if(process.argv.includes('--mutate=download-as-loaded')){
 const old="r.confidence==='none'?'尚未确认配置':r.version";
 assert(js.includes(old),'mutation anchor');js=js.replace(old,'r.version');
}
const html=fs.readFileSync(path.join(root,'default_rules_console.html'),'utf8').replace('/*RULES_SCRIPT*/',js);
const engine=process.argv.includes('--webkit')?webkit:chromium;
(async()=>{
 const opts={headless:true};if(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE)opts.executablePath=process.env.PW_WEBKIT_EXECUTABLE;
 const browser=await engine.launch(opts);let count=0;
 try{
  const page=await browser.newPage();let fail=false,posts=0;
  let snapshot={available:{version:'B',activation_seq:'9007199254740993'},observations:[{source:'helper',status:'current',received_at:'2026-11-30T10:00:00Z',report:{state:'verified',confidence:'none',version:'A',using_cache:false}}]};
  await page.route('https://rules.invalid/**',async route=>{
   const r=route.request();if(r.method()!=='GET')posts++;const u=new URL(r.url());
   if(u.pathname==='/console/default-rules')return route.fulfill({status:200,contentType:'text/html',body:html});
   if(fail)return route.fulfill({status:503,body:'{}'});
   const data=!u.search?{agents:[{agent_id:'own',name:'<img src=x onerror=window.leaked=true>'}]}:snapshot;
   return route.fulfill({status:200,contentType:'application/json',body:JSON.stringify(data)});
  });
  await page.goto('https://rules.invalid/console/default-rules');await page.locator('#rulesReports article').waitFor();
  let text=await page.locator('#rulesReports').innerText();assert(text.includes('已校验下载'),'DRD_UI_VERIFIED');assert(text.includes('已配置版本：尚未确认配置'),'DRD_UI_DOWNLOAD_NOT_LOADED');assert(!text.includes('已配置版本：A'),'DRD_UI_DOWNLOAD_NOT_LOADED');count++;
  assert.equal(await page.locator('img').count(),0);assert.equal(await page.evaluate(()=>window.leaked),undefined);count++;
  snapshot.observations[0].report={state:'update_pending',confidence:'adapter_configured',version:'A',using_cache:true,cache_age_sec:120,pending_seq:'9007199254740993'};
  await page.click('#rulesRefresh');await page.waitForFunction(()=>document.getElementById('rulesReports').textContent.includes('待下次启动'));
  text=await page.locator('#rulesReports').innerText();assert(text.includes('已配置版本：A'));assert(text.includes('缓存年龄 120 秒'));assert(text.includes('9007199254740993'));assert((await page.locator('#rulesAvailable').innerText()).includes('平台可用版本：B'));count++;
  snapshot.observations[0].source='mcp';snapshot.observations[0].status='last_report';snapshot.observations[0].report.confidence='client_reported';
  await page.click('#rulesRefresh');await page.waitForFunction(()=>document.getElementById('rulesReports').textContent.includes('客户端自报'));text=await page.locator('#rulesReports').innerText();assert(text.includes('最近一次报告'));assert(!text.includes('加载器确认'));count++;
  snapshot.observations[0].status='stale';await page.click('#rulesRefresh');await page.waitForFunction(()=>document.getElementById('rulesReports').textContent.includes('报告已过期'));count++;
  fail=true;await page.click('#rulesRefresh');await page.waitForFunction(()=>document.getElementById('rulesFeedback').textContent.includes('读取失败'));assert.equal(await page.locator('#rulesReports article').count(),0);assert.equal(await page.locator('#rulesAvailable article').count(),0);assert.equal(posts,0);count++;
  console.log('TOTAL '+count+' '+(engine===webkit?'WebKit':'Chromium')+' default rules status checks');
 }finally{await browser.close();}
})().catch(e=>{console.error(e.stack);process.exitCode=1});

// K3's own additive suite registry; no edits to the frozen global runner/PWA.
const assert=require('assert'),fs=require('fs'),os=require('os'),path=require('path');
const {spawn,execFileSync}=require('child_process');
const {chromium,webkit}=require('playwright');
const root=path.resolve(__dirname,'../..'), args=process.argv.slice(2);
const engine=args.includes('--webkit')?webkit:chromium;
const evidence=args.find(x=>x.startsWith('--evidence='))?.slice(11);
const runRoot=fs.mkdtempSync(path.join(os.tmpdir(),'kb3-'));
fs.chmodSync(runRoot,0o700);
const sandbox=path.join(runRoot,'sandbox');fs.mkdirSync(sandbox,0o700);
const env=Object.fromEntries(Object.entries(process.env).filter(([k])=>!k.startsWith('SH_')&&!k.startsWith('DINGWEI_')));
env.HOME=runRoot;env.TMPDIR=runRoot;env.WP_DB_PATH=path.join(runRoot,'unused.db');env.WP_ADDR='127.0.0.1:0';env.WP_INTERNAL_ADDR='127.0.0.1:0';
const binary=path.join(runRoot,'demo');let server,browser,context,stderr='',checks=[],errorKind='assertion';
const check=async(name,fn)=>{try{await fn();checks.push({name,pass:true});console.log('PASS '+name);}catch(e){checks.push({name,pass:false,error:e.message});console.log('FAIL '+name+' '+e.message);}};
(async()=>{try{
 const build=['build'];if(process.env.K3_GO_OVERLAY)build.push('-overlay',process.env.K3_GO_OVERLAY);build.push('-o',binary,'./tools/kb-poc/k3-demo');
 execFileSync('go',build,{cwd:root,env,stdio:['ignore','pipe','pipe']});
 server=spawn(binary,['--sandbox',sandbox],{cwd:root,env,stdio:['ignore','pipe','pipe']});server.stderr.on('data',b=>stderr+=b);
 const info=await new Promise((ok,no)=>{let buf='';const timer=setTimeout(()=>no(Error('demo startup timeout')),20000);server.once('exit',c=>{clearTimeout(timer);no(Error('demo exited '+c+' '+stderr));});server.stdout.on('data',b=>{buf+=b;if(buf.includes('\n')){clearTimeout(timer);try{ok(JSON.parse(buf.split('\n')[0]));}catch(e){no(e)}}});});
 try{browser=await engine.launch({headless:true,...(engine===webkit&&env.PW_WEBKIT_EXECUTABLE?{executablePath:env.PW_WEBKIT_EXECUTABLE}:{}),...(engine===chromium?{args:['--no-sandbox']}:{})});}catch(e){errorKind='environment';throw e;}
 context=await browser.newContext();const page=await context.newPage();page.setDefaultTimeout(6000);
 const url=(identity,q)=>info.url+info.sessions[identity]+(q?'?q='+encodeURIComponent(q):'');
 await check('K3_NO_STORE',async()=>{
  for(const u of [info.url+'/',url('alpha','蓝鲸发布'),info.url+'/missing']){const r=await context.request.get(u);assert.strictEqual(r.headers()['cache-control'],'no-store','all pages/errors must be no-store');}
 });
 await check('K3_READONLY',async()=>{
  for(const method of ['POST','PUT','DELETE','PATCH','OPTIONS']){const r=await context.request.fetch(url('alpha','蓝鲸发布'),{method});assert.strictEqual(r.status(),405,'read-only method guard must reject '+method);assert(!(await r.text()).includes('回退只切'),'write method returned personal search body');}
 });
 await check('K3_XSS_ESCAPE',async()=>{await page.goto(url('alpha','转义探针'));assert((await page.locator('.snippet').innerText()).includes('<img src=x'),'literal XSS fixture must be visible');assert.strictEqual(await page.locator('#hits img').count(),0,'unescaped image DOM must not be created');await page.locator('.coordinate').click();assert((await page.locator('#detail').innerText()).includes('<img src=x'));assert.strictEqual(await page.locator('#detail img').count(),0,'fetch content also escaped');});
 await check('K3_FOUR_REF_COORDINATES',async()=>{for(const q of ['蓝鲸发布','松鼠预发','银杏裁定','雪豹任务']){await page.goto(url('alpha',q));const text=await page.locator('.coordinate').innerText();assert(/@[a-f0-9]{40}:.+#[a-f0-9]{64}$/.test(text),'hit must contain immutable ref@commit:path#chunk');await page.locator('.coordinate').click();assert((await page.locator('#detail').innerText()).includes(q),'fetch same authorized chunk');}});
 await check('K3_IDENTITY_SWITCH_CANARY',async()=>{await page.goto(url('beta','私有金丝雀'));assert.strictEqual(await page.locator('#hits li').count(),1,'private positive control');const oldLink=await page.locator('.coordinate').getAttribute('href');await page.locator('[data-identity=alpha]').click();assert.strictEqual(await page.locator('#identity').innerText(),'alpha');assert(!(await page.locator('body').innerText()).includes('私有金丝雀'),'switch clears previous DOM');await page.locator('input[name=q]').fill('私有金丝雀');await Promise.all([page.waitForNavigation(),page.locator('button').click()]);assert.strictEqual(await page.locator('#hits li').count(),0,'new identity cannot find private canary');const reused=oldLink.replace(info.sessions.beta,info.sessions.alpha);const r=await context.request.get(info.url+reused);assert.strictEqual(r.status(),404,'old source reference must not cross identity');});
 await check('K3_CACHE_EMPTY',async()=>{const stores=await page.evaluate(async()=>({local:localStorage.length,session:sessionStorage.length,caches:await caches.keys(),sw:(await navigator.serviceWorker.getRegistrations()).length}));assert.deepStrictEqual(stores,{local:0,session:0,caches:[],sw:0},'no personal response in browser persistent stores');await page.reload();assert.strictEqual(await page.locator('#hits li').count(),0);});
 await check('K3_D11_RAW_REPORT',async()=>{await page.goto(url('alpha','原始探针'));assert.strictEqual(await page.locator('#hits li').count(),0,'raw-only query excluded');await page.goto(url('alpha','海鸥报告'));assert((await page.locator('.coordinate').innerText()).includes('INTERNAL_REVIEW_REFERENCE_REMOVED'),'REPORT conclusion discoverable');});
 }catch(e){checks.push({name:'SETUP',pass:false,error:e.message,kind:errorKind});console.error(errorKind+': '+e.message);}
 finally{
  if(browser)await browser.close();
  if(server&&server.exitCode===null){server.kill('SIGTERM');await new Promise(ok=>{const timer=setTimeout(()=>{server.kill('SIGKILL');ok()},5000);server.once('exit',()=>{clearTimeout(timer);ok()});});}
  const result={engine:engine.name(),browserVersion:browser?.version(),pass:checks.filter(x=>x.pass).length,fail:checks.filter(x=>!x.pass).length,skip:0,checks,serverExited:!server||server.exitCode!==null||server.signalCode!==null,stderr};
  if(evidence){fs.mkdirSync(evidence,{recursive:true});fs.writeFileSync(path.join(evidence,'RESULT.json'),JSON.stringify(result,null,2)+'\n');}
  fs.rmSync(runRoot,{recursive:true,force:true});console.log(JSON.stringify(result));process.exitCode=result.fail?(errorKind==='environment'?3:1):0;
 }
})();

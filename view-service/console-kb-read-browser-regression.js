// KB-006 Console read-only KB page: local browser fixtures only, no real identity/token.
// Additive suite; the frozen global runner/PWA are not edited. Both engines required.
const fs=require('fs'),path=require('path'),http=require('http'),assert=require('assert');
const {chromium,webkit}=require('playwright');
const root=path.resolve(__dirname,'..');
const args=process.argv.slice(2);
const engine=args.includes('--webkit')?webkit:chromium;
const evidence=args.find(x=>x.startsWith('--evidence='))?.slice(11);
const mutation=args.find(x=>x.startsWith('--mutation='))?.split('=')[1];
let script=fs.readFileSync(path.join(root,'internal/m8/console_kb_read.js'),'utf8');
function mutate(from,to){assert(script.includes(from),'mutation anchor missing: '+from);script=script.replace(from,to);}
// XSS knife: remove the text-node escaping so untrusted snippet/body becomes HTML.
if(mutation==='html')mutate('function escaped(parent,text){parent.append(document.createTextNode(text));}','function escaped(parent,text){parent.innerHTML=text;}');
// Anchors knife: render the structured anchor list as raw HTML instead of text.
if(mutation==='anchors')mutate("li.textContent=(an.type||'')+' '+(an.uri||(an.ref+'@'+an.commit+':'+an.path));","li.innerHTML=(an.type||'')+' '+(an.uri||(an.ref+'@'+an.commit+':'+an.path));");
const html=fs.readFileSync(path.join(root,'internal/m8/console_kb_read.html'),'utf8').replace('/*KB_SCRIPT*/',script);
const sha='a'.repeat(40);
const anchor={ref:'main',commit:sha,path:'runbooks/guide.md',chunk:'c1',anchors:[{type:'artifact',ref:'main',commit:sha,path:'runbooks/guide.md'},{type:'artifact',uri:'artifact:<img src=x onerror="window.pwned=4">'}],indexed_at:'2026-12-05T00:00:00Z',generation:'g1'};
const hit={reference:'opaque-1',snippet:'<img src=x onerror="window.pwned=1">needle public',score:1,meta:{state:'active',domain_level:'D1',visibility:'restricted'},anchor};
const detail={text:'<script>window.pwned=2</script><svg onload="window.pwned=3"></svg>needle body',meta:{state:'active',domain_level:'D1',visibility:'restricted'},anchor};
let requests=[],denyMode=false,external=[];
const server=http.createServer((req,res)=>{
 requests.push({method:req.method,url:req.url});
 res.setHeader('Cache-Control','no-store');res.setHeader('X-Content-Type-Options','nosniff');
 if(req.method!=='GET'&&req.method!=='HEAD'){res.setHeader('Allow','GET');res.statusCode=405;res.end('只读：方法被拒绝');return;}
 if(req.url==='/'){res.setHeader('Content-Type','text/html');res.end(html);return;}
 if(req.url.startsWith('/api/console/kb-read?')){res.setHeader('Content-Type','application/json');if(denyMode){res.statusCode=404;res.end(JSON.stringify({error:'NOT_FOUND_OR_HIDDEN'}));return;}res.end(JSON.stringify({hits:[hit]}));return;}
 if(req.url.startsWith('/api/console/kb-fetch?')){res.setHeader('Content-Type','application/json');if(denyMode){res.statusCode=404;res.end(JSON.stringify({error:'NOT_FOUND_OR_HIDDEN'}));return;}res.end(JSON.stringify(detail));return;}
 res.statusCode=404;res.end(JSON.stringify({error:'NOT_FOUND_OR_HIDDEN'}));
});
let browser,checks=[],errorKind='assertion';
const check=async(name,fn)=>{try{await fn();checks.push({name,pass:true});console.log('PASS '+name);}catch(e){checks.push({name,pass:false,error:e.message});console.log('FAIL '+name+' '+e.message);}};
(async()=>{
 await new Promise(r=>server.listen(0,'127.0.0.1',r));const base='http://127.0.0.1:'+server.address().port;
 try{browser=await engine.launch({headless:true,...(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE?{executablePath:process.env.PW_WEBKIT_EXECUTABLE}:{}),...(engine===chromium?{args:['--no-sandbox']}:{})});}
 catch(e){errorKind='environment';checks.push({name:'SETUP',pass:false,error:e.message,kind:'environment'});console.error('environment: '+e.message);finish();return;}
 const context=await browser.newContext();const page=await context.newPage();page.setDefaultTimeout(8000);
 await page.route('**/*',route=>{if(!route.request().url().startsWith(base)){external.push(route.request().url());return route.abort();}return route.continue();});
 await check('KB_NO_STORE',async()=>{for(const u of [base+'/',base+'/api/console/kb-read?q=needle',base+'/missing']){const r=await context.request.get(u);assert.strictEqual(r.headers()['cache-control'],'no-store','all pages/API/errors no-store');}});
 await check('KB_READONLY_METHOD',async()=>{for(const m of ['POST','PUT','DELETE','PATCH']){const r=await context.request.fetch(base+'/api/console/kb-read?q=needle',{method:m});assert.strictEqual(r.status(),405,'read-only method guard '+m);}});
 requests.length=0; // drop deliberate method-guard probes; below only page-driven requests remain
 await page.goto(base);
 await page.fill('[name=q]','needle');await page.click('#search button');
 await page.waitForFunction(()=>document.querySelector('#message').textContent.startsWith('只读'));
 await check('KB_COORDINATES',async()=>{const c=await page.locator('#hits .coordinate').innerText();assert(new RegExp('@'+sha+':runbooks/guide\\.md#c1$').test(c),'hit coordinate ref@commit:path#chunk: '+c);});
 await check('KB_READONLY_DOM',async()=>{assert.strictEqual(await page.locator('#hits input,#hits button,#hits form,#detail input,#detail button,#detail form').count(),0,'no write controls in hits/detail');});
 await check('KB_XSS_ESCAPE',async()=>{
  assert((await page.locator('#hits .snippet').innerText()).includes('<img src=x'),'literal XSS fixture visible as text');
  assert.strictEqual(await page.locator('#hits img,#hits script,#hits iframe,#hits svg').count(),0,'no executable/remote node in hits');
  await page.locator('#hits .coordinate').click();
  await page.waitForFunction(()=>document.querySelector('#message').textContent==='只读详情');
  assert((await page.locator('#detail .body').innerText()).includes('<script>'),'detail literal XSS visible as text');
  assert.strictEqual(await page.locator('#detail img,#detail script,#detail iframe,#detail svg').count(),0,'no executable/remote node in detail');
  assert.strictEqual(await page.evaluate(()=>window.pwned),undefined,'untrusted HTML must not execute');
 });
 await check('KB_ANCHORS_TEXT',async()=>{const a=await page.locator('#detail .anchors').innerText();assert(a.includes('artifact')&&a.includes(sha),'structured anchor shown as text');assert.strictEqual(await page.locator('#detail .anchors a').count(),0,'anchors are text, not fetched links');});
 await check('KB_UNIFIED_DENY',async()=>{denyMode=true;await page.fill('[name=q]','hidden');await page.click('#search button');await page.waitForFunction(()=>document.querySelector('#message').textContent.includes('NOT_FOUND_OR_HIDDEN'));assert.strictEqual(await page.locator('#hits li').count(),0,'deny clears hits');assert.strictEqual(await page.locator('#detail').innerText(),'','deny clears detail');denyMode=false;});
 await check('KB_CACHE_EMPTY',async()=>{const stores=await page.evaluate(async()=>({local:localStorage.length,session:sessionStorage.length,caches:await caches.keys(),sw:(await navigator.serviceWorker.getRegistrations()).length}));assert.deepStrictEqual(stores,{local:0,session:0,caches:[],sw:0},'no personal response in persistent stores');});
 await check('KB_NO_REMOTE',async()=>{assert.strictEqual(external.length,0,'zero remote requests');assert(requests.every(r=>r.method==='GET'||r.method==='HEAD'),'browser makes no writes');});
 await browser.close();finish();
 function finish(){
  const result={engine:engine.name(),browserVersion:browser?.version(),pass:checks.filter(x=>x.pass).length,fail:checks.filter(x=>!x.pass).length,skip:0,checks,mutation:mutation||'none',serverExited:true};
  if(evidence){fs.mkdirSync(evidence,{recursive:true});fs.writeFileSync(path.join(evidence,'RESULT.json'),JSON.stringify(result,null,2)+'\n');}
  server.close();console.log(JSON.stringify(result));process.exitCode=result.fail?(errorKind==='environment'?3:1):0;
 }
})().catch(e=>{console.error(e.stack);try{server.close();}catch(_){}process.exitCode=1;});

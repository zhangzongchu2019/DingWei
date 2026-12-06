// Production page + original L03 PG/login guard; synthetic local model only.
const assert = require('assert'), path = require('path'), readline = require('readline');
const {spawn} = require('child_process'), {chromium, webkit} = require('playwright');
const root = path.join(__dirname, '..'), engine = process.argv.includes('--webkit') ? webkit : chromium;
function fixture(n3) {
 const args=['run','./view-service/lite-external-console-fixture'];if(n3)args.push('--n3');if(process.env.PGTEST_BIN)args.push('--pgtest-bin',process.env.PGTEST_BIN);
 const env=Object.fromEntries(Object.entries(process.env).filter(([k])=>!['SH_','DW_','DINGWEI_','DATAD_'].some(p=>k.startsWith(p))));
 const child=spawn('go',args,{cwd:root,env,stdio:['pipe','pipe','pipe']});const pending=[],lines=[];let errors='';child.stderr.on('data',b=>errors+=b);
 const rl=readline.createInterface({input:child.stdout});rl.on('line',s=>{let v;try{v=JSON.parse(s)}catch{return}if(pending.length)pending.shift()(v);else lines.push(v)});
 function next(){return new Promise((resolve,reject)=>{const timer=setTimeout(()=>reject(Error('local fixture unavailable')),120000);const done=v=>{clearTimeout(timer);resolve(v)};if(lines.length)done(lines.shift());else pending.push(done)})}
 return {next,command:async command=>{child.stdin.write(JSON.stringify({command})+'\n');return next()},close:async()=>{child.stdin.end('{"command":"stop"}\n');await new Promise(resolve=>{if(child.exitCode!==null)return resolve();child.once('exit',resolve);setTimeout(()=>{child.kill();resolve()},35000).unref()});rl.close();assert.strictEqual(child.exitCode,0,errors)}};
}
(async()=>{
 const browser=await engine.launch({headless:true,...(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE?{executablePath:process.env.PW_WEBKIT_EXECUTABLE}:{}),...(engine===chromium?{args:['--no-sandbox']}: {})});let checks=0;
 try{for(const n3 of [false,true]){
  const f=fixture(n3);let context;
  try{
   const {url,identity_url}=await f.next();context=await browser.newContext({ignoreHTTPSErrors:true});let forbidden=0;
   await context.route('**/*',route=>{const u=new URL(route.request().url());if(![url,identity_url].includes(u.origin)||u.pathname.includes('/terminal/')){forbidden++;return route.abort()}return route.continue()});
   const page=await context.newPage();await page.goto(url+'/console/ext/login');await page.locator('#externalLogin').click();await page.waitForURL(u=>u.origin===identity_url);await page.locator('#approve').click();await page.waitForURL(url+'/console/ext/seat-a');
   const response=await context.request.get(url+'/console/ext/seat-a');const csp=response.headers()['content-security-policy'];assert(csp.includes("script-src 'sha256-")&&!csp.includes('unsafe-'),'L05B_EXACT_HASH_CSP');
   const cases=await page.evaluate(require('./lite-readonly-view-checks'));
   for(const name of cases)console.log('PASS '+name+' '+(n3?'N3':'LEGACY'));checks+=cases.length;
   await page.evaluate(()=>{const script=document.createElement('script');script.textContent='window.__L05_UNPINNED=1';document.body.append(script)});assert(!await page.evaluate(()=>window.__L05_UNPINNED),'L05B_UNPINNED_SCRIPT_BLOCKED');checks++;
   let r=await context.request.get(url+'/console/ext/seat-b');assert.strictEqual(r.status(),401,'L05B_FOREIGN_PAGE_DENIED');checks++;
   await f.command('revoke');r=await context.request.get(url+'/console/ext/seat-a');assert.strictEqual(r.status(),401,'L05B_REVOKED_PAGE_DENIED');assert(!(await r.text()).includes('data-lite-readonly'),'L05B_REVOKED_CONTENT_ZERO');checks++;
   assert.strictEqual(forbidden,0,'L05B_NO_TERMINAL_OR_FOREIGN_NETWORK');checks++;
  }finally{if(context)await context.close();await f.close()}
 }}finally{await browser.close()}
 console.log('L05B_BROWSER_RESULT engine='+(engine===webkit?'webkit':'chromium')+' checks='+checks+' failed=0 synthetic_frames_only=true');
})().catch(error=>{console.error(error.stack);process.exitCode=1});

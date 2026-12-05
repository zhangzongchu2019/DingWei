// Actual production external login/guards + isolated PG, local fake identity only.
const assert=require('assert'),path=require('path'),readline=require('readline');
const {spawn}=require('child_process'),{chromium,webkit}=require('playwright');
const root=path.join(__dirname,'..'),engine=process.argv.includes('--webkit')?webkit:chromium;
function fixture(n3){
 const args=['run','./view-service/lite-external-console-fixture'];if(n3)args.push('--n3');if(process.env.PGTEST_BIN)args.push('--pgtest-bin',process.env.PGTEST_BIN);
 const env=Object.fromEntries(Object.entries(process.env).filter(([k])=>!['SH_','DW_','DINGWEI_','DATAD_'].some(prefix=>k.startsWith(prefix))));
 const child=spawn('go',args,{cwd:root,env,stdio:['pipe','pipe','pipe']});let pending=[],lines=[],errors='';child.stderr.on('data',b=>errors+=b);
 const rl=readline.createInterface({input:child.stdout});rl.on('line',s=>{let v;try{v=JSON.parse(s)}catch{return}if(pending.length)pending.shift()(v);else lines.push(v)});
 const next=()=>new Promise((resolve,reject)=>{const timer=setTimeout(()=>reject(Error('local PG/browser fixture not ready')),120000);const done=v=>{clearTimeout(timer);resolve(v)};if(lines.length)done(lines.shift());else pending.push(done)});
 return {next,command:async command=>{child.stdin.write(JSON.stringify({command})+'\n');return next()},close:async()=>{child.stdin.end('{"command":"stop"}\n');await new Promise(resolve=>{if(child.exitCode!==null)return resolve();child.once('exit',resolve);setTimeout(()=>{child.kill();resolve()},35000).unref()});rl.close();assert.strictEqual(child.exitCode,0,errors)}};
}
(async()=>{
 const browser=await engine.launch({headless:true,...(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE?{executablePath:process.env.PW_WEBKIT_EXECUTABLE}:{}),...(engine===chromium?{args:['--no-sandbox']}: {})});let passed=0;
 try{for(const n3 of [false,true]){
  const f=fixture(n3);let context;
  try{
   const {url,identity_url}=await f.next();context=await browser.newContext({ignoreHTTPSErrors:true});const page=await context.newPage();let foreignRequests=0;
   await context.route('**/*',route=>{if(![url,identity_url].includes(new URL(route.request().url()).origin)){foreignRequests++;return route.abort()}return route.continue()});
   const beginLogin=async()=>{await page.locator('#externalLogin').click();let reached=false;try{await page.waitForURL(u=>u.origin===identity_url&&u.pathname==='/_fake/authorize',{timeout:5000});reached=true}catch{}assert(reached,'L03_CROSS_ORIGIN_AUTHORIZATION_REDIRECT_ALLOWED');await page.locator('#approve').click()};
   await page.goto(url+'/console/login');await page.locator('#externalSeatLogin').click();await beginLogin();await page.waitForURL(url+'/console/ext/seat-a');
   assert.strictEqual(await page.locator('#ownSeat').textContent(),'litea.owner','L03_BROWSER_OWN_SEAT_ONLY');
   let cookies=await context.cookies();const ext=cookies.find(c=>c.name==='dw_extconsole');assert(ext&&ext.secure&&ext.httpOnly&&ext.sameSite==='Lax','L03_BROWSER_COOKIE_FLAGS');assert(!cookies.some(c=>['dw_console_session','dw_np_session'].includes(c.name)),'L03_NO_INTERNAL_COOKIE');
   assert(!(await page.content()).includes(ext.value),'L03_COOKIE_NEVER_IN_HTML');
   assert(!await page.evaluate(()=>document.cookie.includes('dw_extconsole=')),'L03_BROWSER_HTTPONLY');
   let response=await context.request.get(url+'/api/console/ext/seat-a/session');assert.strictEqual(response.status(),200);const own=await response.json();assert.strictEqual(own.seat_id,'seat-a');assert(!('session_hash'in own)&&!('principal_id'in own));
   for(const target of ['/api/console/ext/seat-b/session','/console/ext/seat-b','/api/console/agents','/api/console/agent-groups','/api/console/specs','/api/console/helper-updates','/api/console/platform']){
    response=await context.request.get(url+target,{maxRedirects:0});assert([401,403].includes(response.status()),'L03_BROWSER_DIRECT_LINK_DENIED '+target);assert(!(await response.text()).includes('INTERNAL_PRIVATE_SENTINEL'));
   }
   response=await context.request.post(url+'/api/console/ext/seat-b/logout',{headers:{Origin:url},maxRedirects:0});assert.strictEqual(response.status(),401,'L03_CROSS_SEAT_WRITE_DENIED');
   response=await context.request.get(url+'/api/console/ext/seat-a/session');assert.strictEqual(response.status(),200,'L03_FOREIGN_LOGOUT_MUST_NOT_REVOKE_OWN');
   const counts=await f.command('counts');assert.strictEqual(counts.users,1);assert.strictEqual(counts.agents,2);assert.strictEqual(counts.sessions,1,'L03_NO_INTERNAL_PRINCIPAL_CREATED');
   const internalOnly=await browser.newContext({ignoreHTTPSErrors:true});await internalOnly.addCookies([{name:'dw_console_session',value:ext.value,url}]);response=await internalOnly.request.get(url+'/api/console/ext/seat-a/session');assert.strictEqual(response.status(),401,'L03_INTERNAL_COOKIE_CANNOT_AUTH_EXTERNAL');await internalOnly.close();
   await f.command('revoke');for(const method of ['get','post']){response=await context.request[method](url+'/api/console/ext/seat-a/'+(method==='get'?'session':'logout'),{headers:{Origin:url},maxRedirects:0});assert.strictEqual(response.status(),401,'L03_BROWSER_REVOKED_READ_WRITE_DENIED')}
   await f.command('reset');await f.command('bad-tenant');await context.clearCookies();await page.goto(url+'/console/ext/login');await beginLogin();assert.strictEqual((await f.command('counts')).sessions,1,'L03_BROWSER_CROSS_TENANT_NO_SESSION_WRITE');assert(!(await context.cookies()).some(c=>c.name==='dw_extconsole'));
   await f.command('reset');await f.command('add-own-seat');await context.clearCookies();await page.goto(url+'/console/ext/login');await beginLogin();await page.waitForURL(url+'/console/ext/login/select');
   assert(!new URL(page.url()).search,'L03_SELECTION_URL_HAS_NO_CALLBACK_CODE');assert.strictEqual((await f.command('counts')).sessions,1,'L03_MULTI_SEAT_NO_AUTOMATIC_SESSION');
   await page.getByRole('button',{name:'liteb.owner',exact:true}).click();await page.waitForURL(url+'/console/ext/seat-b');assert.strictEqual(await page.locator('#ownSeat').textContent(),'liteb.owner');
   response=await context.request.get(url+'/api/console/ext/seat-a/session');assert.strictEqual(response.status(),401,'L03_SAME_PRINCIPAL_STILL_BOUND_TO_ONE_SEAT');assert.strictEqual((await f.command('counts')).sessions,2);
   assert.strictEqual(foreignRequests,0,'L03_REAL_PROVIDER_REQUESTS_ZERO');console.log('PASS L03_BROWSER_'+(n3?'N3':'LEGACY')+' login cookie own cross-seat internal-links revoke tenant no-projection');passed++;
  }finally{if(context)await context.close();await f.close()}
 }}finally{await browser.close()}
 console.log('L03_BROWSER_RESULT engine='+(engine===webkit?'webkit':'chromium')+' deployments='+passed+' failed=0');
})().catch(error=>{console.error(error.stack);process.exitCode=1});

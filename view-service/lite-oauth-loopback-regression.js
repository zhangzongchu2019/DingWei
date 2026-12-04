// L02: real browser navigation into the production loopback callback; all identity is fake/local.
const assert=require('assert'),path=require('path'),readline=require('readline');
const {spawn}=require('child_process'),{chromium,webkit}=require('playwright');
const root=path.join(__dirname,'..'),engine=process.argv.includes('--webkit')?webkit:chromium;
function fixture(){
  const child=spawn('python3',[path.join(root,'tools/sessionhelper/tests/lite_oauth_browser_fixture.py')],{cwd:root,stdio:['pipe','pipe','pipe']});
  let pending=[],lines=[],stderr='';child.stderr.on('data',b=>stderr+=b);
  const rl=readline.createInterface({input:child.stdout});rl.on('line',line=>{if(pending.length)pending.shift()(JSON.parse(line));else lines.push(JSON.parse(line));});
  const next=()=>new Promise((resolve,reject)=>{const timer=setTimeout(()=>reject(Error('local fake provider timeout')),10000);const done=value=>{clearTimeout(timer);resolve(value)};if(lines.length)done(lines.shift());else pending.push(done)});
  return {next,command:async command=>{child.stdin.write(JSON.stringify({command})+'\n');return next()},close:async()=>{child.stdin.write('{"command":"stop"}\n');child.stdin.end();await new Promise(resolve=>{if(child.exitCode!==null)return resolve();child.once('exit',resolve);setTimeout(()=>{child.kill('SIGKILL');resolve()},3000).unref()});rl.close();assert.strictEqual(child.exitCode,0,stderr)}};
}
(async()=>{
 const browser=await engine.launch({headless:true,...(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE?{executablePath:process.env.PW_WEBKIT_EXECUTABLE}:{}),...(engine===chromium?{args:['--no-sandbox']}: {})});
 let passed=0;
 try{
  for(const mode of ['success','wrong-state','wrong-issuer','cancel','wrong-path']){
   const f=fixture(),page=await browser.newPage();let forbidden=0,tokenRequests=0;
   await page.route('**/*',route=>{const u=new URL(route.request().url());if(u.hostname!=='127.0.0.1'){forbidden++;return route.abort()}if(u.pathname==='/oauth/token')tokenRequests++;return route.continue()});
   try{
    const ready=await f.next();await page.goto(ready.url);const link=new URL(await page.locator('#approve').getAttribute('href'));
    if(mode==='wrong-state')link.searchParams.set('state','incorrect');
    if(mode==='wrong-issuer')link.searchParams.set('iss','http://127.0.0.1:1');
    if(mode==='wrong-path')link.pathname='/incorrect';
    if(mode==='cancel'){link.searchParams.delete('code');link.searchParams.set('error','access_denied')}
    await page.locator('#approve').evaluate((a,href)=>a.href=href,link.href);
    const [response]=await Promise.all([page.waitForNavigation(),page.locator('#approve').click()]);
    assert.strictEqual(response.status(),['success','cancel'].includes(mode)?200:400,'L02_BROWSER_CALLBACK_BINDING');
    assert(!await page.content().then(s=>s.includes('access_token')||s.includes('code_verifier')),'L02_BROWSER_NO_BEARER_OR_VERIFIER');
    if(mode==='success'){
      assert.deepStrictEqual(await f.command('finish'),{finished:true});
      const repeated=await page.goto(link.href);assert.strictEqual(repeated.status(),409,'L02_BROWSER_CALLBACK_ONCE');
      assert.deepStrictEqual(await f.command('status'),{exchanges:1,identity_exists:true});
    }else{
      if(mode==='cancel')assert.deepStrictEqual(await f.command('finish'),{finished:false});
      assert.deepStrictEqual(await f.command('status'),{exchanges:0,identity_exists:false});
    }
    assert.strictEqual(tokenRequests,0,'L02_BROWSER_MUST_NOT_EXCHANGE_TOKEN');assert.strictEqual(forbidden,0,'L02_REAL_PROVIDER_CALLS_ZERO');
    console.log('PASS L02_LOOPBACK_'+mode.toUpperCase().replaceAll('-','_'));passed++;
   }finally{await page.close();await f.close()}
  }
 }finally{await browser.close()}
 console.log('L02_BROWSER_RESULT engine='+ (engine===webkit?'webkit':'chromium')+' passed='+passed+' failed=0');
})().catch(error=>{console.error(error.stack);process.exitCode=1});

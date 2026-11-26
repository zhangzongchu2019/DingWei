// Safari UX: real Console/login handlers + renderer/client; SW race/denial is injected at browser API boundary.
const assert=require('assert'),fs=require('fs'),path=require('path'),http=require('http'),crypto=require('crypto');
const {execFileSync}=require('child_process');
const {chromium,webkit,devices}=require('playwright');
const {agentRecord}=require('./fixture-agents');
const root=path.join(__dirname,'..'),args=process.argv.slice(2),arg=k=>args.find(x=>x.startsWith(k+'='))?.slice(k.length+1);
const mutation=arg('--mutate')||'',out=arg('--evidence'),engine=args.includes('--webkit')?webkit:chromium;
const originals=f=>fs.readFileSync(path.join(root,f),'utf8');
let client=originals('internal/m8/pwa-assets/client.js'),renderer=originals('view-service/renderer-canary-sse.html');
const pages=Object.fromEntries(['console','legacy','newplat'].map(mode=>[mode,execFileSync('go',['run','./view-service/console-hosted-page-fixture'],{cwd:root,env:{...process.env,DW_CONSOLE_LOGIN_FIXTURE:mode},encoding:'utf8'})]));
const instruction='请在飞书里发给 UnifiedRobot 机器人，不要发进 Agent 对话：';
let replacements=0;
const replace=(text,from,to)=>{const n=text.split(from).length-1;assert(n>=1,`mutation ${mutation} anchor count must be >=1, got ${n}`);replacements+=n;return text.replace(from,to);};
switch(mutation){
 case '':break;
 case 'install-desktop':client=replace(client,'!standalone && mobileSafari && !helpDismissed','!standalone && !helpDismissed');break;
 case 'install-dismiss':client=replace(client,"localStorage.setItem(helpDismissedKey, '1')","localStorage.removeItem(helpDismissedKey)");break;
 case 'install-close':client=replace(client,"if (help) help.hidden = true;\n    helpDismissed = true;","/* removed immediate close */\n    helpDismissed = true;");break;
 case 'update-state':client=replace(client,"if (update) update.hidden = !waiting || waiting.state === 'activated' || waiting.state === 'redundant';","if (update && waiting) update.hidden = false;");break;
 case 'update-controller':client=replace(client,"navigator.serviceWorker.addEventListener('controllerchange', () => { if (update) update.hidden = true; });",'/* removed controllerchange UI reconciliation */');break;
 case 'update-missing':client=replace(client,"if (window.confirm('当前没有等待中的更新。请先保存未提交内容，刷新页面检查当前版本？')) location.reload();",'return; /* old silent no-waiting path */');break;
 case 'update-blocked':client=replace(client,"updateNotice(result ? '暂不能更新：", "updateNotice(result ? 'MUTANT：");break;
 case 'input-native':renderer=replace(renderer,'      appearance: none;\n      -webkit-appearance: none;\n      font: inherit;\n      line-height: 1.55;\n      min-width: 0;\n      overflow-x: hidden;\n','');break;
 case 'login-legacy':pages.legacy=replace(pages.legacy,instruction,'请在飞书发送：');break;
 case 'login-newplat':pages.newplat=replace(pages.newplat,instruction,'请在飞书里向机器人发送：');break;
 default:throw Error('unknown mutation '+mutation);
}
assert(!mutation||replacements>=1,'mutation must change actual product bytes');
const sockets=new Set(),server=http.createServer((req,res)=>{const u=new URL(req.url,'http://fixture');const send=(type,body,status=200)=>{res.writeHead(status,{'content-type':type,'cache-control':'no-store'});res.end(body);};const json=b=>send('application/json',JSON.stringify(b));
 if(u.pathname==='/console/')return send('text/html; charset=utf-8',pages.console);
 if(u.pathname.startsWith('/login-'))return send('text/html; charset=utf-8',pages[u.pathname.slice(7)]);
 if(u.pathname==='/console/pwa/client.js')return send('text/javascript',client);
 if(u.pathname==='/api/console/agents')return json({agents:[agentRecord('safari.zzc',true)]});
 if(u.pathname.startsWith('/api/console/'))return json({});
 if(u.pathname==='/console/login/status')return send('application/json','{}',202);
 if(u.pathname==='/view/safari.zzc')return send('text/html; charset=utf-8',renderer);
 if(u.pathname.endsWith('/history'))return json({generation:'safari',events:[{cursor:{generation:'safari',seq:1},event_id:'one',event:{kind:'assistant_text',text:'合成短历史。',delivery_id:'d',turn_id:'t',ts:1700000000000}}],gaps:[],has_older:false,high_water:1});
 if(u.pathname.endsWith('/status'))return json({session:'safari.zzc',readonly:true,auth_mode:'legacy',state:'running'});
 if(u.pathname.endsWith('/events')){res.writeHead(200,{'content-type':'text/event-stream'});res.write(': ready\n\n');return;}
 if(u.pathname.startsWith('/view/'))return json({});
 send('text/plain','not found',404);
});server.on('connection',s=>{sockets.add(s);s.on('close',()=>sockets.delete(s));});
function swBoundary(){
 const sw=new EventTarget(),registration=new EventTarget();let mode='deny';
 const worker=new EventTarget();worker.state='installed';worker.postMessage=(data,ports)=>{
  if(data.type==='PWA_GET_VERSION')ports[0].postMessage({type:'PWA_VERSION',version:'fixture-v2'});
  if(data.type==='PWA_ACTIVATE_AFTER_CONFIRM')ports[0].postMessage({type:'PWA_ACTIVATION_RESULT',activated:mode==='allow'});
 };
 registration.waiting=worker;registration.installing=null;registration.update=async()=>{};
 sw.register=async()=>registration;sw.getRegistration=async()=>registration;
 Object.defineProperty(navigator,'serviceWorker',{configurable:true,value:sw});
 window.__swFixture={registration,worker,controller:()=>sw.dispatchEvent(new Event('controllerchange')),state:state=>{worker.state=state;registration.waiting=null;worker.dispatchEvent(new Event('statechange'));},missing:()=>{registration.waiting=null;},allow:()=>{mode='allow';}};
}
(async()=>{await new Promise(ok=>server.listen(0,'127.0.0.1',ok));let browser,failed=0;const results=[],shots=[];
 const check=async(name,fn)=>{try{await fn();results.push({name,pass:true});console.log('PASS '+name);}catch(e){failed++;results.push({name,pass:false,error:e.message});console.log('FAIL '+name+' '+e.message);}};
 try{browser=await engine.launch({headless:true,...(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE?{executablePath:process.env.PW_WEBKIT_EXECUTABLE}:{}),...(engine===chromium?{args:['--no-sandbox']}:{} )});const base='http://localhost:'+server.address().port;
 async function pageFor(options={}){const context=await browser.newContext({viewport:{width:1440,height:900},...options});await context.addInitScript(swBoundary);const page=await context.newPage();page.setDefaultTimeout(5000);return{context,page};}
 await check('SU1 desktop Safari must not show mobile installation help',async()=>{const{context,page}=await pageFor();try{await page.goto(base+'/console/');await page.waitForTimeout(1700);assert(await page.locator('#pwaInstallHelp').isHidden(),'desktop install help must stay hidden without beforeinstallprompt');}finally{await context.close();}});
 await check('SU1 mobile help closes and remembers across reload',async()=>{const{context,page}=await pageFor({viewport:{width:393,height:852},userAgent:devices['iPhone 15 Pro'].userAgent});try{await page.goto(base+'/console/');await page.locator('#pwaInstallHelp').waitFor({state:'visible'});await page.locator('#pwaInstallHelpClose').click();assert(await page.locator('#pwaInstallHelp').isHidden(),'close must hide installation help immediately');await page.reload();await page.waitForTimeout(1600);assert(await page.locator('#pwaInstallHelp').isHidden(),'dismissed help must stay hidden after reload');assert.strictEqual(await page.evaluate(()=>localStorage.getItem('dw-pwa-install-help-dismissed')),'1','dismissal must persist in localStorage');}finally{await context.close();}});
 await check('SU1 denied storage does not break close',async()=>{const{context,page}=await pageFor({userAgent:devices['iPhone 15 Pro'].userAgent});try{await context.addInitScript(()=>{Storage.prototype.setItem=()=>{throw new DOMException('denied','SecurityError')};Storage.prototype.getItem=()=>{throw new DOMException('denied','SecurityError')};});await page.goto(base+'/console/');await page.locator('#pwaInstallHelpClose').click();assert(await page.locator('#pwaInstallHelp').isHidden(),'denied storage still closes help');}finally{await context.close();}});
 for(const state of ['activated','redundant'])await check('SU2 waiting '+state+' hides stale update button',async()=>{const{context,page}=await pageFor();try{await page.goto(base+'/console/');await page.locator('#pwaUpdate').waitFor({state:'visible'});await page.evaluate(state=>window.__swFixture.state(state),state);assert(await page.locator('#pwaUpdate').isHidden(),'waiting disappearing via '+state+' must hide update button');}finally{await context.close();}});
 await check('SU2 controllerchange hides stale update button',async()=>{const{context,page}=await pageFor();try{await page.goto(base+'/console/');await page.locator('#pwaUpdate').waitFor({state:'visible'});await page.evaluate(()=>window.__swFixture.controller());assert(await page.locator('#pwaUpdate').isHidden(),'controllerchange must hide update button');}finally{await context.close();}});
 await check('SU2 missing waiting prompts and refreshes only on consent',async()=>{const{context,page}=await pageFor();try{await page.goto(base+'/console/');await page.locator('#pwaUpdate').waitFor({state:'visible'});await page.evaluate(()=>window.__swFixture.missing());let dialog='';page.once('dialog',async d=>{dialog=d.message();await d.accept();});await Promise.all([page.waitForEvent('domcontentloaded'),page.locator('#pwaUpdate').click()]);assert(dialog.includes('当前没有等待中的更新'),'missing waiting must prompt instead of silently returning');}finally{await context.close();}});
 await check('SU2 blocked safety gives visible reason and retains draft',async()=>{const{context,page}=await pageFor();try{await page.goto(base+'/console/');await page.locator('#pwaUpdate').waitFor({state:'visible'});await page.evaluate(()=>{const t=document.createElement('textarea');t.id='draftFixture';t.value='UNSAVED';document.body.append(t);});page.once('dialog',d=>d.accept());await page.locator('#pwaUpdate').click();await page.waitForFunction(()=>document.getElementById('pwaUpdateStatus')?.textContent.includes('未保存'));assert((await page.locator('#pwaUpdateStatus').textContent()).includes('暂不能更新'),'safety rejection must state a reason');assert.strictEqual(await page.locator('#draftFixture').inputValue(),'UNSAVED','blocked update must retain draft');assert.strictEqual(await page.locator('#pwaUpdate').isEnabled(),true,'retry remains possible');}finally{await context.close();}});
 for(const mode of ['legacy','newplat'])await check('SU4 '+mode+' login gives correct bot destination',async()=>{const{context,page}=await pageFor();try{await page.goto(base+'/login-'+mode);if(mode==='newplat')await page.evaluate(()=>document.getElementById('fsBox').hidden=false);assert((await page.locator('main').innerText()).includes(instruction),'login must say UnifiedRobot and never Agent conversation');}finally{await context.close();}});
 for(const width of [1440,393])for(const theme of ['light','dark'])await check(`SU3 themed input is usable ${width} ${theme}`,async()=>{const{context,page}=await pageFor({viewport:{width,height:900},...(width===393?{userAgent:devices['iPhone 15 Pro'].userAgent,isMobile:true,deviceScaleFactor:3}:{} )});try{await context.addInitScript(theme=>localStorage.setItem('dw-theme',theme),theme);await page.goto(base+'/console/');if(width===393)await page.locator('#navToggle').click();await page.locator('#a button').first().click();await page.waitForFunction(()=>document.querySelector('#panes iframe')?.contentDocument?.getElementById('humanInput'));const frame=page.frames().find(f=>f.url().includes('/view/'));assert(frame,'renderer frame navigated');await frame.waitForFunction(()=>document.getElementById('timeline').children.length>0);await frame.evaluate(()=>{stats.readonly=false;updateHeaderLock();});await frame.locator('#humanInput').fill('测试输入 Safari line');
 const m=await frame.locator('#humanInput').evaluate(n=>{const c=getComputedStyle(n),r=n.getBoundingClientRect();return{height:r.height,width:r.width,clientHeight:n.clientHeight,clientWidth:n.clientWidth,scrollWidth:n.scrollWidth,paddingTop:parseFloat(c.paddingTop),paddingBottom:parseFloat(c.paddingBottom),lineHeight:parseFloat(c.lineHeight),fontFamily:c.fontFamily,bodyFont:getComputedStyle(document.body).fontFamily,appearance:c.getPropertyValue('-webkit-appearance')||c.appearance,overflowX:c.overflowX};});
 assert.strictEqual(m.fontFamily,m.bodyFont,'textarea must inherit themed font rather than platform native font');assert(Number.isFinite(m.lineHeight),'textarea must have explicit computable line-height');assert(m.clientHeight-m.paddingTop-m.paddingBottom>=m.lineHeight-1,'one complete textarea line must fit without clipping');assert(m.height>=42&&m.height<=140,'textarea measured height must be 42..140');assert.strictEqual(m.appearance,'none','textarea native appearance must be normalized');assert.strictEqual(m.overflowX,'hidden','textarea must not reserve a native horizontal scrollbar');assert(m.scrollWidth<=m.clientWidth+1,'short input has no hidden horizontal overflow');
 await frame.locator('#humanInput').fill('换行正文 '.repeat(200));const tall=await frame.locator('#humanInput').evaluate(n=>({height:n.getBoundingClientRect().height,scroll:n.scrollHeight,client:n.clientHeight}));assert(tall.height<=140&&tall.scroll>tall.client,'long drafts remain vertically scrollable under 140px cap');
 await frame.locator('#humanInput').fill('修后可输入');if(out){fs.mkdirSync(out,{recursive:true});const data=await page.screenshot(),w=data.readUInt32BE(16),h=data.readUInt32BE(20);assert(Math.min(w,h)>=64,'PNG minimum size before evidence');const file=`${engine.name()}-${width}-${theme}.png`;fs.writeFileSync(path.join(out,file),data);shots.push({file,width:w,height:h,sha256:crypto.createHash('sha256').update(data).digest('hex'),metrics:m});}
 }finally{await context.close();}});
 }finally{if(browser)await browser.close();for(const s of sockets)s.destroy();await new Promise(ok=>server.close(ok));if(out){fs.mkdirSync(out,{recursive:true});fs.writeFileSync(path.join(out,'RESULT.json'),JSON.stringify({engine:engine.name(),mutation,replacements,results,shots},null,2)+'\n');}}
 console.log(JSON.stringify({engine:engine.name(),mutation,replacements,pass:results.filter(x=>x.pass).length,fail:failed}));process.exitCode=failed?1:0;
})().catch(e=>{console.error(e);for(const s of sockets)s.destroy();server.close();process.exitCode=1;});

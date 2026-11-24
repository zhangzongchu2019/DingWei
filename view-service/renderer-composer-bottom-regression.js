// Production Console shell + renderer; short history must not leave the input floating.
const assert=require('assert'),fs=require('fs'),path=require('path'),http=require('http'),crypto=require('crypto');
const {execFileSync}=require('child_process');
const {chromium,webkit,devices}=require('playwright');
const {agentRecord}=require('./fixture-agents');
const root=path.join(__dirname,'..');
const args=process.argv.slice(2),arg=n=>args.find(x=>x.startsWith(n+'='))?.slice(n.length+1);
const ref=arg('--source-ref'),out=arg('--evidence'),observe=args.includes('--observe'),mutate=args.includes('--mutate=drop-console-grid'),skipBootstrap=args.includes('--mutate=drop-history-bootstrap');
const read=f=>ref?execFileSync('git',['show',`${ref}:${f}`],{cwd:root,encoding:'utf8'}):fs.readFileSync(path.join(root,f),'utf8');
const go=read('internal/m8/console_auth.go'),start='const consolePageHTML = `',end='`\n\nfunc (h *Hub) HandleConsoleAgents';
assert(go.includes(start)&&go.includes(end));
const shell=go.slice(go.indexOf(start)+start.length,go.indexOf(end)).replaceAll('{{CONSOLE_VERSION}}','fixture').replaceAll('{{CONSOLE_COMMIT}}','fixture').replaceAll('{{CONSOLE_VERSION_TEXT}}','fixture');
let renderer=read('view-service/renderer-canary-sse.html');
if(mutate){const from='body.console-view .app { grid-template-rows: minmax(0, 1fr) auto; }';assert(renderer.includes(from),'mutation anchor');renderer=renderer.replace(from,'/* mutation: restore three rows with hidden header */');}
if(skipBootstrap){const from='      await loadSessionHistory();';assert.strictEqual(renderer.split(from).length-1,1,'bootstrap mutation anchor');renderer=renderer.replace(from,'      /* mutation: omit initial history load */');}
const session='owner-composer-2642';let history='short';
const json=(r,x)=>{r.writeHead(200,{'Content-Type':'application/json'});r.end(JSON.stringify(x));};
const html=(r,x)=>{r.writeHead(200,{'Content-Type':'text/html; charset=utf-8'});r.end(x);};
const server=http.createServer((q,r)=>{const u=new URL(q.url,'http://fixture');
 if(u.pathname==='/console')return html(r,shell);
 if(u.pathname==='/api/console/agents')return json(r,{agents:[agentRecord(session,true)]});
 if(u.pathname==='/api/console/platform')return json(r,{role:'owner',actions:['read'],items:[]});
 if(u.pathname.startsWith('/api/console/'))return json(r,{});
 if(u.pathname===`/view/${session}`)return html(r,renderer);
 if(u.pathname.endsWith('/status'))return json(r,{session,state:'running',readonly:true,can_write:false,auth_mode:'legacy',owner:'owner',model:'fixture',turns:1});
 if(u.pathname.endsWith('/history')){
  const older=u.searchParams.has('before'),n=older?2:history==='short'?1:150;
  const events=Array.from({length:n},(_,i)=>{
   const seq=older?98+i:history==='short'?100:i+1;
   return {cursor:{generation:'composer',seq},event_id:`composer-${seq}`,received_at:new Date(1700000000000+seq).toISOString(),event:{kind:'assistant_text',text:older?`EARLIER_HISTORY_${seq}`:history==='short'?'INITIAL_SHORT_HISTORY 已回复：短历史布局复现':'长历史正文 '+i+' 这一段用于产生真实的会话滚动。'.repeat(5),delivery_id:`d-${seq}`,turn_id:`t-${seq}`,stage:'cli_injected',ts:1700000000000+seq}};
  });
  return json(r,{generation:'composer',high_water:history==='short'?100:150,events,gaps:[],gap_before:!older,has_older:history==='short'&&!older,before_seq:history==='short'&&!older?100:null});
 }
 if(u.pathname.endsWith('/events')){r.writeHead(200,{'Content-Type':'text/event-stream','Cache-Control':'no-cache'});r.write(': ready\n\n');q.on('close',()=>r.end());return;}
 if(u.pathname.endsWith('/tasks')||u.pathname.endsWith('/page'))return json(r,{});
 r.writeHead(404);r.end();
});
const measure=()=>{const rect=s=>{const n=document.querySelector(s);return n?{...n.getBoundingClientRect().toJSON(),display:getComputedStyle(n).display,position:getComputedStyle(n).position,heightCSS:getComputedStyle(n).height,scrollHeight:n.scrollHeight,clientHeight:n.clientHeight,gridRows:getComputedStyle(n).gridTemplateRows}:null;};return{viewport:{width:innerWidth,height:innerHeight,dpr:devicePixelRatio},html:rect('html'),body:rect('body'),app:rect('.app'),header:rect('header.topbar'),main:rect('.main'),timeline:rect('#timeline'),composer:rect('.composer'),input:rect('#humanInput'),inner:rect('.composer-inner'),paddingBottom:parseFloat(getComputedStyle(document.querySelector('.composer')).paddingBottom),scroll:{height:document.documentElement.scrollHeight,width:document.documentElement.scrollWidth}};};
(async()=>{if(out)fs.mkdirSync(out,{recursive:true});await new Promise(ok=>server.listen(0,'127.0.0.1',ok));const base=`http://127.0.0.1:${server.address().port}`,engine=args.includes('--webkit')?webkit:chromium,browser=await engine.launch({headless:true,...(engine===webkit&&arg('--webkit-executable')?{executablePath:arg('--webkit-executable')}:{}),args:engine===chromium?['--no-sandbox']:[]});let failed=0;const rows=[];
 try{for(const vp of [{width:1280,height:900},{width:1440,height:900},{width:393,height:852}])for(const h of ['short','long'])for(const mode of ['embedded','standalone']){
 history=h;const context=await browser.newContext({viewport:vp,deviceScaleFactor:vp.width===393?3:1,...(vp.width===393?{isMobile:true,hasTouch:true,...(engine===webkit?{userAgent:devices['iPhone 15 Pro'].userAgent}:{})}:{})});
 const page=await context.newPage();let frame=page,outer=null;const historyNetwork=[];page.on('response',response=>{if(new URL(response.url()).pathname.endsWith('/history'))historyNetwork.push({url:new URL(response.url()).pathname+new URL(response.url()).search,status:response.status()});});
 try{
 if(mode==='embedded'){await page.goto(base+'/console');if(vp.width===393)await page.locator('#navToggle').click();await page.locator('#a button').first().click();await page.waitForFunction(()=>!!document.querySelector('#panes iframe'));const deadline=Date.now()+5000;while(!page.frames().some(f=>f.url().includes('/view/'))&&Date.now()<deadline)await page.waitForTimeout(25);frame=page.frames().find(f=>f.url().includes('/view/'));assert(frame,'production iframe loaded');}
 else await page.goto(base+`/view/${session}`);
 const networkDeadline=Date.now()+5000;while(!historyNetwork.length&&Date.now()<networkDeadline)await page.waitForTimeout(25);
 assert(historyNetwork.some(x=>x.status===200&&!x.url.includes('before=')),'initial history MUST load actively with HTTP200 before any user gesture');
 await frame.waitForFunction(n=>document.getElementById('timeline').children.length>=n,h==='short'?1:100,{timeout:15000});
 if(mode==='embedded'&&renderer.includes("classList.toggle('console-view'"))await frame.waitForFunction(()=>document.body.classList.contains('console-view'));
 await page.waitForTimeout(100);
 if(mode==='embedded')outer=await page.evaluate(()=>{const keys=['html','body','main','.console-toprow','#tabs','#panes','#panes iframe'];return Object.fromEntries(keys.map(s=>{const n=document.querySelector(s);return[s,n?{...n.getBoundingClientRect().toJSON(),heightCSS:getComputedStyle(n).height,display:getComputedStyle(n).display}:null];}));});
 const m=await frame.evaluate(measure),gap=m.viewport.height-(m.inner.bottom+m.paddingBottom),name=`${vp.width}-${h}-${mode}`;
 const row={name,engine:engine.name(),browserVersion:browser.version(),source:ref||'worktree',mutation:skipBootstrap?'drop-history-bootstrap':mutate,historyNetwork,outer,renderer:m,inputBottomGapExcludingPadding:gap};rows.push(row);
 if(out){fs.mkdirSync(out,{recursive:true});const png=await page.screenshot();const width=png.readUInt32BE(16),height=png.readUInt32BE(20);assert(width>=64&&height>=64,'viewport PNG minimum dimensions before evidence');fs.writeFileSync(path.join(out,name+'.png'),png);row.png={file:name+'.png',width,height,sha256:crypto.createHash('sha256').update(png).digest('hex')};}
 const checks=()=>{assert(Math.abs(gap)<=2,`composer input bottom must meet viewport minus footer padding (<=2px), gap=${gap}`);assert(Math.abs(m.composer.bottom-m.viewport.height)<=2,'composer footer bottom must meet viewport');assert(m.scroll.width<=m.viewport.width+1,'no horizontal overflow');if(outer){assert(Math.abs(outer['#panes iframe'].bottom-outer.body.bottom)<=2,'iframe fills shell to bottom');assert(Math.abs(outer['#panes iframe'].height-m.viewport.height)<=2,'iframe viewport height chain');}if(h==='long')assert(m.timeline.scrollHeight>m.timeline.clientHeight,'long history must have real scrollable overflow');};
 try{
  checks();
  if(h==='short'){
   assert(m.timeline.scrollHeight<=m.timeline.clientHeight+1,'short history must fit without a scrollbar');
   assert((await frame.locator('#timeline').textContent()).includes('INITIAL_SHORT_HISTORY'),'Hub first-page body visible before gesture');
   assert.strictEqual(historyNetwork.length,1,'short idle page must load exactly one initial page');
   if(ref==='eb1d47a6')await frame.locator('#historyOlder').click();
   else if(vp.width===393)await frame.locator('#timeline').evaluate(n=>{n.dispatchEvent(new TouchEvent('touchstart',{touches:[new Touch({identifier:1,target:n,clientY:80})],bubbles:true}));n.dispatchEvent(new TouchEvent('touchmove',{touches:[new Touch({identifier:1,target:n,clientY:130})],bubbles:true}));});
   else {const box=await frame.locator('#timeline').boundingBox();await page.mouse.move(box.x+box.width/2,box.y+Math.min(40,box.height/2));await page.mouse.wheel(0,-300);}
   await frame.waitForFunction(()=>document.getElementById('timeline').textContent.includes('EARLIER_HISTORY_98'),null,{timeout:5000});
   assert(historyNetwork.some(x=>x.status===200&&x.url.includes('before=100')),'short page upward gesture must request older history with HTTP200');
   assert((await frame.locator('#timeline').textContent()).includes('INITIAL_SHORT_HISTORY'),'older page keeps initial history');
  }
  row.pass=true;console.log('PASS',name,'gap',gap,'history',JSON.stringify(historyNetwork));}catch(e){row.pass=false;row.error=e.message;failed++;console.log('FAIL',name,e.message);}
 }catch(e){failed++;rows.push({name:`${vp.width}-${h}-${mode}`,historyNetwork,error:e.stack,pass:false});console.log('FAIL fixture',e.stack);}finally{await context.close();}
 }
 }finally{if(out)fs.writeFileSync(path.join(out,'RESULT.json'),JSON.stringify({source:ref||'worktree',engine:engine.name(),version:browser.version(),failed,rows},null,2)+'\n');await browser.close();await new Promise(ok=>server.close(ok));}
 console.log(`composer regression: ${rows.filter(x=>x.pass).length}/${rows.length}, failures=${failed}`);process.exitCode=observe?0:failed?1:0;
})().catch(e=>{console.error(e);server.close();process.exitCode=1;});

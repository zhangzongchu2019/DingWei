// Real production Console + renderer in two engines; local API contracts only.
const assert=require('assert'),http=require('http'),fs=require('fs'),path=require('path');
const {execFileSync}=require('child_process');const {chromium,webkit}=require('playwright');
const root=path.join(__dirname,'..'),args=process.argv.slice(2),baseline=args.includes('--baseline');
const cut=(args.find(a=>a.startsWith('--mutate='))||'').split('=')[1]||'';
let html=execFileSync('go',['run','./view-service/console-hosted-page-fixture'],{cwd:root,encoding:'utf8',env:{...process.env,DW_CONSOLE_HOSTED_FIXTURE:'0',DW_CONSOLE_HOSTED_ACCESS_FIXTURE:'0',DW_CONSOLE_TEMP_GROUPS_FIXTURE:'1'}});
let renderer=fs.readFileSync(path.join(__dirname,'renderer-canary-sse.html'),'utf8');
const replace=(s,a,b)=>{assert(s.includes(a),'mutation anchor absent: '+cut);return s.replace(a,b);};
if(cut==='selection')html=replace(html,'var groups=tempGroupSnapshot,body=document.getElementById(\'tempGroupItems\');','var groups=tempGroupSnapshot,body=document.getElementById(\'tempGroupItems\');body.replaceChildren();');
if(cut==='copy')html=replace(html,'navigator.clipboard.writeText(full)','navigator.clipboard.writeText("wrong-address")');
if(cut==='mention')renderer=replace(renderer,'humanInput.setRangeText(prefix+"@"+d.full_name+" ",start,end,"end");','humanInput.setRangeText(prefix+"@wrong-address ",start,end,"end");');
if(cut==='readonly')renderer=replace(renderer,'!stats.readonly&&!humanInput.disabled&&!humanInput.readOnly','true');
if(cut==='source')renderer=replace(renderer,'event.source!==parent || ','');
if(cut==='origin')renderer=replace(renderer,'event.origin!==location.origin || ','');
if(cut==='instance')renderer=replace(renderer,'d.instance!==viewRefreshInstance || ','');
if(cut==='input-event')renderer=replace(renderer,"humanInput.dispatchEvent(new Event('input',{bubbles:true}));",'');
if(cut==='no-input')html=replace(html,"consoleExternalFeedback('请先打开一个会话输入框');","consoleExternalFeedback('');");
const session='Helper.owner',full='lbla_AG13.ex1823fae7c81648';
const group={code:'AG13',seq:13,generation:1,external_full_name:full,external_display_label:'李炳隆 · '+full,external_agent_id:'ext13',target_full_name:session,target_agent_id:'helper',expires_at:'2099-12-01T00:00:00Z',can_dissolve:false,members:[{role:'external',full_name:full},{role:'internal',full_name:session}]};
const sockets=new Set();let posts=0,details=0;
const server=http.createServer((q,s)=>{const u=new URL(q.url,'http://fixture'),p=u.pathname;if(p.endsWith('.js'))console.log('CEM_SCRIPT_REQUEST '+p);const json=(x,status=200)=>{s.writeHead(status,{'content-type':'application/json'});s.end(JSON.stringify(x));};
 if(p==='/console/pwa/client.js'){s.writeHead(200,{'content-type':'application/javascript'});return s.end(fs.readFileSync(path.join(root,'internal/m8/pwa-assets/client.js')));}
 if(q.method==='POST'){posts++;return json({error:'no_business_post_in_this_suite'},405);}
 if(p==='/console'){s.writeHead(200,{'content-type':'text/html; charset=utf-8'});return s.end(html);}
 if(p==='/api/console/agents')return json({agents:[{agent_id:'helper',full_name:session,name:'Helper',session:'helper',online:true,origin:'selfhost',state:'active'}]});
 if(p==='/api/console/agent-groups')return json({groups:[],owned_agents:[]});
 if(p==='/api/console/temp-groups')return json({temp_groups:[group]});
 if(p==='/api/console/temp-groups/AG13'){details++;return json(group);}
 if(p==='/api/console/platform')return json({role:'owner',actions:[],items:[],feishu_bound:true});
 if(p==='/view/'+session||p==='/view/Neighbor.owner'){s.writeHead(200,{'content-type':'text/html; charset=utf-8'});return s.end(renderer);}
 if(p.endsWith('/status'))return json({session,state:'idle',readonly:false,owner:'fixture'});
 if(p.endsWith('/history'))return json({events:[],has_more:false});
 if(p.endsWith('/events')){s.writeHead(200,{'content-type':'text/event-stream'});s.write(': open\n\n');return;}
 return json({items:[]});
});server.on('connection',s=>{sockets.add(s);s.on('close',()=>sockets.delete(s));});
(async()=>{await new Promise(r=>server.listen(0,'127.0.0.1',r));const engine=args.includes('--webkit')?webkit:chromium;
 const browser=await engine.launch({headless:true,...(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE?{executablePath:process.env.PW_WEBKIT_EXECUTABLE}:{}),...(engine===chromium?{args:['--no-sandbox']}: {})});let failures=0,passed=0;
 const check=async(n,f)=>{try{await f();passed++;console.log('PASS '+n);}catch(e){failures++;console.log('FAIL '+n+' '+e.message);}};
 try{const page=await browser.newPage({viewport:{width:1500,height:1000}});page.setDefaultTimeout(8000);const errors=[];page.on('pageerror',e=>errors.push(e.message+' '+e.stack));
 await page.addInitScript(()=>{window.copied=[];Object.defineProperty(navigator,'clipboard',{configurable:true,value:{writeText:async t=>{window.copied.push(t);}}});});
 await page.goto('http://127.0.0.1:'+server.address().port+'/console');await page.evaluate(()=>openGroupWorkspace());await page.locator('#tempGroupItems tr').waitFor();
 await check('CEM1 drag mouseup and refresh preserve selected name',async()=>{for(let round=0;round<3;round++){
 const cell=page.locator('#tempGroupItems tr td').nth(1);await cell.scrollIntoViewIfNeeded();
 const xy=await cell.evaluate(td=>{const t=td.firstChild,r=document.createRange();r.setStart(t,0);r.setEnd(t,Math.min(3,t.length));const b=r.getBoundingClientRect();window.originalNameNode=t;return {x:b.x+1,y:b.y+b.height/2,end:b.right-1};});
 await page.mouse.move(xy.x,xy.y);await page.mouse.down();await page.mouse.move(xy.end,xy.y,{steps:12});
 const before=await page.evaluate(()=>String(getSelection()));await page.mouse.up();
 const after=await page.evaluate(()=>({selection:String(getSelection()),nodeAlive:window.originalNameNode.isConnected}));console.log('CEM_DRAG '+JSON.stringify({round,before,...after}));
 assert(before.length>0,'CEM_DRAG_PRECONDITION actual mouse selected text');assert.equal(after.selection,before,'CEM_SELECTION mouseup lost selected name');assert(after.nodeAlive,'CEM_SELECTION node replaced on click');
 await page.evaluate(()=>refreshTempGroups());assert.equal(await page.evaluate(()=>String(getSelection())),before,'CEM_SELECTION refresh lost selected name');
 // Native copy event observes actual surviving selection; no clipboard-read permission is assumed.
 const copied=await page.evaluate(()=>{let value='';const cb=e=>{value=String(getSelection());e.clipboardData.setData('text/plain',value);e.preventDefault();};document.addEventListener('copy',cb,{once:true});const ok=document.execCommand('copy');return {ok,value};});
 assert(copied.ok&&copied.value===before,'CEM_SELECTION released selection cannot be copied');
 await page.evaluate(()=>getSelection().removeAllRanges());}
 });
 if(baseline){console.log('CEM_BASELINE '+JSON.stringify({passed,failures}));if(failures)process.exitCode=2;return;}
 await check('CEM2 copy full name success and failure feedback',async()=>{await page.locator('.external-copy-full').click();await page.waitForFunction(()=>document.querySelector('#consoleExternalFeedback').textContent==='已复制全名');assert.deepEqual(await page.evaluate(()=>window.copied),[full],'CEM_COPY canonical full name');
 await page.evaluate(()=>navigator.clipboard.writeText=async()=>{throw Error('denied');});await page.locator('.external-copy-full').click();await page.waitForFunction(()=>document.querySelector('#consoleExternalFeedback').textContent.includes('复制失败'));});
 await check('CEM3 no conversation gives visible hint',async()=>{await page.locator('.external-mention').click();assert.equal(await page.locator('#consoleExternalFeedback').textContent(),'请先打开一个会话输入框','CEM_NO_INPUT visible hint');});
 await check('CEM4 ordinary row click still opens detail',async()=>{await page.locator('#tempGroupItems tr td').first().click();await page.waitForFunction(()=>document.querySelector('#tempGroupDetailTitle').textContent.startsWith('AG13 ·'));assert(details>0,'CEM_ROW original detail GET');});
 await page.evaluate(s=>{openTab('Neighbor.owner');openTab(s);},session);await page.waitForFunction(s=>{const e=tabs.get(s);return e&&e.pane.contentDocument&&e.pane.contentDocument.querySelector('#humanInput')&&!e.pane.contentDocument.querySelector('#humanInput').disabled;},session);
 const frame=page.frames().find(f=>f.url().includes('/view/'+session));assert(frame,'real iframe navigated');await page.waitForFunction(()=>{const e=tabs.get('Neighbor.owner');return e&&e.pane.contentDocument&&e.pane.contentDocument.querySelector('#humanInput')&&!e.pane.contentDocument.querySelector('#humanInput').disabled;});const neighbor=page.frames().find(f=>f.url().includes('/view/Neighbor.owner'));await page.evaluate(()=>activate('Neighbor.owner'));await neighbor.locator('#humanInput').fill('邻页草稿保持');await page.evaluate(s=>activate(s),session);
 await check('CEM5 mention inserts at caret in real renderer and retains neighbors',async()=>{await frame.locator('#humanInput').fill('前文 后文');await frame.locator('#humanInput').evaluate(e=>{e.setSelectionRange(3,3);e.dataset.mentionInputEvents='0';e.addEventListener('input',()=>e.dataset.mentionInputEvents=String(Number(e.dataset.mentionInputEvents)+1));});await page.evaluate(()=>openGroupWorkspace());await page.locator('.external-mention').click();
 await page.waitForFunction(()=>document.querySelector('#consoleExternalFeedback').textContent==='已插入提及');assert.equal(await frame.locator('#humanInput').inputValue(),'前文 @'+full+' 后文','CEM_MENTION canonical syntax/caret/trailing space');
 assert.equal(await frame.locator('#humanInput').evaluate(e=>e.selectionStart),3+full.length+2,'CEM_MENTION caret after insertion');assert.equal(await frame.locator('#humanInput').evaluate(e=>e.dataset.mentionInputEvents),'1','CEM_MENTION input event observed');assert.equal(await neighbor.locator('#humanInput').inputValue(),'邻页草稿保持','CEM_NEIGHBOR draft unchanged');});
 await check('CEM6 read-only and forged instance/source/origin do not insert',async()=>{const original=await frame.locator('#humanInput').inputValue();await frame.evaluate(()=>{document.querySelector('#humanInput').disabled=true;});await page.evaluate(()=>openGroupWorkspace());await page.locator('.external-mention').click();await page.waitForFunction(()=>document.querySelector('#consoleExternalFeedback').textContent.includes('不可输入'));assert.equal(await frame.locator('#humanInput').inputValue(),original,'CEM_READONLY no write');
 await frame.evaluate(()=>{document.querySelector('#humanInput').disabled=false;const instance=new URLSearchParams(location.search).get('view_refresh_instance');for(const [source,origin,id] of [[window,location.origin,instance],[parent,'https://wrong.invalid',instance],[parent,location.origin,'wrong']]){window.dispatchEvent(new MessageEvent('message',{source,origin,data:{protocol:'dw-console-mention/v1',type:'insert',instance:id,request_id:'a'.repeat(32),full_name:'evil_AG1.ex11111111111111'}}));}});assert.equal(await frame.locator('#humanInput').inputValue(),original,'CEM_FENCE forged messages refused');});
 await check('CEM7 no business POST or page error',async()=>{assert.equal(posts,0,'CEM_NO_POST action must not send');assert.deepEqual(errors,[]);});console.log('CONSOLE_EXT_MENTION_RESULT '+JSON.stringify({engine:args.includes('--webkit')?'webkit':'chromium',passed,failures,cut}));if(failures)process.exitCode=2;
 }finally{await browser.close();for(const s of sockets)s.destroy();await new Promise(r=>server.close(r));}
})().catch(e=>{console.error(e);for(const s of sockets)s.destroy();server.close();process.exitCode=2;});

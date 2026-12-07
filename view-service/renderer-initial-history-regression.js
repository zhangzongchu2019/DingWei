// Sparse raw event pages must not conceal older readable dialogue. Real HTTP/SSE, production renderer.
const assert=require('assert'),fs=require('fs'),http=require('http'),path=require('path'),crypto=require('crypto');
const {execFileSync}=require('child_process');
const {chromium,webkit}=require('playwright');
const root=path.join(__dirname,'..'),args=process.argv.slice(2),arg=k=>args.find(a=>a.startsWith(k+'='))?.slice(k.length+1);
const ref=arg('--source-ref'),out=arg('--evidence'),selected=arg('--case'),mutation=arg('--mutate')||'';
let renderer=ref?execFileSync('git',['show',ref+':view-service/renderer-canary-sse.html'],{cwd:root,encoding:'utf8'}):fs.readFileSync(path.join(__dirname,'renderer-canary-sse.html'),'utf8');
function change(a,b){assert.strictEqual(renderer.split(a).length-1,1,'mutation anchor '+a);renderer=renderer.replace(a,b);}
if(mutation==='drop-fill')change('      if (initialHistoryLoaded) void fillInitialHistory(historyStartedAt);','      /* mutant: no sparse first-page fill */');
if(mutation==='drop-page-bound')change('pages < 5','pages < 50');
if(mutation==='drop-time-bound')change('const deadline = startedAt + 8000;','const deadline = startedAt + 80000;');
if(mutation==='block-input')change('      await refreshStatus();\n      startViewRefresh();\n      if (initialHistoryLoaded) void fillInitialHistory(historyStartedAt);','      await fillInitialHistory(historyStartedAt);\n      await refreshStatus();\n      startViewRefresh();');
let scenario='',requests=[],statusCount=0,held=[],timers=new Set();
const release=()=>{for(const send of held.splice(0))send();};
const row=(seq,kind='assistant_text',text=`OLDER_DIALOGUE_${seq}`,turn=`t-${seq}`)=>({cursor:{generation:'fill',seq},event_id:`e-${seq}`,received_at:new Date(1700000000000+seq).toISOString(),event:{kind,text,turn_id:turn,delivery_id:turn?`d-${turn}`:undefined,ts:1700000000000+seq,...(kind==='state_change'?{data:{change:'resource_tick'}}:{})}});
const gaps=Array.from({length:100},(_,i)=>({reason:'agent_capacity',lost_events:1,after_seq:i+1}));
const server=http.createServer((q,r)=>{const u=new URL(q.url,'http://fixture'),json=x=>{r.writeHead(200,{'Content-Type':'application/json'});r.end(JSON.stringify(x));};
 if(u.pathname==='/view/fill'){r.writeHead(200,{'Content-Type':'text/html; charset=utf-8'});r.end(renderer);return;}
 if(u.pathname==='/view/fill/status'){statusCount++;return json({session:'fill',state:'running',readonly:false,can_write:true,auth_mode:'legacy',owner:'fixture',model:'fixture'});}
 if(u.pathname==='/view/fill/tasks'||u.pathname==='/view/fill/page')return json({});
 if(u.pathname==='/view/fill/events'){r.writeHead(200,{'Content-Type':'text/event-stream','Cache-Control':'no-cache'});r.write(': open\n\n');q.on('close',()=>r.end());return;}
 if(u.pathname==='/view/fill/history'){
  const before=Number(u.searchParams.get('before')||1001),first=!u.searchParams.has('before');
  const record={url:u.pathname+u.search,count:requests.length+1,at:Date.now(),status:200};requests.push(record);
  let events=[],hasOlder=true;
  if(scenario.startsWith('agentecho-')){
   if(first){const mode=scenario.slice(4);events=Array.from({length:100},(_,i)=>i<94?row(i+1,'assistant_text',`agentecho_CHUNK_${i};`,mode==='same'?'same-turn':mode==='distinct'?`t-${i}`:undefined):row(i+1,'state_change','',mode==='same'?'same-turn':null));if(mode==='offturn')for(const x of events){delete x.event.turn_id;delete x.event.delivery_id;}}
   else hasOlder=false;
  }else if(scenario==='enough'&&first)events=Array.from({length:20},(_,i)=>row(981+i));
  else if(!first&&(scenario==='sparse'||scenario==='enough'||(scenario==='limit'&&requests.length>5)))events=Array.from({length:20},(_,i)=>row(before-20+i));
  else events=Array.from({length:100},(_,i)=>row(before-100+i,i<97?'state_change':'tool_call','',i<97?null:'tools-only'));
  const page={generation:'fill',high_water:1000,events,gaps,has_older:hasOlder,before_seq:events[0]?.cursor.seq||before-100,gap_before:false};
  Object.assign(record,{events:events.length,assistant_text:events.filter(x=>x.event.kind==='assistant_text').length,gaps:gaps.length,has_older:hasOlder,before_seq:page.before_seq});
  const send=()=>{if(!r.destroyed)json(page);};
  if(scenario==='sparse'&&!first&&requests.length===2){held.push(send);return;}
  if(scenario==='budget'){const timer=setTimeout(()=>{timers.delete(timer);send();},first?1500:1950);timers.add(timer);r.on('close',()=>{clearTimeout(timer);timers.delete(timer);});return;}
  return send();
 }
 r.writeHead(404);r.end();
});
const pause=ms=>new Promise(ok=>setTimeout(ok,ms));
async function until(fn,ms=4000){const end=Date.now()+ms;while(Date.now()<end){if(await fn())return true;await pause(20);}return false;}
(async()=>{if(out)fs.mkdirSync(out,{recursive:true});await new Promise(ok=>server.listen(0,'127.0.0.1',ok));const engine=args.includes('--webkit')?webkit:chromium,browser=await engine.launch({headless:true,...(engine===webkit&&arg('--webkit-executable')?{executablePath:arg('--webkit-executable')}:{})});const results=[];
 try{for(const name of ['sparse','limit','budget','enough','agentecho-same','agentecho-distinct','agentecho-offturn']){
 if(selected&&selected!==name)continue;scenario=name;requests=[];statusCount=0;held=[];
 const context=await browser.newContext({viewport:{width:1280,height:900}}),page=await context.newPage();const started=Date.now();let item={name,engine:engine.name(),version:browser.version(),source:ref||'worktree',mutation};
 try{
  await page.goto(`http://127.0.0.1:${server.address().port}/view/fill?mock=1&unlocked=1`);
  assert(await until(()=>requests.length>=1),'initial history requested without gesture');
  if(name==='sparse'){
   assert(await until(()=>requests.length>=2),'sparse initial page MUST automatically fetch older readable history');
   assert(await until(()=>statusCount>=1,500),'input authorization MUST complete before held background history fill');
   assert(await page.locator('#humanInput').isEnabled(),'input remains enabled while older history response is held');
   await page.locator('#humanInput').fill('INPUT_NOT_BLOCKED');
   release();await page.getByText('OLDER_DIALOGUE_881',{exact:false}).waitFor();
   await pause(200);assert.strictEqual(requests.length,2,'20 readable conversations stop automatic fill');
   assert.strictEqual(await page.locator('#humanInput').inputValue(),'INPUT_NOT_BLOCKED','background fill must preserve input draft');
  }else if(name==='limit'){
   assert(await until(()=>requests.length>=5),'sparse archive reaches bounded fill');await pause(250);
   assert.strictEqual(requests.length,5,'initial history MUST stop after five total pages');
   await page.locator('#timeline').evaluate(n=>{n.style.scrollBehavior='auto';n.scrollTop=0;});
   const b=await page.locator('#timeline').boundingBox();await page.mouse.move(b.x+b.width/2,b.y+5);await page.mouse.wheel(0,-300);
   assert(await until(()=>requests.length>=6),'manual upward paging still works after automatic page bound');
   await page.getByText('OLDER_DIALOGUE_481',{exact:false}).waitFor();
  }else if(name==='budget'){
   const initial=requests[0].at;
   assert(await until(async()=>await page.locator('#historyFeedback').isVisible(),10500),'history fill total time budget MUST abort the slow final response');
   item.elapsedFromInitial=Date.now()-initial;assert(item.elapsedFromInitial<9000,'history fill network budget is eight seconds, with scheduling tolerance');
   const n=requests.length;await pause(250);assert.strictEqual(requests.length,n,'budget exhaustion does not loop or retry automatically');assert(n<=5,'budget path also retains five-page cap');
   assert(await page.locator('#humanInput').isEnabled(),'budget timeout does not disable input');
  }else if(name==='enough'){
   await page.getByText('OLDER_DIALOGUE_981',{exact:false}).waitFor();await pause(250);assert.strictEqual(requests.length,1,'20 existing conversations MUST avoid automatic extra history requests');
   const b=await page.locator('#timeline').boundingBox();await page.mouse.move(b.x+b.width/2,b.y+5);await page.mouse.wheel(0,-10000);assert(await until(()=>requests.length>=2),'existing upward paging remains available');
  }else{
   await page.waitForFunction(()=>typeof historyLoading!=='undefined'&&!historyLoading&&document.getElementById('timeline').children.length>0);
   await pause(100);item.projection=await page.evaluate(()=>({turns:document.querySelectorAll('#timeline .turn-group').length,assistantSections:document.querySelectorAll('#timeline .turn-assistant').length,offturnFolds:document.querySelectorAll('#timeline .offturn-fold').length,visibleText:document.getElementById('timeline').innerText,allText:document.getElementById('timeline').textContent}));
   if(name==='agentecho-offturn'){assert.strictEqual(item.projection.offturnFolds,1,'offturn chunks form one existing fold');await page.locator('.offturn-fold > summary').click();}
   await page.waitForFunction(()=>document.getElementById('timeline').textContent.includes('agentecho_CHUNK_93;'));
   const text=await page.locator('#timeline').textContent();for(let i=0;i<94;i++)assert(text.includes(`agentecho_CHUNK_${i};`),'all 94 assistant chunks MUST remain accessible');
   if(name==='agentecho-same')assert.strictEqual(item.projection.assistantSections,1,'94 chunks in one turn are one conversation');
   if(name==='agentecho-distinct')assert.strictEqual(item.projection.assistantSections,94,'94 distinct turns stay 94 conversations');
  }
  item.pass=true;console.log('PASS',name,JSON.stringify({requests:requests.length,projection:item.projection?{turns:item.projection.turns,assistantSections:item.projection.assistantSections,offturnFolds:item.projection.offturnFolds}:undefined}));
 }catch(e){item.pass=false;item.error=e.stack;console.log('FAIL',name,e.message);}
 finally{item.requests=requests;item.statusRequests=statusCount;item.elapsedMs=Date.now()-started;results.push(item);release();for(const t of timers)clearTimeout(t);timers.clear();await context.close();}
 }
 }finally{if(out)fs.writeFileSync(path.join(out,'RESULT.json'),JSON.stringify({engine:engine.name(),version:browser.version(),results},null,2)+'\n');await browser.close();await new Promise(ok=>server.close(ok));}
 const fail=results.filter(x=>!x.pass).length;console.log('initial history:',results.length-fail,'/',results.length,'failures',fail);process.exitCode=fail?1:0;
})().catch(e=>{console.error(e);server.close();process.exitCode=1;});

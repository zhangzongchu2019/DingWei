// Capacity pages deduplicate stable gaps; live append-failure notices retain their legacy adjacency behavior.
const assert=require('assert'),fs=require('fs'),http=require('http'),path=require('path');
const {execFileSync}=require('child_process');const {chromium,webkit}=require('playwright');
const root=path.join(__dirname,'..'),args=process.argv.slice(2),arg=k=>args.find(x=>x.startsWith(k+'='))?.slice(k.length+1),ref=arg('--source-ref'),out=arg('--evidence');
let html=ref?execFileSync('git',['show',ref+':view-service/renderer-canary-sse.html'],{cwd:root,encoding:'utf8'}):fs.readFileSync(path.join(__dirname,'renderer-canary-sse.html'),'utf8');
if(args.includes('--mutate=drop-merge')){const a='    function mergeAdjacentHistoryGaps() {';assert.strictEqual(html.split(a).length-1,1);html=html.replace(a,a+' return; /* mutation: no adjacency merge */');}
let mode='',requests=0;const gaps=Array.from({length:100},(_,i)=>({gap_id:`capacity-${i}`,reason:'agent_capacity',lost_events:1,after_seq:i,before_seq:i+2,started_at:new Date(1700000000000+i).toISOString()}));
const server=http.createServer((q,r)=>{const u=new URL(q.url,'http://fixture'),json=v=>{r.writeHead(200,{'Content-Type':'application/json'});r.end(JSON.stringify(v));};
 if(u.pathname==='/view/gaps'){r.writeHead(200,{'Content-Type':'text/html; charset=utf-8'});r.end(html);return;}
 if(u.pathname.endsWith('/status'))return json({session:'gaps',state:'running',readonly:true,can_write:false,auth_mode:'legacy',owner:'fixture'});
 if(u.pathname.endsWith('/tasks')||u.pathname.endsWith('/page'))return json({});
 if(u.pathname.endsWith('/history')){requests++;const seq=u.searchParams.has('before')?Number(u.searchParams.get('before'))-100:501;return json({generation:'gaps',high_water:600,events:mode==='live'||mode==='separated'?[]:Array.from({length:100},(_,i)=>({cursor:{generation:'gaps',seq:seq+i},event_id:`e-${seq+i}`,event:{kind:'state_change',data:{change:'resource_tick'}}})),gaps:mode==='live'||mode==='separated'?[]:gaps,gap_before:false,has_older:mode==='cross'&&requests<5,before_seq:seq});}
 if(u.pathname.endsWith('/events')){r.writeHead(200,{'Content-Type':'text/event-stream','Cache-Control':'no-cache'});r.write(': open\n\n');if(mode==='live'||mode==='separated'){for(let i=0;i<100;i++)r.write(`data: ${JSON.stringify({kind:'state_change',data:{change:'resource_tick'},_history_gap:{reason:'agent_capacity',lost_events:1}})}\n\n`);r.write(`data: ${JSON.stringify({kind:'assistant_text',text:'GAP_STREAM_END',turn_id:'end',delivery_id:'end'})}\n\n`);}q.on('close',()=>r.end());return;}
 r.writeHead(404);r.end();
});
const measure=()=>[...document.querySelectorAll('#timeline > .event-card')].filter(n=>n.classList.contains('history-gap-notice')).map(n=>({text:n.textContent,segments:Number(n.dataset.historyGapCount)||null}));
(async()=>{if(out)fs.mkdirSync(out,{recursive:true});await new Promise(ok=>server.listen(0,'127.0.0.1',ok));const engine=args.includes('--webkit')?webkit:chromium,browser=await engine.launch({headless:true,...(engine===webkit&&arg('--webkit-executable')?{executablePath:arg('--webkit-executable')}:{})});const rows=[];
 try{for(const name of ['page','live','cross','separated']){mode=name;requests=0;const context=await browser.newContext({viewport:{width:1280,height:900}}),page=await context.newPage();let row={name,source:ref||'worktree'};
 try{
  await page.goto(`http://127.0.0.1:${server.address().port}/view/gaps`);
  if(mode==='live'||mode==='separated')await page.getByText('GAP_STREAM_END',{exact:false}).waitFor();
  else await page.waitForFunction(()=>typeof historyLoading!=='undefined'&&!historyLoading&&document.querySelector('#timeline .event-card'));
  if(mode==='cross'){
   while(requests<5){const prior=requests;await page.locator('#historyOlder').focus();await page.locator('#historyOlder').press('Enter');const end=Date.now()+3000;while(requests===prior&&Date.now()<end)await page.waitForTimeout(20);assert(requests>prior,'cross-page history request progresses');await page.waitForFunction(()=>!historyLoading);}
  }
  await page.waitForTimeout(100);
  if(mode==='separated')await page.evaluate(()=>{const t=document.getElementById('timeline'),original=[...t.querySelectorAll('.event-card')].find(n=>n.textContent==='这段历史未保存');const left=original.cloneNode(true),right=original.cloneNode(true),body=document.createElement('article');left.dataset.historyGapCount='50';right.dataset.historyGapCount='50';body.className='message-card';body.textContent='VISIBLE_SEPARATOR';t.replaceChildren(left,body,right);});
  await page.waitForTimeout(50);row.notices=await page.evaluate(measure);row.requests=requests;
  const expected=ref?({page:1,live:100,cross:5,separated:2}[name]):({page:1,live:1,cross:1,separated:2}[name]);row.expected=expected;
  assert.strictEqual(row.notices.length,expected,`${name}: adjacent history gap notices MUST coalesce without crossing visible content`);
  if(!ref&&mode==='cross')assert.strictEqual(row.notices[0].segments,100,'cross-page repeated stable gaps remain 100 distinct segments');
  if(!ref&&mode==='live')assert.strictEqual(row.notices[0].segments,100,'live merge retains all 100 gap segments');
  if(mode==='separated')assert.strictEqual(await page.getByText('VISIBLE_SEPARATOR').count(),1,'visible separator remains');
  row.pass=true;console.log('PASS',name,'notices',row.notices.length,'requests',requests);
 }catch(e){row.pass=false;row.error=e.stack;console.log('FAIL',name,e.message);}finally{rows.push(row);await context.close();}
 }
 }finally{if(out)fs.writeFileSync(path.join(out,'RESULT.json'),JSON.stringify({engine:engine.name(),version:browser.version(),rows},null,2)+'\n');await browser.close();await new Promise(ok=>server.close(ok));}
 const failed=rows.filter(r=>!r.pass).length;console.log('history gap',rows.length-failed,'/',rows.length);process.exitCode=failed?1:0;
})().catch(e=>{console.error(e);server.close();process.exitCode=1;});

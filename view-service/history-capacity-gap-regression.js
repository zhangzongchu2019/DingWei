// HCG-001..003: production renderer, synthetic HTTP pages, no business POST/model.
const assert=require('node:assert/strict'),fs=require('node:fs'),http=require('node:http'),path=require('node:path');
const {execFileSync}=require('node:child_process');
const {chromium,webkit}=require('playwright');
const root=path.join(__dirname,'..'),args=process.argv.slice(2);
const value=name=>args.find(x=>x.startsWith(name+'='))?.slice(name.length+1);
const ref=value('--source-ref'),cut=value('--mutate')||'',only=value('--case');
let html=ref?execFileSync('git',['show',ref+':view-service/renderer-canary-sse.html'],{cwd:root,encoding:'utf8'}):fs.readFileSync(path.join(__dirname,'renderer-canary-sse.html'),'utf8');
function replace(old,next){assert.equal(html.split(old).length-1,1,'mutation anchor must be unique');html=html.replace(old,next);}
if(cut==='classification')replace("if (reason === 'agent_capacity') return '更早的历史因容量上限已清理';","if (reason === 'agent_capacity') return '这段历史未保存';");
if(cut==='dedup')replace('const previous = key ? historyGapSeen.get(key) : null;','const previous = null;');
if(cut==='kind-barrier')replace("const sameKind = previous && reason === (previous.dataset.historyGapReason || 'live_unstored');","const sameKind = !!previous;");
if(cut==='range-barrier')replace('return [af, al, bf, bl].every(Number.isSafeInteger) && af <= bl + 1 && bf <= al + 1;','return true;');
if(cut==='known-boundary')replace('if (lo < points.length && points[lo] < Math.max(al, bl)) return false;', '/* mutation: ignore known failure points */');
if(cut==='manual-gesture'){
 replace('if (historyObserver && !historyNearTop && timeline.firstElementChild && !gesture) return;','if (historyObserver && !historyNearTop && timeline.firstElementChild) return;');
 replace('if (!gesture) return;','if (!gesture || timeline.scrollHeight > timeline.clientHeight + 1) return;');
}
if(cut==='bounded')replace("historyGapSeen.get(oldest)?._historyGapKeys?.delete(oldest);", "/* mutation: reverse key remains */");
assert(['','classification','dedup','kind-barrier','range-barrier','bounded','manual-gesture','known-boundary'].includes(cut),'unknown mutation');
const engine=args.includes('--webkit')?webkit:chromium;
const gap=(id,reason,after,before)=>({gap_id:id,reason,after_seq:after,before_seq:before,lost_events:1,started_at:new Date(1700000000000+after).toISOString()});
let mode='classification',postCount=0,historyRequests=0;
const mixed=[gap('cap-a','agent_capacity',0,2),gap('cap-b','agent_capacity',1,3),gap('write-error','persist_error',2,4),gap('cap-c','agent_capacity',3,5),gap('oversize','oversize',4,6)];
const knownBoundary=[gap('cap-a','agent_capacity',0,2),gap('cap-b','agent_capacity',1,3),gap('cap-c','agent_capacity',2,4),gap('write-error','persist_error',2,undefined),gap('oversize','oversize',4,undefined)].map(x=>({...x,started_at:'2026-11-30T11:00:00.000Z'}));
const server=http.createServer((req,res)=>{
 const u=new URL(req.url,'http://fixture');if(req.method!=='GET')postCount++;
 const json=data=>{res.writeHead(200,{'Content-Type':'application/json'});res.end(JSON.stringify(data));};
 if(u.pathname==='/parent'){res.writeHead(200,{'Content-Type':'text/html'});return res.end(Array.from({length:6},(_,i)=>`<iframe name=n${i} src=/view/n${i}></iframe>`).join(''));}
 if(/^\/view\/n\d$/.test(u.pathname)){res.writeHead(200,{'Content-Type':'text/html; charset=utf-8'});return res.end(html);}
 if(u.pathname.endsWith('/status'))return json({session:u.pathname.split('/')[2],state:'running',readonly:true,can_write:false,auth_mode:'legacy',owner:'fixture'});
 if(u.pathname.endsWith('/history')){
  const session=u.pathname.split('/')[2];
  if(mode==='paging-failures'&&session==='n0'){
   const n=++historyRequests,seq=1001-n*100;
   return json({generation:'fixture-n0',high_water:1000,before_seq:seq-1,has_older:n<6,gap_before:false,
    events:[{cursor:{generation:'fixture-n0',seq},event_id:'failure-page-'+n,received_at:'2026-11-30T10:00:00Z',event:n>=6?{kind:'assistant_text',text:'HCG_OLDER_AFTER_FAILURES',turn_id:'older-real'}:{kind:'state_change',data:{change:'resource_tick'}}}],
    gaps:Array.from({length:100},(_,i)=>gap('actual-failure-'+i,'persist_error',i+1,undefined))});
  }

  let gaps=session==='n0'?(mode==='nonadjacent'?[gap('near','agent_capacity',0,2),gap('far','agent_capacity',10,12)]:mode==='known-boundary'?knownBoundary:mixed):[];
  if(mode==='grow')gaps=[gap('cap-a','agent_capacity',0,u.searchParams.has('before')?3:2)];
  const seq=u.searchParams.has('before')?10:20;
  return json({generation:'fixture-'+session,high_water:20,events:[{cursor:{generation:'fixture-'+session,seq},event_id:session+'-e-'+seq,received_at:'2026-11-30T10:00:00Z',event:{kind:'assistant_text',text:'VISIBLE_'+session+'_'+seq,turn_id:session+'-turn-'+seq}}],gaps,gap_before:false,has_older:false,before_seq:seq});
 }
 if(u.pathname.endsWith('/events')){res.writeHead(200,{'Content-Type':'text/event-stream','Cache-Control':'no-cache'});res.write(': open\n\n');setTimeout(()=>res.end(),40);return;}
 if(u.pathname.endsWith('/tasks')||u.pathname.endsWith('/page'))return json({});
 res.writeHead(404);res.end();
});
const notices=frame=>frame.evaluate(()=>[...document.querySelectorAll('#timeline .history-gap-notice')].map(n=>({text:n.textContent,reason:n.dataset.historyGapReason,count:Number(n.dataset.historyGapCount)||1,first:n.dataset.historyGapFirst,last:n.dataset.historyGapLast})));
(async()=>{
 await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));const origin=`http://127.0.0.1:${server.address().port}`;
 const opts={headless:true};if(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE)opts.executablePath=process.env.PW_WEBKIT_EXECUTABLE;
 const browser=await engine.launch(opts);let passed=0;
 try{
  for(const name of ['classification','dedup','kind-barrier','nonadjacent','grow','bounded','paging-failures','known-boundary','neighbors']){
   if(only&&only!==name)continue;mode=name==='kind-barrier'?'classification':name;historyRequests=0;const context=await browser.newContext();const page=await context.newPage();
   try{
    await page.goto(origin+(name==='neighbors'?'/parent':'/view/n0'));
    const frame=name==='neighbors'?page.frame({name:'n0'}):page;
    if(name==='neighbors'){assert(frame,'target iframe exists');}
    await frame.waitForFunction(()=>typeof historyLoading!=='undefined'&&!historyLoading&&document.querySelector('#timeline .history-gap-notice'));
    await frame.waitForTimeout(80);
    if(name==='classification'||name==='kind-barrier'||name==='known-boundary'){
     const rows=await notices(frame);assert.equal(rows.filter(r=>r.text==='更早的历史因容量上限已清理').length,2,'HCG_CAPACITY_CLASSIFICATION_AND_FAILURE_BARRIER');
     assert.equal(rows.filter(r=>r.text==='这段历史未保存（写入失败）').length,1,'HCG_PERSIST_ERROR_SEPARATE');
     assert.equal(rows.filter(r=>r.text==='这段历史未保存（事件过大）').length,1,'HCG_OVERSIZE_SEPARATE');
    }
    if(name==='kind-barrier'){
     await frame.evaluate(()=>{
      const stored=historyGapNotice({gap_id:'separate-write',reason:'persist_error',after_seq:30,started_at:'2026-11-30T11:00:00Z'},historyGeneration);
      timeline.append(stored);
      handleIncomingEvent({kind:'state_change',data:{change:'resource_tick'},_history_gap:{reason:'persist_error',lost_events:1}});
      mergeAdjacentHistoryGaps();
     });
     const rows=await notices(frame);
     assert.equal(rows.filter(n=>n.reason==='live_unstored').length,1,'HCG_LIVE_AND_STORED_FAILURE_TYPES_SEPARATE');
     assert.equal(rows.filter(n=>n.reason==='persist_error').length,2,'HCG_STORED_FAILURES_NOT_SWALLOWED');
    }
    if(name==='dedup'){
     for(const b of [15,12])await frame.evaluate(b=>loadSessionHistory(b),b);
     const rows=await notices(frame);assert.equal(rows.length,4,'HCG_SAME_OLD_GAP_NOT_REPEATED');assert.equal(rows.reduce((n,r)=>n+r.count,0),5,'HCG_DISTINCT_GAP_COUNT_NOT_PAGE_COUNT');
     const body=await frame.locator('#timeline').innerText();assert.equal(body.split('VISIBLE_n0_10').length-1,1,'HCG_BODY_NOT_REPLAYED');
    }
    if(name==='nonadjacent')assert.equal((await notices(frame)).length,2,'HCG_RETAINED_RANGE_NOT_MERGED');
    if(name==='grow'){
     // First page includes the existing cap-a ID; the next page expands it.
     await frame.evaluate(()=>loadSessionHistory(15));const rows=await notices(frame);
     assert.equal(rows.filter(r=>r.reason==='agent_capacity').length,1,'HCG_RANGE_UPDATE_NO_NEW_CARD');assert(rows.some(r=>r.reason==='agent_capacity'&&r.first==='1'&&r.last==='2'),'HCG_RANGE_UPDATE_PRESENT');
    }
    if(name==='paging-failures'){
     await frame.waitForFunction(()=>!historyLoading&&historyBefore===500);
     await frame.waitForFunction(()=>document.fonts.status==='loaded'&&pendingRenders.size===0);
     await frame.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));
     const geometry=await frame.evaluate(()=>{
      finishTimelineReplay(false);
      if(followScrollFrame!==null){cancelAnimationFrame(followScrollFrame);followScrollFrame=null;}
      // Fault fixture: a formerly short page grew before cached flags caught up.
      timelineAtBottom=true;historyNearTop=false;timeline.style.scrollBehavior='auto';timeline.scrollTop=0;
      return {cards:timeline.querySelectorAll('.history-gap-notice').length,scrollable:timeline.scrollHeight>timeline.clientHeight+1};
     });
     assert.deepEqual(geometry,{cards:100,scrollable:true},'HCG_REAL_FAILURE_LAYOUT_PRECONDITION');
     await frame.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));
     await frame.waitForFunction(()=>timeline.scrollTop===0&&followScrollFrame===null&&!historyLoading);
     await frame.evaluate(()=>{timelineAtBottom=true;historyNearTop=false;timeline.dispatchEvent(new WheelEvent('wheel',{deltaY:-300,bubbles:true}));});
     const loaded=await frame.getByText('HCG_OLDER_AFTER_FAILURES').waitFor({timeout:4000}).then(()=>true,()=>false);
     assert(loaded,'HCG_REAL_FAILURE_CARDS_DO_NOT_BLOCK_MANUAL_PAGING');
     assert.equal(historyRequests,6,'HCG_MANUAL_GESTURE_ONE_MORE_PAGE');
     assert.equal((await notices(frame)).filter(n=>n.reason==='persist_error').length,100,'HCG_DISTINCT_FAILURES_NOT_SWALLOWED');
    }
    if(name==='bounded'){
     const result=await frame.evaluate(()=>{
      document.getElementById('timeline').replaceChildren();historyGapSeen.clear();
      for(let i=0;i<20010;i++){
       const n=historyGapNotice({gap_id:'bounded-'+i,reason:'agent_capacity',after_seq:i,before_seq:i+2},'bounded-generation');
       if(n)timeline.append(n);mergeAdjacentHistoryGaps();
      }
      const n=timeline.querySelector('.history-gap-notice');
      return {map:historyGapSeen.size,reverse:n?._historyGapKeys?.size,cards:timeline.querySelectorAll('.history-gap-notice').length};
     });
     assert.deepEqual(result,{map:20000,reverse:20000,cards:1},'HCG_MERGED_ID_MEMORY_BOUNDED');
    }
    if(name==='neighbors'){
     const siblings=[];for(let i=1;i<=5;i++){
      const f=page.frame({name:'n'+i});assert(f);await f.waitForFunction(()=>typeof historyLoading!=='undefined'&&!historyLoading&&document.getElementById('timeline').textContent.includes('VISIBLE_'));
      await f.evaluate(i=>{const input=document.querySelector('textarea');if(input)input.value='KEEP_DRAFT_'+i;window.hcgNeighborMarker='KEEP_'+i;},i);
      siblings.push({frame:f,url:f.url(),body:await f.locator('#timeline').innerText()});
     }
     await frame.evaluate(()=>loadSessionHistory(15));
     for(let i=0;i<siblings.length;i++){
      const s=siblings[i];assert.equal(s.frame.url(),s.url,'HCG_NEIGHBOR_NAVIGATION');assert.equal(await s.frame.locator('#timeline').innerText(),s.body,'HCG_NEIGHBOR_BODY');
      const state=await s.frame.evaluate(()=>({marker:window.hcgNeighborMarker,draft:document.querySelector('textarea')?.value}));assert.equal(state.marker,'KEEP_'+(i+1),'HCG_NEIGHBOR_INSTANCE');if(state.draft!==undefined)assert.equal(state.draft,'KEEP_DRAFT_'+(i+1),'HCG_NEIGHBOR_DRAFT');
     }
    }
    assert.equal(postCount,0,'HCG_NO_BUSINESS_POST');passed++;console.log('PASS HCG '+name);
   }finally{await context.close();}
  }
  console.log('TOTAL '+passed+' '+engine.name()+' history capacity checks');
 }finally{await browser.close();await new Promise(resolve=>server.close(resolve));}
})().catch(e=>{console.error(e.stack);server.close();process.exitCode=1;});

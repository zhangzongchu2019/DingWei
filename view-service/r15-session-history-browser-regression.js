// R15 end-to-end upward paging: real HTTP, EventSource, and Chromium UI.
const assert = require('assert');
const fs = require('fs');
const http = require('http');
const path = require('path');
const { chromium, webkit } = require('playwright');
const ENGINE=process.argv.includes('--webkit')?webkit:chromium;
const AUTOMATIC_SENTINEL_ONLY=process.argv.includes('--automatic-sentinel-only');

const html = fs.readFileSync(path.join(__dirname, 'renderer-canary-sse.html'));
const rendererOverride = process.env.RENDERER_OVERRIDE;
const pageHTML = rendererOverride ? fs.readFileSync(rendererOverride) : html;
const seenCursors = [];
const eventStreams = new Set();
let forcedHistoryFailure = 0;
let forcedHistoryGap = false;
let shortHistory = "";
let failNextOlder = false;
let olderRequestCount = 0;
let holdOlder = false;
const heldOlder = [];
const eventRow = (seq) => {
  const paired = seq === 50 || seq === 51;
  const event = {
    kind: seq === 50 ? 'input_posted' : 'user_input',
    text: paired ? `R15_HISTORY_SEQ_${String(seq).padStart(3, '0')}_${seq === 50 ? 'PRIMARY' : 'ECHO'}` : `R15_HISTORY_SEQ_${String(seq).padStart(3, '0')}`,
    delivery_id: paired ? 'r15-paired-50' : `r15-${seq}`,
    message_id: paired ? `r15-paired-message-${seq}` : undefined,
    turn_id: `r15-${seq}`, stage: 'cli_injected', ts: 1700000000000 + seq,
  };
  return {
    cursor: { generation: 'generation-r15', seq },
    event_id: `r15-history-${seq}`,
    received_at: new Date(1700000000000 + seq).toISOString(),
    event: JSON.stringify(event),
  };
};

const server = http.createServer((req, res) => {
  const url = new URL(req.url, 'http://127.0.0.1');
  if (url.pathname === '/view/r15') {
    shortHistory=url.searchParams.get('short')||'';
    forcedHistoryFailure = Number(url.searchParams.get('failure')) || 0;
    forcedHistoryGap = url.searchParams.get('gap') === '1';
    res.writeHead(200, { 'content-type': 'text/html; charset=utf-8' }); res.end(pageHTML); return;
  }
  if (url.pathname === '/view/r15/status') {
    res.writeHead(200, { 'content-type': 'application/json' });
    res.end(JSON.stringify({ session: 'r15', state: 'running', readonly: true, can_write: false, auth_mode: 'legacy', owner: 'owner', model: 'm', cost_total: 0, cost_last: 0, turns: 1 })); return;
  }
  if (url.pathname === '/view/r15/tasks' || url.pathname === '/view/r15/page') {
    res.writeHead(200, { 'content-type': 'application/json' }); res.end('{}'); return;
  }
  if (url.pathname === '/view/r15/test-fail-next') {failNextOlder=true;res.writeHead(200);res.end('ok');return;}
  if (url.pathname === '/view/r15/test-allow-retry') {failNextOlder=false;res.writeHead(200);res.end('ok');return;}
  if (url.pathname === '/view/r15/test-hold-older') {holdOlder=true;res.writeHead(200);res.end('ok');return;}
  if (url.pathname === '/view/r15/test-release-older') {holdOlder=false;for(const send of heldOlder.splice(0))send();res.writeHead(200);res.end('ok');return;}
  if (url.pathname === '/view/r15/history') {
    if(url.searchParams.has('before')){olderRequestCount++;if(failNextOlder){res.writeHead(500);res.end('{}');return;}}
    const failure = forcedHistoryFailure;
    if (failure) { res.writeHead(failure, { 'content-type': 'application/json' }); res.end(JSON.stringify({ code: `mock_${failure}` })); return; }
    const before = url.searchParams.get('before');
    seenCursors.push(before || 'latest');
    let events = before === '101'
      ? Array.from({ length: 100 }, (_, i) => eventRow(1 + i))
      : Array.from({ length: 100 }, (_, i) => eventRow(101 + i));
    // Exhaust the bounded five-page initial fill before testing manual short-page gestures.
    // The sixth page remains the original 1..100 exclusive-cursor page.
    if(shortHistory&&before!=='101'){
      const seq=before?Number(before)-100:501;
      events=(shortHistory==='empty'||seq>101)?Array.from({length:100},(_,i)=>({...eventRow(seq+i),event:JSON.stringify({kind:'state_change',data:{change:'synthetic_epoch_seed'}})})):[eventRow(seq)];
    }
    const page = {
      generation: 'generation-r15', high_water: shortHistory?600:200, events,
      gaps: forcedHistoryGap ? [{ after_seq: 100, started_at: new Date(1700000000000).toISOString(), reason: 'feature_disabled', lost_events: 1 }] : [],
      has_older: before !== '101', before_seq: before === '101' ? null : (shortHistory?(before?Number(before)-100:501):101), gap_before: forcedHistoryGap,
    };
    const send=()=>{res.writeHead(200, { 'content-type': 'application/json', 'cache-control': 'no-store' });res.end(JSON.stringify(page));};
    if(before&&holdOlder){res.writeHead(200,{'content-type':'application/json','cache-control':'no-store'});res.flushHeaders();heldOlder.push(()=>res.end(JSON.stringify(page)));}else send();return;
  }
  if (url.pathname === '/view/r15/events') {
    res.writeHead(200, { 'content-type': 'text/event-stream', 'cache-control': 'no-cache', connection: 'keep-alive' });
    eventStreams.add(res);
    const live = { kind: 'assistant_text', text: 'R15_LIVE_SEQ_201', delivery_id: 'r15-live', turn_id: 'r15-live' };
    if(shortHistory){res.write(': open\n\n');req.on('close',()=>{eventStreams.delete(res);try{res.end();}catch(_){}});return;}
    if (forcedHistoryFailure !== 503) live._history = { generation: 'generation-r15', seq: 201, event_id: 'r15-live-201' };
    res.write(`data: ${JSON.stringify(live)}\n\n`);
    req.on('close', () => { eventStreams.delete(res); try { res.end(); } catch (_) {} }); return;
  }
  if (url.pathname === '/view/r15/test-live' && req.method === 'POST') {
    const live = { kind: 'assistant_text', text: 'R15_LIVE_AFTER_PAGE', delivery_id: 'r15-live-after', turn_id: 'r15-live-after' };
    for (const stream of eventStreams) stream.write(`data: ${JSON.stringify(live)}\n\n`);
    res.writeHead(200, { 'content-type': 'application/json' }); res.end('{"ok":true}'); return;
  }
  if (req.method === 'POST') { req.resume(); res.writeHead(200, { 'content-type': 'application/json' }); res.end('{"ok":true}'); return; }
  res.writeHead(404); res.end('not found');
});

async function main() {
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  const address = server.address();
  const browserOptions = process.env.PW_CHANNEL ? { channel: process.env.PW_CHANNEL } : {};
  const browser = await ENGINE.launch(ENGINE===chromium?browserOptions:{executablePath:process.argv.find(arg=>arg.startsWith('--webkit-executable='))?.slice(20)});
  console.log('ENGINE='+browser.browserType().name()+' VERSION='+browser.version());
  assert.strictEqual(browser.browserType().name(),ENGINE.name(),'history regression must use the requested engine');
  try {
    const page = await browser.newPage({ viewport: { width: 1280, height: 800 } });
    // 时序窗定因见 docs/reviews/browser-flake-windows/REPORT.md:原前置只等渲染缓冲
    // 清空,回放收尾 finishTimelineReplay(true) 的补拍(fonts 微任务/双 rAF/250ms)
    // 会抢先把位置滚回底部,+10 微滚轮随即在底部钳位,timelineAtBottom 永不置假。
    // 回放窗旋钮是渲染器明示的测试钩子(REPLAY_QUIET_MS/REPLAY_HARD_LIMIT_MS),
    // 60000ms 远大于本格时长 ⇒ 自然收尾不会与释放手势竞态,手势确定性地走
    // 「重放窗内用户上翻」逃生口(finishTimelineReplay(false),不武装补拍)。
    await page.addInitScript(() => { window.REPLAY_QUIET_MS = 60000; window.REPLAY_HARD_LIMIT_MS = 60000; });
    await page.goto(`http://127.0.0.1:${address.port}/view/r15`, { waitUntil: 'domcontentloaded' });
    await page.getByText('R15_HISTORY_SEQ_101').waitFor({ timeout: 7000 });
    await page.getByText('R15_HISTORY_SEQ_200').waitFor({ timeout: 7000 });
    await page.getByText('R15_LIVE_SEQ_201').waitFor({ timeout: 7000 });
    const timeline = page.locator('#timeline');
    await page.waitForFunction(() => pendingRenders.size === 0 && c1MergeBuf.size === 0 && followScrollFrame === null && document.fonts.status === 'loaded', null, { timeout: 7000 });
    assert.strictEqual(await page.evaluate(() => replayInProgress), true, 'replay window knob must keep replay open until the release gesture');
    await timeline.evaluate(n=>{n.style.scrollBehavior='auto';});
    if (AUTOMATIC_SENTINEL_ONLY) {
      // Isolate automatic IO admission from the explicit wheel escape path.
      // The normal complete run below retains the real wheel/anchor checks.
      await page.evaluate(()=>{
        finishTimelineReplay(false);timelineAtBottom=false;
        if(followScrollFrame!==null){cancelAnimationFrame(followScrollFrame);followScrollFrame=null;}
        timeline.scrollTop=timeline.scrollHeight;
      });
      await page.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));
      const geometry=await timeline.evaluate(n=>({height:n.scrollHeight,client:n.clientHeight,top:n.scrollTop}));
      assert(geometry.height>geometry.client+180&&geometry.top>160,'automatic sentinel fixture must start away from the top');
      await page.waitForFunction(()=>!historyNearTop&&!historyLoading);
      await page.evaluate(()=>fetch('/view/r15/test-hold-older'));
      await timeline.evaluate(n=>{timelineAtBottom=false;n.scrollTop=0;});
      const requested=await page.waitForFunction(()=>historyLoading,null,{timeout:3000}).then(()=>true,()=>false);
      assert.ok(requested,'automatic top sentinel must request older history');
      assert.strictEqual(heldOlder.length,1,'automatic top sentinel must not reenter');
      await page.evaluate(()=>fetch('/view/r15/test-release-older'));
      await page.getByText('R15_HISTORY_SEQ_001').waitFor({timeout:7000});
      assert.deepStrictEqual(seenCursors,['latest','101'],'automatic sentinel uses one exclusive cursor');
      console.log('PASS automatic_top_sentinel no_explicit_gesture=true');
      return;
    }
    const box = await timeline.boundingBox();
    await page.mouse.move(box.x+box.width-2,box.y+box.height/2);
    // Real wheel events trigger IO and a request. Hold that response until WebKit's
    // smooth wheel sequence has reached the top, so only insertion (not user motion)
    // contributes to the unchanged strict 2px anchor assertion.
    assert.strictEqual(await page.getByRole('button',{name:'向上翻页'}).evaluate(n=>getComputedStyle(n).clipPath),'inset(50%)','paging must not require a visible button');
    await page.evaluate(()=>fetch('/view/r15/test-hold-older'));
    const distance=await timeline.evaluate(n=>n.scrollHeight);
    await page.mouse.wheel(0,-distance);
    const autoRequested=await page.waitForFunction(()=>historyLoading&&timeline.scrollTop===0&&timelineAtBottom===false,null,{timeout:3000}).then(()=>true,()=>false);
    assert.ok(autoRequested,'automatic top sentinel must request older history');
    assert.strictEqual(heldOlder.length,1,'paging must not reenter while the older request is outstanding');
    const originalFirst = await timeline.evaluate((n) => n.firstElementChild.innerText.match(/R15_HISTORY_SEQ_\d+/)?.[0]);
    const anchor = await timeline.evaluateHandle((n) => [...n.children].find(node => node.getBoundingClientRect().bottom > n.getBoundingClientRect().top));
    const beforeTop = await anchor.evaluate((n) => n.getBoundingClientRect().top);
    const beforeScroll = await timeline.evaluate((n) => ({ top: n.scrollTop, height: n.scrollHeight, client: n.clientHeight, overflowAnchor: getComputedStyle(n).overflowAnchor }));
    await page.evaluate(()=>fetch('/view/r15/test-release-older'));
    const requested=await page.waitForFunction(()=>document.getElementById('timeline').textContent.includes('R15_HISTORY_SEQ_001'),null,{timeout:7000}).then(()=>true,()=>false);
    assert.ok(requested,'automatic top sentinel must request older history');
    try {
      await page.getByText('R15_HISTORY_SEQ_001').waitFor({ timeout: 7000 });
      await page.getByText('R15_HISTORY_SEQ_100').waitFor({ timeout: 7000 });
    } catch (error) {
      console.error(`debug cursors=${JSON.stringify(seenCursors)} button=${await page.locator('#historyOlder').textContent()} timeline=${(await timeline.innerText()).slice(0, 600)}`);
      throw error;
    }
    const afterTop = await anchor.evaluate((n) => n.getBoundingClientRect().top);
    const afterScroll = await timeline.evaluate((n) => ({ top: n.scrollTop, height: n.scrollHeight, client: n.clientHeight, overflowAnchor: getComputedStyle(n).overflowAnchor }));
    assert.deepStrictEqual(seenCursors, ['latest', '101'], `history requests=${JSON.stringify(seenCursors)}`);
    const anchorState = await anchor.evaluate((n) => ({ connected: n.isConnected, text: n.innerText.slice(0, 100), top: n.getBoundingClientRect().top }));
    const firstState = await timeline.locator(':scope > *').first().evaluate((n) => ({ text: n.innerText.slice(0, 100), top: n.getBoundingClientRect().top }));
    const order = await timeline.evaluate((n, originalText) => {
      const children = [...n.children];
      const text = (node) => node.innerText || '';
      const first = children[0];
      const seq100 = children.find(node => text(node).includes('R15_HISTORY_SEQ_100'));
      const original = children.find(node => text(node).includes(originalText));
      return { first: text(first).slice(0, 120), seq100NextIsOriginal: !!seq100 && seq100.nextElementSibling === original,
        original: original ? text(original).slice(0, 120) : null, originalText };
    }, originalFirst);
    assert.ok(order.first.includes('R15_HISTORY_SEQ_001') && order.seq100NextIsOriginal,
      `timeline order invalid: ${JSON.stringify(order)} before=${JSON.stringify(beforeScroll)} after=${JSON.stringify(afterScroll)}`);
    assert.strictEqual(await timeline.locator('.turn-user').filter({ hasText: 'R15_HISTORY_SEQ_051_ECHO' }).count(), 1,
      'history input_posted/user_input echo with one delivery must render once in its turn input segment');
    assert.ok(Math.abs(afterTop - beforeTop) <= 2, `scroll anchor shifted ${afterTop - beforeTop}px before=${JSON.stringify(beforeScroll)} after=${JSON.stringify(afterScroll)} anchor=${JSON.stringify(anchorState)} first=${JSON.stringify(firstState)}`);
    await page.evaluate(() => fetch('/view/r15/test-live', { method: 'POST' }));
    await page.getByText('R15_LIVE_AFTER_PAGE').waitFor({ timeout: 7000 });
    const afterLiveTop = await anchor.evaluate((n) => n.getBoundingClientRect().top);
    const afterLiveFirst = await timeline.locator(':scope > *').first().innerText();
    const postLiveAnchorDelta = afterLiveTop - beforeTop;
    assert.ok(afterLiveFirst.includes('R15_HISTORY_SEQ_001'), `post-live history prefix was evicted: first=${afterLiveFirst.slice(0, 120)}`);
    assert.ok(Math.abs(postLiveAnchorDelta) <= 2, `post-live scroll anchor shifted ${postLiveAnchorDelta}px before=${JSON.stringify(beforeScroll)} after=${JSON.stringify(await timeline.evaluate((n) => ({ top: n.scrollTop, height: n.scrollHeight, client: n.clientHeight })))}`);
    await timeline.evaluate((n) => { n.scrollTop = n.scrollHeight; });
    await page.waitForFunction(() => timelineAtBottom && !historyWindowExpanded, null, { timeout: 3000 });
    assert.ok(await timeline.locator(':scope > *').count() <= 200, 'timeline cap did not resume after returning to live edge');
    assert.strictEqual(await page.getByRole('button', { name: '没有更早的记录' }).isDisabled(), true);
    for(const noObserver of [false,true]){
      const accessible=await browser.newPage({viewport:{width:393,height:852}});
      if(noObserver)await accessible.addInitScript(()=>{window.IntersectionObserver=undefined;});
      await accessible.goto(`http://127.0.0.1:${address.port}/view/r15`);
      await accessible.getByText('R15_HISTORY_SEQ_200').waitFor();
      const entry=accessible.getByRole('button',{name:'向上翻页'});
      assert.strictEqual(await entry.getAttribute('type'),'button','history entry must be a native accessible button');
      if(noObserver)assert.strictEqual(await entry.evaluate(n=>getComputedStyle(n).clipPath),'none','no-IO fallback must be visible');
      await entry.focus();await accessible.keyboard.press('Enter');
      await accessible.getByText('R15_HISTORY_SEQ_001').waitFor();
      await accessible.close();
    }
    const retry=await browser.newPage({viewport:{width:393,height:852}});
    await retry.addInitScript(()=>{window.REPLAY_QUIET_MS=60000;window.REPLAY_HARD_LIMIT_MS=60000;});
    await retry.goto(`http://127.0.0.1:${address.port}/view/r15`);
    await retry.getByText('R15_HISTORY_SEQ_200').waitFor();
    await retry.waitForFunction(()=>pendingRenders.size===0&&c1MergeBuf.size===0&&followScrollFrame===null&&document.fonts.status==='loaded');
    // Exercise the touch scroll event path separately from the genuine wheel path above.
    const rt=retry.locator('#timeline');await rt.evaluate(n=>{n.scrollTop=300;});
    const rb=await rt.boundingBox();await retry.mouse.move(rb.x+rb.width-2,rb.y+rb.height/2);
    const requestsBeforeFailure=olderRequestCount;
    await retry.evaluate(()=>fetch('/view/r15/test-fail-next'));
    await rt.evaluate(n=>{n.dispatchEvent(new Event('touchstart',{bubbles:true}));n.scrollTop=0;});
    const failureVisible=await retry.locator('#historyFeedback').waitFor({state:'visible',timeout:3000}).then(()=>true,()=>false);
    assert.ok(failureVisible,'history failure must remain visible until another gesture');
    await retry.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve))));
    assert.strictEqual(olderRequestCount,requestsBeforeFailure+1,'history failure must not retry without another gesture');
    assert.ok((await retry.locator('#historyFeedback').textContent()).includes('再向上滑动'),'history failure must explain scroll retry');
    const requestsBeforeRetry=olderRequestCount;
    await retry.evaluate(()=>fetch('/view/r15/test-allow-retry'));
    await rt.evaluate(n=>{for(const [type,field,y] of [['touchstart','touches',10],['touchmove','touches',60],['touchend','changedTouches',60]]){const e=new Event(type,{bubbles:true});Object.defineProperty(e,field,{value:[{clientY:y}]});n.dispatchEvent(e);}});await retry.getByText('R15_HISTORY_SEQ_001').waitFor();
    assert.strictEqual(olderRequestCount,requestsBeforeRetry+1,'one retry gesture must produce one request, not reenter');
    assert.strictEqual(await retry.locator('#historyFeedback').isHidden(),true,'successful retry clears failure hint');
    await retry.close();
    // Non-scrollable folded pages and control-only pages still accept an upward gesture.
    for(const mode of ['wheel','touch','empty']){
      const short=await browser.newPage({viewport:{width:393,height:852}});
      const startRequests=seenCursors.length;
      await short.goto(`http://127.0.0.1:${address.port}/view/r15?short=${mode}`);
      await short.waitForFunction(()=>!historyBootstrapPending&&!historyLoading&&historyHasOlder&&historyBefore===101);
      if(mode!=='empty')await short.getByText('R15_HISTORY_SEQ_101').waitFor();
      const st=short.locator('#timeline');
      assert.ok(await st.evaluate(n=>n.scrollHeight<=n.clientHeight+1),'short-history fixture must fit without a scrollbar');
      if(mode==='empty')assert.strictEqual(await st.locator(':scope > *').count(),0,'control-only history has no visible sentinel card');
      const beforeTap=olderRequestCount;
      await st.evaluate(n=>{for(const [type,field] of [['touchstart','touches'],['touchend','changedTouches']]){const e=new Event(type,{bubbles:true});Object.defineProperty(e,field,{value:[{clientY:10}]});n.dispatchEvent(e);}});
      await short.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));
      assert.strictEqual(olderRequestCount,beforeTap,'tap must not request older history');
      if(mode==='touch'){
        await st.evaluate(n=>{for(const [type,field,y] of [['touchstart','touches',10],['touchmove','touches',60],['touchend','changedTouches',60]]){const e=new Event(type,{bubbles:true});Object.defineProperty(e,field,{value:[{clientY:y}]});n.dispatchEvent(e);}});
      }else{
        const box=await st.boundingBox();await short.mouse.move(box.x+box.width-2,box.y+box.height/2);await short.mouse.wheel(0,-300);
      }
      const loaded=await short.getByText('R15_HISTORY_SEQ_001').waitFor({timeout:7000}).then(()=>true,()=>false);
      assert.ok(loaded,'upward gesture on a short or empty history page must load older records');
      assert.deepStrictEqual(seenCursors.slice(startRequests),['latest','501','401','301','201','101'],'bounded initial fill plus short-page gesture must use each exclusive cursor exactly once');
      await short.close();
    }
    const gapPage = await browser.newPage({ viewport: { width: 1280, height: 800 } });
    await gapPage.goto(`http://127.0.0.1:${address.port}/view/r15?gap=1`, { waitUntil: 'domcontentloaded' });
    await gapPage.getByText('这段历史未保存').waitFor({ timeout: 7000 });
    await gapPage.getByText('R15_LIVE_SEQ_201').waitFor({ timeout: 7000 });
    await gapPage.close();
    for (const status of [503, 401, 404, 500]) {
      const failedPage = await browser.newPage({ viewport: { width: 1280, height: 800 } });
      await failedPage.goto(`http://127.0.0.1:${address.port}/view/r15?failure=${status}`, { waitUntil: 'domcontentloaded' });
      await failedPage.getByText('R15_LIVE_SEQ_201').waitFor({ timeout: 7000 });
      if (status === 503) {
        assert.strictEqual(await failedPage.locator('#historyOlder').isHidden(), true, 'disabled feature showed history button');
      } else {
        assert.strictEqual(await failedPage.locator('#historyFeedback').textContent(),'历史加载失败，请刷新页面重试','initial history failure without a cursor must explain refresh, not promise scroll retry');
      }
      await failedPage.close();
    }
    console.log(`PASS engine=${ENGINE.name()} channel=${ENGINE===webkit?'webkit':(process.env.PW_CHANNEL || 'bundled-chromium')} latest=100 older=100 live=1 live_after_page=true cursor_exclusive=true anchor_delta_px=${(afterTop - beforeTop).toFixed(2)} post_live_anchor_delta_px=${postLiveAnchorDelta.toFixed(2)} history_pair_cards=1 short_page_gestures=wheel,touch,empty tap_does_not_page=true feature_disabled_gap=true errors=503,401,404,500 live_unblocked=true`);
  } finally {
    await browser.close();
    await new Promise((resolve) => server.close(resolve));
  }
}

main().catch((error) => {
  console.error(error && error.stack || error);
  process.exitCode = 2;
  try { server.close(); } catch (_) {}
});

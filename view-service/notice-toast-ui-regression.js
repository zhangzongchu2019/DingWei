// S-NOTICE-TOAST 项1～3＋项4＋项6（业主 ㊿-补260／补261）：
// N-6 失败通知非阻塞合并气泡（15 秒/60 秒、polite、并发 3、看板留痕）
// ＋未知/未确认条目移右侧边栏「未确认投递」分节（标记已阅、消失规则文案）。
// Isolated real renderer, mocked HTTP/SSE only; no real Hub or Agent traffic.
// Dual engine: default chromium, --webkit for webkit (registered twice in
// tools/run-browser-regressions.py). Named assertions are the knife targets:
//   NT_TOAST_NON_MODAL / NT_TOAST_AUTO_DISMISS_15S / NT_TOAST_MERGE_SAME_SOURCE /
//   NT_TOAST_TOTAL_CAP_60S / NT_TOAST_MAX3_EVICT / NT_TOAST_B_DOCK_RECORD /
//   NT_SIDEBAR_UNKNOWN_MOVED / NT_SIDEBAR_MARK_READ / NT_SIDEBAR_TERMINAL_REMOVAL /
//   NT_SIDEBAR_COPY.
const assert = require('assert');
const {chromium, webkit} = require('playwright');
const {finishRegression, regressionCollector, startRendererServer} = require('./renderer-regression-selfhost');
const isWebkit = process.argv.includes('--webkit');
const CLOCK_EPOCH = '2026-12-06T04:00:00Z';

const notice = (id, sourceId, text) => ({
  schema_version: 'delivery.v2', kind: 'error', message_id: id,
  text: text || `目标 ${sourceId}：投递已作废`,
  data: {code: 'hub_failure_notice', source_id: sourceId},
  updated_at: CLOCK_EPOCH,
});
const emit = (page, ev) => page.evaluate(ev => handleIncomingEvent(ev), ev);
async function emitWaiting(page, id, text) {
  await emit(page, {schema_version: 'delivery.v2', kind: 'input_posted', message_id: 'msg-' + id, delivery_id: id, text, stage: 'helper_queued', delivery: {role: 'primary'}});
  await emit(page, {schema_version: 'delivery.v2', kind: 'delivery_update', message_id: 'msg-' + id, observed_delivery_id: id, delivery_stage: 'helper_queued', delivery_status: 'unconfirmed_retryable', reason: 'model_admission_unknown', cancellable: false, ack_protocol: 2, processing_mode: 'driver', delivery: {role: 'primary'}, occurred_at: CLOCK_EPOCH});
  await page.evaluate(() => refreshUnknownDeliveryViews());
}
async function setupPage(browser, fixture, {clock = false} = {}) {
  const page = await browser.newPage({viewport: {width: 1280, height: 900}});
  const errors = [];
  const posts = [];
  page.on('pageerror', e => errors.push(e.message));
  page.on('request', r => { if (r.method() === 'POST') posts.push(r.url()); });
  if (clock) {
    await page.clock.install({time: new Date(CLOCK_EPOCH)});
    await page.clock.pauseAt(new Date(CLOCK_EPOCH));
  }
  await page.route('**/status', r => r.fulfill({status: 200, contentType: 'application/json', body: JSON.stringify({session: 'nt-ui-fixture', state: 'idle', readonly: false, can_write: true})}));
  await page.route('**/events', r => r.fulfill({status: 200, contentType: 'text/event-stream', body: ''}));
  await page.route('**/admitted-reconciliation*', r => r.fulfill({status: 200, contentType: 'application/json', body: JSON.stringify({sampled_at: CLOCK_EPOCH, current_runtime: {connected: true, unresolved_admitted: []}, history: []})}));
  await page.goto(fixture.url + '?mock=1&unlocked=1', {waitUntil: 'domcontentloaded'});
  await page.evaluate(() => {
    clearInterval(statusTimer);
    applyStatusData({session: 'nt-ui-fixture'});
    resetConversation(); finishTimelineReplay(false);
  });
  await page.waitForTimeout(150);
  return {page, errors, posts};
}
const bubbleCount = page => page.locator('#n6FailureNoticeRegion .n6-failure-notice').count();
const dockCards = page => page.locator('#activityList > .activity-card').count();
const dismissedKeys = page => page.evaluate(() => Object.keys(localStorage).filter(k => k.startsWith('dw:n6-failure-dismissed:v1:')));
const sidebarNodes = page => page.locator('[data-dock-section="unconfirmed"] .waiting-item');

(async () => {
  const fixture = await startRendererServer();
  const options = {headless: true};
  if (isWebkit && process.env.PW_WEBKIT_EXECUTABLE) options.executablePath = process.env.PW_WEBKIT_EXECUTABLE;
  if (!isWebkit) { options.args = ['--no-sandbox']; if (process.env.PW_CHANNEL) options.channel = process.env.PW_CHANNEL; }
  const browser = await (isWebkit ? webkit : chromium).launch(options);
  const checks = regressionCollector();
  try {
    {
      const {page, errors} = await setupPage(browser, fixture);
      await page.evaluate(() => { const probe = document.createElement('input'); probe.id = 'focus-probe'; document.body.appendChild(probe); probe.focus(); });
      await emit(page, notice('nt-n1', 'src-A'));
      await checks.check('NT_TOAST_NON_MODAL', async () => {
        assert.strictEqual(await bubbleCount(page), 1);
        const shape = await page.evaluate(() => {
          const box = document.querySelector('#n6FailureNoticeRegion .n6-failure-notice');
          return {role: box?.getAttribute('role') || '', ariaModal: box?.getAttribute('aria-modal'), regionLive: document.getElementById('n6FailureNoticeRegion')?.getAttribute('aria-live') || '', activeId: document.activeElement?.id || ''};
        });
        assert.strictEqual(shape.role, 'status', '失败通知必须是非阻塞气泡 role=status（恢复 alertdialog 即红）');
        assert.strictEqual(shape.ariaModal, null, '气泡不得带 aria-modal');
        assert.strictEqual(shape.regionLive, 'polite', '容器 aria-live 必须 polite');
        assert.strictEqual(shape.activeId, 'focus-probe', '弹出不得抢焦点（恢复 close.focus 即红）');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors} = await setupPage(browser, fixture, {clock: true});
      await emit(page, notice('nt-auto', 'src-auto', '目标 alpha：投递等待已超时'));
      await checks.check('NT_TOAST_AUTO_DISMISS_15S', async () => {
        assert.strictEqual(await bubbleCount(page), 1);
        await page.clock.fastForward(14000);
        assert.strictEqual(await bubbleCount(page), 1, '15 秒未到不得提前消失');
        await page.clock.fastForward(1000);
        assert.strictEqual(await bubbleCount(page), 0, '从最后一条起 15 秒必须自动消失（去掉计时即红）');
        assert.strictEqual(await dockCards(page), 1, '气泡消失后看板卡必须仍在');
        assert.strictEqual((await dismissedKeys(page)).length, 1, '自动消失必须记已展示（dismiss 同键持久化）');
        await emit(page, notice('nt-auto', 'src-auto', '目标 alpha：投递等待已超时'));
        assert.strictEqual(await bubbleCount(page), 0, '已展示 notice 重放不得再弹');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors} = await setupPage(browser, fixture, {clock: true});
      await emit(page, notice('nt-m1', 'src-M', '目标 beta：失败一'));
      await page.clock.fastForward(10000);
      await emit(page, notice('nt-m2', 'src-M', '目标 beta：失败二'));
      await checks.check('NT_TOAST_MERGE_SAME_SOURCE', async () => {
        assert.strictEqual(await bubbleCount(page), 1, '同 source_id 两条失败必须合并为一个气泡（撤合并即红）');
        const lines = await page.locator('#n6FailureNoticeRegion .n6-failure-notice-lines p').allInnerTexts();
        assert.deepStrictEqual(lines, ['目标 beta：失败一', '目标 beta：失败二'], '合并气泡必须逐条列出');
        await page.clock.fastForward(10000);
        assert.strictEqual(await bubbleCount(page), 1, '第二条到达重置 15 秒计时（此刻距第二条仅 10 秒）');
        await page.clock.fastForward(5000);
        assert.strictEqual(await bubbleCount(page), 0, '距最后一条 15 秒后消失');
        assert.strictEqual(await dockCards(page), 2, '两条失败各留一张看板卡');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors} = await setupPage(browser, fixture, {clock: true});
      await emit(page, notice('nt-c1', 'src-C'));
      for (let index = 2; index <= 6; index++) {
        await page.clock.fastForward(10000);
        await emit(page, notice(`nt-c${index}`, 'src-C'));
      }
      await checks.check('NT_TOAST_TOTAL_CAP_60S', async () => {
        await page.clock.fastForward(9000);
        assert.strictEqual(await bubbleCount(page), 1, '总上限 60 秒未到（t0+59s）不得消失');
        await page.clock.fastForward(1000);
        assert.strictEqual(await bubbleCount(page), 0, '自第一条起 60 秒总上限必须生效（距最后一条仅 10 秒也要消失）');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors} = await setupPage(browser, fixture);
      for (let index = 1; index <= 4; index++) await emit(page, notice(`nt-e${index}`, `src-${index}`, `目标 ${index}：投递已作废`));
      await checks.check('NT_TOAST_MAX3_EVICT', async () => {
        assert.strictEqual(await bubbleCount(page), 3, '并发气泡上限 3 条');
        const texts = await page.locator('#n6FailureNoticeRegion .n6-failure-notice').allInnerTexts();
        assert.ok(!texts.join('|').includes('目标 1：'), '最旧气泡必须被挤出');
        assert.ok(texts.join('|').includes('目标 4：'), '最新气泡必须在场');
        assert.strictEqual(await dockCards(page), 4, '看板必须全量保留 4 张卡');
        await emit(page, notice('nt-e1', 'src-1', '目标 1：投递已作废'));
        assert.strictEqual(await bubbleCount(page), 3, '被挤出 notice 已记已展示，重放不得再弹');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors} = await setupPage(browser, fixture, {clock: true});
      await emit(page, notice('nt-b1', 'src-B', '目标 gamma：投递已作废（看板留痕）'));
      await page.clock.fastForward(15000);
      await checks.check('NT_TOAST_B_DOCK_RECORD', async () => {
        assert.strictEqual(await bubbleCount(page), 0);
        assert.strictEqual(await dockCards(page), 1, 'B 类失败必须进错误看板（去掉 appendDockCard 支即红）');
        const text = await page.locator('#activityList').innerText();
        assert.ok(text.includes('目标 gamma：投递已作废（看板留痕）'), '看板卡必须含失败内容，15 秒后仍可回看');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors} = await setupPage(browser, fixture);
      await emit(page, {schema_version: 'delivery.v2', kind: 'input_posted', message_id: 'msg-normal', delivery_id: 'dw-normal', text: 'body normal', stage: 'helper_queued', delivery: {role: 'primary'}});
      await emitWaiting(page, 'dw-unknown', 'body unknown');
      await checks.check('NT_SIDEBAR_UNKNOWN_MOVED', async () => {
        const unknownRow = page.locator('.waiting-item[data-delivery-id="dw-unknown"]');
        assert.strictEqual(await unknownRow.count(), 1);
        assert.strictEqual(await unknownRow.evaluate(e => e.closest('[data-dock-section="unconfirmed"]') !== null), true, '未知条目必须移渲右侧边栏未确认分节（撤移渲即红）');
        assert.strictEqual(await unknownRow.evaluate(e => e.closest('#waitingList') !== null), false, '未知条目不得再占消息流等待区');
        const normalRow = page.locator('.waiting-item[data-delivery-id="dw-normal"]');
        assert.strictEqual(await normalRow.evaluate(e => e.closest('#waitingList') !== null), true, '正常在途条必须留在消息流（裁定⑥）');
        assert.strictEqual(await page.locator('#waitingArea').isHidden(), false, '仍有正常在途条时等待区可见');
        assert.strictEqual(await page.locator('#workspaceDock').isHidden(), false, '出现未确认条目后边栏入口必须出现');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors, posts} = await setupPage(browser, fixture);
      await emitWaiting(page, 'dw-mark', 'body mark read');
      await checks.check('NT_SIDEBAR_MARK_READ', async () => {
        await page.locator('#workspaceDockToggle').click();
        const row = page.locator('.waiting-item[data-delivery-id="dw-mark"]');
        const btn = row.locator('.unknown-untrack-btn');
        assert.strictEqual(await btn.innerText(), '标记已阅', '边栏条目动作必须为标记已阅');
        const before = posts.length;
        await btn.click();
        assert.strictEqual(await row.isHidden(), true, '标记已阅必须立即隐藏');
        assert.strictEqual(posts.length, before, '标记已阅不得发送任何写请求');
        const keys = await page.evaluate(() => Object.keys(localStorage).filter(k => k.startsWith('dw-view-unknown-untracked-v1:')));
        assert.strictEqual(keys.length, 1, '标记已阅必须复用既有 untrack 持久化（30 天/500）');
        assert.deepStrictEqual(errors, []);
      });
      await page.reload({waitUntil: 'domcontentloaded'});
      await page.evaluate(() => { clearInterval(statusTimer); applyStatusData({session: 'nt-ui-fixture'}); resetConversation(); finishTimelineReplay(false); });
      await emitWaiting(page, 'dw-mark', 'body mark read');
      await checks.check('NT_SIDEBAR_MARK_READ_PERSISTED', async () => {
        assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="dw-mark"]').evaluate(e => e.hidden), true, '刷新后已阅条目仍隐藏（本地显示层）');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors} = await setupPage(browser, fixture);
      await emitWaiting(page, 'dw-term', 'body terminal removal');
      await emit(page, {schema_version: 'delivery.v2', kind: 'delivery_update', message_id: 'msg-dw-term', observed_delivery_id: 'dw-term', delivery_stage: 'turn_processed', delivery_status: 'processed', reason: '', cancellable: false, ack_protocol: 2, processing_mode: 'driver', turn_id: 'turn-dw-term', turn_outcome: 'completed'});
      await checks.check('NT_SIDEBAR_TERMINAL_REMOVAL', async () => {
        const deadline = Date.now() + 6000;
        while (Date.now() < deadline && await page.evaluate(() => waitingDeliveries.has('dw-term'))) await page.waitForTimeout(100);
        assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="dw-term"]').count(), 0, '终态到达必须从边栏摘除（既有摘除路径不变）');
        assert.ok((await page.locator('#timeline').innerText()).includes('回合已结束（完成）'), '终态卡必须出现');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors} = await setupPage(browser, fixture);
      await emitWaiting(page, 'dw-age', 'body age copy');
      await checks.check('NT_SIDEBAR_COPY', async () => {
        await page.locator('#workspaceDockToggle').click();
        const note = await page.locator('#unconfirmedSectionNote').innerText();
        for (const phrase of ['保留至您标记已阅或收到终态更新', '已超 24 小时', '30 天', '500', '不自动重发']) {
          assert.ok(note.includes(phrase), `消失规则文案必须含「${phrase}」（以代码实际为准）`);
        }
        const row = page.locator('.waiting-item[data-delivery-id="dw-age"]');
        assert.ok((await row.innerText()).includes('可能未被处理，需要时请发送方重发'), '条目含义文案必须在场');
        assert.ok((await row.innerText()).includes('dw-age'), '条目必须带投递号');
        await page.evaluate(() => { window.__viewUnknownUxNow = () => Date.parse('2026-12-07T05:00:00Z'); refreshUnknownDeliveryViews(); });
        assert.ok((await row.innerText()).includes('已超 24 小时'), '超 24 小时必须标注');
        assert.strictEqual(await row.isHidden(), false, '超 24 小时不得自动删除或隐藏（保留至已阅/终态）');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    checks.finish();
    console.log(`notice-toast-ui regression: ALL PASS (11/11) engine=${isWebkit ? 'webkit' : 'chromium'}`);
  } finally { await browser.close(); await fixture.close(); }
})().catch(finishRegression);

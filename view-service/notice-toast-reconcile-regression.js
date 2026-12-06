// S-NOTICE-TOAST item5 甲: View durable terminal reconciliation regression.
// Isolated real renderer, mocked HTTP/SSE only; no real Hub or Agent traffic.
// Dual engine: default chromium, --webkit for webkit (registered twice in
// tools/run-browser-regressions.py). Named assertions are the knife targets:
//   NOTICE_TOAST_AUTO_HEAL_EXAMPLE1_CLASS / NOTICE_TOAST_MANUAL_PANEL_HEAL /
//   NOTICE_TOAST_RECONCILE_FREQUENCY_GUARD / NOTICE_TOAST_IDS_SCOPE /
//   NOTICE_TOAST_NON_TERMINAL_KEPT / NOTICE_TOAST_LEGACY_ROW_DOWNGRADE /
//   NOTICE_TOAST_IDS_CAP_ROTATION.
const assert = require('assert');
const {chromium, webkit} = require('playwright');
const {finishRegression, regressionCollector, startRendererServer} = require('./renderer-regression-selfhost');
const isWebkit = process.argv.includes('--webkit');
const UNKNOWN_COPY = '可能已送达，但尚未确认目标是否接收';

function v2Row(id, extra = {}) {
  return Object.assign({
    delivery_id: id, source_message_id: 'msg-' + id, state: 'processed',
    turn_id: 'turn-' + id, turn_outcome: 'completed', ack_protocol: 2,
    processing_mode: 'driver', last_progress_at: '2026-12-06T03:35:39Z', missing_evidence: [],
  }, extra);
}

async function setupPage(browser, fixture, payload) {
  const page = await browser.newPage({viewport: {width: 1280, height: 900}});
  const errors = [];
  const fetches = [];
  page.on('pageerror', e => errors.push(e.message));
  await page.route('**/status', r => r.fulfill({status: 200, contentType: 'application/json', body: JSON.stringify({session: 'local-fixture', state: 'idle', readonly: false, can_write: true})}));
  await page.route('**/events', r => r.fulfill({status: 200, contentType: 'text/event-stream', body: ''}));
  await page.route('**/admitted-reconciliation*', r => {
    fetches.push(r.request().url());
    return r.fulfill({status: 200, contentType: 'application/json', body: JSON.stringify(payload)});
  });
  await page.goto(fixture.url + '?mock=1&unlocked=1', {waitUntil: 'domcontentloaded'});
  await page.evaluate(() => {
    clearInterval(statusTimer);
    applyStatusData({session: 'local-fixture'});
    resetConversation(); finishTimelineReplay(false);
  });
  // The initial refreshStatus performs a one-shot manual-panel reconciliation
  // fetch (no ids). Let it settle before any grid emits waiting entries, so
  // grids exercise the throttled auto path deterministically.
  const settleDeadline = Date.now() + 5000;
  while (!fetches.some(url => idsOf(url) === null) && Date.now() < settleDeadline) await page.waitForTimeout(50);
  await page.waitForTimeout(150);
  const autoFetches = () => fetches.filter(url => idsOf(url) !== null);
  return {page, errors, fetches, autoFetches};
}

const emit = (page, ev) => page.evaluate(ev => handleIncomingEvent(ev), ev);
async function emitWaiting(page, id, text) {
  await emit(page, {schema_version: 'delivery.v2', kind: 'input_posted', message_id: 'msg-' + id, delivery_id: id, text, stage: 'helper_queued', delivery: {role: 'primary'}});
  await emit(page, {schema_version: 'delivery.v2', kind: 'delivery_update', message_id: 'msg-' + id, observed_delivery_id: id, delivery_stage: 'helper_queued', delivery_status: 'unconfirmed_retryable', reason: 'model_admission_unknown', cancellable: false, ack_protocol: 2, processing_mode: 'driver', delivery: {role: 'primary'}});
  await page.evaluate(() => refreshUnknownDeliveryViews());
}
const waitingCount = (page, id) => page.locator(`.waiting-item[data-delivery-id="${id}"]`).count();
async function waitHealed(page, id, timeoutMs = 6000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (!(await page.evaluate(key => waitingDeliveries.has(key), id))) return;
    await page.waitForTimeout(100);
  }
}
const idsOf = url => {
  const raw = new URL(url).searchParams.get('ids');
  return raw === null ? null : raw.split(',').filter(Boolean);
};

(async () => {
  const fixture = await startRendererServer();
  const options = {headless: true};
  if (isWebkit && process.env.PW_WEBKIT_EXECUTABLE) options.executablePath = process.env.PW_WEBKIT_EXECUTABLE;
  if (!isWebkit) { options.args = ['--no-sandbox']; if (process.env.PW_CHANNEL) options.channel = process.env.PW_CHANNEL; }
  const browser = await (isWebkit ? webkit : chromium).launch(options);
  const checks = regressionCollector();
  try {
    {
      const {page, errors, autoFetches} = await setupPage(browser, fixture, {sampled_at: '2026-12-06T03:36:00Z', current_runtime: {connected: true, unresolved_admitted: []}, history: [v2Row('dw-dlv_auto')]});
      await emitWaiting(page, 'dw-dlv_auto', 'body auto heal');
      await checks.check('NOTICE_TOAST_AUTO_HEAL_EXAMPLE1_CLASS', async () => {
        assert.strictEqual(await waitingCount(page, 'dw-dlv_auto'), 1);
        await waitHealed(page, 'dw-dlv_auto');
        assert.strictEqual(await waitingCount(page, 'dw-dlv_auto'), 0, 'example-1 class: Hub-terminal processed row must finalize the waiting entry (no perpetual spinner)');
        const text = await page.locator('#timeline').innerText();
        assert.ok(text.includes('回合已结束（完成）'), 'timeline must show completed terminal card');
        assert.ok(!text.includes(UNKNOWN_COPY), 'finalized entry must not keep unknown spinning copy');
        assert.ok(autoFetches().length >= 1, 'auto reconciliation fetch must happen');
        const ids = idsOf(autoFetches()[autoFetches().length - 1]);
        assert.ok(ids && ids.includes('dw-dlv_auto'), 'fetch must carry waiting ids');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors, autoFetches} = await setupPage(browser, fixture, {sampled_at: '2026-12-06T03:36:00Z', current_runtime: {connected: true, unresolved_admitted: []}, history: [v2Row('dw-dlv_manual')]});
      await page.evaluate(() => { noticeReconcileLastFetchAt = Date.now(); });
      await emitWaiting(page, 'dw-dlv_manual', 'body manual heal');
      await checks.check('NOTICE_TOAST_MANUAL_PANEL_HEAL', async () => {
        assert.strictEqual(await waitingCount(page, 'dw-dlv_manual'), 1);
        assert.ok((await page.locator('.waiting-item[data-delivery-id="dw-dlv_manual"]').innerText()).includes(UNKNOWN_COPY));
        assert.strictEqual(autoFetches().length, 0, 'auto path must stay throttled in this grid');
        await page.evaluate(async () => { await loadAdmittedReconciliation(); });
        assert.strictEqual(await waitingCount(page, 'dw-dlv_manual'), 0, 'manual panel payload must heal waiting entry');
        assert.ok((await page.locator('#timeline').innerText()).includes('回合已结束（完成）'));
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors, autoFetches} = await setupPage(browser, fixture, {sampled_at: '2026-12-06T03:36:00Z', current_runtime: {connected: true, unresolved_admitted: [v2Row('dw-dlv_freq', {state: 'injected', turn_outcome: ''})]}, history: []});
      await emitWaiting(page, 'dw-dlv_freq', 'body frequency guard');
      await checks.check('NOTICE_TOAST_RECONCILE_FREQUENCY_GUARD', async () => {
        const deadline = Date.now() + 6000;
        while (autoFetches().length < 1 && Date.now() < deadline) await page.waitForTimeout(100);
        assert.ok(autoFetches().length >= 1, 'first auto fetch must happen');
        const baseline = autoFetches().length;
        await page.evaluate(async () => {
          for (let index = 0; index < 5; index++) await maybeReconcileWaitingDeliveries();
          handleReplayGap({data: '{"reason":"overflow"}'});
          handleReplayGap({data: '{"reason":"epoch_changed"}'});
        });
        await page.waitForTimeout(1500);
        assert.strictEqual(autoFetches().length, baseline, 'reconnect/replay_gap/tick triggers must not fetch faster than once per 60s');
        await page.evaluate(async () => { noticeReconcileLastFetchAt = Date.now() - 60001; await maybeReconcileWaitingDeliveries(); });
        assert.strictEqual(autoFetches().length, baseline + 1, 'after 60s window a new fetch must be allowed');
        assert.deepStrictEqual(errors, []);
      });
      await checks.check('NOTICE_TOAST_NON_TERMINAL_KEPT', async () => {
        assert.strictEqual(await waitingCount(page, 'dw-dlv_freq'), 1, 'non-terminal Hub state must keep waiting entry');
      });
      await page.close();
    }
    {
      const {page, errors, autoFetches} = await setupPage(browser, fixture, {sampled_at: '2026-12-06T03:36:00Z', current_runtime: {connected: true, unresolved_admitted: []}, history: [v2Row('dw-dlv_scope'), v2Row('dw-dlv_foreign')]});
      await emitWaiting(page, 'dw-dlv_scope', 'body scope');
      await checks.check('NOTICE_TOAST_IDS_SCOPE', async () => {
        await waitHealed(page, 'dw-dlv_scope');
        assert.strictEqual(await waitingCount(page, 'dw-dlv_scope'), 0, 'own waiting id must heal via reconciliation');
        const ids = idsOf(autoFetches()[autoFetches().length - 1]);
        assert.deepStrictEqual(ids, ['dw-dlv_scope'], 'fetch ids must be exactly the waiting-entry ids');
        assert.strictEqual(await page.evaluate(() => waitingDeliveries.has('dw-dlv_foreign') || c1DeliveryCards.has('dw-dlv_foreign')), false, 'foreign payload row must not create any entry or card');
        assert.ok(!(await page.locator('#timeline').innerText()).includes('dw-dlv_foreign'));
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const legacy = v2Row('dw-dlv_legacy');
      delete legacy.ack_protocol; delete legacy.processing_mode; delete legacy.turn_outcome;
      const {page, errors} = await setupPage(browser, fixture, {sampled_at: '2026-12-06T03:36:00Z', current_runtime: {connected: true, unresolved_admitted: []}, history: [legacy]});
      await emitWaiting(page, 'dw-dlv_legacy', 'body legacy row');
      await checks.check('NOTICE_TOAST_LEGACY_ROW_DOWNGRADE', async () => {
        await waitHealed(page, 'dw-dlv_legacy');
        assert.strictEqual(await waitingCount(page, 'dw-dlv_legacy'), 0, 'legacy terminal row still removes waiting entry via existing downgrade reason');
        const text = await page.locator('#timeline').innerText();
        assert.ok(!text.includes('回合已结束（完成）'), 'missing v2 evidence must not be fabricated into a completed terminal card');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    {
      const {page, errors, autoFetches} = await setupPage(browser, fixture, {sampled_at: '2026-12-06T03:36:00Z', current_runtime: {connected: true, unresolved_admitted: []}, history: []});
      // Suppress the auto tick while emitting so the first fetch sees all 150
      // entries deterministically (under load the 1s tick can fire mid-emission).
      await page.evaluate(() => { noticeReconcileLastFetchAt = Date.now(); });
      for (let index = 0; index < 150; index++) {
        const id = 'dw-dlv_cap_' + String(index).padStart(3, '0');
        await emit(page, {schema_version: 'delivery.v2', kind: 'input_posted', message_id: 'msg-' + id, delivery_id: id, text: 'cap ' + index, stage: 'helper_queued', delivery: {role: 'primary'}});
      }
      await checks.check('NOTICE_TOAST_IDS_CAP_ROTATION', async () => {
        assert.strictEqual(await page.evaluate(() => waitingDeliveries.size), 150);
        await page.evaluate(async () => { noticeReconcileLastFetchAt = Date.now() - 60001; await maybeReconcileWaitingDeliveries(); });
        assert.ok(autoFetches().length >= 1);
        const first = idsOf(autoFetches()[autoFetches().length - 1]);
        assert.strictEqual(first.length, 100, 'single fetch must cap ids at 100');
        assert.ok(first.includes('dw-dlv_cap_000') && !first.includes('dw-dlv_cap_149'));
        await page.evaluate(async () => { noticeReconcileLastFetchAt = Date.now() - 60001; await maybeReconcileWaitingDeliveries(); });
        const second = idsOf(autoFetches()[autoFetches().length - 1]);
        assert.strictEqual(second.length, 100);
        assert.ok(second.includes('dw-dlv_cap_149'), 'bounded rotation must eventually cover remaining waiting ids');
        assert.deepStrictEqual(errors, []);
      });
      await page.close();
    }
    checks.finish();
    console.log(`NOTICE_TOAST_RECONCILE_PASS engine=${isWebkit ? 'webkit' : 'chromium'} checks=${checks.total}`);
  } finally { await browser.close(); await fixture.close(); }
})().catch(finishRegression);

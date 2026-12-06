// S-NOTICE-TOAST item5 common-root-cause repro (View side). Standalone; NOT in
// tools/run-browser-regressions.py SUITES.
//
// Pins the healing gap: the Hub durable terminal state IS available to the View
// via the authorized admitted-reconciliation read (history contains the
// processed row), but the message-flow waiting entry is finalized ONLY by a
// real-time/replayed SSE delivery_update terminal event. delivery_update is
// ring-only (not in SessionHistory), so once that event is missed (B1 publish
// drop or B2 ring-rotation + reconnect overflow) the entry stays "可能已送达"
// forever; loadAdmittedReconciliation renders a diagnostic panel but does NOT
// finalize waiting entries.
//
// Pre-fix: NOTICE_TOAST_HEALING_GAP MUST fail (entry still present). Post-fix
// (View-driven durable terminal reconciliation): it must pass (entry finalized).
// Post-fix the auto path (throttled maybeReconcileWaitingDeliveries) and the
// initial refreshStatus panel fetch also heal; this probe suppresses the auto
// path and waits out the one-shot initial fetch so the manual-panel healing
// assertion stays deterministic.
const assert = require('assert');
const {finishRegression, launchChromium, regressionCollector, startRendererServer} = require('./renderer-regression-selfhost');
(async () => {
  const fixture = await startRendererServer();
  let browser;
  try {
    browser = await launchChromium();
    const page = await browser.newPage({viewport: {width: 1280, height: 900}});
    const errors = [];
    page.on('pageerror', e => errors.push(e.message));
    await page.route('**/status', r => r.fulfill({status:200, contentType:'application/json', body:JSON.stringify({session:'local-fixture', state:'idle', readonly:false, can_write:true})}));
    await page.route('**/events', r => r.fulfill({status:200, contentType:'text/event-stream', body:''}));
    const reconciliationFetches = [];
    await page.route('**/admitted-reconciliation*', r => { reconciliationFetches.push(r.request().url()); return r.fulfill({status:200, contentType:'application/json', body:JSON.stringify({
      sampled_at:'2026-12-06T03:36:00Z',
      current_runtime:{connected:true, unresolved_admitted:[]},
      history:[{delivery_id:'dw-dlv_heal', source_message_id:'msg-dw-dlv_heal', state:'processed', turn_id:'turn-heal', turn_outcome:'completed', ack_protocol:2, processing_mode:'driver', last_progress_at:'2026-12-06T03:35:39Z', missing_evidence:[]}]
    })});});
    await page.goto(fixture.url + '?mock=1&unlocked=1', {waitUntil:'domcontentloaded'});
    const checks = regressionCollector();
    await page.evaluate(() => {
      clearInterval(statusTimer);
      applyStatusData({session:'local-fixture'});
      resetConversation(); finishTimelineReplay(false);
    });
    const settleDeadline = Date.now() + 5000;
    while (!reconciliationFetches.some(url => !url.includes('ids=')) && Date.now() < settleDeadline) await page.waitForTimeout(50);
    await page.waitForTimeout(150);
    await page.evaluate(() => { noticeReconcileLastFetchAt = Date.now(); });
    const emit = ev => page.evaluate(ev => handleIncomingEvent(ev), ev);
    await emit({schema_version:'delivery.v2', kind:'input_posted', message_id:'msg-dw-dlv_heal', delivery_id:'dw-dlv_heal', text:'body heal', stage:'helper_queued', delivery:{role:'primary'}});
    await emit({schema_version:'delivery.v2', kind:'delivery_update', message_id:'msg-dw-dlv_heal', observed_delivery_id:'dw-dlv_heal', delivery_stage:'helper_queued', delivery_status:'unconfirmed_retryable', reason:'model_admission_unknown', cancellable:false, ack_protocol:2, processing_mode:'driver', delivery:{role:'primary'}});
    await page.evaluate(() => refreshUnknownDeliveryViews());
    await checks.check('WAITING_ENTRY_STUCK_BEFORE_HEAL', async () => {
      const row = page.locator('.waiting-item[data-delivery-id="dw-dlv_heal"]');
      assert.strictEqual(await row.count(), 1);
      assert.ok((await row.innerText()).includes('可能已送达，但尚未确认目标是否接收'));
    });
    const dataAvailable = await page.evaluate(async () => {
      const resp = await fetch('/api/console/agents/local-fixture/admitted-reconciliation', {credentials:'same-origin', cache:'no-store'});
      const payload = await resp.json();
      return (payload.history||[]).some(h => h.delivery_id==='dw-dlv_heal' && h.state==='processed');
    });
    await checks.check('HEALING_DATA_AVAILABLE', async () => assert.strictEqual(dataAvailable, true));
    // Exercise the real View reconciliation path (renders the diagnostic panel).
    await page.evaluate(async () => { await loadAdmittedReconciliation(); });
    await checks.check('NOTICE_TOAST_HEALING_GAP', async () => assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="dw-dlv_heal"]').count(), 0));
    await checks.check('NO_PAGE_ERRORS', async () => assert.deepStrictEqual(errors, []));
    checks.finish(); console.log(`NOTICE_TOAST_HEALING_PROBE_PASS checks=${checks.total}`);
  } finally { if (browser) await browser.close(); await fixture.close(); }
})().catch(finishRegression);

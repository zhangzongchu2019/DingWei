// S-NOTICE-TOAST item5 candidate-D mechanism probe (standalone; NOT registered
// in tools/run-browser-regressions.py SUITES). Pins the frontend key contract:
// a waiting entry finalizes only when turn_processed carries the SAME
// observed_delivery_id; an asymmetric key leaves the entry stuck. T-074 unified
// dw-dlv_ ids on both sides, so this probe excludes D for new deliveries unless
// cross-seat data shows an asymmetric key.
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
    await page.goto(fixture.url + '?mock=1&unlocked=1', {waitUntil:'domcontentloaded'});
    const checks = regressionCollector();
    await page.evaluate(() => {
      clearInterval(statusTimer);
      applyStatusData({session:'local-fixture'});
      resetConversation(); finishTimelineReplay(false);
    });
    const emit = ev => page.evaluate(ev => handleIncomingEvent(ev), ev);
    const input = id => emit({schema_version:'delivery.v2', kind:'input_posted', message_id:'msg-'+id, delivery_id:id, text:'body '+id, stage:'helper_queued', delivery:{role:'primary'}});
    const unknownStatus = id => emit({schema_version:'delivery.v2', kind:'delivery_update', message_id:'msg-'+id, observed_delivery_id:id, delivery_stage:'helper_queued', delivery_status:'unconfirmed_retryable', reason:'model_admission_unknown', cancellable:false, ack_protocol:2, processing_mode:'driver', delivery:{role:'primary'}});
    const processed = (id, observed) => emit({schema_version:'delivery.v2', kind:'delivery_update', message_id:'msg-'+id, observed_delivery_id:observed, delivery_stage:'turn_processed', cancellable:false, ack_protocol:2, processing_mode:'driver', turn_id:'turn-'+id, turn_outcome:'completed', delivery:{role:'primary'}});

    await input('dw-dlv_sym');
    await unknownStatus('dw-dlv_sym');
    await processed('dw-dlv_sym', 'dw-dlv_sym');
    await checks.check('D_CONTROL_SYMMETRIC_KEY_FINALIZES', async () => assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="dw-dlv_sym"]').count(), 0));

    await input('dw-dlv_asym');
    await unknownStatus('dw-dlv_asym');
    await processed('dw-dlv_asym', 'dw-dlv_other');
    await page.evaluate(() => refreshUnknownDeliveryViews());
    await checks.check('D_MECHANISM_ASYMMETRIC_KEY_STUCK', async () => {
      const row = page.locator('.waiting-item[data-delivery-id="dw-dlv_asym"]');
      assert.strictEqual(await row.count(), 1);
      assert.ok((await row.innerText()).includes('可能已送达，但尚未确认目标是否接收'));
    });
    await checks.check('NO_PAGE_ERRORS', async () => assert.deepStrictEqual(errors, []));
    checks.finish(); console.log(`NOTICE_TOAST_D_PROBE_PASS checks=${checks.total}`);
  } finally { if (browser) await browser.close(); await fixture.close(); }
})().catch(finishRegression);

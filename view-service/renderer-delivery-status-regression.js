// Browser regression for unknown delivery copy, retry confirmation, local tracking and expiry.
const assert = require('assert');
const {finishRegression, launchChromium, regressionCollector, startRendererServer} = require('./renderer-regression-selfhost');
(async () => {
  const fixture = await startRendererServer();
  let browser;
  const unknownRequests=[],unknownOperationRequests=[],confirmPrompts=[];
  try {
    browser = await launchChromium();
    const page = await browser.newPage({viewport: {width: 1280, height: 900}});
    const errors = [];
    page.on('pageerror', e => errors.push(e.message));
    await page.addInitScript(()=>{window.__unknownUxTestNow=Date.parse('2026-11-11T00:00:00Z');window.__viewUnknownUxNow=()=>window.__unknownUxTestNow;window.confirm=m=>{window.__unknownConfirmPrompts.push(m);return true;};window.__unknownConfirmPrompts=[];});
    await page.route('**/status', r => r.fulfill({status:200,contentType:'application/json',body:JSON.stringify({session:'local-fixture',state:'idle',readonly:false,can_write:true})}));
    await page.route('**/events', r => r.fulfill({status:200,contentType:'text/event-stream',body:''}));
    await page.route('**/admitted-reconciliation', r => r.fulfill({status:200,contentType:'application/json',body:JSON.stringify({sampled_at:'2026-11-24T05:00:00Z',current_runtime:{connected:true,unresolved_admitted:[{delivery_id:'admitted-current',turn_id:'turn-current',admitted_age_seconds:1200,last_progress_at:'2026-11-24T04:40:00Z',missing_evidence:['terminal_turn_outcome'],state:'injected'}]},history:[{delivery_id:'admitted-history',turn_id:'turn-history',admitted_age_seconds:3000,last_progress_at:'2026-11-24T04:10:00Z',missing_evidence:[],state:'processed'}]})}));
    await page.route('**/unconfirmed-deliveries**', r => {
      const request=r.request(),url=new URL(request.url());
      if(request.method()==='POST'){
        const body=request.postDataJSON();unknownOperationRequests.push({path:url.pathname,body});
        if(url.pathname.endsWith('/preview'))return r.fulfill({status:200,contentType:'application/json',body:JSON.stringify({operation_id:'op-fixture',confirmation_token:'token-fixture',count:body.delivery_ids.length})});
        return r.fulfill({status:200,contentType:'application/json',body:JSON.stringify({operation_id:'op-fixture',action:'retry',delivery_ids:body.delivery_ids||['snapshot-1'],retry_ids:['retry-fixture'],outcome:'committed'})});
      }
      const cursor=url.searchParams.get('cursor');
      unknownRequests.push({cursor,state:url.searchParams.get('state')||''});
      const common={sampled_at:'2026-11-24T05:00:00Z',agent_id:'agent-fixture',total:2,counts:{admission_unknown:1,injected:1,delivered:0},filter_count:2,unparseable_time_count:0};
      const page=cursor==='fixture-next'?{...common,items:[{id:'snapshot-2',state:'injected',created_at:'2026-11-24T04:00:00Z',updated_at:'2026-11-24T04:01:00Z',turn_id:'turn-2',can_archive:true,can_retry:false}],next_cursor:''}:{...common,filter_count:url.searchParams.get('state')==='admission_unknown'?1:2,items:[{id:'snapshot-1',state:'admission_unknown',created_at:'2026-11-24T03:00:00Z',updated_at:'2026-11-24T03:01:00Z',can_archive:true,can_retry:true}],snapshot_id:'snapshot-fixture',first_cursor:'fixture-first',next_cursor:cursor?'':'fixture-next'};
      return r.fulfill({status:200,contentType:'application/json',body:JSON.stringify(page)});
    });
    await page.goto(fixture.url + '?mock=1&unlocked=1', {waitUntil:'domcontentloaded'});
    const checks = regressionCollector();
    await page.evaluate(() => {
      clearInterval(statusTimer);
      window.retryCalls=[]; window.controlCalls=[]; window.__unknownUxTestNow=Date.parse('2026-11-11T00:00:00Z'); window.__viewUnknownUxNow=()=>window.__unknownUxTestNow;
      window.C2_CONTROL_TRANSPORT={send:async msg=>{window.controlCalls.push(msg);if(msg.kind==='retry')window.retryCalls.push(msg);return {ok:true};}};
      applyStatusData({session:'local-fixture'});
      resetConversation(); finishTimelineReplay(false);
    });
    const emit = ev => page.evaluate(ev => handleIncomingEvent(ev), ev);
    const input = (id, extra={}) => emit({schema_version:'delivery.v2',kind:'input_posted',message_id:'msg-'+id,delivery_id:id,text:'body '+id,stage:'helper_queued',...extra});
    const unknownStatus = (id, extra={}) => emit({schema_version:'delivery.v2',kind:'delivery_update',message_id:'msg-'+id,observed_delivery_id:id,delivery_stage:'helper_queued',delivery_status:'unconfirmed_retryable',reason:'unconfirmed_retryable',cancellable:false,ack_protocol:2,processing_mode:'driver',...extra});
    const retryPrimaryInput = id => input(id, {delivery:{role:'primary'}});
    const retryPrimaryStatus = (id, extra={}) => unknownStatus(id, {delivery:{role:'primary'}, ...extra});

    await input('queued', {cancellable:true});
    await checks.check('CANCELLABLE_PHASE_HAS_DELETE', async()=>assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="queued"] .waiting-cancel-btn').count(),1));
    await input('taken', {cancellable:false});
    await checks.check('TAKEN_PHASE_HAS_NO_DELETE', async()=>assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="taken"] .waiting-cancel-btn').count(),0));
    await page.locator('.waiting-item[data-delivery-id="queued"] .waiting-cancel-btn').click();
    await emit({schema_version:'delivery.v2',kind:'delivery_update',message_id:'msg-queued',observed_delivery_id:'queued',delivery_stage:'helper_queued',reason:'cancel_not_cancelable',cancellable:false});
    await checks.check('REFUSED_CANCEL_EXPLAINS_WHY', async()=>assert.ok((await page.locator('.waiting-item[data-delivery-id="queued"]').innerText()).includes('已交给 Agent，无法撤回')));

    await input('unknown', {queued_at:'2000-01-01T00:00:00Z',text:'target-unknown-body'});
    await emit({schema_version:'delivery.v2',kind:'delivery_update',message_id:'msg-unknown',observed_delivery_id:'unknown',delivery_stage:'helper_queued',reason:'model_admission_unknown',cancellable:false,ack_protocol:2,processing_mode:'driver',occurred_at:'2026-11-11T00:00:00Z'});
    await page.evaluate(()=>{const e=waitingDeliveries.get('unknown');e.queuedClock={mono:performance.now(),elapsed:600000};r40PaintQueuedWait(e);refreshUnknownDeliveryViews();});
    await page.locator('#inboxUnknownDetails summary').click();
    await checks.check('UNKNOWN_COPY_AND_NO_QUEUE_TIMER', async()=>{
      const row=page.locator('.waiting-item[data-delivery-id="unknown"]');
      const text=await row.innerText();
      assert.ok(text.includes('可能已送达，但尚未确认目标是否接收'));
      assert.ok(!(text.includes('已排队')||text.includes('Agent 忙')));
      assert.strictEqual(await row.locator('.model-queued-wait').count(),0);
      assert.ok((await page.locator('#inboxUnknownList').innerText()).includes('可能已送达，但尚未确认目标是否接收'));
      assert.strictEqual(await row.locator('.waiting-retry-btn').count(),0);
    });
    await checks.check('GENERIC_UNKNOWN_DOES_NOT_CLAIM_AGENT_BUSY',async()=>{
      const copy=await page.evaluate(()=>({generic:unknownEvidenceCopy({reason:'future_unclassified_reason'}),busy:unknownEvidenceCopy({reason:'agent_busy'})}));
      assert.strictEqual(copy.generic,'投递阶段未知，请核对状态证据');
      assert.strictEqual(copy.busy,'排队等待目标空闲');
      assert.ok(!copy.generic.includes('Agent 忙'));
    });
    const callsBeforeReconciliation=await page.evaluate(()=>controlCalls.length);
    await page.locator('#inboxAdmittedReconciliationDetails summary').click();
    await page.locator('#inboxAdmittedReconciliationRefresh').click();
    await page.waitForFunction(()=>!document.getElementById('inboxAdmittedReconciliationStatus').textContent.includes('正在读取'));
    await checks.check('ADMITTED_RECONCILIATION_IS_READ_ONLY_AND_SPLIT',async()=>{
      const statusText=await page.locator('#inboxAdmittedReconciliationStatus').innerText();
      assert.ok(statusText.includes('告警：1 条已入场超过 15 分钟'),statusText);
      assert.ok((await page.locator('#inboxAdmittedReconciliationCurrent').innerText()).includes('admitted-current'));
      assert.ok((await page.locator('#inboxAdmittedReconciliationHistory').innerText()).includes('admitted-history'));
      assert.strictEqual(await page.evaluate(()=>controlCalls.length),callsBeforeReconciliation);
      assert.strictEqual(await page.locator('#inboxAdmittedReconciliation button').count(),1);
    });
    await page.locator('#inboxUnknownSnapshotDetails summary').click();
    await page.locator('#inboxUnknownSnapshotRefresh').click();
    await page.waitForFunction(()=>!document.getElementById('inboxUnknownSnapshotCounts').textContent.includes('正在读取'));
    await checks.check('DATABASE_UNKNOWN_COUNT_AND_FIRST_PAGE',async()=>{
      assert.ok((await page.locator('#inboxUnknownSnapshotCounts').innerText()).includes('数据库总计 2'));
      assert.strictEqual(await page.locator('#inboxUnknownSnapshotList > li').count(),1);
      assert.ok((await page.locator('#inboxUnknownSnapshotList').innerText()).includes('snapshot-1'));
    });
    await page.locator('#inboxUnknownSnapshotNext').click();
    await page.waitForFunction(()=>document.getElementById('inboxUnknownSnapshotList').textContent.includes('snapshot-2'));
    await checks.check('DATABASE_UNKNOWN_CURSOR_PAGES_WITHOUT_DUPLICATE',async()=>{
      assert.strictEqual(await page.locator('#inboxUnknownSnapshotList > li').count(),1);
      assert.ok((await page.locator('#inboxUnknownSnapshotList').innerText()).includes('snapshot-2'));
      assert.strictEqual(await page.locator('#inboxUnknownSnapshotNext').isDisabled(),true);
    });
    const filteredUnknownResponse=page.waitForResponse(response=>response.url().includes('/unconfirmed-deliveries')&&response.url().includes('state=admission_unknown'));
    await page.locator('#inboxUnknownSnapshotState').selectOption('admission_unknown');
    await filteredUnknownResponse;
    await checks.check('UNKNOWN_FILTER_REUSES_SNAPSHOT_FIRST_CURSOR',async()=>{
      const request=unknownRequests.at(-1);
      assert.strictEqual(request.cursor,'fixture-first');
      assert.strictEqual(request.state,'admission_unknown');
      assert.ok((await page.locator('#inboxUnknownSnapshotList').innerText()).includes('snapshot-1'));
    });
    await checks.check('FIXED_PAGE_SELECTION_IS_NOT_GLOBAL_CLEAR',async()=>{
      assert.ok((await page.locator('#inboxUnknownSelectionCount').innerText()).includes('仅当前页'));
      assert.strictEqual(await page.locator('#inboxUnknownSnapshotActions button').count(),2);
      assert.strictEqual(await page.locator('#inboxUnknownSnapshotList input[type=checkbox]').count(),1);
    });
    await page.locator('#inboxUnknownSnapshotList input[data-unknown-id="snapshot-1"]').check();
    await page.locator('#inboxUnknownRetrySelected').click();
    await page.waitForFunction(()=>document.getElementById('inboxUnknownSnapshotCounts').textContent.includes('已建立 1 条关联重投'));
    await checks.check('RETRY_USES_TWO_CONFIRMATIONS_AND_IDEMPOTENT_OPERATION',async()=>{
      const prompts=await page.evaluate(()=>window.__unknownConfirmPrompts);
      assert.strictEqual(prompts.length,2);
      assert.ok(prompts[0].includes('预演'));
      assert.ok(prompts[1].includes('第二次确认')&&prompts[1].includes('可能已经执行'));
      assert.strictEqual(unknownOperationRequests.length,2);
      assert.ok(unknownOperationRequests[0].path.endsWith('/preview'));
      assert.deepStrictEqual(unknownOperationRequests[0].body.delivery_ids,['snapshot-1']);
      assert.ok(unknownOperationRequests[1].path.endsWith('/commit'));
      assert.strictEqual(unknownOperationRequests[1].body.operation_id,'op-fixture');
    });
    await page.locator('#inboxUnknownSnapshotList input[data-unknown-id="snapshot-1"]').check();
    await page.locator('#inboxUnknownArchiveSelected').click();
    await page.waitForFunction(()=>document.getElementById('inboxUnknownSnapshotCounts').textContent.includes('已归档 1 条'));
    await checks.check('ARCHIVE_IS_PERSISTENT_OPERATION_WITH_EXPLICIT_SELECTION',async()=>{
      const prompts=await page.evaluate(()=>window.__unknownConfirmPrompts);
      assert.strictEqual(prompts.length,3);
      assert.ok(prompts[2].includes('保留原始记录'));
      assert.strictEqual(unknownOperationRequests.length,4);
      assert.ok(unknownOperationRequests[2].path.endsWith('/preview'));
      assert.strictEqual(unknownOperationRequests[2].body.action,'archive');
      assert.deepStrictEqual(unknownOperationRequests[2].body.delivery_ids,['snapshot-1']);
      assert.ok(unknownOperationRequests[3].path.endsWith('/commit'));
    });
    await page.setViewportSize({width:393,height:852});
    await checks.check('ADMITTED_RECONCILIATION_FITS_393PX',async()=>{
      const widths=await page.evaluate(()=>({viewport:document.documentElement.clientWidth,scroll:document.documentElement.scrollWidth,panel:document.querySelector('#inboxAdmittedReconciliation').getBoundingClientRect().width}));
      assert.ok(widths.scroll<=393,JSON.stringify(widths));
      assert.ok(widths.panel<=widths.viewport,JSON.stringify(widths));
    });
    await page.setViewportSize({width:1280,height:900});

    await input('unknown-two');
    await emit({schema_version:'delivery.v2',kind:'delivery_update',message_id:'msg-unknown-two',observed_delivery_id:'unknown-two',delivery_stage:'helper_queued',reason:'model_admission_unknown',cancellable:false,ack_protocol:2,processing_mode:'driver',occurred_at:'2026-11-11T00:00:00Z'});
    await page.evaluate(()=>{
      inboxLagState.state='fresh';
      inboxLagState.record={unknown:5,count:0,age:0,received:performance.now(),deadline:Infinity,clockUncertain:false};
      refreshUnknownDeliveryViews();
    });
    await checks.check('UNKNOWN_SUMMARY_MATCHES_VISIBLE_ROWS', async()=>{
      assert.strictEqual(await page.locator('#inboxUnknownDetails summary').innerText(),'查看未知条目（2）');
      assert.strictEqual(await page.locator('#inboxUnknownList > li').count(),2);
      assert.strictEqual(await page.locator('#inboxUnknownAggregate').innerText(),'helper 上报 5 条；本页明细 2 条');
    });

    const stableButton=page.locator('#inboxUnknownList > li .unknown-untrack-btn').first();
    await stableButton.focus();
    await page.evaluate(()=>{
      window.__unknownUxTrackedButton=document.querySelector('#inboxUnknownList > li .unknown-untrack-btn');
      for(let i=0;i<3;i++){window.__unknownUxTestNow+=1000;refreshUnknownDeliveryViews();}
      inboxLagState.record.unknown=6;
      refreshUnknownDeliveryViews();
    });
    await checks.check('UNKNOWN_LIST_STABLE_NODE_AND_FOCUS', async()=>{
      assert.strictEqual(await stableButton.evaluate(e=>e===window.__unknownUxTrackedButton),true);
      assert.strictEqual(await stableButton.evaluate(e=>document.activeElement===e),true);
      assert.strictEqual(await page.locator('#inboxUnknownAggregate').innerText(),'helper 上报 6 条；本页明细 2 条');
    });
    await page.evaluate(()=>{inboxLagState.record.unknown=5;refreshUnknownDeliveryViews();});

    const callsBeforeUntrack=await page.evaluate(()=>controlCalls.length);
    // S-NOTICE-TOAST 项4：未知条目已移渲右侧边栏；展开看板使条目动作可点（呈现适配，判定语义不变）。
    await page.evaluate(()=>setDockExpanded(true));
    await page.locator('.waiting-item[data-delivery-id="unknown"] .unknown-untrack-btn').click();
    await checks.check('UNTRACK_IS_LOCAL_ONLY', async()=>{
      assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="unknown"]').isHidden(),true);
      assert.ok(!(await page.locator('#inboxUnknownList').innerText()).includes('target-unknown-body'));
      assert.strictEqual(await page.locator('#inboxUnknownDetails summary').innerText(),'查看未知条目（1）');
      assert.strictEqual(await page.locator('#inboxUnknownList > li').count(),1);
      assert.strictEqual(await page.locator('#inboxUnknownAggregate').innerText(),'helper 上报 5 条；本页明细 1 条');
      assert.strictEqual(await page.evaluate(()=>controlCalls.length),callsBeforeUntrack);
    });

    await input('retryable-status'); await unknownStatus('retryable-status',{reason:'unconfirmed_retryable'});
    await input('retried-status'); await unknownStatus('retried-status',{delivery_status:'retried',reason:''});
    await input('retryable-reason-only'); await unknownStatus('retryable-reason-only',{delivery_status:'',reason:'unconfirmed_retryable'});
    await page.evaluate(()=>{
      for(const id of ['retryable-status','retried-status','retryable-reason-only']){
        const entry=waitingDeliveries.get(id);entry.queuedClock={mono:performance.now(),elapsed:180000};r40PaintQueuedWait(entry);
      }
      refreshUnknownDeliveryViews();
    });
    await checks.check('RETRYABLE_BACKLOG_NO_QUEUED_TIMER', async()=>{
      for(const id of ['retryable-status','retried-status','retryable-reason-only']){
        const row=page.locator(`.waiting-item[data-delivery-id="${id}"]`),text=await row.innerText();
        assert.ok(text.includes('可能已送达，但尚未确认目标是否接收'),`${id} missing evidence-classified unknown copy`);
        assert.ok(!text.includes('已排队')&&!text.includes('尚未注入会话'),`${id} has misleading timer copy`);
        assert.strictEqual(await row.locator('.model-queued-wait').count(),0,`${id} created queue timer`);
        assert.ok((await page.locator('#inboxUnknownList').innerText()).includes('可能已送达，但尚未确认目标是否接收'));
      }
    });

    await input('admitted-no-terminal');
    await emit({schema_version:'delivery.v2',kind:'delivery_update',message_id:'msg-admitted-no-terminal',observed_delivery_id:'admitted-no-terminal',delivery_stage:'cli_injected',reason:'turn_terminal_unknown',turn_id:'turn-admitted-no-terminal',cancellable:false,ack_protocol:2,processing_mode:'driver'});
    await checks.check('ADMITTED_MISSING_TERMINAL_COPY_IS_EVIDENCE_BASED',async()=>{
      const text=await page.locator('#timeline').innerText();
      assert.ok(text.includes('已进入会话，尚缺回合结束记录'));
      assert.ok(!text.includes('Agent 忙'));
    });

    // Keep the legacy-shaped fixture and verify it cannot acquire retry
    // authority, then use an explicitly tagged primary for the confirmation UX.
    await input('retry-default'); await unknownStatus('retry-default',{reason:'model_admission_unknown'});
    await checks.check('OLD_HUB_RETRY_STATUS_HAS_NO_BUTTON', async()=>
      assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="retry-default"] .waiting-retry-btn').count(),0));
    await retryPrimaryInput('retry-default-primary');
    await retryPrimaryStatus('retry-default-primary',{reason:'model_admission_unknown'});
    const retryDefault=page.locator('.waiting-item[data-delivery-id="retry-default-primary"] .waiting-retry-btn');
    await retryDefault.click();
    let defaultDialogAppeared=false;
    await checks.check('RETRY_DIALOG_COPY_AND_DEFAULT_NO_RETRY', async()=>{
      const dialog=page.locator('.retry-confirm-dialog');
      await page.waitForTimeout(50);
      defaultDialogAppeared=await dialog.count()===1;
      assert.strictEqual(defaultDialogAppeared,true);
      assert.ok((await dialog.innerText()).includes('可能已被处理，重发可能导致重复执行'));
      assert.strictEqual(await dialog.locator('[value="cancel"]').evaluate(e=>document.activeElement===e),true);
      await page.keyboard.press('Enter');
      await dialog.waitFor({state:'detached'});
      assert.strictEqual(await page.evaluate(()=>retryCalls.length),0);
    });
    await input('retry-explicit'); await unknownStatus('retry-explicit');
    await retryPrimaryInput('retry-explicit-primary'); await retryPrimaryStatus('retry-explicit-primary');
    await page.locator('.waiting-item[data-delivery-id="retry-explicit-primary"] .waiting-retry-btn').click();
    let explicitDialogAppeared=false;
    await checks.check('RETRY_REQUIRES_EXPLICIT_CONFIRMATION', async()=>{
      explicitDialogAppeared=await page.locator('.retry-confirm-dialog').count()===1;
      assert.strictEqual(explicitDialogAppeared,true);
      if(!explicitDialogAppeared)return;
      await page.locator('.retry-confirm-dialog [value="retry"]').click();
      await page.waitForFunction(()=>retryCalls.length===1);
      assert.strictEqual(await page.evaluate(()=>retryCalls.length),1);
      assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="retry-explicit-primary"] .waiting-retry-btn').count(),0);
      await page.locator('.waiting-item[data-delivery-id="retry-explicit-primary"] .retry-note').waitFor();
      assert.ok((await page.locator('.waiting-item[data-delivery-id="retry-explicit-primary"]').innerText()).includes('已重发'));
    });

    await input('reply-arrived'); await unknownStatus('reply-arrived');
    await retryPrimaryInput('reply-arrived-primary'); await retryPrimaryStatus('reply-arrived-primary');
    await page.locator('.waiting-item[data-delivery-id="reply-arrived-primary"] .waiting-retry-btn').click();
    await emit({schema_version:'delivery.v2',kind:'assistant_text',message_id:'reply-msg',delivery_id:'reply-arrived-primary',text:'already replied'});
    await checks.check('REPLY_REMOVES_RETRY_BEFORE_CONFIRM', async()=>{
      assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="reply-arrived-primary"] .waiting-retry-btn').count(),0);
      const dialog=page.locator('.retry-confirm-dialog');
      if(await dialog.count()){await dialog.locator('[value="retry"]').click();await dialog.waitFor({state:'detached'});}
      assert.strictEqual(await page.evaluate(()=>retryCalls.length),1);
    });

    await input('late-admitted'); await unknownStatus('late-admitted');
    await emit({schema_version:'delivery.v2',kind:'delivery_update',message_id:'msg-late-admitted',observed_delivery_id:'late-admitted',delivery_stage:'cli_injected',delivery_status:'injected',turn_id:'turn-late',reason:'',cancellable:false,ack_protocol:2,processing_mode:'driver'});
    await checks.check('LATE_ADMITTED_RESTORES_NORMAL_PROCESSED', async()=>{
      assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="late-admitted"]').count(),0);
      assert.ok((await page.locator('#timeline').innerText()).includes('body late-admitted'));
    });
    await input('late-processed'); await unknownStatus('late-processed');
    await emit({schema_version:'delivery.v2',kind:'delivery_update',message_id:'msg-late-processed',observed_delivery_id:'late-processed',delivery_stage:'turn_processed',delivery_status:'processed',reason:'',cancellable:false,ack_protocol:2,processing_mode:'driver'});
    await checks.check('LATE_PROCESSED_RESTORES_NORMAL_PROCESSED', async()=>{
      assert.strictEqual(await page.locator('.waiting-item[data-delivery-id="late-processed"]').count(),0);
      assert.ok((await page.locator('#timeline').innerText()).includes('body late-processed'));
    });

    await input('expires', {queued_at:'2000-01-01T00:00:00Z'});
    await emit({schema_version:'delivery.v2',kind:'delivery_update',message_id:'msg-expires',observed_delivery_id:'expires',delivery_stage:'helper_queued',reason:'model_admission_unknown',cancellable:false,ack_protocol:2,processing_mode:'driver',occurred_at:'2026-11-11T00:00:00Z'});
    await page.evaluate(()=>{window.__viewUnknownUxNow=()=>Date.parse('2026-11-12T00:00:00.001Z');refreshUnknownDeliveryViews();});
    // S-NOTICE-TOAST 项4/6（VUX-004 MODIFIED＋VUX-011）：未知条目移右侧边栏；
    // 超 24 小时标注「已超 24 小时」但保留（不隐藏），直至标记已阅或终态到达。
    await checks.check('EXPIRED_TAGGED_RETAINED_IN_SIDEBAR_AND_UNKNOWN_LIST', async()=>{
      const row=page.locator('.waiting-item[data-delivery-id="expires"]');
      assert.strictEqual(await row.isHidden(),false,'过期未知条目必须保留可见（边栏），不得自动隐藏');
      assert.strictEqual(await row.evaluate(e=>e.closest('[data-dock-section="unconfirmed"]')!==null),true,'过期条目必须仍在右侧边栏未确认分节');
      assert.ok((await row.innerText()).includes('已超 24 小时'),'边栏条目必须标注已超 24 小时');
      await page.evaluate(()=>setDockExpanded(false));
      const details=page.locator('#inboxUnknownDetails');
      if(!(await details.evaluate(e=>e.open)))await details.locator('summary').click();
      const text=await details.innerText();
      assert.ok(text.includes('body expires'));
      assert.ok(text.includes('已超 24 小时'));
    });

    await page.evaluate(()=>{
      resetConversation();inboxLagState.record=null;inboxLagState.state='unknown';
      window.controlCalls=[];refreshUnknownDeliveryViews();
    });
    await input('batch-one'); await unknownStatus('batch-one');
    await input('batch-two'); await unknownStatus('batch-two');
    const batchButton=page.locator('#inboxUnknownUntrackAll');
    await checks.check('BULK_UNTRACK_DEFAULT_CANCEL', async()=>{
      const before=await page.evaluate(()=>controlCalls.length);
      await batchButton.click();
      const dialog=page.locator('.unknown-untrack-all-dialog');
      await dialog.waitFor();
      assert.strictEqual(await dialog.locator('[value="cancel"]').evaluate(e=>document.activeElement===e),true);
      await page.keyboard.press('Enter');
      await dialog.waitFor({state:'detached'});
      assert.strictEqual(await page.locator('#inboxUnknownList > li').count(),2);
      assert.strictEqual(await page.locator('.waiting-item[data-delivery-id^="batch-"]').evaluateAll(es=>es.filter(e=>e.hidden).length),0);
      assert.strictEqual(await page.evaluate(()=>controlCalls.length),before);
    });
    await checks.check('BULK_UNTRACK_CONFIRM_IS_LOCAL', async()=>{
      const before=await page.evaluate(()=>controlCalls.length);
      await batchButton.click();
      const dialog=page.locator('.unknown-untrack-all-dialog');
      await dialog.locator('[value="confirm"]').click();
      await dialog.waitFor({state:'detached'});
      assert.strictEqual(await page.locator('#inboxUnknownList > li').count(),0);
      assert.strictEqual(await page.locator('.waiting-item[data-delivery-id^="batch-"]').evaluateAll(es=>es.filter(e=>e.hidden).length),2);
      assert.strictEqual(await page.evaluate(()=>controlCalls.length),before);
    });

    await page.evaluate(()=>{window.__unknownUxTestNow=Date.parse('2026-11-11T00:00:00Z');window.__viewUnknownUxNow=()=>window.__unknownUxTestNow;resetConversation();inboxLagState.record=null;inboxLagState.state='unknown';refreshUnknownDeliveryViews();});
    await input('persist-one'); await unknownStatus('persist-one');
    await checks.check('UNTRACK_PERSISTS_ACROSS_RELOAD', async()=>{
      const storageKey='dw-view-unknown-untracked-v1:'+encodeURIComponent('local-fixture')+':persist-one';
      await page.evaluate(()=>setDockExpanded(true));
      await page.locator('.waiting-item[data-delivery-id="persist-one"] .unknown-untrack-btn').click();
      let waitError='';
      try{await page.waitForFunction(key=>localStorage.getItem(key)!==null,storageKey,{timeout:1000});}
      catch(error){waitError=error.message;}
      const storedKeys=await page.evaluate(()=>Array.from({length:localStorage.length},(_,i)=>localStorage.key(i)));
      assert.ok(!waitError&&storedKeys.includes(storageKey),`UNTRACK_PERSISTS_ACROSS_RELOAD: localStorage 标记未写入；wait=${waitError||'key absent'} keys=${JSON.stringify(storedKeys)}`);
      await page.reload({waitUntil:'domcontentloaded'});
      await page.waitForFunction(()=>stats.sessionName==='local-fixture');
      await page.evaluate(()=>{
        clearInterval(statusTimer);window.controlCalls=[];window.retryCalls=[];
        window.C2_CONTROL_TRANSPORT={send:async msg=>{window.controlCalls.push(msg);if(msg.kind==='retry')window.retryCalls.push(msg);return {ok:true};}};
        resetConversation();applyStatusData({session:'local-fixture'});finishTimelineReplay(false);
      });
      await input('persist-one'); await unknownStatus('persist-one');
      const row=page.locator('.waiting-item[data-delivery-id="persist-one"]');
      assert.strictEqual(await row.count(),1);
      assert.strictEqual(await row.isHidden(),true,`session=${await page.evaluate(()=>stats.sessionName)} restored=${JSON.stringify(await page.evaluate(()=>[...locallyUntrackedDeliveries]))} keys=${JSON.stringify(await page.evaluate(()=>Array.from({length:localStorage.length},(_,i)=>localStorage.key(i))))}`);
      assert.strictEqual(await page.locator('#inboxUnknownList').innerText().then(t=>t.includes('body persist-one')),false);
      assert.strictEqual(await page.evaluate(()=>controlCalls.length),0);
    });

    await page.evaluate(()=>{
      const key='dw-view-unknown-untracked-v1:'+encodeURIComponent('local-fixture')+':ttl-old';
      localStorage.setItem(key,String(window.__unknownUxTestNow-30*24*60*60*1000-1));
    });
    await page.reload({waitUntil:'domcontentloaded'});
    await page.waitForFunction(()=>stats.sessionName==='local-fixture');
    await checks.check('UNTRACK_STORAGE_EXPIRES_AFTER_30_DAYS', async()=>{
      assert.strictEqual(await page.evaluate(()=>localStorage.getItem('dw-view-unknown-untracked-v1:'+encodeURIComponent('local-fixture')+':ttl-old')),null);
    });

    await page.evaluate(()=>{
      for(let i=localStorage.length-1;i>=0;i--){const key=localStorage.key(i);if(key?.startsWith('dw-view-unknown-untracked-v1:'))localStorage.removeItem(key);}
      for(let i=0;i<501;i++)localStorage.setItem('dw-view-unknown-untracked-v1:'+encodeURIComponent('local-fixture')+':cap-'+i,String(window.__unknownUxTestNow-i));
    });
    await page.reload({waitUntil:'domcontentloaded'});
    await page.waitForFunction(()=>stats.sessionName==='local-fixture');
    await checks.check('UNTRACK_STORAGE_CAP_500_KEEPS_NEWEST', async()=>{
      const keys=await page.evaluate(()=>Array.from({length:localStorage.length},(_,i)=>localStorage.key(i)).filter(k=>k?.startsWith('dw-view-unknown-untracked-v1:')));
      assert.strictEqual(keys.length,500);
      assert.ok(keys.includes('dw-view-unknown-untracked-v1:'+encodeURIComponent('local-fixture')+':cap-0'));
      assert.ok(!keys.includes('dw-view-unknown-untracked-v1:'+encodeURIComponent('local-fixture')+':cap-500'));
    });
    await checks.check('NO_PAGE_ERRORS', async()=>assert.deepStrictEqual(errors,[]));
    checks.finish(); console.log(`DELIVERY_STATUS_BROWSER_PASS checks=${checks.total}`);
  } finally { if(browser) await browser.close(); await fixture.close(); }
})().catch(finishRegression);

const assert = require('node:assert/strict');
const fs = require('node:fs');
const http = require('node:http');
const path = require('node:path');
const { chromium, webkit } = require('playwright');
const args = process.argv.slice(2);
const arg = key => args.find(value => value.startsWith(`${key}=`))?.slice(key.length + 1);

const renderer = fs.readFileSync(process.env.RENDERER_OVERRIDE || path.join(__dirname, 'renderer-canary-sse.html'));
const generation = 'current-generation';
const oldGeneration = 'prior-generation';
const baseTime = 1795740000000;
const historyRows = [
  [400, 'OLD_FIRST', null],
  [410, 'OLD_WITHOUT_TIMESTAMP', null],
  [434, 'OLD_LAST', null],
].map(([seq, text, ts]) => ({
  cursor: { generation: oldGeneration, seq }, event_id: `history-order-${seq}`,
  received_at: new Date(baseTime + seq).toISOString(),
  event: { kind: 'assistant_text', text, delivery_id: `old-${seq}`,
    turn_id: `old-turn-${seq}`, ...(ts === null ? {} : { ts }) },
}));

const clients = new Set();
let eventSeq = 0;
function emit(event) {
  const frame = `id: abcdef1234567890-${++eventSeq}\ndata: ${JSON.stringify(event)}\n\n`;
  for (const client of clients) client.write(frame);
}
const server = http.createServer((req, res) => {
  const endpoint = new URL(req.url, 'http://127.0.0.1').pathname;
  const json = value => {
    res.writeHead(200, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' });
    res.end(JSON.stringify(value));
  };
  if (endpoint.endsWith('/events')) {
    res.writeHead(200, { 'Content-Type': 'text/event-stream', 'Cache-Control': 'no-store' });
    clients.add(res);
    req.on('close', () => clients.delete(res));
    emit({ kind: 'state_change', data: { change: 'session_init', session_id: 'order-test' } });
    for (const row of historyRows) emit({ ...row.event, _history: { ...row.cursor, event_id: row.event_id } });
    return;
  }
  if (endpoint.endsWith('/input')) {
    req.resume();
    req.on('end', () => {
      json({ ok: true });
      const delivery_id = 'order-test-delivery';
      setTimeout(() => emit({ kind: 'input_posted', schema_version: 'delivery.v2',
        message_id: 'order-test-message', payload: 'NEW_INPUT', delivery_id,
        delivery: { role: 'primary' }, source: { kind: 'view', trust_decision: 'trusted' },
        stage: 'hub_received', updated_at: new Date().toISOString() }), 50);
      setTimeout(() => emit({ kind: 'user_input', text: 'NEW_INPUT', delivery_id,
        origin_delivery_id: delivery_id, turn_id: '',
        cursor: 'queue:00000000000000000023:queued',
        data: { lifecycle: 'queued' },
        _history: { generation, seq: 435, event_id: 'new-input' } }), 100);
      setTimeout(() => emit({ kind: 'assistant_text', text: 'NEW_REPLY', delivery_id,
        origin_delivery_id: delivery_id, turn_id: 'new-turn',
        _history: { generation, seq: 436, event_id: 'new-reply' } }), 150);
      setTimeout(() => emit({ kind: 'delivery_update', schema_version: 'delivery.v2',
        observed_delivery_id: delivery_id, delivery: { role: 'primary' },
        delivery_stage: 'cli_FAKE0000', turn_id: 'new-turn', ack_protocol: 2,
        processing_mode: 'driver' }), 250);
      setTimeout(() => emit({ kind: 'user_input', text: 'NEW_INPUT', delivery_id,
        origin_delivery_id: delivery_id, turn_id: 'new-turn',
        cursor: 'queue:00000000000000000023:queued',
        data: { lifecycle: 'admitted' },
        _history: { generation, seq: 437, event_id: 'new-input-admitted' } }), 350);
      setTimeout(() => emit({ kind: 'assistant_text', text: 'NO_TS_LIVE_REPLY', delivery_id: 'no-ts-live',
        turn_id: 'no-ts-live-turn',
        _history: { generation, seq: 438, event_id: 'no-ts-live-reply' } }), 450);
    });
    return;
  }
  if (endpoint.endsWith('/history')) return json({ events: historyRows, generation,
    high_water: 434, before_seq: 400, has_older: false });
  if (endpoint.endsWith('/status')) return json({ session: 'order-test', state: 'running',
    readonly: false, can_write: true, auth_mode: 'legacy', turns: 1, cost_total: 0 });
  if (endpoint === '/view/order-test') {
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
    res.end(renderer);
    return;
  }
  json({ ok: true });
});

(async () => {
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const engine = args.includes('--webkit') ? webkit : chromium;
  const browser = await engine.launch({ headless: true,
    ...(engine === chromium && process.env.PW_CHANNEL ? { channel: process.env.PW_CHANNEL } : {}),
    ...(engine === chromium ? { args: ['--no-sandbox'] } : {}),
    ...(engine === webkit && (arg('--webkit-executable') || process.env.PW_WEBKIT_EXECUTABLE)
      ? { executablePath: arg('--webkit-executable') || process.env.PW_WEBKIT_EXECUTABLE } : {}) });
  try {
    const page = await browser.newPage({ viewport: { width: 1100, height: 700 } });
    const errors = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.goto(`http://127.0.0.1:${server.address().port}/view/order-test`);
    await page.waitForFunction(() => document.querySelector('#timeline')?.innerText.includes('OLD_LAST'));
    await page.locator('#humanInput').fill('NEW_INPUT');
    await page.locator('#sendBtn').click();
    await page.waitForFunction(() => document.querySelector('#timeline')?.innerText.includes('NEW_REPLY'));
    await page.waitForFunction(() => document.querySelector('#timeline')?.innerText.includes('NO_TS_LIVE_REPLY'));
    await page.waitForTimeout(500);
    const state = await page.evaluate(() => {
      const nodes = [...timeline.children];
      return { inputIndex: nodes.findIndex(node => node.innerText.includes('NEW_INPUT')),
        replyIndex: nodes.findIndex(node => node.innerText.includes('NEW_REPLY')),
        noTsReplyIndex: nodes.findIndex(node => node.innerText.includes('NO_TS_LIVE_REPLY')),
        oldLastIndex: nodes.findIndex(node => node.innerText.includes('OLD_LAST')),
        count: nodes.length, texts: nodes.map(node => node.innerText), lastText: nodes.at(-1)?.innerText || '',
        gap: timeline.scrollHeight - timeline.scrollTop - timeline.clientHeight };
    });
    assert.deepEqual(errors, [], `browser errors: ${errors.join('; ')}`);
    assert(state.inputIndex >= 0 && state.replyIndex >= state.inputIndex, JSON.stringify(state));
    assert(state.oldLastIndex >= 0 && state.oldLastIndex < state.noTsReplyIndex, JSON.stringify(state));
    assert.equal(state.noTsReplyIndex, state.count - 1, JSON.stringify(state));
    assert(state.gap <= 50, JSON.stringify(state));
    console.log('HISTORY_LIVE_ORDER_OK');
  } finally {
    await browser.close();
    for (const client of clients) client.end();
    server.closeAllConnections();
    await new Promise(resolve => server.close(resolve));
  }
})().catch(error => { console.error(error); process.exitCode = 1; });

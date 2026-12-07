// S-C5-ARCHIVE 浏览器回归（C5A-005／G8）：归档件在刷新／断线重连回放后显示终态
// 「历史·未送达（已归档）」，不在 unknown 明细与待提交区、无重发按钮；未归档件不受影响。
// 事件形状与 Hub 投影逐字对齐（renderer-delivery-archive-fixture.py）；归档改写事件
// 模拟 rewriteArchivedDeliveryReplay 的回放出口产物（同 seq 原位改写）。
// 删保护：MUTATE_DELIVERY_ARCHIVE=drop-archived-stage 去掉渲染器 archived 归一分支，
// 期望 G2 转红（反向期望）；变异后仍绿＝保护未被覆盖，套件失败。
const assert = require('assert');
const fs = require('fs');
const net = require('net');
const path = require('path');
const { spawn } = require('child_process');
const { finishRegression, launchChromium, regressionCollector } = require('./renderer-regression-selfhost');

const HERE = __dirname;
const FIXTURE = path.join(HERE, 'renderer-delivery-archive-fixture.py');
const RENDERER = process.env.RENDERER_OVERRIDE || path.join(HERE, 'renderer-canary-sse.html');
const MUTATION = process.env.MUTATE_DELIVERY_ARCHIVE || '';
const DLV_A = 'dw-dlv_' + 'a'.repeat(32);
const DLV_B = 'dw-dlv_' + 'b'.repeat(32);
const ARCHIVED_LABEL = '历史·未送达（已归档）';
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));

function freePort() {
  return new Promise((resolve, reject) => {
    const server = net.createServer();
    server.once('error', reject);
    server.listen(0, '127.0.0.1', () => { const port = server.address().port; server.close(() => resolve(port)); });
  });
}

function mutatedRenderer() {
  let html = fs.readFileSync(RENDERER, 'utf8');
  if (MUTATION === 'drop-archived-stage') {
    const needle = "const C1_STAGE_ORDER = ['generated', 'hub_received', 'helper_received', 'helper_queued', 'pty_write', 'cli_FAKE0000', 'turn_processed', 'archived'];";
    if (!html.includes(needle)) throw new Error('mutation anchor missing: archived stage order entry');
    html = html.replace(needle, "const C1_STAGE_ORDER = ['generated', 'hub_received', 'helper_received', 'helper_queued', 'pty_write', 'cli_FAKE0000', 'turn_processed'];");
  } else if (MUTATION) {
    throw new Error(`unknown mutation: ${MUTATION}`);
  }
  return html;
}

async function startFixture(mode, rendererHtml) {
  const port = await freePort();
  const env = { ...process.env, RENDERER: RENDERER, MODE: mode };
  let fixturePath = FIXTURE;
  if (rendererHtml !== null) {
    fixturePath = path.join(HERE, `.delivery-archive-mutated-${process.pid}.html`);
    fs.writeFileSync(fixturePath, rendererHtml);
    env.RENDERER = fixturePath;
  }
  const child = spawn('python3', [FIXTURE, String(port)], { cwd: HERE, env, stdio: ['ignore', 'pipe', 'pipe'] });
  let output = '';
  child.stdout.on('data', chunk => { output += chunk; });
  child.stderr.on('data', chunk => { output += chunk; });
  const stop = async () => {
    if (child.exitCode === null) child.kill('SIGTERM');
    await new Promise(resolve => {
      if (child.exitCode !== null) return resolve();
      const timer = setTimeout(() => { if (child.exitCode === null) child.kill('SIGKILL'); resolve(); }, 1500);
      child.once('exit', () => { clearTimeout(timer); resolve(); });
    });
    if (fixturePath !== FIXTURE) { try { fs.unlinkSync(fixturePath); } catch (_) {} }
  };
  const deadline = Date.now() + 10000;
  while (Date.now() < deadline) {
    if (child.exitCode !== null) { await stop(); throw new Error(`fixture exited: ${output}`); }
    try { if ((await fetch(`http://127.0.0.1:${port}/probe`)).ok) return { port, stop }; } catch (_) {}
    await sleep(100);
  }
  await stop();
  throw new Error(`fixture did not start: ${output}`);
}

const probe = page => page.evaluate(async () => (await fetch('/probe', { cache: 'no-store' })).json());

const archiveRead = page => page.evaluate(() => ({
  waiting: [...waitingDeliveries.keys()],
  unknownRows: [...document.querySelectorAll('#inboxUnknownList li')].map(li => li.textContent),
  stageTexts: [...timeline.querySelectorAll('.stage-text')].map(node => node.textContent),
  cardTexts: [...timeline.children].map(node => node.textContent),
  retryButtons: document.querySelectorAll('.waiting-retry-btn').length,
  untrackButtons: [...document.querySelectorAll('#inboxUnknownList .unknown-untrack-btn')].length,
}));

async function waitConnections(page, count, timeout = 30000) {
  const deadline = Date.now() + timeout;
  while (Date.now() < deadline) {
    if ((await probe(page)).event_connections >= count) return;
    await sleep(200);
  }
  throw new Error(`connections did not reach ${count}: ${(await probe(page)).event_connections}`);
}

async function waitRendered(page, predicate, timeout = 15000) {
  const deadline = Date.now() + timeout;
  while (Date.now() < deadline) {
    const read = await archiveRead(page);
    if (predicate(read)) return read;
    await sleep(200);
  }
  throw new Error(`render condition not met: ${JSON.stringify(await archiveRead(page))}`);
}

function assertArchivedA(read) {
  assert(!read.waiting.includes(DLV_A), `archived delivery must leave the waiting area: ${read.waiting}`);
  assert(read.waiting.includes(DLV_B), `live delivery must stay tracked: ${read.waiting}`);
  assert(read.unknownRows.every(text => !text.includes('问题A')), `archived delivery must not appear in unknown details: ${read.unknownRows}`);
  assert(read.unknownRows.some(text => text.includes('问题B')), `live unknown delivery must remain listed: ${read.unknownRows}`);
  assert(read.stageTexts.includes(ARCHIVED_LABEL), `archived terminal label missing: ${read.stageTexts}`);
  assert(read.cardTexts.some(text => text.includes('问题A')), 'archived input card must remain readable in the timeline');
  assert.strictEqual(read.retryButtons, 0, 'archived replay must not grant a retry button');
}

(async () => {
  const collector = regressionCollector();
  let browser = null;
  try {
    browser = await launchChromium();
    if (MUTATION) {
      // 反向期望：去掉 archived 归一分支后，归档标签格必须转红。
      const fixture = await startFixture('archived-replay', mutatedRenderer());
      try {
        const page = await browser.newPage();
        await page.goto(`http://127.0.0.1:${fixture.port}/renderer`);
        await waitConnections(page, 2);
        let red = false;
        try {
          const read = await waitRendered(page, r => r.cardTexts.some(t => t.includes('问题A')) && !r.waiting.includes(DLV_A));
          assertArchivedA(read);
        } catch (_) { red = true; }
        await page.close();
        await collector.check('M1 drop-archived-stage must turn the archived-label cell red', async () => {
          assert(red, 'mutation survived: archived projection still rendered without the normalization branch');
        });
      } finally { await fixture.stop(); }
      collector.finish();
      return;
    }
    await collector.check('G1 unknown baseline lists both deliveries', async () => {
      const fixture = await startFixture('unknown', null);
      try {
        const page = await browser.newPage();
        await page.goto(`http://127.0.0.1:${fixture.port}/renderer`);
        const read = await waitRendered(page, r => r.unknownRows.length >= 2);
        assert(read.waiting.includes(DLV_A) && read.waiting.includes(DLV_B), `waiting=${read.waiting}`);
        assert(read.unknownRows.some(t => t.includes('问题A')) && read.unknownRows.some(t => t.includes('问题B')), `rows=${read.unknownRows}`);
        await page.close();
      } finally { await fixture.stop(); }
    });
    await collector.check('G2 reconnect replay shows archived terminal, excludes unknown, no retry', async () => {
      const fixture = await startFixture('archived-replay', null);
      try {
        const page = await browser.newPage();
        await page.goto(`http://127.0.0.1:${fixture.port}/renderer`);
        await waitConnections(page, 2);
        const read = await waitRendered(page, r => r.stageTexts.includes(ARCHIVED_LABEL));
        assertArchivedA(read);
        await page.close();
      } finally { await fixture.stop(); }
    });
    await collector.check('G3 refresh full replay is stable and does not duplicate', async () => {
      const fixture = await startFixture('archived-refresh', null);
      try {
        const page = await browser.newPage();
        await page.goto(`http://127.0.0.1:${fixture.port}/renderer`);
        const first = await waitRendered(page, r => r.stageTexts.includes(ARCHIVED_LABEL));
        assertArchivedA(first);
        await page.reload();
        const second = await waitRendered(page, r => r.stageTexts.includes(ARCHIVED_LABEL));
        assertArchivedA(second);
        assert.strictEqual(second.cardTexts.filter(t => t.includes('问题A')).length, 1, 'refresh must not duplicate the archived card');
        await page.close();
      } finally { await fixture.stop(); }
    });
    await collector.check('G4 archived entry carries no untrack affordance in unknown details', async () => {
      const fixture = await startFixture('archived-refresh', null);
      try {
        const page = await browser.newPage();
        await page.goto(`http://127.0.0.1:${fixture.port}/renderer`);
        const read = await waitRendered(page, r => r.stageTexts.includes(ARCHIVED_LABEL));
        assert.strictEqual(read.untrackButtons, read.unknownRows.length, 'untrack buttons must match the remaining unknown rows only');
        assert(read.unknownRows.every(t => !t.includes('问题A')), 'archived row must not offer untrack');
        await page.close();
      } finally { await fixture.stop(); }
    });
    collector.finish();
  } catch (err) {
    finishRegression(err);
  } finally {
    if (browser) await browser.close().catch(() => {});
  }
})();

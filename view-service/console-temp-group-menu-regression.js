// S-CONSOLE-HIDE-DISSOLVED-GROUPS-20261130: actual Console HTML, local synthetic APIs.
const assert = require('assert');
const http = require('http');
const path = require('path');
const {execFileSync} = require('child_process');
const {chromium, webkit} = require('playwright');
const {agentRecord} = require('./fixture-agents');
const root = path.join(__dirname, '..');
const args = process.argv.slice(2);
const mutation = args.find(a => a.startsWith('--mutate='))?.slice('--mutate='.length) || '';
const engine = args.includes('--webkit') ? webkit : chromium;
let html = execFileSync('go', ['run', './view-service/console-hosted-page-fixture'], {
  cwd: root, encoding: 'utf8',
  env: {...process.env, DW_CONSOLE_HOSTED_FIXTURE: '1', DW_CONSOLE_HOSTED_ACCESS_FIXTURE: '0', DW_CONSOLE_TEMP_GROUPS_FIXTURE: '1'},
});
let replacements = 0;
const replace = (from, to) => {
  assert.strictEqual(html.split(from).length - 1, 1, `mutation ${mutation} must change exactly one product anchor`);
  html = html.replace(from, to); replacements++;
};
switch (mutation) {
  case '': break;
  case 'dissolved': replace('if(group.dissolved_at)return false;', 'if(group.dissolved_at)return true;'); break;
  case 'expired': replace('return !Number.isFinite(expires)||expires>Date.now();', 'return true;'); break;
  case 'filter': replace('var groups=tempGroupSnapshot.filter(tempGroupMenuActive);', 'var groups=tempGroupSnapshot;'); break;
  default: throw Error('unknown mutation ' + mutation);
}
const now = Date.parse('2026-11-30T07:00:00Z');
const iso = n => new Date(n).toISOString();
const group = (code, overrides = {}) => ({
  code, seq: Number(code.slice(2)), generation: 1, owner_lc: 'u_fixture',
  external_full_name: `${code.toLowerCase()}_external.owner`, external_display_label: `合成成员 · ${code.toLowerCase()}_external.owner`,
  target_full_name: 'peer1.owner', target_online: true, created_by_display: '合成业主',
  created_at: iso(now - 60000), expires_at: iso(now + 60000), dissolved_at: null, dissolve_reason: '', can_dissolve: true,
  ...overrides,
});
const dissolved = group('AG1', {dissolved_at: iso(now - 1), dissolve_reason: 'expired'});
const expired = group('AG2', {expires_at: iso(now - 1)});
const boundary = group('AG3', {expires_at: iso(now)});
const active = group('AG4');
const unknownTime = group('AG5', {expires_at: 'legacy-unknown'});
const later = group('AG6', {expires_at: iso(now + 120000)});
let groups = [dissolved, active, expired, unknownTime, boundary, later];
let listStatus = 200;
let listReads = 0;
const posts = [];
const sockets = new Set();
const names = Array.from({length: 5}, (_, i) => `peer${i + 1}.owner`);
const json = (res, value, status = 200) => {
  res.writeHead(status, {'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store'});
  res.end(JSON.stringify(value));
};
const server = http.createServer(async (req, res) => {
  const p = new URL(req.url, 'http://fixture').pathname;
  if (p === '/console') {
    res.writeHead(200, {'content-type': 'text/html; charset=utf-8', 'cache-control': 'no-store'}); return res.end(html);
  }
  if (p.startsWith('/view/')) {
    res.writeHead(200, {'content-type': 'text/html; charset=utf-8', 'cache-control': 'no-store'});
    return res.end('<!doctype html><html><body><textarea id=draft></textarea></body></html>');
  }
  if (p === '/api/console/temp-groups') {
    listReads++; return json(res, listStatus === 200 ? {temp_groups: groups} : {error: 'synthetic_unavailable'}, listStatus);
  }
  if (p.endsWith('/dissolve') && req.method === 'POST') {
    const chunks = []; for await (const chunk of req) chunks.push(chunk);
    posts.push({path: p, body: JSON.parse(Buffer.concat(chunks).toString('utf8'))});
    groups = groups.map(g => g.code === 'AG4' ? {...g, dissolved_at: iso(now + 1), dissolve_reason: 'owner'} : g);
    res.writeHead(204); return res.end();
  }
  if (p === '/api/console/temp-groups/AG4') {
    return json(res, {...groups.find(g => g.code === 'AG4'), members: [
      {role: 'external', full_name: 'ag4_external.owner', online: true},
      {role: 'internal', full_name: 'peer1.owner', online: true},
    ]});
  }
  const values = {
    '/api/console/agents': {agents: names.map(n => agentRecord(n, true))},
    '/api/console/agent-groups': {groups: [], owned_agents: []},
    '/api/console/platform': {role: 'owner', actions: [], items: [], feishu_bound: true},
    '/api/console/enroll/applications': {applications: []},
  };
  return json(res, values[p] || {}, values[p] ? 200 : 404);
});
server.on('connection', s => { sockets.add(s); s.on('close', () => sockets.delete(s)); });

(async () => {
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  let browser;
  let passed = 0;
  const check = async (label, fn) => { await fn(); passed++; console.log(`${label} PASS`); };
  try {
    const launch = {headless: true};
    if (engine === webkit && process.env.PW_WEBKIT_EXECUTABLE) launch.executablePath = process.env.PW_WEBKIT_EXECUTABLE;
    if (engine === chromium && process.env.PW_CHANNEL) launch.channel = process.env.PW_CHANNEL;
    browser = await engine.launch(launch);
    const page = await browser.newPage({viewport: {width: 1440, height: 1000}});
    const errors = []; page.on('pageerror', e => errors.push(e.message));
    await page.addInitScript(fixed => { window.__menuNow = fixed; Date.now = () => window.__menuNow; }, now);
    await page.goto(`http://127.0.0.1:${server.address().port}/console`);
    await page.waitForFunction(() => tempGroupSnapshot.length === 6 && agentListSnapshot.length === 5);
    // The existing management workspace is lazy: create it before taking the
    // neighbor baseline, then return to the five Agent panes below.
    await page.evaluate(() => openGroupWorkspace());
    await page.evaluate(peers => peers.forEach(n => openTab(n)), names);
    await page.waitForFunction(() => document.querySelectorAll('#panes iframe').length === 5 &&
      [...document.querySelectorAll('#panes iframe')].every(f => f.contentDocument?.querySelector('#draft')));
    await page.evaluate(peers => {
      window.__menuNeighbors = peers.map(name => {
        const e = tabs.get(name); e.pane.contentDocument.querySelector('#draft').value = '合成草稿 ' + name;
        return {name, tab: e.tab, pane: e.pane, doc: e.pane.contentDocument, src: e.pane.src, selected: e.tab.classList.contains('on')};
      });
    }, names);
    const neighbors = async (selection = true) => {
      const stable = await page.evaluate(selection => window.__menuNeighbors.map(old => {
        const e = tabs.get(old.name);
        return !!e && e.tab === old.tab && e.pane === old.pane && e.pane.contentDocument === old.doc && e.pane.src === old.src &&
          e.pane.contentDocument.querySelector('#draft').value === '合成草稿 ' + old.name &&
          (!selection || e.tab.classList.contains('on') === old.selected);
      }), selection);
      assert.deepStrictEqual(stable, [true, true, true, true, true], 'HG_NEIGHBORS five iframe/tab/src/doc/draft/selection must be unchanged');
    };
    const codes = () => page.locator('#tempGroupsList .temp-group-item').evaluateAll(nodes => nodes.map(n => n.dataset.agCode));
    const refresh = () => page.evaluate(() => refreshTempGroups());
    await check('HG01 mixed-hidden-active-order', async () => {
      assert.deepStrictEqual(await codes(), ['AG4', 'AG5', 'AG6'], 'HG01 MENU_INACTIVE_VISIBLE: dissolved/expired/exact-boundary groups must not appear');
      assert.strictEqual(await page.locator('#tempGroups').isVisible(), true);
      assert((await page.locator('#tempGroupsList').innerText()).includes(active.external_display_label), 'active label unchanged');
      assert.strictEqual(await page.locator('#tempGroupItems .temp-group-row').count(), 6, 'management history retains all six groups');
      await neighbors(); assert.strictEqual(posts.length, 0);
    });
    await check('HG02 all-inactive-hidden-history-retained', async () => {
      groups = [dissolved, expired, boundary]; await refresh();
      assert.deepStrictEqual(await codes(), [], 'HG02 no inactive menu buttons');
      assert.strictEqual(await page.locator('#tempGroups').isVisible(), false, 'no active groups hides sidebar section');
      assert.strictEqual(await page.locator('#tempGroupItems .temp-group-row').count(), 3, 'history remains available in group workspace');
      assert.strictEqual(await page.evaluate(() => tempGroupSnapshot.length), 3, 'snapshot must not be filtered in place');
      await neighbors(); assert.strictEqual(posts.length, 0);
    });
    await check('HG03 clock-crosses-deadline-without-server-dissolve', async () => {
      groups = [group('AG7', {expires_at: iso(now + 1)})]; await refresh(); assert.deepStrictEqual(await codes(), ['AG7']);
      const reads = listReads;
      await page.evaluate(fixed => { window.__menuNow = fixed + 1; renderTempGroups(); }, now);
      assert.deepStrictEqual(await codes(), [], 'HG03 client expiry at exact boundary hides menu before server dissolved_at');
      assert.strictEqual(listReads, reads, 'local render must not need another request');
      assert.strictEqual(await page.evaluate(() => tempGroupSnapshot[0].dissolved_at), null);
      await neighbors();
    });
    await check('HG04 valid-list-survives-read-failure', async () => {
      groups = [active]; await refresh(); assert.deepStrictEqual(await codes(), ['AG4']);
      listStatus = 503; await refresh(); listStatus = 200;
      assert.deepStrictEqual(await codes(), ['AG4'], 'valid last successful list remains after read failure');
      await neighbors(); assert.strictEqual(posts.length, 0);
    });
    await check('HG05 owner-dissolve-refresh-hides-kept-history', async () => {
      await page.locator('#tempGroupsList .temp-group-item').click();
      await page.waitForFunction(() => document.querySelectorAll('#tempGroupMembers .temp-group-member').length === 2);
      await page.evaluate(() => { window.confirm = () => true; });
      await page.locator('#tempGroupDissolve').click();
      await page.waitForFunction(() => document.getElementById('tempGroupFeedback').textContent.includes('解散成功'));
      assert.deepStrictEqual(await codes(), [], 'HG05 successful dissolve hides menu even when server retains historical row');
      assert.strictEqual(await page.locator('#tempGroupItems .temp-group-row').count(), 1);
      assert.strictEqual(await page.evaluate(() => tempGroupSnapshot.length), 1);
      assert.deepStrictEqual(posts, [{path: '/api/console/temp-groups/AG4/dissolve', body: {expected_expires_at: active.expires_at, reason: 'owner'}}]);
      await neighbors(false); // Explicit opening of the group workspace changes selection, not iframe state.
    });
    assert.deepStrictEqual(errors, [], 'no page errors');
    console.log(JSON.stringify({engine: engine.name(), browserVersion: browser.version(), mutation, replacements, passed, neighbors: 5, posts: posts.length}));
  } finally {
    if (browser) await browser.close();
    for (const s of sockets) s.destroy();
    await new Promise(resolve => server.close(resolve));
  }
})().catch(error => { console.error(error.stack || error); process.exitCode = 1; });

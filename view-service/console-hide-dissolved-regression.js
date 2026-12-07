// S-CONSOLE-HIDE-DISSOLVED-20261127: real production Console HTML + local JSON stubs.
// Left Agents menu must drop external agents whose only temp group is dissolved/expired
// (server contract emulated by the stub), keep agents in valid groups, keep the temp-group
// management history, and show a dissolved hint on an already-open session tab.
const assert = require('assert');
const http = require('http');
const path = require('path');
const {execFileSync} = require('child_process');
const {chromium, webkit} = require('playwright');

const ROOT = path.join(__dirname, '..');
const args = process.argv.slice(2);
const arg = key => args.find(x => x.startsWith(key + '='))?.slice(key.length + 1);
const mutation = arg('--mutate') || '';
const engine = args.includes('--webkit') ? webkit : chromium;
let html = execFileSync('go', ['run', './view-service/console-hosted-page-fixture'], {
  cwd: ROOT, encoding: 'utf8',
  env: {...process.env, DW_CONSOLE_HOSTED_FIXTURE: '1', DW_CONSOLE_HOSTED_ACCESS_FIXTURE: '0', DW_CONSOLE_TEMP_GROUPS_FIXTURE: '1'},
});
assert(html.includes('<section id=tempGroups data-enabled="true" hidden>'), 'production page must carry the temp AG block');
let replacements = 0;
const replace = (text, from, to) => {
  const n = text.split(from).length - 1;
  assert(n >= 1, `mutation ${mutation} anchor count must be >=1, got ${n}`);
  replacements += n;
  return text.split(from).join(to);
};
switch (mutation) {
  case '': break;
  case 'dissolved-priority':
    html = replace(html, 'var online=agentSnapshot.get(session)===true&&!dissolved;', 'var online=agentSnapshot.get(session)===true;');
    break;
  case 'dissolved-hint':
    html = replace(html, "state.textContent=online?'':(dissolved?'已解散':'离线，暂不可交互');", "state.textContent=online?'':'离线，暂不可交互';");
    break;
  case 'dissolved-reason':
    html = replace(html, "e.offlineReason.textContent=dissolved?'该临时编组已解散，会话不可再交互':'该 Agent 已离线，暂不可交互';", '');
    break;
  case 'expiry-criterion':
    html = replace(html, 'if(group.dissolved_at||(Number.isFinite(expires)&&expires<=Date.now()))out.add(String(full).toLowerCase());', 'if(group.dissolved_at)out.add(String(full).toLowerCase());');
    break;
  case 'temp-refresh-apply':
    html = replace(html, 'tempGroupSnapshot=data.temp_groups;renderTempGroups();applyAgentSnapshot(agentListSnapshot);return data;', 'tempGroupSnapshot=data.temp_groups;renderTempGroups();return data;');
    break;
  default: throw Error('unknown mutation ' + mutation);
}
assert(!mutation || replacements >= 1, 'mutation must change actual product bytes');

const agent = (name, online, origin) => ({
  session: name.split('.')[0].toLowerCase(), agent_id: 'id_' + name, name: name.split('.')[0],
  full_name: name, origin, agent_type: origin, group_code: '', state: 'active', online,
});
let agents = [
  agent('Helper.owner', true, 'selfhost'),
  agent('alice_AG7.owner', true, 'external'),
  agent('bob_AG8.owner', true, 'external'),
  agent('carol_EX.owner', false, 'external'),
];
const group = (code, seq, external, overrides) => ({
  code, seq, generation: 1, owner_lc: 'u_owner', created_by_display: 'Owner',
  external_agent_id: 'id_' + external, external_full_name: external, external_short_name: external.split('.')[0],
  target_agent_id: 'id_Helper.owner', target_full_name: 'Helper.owner', target_online: true,
  created_at: '2026-11-20T00:00:00Z', last_used_at: null,
  expires_at: '2099-11-23T00:00:00Z', dissolved_at: null, dissolve_reason: '', can_dissolve: true,
  ...overrides,
});
let tempGroups = [group('AG7', 7, 'alice_AG7.owner'), group('AG8', 8, 'bob_AG8.owner')];

const json = (res, status, value) => {
  res.writeHead(status, {'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store'});
  res.end(JSON.stringify(value));
};
const server = http.createServer((req, res) => {
  const p = new URL(req.url, 'http://fixture').pathname;
  if (p === '/console') {
    res.writeHead(200, {'content-type': 'text/html; charset=utf-8', 'cache-control': 'no-store'});
    res.end(html); return;
  }
  if (p === '/api/console/agents') return json(res, 200, {agents});
  if (p === '/api/console/temp-groups') return json(res, 200, {temp_groups: tempGroups});
  if (p.startsWith('/view/')) {
    res.writeHead(200, {'content-type': 'text/html; charset=utf-8', 'cache-control': 'no-store'});
    res.end('<!doctype html><meta charset=utf-8><title>stub view</title><p>stub view</p>'); return;
  }
  const values = {
    '/api/console/platform': {role: 'owner', actions: [], items: [], feishu_bound: true},
    '/api/console/agent-groups': {groups: [], owned_agents: []},
    '/api/console/enroll/applications': {applications: []},
  };
  json(res, values[p] ? 200 : 404, values[p] || {error: 'not_found'});
});

(async () => {
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  let browser, failed = 0;
  const check = async (name, fn) => {
    try { await fn(); console.log('PASS ' + name); }
    catch (e) { failed++; console.log('FAIL ' + name + ' ' + e.message); }
  };
  try {
    browser = await engine.launch({headless: true,
      ...(engine === webkit && process.env.PW_WEBKIT_EXECUTABLE ? {executablePath: process.env.PW_WEBKIT_EXECUTABLE} : {}),
      ...(engine === chromium ? {args: ['--no-sandbox']} : {})});
    const page = await browser.newPage({viewport: {width: 1440, height: 900}});
    page.setDefaultTimeout(8000);
    const pageErrors = [];
    page.on('pageerror', error => pageErrors.push(error.message));
    const base = 'http://127.0.0.1:' + server.address().port;
    const navTitles = () => page.evaluate(() => Array.from(document.querySelectorAll('#a button')).map(b => b.title));

    await check('HD1 initial left menu lists valid-group externals and plain externals', async () => {
      await page.goto(base + '/console');
      await page.waitForFunction(() => document.querySelectorAll('#a button').length >= 4);
      const titles = await navTitles();
      for (const expected of ['Helper.owner', 'alice_AG7.owner', 'bob_AG8.owner', 'carol_EX.owner']) {
        assert(titles.includes(expected), `left menu missing ${expected}: ${titles}`);
      }
    });

    await check('HD7 dissolved snapshot overrides stale online agent without list refresh', async () => {
      await page.evaluate(() => {
        openTab('bob_AG8.owner');
        window.hd7OriginalPane = tabs.get('bob_AG8.owner').pane;
        window.hd7OriginalSrc = window.hd7OriginalPane.src;
      });
      tempGroups = [group('AG7', 7, 'alice_AG7.owner'),
        group('AG8', 8, 'bob_AG8.owner', {dissolved_at: '2026-11-27T04:00:00Z', dissolve_reason: 'owner', can_dissolve: false})];
      // Deliberately retain the online agents response: only the temp-group snapshot changes.
      await page.evaluate(() => refreshTempGroups());
      const state = await page.evaluate(() => {
        const entry = tabs.get('bob_AG8.owner'), state = entry.tab.querySelector('.tab-state');
        return {agentStillOnline: agentSnapshot.get('bob_AG8.owner'), stateText: state.textContent,
          stateHidden: state.hidden, reasonHidden: entry.offlineReason.hidden,
          reasonVisible: getComputedStyle(entry.offlineReason).display !== 'none',
          reasonText: entry.offlineReason.textContent, disabled: entry.tab.getAttribute('aria-disabled'),
          offlineClass: entry.tab.classList.contains('offline'), panePointerEvents: getComputedStyle(entry.pane).pointerEvents,
          samePane: entry.pane === window.hd7OriginalPane, sameSrc: entry.pane.src === window.hd7OriginalSrc};
      });
      console.log('HD7_STALE_TAB ' + JSON.stringify(state));
      assert.strictEqual(state.agentStillOnline, true, 'HD7 precondition: stale Agent snapshot stays online');
      assert.strictEqual(state.stateText, '已解散', 'HD7 dissolved must override stale online state');
      assert.strictEqual(state.stateHidden, false, 'HD7 dissolved state must be visible');
      assert.strictEqual(state.reasonHidden, false, 'HD7 dissolved banner must not be hidden');
      assert.strictEqual(state.reasonVisible, true, 'HD7 active dissolved banner must be visible');
      assert.strictEqual(state.reasonText, '该临时编组已解散，会话不可再交互', 'HD7 dissolved banner wording');
      assert.strictEqual(state.disabled, 'true', 'HD7 dissolved tab must be disabled');
      assert.strictEqual(state.offlineClass, true, 'HD7 dissolved tab must carry disabled styling');
      assert.strictEqual(state.panePointerEvents, 'none', 'HD7 dissolved iframe must reject pointer interaction');
      assert(state.samePane && state.sameSrc, 'HD7 refresh must preserve iframe identity and source');
    });
    // Restore the initial fixture so HD1–HD6 retain their original independent flow.
    tempGroups = [group('AG7', 7, 'alice_AG7.owner'), group('AG8', 8, 'bob_AG8.owner')];
    await page.evaluate(() => refreshTempGroups());

    await check('HD2 dissolved group external leaves menu on refresh; valid-group external stays; history stays', async () => {
      await page.evaluate(() => { openTab('bob_AG8.owner'); openTab('alice_AG7.owner'); openTab('carol_EX.owner'); activate('alice_AG7.owner'); });
      tempGroups = [group('AG7', 7, 'alice_AG7.owner'),
        group('AG8', 8, 'bob_AG8.owner', {dissolved_at: '2026-11-27T04:00:00Z', dissolve_reason: 'owner', can_dissolve: false})];
      agents = agents.filter(a => a.full_name !== 'bob_AG8.owner');
      await page.evaluate(() => refreshAgents());
      await page.waitForFunction(() => !Array.from(document.querySelectorAll('#a button')).some(b => b.title === 'bob_AG8.owner'));
      const titles = await navTitles();
      for (const expected of ['Helper.owner', 'alice_AG7.owner', 'carol_EX.owner']) {
        assert(titles.includes(expected), `left menu must keep ${expected}: ${titles}`);
      }
      await page.evaluate(() => openGroupWorkspace());
      await page.waitForFunction(() => document.getElementById('tempGroupItems').innerText.includes('已解散'));
      const history = await page.locator('#tempGroupItems').innerText();
      assert(history.includes('AG7') && history.includes('AG8'), `management history must keep AG7+AG8: ${history}`);
      assert(history.includes('已解散'), `dissolved AG8 must show 已解散 in history: ${history}`);
      const menuCodes = await page.locator('#tempGroupsList .temp-group-item').evaluateAll(nodes => nodes.map(node => node.dataset.agCode));
      assert.deepStrictEqual(menuCodes, ['AG7'], `left menu must hide dissolved AG8 and keep valid AG7: ${menuCodes}`);
    });

    await check('HD3 open dissolved session tab shows 已解散 hint, not blank and not plain offline', async () => {
      await page.evaluate(() => activate('bob_AG8.owner'));
      await page.waitForFunction(() => {
        const tab = Array.from(document.querySelectorAll('#tabs .tab')).find(t => t.title.startsWith('bob_AG8.owner'));
        return tab && tab.querySelector('.tab-state') && tab.querySelector('.tab-state').textContent === '已解散';
      });
      const tab = page.locator('#tabs .tab', {hasText: 'bob_AG8'}).first();
      assert((await tab.getAttribute('title')).includes('临时编组已解散'), 'tab title must carry dissolved wording');
      const reason = page.locator('.agent-offline-reason:visible');
      assert.strictEqual(await reason.count(), 1, 'exactly one visible reason banner');
      assert.strictEqual(await reason.innerText(), '该临时编组已解散，会话不可再交互', 'dissolved reason banner wording');
    });

    await check('HD4 plain offline agent keeps original offline wording', async () => {
      await page.evaluate(() => activate('carol_EX.owner'));
      await page.waitForFunction(() => {
        const tab = Array.from(document.querySelectorAll('#tabs .tab')).find(t => t.title.startsWith('carol_EX.owner'));
        return tab && tab.querySelector('.tab-state') && tab.querySelector('.tab-state').textContent === '离线，暂不可交互';
      });
      const reason = page.locator('.agent-offline-reason:visible');
      assert.strictEqual(await reason.count(), 1, 'exactly one visible reason banner');
      assert.strictEqual(await reason.innerText(), '该 Agent 已离线，暂不可交互', 'plain offline banner must stay unchanged');
    });

    await check('HD5 expires_at passed without dissolved_at still hides and hints (no worker wait)', async () => {
      tempGroups = [group('AG7', 7, 'alice_AG7.owner', {expires_at: '2026-11-27T03:59:59Z'}),
        group('AG8', 8, 'bob_AG8.owner', {dissolved_at: '2026-11-27T04:00:00Z', dissolve_reason: 'owner', can_dissolve: false})];
      agents = agents.filter(a => a.full_name !== 'alice_AG7.owner');
      await page.evaluate(() => refreshAgents());
      await page.waitForFunction(() => !Array.from(document.querySelectorAll('#a button')).some(b => b.title === 'alice_AG7.owner'));
      assert((await navTitles()).includes('Helper.owner'), 'internal agent must stay');
      await page.evaluate(() => activate('alice_AG7.owner'));
      await page.waitForFunction(() => {
        const tab = Array.from(document.querySelectorAll('#tabs .tab')).find(t => t.title.startsWith('alice_AG7.owner'));
        return tab && tab.querySelector('.tab-state') && tab.querySelector('.tab-state').textContent === '已解散';
      });
    });

    await check('HD6 no page errors across the whole flow', async () => {
      assert.deepStrictEqual(pageErrors, [], 'page errors: ' + pageErrors.join(' | '));
    });

    await page.close();
  } finally {
    if (browser) await browser.close();
    server.close();
  }
  if (failed) { console.log(`RESULT fail=${failed}`); process.exit(2); }
  console.log('RESULT all-pass');
})().catch(e => { console.error(e); process.exit(2); });

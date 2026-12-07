// Real production Console HTML; only HTTP dependencies are isolated fixtures.
// Backend cookie/role/PG authorization is independently exercised by Go tests.
const assert = require('assert');
const fs = require('fs');
const path = require('path');
const http = require('http');
const { chromium } = require('playwright');
const source = fs.readFileSync(path.join(__dirname, '..', 'internal/m8/console_auth.go'), 'utf8');
const begin = 'const consolePageHTML = `';
const start = source.indexOf(begin);
const end = source.indexOf('`\n\nfunc (h *Hub) HandleConsoleAgents', start);
assert(start >= 0 && end > start, 'production Console HTML markers missing');
let html = source.slice(start + begin.length, end);
const mutation = process.argv.find(v => v.startsWith('--mutate='))?.slice(9) || '';
const edits = {
  cap: ['box.checked&&consentSelected.size>=64', 'false'],
  escape: ['text.textContent=a.label+', 'text.innerHTML=a.label+'],
  revision: ['expected_revision:consentRevision,agent_ids:', 'expected_revision:0,agent_ids:'],
};
if (mutation) {
  const edit = edits[mutation];
  if (!edit || html.split(edit[0]).length !== 2) { console.error('MUTATION-ANCHOR-INVALID'); process.exit(3); }
  html = html.replace(...edit);
}

let revision = 1;
let selected = ['a0'];
let mode = 'ok';
const writes = [], attempted = [];
const injection = '<img src=x onerror="window.__consentInjected=1">';
const candidates = Array.from({ length: 65 }, (_, i) => ({
  agent_id: `a${i}`, full_name: `Agent${i}.owner`, display_name: i === 0 ? injection : '同名显示',
  state: 'active', agent_type: 'selfhost',
}));
function policy() {
  return { tenant_key: 'tenant_FIXTURE_FAKE_TEST_ONLY', initialized: true, revision, source: 'admin',
    targets: selected.map(id => ({ agent_id: id, full_name: `Agent${id.slice(1)}.owner`, display_name: id === 'a0' ? injection : '同名显示', available: true })) };
}
function json(res, status, data) { res.writeHead(status, { 'Content-Type': 'application/json' }); res.end(JSON.stringify(data)); }
const server = http.createServer(async (req, res) => {
  const url = new URL(req.url, 'http://dw123.ai');
  const admin = /fixture-role=admin/.test(req.headers.cookie || '');
  if (url.pathname === '/console') { res.writeHead(200, { 'Content-Type': 'text/html' }); res.end(html); return; }
  if (url.pathname === '/api/console/platform') {
    json(res, 200, { role: 'management', actions: [], feishu_bound: true, agent_list_admin: admin,
      ...(admin ? { consent_targets_tenant: 'tenant_FIXTURE_FAKE_TEST_ONLY' } : {}),
      items: [{ id: 'platform-admin', title: '平台管理', kind: 'platform-admin', href: '#platform-admin' }] }); return;
  }
  if (url.pathname === '/api/console/platform/users') { json(res, 200, { users: [] }); return; }
  if (url.pathname === '/api/console/platform/agents') {
    json(res, 200, { agents: candidates, next_after: '' }); return;
  }
  if (url.pathname === '/api/console/platform/consent-targets/tenant_FIXTURE_FAKE_TEST_ONLY') {
    if (!admin) { json(res, 403, { error: 'forbidden' }); return; }
    if (mode === 'offline') { json(res, 503, { error: 'consent_targets_store_unavailable', message: '可协作名单暂不可用，请稍后重试' }); return; }
    if (req.method === 'GET') { json(res, 200, { policy: policy(), max_targets: 64 }); return; }
    let raw = '';
    for await (const chunk of req) raw += chunk;
    const body = JSON.parse(raw);
    attempted.push(body);
    if (body.expected_revision !== revision) {
      json(res, 409, { error: 'consent_targets_revision_changed', message: '名单已更新，请刷新后重新选择', detail: 'PRIVATE-SQL-MUST-NOT-RENDER' }); return;
    }
    assert(body.agent_ids.length <= 64, 'fixture received an over-capacity policy');
    selected = body.agent_ids; revision++; writes.push(body);
    json(res, 200, { policy: policy(), max_targets: 64 }); return;
  }
  json(res, 200, url.pathname === '/api/console/agents' ? { agents: [] } : {});
});

async function main() {
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const origin = `http://127.0.0.1:${server.address().port}`;
  const browser = await chromium.launch({ headless: true, args: ['--no-sandbox'] });
  try {
    const context = await browser.newContext();
    await context.addCookies([{ name: 'fixture-role', value: 'admin', url: origin }]);
    const page = await context.newPage(), errors = [];
    page.on('pageerror', e => errors.push(e.message));
    await page.goto(`${origin}/console`);
    await page.locator('[data-item-id="platform-admin"]').click();
    await page.locator('[data-capability="consent-targets"]').click();
    await page.waitForFunction(() => document.getElementById('consentSave')?.disabled === false);
    assert.strictEqual(await page.locator('#consentTargetItems img').count(), 0, 'LIVE_TARGETS_TEXT_MUST_NOT_BECOME_HTML');
    assert.strictEqual(await page.evaluate(() => window.__consentInjected || 0), 0, 'LIVE_TARGETS_LABEL_EXECUTED_SCRIPT');
    await page.locator('input[data-agent-id="a1"]').check();
    await page.locator('#consentReason').fill('回归测试');
    await page.locator('#consentSave').click();
    await page.waitForFunction(() => document.getElementById('consentSave')?.disabled === false);
    assert.strictEqual(attempted.at(-1).expected_revision, 1, 'LIVE_TARGETS_SAVE_OMITTED_DISPLAYED_REVISION');
    assert.deepStrictEqual(writes.at(-1).agent_ids, ['a0', 'a1'], 'LIVE_TARGETS_SAVE_DID_NOT_USE_STABLE_IDS');
    assert(!('tenant_key' in writes.at(-1)), 'browser attempted to manufacture trusted tenant scope');
    assert.match(await page.locator('#consentState').innerText(), /版本 2/);

    revision = 3; selected = ['a2'];
    await page.locator('input[data-agent-id="a3"]').check();
    await page.locator('#consentSave').click();
    await page.waitForFunction(() => document.getElementById('consentFeedback').textContent.includes('名单已更新'));
    assert.strictEqual(writes.length, 1, 'LIVE_TARGETS_STALE_SAVE_OVERWROTE_ADMIN_CHANGE');
    assert(!(await page.locator('#consentFeedback').innerText()).includes('PRIVATE-SQL'), 'raw server details leaked');
    await page.locator('#consentRefresh').click();
    await page.waitForFunction(() => document.getElementById('consentSave')?.disabled === false);
    assert(await page.locator('input[data-agent-id="a2"]').isChecked(), 'refresh failed to load committed policy');
    assert(!(await page.locator('input[data-agent-id="a0"]').isChecked()), 'refresh retained old selection');

    revision = 4; selected = Array.from({ length: 64 }, (_, i) => `a${i}`);
    await page.locator('#consentRefresh').click();
    await page.waitForFunction(() => document.getElementById('consentSave')?.disabled === false);
    await page.locator('input[data-agent-id="a64"]').click();
    assert.strictEqual(await page.locator('input[data-agent-id="a64"]').isChecked(), false, 'LIVE_TARGETS_65TH_SELECTION_WAS_NOT_REFUSED');
    assert.match(await page.locator('#consentFeedback').innerText(), /最多配置64/);
    for (let i = 0; i < 64; i++) await page.locator(`input[data-agent-id="a${i}"]`).uncheck();
    await page.locator('#consentSave').click();
    await page.waitForFunction(() => document.getElementById('consentSave')?.disabled === false);
    assert.deepStrictEqual(writes.at(-1).agent_ids, [], 'LIVE_TARGETS_EMPTY_POLICY_WAS_NOT_EXPLICIT');

    mode = 'offline';
    await page.locator('#consentRefresh').click();
    await page.waitForFunction(() => document.getElementById('consentFeedback').textContent.includes('暂不可用'));
    assert(await page.locator('#consentSave').isDisabled(), 'LIVE_TARGETS_FAILED_LOAD_LEFT_SAVE_ENABLED');
    assert.strictEqual(await page.locator('#consentTargetItems input').count(), 0, 'LIVE_TARGETS_FAILED_LOAD_KEPT_STALE_DIRECTORY');
    mode = 'ok';
    await page.locator('#consentRefresh').click();
    await page.waitForFunction(() => document.getElementById('consentSave')?.disabled === false);
    await context.clearCookies();
    await page.evaluate(() => refreshPlatform());
    assert(await page.locator('#adminConsentTargets').isHidden(), 'non-platform-admin retained live target editor');
    assert.strictEqual(await page.locator('#consentTargetItems input').count(), 0, 'role loss retained private policy DOM');
    assert.strictEqual(await page.evaluate(() => consentSelected.size), 0, 'role loss retained private policy state');
    assert.deepStrictEqual(errors, [], 'Console JavaScript errors');
    console.log('LIVE_TARGETS_BROWSER_OK cases=7 mutation=' + (mutation || 'none'));
  } finally { await browser.close(); }
}
main().then(() => server.close()).catch(error => { console.error(error); server.close(); process.exitCode = 1; });

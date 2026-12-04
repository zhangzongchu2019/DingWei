// S-VIEW-FILE-TREE-B P3-b: trusted platform-admin grant UI over the existing API.
const fs = require('fs'), http = require('http'), assert = require('assert');
const { chromium, webkit } = require('playwright');
const useWebKit = process.argv.includes('--webkit'), engine = useWebKit ? webkit : chromium;
const knife = (process.argv.find(x => x.startsWith('--knife=')) || '').split('=')[1] || '';
const template = fs.readFileSync('internal/m8/console_repotree_admin.html', 'utf8');
let js = fs.readFileSync('internal/m8/console_repotree_admin.js', 'utf8');
if (knife === 'input-closed-set') js = js.replace('if (!value || !validRepo(value.repo_id) ||', 'if (false ||');
if (knife === 'xss') js = js.replace('target.textContent =', 'target.innerHTML =');
if (knife === 'confirm-required') js = js.replace("$('confirmation').hidden = false;", "$('confirmation').hidden = false; commit();");
if (knife === 'failure-success') js = js.replace("    if (!response.ok) throw new Error(data && typeof data.error === 'string' ? data.error : '请求失败（HTTP ' + response.status + '）');", '');
if (knife === 'principal-generation') {
  js = js.replace("$('subjectKind').value === 'principal' ? 0 : Number", "$('subjectKind').value === 'principal' ? 1 : Number");
  js = js.replace("value.subject_kind === 'principal' && value.subject_generation !== 0", 'false');
}
const fixture = template.replace('/*REPO_TREE_ADMIN_SCRIPT*/', js);
let server, browser;
const posts = [];
const malicious = '<img id="repo-grant-xss" src=x onerror=alert(1)>';
let grants = [{repo_id: 'dingwei', subject_kind: 'principal', subject_id: malicious, subject_generation: 0, permission: 'read', granted_by: 'admin', granted_at: '2026-12-04T00:00:00Z', revoked_at: null}];
const send = (res, body, status = 200) => { res.writeHead(status, {'content-type': 'application/json', 'cache-control': 'no-store'}); res.end(JSON.stringify(body)); };
(async () => { try {
  server = http.createServer((req, res) => {
    const u = new URL(req.url, 'http://127.0.0.1');
    if (u.pathname === '/') { res.writeHead(200, {'content-type': 'text/html; charset=utf-8'}); return res.end(fixture); }
    if (u.pathname !== '/api/console/repo-grants') return send(res, {error: 'not found'}, 404);
    if (req.method === 'GET') return send(res, {grants});
    if (req.method === 'POST') {
      let raw = ''; req.on('data', c => { raw += c; }); req.on('end', () => {
        const body = JSON.parse(raw); posts.push({body, query: u.search, contentType: req.headers['content-type']});
        if (body.subject_id === 'fail') return send(res, {error: 'ERR_REPO_CONFLICT'}, 409);
        if (body.operation === 'grant') grants.push({...body, permission: 'read', granted_by: 'admin', granted_at: '2026-12-04T00:00:00Z', revoked_at: null});
        if (body.operation === 'revoke') { const found = grants.find(g => g.repo_id === body.repo_id && g.subject_kind === body.subject_kind && g.subject_id === body.subject_id && g.subject_generation === body.subject_generation); if (found) found.revoked_at = '2026-12-04T01:00:00Z'; }
        return send(res, {ok: true});
      }); return;
    }
    return send(res, {error: 'method'}, 405);
  });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const options = {headless: true}; if (process.env.PW_CHANNEL) options.channel = process.env.PW_CHANNEL; if (useWebKit && process.env.PW_WEBKIT_EXECUTABLE) options.executablePath = process.env.PW_WEBKIT_EXECUTABLE;
  browser = await engine.launch(options); const page = await browser.newPage(); const errors = []; page.on('pageerror', e => errors.push(e.message));
  await page.goto('http://127.0.0.1:' + server.address().port);
  await page.fill('#repo', 'dingwei'); await page.click('#query'); await page.waitForSelector('#grants tr');
  assert.strictEqual(await page.locator('#repo-grant-xss').count(), 0, 'P3_ADMIN_TEXT_MUST_NOT_BE_HTML');
  assert((await page.locator('#grants').textContent()).includes(malicious), 'grant text escaped and visible');
  await page.fill('#repo', 'bad repo'); await page.fill('#subjectID', 'new-user'); await page.click('#prepareGrant');
  assert.strictEqual(await page.locator('#confirmation').isVisible(), false, 'P3_ADMIN_INVALID_INPUT_NO_CONFIRM');
  assert.strictEqual(posts.length, 0, 'P3_ADMIN_INVALID_INPUT_POST_COUNT');
  await page.fill('#repo', 'dingwei');
  await page.fill('#subjectID', 'new-user'); await page.click('#prepareGrant');
  await page.waitForTimeout(100);
  assert.strictEqual(posts.length, 0, 'P3_ADMIN_UNCONFIRMED_POST_COUNT');
  await page.locator('#confirmation').waitFor({state: 'visible'});
  assert.strictEqual(await page.locator('#subjectGeneration').inputValue(), '0', 'principal generation fixed zero');
  await page.click('#confirm'); await page.waitForFunction(() => document.getElementById('notice').textContent.includes('授予请求已完成'));
  assert.strictEqual(posts.length, 1, 'grant POST count');
  assert.strictEqual(posts[0].body.subject_generation, 0, 'P3_ADMIN_PRINCIPAL_GENERATION_ZERO');
  assert.strictEqual(posts[0].body.operation, 'grant', 'grant operation'); assert.match(posts[0].body.request_id, /^[a-f0-9]{32}$/, 'request id');
  assert.strictEqual(posts[0].query, '', 'POST must not have query'); assert.strictEqual(posts[0].contentType, 'application/json', 'POST JSON content type');

  await page.selectOption('#subjectKind', 'group'); await page.fill('#subjectID', 'AG1'); await page.fill('#subjectGeneration', '7');
  assert.strictEqual(await page.locator('#subjectGeneration').isDisabled(), false, 'group generation must be explicit');
  await page.click('#prepareGrant'); await page.locator('#confirmation').waitFor({state: 'visible'}); await page.click('#confirm');
  await page.waitForFunction(() => document.getElementById('notice').textContent.includes('授予请求已完成'));
  assert.strictEqual(posts.length, 2, 'group grant POST count'); assert.strictEqual(posts[1].body.subject_generation, 7, 'P3_ADMIN_GROUP_GENERATION_EXPLICIT');
  await page.selectOption('#subjectKind', 'principal'); assert.strictEqual(await page.locator('#subjectGeneration').inputValue(), '0', 'principal generation reset');

  await page.fill('#subjectID', 'fail'); await page.click('#prepareGrant'); await page.locator('#confirmation').waitFor({state: 'visible'}); await page.click('#confirm');
  await page.waitForFunction(() => document.getElementById('notice').textContent.includes('ERR_REPO_CONFLICT') || document.getElementById('notice').textContent.includes('授予请求已完成'));
  assert((await page.locator('#notice').textContent()).includes('ERR_REPO_CONFLICT'), 'P3_ADMIN_FAILURE_MUST_NOT_REPORT_SUCCESS');
  assert(!(await page.locator('#notice').textContent()).includes('已完成'), 'failed grant reported completion');

  await page.fill('#subjectID', 'new-user'); await page.click('#query'); await page.waitForSelector('#grants tr');
  const beforeRevoke = posts.length; await page.locator('#grants button').first().click(); await page.locator('#confirmation').waitFor({state: 'visible'}); await page.click('#confirm');
  await page.waitForFunction(() => document.getElementById('notice').textContent.includes('撤销请求已完成'));
  assert.strictEqual(posts.length, beforeRevoke + 1, 'revoke POST count'); assert.strictEqual(posts.at(-1).body.operation, 'revoke', 'revoke operation');
  assert.strictEqual(posts.at(-1).body.subject_id, malicious, 'revoke exact listed subject'); assert.strictEqual(posts.at(-1).body.subject_generation, 0, 'revoke exact listed generation');
  assert.deepStrictEqual(errors, [], 'browser page errors');
  console.log(JSON.stringify({engine: useWebKit ? 'webkit' : 'chromium', version: browser.version(), knife, posts: posts.length, unconfirmed_posts: 0, xss_nodes: 0, result: 'PASS'}));
} finally { if (browser) await browser.close(); if (server) await new Promise(resolve => server.close(resolve)); } })().catch(e => { console.error(e); process.exit(1); });

const http = require('http');
const path = require('path');
const {execFileSync} = require('child_process');
const {chromium} = require('playwright');
const ROOT = process.argv[2];
let html = execFileSync('go', ['run', './view-service/console-hosted-page-fixture'], {
  cwd: ROOT, encoding: 'utf8',
  env: {...process.env, DW_CONSOLE_HOSTED_FIXTURE: '1', DW_CONSOLE_HOSTED_ACCESS_FIXTURE: '0', DW_CONSOLE_TEMP_GROUPS_FIXTURE: '1'},
});
const agent = (name, online, origin) => ({session: name.split('.')[0].toLowerCase(), agent_id: 'id_' + name, name: name.split('.')[0], full_name: name, origin, agent_type: origin, group_code: '', state: 'active', online});
let agents = [agent('Helper.owner', true, 'selfhost'), agent('alice_AG7.owner', true, 'external'), agent('bob_AG8.owner', true, 'external'), agent('carol_EX.owner', false, 'external')];
const group = (code, seq, external, overrides) => ({code, seq, generation: 1, owner_lc: 'u_owner', created_by_display: 'Owner', external_agent_id: 'id_' + external, external_full_name: external, external_short_name: external.split('.')[0], target_agent_id: 'id_Helper.owner', target_full_name: 'Helper.owner', target_online: true, created_at: '2026-11-20T00:00:00Z', last_used_at: null, expires_at: '2099-11-23T00:00:00Z', dissolved_at: null, dissolve_reason: '', can_dissolve: true, ...overrides});
let tempGroups = [group('AG7', 7, 'alice_AG7.owner'), group('AG8', 8, 'bob_AG8.owner')];
const json = (res, status, value) => {res.writeHead(status, {'content-type': 'application/json; charset=utf-8', 'cache-control': 'no-store'}); res.end(JSON.stringify(value));};
const server = http.createServer((req, res) => {
  const p = new URL(req.url, 'http://fixture').pathname;
  if (p === '/console') {res.writeHead(200, {'content-type': 'text/html; charset=utf-8', 'cache-control': 'no-store'}); res.end(html); return;}
  if (p === '/api/console/agents') return json(res, 200, {agents});
  if (p === '/api/console/temp-groups') return json(res, 200, {temp_groups: tempGroups});
  if (p.startsWith('/view/')) {res.writeHead(200, {'content-type': 'text/html'}); res.end('<!doctype html><meta charset=utf-8><title>stub view</title><p>stub view</p>'); return;}
  const values = {'/api/console/platform': {role: 'owner', actions: [], items: [], feishu_bound: true}, '/api/console/agent-groups': {groups: [], owned_agents: []}, '/api/console/enroll/applications': {applications: []}};
  json(res, values[p] ? 200 : 404, values[p] || {error: 'not_found'});
});
(async () => {
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const browser = await chromium.launch({headless: true, args: ['--no-sandbox']});
  const page = await browser.newPage({viewport: {width: 1440, height: 900}});
  const base = 'http://127.0.0.1:' + server.address().port;
  await page.goto(base + '/console');
  await page.waitForFunction(() => document.querySelectorAll('#a button').length >= 4);
  await page.evaluate(() => {openTab('bob_AG8.owner'); openTab('alice_AG7.owner'); openTab('carol_EX.owner'); activate('alice_AG7.owner');});
  tempGroups = [group('AG7', 7, 'alice_AG7.owner'), group('AG8', 8, 'bob_AG8.owner', {dissolved_at: '2026-11-27T04:00:00Z', dissolve_reason: 'owner', can_dissolve: false})];
  agents = agents.filter(a => a.full_name !== 'bob_AG8.owner');
  await page.evaluate(() => refreshAgents());
  await page.waitForFunction(() => !Array.from(document.querySelectorAll('#a button')).some(b => b.title === 'bob_AG8.owner'));
  console.log('PROBE line161 OK: bob left #a menu');
  await page.evaluate(() => refreshTempGroups()); await page.evaluate(() => { if (typeof openGroupWorkspace === "function") openGroupWorkspace(); });
  await new Promise(r => setTimeout(r, 500));
  const state = await page.evaluate(() => ({
    navListText: document.getElementById('tempGroupsList').innerText,
    navHasDissolved: document.getElementById('tempGroupsList').innerText.includes('已解散'),
    navHasAG8: document.getElementById('tempGroupsList').innerText.includes('AG8'),
    workspaceRows: Array.from(document.querySelectorAll('#tempGroupItems .temp-group-row')).map(r => r.dataset.agCode),
    workspaceText: (document.getElementById('tempGroupItems')||{}).innerText || '',
  }));
  console.log('PROBE_STATE ' + JSON.stringify(state, null, 1));
  await browser.close(); server.close();
})().catch(e => {console.error('PROBE_ERR', e.message); process.exit(1);});

const assertModule = require('assert');
let assertionCount = 0;
const assert = new Proxy(assertModule, {
  apply(target, thisArg, args) { assertionCount += 1; return Reflect.apply(target, thisArg, args); },
  get(target, prop, receiver) {
    const value = Reflect.get(target, prop, receiver);
    return typeof value === 'function' ? (...args) => { assertionCount += 1; return value.apply(target, args); } : value;
  },
});
const MIN_ASSERTIONS = 86;
const fs = require('fs');
const http = require('http');
const path = require('path');
const { chromium } = require('playwright');

const mutation = (process.argv.find((arg) => arg.startsWith('--mutate=')) || '').slice(9);
const allowedMutations = new Set([
  '', 'k1-hide-task-panel', 'k1-drop-initial-load',
  'k2-drop-status-column', 'k2-drop-task-table',
  'k3-break-next-page', 'k3-drop-next-load',
  'k4-break-acceptance', 'k4-drop-acceptance-call',
  'k5-invent-placeholder', 'k5-drop-empty-normalizer',
  'k6-break-toggle', 'k6-drop-toggle-handler',
  'k9-no-persist', 'k9-swap-assignees',
  'k10-include-offline', 'k10-drop-online-options',
  'k11-clear-offline', 'k11-drop-offline-dot',
  'k-status-invent-value', 'k-status-drop-empty-call',
  'theme-drop-receiver', 'clarify-drop-retention', 'cancel-drop-hint',
]);
if (!allowedMutations.has(mutation)) throw new Error(`unknown mutation: ${mutation}`);

function rawGoString(file, name) {
  const source = fs.readFileSync(file, 'utf8');
  const start = `const ${name} = \``;
  const from = source.indexOf(start);
  if (from < 0) throw new Error(`${name} not found`);
  const bodyStart = from + start.length;
  const end = source.indexOf('`\n', bodyStart);
  if (end < 0) throw new Error(`${name} end not found`);
  return source.slice(bodyStart, end);
}

const root = path.join(__dirname, '..');
let shell = rawGoString(path.join(root, 'internal/m8/console_auth.go'), 'consolePageHTML')
  .replace('{{CONSOLE_VERSION}}', 'test').replace('{{CONSOLE_COMMIT}}', 'test').replace('{{CONSOLE_VERSION_TEXT}}', 'test');
let board = rawGoString(path.join(root, 'internal/m8/console_task_board_page.go'), 'consoleTaskBoardPageHTML');

const boardMutations = new Map([
  ['k1-hide-task-panel', ['<section id=task-panel class=panel>', '<section id=task-panel class=panel hidden>']],
  ['k1-drop-initial-load', ["parent.postMessage({protocol:'dw-task-board/v1',type:'ready',instance:boardInstance},location.origin)", "parent.postMessage({protocol:'dw-task-board/v1',type:'not-ready',instance:boardInstance},location.origin)"]],
  ['k2-drop-status-column', ['<th>状态</th><th>验收标准</th>', '<th>验收标准</th>']],
  ['k2-drop-task-table', ['<table id=task-table>', '<div id=task-table>']],
  ['k3-break-next-page', ['function(){specPage++}', 'function(){specPage+=0}']],
  ['k3-drop-next-load', ['boardChangeSelection(function(){specPage++})', 'specPage++']],
  ['k4-break-acceptance', ['if(id)ids.push(id)', 'if(false)ids.push(id)']],
  ['k4-drop-acceptance-call', ['acceptance=acceptanceDisplay(task.acceptance_json)', "acceptance={label:'',title:''}"]],
  ['k5-invent-placeholder', ["td.textContent=task[nameKey]||''", "td.textContent=task[nameKey]||'未知人员'"]],
  ['k5-drop-empty-normalizer', ["td.textContent=task[nameKey]||''", "td.textContent=task[nameKey]||'undefined'"]],
  ['k6-break-toggle', ["selectedSpec=selectedSpec===spec.id?'':spec.id", 'selectedSpec=spec.id']],
  ['k6-drop-toggle-handler', ["tr.onclick=function(){boardChangeSelection(function(){selectedSpec=selectedSpec===spec.id?'':spec.id;taskPage=1})}", 'tr.onclick=null']],
  ['k11-drop-offline-dot', ['td.append(dot)', '']],
  ['k-status-invent-value', ["String(task.passed_cases||0)+'/'+String(task.total_cases||1)", "'0/0'"]],
  ['k-status-drop-empty-call', ["String(task.passed_cases||0)+'/'+String(task.total_cases||1)", "''"]],
  ['theme-drop-receiver', ['dwTaskInitTheme();', '']],
  ['cancel-drop-hint', ["document.getElementById('blocker-status').textContent='取消阻塞前请填写真实证据引用（Git坐标、材料或授权记录）'", 'void 0']],
  ['clarify-drop-retention', ['clarificationSummaries.set(box.dataset.clarificationKey,box)', 'void box']],
]);
for (const [name, [needle]] of boardMutations) assert.ok(board.includes(needle), `stale mutation probe ${name}`);
if (boardMutations.has(mutation)) {
  const [needle, replacement] = boardMutations.get(mutation);
  board = board.replace(needle, replacement);
}

const specs = Array.from({ length: 9 }, (_, i) => ({ id: `spec-${i + 1}`, title: `Spec ${i + 1}`, state: 'final' }));
const tasks = Array.from({ length: 21 }, (_, i) => ({
  proposal_id: `task-${i + 1}`, spec_id: 'spec-1', revision: 1, title: `Task ${i + 1}`, content: `Task text ${i + 1}`,
  acceptance_json: JSON.stringify([{ id: `A${i + 1}`, text: `Acceptance ${i + 1}` }]), status: 'planned', review_id: `manual:task-${i + 1}`,
}));
Object.assign(tasks[0], { status: 'in_progress', started_at: '2026-10-14T01:02:03Z', planned_finish_at: '2026-10-15T04:05:06Z', blocker: 'blocked-by-db', resource_coordination: 'need-test-pg' });
tasks[1].status = 'blocked';
const agents = [
  { id: 'agent-dev', session_name: 'developer-session' },
  { id: 'agent-review', session_name: 'reviewer-session' },
  { id: 'agent-offline', session_name: 'offline-session' },
];
let developerOnline = true;
const reads = { board: 0, questions: 0, clarifications: 0 };
const blocker = { id: 'blk:12345678abcdef00', where: '测试阻塞', state: 'waiting', mode: 'light', version: 1, expected_input: '真实材料', resume_recheck: [] };
const blockerWrites = [];

async function requestBody(req) {
  const chunks = [];
  for await (const chunk of req) chunks.push(chunk);
  return chunks.length ? JSON.parse(Buffer.concat(chunks)) : {};
}

function sendJSON(res, value) {
  res.writeHead(200, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' });
  res.end(JSON.stringify(value));
}

const server = http.createServer(async (req, res) => {
  const url = new URL(req.url, 'http://fixture');
  if (url.pathname === '/console') { res.writeHead(200, { 'Content-Type': 'text/html' }); res.end(shell); return; }
  if (url.pathname === '/console/tasks') { if (url.searchParams.get('embedded') !== '1') { res.writeHead(302, { Location: '/console?task_manager=1'+(url.searchParams.get('spec_id')?'&spec_id='+encodeURIComponent(url.searchParams.get('spec_id')):'') }); res.end(); return; } res.writeHead(200, { 'Content-Type': 'text/html' }); res.end(board); return; }
  if (url.pathname === '/api/console/platform') {
    // S-R62-CONSOLE-SLIM：任务管理菜单入口已摘；夹具与产品新形状同形（只留 agent-groups）。
    sendJSON(res, { role: 'owner', actions: ['read'], items: [{ id: 'agent-groups', kind: 'agent-groups', title: 'Agent 管理', href: '#agent-groups', status: 'approved' }] }); return;
  }
  if (url.pathname === '/api/console/agents') { sendJSON(res, { agents: [] }); return; }
  if (url.pathname === '/api/console/agent-groups') { sendJSON(res, { owned_agents: [], groups: [] }); return; }
  if (url.pathname === '/fixture/developer-offline' && req.method === 'POST') { developerOnline = false; res.writeHead(204); res.end(); return; }
  if (url.pathname === '/api/console/questions') {
    reads.questions += 1;
    const taskID = url.searchParams.get('task_id');
    sendJSON(res, { questions: [{ id: 'question-' + taskID, title: '解释 ' + taskID }] }); return;
  }
  if (url.pathname.match(/^\/api\/console\/questions\/question-task-\d+\/clarifications$/)) {
    reads.clarifications += 1;
    const taskID = url.pathname.split('/')[4].slice('question-'.length);
    const task = tasks.find((item) => item.proposal_id === taskID);
    sendJSON(res, { context: { revision: task.revision }, posts: [{ floor: 1, role: 'pm', kind: 'supplement', body: '可持续阅读的解释正文 ' + taskID + ' 修订 ' + task.revision }] }); return;
  }
  if (url.pathname === '/fixture/other-task-status' && req.method === 'POST') { tasks[1].status = 'done'; res.writeHead(204); res.end(); return; }
  if (url.pathname === '/fixture/next-revision' && req.method === 'POST') { tasks[0].revision += 1; res.writeHead(204); res.end(); return; }
  if (url.pathname === '/api/console/tasks/task-1/blockers') {
    sendJSON(res, { blockers: [blocker], task_version: 1 }); return;
  }
  if (url.pathname === '/api/console/tasks/task-1/blockers/' + encodeURIComponent(blocker.id) && req.method === 'POST') {
    const body = await requestBody(req); blockerWrites.push(body);
    if (body.operation === 'cancel' && body.evidence_ref.trim()) { blocker.state = 'cancelled'; blocker.version += 1; }
    sendJSON(res, { ok: true }); return;
  }
  const assignment = url.pathname.match(/^\/api\/console\/task-board\/tasks\/(task-\d+)$/);
  if (assignment && req.method === 'PATCH') {
    const body = await requestBody(req), task = tasks.find((item) => item.proposal_id === assignment[1]);
    if (!task) { res.writeHead(404); res.end('not found'); return; }
    if (mutation !== 'k9-no-persist') {
      if (mutation === 'k9-swap-assignees') {
        task.developer_agent_id = body.reviewer_agent_id || '';
        task.reviewer_agent_id = body.developer_agent_id || '';
      } else {
        task.developer_agent_id = body.developer_agent_id || '';
        task.reviewer_agent_id = body.reviewer_agent_id || '';
      }
    }
    res.writeHead(204); res.end(); return;
  }
  if (url.pathname === '/api/console/task-board') {
    reads.board += 1;
    const specPage = Number(url.searchParams.get('spec_page') || 1);
    const taskPage = Number(url.searchParams.get('task_page') || 1);
    const selected = url.searchParams.get('spec_id') || '';
    if (selected === 'spec-review') {
      res.writeHead(409, { 'Content-Type': 'text/plain; charset=utf-8' });
      res.end('该 spec 尚未审结(当前状态:review),审结后才能进入任务管理'); return;
    }
    const onlineAgents = mutation === 'k10-drop-online-options' ? [] : agents.filter((agent) => agent.id !== 'agent-offline' && (agent.id !== 'agent-dev' || developerOnline));
    if (mutation === 'k10-include-offline') onlineAgents.push(agents[2]);
    const visibleTasks = selected ? tasks.slice((taskPage - 1) * 20, taskPage * 20).map((task) => {
      const item = { ...task };
      item.developer_agent = item.developer_agent_id === 'agent-dev' ? 'developer-session' : '';
      item.reviewer_agent = item.reviewer_agent_id === 'agent-review' ? 'reviewer-session' : '';
      item.developer_online = item.developer_agent_id === 'agent-dev' && developerOnline;
      item.reviewer_online = item.reviewer_agent_id === 'agent-review';
      if (mutation === 'k11-clear-offline' && !item.developer_online) { item.developer_agent_id = ''; item.developer_agent = ''; }
      return item;
    }) : [];
    sendJSON(res, {
      specs: specs.slice((specPage - 1) * 8, specPage * 8), spec_page: specPage, spec_page_size: 8, spec_total_pages: 2,
      questions_available: true, tasks: visibleTasks, active_tasks: tasks.filter((task) => task.status === 'in_progress' || task.status === 'blocked'), agents: onlineAgents, viewer_key: 'fixture-owner', updated_at: '2026-10-14T00:00:00Z', task_page: taskPage, task_page_size: 20, task_total_pages: selected ? 2 : 1,
    }); return;
  }
  res.writeHead(404); res.end('not found');
});

async function main() {
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  const base = `http://127.0.0.1:${server.address().port}`;
  const browser = await chromium.launch({ channel: process.env.PW_CHANNEL || 'chrome', headless: true });
  const page = await browser.newPage();
  page.setDefaultTimeout(3000);
  // S-R62-CONSOLE-SLIM：菜单不再下发 task-board；改走保留的直连 URL 自动打开路径
  // （console_auth.go 的 ?task_manager=1 ⇒ openTaskBoardWorkspace，派单「直连旧 URL 保持现状」）。
  await page.goto(base + '/console?task_manager=1');
  assert.strictEqual(await page.locator('#platform-items a[data-item-id="task-board"]').count(), 0, '任务管理不得再出现在菜单中');
  const frame = page.frameLocator('iframe[title="任务管理"]');
  assert.match(page.frames().find((candidate) => candidate.url().includes('/console/tasks')).url(), /\/console\/tasks\?embedded=1&board_instance=[0-9a-f]{32}$/, 'A7 embedded task URL remains a task-management page');
  const reloadAndSelect = async () => { const boardFrame = page.frames().find((candidate) => candidate.url().includes('/console/tasks')); await boardFrame.goto(boardFrame.url()); await frame.locator('#spec-list tr').first().waitFor(); await frame.locator('#spec-list tr').first().click(); await frame.locator('#task-list tr').first().waitFor(); };
  await frame.locator('#spec-list tr').first().waitFor();
  assert.strictEqual(await frame.locator('html').evaluate(()=>window.dwTaskThemeChannel!==null),true,'任务管理页公共主题接收器必须已连接');
  await page.evaluate(()=>{const c=new BroadcastChannel('dw-theme');c.postMessage({type:'theme',theme:'light'});c.close();});
  await frame.locator('html[data-theme="light"]').waitFor();
  const lightBackground=await frame.locator('body').evaluate((body)=>getComputedStyle(body).backgroundColor);
  await page.evaluate(()=>{const c=new BroadcastChannel('dw-theme');c.postMessage({type:'theme',theme:'dark'});c.close();});
  await frame.locator('html[data-theme="dark"]').waitFor();
  assert.strictEqual(await frame.locator('html').getAttribute('data-theme'),'dark','任务管理页必须接收公共暗色主题');
  assert.notStrictEqual(await frame.locator('body').evaluate((body)=>getComputedStyle(body).backgroundColor),lightBackground,'任务管理页暗色 computed background 必须真实变化');
  assert.strictEqual(await frame.locator('#spec-list tr').first().evaluate((row) => typeof row.onclick === 'function'), true, 'K6 spec row toggle handler installed');
  assert.strictEqual(await frame.locator('#spec-panel').isVisible(), true, 'K1 spec block visible');
  assert.strictEqual(await frame.locator('#task-panel').isVisible(), true, 'K1 task block visible');
  assert.deepStrictEqual(await frame.locator('#task-table th').allTextContents(), ['任务文本', '研发', '验收', '状态', '验收标准'], 'K2 five exact columns');
  assert.strictEqual(await frame.locator('#spec-list tr').count(), 8, 'K3 spec page size');
  assert.strictEqual(await frame.locator('#spec-page').textContent(), '1 / 2', 'K3 spec second page exists');
  await frame.locator('#spec-list tr').first().click();
  await frame.locator('#task-list tr').first().waitFor();
  assert.strictEqual(await frame.locator('#task-list tr').count(), 20, 'K3 task page size');
  assert.strictEqual(await frame.locator('#task-page').textContent(), '1 / 2', 'K3 task second page exists');
  assert.strictEqual(await frame.locator('#task-list tr').first().locator('td').nth(1).textContent(), '', 'K5 missing developer empty');
  assert.strictEqual(await frame.locator('#task-list tr').first().locator('td').nth(2).textContent(), '', 'K5 missing reviewer empty');
  assert.strictEqual(await frame.locator('#task-list tr').first().locator('td').nth(4).textContent(), 'A1', 'K4 fifth column shows stable acceptance id');
  assert.strictEqual(await frame.locator('#task-list tr').first().locator('td').nth(4).getAttribute('title'), 'A1 Acceptance 1', 'K4 acceptance hover exposes full text');
  assert.strictEqual(await frame.locator('#task-list tr').first().locator('td').nth(3).textContent(), 'in_progress · 0/1', 'K24 status uses produced-or-not fallback and never 0/0');
  assert.deepStrictEqual(await frame.locator('#active-task-list tr').first().locator('td').allTextContents(), ['Task text 1','in_progress','2026-10-14T01:02:03Z','未填写/未知','未填写/未知','2026-10-15T04:05:06Z','blocked-by-db','need-test-pg'], 'A7 active row retains all eight source fields');
  assert.deepStrictEqual(await frame.locator('#active-task-list tr').nth(1).locator('td').allTextContents(), ['Task text 2','blocked','未填写/未知','未填写/未知','未填写/未知','未填写/未知','未填写/未知','未填写/未知'], 'A7 active row renders every absent field as unknown');
  assert.strictEqual((await frame.locator('#task-list').innerText()).includes('未知'), false, 'K5 no invented unknown placeholder in the task breakdown');
  await frame.locator('#task-list tr').first().getByRole('button', { name: '阻塞卡', exact: true }).click();
  const cancelButton = frame.getByRole('button', { name: '按记录取消此阻塞', exact: true });
  await cancelButton.waitFor();
  const writesBeforeCancel = blockerWrites.length;
  await cancelButton.click();
  assert.strictEqual(await frame.locator('#blocker-status').isVisible(), true, '空证据取消必须显示页面提示');
  assert.strictEqual(await frame.locator('#blocker-status').textContent(), '取消阻塞前请填写真实证据引用（Git坐标、材料或授权记录）', '空证据取消必须提示填写真实证据引用');
  assert.strictEqual(blockerWrites.length, writesBeforeCancel, '空证据取消不得发送请求');
  await frame.locator('#blocker-list input').first().fill('INTERNAL_REVIEW_REFERENCE_REMOVED evidence-1');
  await cancelButton.click();
  await cancelButton.waitFor({ state: 'detached' });
  assert.strictEqual(blockerWrites.length, writesBeforeCancel + 1, '填证据取消只发送一次请求');
  assert.match(await frame.locator('#blocker-list').textContent(), /已取消/, '填证据取消后卡显示已取消');
  const stateLabels = {
    waiting: '等新输入', needs_owner: '待分派', ready_to_recheck: '到件重核',
    rechecking: '重核中', resolved: '重核通过（未自动恢复）',
    cancelled: '已取消', needs_reassignment: '指派已变，待转交',
  };
  const stateCards = Object.entries(stateLabels).map(([state], index) => ({
    ...blocker, id: 'blk:' + String(index + 1).padStart(8, '0') + 'abcdef00', state,
  }));
  await frame.locator('#blocker-list').evaluate((_, cards) => renderBlockers(cards), stateCards);
  const renderedLabels = [];
  for (const card of stateCards) {
    const section = frame.locator('#blocker-list section[data-blocker-id="' + card.id + '"]');
    assert.strictEqual(await section.locator('h3').textContent(), '编号 ' + card.id.slice(4, 12) + ' · ' + card.where, '阻塞卡短编号按每张真实ID前八位显示：' + card.state);
    const stateText = await section.locator('p').first().textContent();
    const label = stateText.split('；')[0];
    renderedLabels.push(label);
    assert.strictEqual(label, '状态：' + stateLabels[card.state], '阻塞卡中文状态逐值匹配：' + card.state);
  }
  assert.strictEqual(new Set(renderedLabels).size, stateCards.length, '阻塞卡各状态中文映射必须互不相同');
  await frame.locator('#blocker-list').evaluate((_, card) => renderBlockers([card]), { ...blocker, id: 'qblk:abcdef0123456789' });
  assert.strictEqual(await frame.locator('#blocker-list h3').textContent(), '编号 abcdef01 · ' + blocker.where, '问题关联阻塞卡短编号也须去掉类型前缀');
  await frame.locator('#blocker-close').click();
  // Exercise the real five-second scheduler without freezing board updates.
  const clarification = frame.locator('#task-list tr').first().locator('details');
  await clarification.locator('summary').click();
  await clarification.locator('article p').waitFor();
  const clarificationText = await clarification.locator('div').textContent();
  assert.match(clarificationText, /补充：可持续阅读/, '任务行只读楼层必须显示中文补充类型');
  const beforeRefresh = { ...reads };
  await page.request.post(base + '/fixture/other-task-status');
  await page.waitForTimeout(11000);
  assert.ok(reads.board >= beforeRefresh.board + 2, '解释区展开期间必须完成至少两个自动刷新周期');
  assert.strictEqual(await clarification.evaluate((node) => node.open), true, '解释区展开后两个自动刷新周期仍须保持 open');
  assert.strictEqual(await clarification.locator('div').textContent(), clarificationText, '解释区两个自动刷新周期后内容节点文本不变');
  assert.strictEqual(reads.questions, beforeRefresh.questions, '解释区恢复不得重复请求 questions');
  assert.strictEqual(reads.clarifications, beforeRefresh.clarifications, '解释区恢复不得重复请求 clarifications');
  assert.match(await frame.locator('#task-list tr').nth(1).locator('td').nth(3).textContent(), /^done/, '解释区展开时其他任务行状态仍须自动刷新');
  await clarification.locator('summary').click();
  const beforeClosedRefresh = { ...reads };
  await page.waitForTimeout(5500);
  assert.ok(reads.board > beforeClosedRefresh.board, '解释区收起后仍须自动刷新任务列表');
  assert.strictEqual(await clarification.evaluate((node) => node.open), false, '解释区收起后自动刷新仍须保持收起');
  assert.strictEqual(await clarification.locator('div').textContent(), clarificationText, '解释区收起后刷新仍保留已载内容');
  assert.strictEqual(reads.clarifications, beforeClosedRefresh.clarifications, '解释区收起后刷新不得重复请求 clarifications');
  // A different revision or proposal must never inherit another explanation.
  await page.request.post(base + '/fixture/next-revision');
  await frame.locator('#refresh-tasks').click();
  await clarification.locator('article').waitFor({ state: 'detached' });
  assert.strictEqual(await clarification.evaluate((node) => node.open), false, '解释区新 revision 默认收起');
  assert.strictEqual(await clarification.locator('div').textContent(), '', '解释区新 revision 不沿用旧内容');
  await clarification.locator('summary').click();
  await clarification.locator('article p').waitFor();
  assert.match(await clarification.locator('div').innerText(), /task-1 修订 2/, '解释区新 revision 按当前修订加载');
  assert.strictEqual(await frame.locator('#task-list tr').nth(1).locator('details div').textContent(), '', '解释区不同 proposal 不共享内容');
  await frame.locator('#edit-tasks').click();
  const firstDeveloper = frame.locator('#task-list tr').first().locator('select.developer-agent');
  assert.strictEqual(await firstDeveloper.locator('option[value="agent-dev"]').count(), 1, 'K10 online Agent appears in new assignment options');
  assert.strictEqual(await firstDeveloper.locator('option[value="agent-offline"]').count(), 0, 'K10 offline Agent absent from new assignment options');
  await firstDeveloper.selectOption('agent-dev');
  await frame.locator('#task-list tr').first().locator('select.reviewer-agent').selectOption('agent-review');
  await frame.locator('#finish-tasks').click();
  await frame.locator('#finish-tasks').waitFor({ state: 'hidden' });
  await reloadAndSelect();
  assert.strictEqual(await frame.locator('#task-list tr').first().locator('td').nth(1).textContent(), 'developer-session', 'K9 developer survives refresh');
  assert.strictEqual(await frame.locator('#task-list tr').first().locator('td').nth(2).textContent(), 'reviewer-session', 'K9 reviewer survives refresh');
  await page.request.post(base + '/fixture/developer-offline');
  await reloadAndSelect();
  assert.match(await frame.locator('#task-list tr').first().locator('td').nth(1).textContent(), /developer-session/, 'K11 offline assignment retained');
  assert.strictEqual(await frame.locator('#task-list tr').first().locator('td').nth(1).locator('.offline-dot').count(), 1, 'K11 offline assignment gets grey dot');
  await frame.locator('#task-next').click();
  await frame.locator('#task-page').filter({ hasText: '2 / 2' }).waitFor();
  assert.strictEqual(await frame.locator('#task-list tr').count(), 1, 'K3 task page two');
  await frame.locator('#spec-next').click();
  await page.waitForTimeout(100);
  assert.strictEqual(await frame.locator('#spec-page').textContent(), '2 / 2', 'K3 spec next advances to page two');
  assert.strictEqual(await frame.locator('#spec-list tr').count(), 1, 'K3 spec page two');
  // This fixture redirect only proves that Console consumes task_manager and
  // opens its iframe. TestConsoleTasksCompatibilityRoute owns real Go routing.
  const blocked = await browser.newPage();
  blocked.setDefaultTimeout(3000);
  await blocked.goto(base + '/console/tasks?spec_id=spec-review', { waitUntil: 'domcontentloaded' });
  assert.match(blocked.url(), /\/console\?task_manager=1&spec_id=spec-review$/, 'A7 fixture verifies Console task_manager parameter consumption');
  const blockedFrame = blocked.frameLocator('iframe[title="任务管理"]');
  await blockedFrame.locator('h1').filter({ hasText: '任务管理' }).waitFor();
  assert.strictEqual(await blockedFrame.locator('#active-task-list').count(), 1, 'A7 redirect opens the Console task-management workspace');
  await blocked.close();
  await frame.locator('#spec-prev').click();
  await frame.locator('#task-list tr').first().waitFor();
  await frame.locator('#spec-list tr').first().click();
  await page.waitForTimeout(50);
  assert.strictEqual(await frame.locator('#task-list tr').count(), 0, 'K6 second click collapses task rows');
  assertModule.ok(assertionCount >= MIN_ASSERTIONS, `assertion floor ${MIN_ASSERTIONS} not met: ${assertionCount}`);
  console.log(`console task board: assertions=${assertionCount} floor=${MIN_ASSERTIONS} failed=0 (K13 deferred)`);
  await browser.close();
  await new Promise((resolve) => server.close(resolve));
}

main().catch(async (error) => { console.error(error); server.close(); process.exit(1); });

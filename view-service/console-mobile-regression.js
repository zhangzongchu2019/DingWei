// S-R62-MOBILE 浏览器门：Console 登录页（两形）、工作台主页（菜单＋标签页＋Agent 管理）、
// 会话阅读页在 390×844 与 360×780 可读可操作；1440 宽 PC 外观不变。
// 判据：窄屏 document 横向溢出为 0；菜单抽屉能开合（按钮／遮罩／ESC／选中即关）；
// 标签页横向可滚；两视口能打开一个 Agent 会话并滚动阅读；点击目标≥40px；PC 布局原样。
// 删保护刀：mobile-no-drawer／mobile-tabs-wrap／mobile-input-wide／mobile-no-viewport／
// mobile-session-small-targets。
// M1 追加（S-R62-MOBILE 小活）：抽屉开合改为「语义断言＋有界等待」——开抽屉前先断言
// 按钮可见且 aria-expanded 初值 false，开／合等待上界 3000ms（CSS 过渡 .2s 的 15 倍余量），
// 超时落到判据文案上，mobile-no-drawer 刀不再以 page.waitForFunction 10000ms 超时红。
// M1 基线验证另暴露 waitSessionFrame 既有竞态：iframe 已 attached 但 frame 尚未注册进
// page.frames() 时 find 返回 undefined 直接崩；改为有界轮询（5s 上界，本地导航注册
// 通常 <100ms）＋语义断言，不改 15000ms 时间线等待与任何判据。
// 截图：MOBILE_SHOT_DIR=<目录> 时输出两视口＋1440 PC 各页 PNG（交件证据用）。
const assert = require('assert');
const fs = require('fs');
const http = require('http');
const path = require('path');
const { chromium, webkit, devices } = require('playwright');
const ENGINE = process.argv.includes('--webkit') ? webkit : chromium;
const { agentRecord } = require('./fixture-agents');

const ROOT = path.join(__dirname, '..');
const MUTATION = process.argv.find((arg) => arg.startsWith('--mutate='))?.slice(9) || '';
const allowedMutations = new Set(['', 'mobile-no-drawer', 'mobile-tabs-wrap', 'mobile-input-wide', 'mobile-no-viewport', 'mobile-session-small-targets', 'mobile-drawer-width', 'mobile-drawer-close', 'mobile-drawer-mask','m2-status','m2-theme','m2-disable','m2-header','m2-input-attrs','m2-spacing','m2-viewport','m2-toprow','m2-console-hit','m2-console-label','m2-input-gray']);
if (!allowedMutations.has(MUTATION)) throw new Error(`unknown mutation: ${MUTATION}`);
const SHOT_DIR = process.env.MOBILE_SHOT_DIR || '';

function template(file, start, end) {
  const source = fs.readFileSync(file, 'utf8');
  const a = source.indexOf(start); assert.notStrictEqual(a, -1, `${start} missing`);
  const b = source.indexOf(end, a + start.length); assert.notStrictEqual(b, -1, `${end} missing`);
  return source.slice(a + start.length, b);
}
let shell = template(path.join(ROOT, 'internal/m8/console_auth.go'), 'const consolePageHTML = `', '`\n\nfunc (h *Hub) HandleConsoleAgents');
shell = shell.split('{{CONSOLE_VERSION}}').join('dw123.ai-harness').split('{{CONSOLE_COMMIT}}').join('c0ffee1234567890').split('{{CONSOLE_VERSION_TEXT}}').join('dw123.ai-harness');
function mutate(from, to) { const next = shell.split(from).join(to); assert.notStrictEqual(next, shell, `mutation anchor missing: ${from}`); shell = next; }
if (MUTATION === 'm2-theme') mutate("dwThemeShell(dwThemeRead()||(systemTheme&&systemTheme.matches?'dark':'light'));", "dwThemeShell(dwThemeRead()||'light');");
if (MUTATION === 'm2-console-hit') mutate("content:'';position:absolute;inset:7px 0;z-index:-1;background:#f7f7f7","content:'';position:absolute;inset:0px;z-index:-1;background:#f7f7f7");
if (MUTATION === 'm2-console-label') mutate('.group-workspace label{min-height:40px;margin:4px 0}', '.group-workspace label{min-height:20px;margin:4px 0}');
if (MUTATION === 'm2-toprow') mutate('.console-toprow{display:flex;align-items:center;', '.console-toprow{display:block;align-items:center;');
if (MUTATION === 'm2-viewport') {
  mutate("  window.addEventListener('resize',schedule);", '  /* mutant: omit window viewport resize listener */');
  mutate("  if(window.visualViewport){window.visualViewport.addEventListener('resize',schedule);window.visualViewport.addEventListener('scroll',schedule);}", '  /* mutant: omit visual viewport resize/scroll listeners */');
}
if (MUTATION === 'mobile-no-drawer') mutate("toggle.onclick=function(){setNav(!navEl.classList.contains('open'));};", 'toggle.onclick=null;');
if (MUTATION === 'mobile-drawer-width') mutate('width:min(300px,80vw)', 'width:100vw');
if (MUTATION === 'mobile-drawer-close') mutate("document.getElementById('navClose').onclick=function(){setNav(false);toggle.focus();};", "document.getElementById('navClose').onclick=function(){};");
if (MUTATION === 'mobile-drawer-mask') mutate('mask.onclick=function(){setNav(false);};', 'mask.onclick=function(){};');
if (MUTATION === 'mobile-tabs-wrap') mutate('#tabs{flex-wrap:nowrap;overflow-x:auto;-webkit-overflow-scrolling:touch}', '#tabs{flex-wrap:wrap;overflow-x:visible}');
if (MUTATION === 'mobile-input-wide') mutate('.group-workspace input,.group-workspace select{min-width:0;max-width:100%}', '.group-workspace input,.group-workspace select{min-width:500px}');
if (MUTATION === 'mobile-no-viewport') mutate('<meta name=viewport content="width=device-width,initial-scale=1"><title>DingWei Agent Console</title>', '<title>DingWei Agent Console</title>');

const oldLogin = template(path.join(ROOT, 'internal/m8/console_login.go'), 'fmt.Fprintf(h.legacyLoginWriter(w), `', '`, html.EscapeString').replace('%s', 'abcd1234').replace('%q', '"abcd1234"');
const newplatLogin = template(path.join(ROOT, 'internal/m8/console_login_newplat.go'), 'const newPlatformLoginPageHTML = `', '`\n');
let renderer = fs.readFileSync(path.join(__dirname, 'renderer-canary-sse.html'), 'utf8');
if (MUTATION === 'mobile-session-small-targets') {
  const next = renderer.replace(/min-height:\s*40px/g, 'min-height:24px');
  assert.notStrictEqual(next, renderer, 'mutation anchor missing: session target min-height');
  renderer = next;
}

const rendererKnives = {
  'm2-status': ['.composer .statusbar{display:none}', '.composer .statusbar{display:flex}'],
  'm2-input-gray': ['#humanInput:disabled{background:var(--line);border-radius:4px}', '#humanInput:disabled{background:transparent;border-radius:4px}'],
  'm2-disable': ['sendBtn.disabled = stats.readonly;', 'sendBtn.disabled = false;'],
  'm2-header': ['body.console-view header.topbar { display:none; }', 'body.console-view header.topbar { display:flex; }'],
  'm2-input-attrs': ['autocomplete="off" autocorrect="off" autocapitalize="off" spellcheck="false"', 'autocomplete="on"'],
  'm2-spacing': ['.timeline{gap:5px}', '.timeline{gap:10px}'],
};
if (rendererKnives[MUTATION]) {
  const [from,to]=rendererKnives[MUTATION];assert.strictEqual(renderer.split(from).length-1,1,'renderer knife anchor');renderer=renderer.replace(from,to);
}
const SESSIONS = ['owner-mobile-2642', 'owner-second-2642', 'owner-third-2642', 'owner-fourth-2642'];
const json = (res, value) => { res.writeHead(200, { 'Content-Type': 'application/json' }); res.end(JSON.stringify(value)); };
const html = (res, body) => { res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' }); res.end(body); };
const historyPage = () => ({
  generation: 'generation-mobile', high_water: 150,
  events: Array.from({ length: 150 }, (_, i) => ({
    cursor: { generation: 'generation-mobile', seq: i + 1 },
    event_id: `mobile-history-${i + 1}`,
    received_at: new Date(1700000000000 + i).toISOString(),
    event: JSON.stringify({ kind: 'assistant_text', text: `MOBILE_READ_LINE_${String(i + 1).padStart(3, '0')} 这是一段足够长的会话正文，用来在窄屏上产生真实的纵向滚动。`, delivery_id: `mobile-${i + 1}`, turn_id: `mobile-${i + 1}`, stage: 'cli_FAKE0000', ts: 1700000000000 + i }),
  })),
  gaps: [], has_older: false, before_seq: null, gap_before: false,
});
const server = http.createServer((req, res) => {
  const url = new URL(req.url, 'http://fixture');
  if (url.pathname === '/console') return html(res, shell);
  if (url.pathname === '/console/login') return html(res, oldLogin);
  if (url.pathname === '/console/login/status') { res.writeHead(202, { 'Content-Type': 'application/json' }); return res.end('{"confirmed":false}'); }
  if (url.pathname === '/np-login') return html(res, newplatLogin);
  const view = url.pathname.match(/^\/view\/([^/]+)(\/.*)?$/);
  if (view) {
    const sub = view[2] || '';
    if (sub === '') return html(res, renderer);
    if (sub === '/status') return json(res, { session: view[1], state: 'running', readonly: true, can_write: false, auth_mode: 'legacy', owner: 'owner', model: 'm', cost_total: 0, cost_last: 0, turns: 1 });
    if (sub === '/tasks' || sub === '/page') return json(res, {});
    if (sub === '/history') return json(res, historyPage());
    if (sub === '/events') {
      res.writeHead(200, { 'Content-Type': 'text/event-stream', 'Cache-Control': 'no-cache', Connection: 'keep-alive' });
      res.write(`data: ${JSON.stringify({ kind: 'assistant_text', text: 'MOBILE_LIVE_151', delivery_id: 'mobile-live', turn_id: 'mobile-live' })}\n\n`);
      req.on('close', () => { try { res.end(); } catch (_) {} });
      return;
    }
  }
  if (url.pathname === '/api/console/platform') return json(res, { role: 'owner', actions: ['read'], items: [{ id: 'agent-groups', kind: 'agent-groups', title: 'Agent 管理', href: '#agent-groups', status: 'approved' }] });
  if (url.pathname === '/api/console/platform/users') return json(res, { users: [] });
  if (url.pathname === '/api/console/agents') return json(res, { agents: SESSIONS.map((name) => agentRecord(name, true)) });
  if (url.pathname === '/api/console/agent-groups') return json(res, { groups: [], owned_agents: [] });
  if (url.pathname === '/favicon.ico') { res.writeHead(204); return res.end(); }
  if (req.method === 'POST') { req.resume(); return json(res, { ok: true }); }
  res.writeHead(404); res.end('not found');
});

const overflow = (page) => page.evaluate(() => Math.max(document.documentElement.scrollWidth, document.body.scrollWidth) - document.documentElement.clientWidth);
const rect = (loc) => loc.evaluate((el) => { const r = el.getBoundingClientRect(); return { x: r.x, y: r.y, width: r.width, height: r.height, right: r.right }; });
let passed = 0; let failed = 0;
async function grid(name, fn) {
  try { await fn(); passed += 1; console.log(`  PASS ${name}`); }
  catch (error) { failed += 1; console.log(`  FAIL ${name}: ${error && error.message}`); }
}
async function shot(page, name) {
  if (!SHOT_DIR) return;
  fs.mkdirSync(SHOT_DIR, { recursive: true });
  await page.screenshot({ path: path.join(SHOT_DIR, `${name}.png`) });
}
async function openDrawer(page) {
  const toggle = page.locator('#navToggle');
  assert.ok(await toggle.isVisible(), '窄屏必须有可见的抽屉按钮 ☰（抽屉入口缺失或被隐藏）');
  assert.strictEqual(await toggle.getAttribute('aria-expanded'), 'false', '点开前抽屉按钮 aria-expanded 初值必须为 false');
  await toggle.click();
  const opened = await page.waitForFunction(() => { const nav = document.querySelector('nav'); return nav.classList.contains('open') && nav.getBoundingClientRect().x >= 0; }, null, { timeout: 3000 }).then(() => true).catch(() => false);
  assert.ok(opened, '点 ☰ 后抽屉必须展开（nav.open 且移入视口）——抽屉打开接线失效');
  assert.strictEqual(await toggle.getAttribute('aria-expanded'), 'true', '点开后抽屉按钮 aria-expanded 必须为 true');
}
async function waitDrawerClosed(page, why) {
  const closed = await page.waitForFunction(() => !document.querySelector('nav').classList.contains('open'), null, { timeout: 3000 }).then(() => true).catch(() => false);
  assert.ok(closed, why);
  assert.strictEqual(await page.locator('#navToggle').getAttribute('aria-expanded'), 'false', '抽屉收起后按钮 aria-expanded 必须回到 false');
}
async function waitSessionFrame(page, session) {
  await page.locator(`iframe[src*="/view/${session}"]`).waitFor({ state: 'attached' });
  let frame = page.frames().find((f) => f.url().includes(`/view/${session}`));
  const deadline = Date.now() + 5000;
  while (!frame && Date.now() < deadline) {
    await page.waitForTimeout(50);
    frame = page.frames().find((f) => f.url().includes(`/view/${session}`));
  }
  assert.ok(frame, `会话 iframe 必须已注册进 frame 树（5s 上界内）: ${session}`);
  await frame.waitForFunction(() => document.getElementById('timeline') && document.getElementById('timeline').children.length >= 100, null, { timeout: 15000 });
  return frame;
}
async function scrollSession(frame) {
  return frame.evaluate(async () => {
    let el = document.getElementById('timeline');
    while (el && el !== document.body) {
      const style = getComputedStyle(el);
      if (el.scrollHeight > el.clientHeight + 10 && /(auto|scroll)/.test(style.overflowY)) break;
      el = el.parentElement;
    }
    if (!el || el === document.body) return { found: false };
    el.scrollTop = el.scrollHeight;
    // WebKit applies smooth scrolling asynchronously; retain the same positive-scroll assertion with a bounded wait.
    const deadline = performance.now() + 3000;
    while (el.scrollTop === 0 && performance.now() < deadline) await new Promise(resolve => setTimeout(resolve, 16));
    return { found: true, scrollTop: el.scrollTop, scrollHeight: el.scrollHeight, clientHeight: el.clientHeight };
  });
}

(async () => {
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  const base = `http://127.0.0.1:${server.address().port}`;
  const executable=process.argv.find(arg=>arg.startsWith('--webkit-executable='))?.slice(20);
  const browser = await ENGINE.launch({headless:true,...(ENGINE===chromium&&process.env.PW_CHANNEL?{channel:process.env.PW_CHANNEL}:{}),...(ENGINE===webkit&&executable?{executablePath:executable}:{})});
  assert.strictEqual(browser.browserType().name(),ENGINE.name(),'selected browser engine must match the actual launcher');
  console.log('ENGINE='+browser.browserType().name()+' VERSION='+browser.version());
  try {
    for (const vp of [{ width: 393, height: 852 }, { width: 390, height: 844 }, { width: 360, height: 780 }]) {
      const tag = `${vp.width}x${vp.height}`;
      const context = await browser.newContext({ viewport: vp, isMobile: true, hasTouch: true, deviceScaleFactor: vp.width === 393 ? 3 : 2, ...(ENGINE===webkit?{userAgent:devices['iPhone 15 Pro'].userAgent}:{}) });
      const page = await context.newPage();
      page.setDefaultTimeout(10000);
      console.log(`viewport ${tag}:`);
      await grid(`old login readable without horizontal overflow (${tag})`, async () => {
        await page.goto(`${base}/console/login`);
        // Read DPR after viewport meta is active; about:blank may use a scaled 980px layout.
        if(vp.width===393)assert.strictEqual(await page.evaluate(()=>devicePixelRatio),3,'iPhone target must use DPR3');
        assert.ok(await page.locator('meta[name=viewport]').count() >= 1, '旧登录页必须有 viewport meta');
        assert.strictEqual(await overflow(page), 0, '旧登录页横向溢出必须为 0');
        assert.ok(await page.locator('code').isVisible(), '登录码必须可见');
        await shot(page, `login-old-${tag}`);
      });
      await grid(`new-platform login targets >=40px and no overflow (${tag})`, async () => {
        await page.goto(`${base}/np-login`);
        assert.strictEqual(await overflow(page), 0, '新平台登录页横向溢出必须为 0');
        const small = await page.evaluate(() => [...document.querySelectorAll('input,button')].filter((el) => { const r=el.getBoundingClientRect(); return el.offsetParent !== null && r.width>0 && r.height>0; }).map((el) => ({ id: el.id, h: el.getBoundingClientRect().height })).filter((r) => r.h < 40));
        assert.deepStrictEqual(small, [], `登录页可见 input/button 高度必须≥40px: ${JSON.stringify(small)}`);
        await shot(page, `login-newplat-${tag}`);
      });
      await grid(`workbench drawer opens and closes (${tag})`, async () => {
        await page.goto(`${base}/console`);
        await page.locator('#a button').first().waitFor();
        assert.strictEqual(await overflow(page), 0, '工作台横向溢出必须为 0');
        const scale = await page.evaluate(() => window.visualViewport ? window.visualViewport.scale : 1);
        assert.ok(Math.abs(scale - 1) < 0.01, `viewport meta 必须生效（visualViewport.scale≈1，实测 ${scale}）`);
        assert.ok(await page.locator('#navToggle').isVisible(), '窄屏必须显示抽屉按钮');
        const closed = await rect(page.locator('nav'));
        assert.ok(closed.right <= 0, `抽屉默认必须收起（nav right=${closed.right}）`);
        await openDrawer(page);
        assert.ok(await page.locator('#navMask').isVisible(), '打开时遮罩必须可见');
        const drawer = await rect(page.locator('nav'));
        assert.ok(drawer.width <= Math.min(300, vp.width * .8) + .5, `抽屉总宽不得超过 min(80vw,300px): ${JSON.stringify(drawer)}`);
        assert.ok(vp.width - drawer.right >= vp.width * .2 - .5, '抽屉右侧必须留可点遮罩');
        await page.locator('#navClose').click();
        await waitDrawerClosed(page, '点内部关闭按钮后抽屉必须收起');
        await openDrawer(page);
        await shot(page, `workbench-drawer-${tag}`);
        await page.locator('#navMask').click({ position: { x: vp.width - 20, y: vp.height - 20 } });
        await waitDrawerClosed(page, '点遮罩空白处后抽屉必须收起——遮罩关闭接线失效');
        await openDrawer(page);
        await page.keyboard.press('Escape');
        await waitDrawerClosed(page, '按 ESC 后抽屉必须收起——ESC 关闭接线失效');
      });
      await grid(`open an Agent session from drawer and scroll to read (${tag})`, async () => {
        await openDrawer(page);
        await page.locator('#a button').first().click();
        await waitDrawerClosed(page, '选中 Agent 后抽屉必须自动收起——选中即关接线失效');
        const frame = await waitSessionFrame(page, SESSIONS[0]);
        assert.strictEqual(await overflow(page), 0, '打开会话后工作台横向溢出必须为 0');
        const inner = await frame.evaluate(() => Math.max(document.documentElement.scrollWidth, document.body.scrollWidth) - document.documentElement.clientWidth);
        assert.ok(inner <= 0, `会话阅读页自身横向溢出必须为 0（实测 ${inner}）`);
        const scrolled = await scrollSession(frame);
        assert.ok(scrolled.found && scrolled.scrollTop > 0, `会话必须能纵向滚动阅读: ${JSON.stringify(scrolled)}`);
        const smallTargets = await frame.evaluate(() => [...document.querySelectorAll('button,input,select,a,[role=button]')]
          .filter((el) => { const r=el.getBoundingClientRect(); return el.offsetParent !== null && r.width>0 && r.height>0; })
          .map((el) => { const r = el.getBoundingClientRect(); return { id: el.id || String(el.className).slice(0, 20), w: Math.round(r.width), h: Math.round(r.height) }; })
          .filter((r) => r.h < 40 || r.w < 40));
        assert.deepStrictEqual(smallTargets, [], `会话阅读页可见点击目标必须≥40px: ${JSON.stringify(smallTargets)}`);
        await shot(page, `session-${tag}`);
      });
      await grid(`M2-1 abnormal-only status strip, no clock (${tag})`, async()=>{
        const f=await waitSessionFrame(page,SESSIONS[0]);
        await f.evaluate(()=>{
          const n=performance.now();inboxLagState.apply({status:'ok',source:'helper_self_report',agent_id:'mobile-fixture',connection_seq:1,connection_generation:'a'.repeat(32),sample_instance:'b'.repeat(32),sample_seq:1,disk_not_admitted_count:0,dispatch_unknown_count:0,oldest_wait_ms:null,remaining_fresh_ms:10000},'mobile-fixture',n,n);refreshInboxLagLabel();
        });
        await f.waitForFunction(()=>document.getElementById('mobileStatus').hidden);
        assert.strictEqual(await f.locator('.statusbar').isVisible(),false,'M2-1 healthy status bar must occupy no space');
        assert.strictEqual(await f.locator('#clockStatus').isVisible(),false,'M2-1 mobile clock must be hidden');
        for(const state of ['unknown','stale']){
          await f.evaluate(state=>{inboxLagState.state=state;refreshInboxLagLabel();},state);
          await f.waitForFunction(()=>!document.getElementById('mobileStatus').hidden);
          assert.ok(await f.locator('#mobileStatus').textContent(),'M2-1 injection warning must remain visible');
        }
        await f.evaluate(()=>{streamUnavailableReason='event_stream_unavailable';renderConnectionState();});
        await f.waitForFunction(()=>document.getElementById('mobileStatus').textContent.includes('重连'));
        await f.evaluate(()=>{streamUnavailableReason='';reconnectAttempt=0;document.getElementById('resourceFreshness').textContent='资源更新失败';renderConnectionState();});
        await f.waitForFunction(()=>document.getElementById('mobileStatus').textContent.includes('资源告警'));
      });
      await grid(`M2-3 permissions disable focused input and send (${tag})`, async()=>{
        const f=await waitSessionFrame(page,SESSIONS[0]);
        assert.strictEqual(await f.locator('#humanInput').isDisabled(),true,'M2-3 readonly textarea disabled');
        assert.strictEqual(await f.locator('#sendBtn').isDisabled(),true,'M2-3 readonly send disabled');
        assert.strictEqual(await f.locator('#copyUnlockBtn').isVisible(),false,'M2-3 no copy-unlock control on mobile');
        assert.strictEqual(await f.locator('#humanInput').getAttribute('placeholder'),'','M2-3 readonly input has only the separate short hint');
        assert.ok((await f.locator('#humanInput').boundingBox()).height<=50,'M2-6 readonly placeholder must not reserve obsolete multi-line space');
        const inputGray=await f.locator('#humanInput').evaluate(n=>getComputedStyle(n).backgroundColor);
        assert.ok(inputGray!=='transparent'&&inputGray!=='rgba(0, 0, 0, 0)','M2-3 disabled textarea must have an explicit gray background');
        const gray=await f.locator('#sendBtn').evaluate(n=>getComputedStyle(n,'::before').backgroundColor.match(/\d+/g).slice(0,3).map(Number));
        assert.ok(Math.max(...gray)-Math.min(...gray)<30,'M2-3 disabled send must use neutral gray');
        await f.evaluate(()=>{stats.readonly=false;updateHeaderLock();humanInput.focus();stats.readonly=true;updateHeaderLock();});
        assert.strictEqual(await f.locator('#humanInput').isDisabled(),true,'M2-3 permission loss must disable focused input immediately');
        assert.strictEqual(await f.locator('#sendBtn').isDisabled(),true,'M2-3 send follows permission loss');
      });
      await grid(`M2-4 embedded header and M2-5 typing attributes (${tag})`, async()=>{
        const f=await waitSessionFrame(page,SESSIONS[0]);
        assert.strictEqual(await f.locator('header.topbar').isVisible(),false,'M2-4 embedded session header must be hidden');
        for(const name of ['autocomplete','autocorrect','autocapitalize'])assert.strictEqual(await f.locator('#humanInput').getAttribute(name),'off',`M2-5 ${name}=off`);
        assert.strictEqual(await f.locator('#humanInput').getAttribute('spellcheck'),'false','M2-5 spellcheck=false');
      });
      await grid(`M2-6 compact display spacing and transparent hit areas (${tag})`,async()=>{
        const f=await waitSessionFrame(page,SESSIONS[0]);
        const m=await f.evaluate(()=>({gap:getComputedStyle(timeline).gap,font:getComputedStyle(timeline).fontSize,padding:getComputedStyle(document.querySelector('.main')).padding,hit:sendBtn.getBoundingClientRect().height,visual:getComputedStyle(sendBtn,'::before').top}));
        assert.strictEqual(m.gap,'5px','M2-6 timeline display gap must halve to 5px');
        assert.strictEqual(m.font,'14px','M2-6 body text must retain its size');assert.strictEqual(m.padding,'5px','M2-6 display padding must halve');
        assert.ok(m.hit>=40&&parseFloat(m.visual)>=7,`M2-6 transparent hit area must preserve 40px target without fattening visual: ${JSON.stringify(m)}`);
        await f.locator('#mobileTools > summary').click();
        assert.ok(await f.locator('#cliViewBtn').isVisible(),'M2-6 More must expose retained CLI control');
        const tools=await f.evaluate(()=>[...document.querySelectorAll('#mobileToolsPane button,#mobileToolsPane label,#mobileToolsPane summary')].map(n=>{const b=n.getBoundingClientRect();return{id:n.id,w:b.width,h:b.height};}).filter(b=>b.w>0&&b.h>0));
        assert.ok(tools.length>=3&&tools.every(b=>b.w>=40&&b.h>=40),`M2-6 retained tool hit areas >=40px: ${JSON.stringify(tools)}`);
        await f.locator('#mobileTools > summary').click();
      });
      await grid(`M2-8 visual viewport bounds and M2-9 shared top row (${tag})`,async()=>{
        const row=await page.evaluate(()=>{const a=document.getElementById('navToggle').getBoundingClientRect(),b=document.getElementById('tabs').getBoundingClientRect();return{a:a.toJSON(),b:b.toJSON(),height:innerHeight,bodyHeight:document.body.getBoundingClientRect().height,visualHeight:visualViewport.height,scroll:document.documentElement.scrollHeight};});
        assert.ok(Math.abs(row.a.y-row.b.y)<=12,'M2-9 menu and tabs must share one row');
        assert.ok(Math.abs(row.bodyHeight-row.visualHeight)<2,'M2-8 outer body must follow visualViewport height');
        assert.ok(row.scroll<=row.height+1,'M2-8 outer page must not scroll');
        await page.setViewportSize({width:vp.width,height:500});
        const f=await waitSessionFrame(page,SESSIONS[0]);
        // 100dvh may track setViewportSize without the resize listener; check the written variable too.
        await page.waitForFunction(()=>{
          const value=parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--mobile-vv-height'));
          return Number.isFinite(value)&&Math.round(value)===Math.round(visualViewport.height);
        },null,{timeout:3000}).catch(()=>{});
        const vv=await page.evaluate(()=>({css:getComputedStyle(document.documentElement).getPropertyValue('--mobile-vv-height').trim(),height:visualViewport.height,scale:visualViewport.scale}));
        console.log('M2-8 keyboard viewport variable '+JSON.stringify({viewport:tag,...vv}));
        assert.strictEqual(Math.round(parseFloat(vv.css)),Math.round(vv.height),`M2-8 --mobile-vv-height must equal visualViewport.height after keyboard resize: ${JSON.stringify(vv)}`);
        const fits=await page.waitForFunction(()=>Math.abs(document.body.getBoundingClientRect().height-visualViewport.height)<2,null,{timeout:3000}).then(()=>true,()=>false);
        assert.ok(fits,'M2-8 outer body must follow visualViewport height after keyboard resize');
        await f.waitForFunction(()=>Math.abs(document.body.getBoundingClientRect().height-innerHeight)<2,null,{timeout:3000});
        const bounds=await f.evaluate(()=>({bottom:document.querySelector('.composer').getBoundingClientRect().bottom,height:innerHeight,bodyHeight:document.body.getBoundingClientRect().height,visualHeight:visualViewport.height,scroll:document.documentElement.scrollHeight}));
        assert.ok(bounds.bottom<=bounds.height+1&&bounds.scroll<=bounds.height+1,`M2-8 keyboard-sized viewport must contain composer: ${JSON.stringify(bounds)}`);
        await page.setViewportSize(vp);
      });
      await grid(`M2-2 system theme follows until explicit choice (${tag})`,async()=>{
        await page.emulateMedia({colorScheme:'dark'});
        await page.waitForFunction(()=>document.documentElement.dataset.theme==='dark');
        const f=await waitSessionFrame(page,SESSIONS[0]);
        await f.waitForFunction(()=>document.body.dataset.theme==='dark');
        assert.strictEqual(await page.locator('#themeBtn').isVisible(),false,'M2-2 mobile theme control must be hidden');
        await page.emulateMedia({colorScheme:'light'});
        await page.waitForFunction(()=>document.documentElement.dataset.theme==='light');
        await f.waitForFunction(()=>document.body.dataset.theme==='light');

      });
      await grid(`tabs scroll horizontally without document overflow (${tag})`, async () => {
        for (const session of SESSIONS.slice(1)) {
          await openDrawer(page);
          await page.locator('#a button', { hasText: session.split('-')[1] }).click();
          await waitDrawerClosed(page, '选中 Agent 后抽屉必须自动收起——选中即关接线失效');
          await page.locator(`iframe[src*="/view/${session}"]`).waitFor({ state: 'attached' });
        }
        await openDrawer(page);
        await page.locator('#platform-items a[data-item-id="agent-groups"]').click();
        await waitDrawerClosed(page, '选中菜单项后抽屉必须自动收起——选中即关接线失效');
        await page.locator('#panes .group-workspace').waitFor();
        const tabs = await page.evaluate(() => { const el = document.getElementById('tabs'); return { scrollWidth: el.scrollWidth, clientWidth: el.clientWidth, overflowX: getComputedStyle(el).overflowX, count: el.children.length }; });
        assert.ok(tabs.count >= 5, `应已打开≥5 个标签页: ${JSON.stringify(tabs)}`);
        assert.strictEqual(tabs.overflowX, 'auto', '窄屏标签条必须横向可滚');
        assert.ok(tabs.scrollWidth > tabs.clientWidth, `标签条必须真的产生横向滚动: ${JSON.stringify(tabs)}`);
        assert.strictEqual(await overflow(page), 0, '多标签＋工作区下 document 横向溢出必须为 0');
        const wideInputs = await page.evaluate(() => [...document.querySelectorAll('.group-workspace input,.group-workspace select')].filter((el) => el.getBoundingClientRect().width > window.innerWidth).length);
        assert.strictEqual(wideInputs, 0, 'Agent 管理工作区输入控件不得宽过视口');
        await shot(page, `tabs-workspace-${tag}`);
      });
      await grid(`click targets >=40px (${tag})`, async () => {
        const field=page.locator('#groupJoinCode');await field.waitFor();
        const label=page.locator('.group-workspace label').filter({has:field});const lb=await label.boundingBox();
        assert.ok(lb.height>=40,'M2-6 Console form label must retain a transparent 40px click area');
        await label.click({position:{x:lb.width-2,y:lb.height-2}});
        assert.strictEqual(await page.evaluate(()=>document.activeElement.id),'groupJoinCode','M2-6 transparent label region must focus its input');
        await field.evaluate(n=>n.blur());
        await openDrawer(page);
        const targets = await page.evaluate(() => {
          const pick = (sel) => [...document.querySelectorAll(sel)].filter((el) => { const r=el.getBoundingClientRect(); return el.offsetParent !== null && r.width>0 && r.height>0; }).map((el) => { const r = el.getBoundingClientRect(); return { sel, w: r.width, h: r.height }; });
          return [...pick('#navToggle'), ...pick('#a button'), ...pick('#platform-items a'), ...pick('#themeBtn'), ...pick('#agentNavMode'), ...pick('#logoutBtn'), ...pick('#tabs .tab'), ...pick('#tabs .tab .x')];
        });
        const buttonVisual=await page.locator('#navToggle').evaluate(n=>({hit:n.getBoundingClientRect().height,inset:parseFloat(getComputedStyle(n,'::before').top),margin:getComputedStyle(n).marginTop}));
        assert.ok(buttonVisual.hit>=40&&buttonVisual.inset>=7,'M2-6 Console controls need transparent 40px hit areas');
        assert.strictEqual(buttonVisual.margin,'3px','M2-6 Console margin must halve');
        assert.ok(targets.length >= 10, `取样目标过少: ${targets.length}`);
        const small = targets.filter((r) => r.h < 40 || r.w < 40);
        assert.deepStrictEqual(small, [], `点击目标必须≥40px: ${JSON.stringify(small)}`);
        await page.keyboard.press('Escape');
      });
      await context.close();
    }
    const pc = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const page = await pc.newPage();
    page.setDefaultTimeout(10000);
    console.log('viewport 1440x900 (PC):');
    await grid('PC layout unchanged: sidebar in flow, drawer controls hidden, tabs wrap', async () => {
      await page.goto(`${base}/console`);
      await page.locator('#a button').first().waitFor();
      const layout = await page.evaluate(() => ({
        toggle: getComputedStyle(document.getElementById('navToggle')).display,
        mask: getComputedStyle(document.getElementById('navMask')).display,
        navPosition: getComputedStyle(document.querySelector('nav')).position,
        navWidth: document.querySelector('nav').getBoundingClientRect().width,
        navX: document.querySelector('nav').getBoundingClientRect().x,
        columns: getComputedStyle(document.body).gridTemplateColumns,
        wrap: getComputedStyle(document.getElementById('tabs')).flexWrap,
      }));
      assert.strictEqual(layout.toggle, 'none', 'PC 上抽屉按钮必须隐藏');
      assert.strictEqual(layout.mask, 'none', 'PC 上遮罩必须隐藏');
      assert.strictEqual(layout.navPosition, 'static', 'PC 左栏必须在文档流里');
      assert.strictEqual(layout.navWidth, 240, 'PC 左栏宽度必须仍是 240px');
      assert.strictEqual(layout.navX, 0, 'PC 左栏必须贴左');
      assert.ok(layout.columns.startsWith('240px '), `PC  body 网格必须仍是 240px＋1fr: ${layout.columns}`);
      assert.strictEqual(layout.wrap, 'wrap', 'PC 标签条必须仍是换行布局');
      await shot(page, 'workbench-1440x900');
      await page.locator('#a button').first().click();
      await waitSessionFrame(page, SESSIONS[0]);
      await shot(page, 'session-1440x900');
      await page.goto(`${base}/console/login`);
      await shot(page, 'login-old-1440x900');
      await page.goto(`${base}/np-login`);
      await shot(page, 'login-newplat-1440x900');
    });
    await grid('M2-2 PC system default, manual choice priority, standalone header',async()=>{
      await page.emulateMedia({colorScheme:'dark'});await page.goto(`${base}/console`);
      assert.strictEqual(await page.evaluate(()=>document.documentElement.dataset.theme),'dark','M2-2 PC defaults to system theme');
      await page.locator('#themeBtn').click();
      assert.strictEqual(await page.evaluate(()=>document.documentElement.dataset.theme),'light','M2-2 explicit PC theme applies');
      await page.emulateMedia({colorScheme:'light'});await page.emulateMedia({colorScheme:'dark'});
      assert.strictEqual(await page.evaluate(()=>document.documentElement.dataset.theme),'light','M2-2 manual preference wins');
      await page.goto(`${base}/view/${SESSIONS[0]}`);await page.locator('#timeline > *').first().waitFor();
      assert.strictEqual(await page.locator('header.topbar').isVisible(),true,'M2-4 standalone session retains header');
    });
    await pc.close();
    console.log(`console mobile: passed=${passed} failed=${failed} mutation=${MUTATION || 'none'}`);
    if (failed) process.exitCode = 1;
  } finally { await browser.close(); server.close(); }
})().catch((error) => { console.error(error); server.close(); process.exitCode = 1; });

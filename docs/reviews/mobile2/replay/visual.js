// S-MOBILE-2 visual/measurement replay: immutable base vs manifest source, real ENGINE, full frames.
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
const REPO=path.resolve(__dirname,'../../../..');
const { chromium, webkit } = require('playwright');
const ENGINE = process.argv.includes('--webkit') ? webkit : chromium;
const { agentRecord } = require(path.join(REPO,'view-service/fixture-agents'));

const BEFORE=process.argv.includes('--before');
const rawRead=fs.readFileSync;
fs.readFileSync=function(file,...args){if((BEFORE||(process.argv.includes('--shell-only')&&file.endsWith('renderer-canary-sse.html'))||(process.argv.includes('--renderer-only')&&file.endsWith('console_auth.go')))&&typeof file==='string'&&file.startsWith(REPO+'/')&&/console_auth.go|renderer-canary-sse.html/.test(file)){const b=require('child_process').execFileSync('git',['show','eb1d47a6b79e6ab2f8775e26a18855d411e68fc3:'+path.relative(REPO,file)],{cwd:REPO});return args[0]?b.toString():b;}return rawRead.call(this,file,...args);};
const ROOT = path.join(path.join(REPO,'view-service'), '..');
const MUTATION = process.argv.find((arg) => arg.startsWith('--mutate='))?.slice(9) || '';
const allowedMutations = new Set(['', 'mobile-no-drawer', 'mobile-tabs-wrap', 'mobile-input-wide', 'mobile-no-viewport', 'mobile-session-small-targets', 'mobile-drawer-width', 'mobile-drawer-close', 'mobile-drawer-mask','m2-status','m2-theme','m2-disable','m2-header','m2-input-attrs','m2-spacing','m2-viewport','m2-toprow']);
if (!allowedMutations.has(MUTATION)) throw new Error(`unknown mutation: ${MUTATION}`);
const SHOT_DIR = process.env.MOBILE_SHOT_DIR || '';

function template(file, start, end) {
  const source = fs.readFileSync(file, 'utf8');
  const a = source.indexOf(start); assert.notStrictEqual(a, -1, `${start} missing`);
  const b = source.indexOf(end, a + start.length); assert.notStrictEqual(b, -1, `${end} missing`);
  return source.slice(a + start.length, b);
}
let shell = template(path.join(ROOT, 'internal/m8/console_auth.go'), 'const consolePageHTML = `', '`\n\nfunc (h *Hub) HandleConsoleAgents');
shell = shell.split('{{CONSOLE_VERSION}}').join('7.7.7.7-harness').split('{{CONSOLE_COMMIT}}').join('c0ffee1234567890').split('{{CONSOLE_VERSION_TEXT}}').join('7.7.7.7-harness');
function mutate(from, to) { const next = shell.split(from).join(to); assert.notStrictEqual(next, shell, `mutation anchor missing: ${from}`); shell = next; }
if (MUTATION === 'm2-theme') mutate("dwThemeShell(dwThemeRead()||(systemTheme&&systemTheme.matches?'dark':'light'));", "dwThemeShell(dwThemeRead()||'light');");
if (MUTATION === 'm2-toprow') mutate('.console-toprow{display:flex;align-items:center;', '.console-toprow{display:block;align-items:center;');
if (MUTATION === 'm2-viewport') mutate('height:var(--mobile-vv-height,100dvh)', 'height:1000px');
if (MUTATION === 'mobile-no-drawer') mutate("toggle.onclick=function(){setNav(!navEl.classList.contains('open'));};", 'toggle.onclick=null;');
if (MUTATION === 'mobile-drawer-width') mutate('width:min(300px,80vw)', 'width:100vw');
if (MUTATION === 'mobile-drawer-close') mutate("document.getElementById('navClose').onclick=function(){setNav(false);toggle.focus();};", "document.getElementById('navClose').onclick=function(){};");
if (MUTATION === 'mobile-drawer-mask') mutate('mask.onclick=function(){setNav(false);};', 'mask.onclick=function(){};');
if (MUTATION === 'mobile-tabs-wrap') mutate('#tabs{flex-wrap:nowrap;overflow-x:auto;-webkit-overflow-scrolling:touch}', '#tabs{flex-wrap:wrap;overflow-x:visible}');
if (MUTATION === 'mobile-input-wide') mutate('.group-workspace input,.group-workspace select{min-width:0;max-width:100%}', '.group-workspace input,.group-workspace select{min-width:500px}');
if (MUTATION === 'mobile-no-viewport') mutate('<meta name=viewport content="width=device-width,initial-scale=1"><title>DingWei Agent Console</title>', '<title>DingWei Agent Console</title>');

const oldLogin = template(path.join(ROOT, 'internal/m8/console_login.go'), 'fmt.Fprintf(w, `', '`, html.EscapeString').replace('%s', 'abcd1234').replace('%q', '"abcd1234"');
const newplatLogin = template(path.join(ROOT, 'internal/m8/console_login_newplat.go'), 'const newPlatformLoginPageHTML = `', '`\n');
let renderer = fs.readFileSync(path.join(path.join(REPO,'view-service'), 'renderer-canary-sse.html'), 'utf8');
if (MUTATION === 'mobile-session-small-targets') {
  const next = renderer.replace(/min-height:\s*40px/g, 'min-height:24px');
  assert.notStrictEqual(next, renderer, 'mutation anchor missing: session target min-height');
  renderer = next;
}

const rendererKnives = {
  'm2-status': ['.composer .statusbar{display:none}', '.composer .statusbar{display:flex}'],
  'm2-disable': ['sendBtn.disabled = stats.readonly;', 'sendBtn.disabled = false;'],
  'm2-header': ['body.console-view header.topbar { display:none; }', 'body.console-view header.topbar { display:flex; }'],
  'm2-input-attrs': ['autocomplete="off" autocorrect="off" autocapitalize="off" spellcheck="false"', 'autocomplete="on"'],
  'm2-spacing': ['.timeline{gap:5px}', '.timeline{gap:10px}'],
};
if (rendererKnives[MUTATION]) {
  const [from,to]=rendererKnives[MUTATION];assert.strictEqual(renderer.split(from).length-1,1,'renderer knife anchor');renderer=renderer.replace(from,to);
}
if(process.argv.includes('--pc-reverse-source'))renderer=renderer.replace('body.console-view header.topbar { display:none; }','body.console-view header.topbar { display:flex; }').replace(/    #historyOlder:not\(\.history-fallback\) \{[^}]*\}/,'');
const SESSIONS = ['owner-mobile-2642', 'owner-second-2642', 'owner-third-2642', 'owner-fourth-2642'];
const json = (res, value) => { res.writeHead(200, { 'Content-Type': 'application/json' }); res.end(JSON.stringify(value)); };
const html = (res, body) => { res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' }); res.end(body); };
const historyPage = () => ({
  generation: 'generation-mobile', high_water: 150,
  events: Array.from({ length: 150 }, (_, i) => ({
    cursor: { generation: 'generation-mobile', seq: i + 1 },
    event_id: `mobile-history-${i + 1}`,
    received_at: new Date(1700000000000 + i).toISOString(),
    event: JSON.stringify({ kind: 'assistant_text', text: `MOBILE_READ_LINE_${String(i + 1).padStart(3, '0')} 这是一段足够长的会话正文，用来在窄屏上产生真实的纵向滚动。`, delivery_id: `mobile-${i + 1}`, turn_id: `mobile-${i + 1}`, stage: 'cli_injected', ts: 1700000000000 + i }),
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
  return frame.evaluate(() => {
    let el = document.getElementById('timeline');
    while (el && el !== document.body) {
      const style = getComputedStyle(el);
      if (el.scrollHeight > el.clientHeight + 10 && /(auto|scroll)/.test(style.overflowY)) break;
      el = el.parentElement;
    }
    if (!el || el === document.body) return { found: false };
    el.scrollTop = el.scrollHeight;
    return { found: true, scrollTop: el.scrollTop, scrollHeight: el.scrollHeight, clientHeight: el.clientHeight };
  });
}


(async()=>{await new Promise(r=>server.listen(0,'127.0.0.1',r));const base=`http://127.0.0.1:${server.address().port}`;const executable=process.argv.find(a=>a.startsWith('--webkit-executable='))?.slice(20);const browser=await ENGINE.launch({headless:true,...(ENGINE===webkit&&executable?{executablePath:executable}:{}),args:ENGINE===chromium?['--disable-gpu','--force-color-profile=srgb','--disable-lcd-text']:[]});assert.strictEqual(browser.browserType().name(),ENGINE.name(),'visual evidence must use the requested engine');console.log('ENGINE='+browser.browserType().name()+' VERSION='+browser.version());const out=[];const dir=process.env.MOBILE_SHOT_DIR+'/'+(BEFORE?'before':'after')+(ENGINE===webkit?'-webkit':'-chromium')+(process.argv.includes('--shell-only')?'-shell-only':process.argv.includes('--renderer-only')?'-renderer-only':'')+(process.argv.includes('--pc-reverse-source')?'-pc-reverse-source':'')+(process.argv.includes('--dark')?'-dark':'');fs.mkdirSync(dir,{recursive:true});
for(const viewport of [{width:393,height:852},{width:1440,height:900}]){
const c=await browser.newContext({viewport,deviceScaleFactor:viewport.width===393?3:1,colorScheme:process.argv.includes('--dark')?'dark':'light',...(viewport.width===393?{isMobile:true,hasTouch:true,userAgent:require('playwright').devices['iPhone 15 Pro'].userAgent}:{})});
await c.addInitScript(()=>{document.addEventListener('DOMContentLoaded',()=>{const style=document.createElement('style');style.textContent='*,*::before,*::after{animation:none!important;transition:none!important;caret-color:transparent!important}';document.head.append(style);});});
const p=await c.newPage();const capture=p.screenshot.bind(p);p.screenshot=async function(options){if(viewport.width===1440){for(const frame of p.frames())await frame.evaluate(()=>{const root=document.documentElement,old=root.style.display;root.style.display='none';void root.offsetHeight;root.style.display=old;void root.offsetHeight;});}return capture(options);};await p.clock.install({time:new Date('2026-11-21T08:00:00Z')});await p.goto(base+'/console');await p.locator('#a button').first().waitFor();out.push({viewport,consoleElements:await p.evaluate(()=>[...document.querySelectorAll('nav,#navToggle,#tabs,#hint,#agents-row,#platform-items a,#a button,#agentNavMode,#navClose')].map(n=>{const s=getComputedStyle(n),r=n.getBoundingClientRect();return{element:n.id||n.className||n.tagName,height:r.height,width:r.width,padding:s.padding,margin:s.margin,gap:s.gap,font:s.fontSize,display:s.display,visualInset:getComputedStyle(n,'::before').top};}))});await p.clock.runFor(3000);if(viewport.width===1440)await p.clock.pauseAt(new Date('2026-11-21T08:01:00Z'));await p.screenshot({animations:'disabled',path:dir+'/console-'+viewport.width+'.png'});
if(viewport.width===393){await openDrawer(p);await p.screenshot({animations:'disabled',path:dir+'/drawer-393.png'});out.push({viewport,drawer:await p.locator('nav').boundingBox()});await p.keyboard.press('Escape');await p.evaluate(()=>document.activeElement.blur());}
await p.locator('#a button').first().evaluate(n=>n.click());const f=await waitSessionFrame(p,SESSIONS[0]);await f.waitForFunction(()=>pendingRenders.size===0&&document.fonts.status==='loaded');await f.evaluate(()=>{finishTimelineReplay(false);scrollTimelineToBottom();});await p.clock.runFor(3000);await p.screenshot({animations:'disabled',path:dir+'/embedded-'+viewport.width+'.png'});
out.push({viewport,elements:await f.evaluate(()=>[...document.querySelectorAll('.topbar,.main,.timeline,.composer,.statusbar,#mobileStatus,#inputUnavailable,.composer-inner,#humanInput,#sendBtn,#mobileTools,#mobileTools>summary,#themeBtn,#clockStatus,#fileLabel,#shotBtn,#cliViewBtn,#interruptBtn')].map(n=>{const s=getComputedStyle(n),b=n.getBoundingClientRect();return{element:n.id||n.className,height:b.height,padding:s.padding,margin:s.margin,gap:s.gap,fontSize:s.fontSize,display:s.display}}))});
if(viewport.width===1440&&!BEFORE){
// Reverse only the explicitly authorized desktop appearance changes, for a pixel comparison of everything else.
const r4=await f.addStyleTag({content:'body.console-view header.topbar{display:flex!important}'});await f.evaluate(()=>scrollTimelineToBottom());await p.screenshot({animations:'disabled',path:dir+'/pc-only-7.png'});
const r7=await f.addStyleTag({content:'#historyOlder:not(.history-fallback){position:static;width:auto;height:34px;padding:0 10px;overflow:visible;clip-path:none}'});await f.evaluate(()=>scrollTimelineToBottom());await p.screenshot({animations:'disabled',path:dir+'/embedded-pc-reverse-4-7.png'});await f.evaluate(()=>sendBtn.disabled=false);await p.screenshot({animations:'disabled',path:dir+'/pc-reverse-3-4-7.png'});await f.evaluate(()=>sendBtn.disabled=stats.readonly);await r4.evaluate(n=>n.remove());await f.evaluate(()=>scrollTimelineToBottom());await p.screenshot({animations:'disabled',path:dir+'/pc-only-4.png'});await r7.evaluate(n=>n.remove());
}
await p.locator('#platform-items a').first().evaluate(n=>n.click());await p.locator('.group-workspace').waitFor();out.push({viewport,workspace:await p.evaluate(()=>[...document.querySelectorAll('.group-workspace,.group-toolbar,.group-workspace label,.group-workspace input,.group-workspace button,.group-workspace select')].map(n=>{const s=getComputedStyle(n),r=n.getBoundingClientRect(),l=n.closest('label');return{element:n.id||n.className||n.tagName,height:r.height,width:r.width,padding:s.padding,margin:s.margin,gap:s.gap,font:s.fontSize,effectiveLabelHeight:l?l.getBoundingClientRect().height:null};}))});if(viewport.width===393)await p.screenshot({animations:'disabled',path:dir+'/workspace-393.png'});await p.goto(base+'/view/'+SESSIONS[0]);await p.locator('#timeline > *').first().waitFor();await p.evaluate(()=>{finishTimelineReplay(false);scrollTimelineToBottom();});await p.screenshot({animations:'disabled',path:dir+'/standalone-'+viewport.width+'.png'});
await p.goto(base+'/console/login');await p.screenshot({animations:'disabled',path:dir+'/login-old-'+viewport.width+'.png'});await p.goto(base+'/np-login');await p.screenshot({animations:'disabled',path:dir+'/login-new-'+viewport.width+'.png'});await c.close();}
console.log(JSON.stringify(out,null,2));await browser.close();server.close();})().catch(e=>{console.error(e);server.close();process.exitCode=1});

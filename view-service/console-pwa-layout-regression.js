// R3: production Console layout and real renderer interaction hit targets, with and without the queued renderer hotfix.
const assert = require('assert');
const fs = require('fs');
const http = require('http');
const path = require('path');
const {execFileSync} = require('child_process');
const {chromium} = require('playwright');
const root = path.join(__dirname, '..');
const assets = path.join(root, 'internal/m8/pwa-assets');
const rendererBase = fs.readFileSync(path.join(root,'view-service/renderer-canary-sse.html'),'utf8');
const rendererHotfix = execFileSync('git',['show','57c3e867:view-service/renderer-canary-sse.html'],{cwd:root,encoding:'utf8'});
const consoleHTML = execFileSync('go', ['run', './view-service/console-hosted-page-fixture'], {cwd:root,encoding:'utf8'});
const manifest = {id:'/console/',name:'DingWei',short_name:'DingWei',start_url:'/console/',scope:'/console/',display:'standalone',lang:'zh-CN',theme_color:'#1d4e79',background_color:'#1d4e79',icons:[
  {src:'/console/pwa/assets/icon-192-bb34012aa73c5a11.png',sizes:'192x192',type:'image/png',purpose:'any'},
  {src:'/console/pwa/assets/icon-512-any-52facc9d108f6d34.png',sizes:'512x512',type:'image/png',purpose:'any'},
  {src:'/console/pwa/assets/icon-512-maskable-0c237876150528a4.png',sizes:'512x512',type:'image/png',purpose:'maskable'}]};
let activeRenderer=rendererBase;
const server = http.createServer((req,res) => {
  const url = new URL(req.url,'http://fixture');
  if (url.pathname === '/console' || url.pathname === '/console/') {res.writeHead(200,{'content-type':'text/html; charset=utf-8','cache-control':'no-store'});res.end(consoleHTML);return;}
  if (url.pathname.startsWith('/view/')) {res.writeHead(200,{'content-type':'text/html; charset=utf-8','cache-control':'no-store'});res.end(activeRenderer);return;}
  if (url.pathname === '/console/pwa/manifest.webmanifest') {res.writeHead(200,{'content-type':'application/manifest+json; charset=utf-8'});res.end(JSON.stringify(manifest));return;}
  if (['/console/pwa/sw.js','/console/pwa/retire-sw.js','/console/pwa/client.js'].includes(url.pathname)) {
    const name = path.basename(url.pathname);res.writeHead(200,{'content-type':'text/javascript; charset=utf-8','service-worker-allowed':'/console/','cache-control':'no-cache'});res.end(fs.readFileSync(path.join(assets,name)));return;
  }
  if (url.pathname.startsWith('/console/pwa/assets/')) {const name=path.basename(url.pathname);if(fs.existsSync(path.join(assets,name))){res.writeHead(200,{'content-type':name.endsWith('.png')?'image/png':'text/html; charset=utf-8'});fs.createReadStream(path.join(assets,name)).pipe(res);return;}}
  if (url.pathname === '/favicon.ico') {res.writeHead(204);res.end();return;}
  if (url.pathname.endsWith('/events')) {res.writeHead(200,{'content-type':'text/event-stream','cache-control':'no-store'});res.end('event: ready\\ndata: {}\\n\\n');return;}
  const empty = url.pathname.endsWith('/agents') ? {agents:[]} : url.pathname.endsWith('/agent-groups') ? {groups:[],owned_agents:[]} : url.pathname.endsWith('/platform') ? {role:'owner',actions:[],items:[]} : {};
  res.writeHead(200,{'content-type':'application/json; charset=utf-8','cache-control':'no-store'});res.end(JSON.stringify(empty));
});
(async()=>{
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
  let browser;
  try {
    browser=await chromium.launch(process.env.PW_CHANNEL?{channel:process.env.PW_CHANNEL}:{});
    for (const [variant,renderer] of [['pwa-only',rendererBase],['pwa-plus-renderer-b180987e',rendererHotfix]]) {
      activeRenderer=renderer;
      for (const width of [1280,393]) {
        const page=await browser.newPage({viewport:{width,height:900}});
        page.on('pageerror',error=>console.error(`PAGE_ERROR ${variant} ${error.message}`));
        await page.goto(`http://127.0.0.1:${server.address().port}/console/`);
        await page.waitForTimeout(1700);
        // Force the help/update coexistence fixture; desktop help is now intentionally hidden by default.
        await page.evaluate(()=>document.getElementById('pwaInstallHelp').hidden=false);
        await page.evaluate(()=>{const f=document.createElement('iframe');f.id='layout-renderer-frame';f.title='Agent view: layout.zzc';f.src='/view/layout.zzc';f.style.cssText='display:block;width:100%;height:100%;border:0';document.getElementById('panes').append(f);document.getElementById('pwaInstall').hidden=false;document.getElementById('pwaUpdate').hidden=false;document.getElementById('pwaUpdate').textContent='等待中的更新'});
        const frame=page.frameLocator('#layout-renderer-frame');
        await frame.locator('#humanInput').waitFor({state:'visible',timeout:15000});
        const measure=async()=>page.evaluate(()=>{
          const main=document.querySelector('main').getBoundingClientRect();
          const controls=document.getElementById('pwaControls');
          const toolbar=controls.closest('.console-toprow');
          const iframe=document.getElementById('layout-renderer-frame');
          const fr=iframe.getBoundingClientRect();
          const targets=['#humanInput','#sendBtn'].map(selector=>{
            const child=iframe.contentDocument.querySelector(selector),r=child.getBoundingClientRect();
            const x=fr.left+r.left+r.width/2,y=fr.top+r.top+r.height/2;
            return {selector,x,y,parentHit:document.elementFromPoint(x,y)?.id||document.elementFromPoint(x,y)?.tagName,childHit:iframe.contentDocument.elementFromPoint(r.left+r.width/2,r.top+r.height/2)?.id};
          });
          const update=document.getElementById('pwaUpdate'),r=update.getBoundingClientRect(),x=r.left+r.width/2,y=r.top+r.height/2,hit=document.elementFromPoint(x,y);
          return {main:main.height,viewport:innerHeight,controlsPosition:getComputedStyle(controls).position,controlsInToolbar:!!toolbar,update:{left:r.left,right:r.right,centerX:x,centerY:y,hidden:update.hidden,text:update.textContent,hit:hit===update},targets};
        });
        const result=await measure();
        assert.ok(Math.abs(result.main-result.viewport)<=1,`${variant} ${width}px main ${result.main} != viewport ${result.viewport}`);
        assert.strictEqual(result.controlsPosition,'static',`${variant} ${width}px controls must remain in toolbar flow`);
        assert.ok(result.controlsInToolbar,`${variant} ${width}px controls must be inside existing toolbar`);
        assert.strictEqual(result.update.hidden,false,`${variant} ${width}px waiting update button must be visible with help`);
        if (width===393) {
          assert.ok(result.update.centerX>=0&&result.update.centerX<width&&result.update.centerY>=0&&result.update.centerY<900,`${variant} 393px waiting update button center must remain inside viewport: ${JSON.stringify(result.update)}`);
          assert.strictEqual(result.update.hit,true,`${variant} 393px waiting update button center must hit the update button: ${JSON.stringify(result.update)}`);
        }
        for (const target of result.targets) {
          assert.strictEqual(target.parentHit,'layout-renderer-frame',`${variant} ${width}px parent hit intercepted ${target.selector} at ${target.x},${target.y}`);
          assert.strictEqual(target.childHit,target.selector.slice(1),`${variant} ${width}px child center did not hit ${target.selector}`);
        }
        console.log(`PASS pwa-layout variant=${variant} width=${width} main=${result.main} viewport=${result.viewport} controls=${result.controlsPosition} toolbar=${result.controlsInToolbar} update=${JSON.stringify(result.update)} hits=${result.targets.map(t=>`${t.selector}:${t.parentHit}/${t.childHit}`).join(',')}`);
        await page.close();
      }
    }
  } finally {if(browser)await browser.close();server.close();}
})().catch(error=>{console.error(error.stack||error);process.exitCode=2;});

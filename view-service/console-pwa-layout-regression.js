// R3: production Console body-grid height remains the viewport with PWA UI visible.
const assert = require('assert');
const fs = require('fs');
const http = require('http');
const path = require('path');
const {execFileSync} = require('child_process');
const {chromium} = require('playwright');
const root = path.join(__dirname, '..');
const assets = path.join(root, 'internal/m8/pwa-assets');
const html = execFileSync('go', ['run', './view-service/console-hosted-page-fixture'], {cwd:root,encoding:'utf8'});
const manifest = {id:'/console/',name:'DingWei',short_name:'DingWei',start_url:'/console/',scope:'/console/',display:'standalone',lang:'zh-CN',theme_color:'#1d4e79',background_color:'#1d4e79',icons:[
  {src:'/console/pwa/assets/icon-192-bb34012aa73c5a11.png',sizes:'192x192',type:'image/png',purpose:'any'},
  {src:'/console/pwa/assets/icon-512-any-52facc9d108f6d34.png',sizes:'512x512',type:'image/png',purpose:'any'},
  {src:'/console/pwa/assets/icon-512-maskable-0c237876150528a4.png',sizes:'512x512',type:'image/png',purpose:'maskable'}]};
const server = http.createServer((req,res) => {
  const url = new URL(req.url,'http://fixture');
  if (url.pathname === '/console') {res.writeHead(200,{'content-type':'text/html; charset=utf-8','cache-control':'no-store'});res.end(html);return;}
  if (url.pathname === '/console/pwa/manifest.webmanifest') {res.writeHead(200,{'content-type':'application/manifest+json; charset=utf-8'});res.end(JSON.stringify(manifest));return;}
  if (['/console/pwa/sw.js','/console/pwa/retire-sw.js','/console/pwa/client.js'].includes(url.pathname)) {
    const name = path.basename(url.pathname);res.writeHead(200,{'content-type':'text/javascript; charset=utf-8','service-worker-allowed':'/console/','cache-control':'no-cache'});res.end(fs.readFileSync(path.join(assets,name)));return;
  }
  if (url.pathname.startsWith('/console/pwa/assets/')) {const name=path.basename(url.pathname);if(fs.existsSync(path.join(assets,name))){res.writeHead(200,{'content-type':name.endsWith('.png')?'image/png':'text/html; charset=utf-8'});fs.createReadStream(path.join(assets,name)).pipe(res);return;}}
  if (url.pathname === '/favicon.ico') {res.writeHead(204);res.end();return;}
  const empty = url.pathname.endsWith('/agents') ? {agents:[]} : url.pathname.endsWith('/agent-groups') ? {groups:[],owned_agents:[]} : url.pathname.endsWith('/platform') ? {role:'owner',actions:[],items:[]} : {};
  res.writeHead(200,{'content-type':'application/json; charset=utf-8','cache-control':'no-store'});res.end(JSON.stringify(empty));
});
(async()=>{
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
  const browser=await chromium.launch();
  try {
    for (const width of [1280,393]) {
      const page=await browser.newPage({viewport:{width,height:900}});
      await page.goto(`http://127.0.0.1:${server.address().port}/console`);
      await page.waitForTimeout(1700);
      await page.waitForFunction(()=>!document.getElementById('pwaInstallHelp').hidden);
      const frame=await page.evaluate(()=>{const f=document.createElement('iframe');f.id='layout-history-frame';f.title='history';f.style.cssText='display:block;width:100%;height:100%;border:0';document.getElementById('panes')?.append(f);return true;});
      const measure=async(label)=>{
        const result=await page.evaluate(()=>({main:document.querySelector('main').getBoundingClientRect().height,viewport:innerHeight,controls:getComputedStyle(document.getElementById('pwaControls')).position,bodyRows:getComputedStyle(document.body).gridTemplateRows}));
        assert.ok(Math.abs(result.main-result.viewport)<=1,`main height ${result.main} differs from viewport ${result.viewport} at ${width}px (${label})`);
        assert.strictEqual(result.controls,'fixed',`PWA controls must be out of grid flow at ${width}px (${label})`);
        console.log(`PASS pwa-layout width=${width} case=${label} viewport=${result.viewport} main=${result.main} controls=${result.controls} bodyRows=${result.bodyRows}`);
      };
      for (const lines of [5,160]) {
        await page.evaluate(count=>{const f=document.getElementById('layout-history-frame');f.srcdoc='<main>'+Array.from({length:count},(_,i)=>`<p>history line ${i}</p>`).join('')+'</main>';},lines);
        await measure(`help-history-${lines}`);
      }
      await page.evaluate(()=>{const install=document.getElementById('pwaInstall'),update=document.getElementById('pwaUpdate');if(install)install.hidden=false;if(update)update.hidden=false;});
      await page.waitForFunction(()=>!document.getElementById('pwaInstall').hidden&&!document.getElementById('pwaUpdate').hidden);
      await measure('install-update-buttons');
      await page.close();
    }
  } finally {await browser.close();server.close();}
})().catch(error=>{console.error(error.stack||error);process.exitCode=2;});

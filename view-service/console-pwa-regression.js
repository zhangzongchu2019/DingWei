// PWA-001..007 browser contract: actual embedded SW/client/assets, isolated HTTP fixture.
// Usage: node view-service/console-pwa-regression.js [--webkit] [--mutate=name]
const assert = require('assert');
const fs = require('fs');
const http = require('http');
const path = require('path');
const { chromium, webkit } = require('playwright');
const root = path.join(__dirname, '..');
const assetRoot = path.join(root, 'internal/m8/pwa-assets');
const mutate = process.argv.find(x => x.startsWith('--mutate='))?.slice(9) || '';
const allowed = new Set(['', 'cache-authenticated-response', 'manifest-set-cookie', 'logout-no-clear', 'no-hash-check', 'query-cache-key', 'offline-http-error', 'install-skip-waiting', 'scope-widen', 'legacy-source-reject', 'ignore-child-frames', 'trust-unmonitored-frame', 'release-beacon-after-one-second']);
assert(allowed.has(mutate), `unknown mutation ${mutate}`);
let mutationReplacementCount = 0;
function mutationReplace(source, from, to, label) {
  const count = source.split(from).length - 1;
  assert(count >= 1, `mutation ${mutate} anchor ${label} matched ${count}; expected >= 1`);
  mutationReplacementCount += count;
  return source.replace(from, to);
}
const engine = process.argv.includes('--webkit') ? webkit : chromium;
let sw = fs.readFileSync(path.join(assetRoot, 'sw.js'), 'utf8');
let client = fs.readFileSync(path.join(assetRoot, 'client.js'), 'utf8');
if (mutate === 'cache-authenticated-response') sw = mutationReplace(sw, "  if (request.mode === 'navigate' && url.pathname.startsWith('/console/')) {", "  if (request.method === 'GET' && url.pathname.startsWith('/api/')) { event.respondWith(fetch(request).then(async response => { const cache = await caches.open(CACHE_NAME); await cache.put(request, response.clone()); return response; })); return; }\n  if (request.mode === 'navigate' && url.pathname.startsWith('/console/')) {", 'authenticated response cache');
if (mutate === 'no-hash-check') sw = mutationReplace(sw, "  if (actual !== asset.sha256) throw new Error('asset_digest_invalid');", "  // mutant: digest mismatch is accepted", 'asset digest check');
if (mutate === 'query-cache-key') { sw = mutationReplace(sw, "url.origin !== self.location.origin || url.search || url.hash", "url.origin !== self.location.origin || url.hash", 'query cache key'); sw = mutationReplace(sw, "icon-192-bb34012aa73c5a11.png', sha256:", "icon-192-bb34012aa73c5a11.png?canary=USER_A_PRIVATE_CANARY', sha256:", 'private query canary'); }
if (mutate === 'offline-http-error') sw = mutationReplace(sw, "event.respondWith(fetch(request).catch(async () => {", "event.respondWith(fetch(request).then(async response => { if (response.status >= 500) { const cache = await caches.open(CACHE_NAME); return (await cache.match(OFFLINE_URL)) || response; } return response; }).catch(async () => {", 'offline HTTP error');
if (mutate === 'install-skip-waiting') sw = mutationReplace(sw, "    await caches.delete(CACHE_NAME);", "    await self.skipWaiting();\n    await caches.delete(CACHE_NAME);", 'activation confirmation');
let workerAllowedScope = '/console/';
if (mutate === 'scope-widen') workerAllowedScope = mutationReplace(workerAllowedScope, '/console/', '/', 'worker allowed scope');
if (mutate === 'legacy-source-reject') sw = mutationReplace(sw, "sourceURL.pathname === '/console' || sourceURL.pathname.startsWith('/console/')", "sourceURL.pathname.startsWith('/console/')", 'legacy source path');
if (mutate === 'ignore-child-frames') client = mutationReplace(client, 'const safe = pageClean && ownSafety?.monitorReady === true && ownSafety.pendingWrites === 0 && framesClean;', 'const safe = pageClean && ownSafety?.monitorReady === true && ownSafety.pendingWrites === 0;', 'ownSafety frame aggregation');
if (mutate === 'trust-unmonitored-frame') { client = mutationReplace(client, 'const state = frameSafety.get(child);\n        const frameDirty', 'const state = frameSafety.get(child) || {document:child.document,pendingWrites:0,monitorReady:true};\n        const frameDirty', 'unmonitored frame state'); client = mutationReplace(client, 'if (!frame.isConnected || !child || seen.has(child) || !monitorFrame(frame)) return false;', 'if (!frame.isConnected || !child || seen.has(child)) return false; monitorFrame(frame);', 'unmonitored frame monitor'); }
if (mutate === 'release-beacon-after-one-second') client = mutationReplace(client, 'if (!accepted) state.pendingWrites = Math.max(0,state.pendingWrites-1);\n          // sendBeacon exposes queue acceptance only, never server completion.\n          // Keep accepted beacons pending until this document is replaced/closed.', 'if (!accepted) state.pendingWrites = Math.max(0,state.pendingWrites-1);\n          else setTimeout(() => { state.pendingWrites = Math.max(0,state.pendingWrites-1); },1000);', 'beacon completion');
let manifestSetCookie = '';
if (mutate === 'manifest-set-cookie') manifestSetCookie = mutationReplace('cookie-absent', 'cookie-absent', 'session=secret; HttpOnly', 'manifest Set-Cookie');
const manifest = {id:'/console/',name:'DingWei',short_name:'DingWei',start_url:'/console/',scope:'/console/',display:'standalone',lang:'zh-CN',theme_color:'#1d4e79',background_color:'#1d4e79',icons:[
  {src:'/console/pwa/assets/icon-192-bb34012aa73c5a11.png',sizes:'192x192',type:'image/png',purpose:'any'},
  {src:'/console/pwa/assets/icon-512-any-52facc9d108f6d34.png',sizes:'512x512',type:'image/png',purpose:'any'},
  {src:'/console/pwa/assets/icon-512-maskable-0c237876150528a4.png',sizes:'512x512',type:'image/png',purpose:'maskable'}]};
const mime = name => name.endsWith('.png') ? 'image/png' : 'text/html; charset=utf-8';
let failNetwork = false;
let failNavigationWith500 = false;
let failWrites = false;
let successfulWriteCount = 0;
const heldWriteResponses=[];
const server = http.createServer((req,res) => {
  const url = new URL(req.url, 'http://localhost');
  if (url.pathname === '/console/pwa/manifest.webmanifest') { res.writeHead(200, {'Content-Type':'application/manifest+json; charset=utf-8','Cache-Control':'no-store', ...(manifestSetCookie ? {'Set-Cookie':manifestSetCookie} : {})}); return res.end(JSON.stringify(manifest)); }
  if (url.pathname === '/console/pwa/sw.js') { res.writeHead(200, {'Content-Type':'text/javascript; charset=utf-8','Cache-Control':'no-cache','Service-Worker-Allowed':workerAllowedScope,'X-Content-Type-Options':'nosniff'}); return res.end(sw); }
  if (url.pathname === '/console/pwa/client.js') { res.writeHead(200, {'Content-Type':'text/javascript; charset=utf-8','Cache-Control':'no-cache'}); return res.end(client); }
  if (url.pathname === '/console/renderer-frame') { res.writeHead(200, {'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'}); return res.end('<!doctype html><head><script>(function(){try{for(var p=parent;p&&p!==window;p=p.parent){if(typeof p.__dwPwaMonitorFrame===\'function\'){p.__dwPwaMonitorFrame(window);return}if(p===p.parent)break}}catch(_){}})();</script></head><textarea id="rendererDraft"></textarea>'); }
  if (url.pathname === '/console/nested-pre-monitor') { res.writeHead(200, {'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'}); return res.end('<!doctype html><script>window.__earlyWrite=fetch(\'/api/console/write-held\',{method:\'POST\',body:\'PRE_MONITOR_WRITE\'})</script>'); }
  const asset = path.basename(url.pathname);
  if (url.pathname.startsWith('/console/pwa/assets/') && fs.existsSync(path.join(assetRoot,asset))) { res.writeHead(200, {'Content-Type':mime(asset),'Cache-Control':'public, max-age=31536000, immutable','X-Content-Type-Options':'nosniff'}); if (mutate === 'no-hash-check' && asset.startsWith('icon-192-')) return res.end('CORRUPTED_ICON_BYTES'); return fs.createReadStream(path.join(assetRoot,asset)).pipe(res); }
  if (url.pathname === '/console/' || url.pathname === '/console' || url.pathname === '/console/login') {
    if (failNavigationWith500) { res.writeHead(500, {'Content-Type':'text/plain'}); return res.end('NAVIGATION_HTTP_500'); }
    if (failNetwork) { req.socket.destroy(); return; }
    let page = `<!doctype html><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><link rel="manifest" href="/console/pwa/manifest.webmanifest"><link rel="apple-touch-icon" sizes="180x180" href="/console/pwa/assets/apple-touch-icon-832a6359cc127e8e.png"><button id="pwaInstall" hidden>Install</button><button id="pwaUpdate" hidden>Update</button><button id="logoutBtn">Logout</button><main>public app shell for authenticated user</main><script src="/console/pwa/client.js" defer></script><script>document.querySelector('#logoutBtn').onclick=async()=>{await fetch('/console/logout',{method:'POST'});await window.dwPwaPurgePrivateCache();location.href='/console/login'}</script>`;
    if (mutate === 'logout-no-clear') page = mutationReplace(page, 'await window.dwPwaPurgePrivateCache();', '', 'logout cache purge');
    assert(!mutate || mutationReplacementCount >= 1, `mutation ${mutate} made ${mutationReplacementCount} anchor replacements; expected >= 1`);
    res.writeHead(200, {'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store'}); return res.end(page);
  }
  if (['/api/console/private','/api/console/history','/console/login/status','/view/agent/events'].includes(url.pathname)) { res.writeHead(200,{'Content-Type':url.pathname.endsWith('/events')?'text/event-stream':'application/json','Cache-Control':'no-store'}); return res.end(JSON.stringify({canary:url.pathname.includes('status')?'USER_A_LOGIN_CODE':'USER_A_PRIVATE_CANARY'})); }
  if (url.pathname === '/api/console/error') { res.writeHead(500,{'Content-Type':'text/plain'}); return res.end('SERVER_ERROR_MUST_SURVIVE'); }
  if (url.pathname === '/api/console/write-pending' && req.method === 'POST') { req.resume(); return setTimeout(() => { res.writeHead(204,{'Cache-Control':'no-store'}); res.end(); }, 400); }
  if ((url.pathname === '/api/console/write-held' || url.pathname === '/api/console/beacon-held') && req.method === 'POST') { req.resume(); heldWriteResponses.push(res); return; }
  if (url.pathname === '/api/console/write' && req.method === 'POST') { req.resume(); if (failWrites) return req.socket.destroy(); successfulWriteCount++; res.writeHead(204,{'Cache-Control':'no-store'}); return res.end(); }
  if (url.pathname === '/console/logout' && req.method === 'POST') { res.writeHead(204,{'Cache-Control':'no-store','Set-Cookie':'session=; Max-Age=0'}); return res.end(); }
  res.writeHead(404); res.end('not found');
});
let assertionCount=0;
function check(cond,msg){assertionCount++;if(!cond)throw Error(msg)}
(async()=>{
  await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
  const base=`http://localhost:${server.address().port}`;
  let browser;
  try {
    browser=await engine.launch({headless:true,...(process.env.PW_CHANNEL?{channel:process.env.PW_CHANNEL}:{}),...(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE?{executablePath:process.env.PW_WEBKIT_EXECUTABLE}:{})});
    const context=await browser.newContext({viewport:{width:393,height:852},deviceScaleFactor:3});
    const page=await context.newPage();
    page.on('console',m=>{if(m.type()==='error')console.error('PAGE_CONSOLE',m.text())});
    page.on('pageerror',e=>console.error('PAGE_ERROR',e.message));
    page.on('requestfailed',r=>console.error('REQUEST_FAILED',r.url(),r.failure()?.errorText));
    const manifestResponse=await page.request.get(base+'/console/pwa/manifest.webmanifest');
    const manifestHead=await manifestResponse.headers();
    check(manifestResponse.status()===200 && !manifestHead['set-cookie'], 'manifest response must be public without Set-Cookie');
    const got=await manifestResponse.json(); check(got.id==='/console/'&&got.start_url==='/console/'&&got.scope==='/console/'&&got.display==='standalone','stable manifest identity');
    const swHead=await page.request.get(base+'/console/pwa/sw.js');
    check(swHead.status()===200 && (await swHead.headers())['service-worker-allowed']==='/console/','worker exact scope');
    check((sw.match(/skipWaiting\(\)/g)||[]).length===1 && sw.indexOf('skipWaiting()')>sw.indexOf('PWA_ACTIVATE_AFTER_CONFIRM'),'worker activation is confirmation-only');
    await page.goto(base+'/console/');
    const readyState=await page.evaluate(()=>Promise.race([navigator.serviceWorker.ready.then(r=>'ready:'+r.active?.state),new Promise(resolve=>setTimeout(()=>resolve('timeout'),5000))]));
    check(readyState.startsWith('ready:'),`service worker failed to activate: ${readyState}`);
    await page.goto(base+'/console/');
    await page.waitForFunction(()=>!!navigator.serviceWorker.controller,null,{timeout:10000});
    check(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),'393px viewport has no horizontal overflow');
    let keys=await page.evaluate(async()=>Promise.all((await caches.keys()).map(async name=>({name,urls:(await (await caches.open(name)).keys()).map(r=>r.url)}))));
    check(keys.length===1 && keys[0].urls.length===5,'install must cache exactly five public assets');
    check(keys[0].urls.every(u=>new URL(u).pathname.startsWith('/console/pwa/assets/') && !new URL(u).search),'cache contains only exact public asset paths without query');
    const integrity=await page.evaluate(async()=>{const out={};for(const n of await caches.keys()){const c=await caches.open(n);for(const r of await c.keys()){const data=await (await c.match(r)).arrayBuffer();const digest=await crypto.subtle.digest('SHA-256',data);out[new URL(r.url).pathname]=Array.from(new Uint8Array(digest),b=>b.toString(16).padStart(2,'0')).join('');}}return out});
    const expectedDigests={'/console/pwa/assets/icon-192-bb34012aa73c5a11.png':'bb34012aa73c5a11bade600f33939d9d3d2186fad6033d15d867e9750555a3c6','/console/pwa/assets/icon-512-any-52facc9d108f6d34.png':'52facc9d108f6d34099b439dd0e655da725800468a120e3ae74b9664b2d9678d','/console/pwa/assets/icon-512-maskable-0c237876150528a4.png':'0c237876150528a43a6d62b2ae5ab5c1989c260cfd6093de5e508bc9da4b0d0d','/console/pwa/assets/apple-touch-icon-832a6359cc127e8e.png':'832a6359cc127e8eceb2db7c34b8901ba81abdc6d71bd84319834b1a860489a5','/console/pwa/assets/offline-60daa357a4ae65c6.html':'60daa357a4ae65c633fb3c0b9ca41a408b55b0194afc5b27e20699de547ee7e5'};
    check(Object.entries(expectedDigests).every(([url,sha])=>integrity[url]===sha),'all cached static resources match pinned SHA256');
    const dimensions=await page.evaluate(async()=>{const c=await caches.open((await caches.keys())[0]);const out={};for(const r of await c.keys()){if(!r.url.endsWith('.png'))continue;const bitmap=await createImageBitmap(await (await c.match(r)).blob());out[new URL(r.url).pathname]=[bitmap.width,bitmap.height];bitmap.close()}return out});
    check(dimensions['/console/pwa/assets/icon-192-bb34012aa73c5a11.png'].join('x')==='192x192'&&dimensions['/console/pwa/assets/icon-512-any-52facc9d108f6d34.png'].join('x')==='512x512'&&dimensions['/console/pwa/assets/icon-512-maskable-0c237876150528a4.png'].join('x')==='512x512'&&dimensions['/console/pwa/assets/apple-touch-icon-832a6359cc127e8e.png'].join('x')==='180x180','four icon dimensions match contract');
    const updateSafety=async()=>page.evaluate(()=>Promise.race([new Promise(resolve=>{const channel=new MessageChannel();channel.port1.onmessage=e=>resolve(e.data.safe);navigator.serviceWorker.dispatchEvent(new MessageEvent('message',{data:{type:'PWA_UPDATE_SAFETY_CHECK'},ports:[channel.port2]}));}),new Promise(resolve=>setTimeout(()=>resolve('timeout'),2000))]));
    const workerVersion=await page.evaluate(()=>new Promise(resolve=>{const channel=new MessageChannel();channel.port1.onmessage=e=>resolve(e.data);navigator.serviceWorker.controller.postMessage({type:'PWA_GET_VERSION'},[channel.port2]);}));
    check(workerVersion.type==='PWA_VERSION'&&workerVersion.version.startsWith('dw-console-public-'),'active worker reports its public asset version');
    const cleanSafety=await updateSafety(); check(cleanSafety===true,`clean page is update-safe (got ${cleanSafety})`);
    check(sw.includes("sourceURL.pathname === '/console' || sourceURL.pathname.startsWith('/console/')"),'worker accepts only the exact legacy /console alias plus /console/ paths while keeping origin validation');
    const secondPage=await context.newPage(); await secondPage.goto(base+'/console/'); await secondPage.waitForFunction(()=>!!navigator.serviceWorker.controller,null,{timeout:10000});
    await secondPage.evaluate(()=>{const input=document.createElement('textarea');input.id='second-window-draft';input.defaultValue='';input.value='unfinished';document.body.append(input)});
    const requestActivation=async()=>page.evaluate(()=>new Promise(resolve=>{const channel=new MessageChannel();channel.port1.onmessage=e=>resolve(e.data);navigator.serviceWorker.controller.postMessage({type:'PWA_ACTIVATE_AFTER_CONFIRM'},[channel.port2]);}));
    check((await requestActivation()).activated===false,'dirty second window keeps update waiting');
    await secondPage.evaluate(()=>document.getElementById('second-window-draft').remove());
    check((await requestActivation()).activated===true,'all clean windows allow user-requested update');
    await secondPage.close();
    await page.evaluate(()=>{const frame=document.createElement('iframe');frame.id='renderer-frame';frame.src='/console/renderer-frame';document.body.append(frame)});
    await page.waitForFunction(()=>{const f=document.getElementById('renderer-frame');try{return f?.contentDocument?.location.pathname==='/console/renderer-frame'&&f.contentDocument.readyState==='complete'&&!!f.contentDocument.querySelector('#rendererDraft')}catch(_){return false}});
    const frameWindow=page.frames().find(frame=>new URL(frame.url()).pathname==='/console/renderer-frame');
    await frameWindow.locator('#rendererDraft').fill('unsaved renderer draft');
    check(await updateSafety()===false,'dirty child renderer frame draft blocks update safety');
    check((await requestActivation()).activated===false,'dirty child renderer frame blocks activation');
    await frameWindow.locator('#rendererDraft').fill('');
    check(await updateSafety()===true,'cleared child frame draft restores update safety');
    check((await requestActivation()).activated===true,'clean child renderer frame allows confirmed activation');
    await frameWindow.evaluate(()=>{window.__pwaPending=fetch('/api/console/write-pending',{method:'POST'})});
    await new Promise(resolve=>setTimeout(resolve,30));
    check(await updateSafety()===false,'child frame in-flight write blocks update safety');
    await frameWindow.evaluate(async()=>await window.__pwaPending);
    check(await updateSafety()===true,'clean child frame with no pending write permits update safety');
    await page.evaluate(()=>document.getElementById('renderer-frame').remove());
    const waitHeld=async(count)=>{const end=Date.now()+3000;while(heldWriteResponses.length<count&&Date.now()<end)await new Promise(r=>setTimeout(r,10));return heldWriteResponses.length>=count};
    await page.evaluate(()=>{const frame=document.createElement('iframe');frame.id='pre-monitor-frame';frame.src='/console/nested-pre-monitor';document.body.append(frame)});
    check(await waitHeld(1),'nested pre-monitor write reached held server');
    check(await updateSafety()===false,'unmonitored frame with a server-held write remains unsafe');
    check((await requestActivation()).activated===false,'unmonitored frame cannot activate while prior write may be in flight');
    const preMonitorResponse=heldWriteResponses.shift();preMonitorResponse.writeHead(204,{'Cache-Control':'no-store'});preMonitorResponse.end();
    await page.evaluate(()=>document.getElementById('pre-monitor-frame').remove());
    check(await updateSafety()===true,'removing unmonitored frame clears conservative unsafe state');
    await page.evaluate(()=>{const frame=document.createElement('iframe');frame.id='beacon-frame';frame.src='/console/renderer-frame';document.body.append(frame)});
    await page.waitForFunction(()=>{const f=document.getElementById('beacon-frame');try{return f?.contentDocument?.location.pathname==='/console/renderer-frame'&&f.contentDocument.readyState==='complete'&&!!f.contentDocument.querySelector('#rendererDraft')}catch(_){return false}});
    const beaconFrame=page.frames().find(frame=>new URL(frame.url()).pathname==='/console/renderer-frame');
    check(await beaconFrame.evaluate(()=>navigator.sendBeacon('/api/console/beacon-held','held-beacon')),'held beacon accepted by browser queue');
    check(await waitHeld(1),'beacon reached held server');
    check(await updateSafety()===false,'accepted beacon remains pending without server completion proof');
    await new Promise(resolve=>setTimeout(resolve,1500));
    check(await updateSafety()===false,'held beacon remains pending beyond the former fixed timer');
    const beaconResponse=heldWriteResponses.shift();beaconResponse.writeHead(204,{'Cache-Control':'no-store'});beaconResponse.end();
    await page.evaluate(()=>document.getElementById('beacon-frame').remove());
    check(await updateSafety()===true,'closing beacon document clears conservative pending state');
    await page.evaluate(()=>{const input=document.createElement('input');input.id='unsaved-canary';input.defaultValue='';input.value='draft';document.body.append(input)});
    check(await updateSafety()===false,'unsaved draft blocks worker update');
    await page.evaluate(()=>document.getElementById('unsaved-canary').remove());
    const pendingWrite=await page.evaluate(async()=>{const pending=fetch('/api/console/write-pending',{method:'POST'});await new Promise(r=>setTimeout(r,30));const safe=await Promise.race([new Promise(resolve=>{const channel=new MessageChannel();channel.port1.onmessage=e=>resolve(e.data.safe);navigator.serviceWorker.dispatchEvent(new MessageEvent('message',{data:{type:'PWA_UPDATE_SAFETY_CHECK'},ports:[channel.port2]}));}),new Promise(resolve=>setTimeout(()=>resolve('timeout'),2000))]);await pending;return safe});
    check(pendingWrite===false,'in-flight write blocks worker update');
    await page.evaluate(()=>{const event=new Event('beforeinstallprompt',{cancelable:true});event.prompt=()=>{};event.userChoice=Promise.resolve({outcome:'accepted'});window.dispatchEvent(event)});
    check(await page.locator('#pwaInstall').isVisible(),'supported install event exposes explicit install button');
    await page.click('#pwaInstall');
    check(await page.locator('#pwaInstall').isHidden(),'install choice closes prompt without blocking page');
    const privateResponses=await page.evaluate(async()=>Promise.all(['/api/console/private','/api/console/history','/console/login/status?code=USER_A_LOGIN_CODE','/view/agent/events'].map(async url=>[url,await fetch(url,{headers:{Authorization:'Bearer USER_A_SECRET'},credentials:'include'}).then(r=>r.text())])));
    check(privateResponses.length===4 && privateResponses.every(([,body])=>body.includes('USER_A_')),'API, history, login code, and SSE canaries responded');
    await page.evaluate(()=>fetch('/console/pwa/assets/icon-192-bb34012aa73c5a11.png?canary=USER_A_PRIVATE_CANARY',{credentials:'include'}));
    const cacheAfterPrivateRead=await page.evaluate(async()=>{const found=[];for(const n of await caches.keys()){const c=await caches.open(n);for(const r of await c.keys())found.push(r.url)}return found});
    check(!cacheAfterPrivateRead.some(u=>u.includes('/api/console/private')),'authenticated API response must never enter CacheStorage');
    failWrites=true;
    await page.evaluate(async()=>{try{await fetch('/api/console/write',{method:'POST',body:'USER_A_UNSENT_WRITE'})}catch(_){}});
    failWrites=false;
    await page.goto(base+'/console/');
    check(successfulWriteCount===0,'failed write is not queued or replayed after reconnection');
    await page.evaluate(async()=>{const c=await caches.open((await caches.keys())[0]); await c.put('/api/console/private?canary=USER_A_PRIVATE_CANARY',new Response('USER_A_PRIVATE_CANARY'));});
    await page.goto(base+'/console');
    await page.waitForFunction(()=>typeof window.dwPwaPurgePrivateCache==='function');
    const purgeOK=await page.evaluate(()=>window.dwPwaPurgePrivateCache());
    const afterLegacyPurge=await page.evaluate(async()=>{const out=[];for(const n of await caches.keys()){for(const req of await(await caches.open(n)).keys())out.push([req.url,await(await(await caches.open(n)).match(req)).text()])}return out});
    check(purgeOK===true && !JSON.stringify(afterLegacyPurge).includes('USER_A_PRIVATE_CANARY'),'legacy /console source is accepted and purges previous-user cache canary');
    await page.evaluate(async()=>{const c=await caches.open((await caches.keys())[0]);await c.put('/api/console/private?canary=USER_B_PRIVATE_CANARY',new Response('USER_B_PRIVATE_CANARY'))});
    await page.click('#logoutBtn'); await page.waitForURL('**/console/login');
    await page.goto(base+'/console/');
    const audit=await page.evaluate(async()=>{const out=[];for(const name of await caches.keys()){const c=await caches.open(name);for(const req of await c.keys()){out.push([req.url,await (await c.match(req)).text()]);}}return out});
    check(!JSON.stringify(audit).includes('USER_A_PRIVATE_CANARY') && !JSON.stringify(audit).includes('USER_B_PRIVATE_CANARY') && audit.every(([u])=>new URL(u).pathname.startsWith('/console/pwa/assets/')),'real logout from legacy /console leaves no previous-user canary or private route');
    const apiErr=await page.evaluate(async()=>fetch('/api/console/error').then(async r=>({status:r.status,text:await r.text()})));
    check(apiErr.status===500 && apiErr.text==='SERVER_ERROR_MUST_SURVIVE','API error must remain network response');
    const errorResponse=await page.request.get(base+'/api/console/error'); check(errorResponse.status()===500,'HTTP error status preserved');
    failNavigationWith500=true; const httpNavigation=await page.goto(base+'/console/'); check(httpNavigation.status()===500 && (await page.locator('body').innerText()).includes('NAVIGATION_HTTP_500'),'HTTP navigation error must not show cached offline success'); failNavigationWith500=false;
    failNetwork=true;
    const offline=await page.goto(base+'/console/');
    check(offline && offline.status()===200 && (await page.locator('body').innerText()).includes('网络不可用，请联网重试。'),'network failure returns public offline page only');
    failNetwork=false;
    await page.goto(base+'/console/');
    check((await page.locator('main').innerText()).includes('public app shell'),'online recovery fetches current network page');
    console.log(`PASS PWA browser contract engine=${process.argv.includes('--webkit')?'webkit':'chromium'} viewport=393x852 mutation=${mutate||'none'} assertions=${assertionCount}`);
    await context.close();
  } catch(error) {
    if (!browser) { console.error(`ENVIRONMENT_UNAVAILABLE PWA engine=${process.argv.includes('--webkit')?'webkit':'chromium'}: ${error.message||error}`); process.exitCode=3; }
    else { console.error(`FAIL PWA browser contract mutation=${mutate||'none'}: ${error.stack||error}`); process.exitCode=2; }
  }
  finally { if(browser)await browser.close(); server.close(); }
})().catch(error=>{console.error(error);process.exit(2)});

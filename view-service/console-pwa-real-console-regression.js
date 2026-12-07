// Production Go Console/login handlers plus real renderer iframe in an isolated HTTP fixture.
const fs=require('fs'),http=require('http'),path=require('path'),assert=require('assert'),{execFileSync}=require('child_process');
const {chromium,webkit}=require('playwright');
const root=process.cwd(),mode=process.argv.includes('--webkit')?'webkit':'chromium',knife='';
const H=JSON.parse(execFileSync('go',['run','./view-service/console-pwa-handler-fixture'],{cwd:root,encoding:'utf8'}));
const assetRoot=path.join(root,'internal/m8/pwa-assets');
let worker=H.worker.body,client=H.client.body,consoleHTML=H.console.body,loginHTML=H.login.body;
if(knife==='omit-api-network-only')worker=worker.replace("  if (request.mode === 'navigate'", "  if(request.method==='GET' && url.pathname.startsWith('/api/')){event.respondWith(fetch(request).then(async r=>{await (await caches.open(CACHE_NAME)).put(request,r.clone());return r}));return;}\n  if (request.mode === 'navigate'");
if(knife==='omit-login-purge')loginHTML=loginHTML.replace("if(window.dwPwaPurgePrivateCache)await window.dwPwaPurgePrivateCache();",'');
const checks=[];function check(ok,name,data){checks.push({name,ok,data});if(!ok)console.error('ASSERT_FAIL',name,JSON.stringify(data));}
const sockets=new Set();let holdWrites=[];
const server=http.createServer((req,res)=>{const u=new URL(req.url,'http://localhost');const user=(req.headers.cookie||'').includes('review_user=B')?'B':(req.headers.cookie||'').includes('review_user=A')?'A':'';
 const send=(code,body,type='text/html',extra={})=>{res.writeHead(code,{'Content-Type':type,'Cache-Control':'no-store',...extra});res.end(body)};
 if(u.pathname==='/console/pwa/sw.js')return send(200,worker,'text/javascript',{'Service-Worker-Allowed':'/console/'});
 if(u.pathname==='/console/pwa/client.js')return send(200,client,'text/javascript');
 if(u.pathname==='/console/pwa/manifest.webmanifest')return send(200,H.manifest.body,'application/manifest+json');
 if(u.pathname.startsWith('/console/pwa/assets/')){const f=path.join(assetRoot,path.basename(u.pathname));if(fs.existsSync(f))return send(200,fs.readFileSync(f),f.endsWith('.png')?'image/png':'text/html');}
 if(u.pathname==='/console/login')return send(200,loginHTML);
 if(u.pathname==='/console/login/password'){req.resume();return send(200,JSON.stringify({must_change_password:false}),'application/json',{'Set-Cookie':'review_user=B; Path=/; HttpOnly; SameSite=Lax'});}
 if(u.pathname==='/console/logout'){req.resume();return send(204,'','text/plain',{'Set-Cookie':'review_user=; Max-Age=0; Path=/; HttpOnly'});}
 if(u.pathname==='/INTERNAL_REVIEW_REFERENCE_REMOVED'){return send(200,'expired','text/plain',{'Set-Cookie':'review_user=; Max-Age=0; Path=/; HttpOnly'});}
 if(u.pathname==='/console/'||u.pathname==='/console'){if(!user){res.writeHead(302,{Location:'/console/login'});return res.end();}return send(200,consoleHTML);}
 if(u.pathname==='/api/review-private')return send(user?200:401,JSON.stringify({user,canary:'PRIVATE_'+user}),'application/json');
 if(u.pathname==='/api/console/agents')return send(200,'[]','application/json');
 if(u.pathname.startsWith('/api/'))return send(200,'{}','application/json');
 if(u.pathname==='/view/review.zzc')return send(200,fs.readFileSync(path.join(root,'view-service/renderer-canary-sse.html')));
 if(u.pathname==='/view/review.zzc/status')return send(200,JSON.stringify({state:'running',readonly:false,can_write:true,auth_mode:'legacy',owner:'review',model:'review'}),'application/json');
 if(u.pathname==='/view/review.zzc/history')return send(200,JSON.stringify({generation:'g',high_water:0,events:[],gaps:[],has_older:false}),'application/json');
 if(u.pathname==='/view/review.zzc/events'){res.writeHead(200,{'Content-Type':'text/event-stream','Cache-Control':'no-store'});res.write(': connected\n\n');return;}
 if(u.pathname==='/view/review.zzc/input'){req.resume();holdWrites.push(res);return;}
 if(u.pathname.startsWith('/view/'))return send(200,'{}','application/json');
 return send(404,'not found','text/plain');});
server.on('connection',s=>{sockets.add(s);s.on('close',()=>sockets.delete(s))});
(async()=>{await new Promise(r=>server.listen(0,'127.0.0.1',r));const base='http://localhost:'+server.address().port;let browser,environmentUnavailable=false;
 try{browser=await (mode==='webkit'?webkit:chromium).launch({headless:true,...(mode==='webkit'&&process.env.PW_WEBKIT_EXECUTABLE?{executablePath:process.env.PW_WEBKIT_EXECUTABLE}:{})});const ctx=await browser.newContext({viewport:{width:393,height:852},deviceScaleFactor:3});await ctx.addCookies([{name:'review_user',value:'A',url:base,httpOnly:true}]);const p=await ctx.newPage();await p.goto(base+'/console/');await p.evaluate(()=>navigator.serviceWorker.ready);await p.reload();await p.waitForFunction(()=>!!navigator.serviceWorker.controller);
 check(await p.evaluate(()=>devicePixelRatio)===3,'DPR3 after viewport meta');
 await p.evaluate(()=>fetch('/api/review-private',{headers:{Authorization:'Bearer <REDACTED>'}}));
 const audit=()=>p.evaluate(async()=>{const a=[];for(const n of await caches.keys()){for(const req of await(await caches.open(n)).keys())a.push({cache:n,url:req.url,text:await(await(await caches.open(n)).match(req)).text()})}return a});
 let a=await audit();check(!JSON.stringify(a).includes('PRIVATE_A'),'authenticated response is network-only',a.filter(x=>x.url.includes('/api/')));
 // Expiry -> actual login handler -> actual enter(): do not pre-call purge as author's test does.
 await p.evaluate(async()=>{await(await caches.open((await caches.keys())[0])).put('/api/review-private?canary=A',new Response('PERSISTED_USER_A_CANARY'));await fetch('/INTERNAL_REVIEW_REFERENCE_REMOVED')});
 await p.goto(base+'/console/login');await p.waitForFunction(()=>!!window.dwPwaPurgePrivateCache);await p.fill('#pwUser','reviewB');await p.fill('#pwPass','synthetic_password');await p.click('#pwGo');await p.waitForURL(u=>u.pathname==='/console');
 check((await p.evaluate(()=>fetch('/api/review-private').then(r=>r.json()))).user==='B','actual login page switched synthetic session A to B');a=await audit();check(!JSON.stringify(a).includes('PERSISTED_USER_A_CANARY'),'login hook purges A canary without explicit pre-purge',a.filter(x=>x.url.includes('/api/')));
 // True logout hook (not manually calling dwPwaPurgePrivateCache).
 await p.evaluate(async()=>{await(await caches.open((await caches.keys())[0])).put('/api/review-private?canary=B',new Response('PERSISTED_USER_B_CANARY'))});await p.click('#navToggle');await p.click('#logoutBtn');await p.waitForURL('**/console/login');a=await audit();check(!JSON.stringify(a).includes('PERSISTED_USER_B_CANARY'),'actual Console logout hook purges B canary');
 await ctx.addCookies([{name:'review_user',value:'B',url:base,httpOnly:true}]);await p.goto(base+'/console/');await p.waitForFunction(()=>!!navigator.serviceWorker.controller);
 const beforeFrame=await p.evaluate(()=>new Promise(resolve=>{const ch=new MessageChannel();ch.port1.onmessage=e=>resolve(e.data);navigator.serviceWorker.controller.postMessage({type:'PWA_ACTIVATE_AFTER_CONFIRM'},[ch.port2])}));check(beforeFrame.activated===true,'clean Console without iframe permits activation',beforeFrame);
 // Actual Console openTab iframe, real renderer textarea; no replacement of safety logic.
 await p.evaluate(()=>openTab('review.zzc'));await p.waitForFunction(()=>!!document.querySelector('#panes iframe'));let f;for(let i=0;i<50;i++){f=p.frames().find(f=>f.url().includes('/view/review.zzc'));if(f)break;await p.waitForTimeout(100);}await f.waitForSelector('#humanInput');await f.fill('#humanInput','UNSENT_REAL_RENDERER_DRAFT');
 const activation=()=>p.evaluate(()=>Promise.race([new Promise(resolve=>{const ch=new MessageChannel();ch.port1.onmessage=e=>resolve(e.data);navigator.serviceWorker.controller.postMessage({type:'PWA_ACTIVATE_AFTER_CONFIRM'},[ch.port2])}),new Promise(r=>setTimeout(()=>r({timeout:true}),6000))]));
 const dirty=await activation();check(dirty.activated===false,'real iframe draft blocks activation',dirty);
 await f.fill('#humanInput','');const clean=await activation();check(clean.activated===true,'clean real Console and iframe allow confirmed activation',clean);
 // Integration: the unknown-delivery filter has a declared default and still participates in draft protection.
 await f.locator('#inboxUnknownSnapshotDetails').evaluate(el=>{el.open=true});
 const filterDefault=await f.locator('#inboxUnknownSnapshotState').evaluate(el=>({value:el.value,selected:el.options[0].selected,defaultSelected:el.options[0].defaultSelected}));
 check(filterDefault.value===''&&filterDefault.selected&&filterDefault.defaultSelected,'unknown filter initial selection is its declared default',filterDefault);
 await f.selectOption('#inboxUnknownSnapshotState','admission_unknown',{force:true});const changedFilter=await activation();check(changedFilter.activated===false,'changed unknown filter still blocks update safety',changedFilter);
 await f.selectOption('#inboxUnknownSnapshotState','',{force:true});const resetFilter=await activation();check(resetFilter.activated===true,'restored unknown filter permits confirmed activation',resetFilter);
 await p.evaluate(()=>closeTab('review.zzc'));const afterClose=await activation();check(afterClose.activated===true,'closing iframe restores update safety',afterClose);
 await ctx.close();
 }catch(e){if(!browser){environmentUnavailable=true;console.error(`ENVIRONMENT_UNAVAILABLE PWA real Console engine=${mode}: ${e.message||e}`)}else{checks.push({name:'probe exception',ok:false,error:e.stack});console.error(e.stack)}}finally{if(browser)await browser.close();for(const s of sockets)s.destroy();server.close()}
 const out={mode,checks,passed:checks.filter(x=>x.ok).length,failed:checks.filter(x=>!x.ok).length};console.log(JSON.stringify(out,null,2));process.exitCode=environmentUnavailable?3:out.failed?1:0;
})();

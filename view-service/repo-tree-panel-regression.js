// S-VIEW-FILE-TREE-B P1: production panel markup/script, local API only.
const fs=require('fs'),http=require('http'),assert=require('assert');
const {chromium,webkit}=require('playwright');
const engine=process.argv.includes('--webkit')?webkit:chromium,knife=(process.argv.find(x=>x.startsWith('--knife='))||'').split('=')[1]||'';
let html=fs.readFileSync('view-service/renderer-canary-sse.html','utf8');
assert.strictEqual((html.match(/DW-REPO-TREE-BEGIN/g)||[]).length,1);
const aside=html.slice(html.indexOf('    <aside class="repo-tree-panel"'),html.indexOf('    <!-- T-054:',html.indexOf('    <aside class="repo-tree-panel"')));
let script=html.slice(html.indexOf('  <script>\n  // DW-REPO-TREE-BEGIN'),html.indexOf('  </script>',html.indexOf('// DW-REPO-TREE-BEGIN'))+11);
if(knife==='html-entry')script=script.replace('label.textContent=entry.name','label.innerHTML=entry.name');
if(knife==='stale-response')script=script.replace('if(epoch!==state.epoch||repo!==state.repo||commit!==state.commit||dir!==state.dir)return;','if(false)return;');
const button='<button id="repoTreeToggle" type="button" aria-expanded="false" aria-controls="repoTreePanel">文件树</button>';
const fixture='<!doctype html><html><body>'+button+aside+script+'</body></html>';
const A='a'.repeat(40),B='b'.repeat(40),requests=[];let server,browser,delayOld=false;
const send=(res,body,status=200)=>{res.writeHead(status,{'content-type':'application/json','cache-control':'private, no-store'});res.end(JSON.stringify(body));};
(async()=>{try{
server=http.createServer(async(req,res)=>{const u=new URL(req.url,'http://fixture');requests.push(u);if(u.pathname==='/'){res.writeHead(200,{'content-type':'text/html'});res.end(fixture);return;}if(u.pathname==='/api/console/repos')return send(res,{repositories:['dingwei']});if(u.pathname==='/api/console/repo-branches')return send(res,{branches:[{name:'main',commit:A,sync_utc:'2026-12-03T12:00:00Z'},{name:'other',commit:B,sync_utc:'2026-12-03T12:00:00Z'}]});if(u.pathname==='/api/console/repo-tree'){
const commit=u.searchParams.get('commit'),dir=u.searchParams.get('dir'),cursor=u.searchParams.get('cursor');if(u.searchParams.get('repo')==='deny')return send(res,{error:'ERR_REPO_FORBIDDEN'},403);
if(commit===A&&dir==='')return send(res,{commit,dir,entries:[{mode:'040000',type:'tree',oid:'c'.repeat(40),size:-1,name:'docs'},{mode:'040000',type:'tree',oid:'c'.repeat(40),size:-1,name:'slow'},{mode:'100644',type:'blob',oid:'d'.repeat(40),size:3,name:'<img id="repo-xss" src="x" onerror="document.body.dataset.xss=1">.md'},{mode:'100644',type:'blob',oid:'d'.repeat(40),size:3,name:'..'}]});
if(commit===A&&dir==='docs'&&!cursor)return send(res,{commit,dir,entries:[{mode:'100644',type:'blob',oid:'d'.repeat(40),size:1,name:'a.txt'}],next_cursor:'cursor-one'});
if(commit===A&&dir==='docs'&&cursor==='cursor-one')return send(res,{commit,dir,entries:[{mode:'100644',type:'blob',oid:'d'.repeat(40),size:1,name:'z.txt'}]});
if(commit===A&&dir==='slow'){await new Promise(r=>setTimeout(r,350));return send(res,{commit,dir,entries:[{mode:'100644',type:'blob',oid:'d'.repeat(40),size:1,name:'from-old-commit.txt'}]});}
if(commit===B&&dir==='')return send(res,{commit,dir,entries:[{mode:'100644',type:'blob',oid:'d'.repeat(40),size:1,name:'from-new-commit.txt'}]});
return send(res,{commit,dir,entries:[]});
}return send(res,{error:'not found'},404);});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const base='http://127.0.0.1:'+server.address().port,opts={headless:true};if(process.env.PW_CHANNEL)opts.channel=process.env.PW_CHANNEL;if(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE)opts.executablePath=process.env.PW_WEBKIT_EXECUTABLE;browser=await engine.launch(opts);const page=await browser.newPage();const errors=[];page.on('pageerror',e=>errors.push(e.message));await page.goto(base);await page.waitForTimeout(100);assert.strictEqual(requests.filter(x=>x.pathname.startsWith('/api/')).length,0,'collapsed panel must not fetch');
await page.click('#repoTreeToggle');await page.waitForSelector('.repo-tree-entry[data-name="docs"]');assert.strictEqual(await page.locator('#repo-xss').count(),0,'entry name must be text, not HTML');assert.strictEqual(await page.locator('.repo-tree-entry[data-name=".."]').count(),0,'invalid child accepted');
await page.click('.repo-tree-entry[data-name="docs"]');await page.waitForSelector('.repo-tree-entry[data-name="a.txt"]');await page.click('#repoTreeMore');await page.waitForSelector('.repo-tree-entry[data-name="z.txt"]');assert(requests.some(x=>x.pathname==='/api/console/repo-tree'&&x.searchParams.get('cursor')==='cursor-one'&&x.searchParams.get('commit')===A&&x.searchParams.get('dir')==='docs'),'cursor lost its context');
await page.selectOption('#repoTreeBranch',A);await page.waitForSelector('.repo-tree-entry[data-name="slow"]');await page.click('.repo-tree-entry[data-name="slow"]');await page.selectOption('#repoTreeBranch',B);await page.waitForSelector('.repo-tree-entry[data-name="from-new-commit.txt"]');await page.waitForTimeout(500);assert.strictEqual(await page.locator('.repo-tree-entry[data-name="from-old-commit.txt"]').count(),0,'stale old-commit response entered new tree');assert.strictEqual(errors.length,0,errors.join('\n'));
console.log(JSON.stringify({engine:engine.name(),version:browser.version(),knife,requests:requests.length,result:'PASS'}));
}finally{if(browser)await browser.close();if(server)await new Promise(r=>server.close(r));}})().catch(e=>{console.error(e.stack||e);process.exitCode=1;});

// S-VIEW-FILE-TREE-B P2: parent md-render-core -> scriptless sandbox srcdoc.
const fs=require('fs'),http=require('http'),assert=require('assert');
const {chromium,webkit}=require('playwright');
const engine=process.argv.includes('--webkit')?webkit:chromium,knife=(process.argv.find(x=>x.startsWith('--knife='))||'').split('=')[1]||'';
let html=fs.readFileSync('view-service/renderer-canary-sse.html','utf8'),core=fs.readFileSync('view-service/md-render-core.js','utf8');
let aside=html.slice(html.indexOf('    <aside class="repo-tree-panel"'),html.indexOf('    <!-- T-054:',html.indexOf('    <aside class="repo-tree-panel"')));
let script=html.slice(html.indexOf('  <script>\n  // DW-REPO-TREE-BEGIN'),html.indexOf('  </script>',html.indexOf('// DW-REPO-TREE-BEGIN'))+11);
script=script.replace('  })();\n  // DW-REPO-TREE-END',"    window.__repoPreviewTest={requestOutside:()=>state.preview?fetchPreviewImage(state.preview,'f'.repeat(64)):null};\n  })();\n  // DW-REPO-TREE-END");
if(knife==='pixel-budget')script=script.replace('PAGE_MAX_PIXELS=67108864','PAGE_MAX_PIXELS=134217728');
if(knife==='byte-budget')script=script.replace('PAGE_MAX_BYTES=8388608','PAGE_MAX_BYTES=16777216');
if(knife==='count-budget')script=script.replace('PAGE_MAX_IMAGES=50','PAGE_MAX_IMAGES=51');
if(knife==='closed-set-image')script=script.replace("const meta=pc.images.get(id);if(!meta||state.preview!==pc)return null;","const meta=pc.images.get(id)||{id,source:'evil',path:'evil.png'};if(state.preview!==pc)return null;");
if(knife==='danger-scheme'){
  core=core.replace('(https?:\\/\\/[^)\\s]+)','((?:https?|javascript):\\/\\/[^)\\s]+)');
  script=script.replace("if(!/^https?:\\/\\//i.test(href))",'if(false)');
}
if(knife==='script-execution'){
  core=core.replace("return String(value ?? '')\n        .replaceAll('&', '&amp;')\n        .replaceAll('<', '&lt;')\n        .replaceAll('>', '&gt;')\n        .replaceAll('\"', '&quot;')\n        .replaceAll(\"'\", '&#39;');", "return String(value ?? '');");
  aside=aside.replace('sandbox="allow-popups allow-popups-to-escape-sandbox"','sandbox="allow-scripts allow-popups allow-popups-to-escape-sandbox"');
  script=script.replace("default-src \\'none\\'; img-src data:; style-src \\'unsafe-inline\\';", "default-src \\'none\\'; script-src \\'unsafe-inline\\'; img-src data:; style-src \\'unsafe-inline\\';");
}
const fixture='<!doctype html><html><head><meta charset="utf-8"></head><body><button id="repoTreeToggle" type="button" aria-expanded="false">文件树</button>'+aside+'<script>'+core+'</script>'+script+'</body></html>';
const A='a'.repeat(40),IMG='1'.repeat(64),ANIM='2'.repeat(64),SLOW='3'.repeat(64),SNIP='4'.repeat(64),requests=[];let server,browser;
const PNG='iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=';
const send=(res,body,status=200)=>{res.writeHead(status,{'content-type':'application/json','cache-control':'private, no-store'});res.end(JSON.stringify(body));};
const entries=['README.md','slow.md','pixel-budget.md','byte-budget.md','count-budget.md'].map(name=>({mode:'100644',type:'blob',oid:'d'.repeat(40),size:1,name}));
function budgetPreview(kind){const count=kind==='count'?51:5,prefix={pixel:'6',byte:'7',count:'8'}[kind],images=[];let text='';for(let i=0;i<count;i++){const id=prefix+String(i).padStart(63,'0');images.push({id,alt:String(i),source:i+'.png',path:i+'.png'});text+='!['+i+']('+i+'.png)\n';}return {kind:'markdown',repo:'dingwei',commit:A,path:kind+'-budget.md',oid:'d'.repeat(40),size:text.length,sha256:'e'.repeat(64),text,snippets:[],images};}
(async()=>{try{
server=http.createServer(async(req,res)=>{const u=new URL(req.url,'http://fixture');requests.push(u);if(u.pathname==='/'){res.writeHead(200,{'content-type':'text/html; charset=utf-8'});res.end(fixture);return;}
if(u.pathname==='/api/console/repos')return send(res,{repositories:['dingwei']});if(u.pathname==='/api/console/repo-branches')return send(res,{branches:[{name:'main',commit:A,sync_utc:'2026-12-03T12:00:00Z'}]});if(u.pathname==='/api/console/repo-tree')return send(res,{commit:A,dir:'',entries});
if(u.pathname==='/api/console/repo-preview'){
  const requested=u.searchParams.get('path');if(requested==='pixel-budget.md')return send(res,budgetPreview('pixel'));if(requested==='byte-budget.md')return send(res,budgetPreview('byte'));if(requested==='count-budget.md')return send(res,budgetPreview('count'));
  if(requested==='slow.md')return send(res,{kind:'markdown',repo:'dingwei',commit:A,path:'slow.md',oid:'d'.repeat(40),size:20,sha256:'f'.repeat(64),text:'![slow](slow.png)',snippets:[],images:[{id:SLOW,alt:'slow',source:'slow.png',path:'slow.png'}]});
  const text='# Demo\n\n![pixel](pixel.png)\n\n![pixel](pixel.png)\n\n![anim](anim.gif)\n\n![outside](outside.png)\n\n[danger](javascript://alert)\n\n[safe](https://example.com)\n\n<img id="raw-xss" src="x">\n\n<script>document.body.dataset.scriptRan="1"</script>\n\n```js\nconst x=1;\n```';
  return send(res,{kind:'markdown',repo:'dingwei',commit:A,path:'README.md',oid:'d'.repeat(40),size:text.length,sha256:'e'.repeat(64),text,snippets:[{id:SNIP,hash:'d'.repeat(64),lang:'js',text:'const x=1;'}],images:[{id:IMG,alt:'pixel',source:'pixel.png',path:'pixel.png'},{id:ANIM,alt:'anim',source:'anim.gif',path:'anim.gif'}]});
}
if(u.pathname==='/api/console/repo-image'){
  const id=u.searchParams.get('image_id');if(/^[678]/.test(id)){const pixel=id[0]==='6',size=id[0]==='7'?2097152:68;return send(res,{image_id:id,oid:'c'.repeat(40),size,mime:'image/png',width:pixel?4096:1,height:pixel?4096:1,pixels:pixel?16777216:1,animated:false,data_url:'data:image/png;base64,'+PNG});}if(id===IMG)return send(res,{image_id:id,oid:'b'.repeat(40),size:68,mime:'image/png',width:1,height:1,pixels:1,animated:false,data_url:'data:image/png;base64,'+PNG});
  if(id===ANIM)return send(res,{image_id:id,oid:'c'.repeat(40),size:100,mime:'image/gif',width:1,height:1,pixels:1,animated:true});
  if(id===SLOW){await new Promise(r=>setTimeout(r,350));return send(res,{image_id:id,oid:'c'.repeat(40),size:68,mime:'image/png',width:1,height:1,pixels:1,animated:false,data_url:'data:image/png;base64,'+PNG});}
  return send(res,{error:'ERR_REPO_NOT_FOUND'},404);
}
return send(res,{error:'not found'},404);});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const base='http://127.0.0.1:'+server.address().port,opts={headless:true};if(process.env.PW_CHANNEL)opts.channel=process.env.PW_CHANNEL;if(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE)opts.executablePath=process.env.PW_WEBKIT_EXECUTABLE;browser=await engine.launch(opts);const page=await browser.newPage();const errors=[];page.on('pageerror',e=>errors.push(e.message));await page.goto(base);await page.click('#repoTreeToggle');await page.waitForSelector('.repo-tree-entry[data-name="README.md"]');await page.click('.repo-tree-entry[data-name="README.md"]');
await page.waitForFunction(()=>{const f=document.getElementById('repoTreePreviewFrame');return f&&f.srcdoc.includes('data:image/png;base64,')&&f.srcdoc.includes('动画不在页内播放');});
const frame=page.frames().find(f=>f.parentFrame()===page.mainFrame());assert(frame,'preview frame exists');await frame.waitForLoadState('domcontentloaded');await page.waitForTimeout(100);
assert.strictEqual(await frame.locator('body[data-script-ran]').count(),0,'script execution count');assert.strictEqual(await frame.locator('script').count(),0,'script element entered preview');assert.strictEqual(await frame.locator('#raw-xss').count(),0,'raw HTML injected');assert.strictEqual(await frame.locator('a[href^="javascript:"]').count(),0,'dangerous scheme anchor');assert.strictEqual(await frame.locator('a[href="https://example.com"]').getAttribute('rel'),'noreferrer noopener');assert.strictEqual(await frame.locator('img[data-dw-image="'+IMG+'"]').count(),2,'duplicate authorized images not rendered');assert.strictEqual(await frame.locator('img[data-dw-image="'+ANIM+'"]').count(),0,'animated image played inline');assert.strictEqual(await frame.locator('a[href*="repo-download"]').count(),1,'animation download missing');
const sandbox=await page.locator('#repoTreePreviewFrame').getAttribute('sandbox');assert(!sandbox.includes('allow-scripts')&&!sandbox.includes('allow-same-origin'),'unsafe sandbox token');assert.strictEqual(requests.filter(x=>x.pathname==='/api/console/repo-image'&&x.searchParams.get('image_id')===IMG).length,1,'same imageId must fetch once');assert.strictEqual(requests.some(x=>x.searchParams.get('image_id')==='f'.repeat(64)),false,'premature outside request');
await page.evaluate(()=>window.__repoPreviewTest.requestOutside());await page.waitForTimeout(100);assert.strictEqual(requests.some(x=>x.searchParams.get('image_id')==='f'.repeat(64)),false,'closed-set outside image fetched');assert.strictEqual(requests.some(x=>x.searchParams.get('image_id')==='5'.repeat(64)),false,'outside Markdown image fetched');
for(const tc of [{file:'pixel-budget.md',prefix:'6',fetches:4,message:'整页活跃像素预算不足'},{file:'byte-budget.md',prefix:'7',fetches:5,message:'整页图片超过 8 MiB 预算'},{file:'count-budget.md',prefix:'8',fetches:50,message:'整页图片超过 50 张预算'}]){await page.click('#repoTreePreviewClose');await page.click('.repo-tree-entry[data-name="'+tc.file+'"]');await page.waitForFunction(()=>document.getElementById('repoTreePreviewStatus').textContent.startsWith('预览已隔离渲染'));assert.strictEqual(requests.filter(x=>x.pathname==='/api/console/repo-image'&&x.searchParams.get('image_id').startsWith(tc.prefix)).length,tc.fetches,tc.file+' fetch budget');const budgetFrame=page.frames().find(f=>f.parentFrame()===page.mainFrame());await budgetFrame.waitForLoadState('domcontentloaded');await page.waitForTimeout(75);assert((await budgetFrame.locator('.repo-preview-image-placeholder').allTextContents()).some(x=>x.includes(tc.message)),tc.file+' placeholder budget');}
await page.click('#repoTreePreviewClose');await page.click('.repo-tree-entry[data-name="slow.md"]');await page.waitForFunction(()=>performance.now()>0);await page.waitForTimeout(50);await page.click('#repoTreePreviewClose');await page.waitForTimeout(500);assert.strictEqual(await page.locator('#repoTreePreviewFrame').getAttribute('srcdoc'),'','late response revived closed instance');assert.deepStrictEqual(errors,[],'browser page errors');
console.log(JSON.stringify({engine:engine===webkit?'webkit':'chromium',version:browser.version(),knife,requests:requests.length,image_fetch_once:true,script_execution:0,result:'PASS'}));
}finally{if(browser)await browser.close();if(server)await new Promise(r=>server.close(r));}})().catch(e=>{console.error(e);process.exit(1);});

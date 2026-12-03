// S-VIEW-FILE-TREE-B P2: parent md-render-core -> scriptless sandbox srcdoc.
const fs=require('fs'),http=require('http'),assert=require('assert');
const {chromium,webkit}=require('playwright');
const engine=process.argv.includes('--webkit')?webkit:chromium,knife=(process.argv.find(x=>x.startsWith('--knife='))||'').split('=')[1]||'';
let html=fs.readFileSync('view-service/renderer-canary-sse.html','utf8'),core=fs.readFileSync('view-service/md-render-core.js','utf8');
let aside=html.slice(html.indexOf('    <aside class="repo-tree-panel"'),html.indexOf('    <!-- T-054:',html.indexOf('    <aside class="repo-tree-panel"')));
let script=html.slice(html.indexOf('  <script>\n  // DW-REPO-TREE-BEGIN'),html.indexOf('  </script>',html.indexOf('// DW-REPO-TREE-BEGIN'))+11);
script=script.replace('  })();\n  // DW-REPO-TREE-END',"    window.__repoPreviewTest={requestOutside:()=>state.preview?fetchPreviewImage(state.preview,'f'.repeat(64)):null,requestImage:id=>state.preview?fetchPreviewImage(state.preview,id):null,capture:()=>{window.__repoPreviewCaptured=state.preview;}};\n  })();\n  // DW-REPO-TREE-END");
if(knife==='pixel-budget')script=script.replace('PAGE_MAX_PIXELS=67108864','PAGE_MAX_PIXELS=134217728');
if(knife==='byte-budget')script=script.replace('PAGE_MAX_BYTES=8388608','PAGE_MAX_BYTES=16777216');
if(knife==='count-budget')script=script.replace('PAGE_MAX_IMAGES=50','PAGE_MAX_IMAGES=51');
if(knife==='duplicate-image')script=script.replace('if(pc.requested.has(id))return pc.results.get(id)||null;','if(false)return pc.results.get(id)||null;');
if(knife==='image-concurrency')script=script.replace('await Promise.all([worker(),worker()]);','await Promise.all([worker(),worker(),worker(),worker(),worker(),worker()]);');
if(knife==='late-response')script=script.replace("        if(state.preview!==pc)return null;\n        if(body.image_id!==id||","        if(body.image_id!==id||");
if(knife==='closed-set-image')script=script.replace("const meta=pc.images.get(id);if(!meta||state.preview!==pc)return null;","const meta=pc.images.get(id)||{id,source:'evil',path:'evil.png'};if(state.preview!==pc)return null;");
if(knife==='danger-scheme'){
  core=core.replace('(https?:\\/\\/[^)\\s]+)','((?:https?|javascript):\\/\\/[^)\\s]+)');
  script=script.replace("if(!/^https?:\\/\\//i.test(href))",'if(false)');
}
if(knife==='html-escape')core=core.replace("return String(value ?? '')\n        .replaceAll('&', '&amp;')\n        .replaceAll('<', '&lt;')\n        .replaceAll('>', '&gt;')\n        .replaceAll('\"', '&quot;')\n        .replaceAll(\"'\", '&#39;');", "return String(value ?? '');");
if(knife==='script-execution'){
  core=core.replace("return String(value ?? '')\n        .replaceAll('&', '&amp;')\n        .replaceAll('<', '&lt;')\n        .replaceAll('>', '&gt;')\n        .replaceAll('\"', '&quot;')\n        .replaceAll(\"'\", '&#39;');", "return String(value ?? '');");
  aside=aside.replace('sandbox="allow-popups allow-popups-to-escape-sandbox"','sandbox="allow-scripts allow-popups allow-popups-to-escape-sandbox"');
  script=script.replace("default-src \\'none\\'; img-src data:; style-src \\'unsafe-inline\\';", "default-src \\'none\\'; script-src \\'unsafe-inline\\'; img-src data:; style-src \\'unsafe-inline\\';");
}
const fixture='<!doctype html><html><head><meta charset="utf-8"></head><body><button id="repoTreeToggle" type="button" aria-expanded="false">文件树</button>'+aside+'<script>'+core+'</script>'+script+'</body></html>';
const A='a'.repeat(40),IMG='1'.repeat(64),ANIM='2'.repeat(64),SLOW='3'.repeat(64),SNIP='4'.repeat(64),LARGE='9'.repeat(64),requests=[];let server,browser,imageInflight=0,maxImageInflight=0;
const PNG='iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=';
const send=(res,body,status=200)=>{res.writeHead(status,{'content-type':'application/json','cache-control':'private, no-store'});res.end(JSON.stringify(body));};
const entries=['README.md','slow.md','large-header.md','concurrency.md','pixel-budget.md','byte-budget.md','count-budget.md'].map(name=>({mode:'100644',type:'blob',oid:'d'.repeat(40),size:1,name}));
function budgetPreview(kind){const count=kind==='count'?51:5,prefix={pixel:'6',byte:'7',count:'8'}[kind],images=[];let text='';for(let i=0;i<count;i++){const id=prefix+String(i).padStart(63,'0');images.push({id,alt:String(i),source:i+'.png',path:i+'.png'});text+='!['+i+']('+i+'.png)\n';}return {kind:'markdown',repo:'dingwei',commit:A,path:kind+'-budget.md',oid:'d'.repeat(40),size:text.length,sha256:'e'.repeat(64),text,snippets:[],images};}
(async()=>{try{
server=http.createServer(async(req,res)=>{const u=new URL(req.url,'http://fixture');requests.push(u);if(u.pathname==='/'){res.writeHead(200,{'content-type':'text/html; charset=utf-8'});res.end(fixture);return;}
if(u.pathname==='/api/console/repos')return send(res,{repositories:['dingwei']});if(u.pathname==='/api/console/repo-branches')return send(res,{branches:[{name:'main',commit:A,sync_utc:'2026-12-03T12:00:00Z'}]});if(u.pathname==='/api/console/repo-tree')return send(res,{commit:A,dir:'',entries});
if(u.pathname==='/api/console/repo-preview'){
  const requested=u.searchParams.get('path');if(requested==='pixel-budget.md')return send(res,budgetPreview('pixel'));if(requested==='byte-budget.md')return send(res,budgetPreview('byte'));if(requested==='count-budget.md')return send(res,budgetPreview('count'));
  if(requested==='slow.md')return send(res,{kind:'markdown',repo:'dingwei',commit:A,path:'slow.md',oid:'d'.repeat(40),size:20,sha256:'f'.repeat(64),text:'![slow](slow.png)',snippets:[],images:[{id:SLOW,alt:'slow',source:'slow.png',path:'slow.png'}]});
  if(requested==='large-header.md')return send(res,{kind:'markdown',repo:'dingwei',commit:A,path:'large-header.md',oid:'d'.repeat(40),size:20,sha256:'f'.repeat(64),text:'![large](large.png)',snippets:[],images:[{id:LARGE,alt:'large',source:'large.png',path:'large.png'}]});
  if(requested==='concurrency.md'){const images=[];let text='';for(let i=0;i<6;i++){const id='b'+String(i).padStart(63,'0');images.push({id,alt:String(i),source:i+'.png',path:i+'.png'});text+='!['+i+']('+i+'.png)\n';}return send(res,{kind:'markdown',repo:'dingwei',commit:A,path:'concurrency.md',oid:'d'.repeat(40),size:text.length,sha256:'f'.repeat(64),text,snippets:[],images});}
  const text='# Demo\n\n![pixel](pixel.png)\n\n![pixel](pixel.png)\n\n![anim](anim.gif)\n\n![outside](outside.png)\n\n[danger](javascript://alert)\n\n[safe](https://example.com)\n\n<img id="raw-xss" src="x">\n\n<script>document.body.dataset.scriptRan="1"</script>\n\n```js\nconst x=1;\n```';
  return send(res,{kind:'markdown',repo:'dingwei',commit:A,path:'README.md',oid:'d'.repeat(40),size:text.length,sha256:'e'.repeat(64),text,snippets:[{id:SNIP,hash:'d'.repeat(64),lang:'js',text:'const x=1;'}],images:[{id:IMG,alt:'pixel',source:'pixel.png',path:'pixel.png'},{id:ANIM,alt:'anim',source:'anim.gif',path:'anim.gif'}]});
}
if(u.pathname==='/api/console/repo-image'){
  const id=u.searchParams.get('image_id');if(/^[678]/.test(id)){const pixel=id[0]==='6',size=id[0]==='7'?2097152:68;return send(res,{image_id:id,oid:'c'.repeat(40),size,mime:'image/png',width:pixel?4096:1,height:pixel?4096:1,pixels:pixel?16777216:1,animated:false,data_url:'data:image/png;base64,'+PNG});}if(id===IMG)return send(res,{image_id:id,oid:'b'.repeat(40),size:68,mime:'image/png',width:1,height:1,pixels:1,animated:false,data_url:'data:image/png;base64,'+PNG});
  if(id===ANIM)return send(res,{image_id:id,oid:'c'.repeat(40),size:100,mime:'image/gif',width:1,height:1,pixels:1,animated:true});
  if(id===SLOW){await new Promise(r=>setTimeout(r,350));return send(res,{image_id:id,oid:'c'.repeat(40),size:68,mime:'image/png',width:1,height:1,pixels:1,animated:false,data_url:'data:image/png;base64,'+PNG});}
  if(id===LARGE)return send(res,{error:'ERR_LIMIT'},413);
  if(id.startsWith('b')){imageInflight++;maxImageInflight=Math.max(maxImageInflight,imageInflight);await new Promise(r=>setTimeout(r,2000));imageInflight--;return send(res,{image_id:id,oid:'c'.repeat(40),size:68,mime:'image/png',width:1,height:1,pixels:1,animated:false,data_url:'data:image/png;base64,'+PNG});}
  return send(res,{error:'ERR_REPO_NOT_FOUND'},404);
}
return send(res,{error:'not found'},404);});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const base='http://127.0.0.1:'+server.address().port,opts={headless:true};if(process.env.PW_CHANNEL)opts.channel=process.env.PW_CHANNEL;if(engine===webkit&&process.env.PW_WEBKIT_EXECUTABLE)opts.executablePath=process.env.PW_WEBKIT_EXECUTABLE;browser=await engine.launch(opts);const page=await browser.newPage();const errors=[];page.on('pageerror',e=>errors.push(e.message));await page.goto(base);await page.click('#repoTreeToggle');await page.waitForSelector('.repo-tree-entry[data-name="README.md"]');await page.click('.repo-tree-entry[data-name="README.md"]');
await page.click('#repoTreePreviewClose');
for(let round=0;round<5;round++){
 await page.click('.repo-tree-entry[data-name="concurrency.md"]');
 await page.waitForTimeout(80);
 await page.click('#repoTreePreviewClose');
}
await page.waitForTimeout(2200);
console.log(JSON.stringify({engine:engine===webkit?'webkit':'chromium',version:browser.version(),maxImageInflight,requests:requests.length,assertion:'P2_PAGE_REAL_FETCH_CONCURRENCY_LE_2'}));
assert(maxImageInflight<=2,'P2_PAGE_REAL_FETCH_CONCURRENCY_LE_2 actual='+maxImageInflight);
}finally{if(browser)await browser.close();if(server)await new Promise(r=>server.close(r));}})().catch(e=>{console.error(e);process.exit(1);});

// Production Console handler and shared contact page; only local API/data are synthetic.
const fs=require('fs'),path=require('path'),os=require('os'),http=require('http'),assert=require('assert'),crypto=require('crypto');
const {execFileSync}=require('child_process'),pw=require('playwright');
const arg=n=>{const i=process.argv.indexOf(n);return i<0?'':process.argv[i+1]};
const source=arg('--source')||process.cwd(),knife=arg('--knife'),onlyEngine=arg('--engine');
const temp=fs.mkdtempSync(path.join(os.tmpdir(),'fcp.'));
const env={...process.env,HOME:temp,WP_DB_PATH:path.join(temp,'app.db'),WP_ADDR:'127.0.0.1:0',WP_INTERNAL_ADDR:'127.0.0.1:0',DW_CONSOLE_HOSTED_FIXTURE:'0',DW_CONSOLE_HOSTED_ACCESS_FIXTURE:'0'};
for(const k of Object.keys(env))if(k.startsWith('SH_')||k.startsWith('DINGWEI_'))delete env[k];
let html=execFileSync('go',['run','./view-service/console-hosted-page-fixture'],{cwd:source,env,encoding:'utf8',maxBuffer:4*1024*1024});
const contactSource=fs.readFileSync(path.join(source,'internal/m8/console_feishu_contacts.go'),'utf8');
const literal=(name,optional=false)=>{const m=contactSource.match(new RegExp('const '+name+' = `([\\s\\S]*?)`'));assert(m||optional,name+' missing');return m?m[1]:''};
const standalone=literal('feishuContactsHTML')+literal('feishuContactsFormHTML',true),contactJS=literal('feishuContactsJS');
function mutate(a,b){assert.equal(html.split(a).length-1,1,'FCP_MUTATION_ANCHOR '+knife);html=html.replace(a,b)}
if(knife==='navigate-away')mutate('ev.preventDefault();openFeishuContactsWorkspace();','ev.preventDefault();location.href="/console/feishu-contacts";');
if(knife==='duplicate-tab')mutate("if(tabs.has('__feishu-contacts')){activate('__feishu-contacts');return;}",'');
if(knife==='no-close')mutate("closeTab('__feishu-contacts');",'return;');
if(knife==='mobile-stays-open')mutate("t.closest('#platform-items a')",'false');
if(knife==='wrong-body')mutate('pane.append(template.content.cloneNode(true));','pane.textContent="联系人不可用";');
const peers=Array.from({length:5},(_,i)=>'fcp-peer'+i+'.zzc');
let revoked=false,fail=false,posts=[],server;
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
const json=(res,x,status=200)=>{res.writeHead(status,{'Content-Type':'application/json','Cache-Control':'no-store'});res.end(JSON.stringify(x))};
server=http.createServer(async(req,res)=>{try{const u=new URL(req.url,'http://fixture');
 if(u.pathname==='/console'){res.setHeader('Content-Type','text/html; charset=utf-8');return res.end(html)}
 if(u.pathname==='/console/feishu-contacts'){res.setHeader('Content-Type','text/html; charset=utf-8');res.setHeader('Content-Security-Policy',"default-src 'none'; connect-src 'self'; script-src 'sha256-"+crypto.createHash('sha256').update(contactJS).digest('base64')+"'; style-src 'unsafe-inline'; frame-ancestors 'none'");return res.end(standalone+'<script>'+contactJS+'</script>')}
 if(u.pathname==='/api/console/platform')return json(res,{role:'management',items:[{id:'agent-groups',title:'Agent 管理',href:'#agent-groups'},{id:'platform-admin',title:'平台管理',href:'#platform-admin'}]});
 if(u.pathname==='/api/console/agents')return json(res,{agents:peers.map(full_name=>({full_name,online:true,platform:'zzc'}))});
 if(u.pathname==='/api/console/agent-groups')return json(res,{groups:[],owned_agents:[]});
 if(u.pathname==='/api/console/platform/users')return json(res,{users:[],capabilities:[]});
 if(u.pathname==='/api/console/feishu-contacts'){
  if(fail)return json(res,{error:'forbidden'},403);
  if(req.method==='POST'){let raw='';for await(const x of req)raw+=x;const d=JSON.parse(raw);posts.push(d);if(d.action==='revoke'){revoked=true;return json(res,{revoked:true})};assert.deepStrictEqual(d,{action:'generate',agent_id:'own-agent',bot:'synthetic-bot'},'FCP_UNCHANGED_GENERATE_PAYLOAD');return json(res,{command:'#联系绑定 '+'a'.repeat(32),expires_at:'2030-01-01T01:00:00Z',notice:'60分钟有效、一次性，授权双向私聊'})}
  return json(res,{agents:[{id:'own-agent',name:'leader.owner',state:'active'}],bots:['synthetic-bot'],contacts:[{id:'grant',agent_id:'own-agent',contact:'<img src=x onerror=alert(1)>',address:'ou_FAKE00005#u_owner#synthetic-bot',revoked}]})
 }
 if(u.pathname.startsWith('/api/'))return json(res,{items:[],groups:[],users:[]});
 if(u.pathname.startsWith('/view/')){res.setHeader('Content-Type','text/html');return res.end('<textarea id="humanInput"></textarea><script>parent.postMessage({protocol:"dw-view-refresh/v1",type:"ready",instance:new URLSearchParams(location.search).get("view_refresh_instance")},location.origin)</script>')}
 res.writeHead(404);res.end('not found');
 }catch(e){console.error(e);json(res,{error:'fixture-failure'},500)}});
async function waitCheck(page,fn,label){await page.waitForFunction(fn,{},{timeout:5000}).catch(()=>{});assert(await page.evaluate(fn),label)}
(async()=>{await new Promise(r=>server.listen(0,'127.0.0.1',r));const base='http://127.0.0.1:'+server.address().port;try{
for(const engine of ['chromium','webkit']){if(onlyEngine&&engine!==onlyEngine)continue;const opts={headless:true};if(engine==='webkit'&&process.env.PW_WEBKIT_EXECUTABLE)opts.executablePath=process.env.PW_WEBKIT_EXECUTABLE;const browser=await pw[engine].launch(opts);try{
 for(const width of [1280,390]){revoked=false;fail=false;posts=[];const ctx=await browser.newContext({viewport:{width,height:844}}),p=await ctx.newPage(),errors=[];p.on('pageerror',e=>errors.push(e.message));try{
 await p.goto(base+'/console');await p.waitForFunction(()=>typeof tabs!=='undefined'&&typeof openTab==='function');await p.evaluate(ns=>ns.forEach(n=>openTab(n)),peers);
 for(const n of peers){await p.evaluate(n=>activate(n),n);await p.frameLocator('iframe[title="Agent view: '+n+'"]').locator('#humanInput').fill('DRAFT '+n)}
 await p.evaluate(ns=>window.fcpPeers=ns.map(n=>({name:n,pane:tabs.get(n).pane,src:tabs.get(n).pane.src,origin:tabs.get(n).pane.contentWindow.performance.timeOrigin})),peers);
 if(width<600)await p.click('#navToggle');
 await p.getByRole('link',{name:'Agent 飞书联系人',exact:true}).click();await sleep(100);
 assert.equal(new URL(p.url()).pathname,'/console','FCP_IN_CONSOLE');
 await waitCheck(p,()=>!!document.querySelector('.feishu-contact-workspace #contactAgent option'),'FCP_SHARED_FORM');
 if(width<600)assert.equal(await p.locator('nav').first().evaluate(n=>n.classList.contains('open')),false,'FCP_MOBILE_NAV_CLOSE');
 await p.evaluate(()=>document.getElementById('feishuContactsEntry').click());
 assert.equal(await p.locator('.feishu-contact-workspace').count(),1,'FCP_SINGLE_TAB');assert.equal(await p.locator('#tabs .tab').count(),6,'FCP_SINGLE_TAB');
 assert.equal(await p.locator('.feishu-contact-workspace img').count(),0,'FCP_XSS');
 const intro=await p.locator('.feishu-contact-workspace').innerText();assert(intro.includes('该联系人与此 Agent 双向私聊')&&!intro.includes('PM'),'FCR_PANEL_CONTACT_COPY');
 await p.locator('.feishu-contact-workspace #generateContact').click();await waitCheck(p,()=>!document.querySelector('.feishu-contact-workspace #contactCode').hidden,'FCP_GENERATE');
 assert((await p.locator('.feishu-contact-workspace #contactCode').textContent()).includes('#联系绑定 '+'a'.repeat(32)),'FCP_CODE_INSTRUCTIONS');assert((await p.locator('.feishu-contact-workspace #contactCode').textContent()).includes('60分钟有效、一次性'),'CCTTL_PANEL_60_MINUTES');assert.equal(await p.locator('.feishu-contact-workspace #contactStatus').innerText(),'确认码已生成，请私下交给指定联系人','FCR_PANEL_GENERATE_STATUS');
 assert.deepStrictEqual(posts.filter(x=>x.action==='generate'),[{action:'generate',agent_id:'own-agent',bot:'synthetic-bot'}],'FCP_NO_RETRY');
 await p.locator('.feishu-contact-workspace #contactList button').click();await waitCheck(p,()=>document.querySelector('.feishu-contact-workspace #contactList').textContent.includes('已撤销'),'FCP_REVOKE');
 assert.deepStrictEqual(posts.find(x=>x.action==='revoke'),{action:'revoke',grant_id:'grant'},'FCP_UNCHANGED_REVOKE_PAYLOAD');
 fail=true;await p.locator('.feishu-contact-workspace #generateContact').click();await waitCheck(p,()=>document.querySelector('.feishu-contact-workspace #contactStatus').textContent.includes('403'),'FCP_DENIED_NOT_SUCCESS');assert.equal(await p.locator('.feishu-contact-workspace #contactCode').textContent(),'','FCP_NO_STALE_CODE');fail=false;
 await p.evaluate(()=>{openGroupWorkspace();openPlatformAdminWorkspace();activate('__feishu-contacts')});
 assert(await p.evaluate(()=>window.fcpPeers.every(x=>tabs.get(x.name).pane===x.pane&&x.pane.src===x.src&&x.pane.contentWindow.performance.timeOrigin===x.origin&&x.pane.contentDocument.querySelector('#humanInput').value==='DRAFT '+x.name)),'FCP_FIVE_NEIGHBORS');
 const bbox=await p.locator('.feishu-contact-workspace #generateContact').boundingBox();assert(bbox&&bbox.x>=0&&bbox.x+bbox.width<=width+1&&bbox.height>=32,'FCP_REACHABLE');
 assert(await p.evaluate(()=>![...Object.values(localStorage),...Object.values(sessionStorage),location.href].some(s=>String(s).includes('a'.repeat(32)))),'FCP_CODE_NOT_PERSISTED');
 await p.evaluate(()=>tabs.get('__feishu-contacts').tab.querySelector('.x').click());assert.equal(await p.locator('.feishu-contact-workspace').count(),0,'FCP_CLOSE');assert.equal(await p.locator('#contactCode').count(),0,'FCP_CLOSE_ERASES_CODE');
 assert(await p.evaluate(()=>window.fcpPeers.every(x=>tabs.get(x.name).pane===x.pane)),'FCP_CLOSE_NEIGHBORS');assert.deepStrictEqual(errors,[],'FCP_NO_SCRIPT_ERRORS');
 console.log('PASS FCP '+engine+' width='+width+' navigation/single-tab/shared-form/CRUD/403/close/five-neighbors/reachable');
 }finally{await ctx.close()}}
 revoked=false;fail=false;posts=[];const p=await browser.newPage();await p.goto(base+'/console/feishu-contacts');await p.waitForFunction(()=>document.querySelector('#contactAgent').options.length===1);await p.click('#generateContact');await waitCheck(p,()=>!document.querySelector('#contactCode').hidden,'FCP_STANDALONE_GENERATE');assert((await p.locator('#contactCode').textContent()).includes('60分钟有效、一次性'),'CCTTL_STANDALONE_60_MINUTES');assert.equal(await p.locator('#contactStatus').innerText(),'确认码已生成，请私下交给指定联系人','FCR_STANDALONE_GENERATE_STATUS');assert.deepStrictEqual(posts,[{action:'generate',agent_id:'own-agent',bot:'synthetic-bot'}],'FCP_STANDALONE_PAYLOAD');await p.close();console.log('PASS FCP '+engine+' standalone');
 }finally{await browser.close()}}
 console.log('FEISHU_CONTACTS_PANEL_BROWSER_PASS engines='+(!onlyEngine?'2':'1'));
}finally{await new Promise(r=>server.close(r));fs.rmSync(temp,{recursive:true,force:true})}})().catch(e=>{console.error(e);process.exitCode=1});

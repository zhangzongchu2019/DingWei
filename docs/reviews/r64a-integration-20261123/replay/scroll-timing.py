# 诊断重放，非正式浏览器门；预期包含受控红。使用本机隔离worktree路径，复核者先替换为自己的checkout/Node/WebKit路径。
from pathlib import Path
import subprocess,json,hashlib
root=Path('/tmp/wt-coder-r64a-integration-20261123');ev=root/'docs/reviews/r64a-integration-20261123/evidence';env=json.loads((ev/'BROWSER_ENV.json').read_text());env.update(NODE_PATH='/tmp/coder-mobile2-pw163/node_modules',HOME='/tmp/r64a-scroll-timing-home');Path(env['HOME']).mkdir(exist_ok=True)
s=(root/'view-service/console-mobile-regression.js').read_text();s=s.replace('async function grid(name, fn) {',"async function grid(name, fn) {\n  if(name !== 'open an Agent session from drawer and scroll to read (393x852)')return;");anchor='await grid(`open an Agent session from drawer and scroll to read (${tag})`, async () => {';s=s.replace(anchor,anchor+"\n        await page.goto(`${base}/console`);\n        await page.locator('#a button').first().waitFor();")
s=s.replace('    el.scrollTop = el.scrollHeight;',"    const saved=el.style.scrollBehavior; el.style.scrollBehavior='auto'; el.scrollTop=0; const initialTop=el.scrollTop; el.style.scrollBehavior=saved; console.log('SCROLL_STYLE',getComputedStyle(el).scrollBehavior);\n    el.scrollTop = el.scrollHeight;")
s=s.replace('        const scrolled = await scrollSession(frame);',"        const scrolled = await scrollSession(frame);\n        const settled = await frame.evaluate(async()=>{await new Promise(r=>setTimeout(r,300));const e=document.getElementById('timeline');return {scrollTop:e.scrollTop,behavior:getComputedStyle(e).scrollBehavior};});\n        console.log('SCROLL_TIMING '+JSON.stringify({immediate:scrolled,settled}));")
rows=[]
for subject,path in [('eb1d47a6',Path('/tmp/wt-coder-r64a-browser-baseline-eb1')),('80ce1356',Path('/tmp/wt-coder-r64a-browser-mobile80')),('integration',root)]:
 script=path/'view-service/.r64a-timing-counterfactual.js';script.write_text(s);name='scroll-timing-'+subject
 try:
  with (ev/(name+'.log')).open('w') as f:rc=subprocess.run(['node',str(script),'--webkit','--webkit-executable=/tmp/coder-mobile2-followup-20261122/webkit266-run.sh'],cwd=path,env=env,stdout=f,stderr=subprocess.STDOUT).returncode
  txt=(ev/(name+'.log')).read_text();timing=[json.loads(x.split(' ',1)[1]) for x in txt.splitlines() if x.startswith('SCROLL_TIMING ')];rows.append(dict(subject=subject,rc=rc,timing=timing,script_sha256=hashlib.sha256(s.encode()).hexdigest()));print(subject,rc,timing,flush=True)
 finally:script.unlink()
(ev/'SCROLL_TIMING.json').write_text(json.dumps(rows,indent=2)+'\n')

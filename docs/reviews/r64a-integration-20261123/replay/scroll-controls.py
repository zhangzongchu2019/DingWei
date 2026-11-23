# 诊断重放，非正式浏览器门；预期包含受控红。使用本机隔离worktree路径，复核者先替换为自己的checkout/Node/WebKit路径。
from pathlib import Path
import subprocess,json,hashlib,time
root=Path('/tmp/wt-coder-r64a-integration-20261123');ev=root/'docs/reviews/r64a-integration-20261123/evidence';env=json.loads((ev/'BROWSER_ENV.json').read_text());env.update(NODE_PATH='/tmp/coder-mobile2-pw163/node_modules',HOME='/tmp/r64a-scroll-controls-home');Path(env['HOME']).mkdir(exist_ok=True)
source=(root/'view-service/console-mobile-regression.js').read_text()
source=source.replace('async function grid(name, fn) {',"async function grid(name, fn) {\n  if(name !== 'open an Agent session from drawer and scroll to read (393x852)')return;")
anchor='await grid(`open an Agent session from drawer and scroll to read (${tag})`, async () => {'
assert source.count(anchor)==1;source=source.replace(anchor,anchor+"\n        await page.goto(`${base}/console`);\n        await page.locator('#a button').first().waitFor();")
rows=[]
for subject,path in [('eb1d47a6',Path('/tmp/wt-coder-r64a-browser-baseline-eb1')),('80ce1356',Path('/tmp/wt-coder-r64a-browser-mobile80')),('integration',root)]:
 script=path/'view-service/.r64a-scroll-counterfactual.js';script.write_text(source)
 try:
  for trial in range(1,4):
   name='scroll-'+subject+'-'+str(trial);cmd=['node',str(script),'--webkit','--webkit-executable=/tmp/coder-mobile2-followup-20261122/webkit266-run.sh'];start=time.monotonic()
   with (ev/(name+'.log')).open('w') as f:rc=subprocess.run(cmd,cwd=path,env=env,stdout=f,stderr=subprocess.STDOUT).returncode
   txt=(ev/(name+'.log')).read_text();rows.append(dict(name=name,subject=subject,trial=trial,cmd=cmd,rc=rc,seconds=round(time.monotonic()-start,3),fail=[x.strip() for x in txt.splitlines() if x.startswith('  FAIL ')],script_sha256=hashlib.sha256(source.encode()).hexdigest()));(ev/'SCROLL_CONTROLS.json').write_text(json.dumps(rows,indent=2)+'\n');print(name,rc,flush=True)
 finally:script.unlink()

from pathlib import Path
import subprocess,json,hashlib,datetime
root=Path('/tmp/wt-coder-default-rules-dist-build-20261130');out=Path('/tmp/default-rules-dist-gates/ui-mutations');out.mkdir(exist_ok=True);source=subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip();rows=[]
for engine in ['chromium','webkit']:
 d=out/engine;d.mkdir(exist_ok=True)
 for phase in ['baseline','mutant','restored']:
  cmd=['node','view-service/default-rules-browser-regression.js']
  if engine=='webkit':cmd.append('--webkit')
  if phase=='mutant':cmd.append('--mutate=download-as-loaded')
  start=datetime.datetime.now(datetime.timezone.utc).isoformat();r=subprocess.run(cmd,cwd=root,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(d/(phase+'.log')).write_text(r.stdout);row=dict(engine=engine,name='download-is-not-loaded',requirement='DRD-006',phase=phase,source=source,rc=r.returncode,marker_seen='DRD_UI_DOWNLOAD_NOT_LOADED'in r.stdout,assertion='AssertionError'in r.stdout,start=start,end=datetime.datetime.now(datetime.timezone.utc).isoformat(),raw_sha256=hashlib.sha256(r.stdout.encode()).hexdigest());rows.append(row);(out/'RESULTS.json').write_text(json.dumps(rows,indent=2)+'\n');assert(r.returncode==1 and row['marker_seen']and row['assertion'])if phase=='mutant'else r.returncode==0,row
 print(engine,'0/1/0 business assertion',flush=True)
print('TOTAL 2 browser mutation cases')

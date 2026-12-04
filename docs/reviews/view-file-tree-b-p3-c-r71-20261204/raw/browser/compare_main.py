from pathlib import Path
import datetime, importlib.util, json, os, re, subprocess
C=Path('/home/is3/work/k31-p3-c-gates')
M=Path('/home/is3/work/k31-main-c3423')
E=Path('/home/is3/evidence/view-file-tree-b-p3-c-r71-9d8c57c6/browser')
spec=importlib.util.spec_from_file_location('runner',C/'tools/run-browser-regressions.py')
mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)
receipt=(E/'full-runner.receipt').read_text()
nonzero={n:int(v) for n,v in re.findall(r'^suite\.(.*?)\.rc=(-?\d+)$',receipt,re.M) if int(v)}
lookup={n:(i,p) for n,i,p in mod.SUITES}
env=os.environ.copy();env.update({'PATH':'/opt/dingwei/sessionhelper-venv/bin:'+env['PATH'],'NODE_PATH':'/tmp/k31-playwright/node_modules','PW_CHANNEL':'chrome','PW_WEBKIT_EXECUTABLE':'/tmp/k31-wk-libs/webkit-wrapper.sh'})
rows=[]
for n,candidate_rc in nonzero.items():
 interpreter,path=lookup[n]
 cmd=[interpreter,str(M/path.relative_to(C)),*mod.SUITE_ARGS.get(n,())]
 start=datetime.datetime.now(datetime.timezone.utc).isoformat()
 with (E/f'main-{n}.log').open('w') as out:
  rc=subprocess.call(cmd,cwd=M,env=env,stdout=out,stderr=subprocess.STDOUT)
 row={'suite':n,'candidate_rc':candidate_rc,'main_rc':rc,'main':'c3423c47eb96ea5a8cce83d4105c3cddf7793b6c','command':cmd,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'log':f'main-{n}.log'}
 rows.append(row);print(n,'candidate',candidate_rc,'main',rc,flush=True)
(E/'main-comparison.json').write_text(json.dumps(rows,ensure_ascii=False,indent=2)+'\n')

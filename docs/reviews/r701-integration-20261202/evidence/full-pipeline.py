from pathlib import Path
import subprocess,json,os
r=Path('/tmp/r701-integration-evidence-20261202');w='/tmp/wt-coder56-r701-trial-20261202';src=json.loads((r/'SOURCE.json').read_text())['source']
assert len(json.loads((r/'MUTATIONS.json').read_text()))==2
assert not subprocess.check_output(['git','status','--porcelain'],cwd=w)
assert subprocess.check_output(['git','rev-parse','HEAD'],cwd=w,text=True).strip()==src
cmd=['python3','/tmp/r701-run.py','source','build','./build.sh','/tmp/r701-artifacts-b8f440c3'];p=subprocess.run(cmd)
if p.returncode:raise SystemExit(p.returncode)
p=subprocess.run(['python3','/tmp/r701-run.py','source','helper-package','python3','tools/sessionhelper/package_release.py','--repo','.', '--commit',src,'--output','/tmp/r701-helper-0.2.3.55-b8f440c3.tar.gz'])
if p.returncode:raise SystemExit(p.returncode)
if (r/'STOP').exists():raise SystemExit('Leader stop marker; no full followup gates')
jobs=[subprocess.Popen(['python3','/tmp/r701-run.py','source','pg-full','go','test','-json','-count=1','-p','1','-timeout=45m','./cmd/workpulse','./internal/m8']),subprocess.Popen(['python3','/tmp/r701-run.py','source','browser-full','python3','tools/run-browser-regressions.py'])]
(r/'FOLLOWUP-PROCESSES.json').write_text(json.dumps(dict(runners=[p.pid for p in jobs],source=src),indent=2)+'\n')
rc=[p.wait() for p in jobs];print('FULL_GATE_RETURN_CODES',rc,flush=True);raise SystemExit(0 if all(x==0 for x in rc) else 1)

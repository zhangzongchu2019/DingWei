from pathlib import Path
import json,subprocess,sys
E=Path(__file__).resolve().parent
packages=json.loads((E/'changed-package-dependents.json').read_text())['reverse_dependency_closure']+['./internal/extconsole','./internal/store']
steps=[('pg-full-changed-and-dependents',['go','test','-json','-p=1','-count=1','-timeout=50m',*packages]),('related-race-count3',['go','test','-race','-json','-p=1','-count=3','-timeout=30m','-run','TestLiteExt|TestL03|TestR53WiringPG','./cmd/workpulse','./internal/m8','./internal/extconsole']),('canonical',['bash','scripts/run-build-tests.sh']),('strict',['/tmp/coder56solzzc-openspec-1.16.0/node_modules/.bin/openspec','validate','--all','--strict','--no-interactive'])]
for name,args in steps:
 assert not(E/(name+'.RUN.json')).exists(),name
 subprocess.run([sys.executable,str(E/'run.py'),name,'target',*args],check=True)
